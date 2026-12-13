package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type ghCall struct {
	args     []string
	input    string
	response string
	err      error
}

func fakeGH(t *testing.T, calls ...ghCall) ghCommand {
	t.Helper()
	t.Cleanup(func() {
		if len(calls) != 0 {
			t.Errorf("%d expected gh calls remaining, next: %v", len(calls), calls[0].args)
		}
	})
	return func(input []byte, args ...string) ([]byte, error) {
		t.Helper()
		if len(calls) == 0 {
			t.Fatalf("unexpected gh call: %v", args)
		}
		call := calls[0]
		calls = calls[1:]
		if !reflect.DeepEqual(args, call.args) || string(input) != call.input {
			t.Fatalf("gh %v with %q, want gh %v with %q", args, input, call.args, call.input)
		}
		return []byte(call.response), call.err
	}
}

func apiCall(method, endpoint, input, response string, options ...string) ghCall {
	args := append([]string{"api", "--hostname", "github.com", "--method", method, "repos/owner/repo" + endpoint}, options...)
	if input != "" {
		args = append(args, "--input", "-")
	}
	return ghCall{args: args, input: input, response: response}
}

func issueFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "issues.yaml")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func fileText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPullUsesCurrentRepoAndAllPages(t *testing.T) {
	command := fakeGH(t,
		ghCall{args: []string{"repo", "view", "--json", "nameWithOwner"}, response: `{"nameWithOwner":"owner/repo"}`},
		apiCall("GET", "", "", "{}"),
		apiCall("GET", "/issues?state=open&per_page=100", "", `[[{"number":1,"title":"first","body":"a\nb","assignees":[{"login":"alice"}],"labels":[{"name":"bug"}]}],[{"number":2,"title":"second","body":null}]]`, "--paginate", "--slurp"),
	)
	path := filepath.Join(t.TempDir(), "out.yaml")
	if err := run([]string{"pull", path}, &bytes.Buffer{}, command); err != nil {
		t.Fatal(err)
	}
	output := fileText(t, path)
	for _, fragment := range []string{"number: 1", "body: |-", "assignees: [alice]", "labels: [bug]", "number: 2", "body: null", "assignees: []", "labels: []"} {
		if !strings.Contains(output, fragment) {
			t.Errorf("missing %q in %s", fragment, output)
		}
	}
}

func TestDryRunOnlyReads(t *testing.T) {
	const input = "- number: 1\n  body: |-\n    a\n    b\n  labels: []\n- title: New\n  labels: [new-label]\n"
	path := issueFile(t, input)
	command := fakeGH(t,
		apiCall("GET", "", "", "{}"),
		apiCall("GET", "/issues/1", "", `{"number":1,"body":"a\r\nb","labels":[{"name":"old"}]}`),
	)
	var output bytes.Buffer
	if err := run([]string{"push", path, "--repo", "owner/repo", "-n"}, &output, command); err != nil {
		t.Fatal(err)
	}
	if fileText(t, path) != input || !strings.Contains(output.String(), "Not updated (dry run).") ||
		!strings.Contains(output.String(), "Not added (dry run).") || strings.Contains(output.String(), "body:") {
		t.Fatalf("unexpected dry run: %s", &output)
	}
}

func TestPushWritesOnlyChangedFieldsAndRecordsCreatedNumber(t *testing.T) {
	path := issueFile(t, "# Existing and new issues\n- number: '1'\n  assignees: []\n- title: New # keep this comment\n  labels: [new-label]\n")
	command := fakeGH(t,
		apiCall("GET", "", "", "{}"),
		apiCall("GET", "/issues/1", "", `{"number":1,"title":"Existing","assignees":[{"login":"alice"}]}`),
		apiCall("PATCH", "/issues/1", `{"assignees":[]}`, "{}"),
		apiCall("GET", "/labels?per_page=100", "", "[[]]", "--paginate", "--slurp"),
		apiCall("POST", "/labels", `{"name":"new-label"}`, "{}"),
		apiCall("POST", "/issues", `{"labels":["new-label"],"title":"New"}`, `{"number":2}`),
	)
	if err := run([]string{"push", "--repo=owner/repo", "--no-update-input", path, "--update-input"}, &bytes.Buffer{}, command); err != nil {
		t.Fatal(err)
	}
	output := fileText(t, path)
	if !strings.Contains(output, "number: 2\n  title: New # keep this comment") || !strings.HasPrefix(output, "# Existing and new issues\n") {
		t.Fatalf("unexpected writeback: %s", output)
	}
}

func TestPushNoUpdateInput(t *testing.T) {
	const input = "- title: New\n  body: null\n"
	path := issueFile(t, input)
	command := fakeGH(t, apiCall("GET", "", "", "{}"), apiCall("POST", "/issues", `{"title":"New"}`, `{"number":2}`))
	if err := run([]string{"push", path, "--repo=owner/repo", "--no-update-input"}, &bytes.Buffer{}, command); err != nil {
		t.Fatal(err)
	}
	if fileText(t, path) != input {
		t.Fatal("input changed")
	}
}

func TestPushKeepsCreatedNumberAfterLaterFailure(t *testing.T) {
	path := issueFile(t, "- title: First\n- title: Second\n")
	failed := apiCall("POST", "/issues", `{"title":"Second"}`, "")
	failed.err = errors.New("gh: permission denied")
	command := fakeGH(t, apiCall("GET", "", "", "{}"), apiCall("POST", "/issues", `{"title":"First"}`, `{"number":2}`), failed)
	err := run([]string{"push", path, "--repo=owner/repo"}, &bytes.Buffer{}, command)
	if !errors.Is(err, failed.err) || !strings.Contains(fileText(t, path), "number: 2") ||
		!strings.Contains(err.Error(), "Created issues: #2") ||
		!strings.Contains(err.Error(), "Incomplete operations: sync YAML entry 2") {
		t.Fatalf("unexpected result after failure: %v", err)
	}
}

func TestInvalidInputFailsBeforeCallingGitHub(t *testing.T) {
	path := issueFile(t, "- body: Missing title\n")
	err := run([]string{"push", path}, &bytes.Buffer{}, fakeGH(t))
	if err == nil || !strings.Contains(err.Error(), "must have a title") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnchangedIssueSkipsWrite(t *testing.T) {
	const input = "- number: 1\n  title: Same\n  labels: []\n"
	path := issueFile(t, input)
	command := fakeGH(t,
		apiCall("GET", "", "", "{}"),
		apiCall("GET", "/issues/1", "", `{"number":1,"title":"Same"}`),
	)
	var output bytes.Buffer
	if err := run([]string{"push", path, "--repo=owner/repo"}, &output, command); err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 || fileText(t, path) != input {
		t.Fatal("unchanged issue should produce no writes or output")
	}
}

func TestPullAuthErrorLeavesOutputIntact(t *testing.T) {
	const input = "- number: 1\n"
	path := issueFile(t, input)
	failed := apiCall("GET", "", "", "")
	failed.err = errors.New("gh: run gh auth login")
	err := run([]string{"pull", path, "--repo=owner/repo"}, &bytes.Buffer{}, fakeGH(t, failed))
	if !errors.Is(err, failed.err) || fileText(t, path) != input {
		t.Fatalf("unexpected result after auth failure: %v", err)
	}
}
