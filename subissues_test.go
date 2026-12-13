package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestSubIssueSync(t *testing.T) {
	const input = "- {id: child, parent: root, title: Child}\n- {id: root, title: Root}\n"
	path := issueFile(t, input)
	var out bytes.Buffer
	args := []string{"push", "--repo=owner/repo", path}
	if err := run(append(args, "-n"), &out, fakeGH(t, apiCall("GET", "", "", "{}"))); err != nil ||
		!strings.Contains(out.String(), "Link child as a sub-issue of root (dry run)") || fileText(t, path) != input {
		t.Fatalf("preview output %q, error %v", out.String(), err)
	}
	failed := apiCall("POST", "/issues/2/sub_issues", `{"replace_parent":false,"sub_issue_id":9876543210}`, "")
	failed.err = errors.New("gh: temporary failure")
	err := run(args, &out, fakeGH(t,
		apiCall("GET", "", "", "{}"),
		apiCall("POST", "/issues", `{"title":"Child"}`, `{"number":1}`),
		apiCall("POST", "/issues", `{"title":"Root"}`, `{"number":2}`),
		apiCall("GET", "/issues/1", "", `{"number":1,"id":9876543210}`), failed))
	if !errors.Is(err, failed.err) || !strings.Contains(err.Error(), "Link child (#1) as a sub-issue of root (#2)") ||
		!strings.Contains(fileText(t, path), "number: 1") || !strings.Contains(fileText(t, path), "number: 2") {
		t.Fatalf("unexpected failure result: %v, %s", err, fileText(t, path))
	}
	child := apiCall("GET", "/issues/1", "", `{"number":1,"id":9876543210,"title":"Child","parent_issue_url":"https://api.github.com/repos/owner/repo/issues/2"}`)
	root := apiCall("GET", "/issues/2", "", `{"number":2,"title":"Root"}`)
	if err := run(args, &out, fakeGH(t, apiCall("GET", "", "", "{}"), child, child, root)); err != nil {
		t.Fatal(err)
	}
	child.response = strings.ReplaceAll(child.response, "/issues/2", "/issues/3")
	if err := run(args, &out, fakeGH(t, apiCall("GET", "", "", "{}"), child)); err == nil ||
		!strings.Contains(err.Error(), "different parent") {
		t.Fatalf("existing different parent: %v", err)
	}
}
