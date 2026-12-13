package main

import (
	"fmt"
	"strings"
)

type issueOperation struct {
	describe func() string
	apply    func() error
}

func describeOperations(operations []issueOperation) []string {
	descriptions := make([]string, 0, len(operations))
	for _, operation := range operations {
		descriptions = append(descriptions, operation.describe())
	}
	return descriptions
}

func indexIssueIDs(issues []inputIssue) map[string]*inputIssue {
	byID := make(map[string]*inputIssue, len(issues))
	for i := range issues {
		if issues[i].id != "" {
			byID[issues[i].id] = &issues[i]
		}
	}
	return byID
}

func validateIssuePlan(issues []inputIssue) error {
	byID := indexIssueIDs(issues)
	seenIDs := make(map[string]bool, len(byID))
	seenNumbers := make(map[int]string)
	for i, issue := range issues {
		if issue.id != "" {
			if seenIDs[issue.id] {
				return fmt.Errorf("duplicate issue ID %q", issue.id)
			}
			seenIDs[issue.id] = true
		}
		if issue.number != 0 {
			if previous, exists := seenNumbers[issue.number]; exists && (previous != "" || issue.id != "" || issue.parent != "" || issue.stack != nil) {
				return fmt.Errorf("issue #%d appears more than once in the plan", issue.number)
			}
			planEntry := issue.id
			if planEntry == "" && (issue.parent != "" || issue.stack != nil) {
				planEntry = issue.reference(i)
			}
			seenNumbers[issue.number] = planEntry
		}
		if issue.parent != "" && byID[issue.parent] == nil {
			return fmt.Errorf("%s references unknown parent %q", issue.reference(i), issue.parent)
		}
		seenChildren := make(map[string]bool, len(issue.stack))
		for _, childID := range issue.stack {
			child := byID[childID]
			if issue.id == "" || child == nil || child.parent != issue.id {
				return fmt.Errorf("%s: stacked_prs entry %q must reference a direct child", issue.reference(i), childID)
			}
			if seenChildren[childID] {
				return fmt.Errorf("%s: duplicate stacked_prs entry %q", issue.reference(i), childID)
			}
			seenChildren[childID] = true
		}
	}
	// Walk parent chains once. A previously completed chain cannot contain a cycle.
	visited := make(map[string]bool, len(byID))
	for _, issue := range issues {
		chain := make(map[string]bool)
		for id := issue.parent; id != "" && !visited[id]; id = byID[id].parent {
			if chain[id] {
				return fmt.Errorf("parent cycle involving issue ID %q", id)
			}
			chain[id] = true
		}
		for id := range chain {
			visited[id] = true
		}
	}
	return nil
}

func (issue inputIssue) reference(index int) string {
	if issue.number > 0 && issue.id != "" {
		return fmt.Sprintf("%s (#%d)", issue.id, issue.number)
	}
	if issue.number > 0 {
		return fmt.Sprintf("#%d", issue.number)
	}
	if issue.id != "" {
		return issue.id
	}
	return fmt.Sprintf("YAML entry %d", index+1)
}

func incompletePush(err error, created, pending []string) error {
	if len(created) == 0 {
		created = []string{"none"}
	}
	return fmt.Errorf("push stopped: %w\nCreated issues: %s\nIncomplete operations: %s",
		err, strings.Join(created, ", "), strings.Join(pending, ", "))
}
