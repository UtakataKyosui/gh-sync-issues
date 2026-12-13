package main

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	stackStart = "<!-- gh-sync-issues:stacked-prs:start -->"
	stackEnd   = "<!-- gh-sync-issues:stacked-prs:end -->"
)

var stackBlockPattern = regexp.MustCompile(`(?s)(?:\r?\n\r?\n)?` + regexp.QuoteMeta(stackStart) + `.*?` + regexp.QuoteMeta(stackEnd))

// splitStackBlock separates the managed block from the rest of an issue body.
func splitStackBlock(body string) (text, block string, found bool) {
	location := stackBlockPattern.FindStringIndex(body)
	if location == nil {
		return body, "", false
	}
	block = strings.TrimLeft(body[location[0]:location[1]], "\r\n")
	return body[:location[0]] + body[location[1]:], block, true
}

func composeStackBody(text, block string) string {
	if text == "" {
		return block
	}
	return text + "\n\n" + block
}

func renderStackBlock(numbers []int) string {
	lines := []string{stackStart, "## Stacked PR order", "",
		"Implement these as stacked PRs in this order. Each PR builds on the previous one.", ""}
	for i, number := range numbers {
		lines = append(lines, fmt.Sprintf("%d. #%d", i+1, number))
	}
	return strings.Join(append(lines, stackEnd), "\n")
}

func prepareStackOrders(client githubClient, issues []inputIssue) ([]issueOperation, error) {
	byID := indexIssueIDs(issues)
	var operations []issueOperation
	for i := range issues {
		parent := &issues[i]
		if parent.stack == nil {
			continue
		}
		children := make([]*inputIssue, len(parent.stack))
		known := parent.number != 0
		for j, id := range parent.stack {
			children[j] = byID[id]
			known = known && children[j].number != 0
		}
		desired := func(body string) string {
			text, _, found := splitStackBlock(body)
			if len(children) == 0 {
				if !found {
					return body
				}
				return text
			}
			numbers := make([]int, len(children))
			for j, child := range children {
				numbers[j] = child.number
			}
			return composeStackBody(text, renderStackBlock(numbers))
		}
		if len(children) == 0 && parent.number == 0 {
			continue
		}
		if known {
			current, err := client.get(parent.number)
			if err != nil {
				return nil, err
			}
			body := ""
			if current.Body != nil {
				body = *current.Body
			}
			if desired(body) == body {
				continue
			}
		}
		operations = append(operations, issueOperation{
			describe: func() string {
				if len(children) == 0 {
					return fmt.Sprintf("Remove the stacked PR order from %s", parent.reference(i))
				}
				names := make([]string, len(children))
				for j, child := range children {
					names[j] = child.reference(0)
				}
				return fmt.Sprintf("Set the stacked PR order of %s: %s", parent.reference(i), strings.Join(names, " -> "))
			},
			apply: func() error {
				current, err := client.get(parent.number)
				if err != nil {
					return err
				}
				body := ""
				if current.Body != nil {
					body = *current.Body
				}
				if updated := desired(body); updated != body {
					_, err = client.api("PATCH", fmt.Sprintf("/issues/%d", parent.number), fields{"body": updated})
				}
				return err
			},
		})
	}
	return operations, nil
}
