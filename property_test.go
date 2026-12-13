package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Property tests use a fixed seed and iteration count so failures reproduce.
// Each failure message prints the iteration and seed to replay it.
const propertyIterations = 300

func propertyRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// planEntry is a generated YAML plan entry.
type planEntry struct {
	id, parent string
	number     int
	stack      []string // nil means no stacked_prs key
	project    bool
	title      string
}

// randomPlan builds a valid plan: unique ids and numbers, parents that point
// at earlier entries (so no cycles), and stacked_prs that are a permutation of
// a subset of the entry's direct children. Entry 0 always has an id.
func randomPlan(r *rand.Rand) []planEntry {
	n := 2 + r.IntN(9)
	numbers := r.Perm(200)
	entries := make([]planEntry, n)
	var ids []string
	for i := range entries {
		e := &entries[i]
		e.title = fmt.Sprintf("Issue %d", i)
		if i == 0 || r.IntN(10) < 7 {
			e.id = fmt.Sprintf("e%d", i)
		}
		if i > 0 && r.IntN(10) < 6 {
			e.parent = ids[r.IntN(len(ids))]
		}
		if r.IntN(10) < 6 {
			e.number = numbers[i] + 1
		}
		e.project = e.id != "" && r.IntN(4) == 0
		if e.id != "" {
			ids = append(ids, e.id)
		}
	}
	for i := range entries {
		if entries[i].id == "" || r.IntN(10) < 4 {
			continue
		}
		var children []string
		for _, c := range entries {
			if c.parent == entries[i].id && c.id != "" {
				children = append(children, c.id)
			}
		}
		r.Shuffle(len(children), func(a, b int) { children[a], children[b] = children[b], children[a] })
		entries[i].stack = children[:r.IntN(len(children)+1)]
	}
	return entries
}

func (e planEntry) issue() inputIssue {
	return inputIssue{id: e.id, parent: e.parent, number: e.number, stack: append([]string(nil), e.stack...), fields: fields{"title": e.title}}
}

func planIssues(entries []planEntry) []inputIssue {
	issues := make([]inputIssue, len(entries))
	for i, e := range entries {
		issues[i] = e.issue()
		if e.stack == nil {
			issues[i].stack = nil
		}
	}
	return issues
}

func (e planEntry) yaml() string {
	var b strings.Builder
	prefix := "- "
	line := func(format string, args ...any) {
		fmt.Fprintf(&b, prefix+format+"\n", args...)
		prefix = "  "
	}
	if e.id != "" {
		line("id: %s", e.id)
	}
	if e.number != 0 {
		line("number: %d", e.number)
	}
	if e.parent != "" {
		line("parent: %s", e.parent)
	}
	if e.stack != nil {
		line("stacked_prs: [%s]", strings.Join(e.stack, ", "))
	}
	line("title: %q", e.title)
	if e.project {
		line("project:\n    owner: org\n    number: 4\n    fields:\n      Version: \"1.0\"")
	}
	return b.String()
}

func TestPropertyPlanValidation(t *testing.T) {
	for i := 0; i < propertyIterations; i++ {
		seed := uint64(1000 + i)
		r := propertyRand(seed)
		entries := planIssues(randomPlan(r))
		if err := validateIssuePlan(entries); err != nil {
			t.Fatalf("iteration %d (seed %d): valid plan rejected: %v", i, seed, err)
		}

		clone := func() []inputIssue {
			c := make([]inputIssue, len(entries))
			copy(c, entries)
			for j := range c {
				c[j].stack = append([]string(nil), entries[j].stack...)
				if entries[j].stack == nil {
					c[j].stack = nil
				}
			}
			return c
		}
		expect := func(name string, plan []inputIssue, want string) {
			t.Helper()
			err := validateIssuePlan(plan)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("iteration %d (seed %d): %s: error = %v, want %q", i, seed, name, err, want)
			}
		}

		// Duplicate id: append an unnumbered copy of an entry that has an id.
		plan := clone()
		from := r.IntN(len(plan))
		for plan[from].id == "" {
			from = r.IntN(len(plan))
		}
		duplicate := plan[from]
		duplicate.number = 0
		plan = append(plan, duplicate)
		expect("duplicate id", plan, "duplicate issue ID")

		// Parent cycle: point the top of a parent chain at one of its descendants.
		plan = clone()
		byID := indexIssueIDs(plan)
		leaf := r.IntN(len(plan))
		for plan[leaf].id == "" {
			leaf = r.IntN(len(plan))
		}
		top := &plan[leaf]
		for top.parent != "" {
			top = byID[top.parent]
		}
		top.parent = plan[leaf].id // may be a self cycle when the leaf is the top
		expect("parent cycle", plan, "parent cycle")

		// Non-child in stacked_prs: an id that is not a direct child.
		plan = clone()
		owner := r.IntN(len(plan))
		for plan[owner].id == "" {
			owner = r.IntN(len(plan))
		}
		var nonChild string
		for _, c := range plan {
			if c.id != "" && c.parent != plan[owner].id {
				nonChild = c.id
				break
			}
		}
		if nonChild == "" {
			nonChild = "unknown-id"
		}
		plan[owner].stack = append(plan[owner].stack, nonChild)
		expect("non-child stack entry", plan, "must reference a direct child")

		// Duplicate in stacked_prs: repeat an existing entry.
		plan = clone()
		for j := range plan {
			if len(plan[j].stack) > 0 {
				plan[j].stack = append(plan[j].stack, plan[j].stack[r.IntN(len(plan[j].stack))])
				expect("duplicate stack entry", plan, "duplicate stacked_prs")
				break
			}
		}
	}
}

