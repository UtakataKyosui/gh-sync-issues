package main

import "fmt"

type githubMilestone struct {
	Number int
	Title  string
}

func resolveMilestones(client githubClient, issues []inputIssue) error {
	var titles map[string][]int
	for i, issue := range issues {
		if issue.milestone == "" {
			continue
		}
		if titles == nil {
			pages, err := listPages[githubMilestone](client, "/milestones?state=all&per_page=100")
			if err != nil {
				return err
			}
			titles = make(map[string][]int)
			for _, milestones := range pages {
				for _, milestone := range milestones {
					titles[milestone.Title] = append(titles[milestone.Title], milestone.Number)
				}
			}
		}
		matches := titles[issue.milestone]
		if len(matches) == 0 {
			return fmt.Errorf("%s: milestone %q was not found", issue.reference(i), issue.milestone)
		}
		if len(matches) != 1 {
			return fmt.Errorf("%s: milestone %q is ambiguous", issue.reference(i), issue.milestone)
		}
		if matches[0] <= 0 {
			return fmt.Errorf("%s: GitHub returned an invalid number for milestone %q", issue.reference(i), issue.milestone)
		}
		issue.fields["milestone"] = matches[0]
	}
	return nil
}
