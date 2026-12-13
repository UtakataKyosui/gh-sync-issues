package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestIssuePlanValidation(t *testing.T) {
	cases := []struct{ name, input, errorText string }{
		{"duplicate ID", "- {id: a, title: A}\n- {id: a, title: B}", "duplicate issue ID"},
		{"missing parent", "- {id: a, parent: b, title: A}", "unknown parent"},
		{"cycle", "- {id: a, parent: b, title: A}\n- {id: b, parent: a, title: B}", "parent cycle"},
		{"non-child", "- {id: a, title: A, stacked_prs: [b]}\n- {id: b, title: B}", "direct child"},
		{"duplicate child", "- {id: a, title: A, stacked_prs: [b, b]}\n- {id: b, parent: a, title: B}", "duplicate stacked_prs"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := issueFile(t, tc.input)
			err := run([]string{"push", path}, &bytes.Buffer{}, fakeGH(t))
			if err == nil || !strings.Contains(err.Error(), tc.errorText) || fileText(t, path) != tc.input {
				t.Fatalf("push error = %v, want %q and unchanged input", err, tc.errorText)
			}
		})
	}
	_, issues, err := readIssues([]byte("- {id: child, parent: root, title: Child}\n- {id: root, title: Root, stacked_prs: [child]}"))
	if err != nil || len(issues) != 2 || issues[0].fields["parent"] != nil {
		t.Fatalf("unexpected result for forward reference: %v, %v", issues, err)
	}
}
