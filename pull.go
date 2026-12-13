package main

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// planKeys are the YAML-only release plan fields that GitHub cannot supply.
var planKeys = []string{"id", "parent", "stacked_prs", "project"}

func hasPlanFields(input []byte) bool {
	var entries []map[string]any
	if yaml.Unmarshal(input, &entries) != nil {
		return false
	}
	for _, entry := range entries {
		for _, key := range planKeys {
			if _, ok := entry[key]; ok {
				return true
			}
		}
	}
	return false
}

// pullInto writes pulled issues to path. A file without plan fields is
// replaced as before. A file with a plan is merged: GitHub's regular fields
// replace the values of numbered entries, while order, unnumbered entries,
// entries absent from the pull, and plan fields stay as they are.
func pullInto(path string, pulled []exportedIssue) error {
	input, err := os.ReadFile(path)
	if err != nil || !hasPlanFields(input) {
		return writeYAML(path, pulled)
	}
	document, issues, err := readIssues(input)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	byNumber := make(map[int]exportedIssue, len(pulled))
	for _, issue := range pulled {
		issue.Body = withoutStackBlock(issue.Body)
		byNumber[issue.Number] = issue
	}
	listed := make(map[int]bool, len(issues))
	for _, issue := range issues {
		if current, ok := byNumber[issue.number]; ok {
			listed[issue.number] = true
			if err := mergeIssueNode(issue.node, current); err != nil {
				return err
			}
		}
	}
	root := document.Content[0]
	for _, issue := range pulled {
		if listed[issue.Number] {
			continue
		}
		var node yaml.Node
		issue.Body = withoutStackBlock(issue.Body)
		if err := node.Encode(issue); err != nil {
			return err
		}
		root.Content = append(root.Content, &node)
	}
	// Resolve symlinks so replacing the file leaves the symlink intact.
	if path, err = filepath.EvalSymlinks(path); err != nil {
		return err
	}
	return replaceInput(path, document)
}

// withoutStackBlock keeps the managed stacked PR block out of the exported
// body, because YAML records that order in stacked_prs.
func withoutStackBlock(body *string) *string {
	if body == nil {
		return nil
	}
	text, _, found := splitStackBlock(*body)
	if !found {
		return body
	}
	if text == "" {
		return nil
	}
	return &text
}

// mergeIssueNode replaces GitHub's regular fields in an entry and leaves every
// other key, and the position of existing keys, unchanged.
func mergeIssueNode(entry *yaml.Node, issue exportedIssue) error {
	var exported yaml.Node
	if err := exported.Encode(issue); err != nil {
		return err
	}
	for i := 0; i+1 < len(exported.Content); i += 2 {
		key, value := exported.Content[i], exported.Content[i+1]
		if key.Value == "number" {
			continue
		}
		position := -1
		for j := 0; j+1 < len(entry.Content); j += 2 {
			if entry.Content[j].Value == key.Value {
				position = j
			}
		}
		if position < 0 {
			entry.Content = append(entry.Content, key, value)
			continue
		}
		old := entry.Content[position+1]
		value.HeadComment, value.LineComment, value.FootComment = old.HeadComment, old.LineComment, old.FootComment
		entry.Content[position+1] = value
	}
	// Milestone is omitted from the export when GitHub has none.
	if issue.Milestone == "" {
		for j := 0; j+1 < len(entry.Content); j += 2 {
			if entry.Content[j].Value == "milestone" {
				entry.Content = append(entry.Content[:j], entry.Content[j+2:]...)
				break
			}
		}
	}
	return nil
}
