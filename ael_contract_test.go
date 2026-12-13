package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestAELCLIContract(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "gh-sync-issues")
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	// Every call goes through this fixture. Unknown commands and every write fail.
	fakeGH := `#!/bin/sh
case "$*" in
  "repo view --json nameWithOwner")
    printf '%s\n' '{"nameWithOwner":"example/project"}' ;;
  "api --hostname github.com --method GET repos/example/project")
    printf '%s\n' '{}' ;;
  "api --hostname github.com --method GET repos/example/project/issues?state=open&per_page=100 --paginate --slurp")
    printf '%s\n' '[[{"number":8,"title":"Existing","body":"first\nsecond","assignees":[{"login":"alice"}],"labels":[{"name":"bug"}]}]]' ;;
  "api --hostname github.com --method GET repos/example/project/issues/8")
    printf '%s\n' '{"number":8,"title":"Existing","body":"first\r\nsecond","assignees":[{"login":"alice"}],"labels":[{"name":"bug"}]}' ;;
  *)
    printf 'Unexpected gh command: %s\n' "$*" >&2
    exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(fakeGH), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	invoke := func(t *testing.T, args ...string) string {
		t.Helper()
		output, err := exec.Command(binary, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("CLI %v: %v\n%s", args, err, output)
		}
		return string(output)
	}

	t.Run("pull_yaml_round_trip", func(t *testing.T) {
		path := filepath.Join(dir, "export.yaml")
		invoke(t, "pull", path)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var issues []map[string]any
		if err := yaml.Unmarshal(data, &issues); err != nil {
			t.Fatal(err)
		}
		want := []map[string]any{{
			"number": 8, "title": "Existing", "body": "first\nsecond",
			"assignees": []any{"alice"}, "labels": []any{"bug"},
		}}
		if !reflect.DeepEqual(issues, want) {
			t.Fatalf("pull YAML = %#v, want %#v", issues, want)
		}
		if output := invoke(t, "push", "--repo", "example/project", path); output != "" {
			t.Fatalf("pushing unchanged exported YAML reported changes: %s", output)
		}
	})

	t.Run("dry_run_is_read_only", func(t *testing.T) {
		path := filepath.Join(dir, "edited.yaml")
		input := []byte(`# preserve this file byte for byte
- number: 8
  assignees: []
  labels: []
- title: New issue
  body: |-
    Line one.
    Line two.
  labels: [new-label]
`)
		if err := os.WriteFile(path, input, 0600); err != nil {
			t.Fatal(err)
		}
		for _, flag := range []string{"--dry-run", "-n"} {
			output := invoke(t, "push", path, "--repo", "example/project", flag)
			for _, fragment := range []string{"Not added (dry run).", "Not updated (dry run).", "assignees: []", "labels: []", "new-label"} {
				if !strings.Contains(output, fragment) {
					t.Errorf("%s output missing %q:\n%s", flag, fragment, output)
				}
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(data, input) {
				t.Fatalf("%s rewrote the input YAML:\n%s", flag, data)
			}
		}
	})
}
