package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func jsonText(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestStackedPROrder(t *testing.T) {
	block := renderStackBlock([]int{3, 2})
	if !strings.Contains(block, "1. #3\n2. #2") {
		t.Fatalf("unexpected block %q", block)
	}
	args := []string{"push", "--repo=owner/repo"}
	link := `"parent_issue_url":"https://api.github.com/repos/owner/repo/issues/1"`
	child := func(number int) ghCall {
		return apiCall("GET", "/issues/"+string(rune('0'+number)), "", `{"id":`+string(rune('0'+number))+`,`+link+`}`)
	}

	// New plan: dry-run previews the order without writing, then push records it.
	const input = "- {id: root, title: Root, stacked_prs: [b, a]}\n- {id: a, parent: root, title: A}\n- {id: b, parent: root, title: B}\n"
	path := issueFile(t, input)
	var out bytes.Buffer
	if err := run(append(args, "-n", path), &out, fakeGH(t, apiCall("GET", "", "", "{}"))); err != nil ||
		!strings.Contains(out.String(), "Set the stacked PR order of root: b -> a (dry run)") || fileText(t, path) != input {
		t.Fatalf("preview output %q, error %v", out.String(), err)
	}
	bodyBlock := renderStackBlock([]int{3, 2})
	err := run(append(args, path), &out, fakeGH(t,
		apiCall("GET", "", "", "{}"),
		apiCall("POST", "/issues", `{"title":"Root"}`, `{"number":1}`),
		apiCall("POST", "/issues", `{"title":"A"}`, `{"number":2}`),
		apiCall("POST", "/issues", `{"title":"B"}`, `{"number":3}`),
		apiCall("GET", "/issues/2", "", `{"id":2}`),
		apiCall("POST", "/issues/1/sub_issues", `{"replace_parent":false,"sub_issue_id":2}`, "{}"),
		apiCall("GET", "/issues/3", "", `{"id":3}`),
		apiCall("POST", "/issues/1/sub_issues", `{"replace_parent":false,"sub_issue_id":3}`, "{}"),
		apiCall("GET", "/issues/1", "", `{"number":1,"body":null}`),
		apiCall("PATCH", "/issues/1", jsonText(t, fields{"body": bodyBlock}), "{}")))
	if err != nil {
		t.Fatal(err)
	}

	// Rerun with recorded numbers: existing text is kept, a stale order is rewritten, and a matching one is skipped.
	path = issueFile(t, "- {number: 1, id: root, body: Intro, stacked_prs: [b, a]}\n- {number: 2, id: a, parent: root}\n- {number: 3, id: b, parent: root}\n")
	stale := jsonText(t, fields{"body": "Intro\n\n" + renderStackBlock([]int{2, 3})})
	current := apiCall("GET", "/issues/1", "", stale)
	current.response = `{"number":1,"title":"Root","body":` + jsonText(t, "Intro\n\n"+renderStackBlock([]int{2, 3})) + `}`
	updated := "Intro\n\n" + bodyBlock
	if err := run(append(args, path), &out, fakeGH(t, apiCall("GET", "", "", "{}"), child(2), child(3),
		current, current, child(2), child(3), current,
		apiCall("PATCH", "/issues/1", jsonText(t, fields{"body": updated}), "{}"))); err != nil {
		t.Fatal(err)
	}
	same := apiCall("GET", "/issues/1", "", `{"number":1,"body":`+jsonText(t, updated)+`}`)
	if err := run(append(args, path), &out, fakeGH(t, apiCall("GET", "", "", "{}"), child(2), child(3), same, same, child(2), child(3))); err != nil {
		t.Fatalf("matching order must not write: %v", err)
	}

	// An omitted key keeps the block while the body changes. An empty list removes it.
	path = issueFile(t, "- {number: 1, body: Changed}\n")
	kept := apiCall("GET", "/issues/1", "", `{"number":1,"body":`+jsonText(t, updated)+`}`)
	if err := run(append(args, path), &out, fakeGH(t, apiCall("GET", "", "", "{}"), kept,
		apiCall("PATCH", "/issues/1", jsonText(t, fields{"body": "Changed\n\n" + bodyBlock}), "{}"))); err != nil {
		t.Fatal(err)
	}
	path = issueFile(t, "- {number: 1, body: Intro, stacked_prs: []}\n")
	if err := run(append(args, path), &out, fakeGH(t, apiCall("GET", "", "", "{}"), kept, kept, kept,
		apiCall("PATCH", "/issues/1", `{"body":"Intro"}`, "{}"))); err != nil {
		t.Fatal(err)
	}
}
