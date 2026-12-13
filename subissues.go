package main

import (
	"fmt"
	"strings"
)

func prepareSubIssues(client githubClient, issues []inputIssue) ([]issueOperation, error) {
	byID := indexIssueIDs(issues)
	var operations []issueOperation
	for i := range issues {
		child := &issues[i]
		if child.parent == "" {
			continue
		}
		parent := byID[child.parent]
		var childID int64
		if child.number != 0 {
			current, err := client.get(child.number)
			if err != nil {
				return nil, err
			}
			expected := fmt.Sprintf("https://api.github.com/%s/issues/%d", client.repo, parent.number)
			if strings.EqualFold(current.ParentURL, expected) {
				continue
			}
			if current.ParentURL != "" {
				return nil, fmt.Errorf("%s already has a different parent: %s", child.reference(i), current.ParentURL)
			}
			childID = current.ID
		}
		operations = append(operations, issueOperation{
			describe: func() string {
				return fmt.Sprintf("Link %s as a sub-issue of %s", child.reference(i), parent.reference(0))
			},
			apply: func() error {
				id := childID
				if id == 0 {
					current, err := client.get(child.number)
					if err != nil {
						return err
					}
					id = current.ID
				}
				if id <= 0 {
					return fmt.Errorf("GitHub did not return an ID for issue #%d", child.number)
				}
				_, err := client.api("POST", fmt.Sprintf("/issues/%d/sub_issues", parent.number),
					fields{"sub_issue_id": id, "replace_parent": false})
				return err
			},
		})
	}
	return operations, nil
}
