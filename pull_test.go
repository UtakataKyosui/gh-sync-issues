package main

import (
	"bytes"
	"path/filepath"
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

func TestPullIntoKeepsUnparseablePlan(t *testing.T) {
	const broken = "- id: root\n  title: [unclosed\n  stacked_prs: [a]\n"
	path := issueFile(t, broken)
	if err := pullInto(path, []exportedIssue{{Number: 1, Title: "Root"}}); err == nil {
		t.Fatal("expected an error for a plan that cannot be parsed")
	}
	if got := fileText(t, path); got != broken {
		t.Errorf("plan was modified:\n%s", got)
	}
}

func TestPullIntoWritesMissingAndEmptyFiles(t *testing.T) {
	pulled := []exportedIssue{{Number: 1, Title: "Root"}}
	for name, setup := range map[string]func(*testing.T) string{
		"empty":      func(t *testing.T) string { return issueFile(t, "") },
		"whitespace": func(t *testing.T) string { return issueFile(t, "\n  \n") },
		"missing": func(t *testing.T) string {
			return filepath.Join(t.TempDir(), "new.yaml")
		},
	} {
		t.Run(name, func(t *testing.T) {
			path := setup(t)
			if err := pullInto(path, pulled); err != nil {
				t.Fatal(err)
			}
			if got := fileText(t, path); !strings.Contains(got, "title: Root") {
				t.Errorf("issues were not written:\n%s", got)
			}
		})
	}
}

func TestPullClearsFieldsEmptiedOnGitHub(t *testing.T) {
	const plan = "- id: a\n  number: 1\n  title: A\n  body: old\n  assignees: [bob]\n  labels: [bug]\n  milestone: v1\n"
	path := issueFile(t, plan)
	if err := pullInto(path, []exportedIssue{{Number: 1, Title: "A", Assignees: []string{}, Labels: []string{}}}); err != nil {
		t.Fatal(err)
	}
	got := fileText(t, path)
	for _, stale := range []string{"old", "bob", "bug", "milestone"} {
		if strings.Contains(got, stale) {
			t.Errorf("stale %q kept in:\n%s", stale, got)
		}
	}
	for _, kept := range []string{"id: a", "assignees: []", "labels: []"} {
		if !strings.Contains(got, kept) {
			t.Errorf("missing %q in:\n%s", kept, got)
		}
	}
}