func randomText(r *rand.Rand, alphabet []string, max int) string {
	var b strings.Builder
	for n := r.IntN(max + 1); n > 0; n-- {
		b.WriteString(alphabet[r.IntN(len(alphabet))])
	}
	return b.String()
}

// bodyAlphabet deliberately has no bare "\r". A body that ends in a lone CR
// followed by the "\n\n" separator is ambiguous with a "\r\n\n" separator, so
// splitStackBlock consumes the CR (known limitation, reported in the PR).
var bodyAlphabet = []string{"a", "Z", " ", "\n", "\n\n", "\r\n", "#", "<", "-", "1. ", "<!-- other -->", "日本"}

func randomOrder(r *rand.Rand) []int {
	order := make([]int, 1+r.IntN(6))
	for i := range order {
		order[i] = 1 + r.IntN(500)
	}
	return order
}

// applyStackOrder mirrors what prepareStackOrders writes for a given body.
func applyStackOrder(body string, order []int) string {
	text, _, _ := splitStackBlock(body)
	if len(order) == 0 {
		return text
	}
	return composeStackBody(text, renderStackBlock(order))
}

func TestPropertyStackBlock(t *testing.T) {
	for i := 0; i < propertyIterations; i++ {
		seed := uint64(2000 + i)
		r := propertyRand(seed)
		text := randomText(r, bodyAlphabet, 12)
		order := randomOrder(r)
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("iteration %d (seed %d), text %q order %v: %s", i, seed, text, order, fmt.Sprintf(format, args...))
		}

		once := applyStackOrder(text, order)
		if twice := applyStackOrder(once, order); twice != once {
			fail("not idempotent:\nonce  %q\ntwice %q", once, twice)
		}
		if got := strings.Count(once, stackStart); got != 1 || strings.Count(once, stackEnd) != 1 {
			fail("want exactly one managed block, got %d in %q", got, once)
		}
		if got, block, found := splitStackBlock(once); !found || got != text || block != renderStackBlock(order) {
			fail("split = (%q, %q, %v), want original text and rendered block", got, block, found)
		}

		// Changing the order replaces the block and keeps the surrounding text.
		other := randomOrder(r)
		changed := applyStackOrder(once, other)
		if want := applyStackOrder(text, other); changed != want || strings.Count(changed, stackStart) != 1 {
			fail("reorder to %v = %q, want %q", other, changed, want)
		}

		// An empty order removes the block and restores the text.
		if removed := applyStackOrder(once, nil); removed != text || strings.Contains(removed, stackStart) {
			fail("removal = %q, want %q", removed, text)
		}
		if untouched := applyStackOrder(text, nil); untouched != text {
			fail("removal on body without block = %q", untouched)
		}
	}
}

func randomPulled(r *rand.Rand, entries []planEntry) []exportedIssue {
	var pulled []exportedIssue
	used := map[int]bool{}
	for _, e := range entries {
		used[e.number] = true
		if e.number != 0 && r.IntN(10) < 7 {
			pulled = append(pulled, randomExported(r, e.number))
		}
	}
	for n := r.IntN(4); n > 0; n-- {
		number := 300 + r.IntN(200)
		if used[number] {
			continue
		}
		used[number] = true
		pulled = append(pulled, randomExported(r, number))
	}
	r.Shuffle(len(pulled), func(a, b int) { pulled[a], pulled[b] = pulled[b], pulled[a] })
	return pulled
}

