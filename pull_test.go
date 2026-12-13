package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPullPreservesPlan(t *testing.T) {
	block := renderStackBlock([]int{3, 2})
	const plan = `# release plan
- id: root
  number: 1
  title: Old root
  milestone: gone
  stacked_prs: [b, a]
- title: Not created yet
- number: 99
  title: Closed elsewhere
- id: b
  number: 3
  parent: root
  title: Old B
  project:
    owner: org
    number: 4
    fields:
      Version: "1.0"
- id: a
  number: 2 # keep
  parent: root
  title: Old A
`
	list := apiCall("GET", "/issues?state=open&per_page=100", "", jsonText(t, [][]fields{{
		{"number": 1, "title": "Root", "body": "intro\n\n" + block, "labels": []fields{{"name": "plan"}}},
		{"number": 2, "title": "A", "body": nil, "milestone": fields{"number": 7, "title": "v1"}},
		{"number": 3, "title": "B", "body": "b"},
		{"number": 5, "title": "Extra", "body": "x"},
	}}), "--paginate", "--slurp")
	path := issueFile(t, plan)
	if err := run([]string{"pull", "--repo=owner/repo", path}, &bytes.Buffer{}, fakeGH(t, apiCall("GET", "", "", "{}"), list)); err != nil {
		t.Fatal(err)
	}
	output := fileText(t, path)
	for _, fragment := range []string{
		"# release plan", "id: root", "stacked_prs: [b, a]", "title: Root", "body: intro", "labels: [plan]",
		"id: b", "parent: root", "owner: org", "Version: \"1.0\"", "title: B", "body: b",
		"id: a", "title: A", "milestone: v1", "# keep", "- title: Not created yet", "number: 99",
		"title: Closed elsewhere", "number: 5", "title: Extra",
	} {
		if !strings.Contains(output, fragment) {
			t.Errorf("missing %q in:\n%s", fragment, output)
		}
	}
	for _, fragment := range []string{"gh-sync-issues:stacked-prs", "Old ", "gone"} {
		if strings.Contains(output, fragment) {
			t.Errorf("unexpected %q in:\n%s", fragment, output)
		}
	}
	order := []string{"id: root", "Not created yet", "number: 99", "id: b", "id: a", "number: 5"}
	last := -1
	for _, fragment := range order {
		at := strings.Index(output, fragment)
		if at <= last {
			t.Errorf("%q out of order in:\n%s", fragment, output)
		}
		last = at
	}
	// The pulled plan is still a valid push input that references the same issues.
	if _, issues, err := readIssues([]byte(output)); err != nil || issues[0].id != "root" || issues[3].project == nil {
		t.Fatalf("pulled plan is not a valid plan: %v", err)
	}

	// A file without plan fields is still replaced by the exported issues.
	legacy := issueFile(t, "- title: stale\n")
	list.response = `[[{"number":9,"title":"Nine"}]]`
	if err := run([]string{"pull", "--repo=owner/repo", legacy}, &bytes.Buffer{}, fakeGH(t, apiCall("GET", "", "", "{}"), list)); err != nil {
		t.Fatal(err)
	}
	if text := fileText(t, legacy); strings.Contains(text, "stale") || !strings.Contains(text, "number: 9") {
		t.Fatalf("legacy pull = %q", text)
	}
}
