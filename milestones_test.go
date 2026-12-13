package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMilestoneSync(t *testing.T) {
	const input = "- number: 1\n  milestone: v1.2\n- number: 2\n  milestone: v1.2\n- title: New\n  milestone: v1.2\n"
	for _, action := range []string{"preview", "apply", "unknown"} {
		t.Run(action, func(t *testing.T) {
			path := issueFile(t, input)
			list := apiCall("GET", "/milestones?state=all&per_page=100", "", `[[],[{"number":7,"title":"v1.2"}]]`, "--paginate", "--slurp")
			calls := []ghCall{apiCall("GET", "", "", "{}"), list}
			if action == "unknown" {
				calls[1].response = "[[]]"
			} else {
				calls = append(calls, apiCall("GET", "/issues/1", "", `{"number":1,"milestone":{"number":7}}`),
					apiCall("GET", "/issues/2", "", `{"number":2}`))
				if action == "apply" {
					calls = append(calls, apiCall("PATCH", "/issues/2", `{"milestone":7}`, "{}"),
						apiCall("POST", "/issues", `{"milestone":7,"title":"New"}`, `{"number":3}`))
				}
			}
			var out bytes.Buffer
			args := []string{"push", "--repo=owner/repo", path}
			if action == "preview" {
				args = append(args, "-n")
			}
			err := run(args, &out, fakeGH(t, calls...))
			if action == "unknown" {
				if err == nil || !strings.Contains(err.Error(), "v1.2") || fileText(t, path) != input {
					t.Fatalf("unresolved milestone: %v", err)
				}
				return
			}
			if err != nil || strings.Count(out.String(), "milestone: v1.2") != 2 {
				t.Fatalf("push output %q, error %v", out.String(), err)
			}
			if action == "preview" && fileText(t, path) != input {
				t.Fatal("preview modified the input")
			}
		})
	}
}
