package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func graphqlCall(t *testing.T, query string, variables fields, response string) ghCall {
	t.Helper()
	input, err := json.Marshal(fields{"query": query, "variables": variables})
	if err != nil {
		t.Fatal(err)
	}
	return ghCall{
		args:     []string{"api", "--hostname", "github.com", "--method", "POST", "graphql", "--input", "-"},
		input:    string(input),
		response: response,
	}
}

func TestProjectSync(t *testing.T) {
	const input = "- number: 1\n  project: {owner: acme, number: 42, fields: {Version: '1.2.0'}}\n" +
		"- number: 2\n  project: {owner: acme, number: 42, fields: {Version: '1.2.0'}}\n" +
		"- title: New\n  project: {owner: acme, number: 42, fields: {Version: '1.2.0'}}\n"
	projectResponse := func(dataType string) string {
		return `{"data":{"repositoryOwner":{"projectV2":{"id":"P1","fields":{"nodes":[{},{"id":"F1","name":"Version","dataType":"` + dataType + `"}]}}}}}`
	}
	project := func(dataType string) ghCall {
		return graphqlCall(t, projectQuery, fields{"owner": "acme", "number": 42}, projectResponse(dataType))
	}
	items := func(id, body string) ghCall {
		return graphqlCall(t, itemsQuery, fields{"id": id}, `{"data":{"node":{"projectItems":{"nodes":[`+body+`]}}}}`)
	}
	// Issue 1 is in the project without a value. Issue 2 already has the value.
	existing := func() []ghCall {
		return []ghCall{
			apiCall("GET", "/issues/1", "", `{"number":1,"node_id":"I1"}`),
			items("I1", `{"id":"IT1","project":{"id":"P1"},"fieldValues":{"nodes":[{}]}}`),
			apiCall("GET", "/issues/2", "", `{"number":2,"node_id":"I2"}`),
			items("I2", `{"id":"IT0","project":{"id":"OTHER"},"fieldValues":{"nodes":[]}},{"id":"IT2","project":{"id":"P1"},"fieldValues":{"nodes":[{"text":"1.2.0","field":{"id":"F1"}}]}}`),
		}
	}
	setField := func(item, text string) ghCall {
		return graphqlCall(t, setFieldQuery, fields{"project": "P1", "item": item, "field": "F1", "text": text}, `{"data":{}}`)
	}
	base := []ghCall{apiCall("GET", "", "", "{}"), project("TEXT")}

	t.Run("preview", func(t *testing.T) {
		path := issueFile(t, input)
		calls := append(append(base, existing()...), apiCall("GET", "/issues/1", "", `{"number":1}`), apiCall("GET", "/issues/2", "", `{"number":2}`))
		var out bytes.Buffer
		if err := run([]string{"push", "--repo=owner/repo", "-n", path}, &out, fakeGH(t, calls...)); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			`Set Version of #1 in project acme/42 to "1.2.0" (dry run).`,
			"Add YAML entry 3 to project acme/42 (dry run).",
			`Set Version of YAML entry 3 in project acme/42 to "1.2.0" (dry run).`,
		} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("missing %q in %s", want, out.String())
			}
		}
		if strings.Contains(out.String(), "#2 in project") || fileText(t, path) != input {
			t.Fatalf("unexpected preview %q", out.String())
		}
	})

	t.Run("partial failure reuses item", func(t *testing.T) {
		path := issueFile(t, input)
		failed := setField("IT3", "1.2.0")
		failed.response, failed.err = "", errors.New("gh: temporary failure")
		calls := append(append(base, existing()...),
			apiCall("GET", "/issues/1", "", `{"number":1}`), apiCall("GET", "/issues/2", "", `{"number":2}`),
			apiCall("POST", "/issues", `{"title":"New"}`, `{"number":3}`),
			setField("IT1", "1.2.0"),
			apiCall("GET", "/issues/3", "", `{"number":3,"node_id":"I3"}`),
			graphqlCall(t, addItemQuery, fields{"project": "P1", "content": "I3"}, `{"data":{"addProjectV2ItemById":{"item":{"id":"IT3"}}}}`),
			failed)
		err := run([]string{"push", "--repo=owner/repo", path}, &bytes.Buffer{}, fakeGH(t, calls...))
		if !errors.Is(err, failed.err) || !strings.Contains(err.Error(), `Set Version of #3 in project acme/42 to "1.2.0"`) ||
			strings.Contains(err.Error(), "Add #3") || !strings.Contains(fileText(t, path), "number: 3") {
			t.Fatalf("unexpected failure result: %v", err)
		}

		// The rerun finds the item and only sets the missing value.
		rerun := issueFile(t, "- number: 3\n  project: {owner: acme, number: 42, fields: {Version: '1.2.0'}}\n")
		calls = []ghCall{apiCall("GET", "", "", "{}"), project("TEXT"),
			apiCall("GET", "/issues/3", "", `{"number":3,"node_id":"I3"}`),
			items("I3", `{"id":"IT3","project":{"id":"P1"},"fieldValues":{"nodes":[]}}`),
			apiCall("GET", "/issues/3", "", `{"number":3}`), setField("IT3", "1.2.0")}
		if err := run([]string{"push", "--repo=owner/repo", rerun}, &bytes.Buffer{}, fakeGH(t, calls...)); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("invalid project fails before writing", func(t *testing.T) {
		path := issueFile(t, input)
		err := run([]string{"push", "--repo=owner/repo", path}, &bytes.Buffer{}, fakeGH(t, base[0], project("SINGLE_SELECT")))
		if err == nil || !strings.Contains(err.Error(), "expected TEXT") || fileText(t, path) != input {
			t.Fatalf("non-text field: %v", err)
		}
		missing := graphqlCall(t, projectQuery, fields{"owner": "acme", "number": 42}, `{"data":{"repositoryOwner":null}}`)
		err = run([]string{"push", "--repo=owner/repo", path}, &bytes.Buffer{}, fakeGH(t, base[0], missing))
		if err == nil || !strings.Contains(err.Error(), "acme/42 was not found") {
			t.Fatalf("missing project: %v", err)
		}
		bad := issueFile(t, "- title: A\n  project: {owner: acme, number: 42, fields: {Version: 1}}\n")
		if err := run([]string{"push", bad}, &bytes.Buffer{}, fakeGH(t)); err == nil || !strings.Contains(err.Error(), "text value") {
			t.Fatalf("non-text value: %v", err)
		}
	})
}