var titleAlphabet = []string{"a", "B", " ", ": ", " #", "'", "\"", "- ", "[x]", "{", "日本", "0", "yes", "~"}

func randomExported(r *rand.Rand, number int) exportedIssue {
	issue := exportedIssue{Number: number, Title: "T" + randomText(r, titleAlphabet, 6), Assignees: []string{}, Labels: []string{}}
	switch r.IntN(3) {
	case 0: // null body
	case 1:
		body := randomText(r, bodyAlphabet, 8)
		issue.Body = &body
	default:
		body := applyStackOrder(randomText(r, bodyAlphabet, 8), randomOrder(r))
		issue.Body = &body
	}
	for n := r.IntN(3); n > 0; n-- {
		issue.Labels = append(issue.Labels, fmt.Sprintf("label-%d", r.IntN(5)))
	}
	if r.IntN(3) == 0 {
		issue.Assignees = append(issue.Assignees, "octocat")
	}
	if r.IntN(3) == 0 {
		issue.Milestone = fmt.Sprintf("v%d", r.IntN(4))
	}
	return issue
}

func readPlanMaps(t *testing.T, text string) []map[string]any {
	t.Helper()
	var maps []map[string]any
	if err := yaml.Unmarshal([]byte(text), &maps); err != nil {
		t.Fatalf("output is not YAML: %v\n%s", err, text)
	}
	return maps
}

func TestPropertyPullMerge(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < propertyIterations; i++ {
		seed := uint64(3000 + i)
		r := propertyRand(seed)
		entries := randomPlan(r)
		var source strings.Builder
		for _, e := range entries {
			source.WriteString(e.yaml())
		}
		pulled := randomPulled(r, entries)
		fail := func(format string, args ...any) {
			t.Helper()
			t.Fatalf("iteration %d (seed %d): %s\nplan:\n%s", i, seed, fmt.Sprintf(format, args...), source.String())
		}

		path := filepath.Join(dir, fmt.Sprintf("plan-%d.yaml", i))
		if err := os.WriteFile(path, []byte(source.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		before := readPlanMaps(t, source.String())
		if err := pullInto(path, pulled); err != nil {
			fail("pull: %v", err)
		}
		firstBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		after := readPlanMaps(t, string(firstBytes))

		// The merged file is still a valid plan.
		if _, _, err := readIssues(firstBytes); err != nil {
			fail("merged plan rejected: %v\n%s", err, firstBytes)
		}

		byNumber := map[int]exportedIssue{}
		for _, p := range pulled {
			byNumber[p.Number] = p
		}
		listed := map[int]bool{}
		if len(after) < len(before) {
			fail("entries lost: %d -> %d\n%s", len(before), len(after), firstBytes)
		}
		for j, old := range before {
			got := after[j]
			number, _ := old["number"].(int)
			current, isPulled := byNumber[number]
			if number == 0 || !isPulled {
				// Unnumbered entries and entries absent from the pull are untouched.
				if !reflect.DeepEqual(old, got) {
					fail("entry %d changed although not pulled: %v -> %v", j, old, got)
				}
				continue
			}
			listed[number] = true
			for _, key := range planKeys {
				if !reflect.DeepEqual(old[key], got[key]) {
					fail("entry %d lost plan field %s: %v -> %v", j, key, old[key], got[key])
				}
			}
			if got["number"] != number || got["title"] != current.Title {
				fail("entry %d = %v, want number %d title %q", j, got, number, current.Title)
			}
		}

		// Unlisted pulled issues are appended in pulled order.
		var wantNew []int
		for _, p := range pulled {
			if !listed[p.Number] {
				wantNew = append(wantNew, p.Number)
			}
		}
		var gotNew []int
		for _, e := range after[len(before):] {
			gotNew = append(gotNew, e["number"].(int))
		}
		if !reflect.DeepEqual(wantNew, gotNew) {
			fail("appended %v, want %v", gotNew, wantNew)
		}

		// The managed block never leaks into the exported body.
		if strings.Contains(string(firstBytes), "gh-sync-issues:stacked-prs") {
			fail("stack block leaked into plan:\n%s", firstBytes)
		}

		// Pulling the same remote state again is a fixed point.
		if err := pullInto(path, pulled); err != nil {
			fail("second pull: %v", err)
		}
		secondBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(secondBytes) != string(firstBytes) {
			fail("second pull changed the file:\n--- first\n%s\n--- second\n%s", firstBytes, secondBytes)
		}
	}
}
