package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type ghCommand func(input []byte, args ...string) ([]byte, error)

func gh(input []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("gh", args...)
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) != 0 {
		return nil, fmt.Errorf("%s: %w", strings.TrimSpace(string(exit.Stderr)), err)
	}
	return output, err
}

type githubClient struct {
	command ghCommand
	repo    string
}

var repoPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

func openGitHub(command ghCommand, repo string) (githubClient, error) {
	if repo == "" {
		data, err := command(nil, "repo", "view", "--json", "nameWithOwner")
		if err != nil {
			return githubClient{}, fmt.Errorf("resolving current repository: %w", err)
		}
		var result struct{ NameWithOwner string }
		if err := json.Unmarshal(data, &result); err != nil {
			return githubClient{}, fmt.Errorf("reading current repository: %w", err)
		}
		repo = result.NameWithOwner
	}
	if !repoPattern.MatchString(repo) {
		return githubClient{}, fmt.Errorf("invalid repository %q, expected OWNER/NAME", repo)
	}
	client := githubClient{command, "repos/" + repo}
	_, err := client.api("GET", "", nil)
	return client, err
}

func (client githubClient) api(method, path string, payload fields, options ...string) ([]byte, error) {
	endpoint := client.repo + path
	args := append([]string{"api", "--hostname", "github.com", "--method", method, endpoint}, options...)
	var input []byte
	if payload != nil {
		var err error
		input, err = json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		args = append(args, "--input", "-")
	}
	data, err := client.command(input, args...)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, endpoint, err)
	}
	return data, nil
}

type namedLabel struct{ Name string }

type githubIssue struct {
	ID        int64
	NodeID    string `json:"node_id"`
	ParentURL string `json:"parent_issue_url"`
	Number    int
	Title     string
	Body      *string
	Assignees []struct{ Login string }
	Labels    []namedLabel
	Milestone *githubMilestone
}

func (issue githubIssue) fields() fields {
	values := issue.export()
	result := fields{"title": values.Title, "body": nil, "assignees": values.Assignees, "labels": values.Labels}
	if values.Body != nil {
		result["body"] = *values.Body
	}
	if issue.Milestone != nil {
		result["milestone"] = issue.Milestone.Number
	}
	return result
}

type exportedIssue struct {
	Number    int
	Title     string
	Body      *string
	Assignees []string `yaml:",flow"`
	Labels    []string `yaml:",flow"`
	Milestone string   `yaml:",omitempty"`
}

func (issue githubIssue) export() exportedIssue {
	assignees := make([]string, 0, len(issue.Assignees))
	for _, user := range issue.Assignees {
		assignees = append(assignees, user.Login)
	}
	labels := make([]string, 0, len(issue.Labels))
	for _, label := range issue.Labels {
		labels = append(labels, label.Name)
	}
	result := exportedIssue{Number: issue.Number, Title: issue.Title, Body: issue.Body, Assignees: assignees, Labels: labels}
	if issue.Milestone != nil {
		result.Milestone = issue.Milestone.Title
	}
	return result
}

func listPages[T any](client githubClient, path string) ([][]T, error) {
	data, err := client.api("GET", path, nil, "--paginate", "--slurp")
	if err != nil {
		return nil, err
	}
	var pages [][]T
	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return pages, nil
}

func (client githubClient) list() ([]exportedIssue, error) {
	pages, err := listPages[githubIssue](client, "/issues?state=open&per_page=100")
	if err != nil {
		return nil, err
	}
	issues := []exportedIssue{}
	for _, page := range pages {
		for _, issue := range page {
			issues = append(issues, issue.export())
		}
	}
	return issues, nil
}

func (client githubClient) get(number int) (githubIssue, error) {
	var issue githubIssue
	data, err := client.api("GET", fmt.Sprintf("/issues/%d", number), nil)
	if err != nil {
		return issue, err
	}
	if err := json.Unmarshal(data, &issue); err != nil {
		return issue, fmt.Errorf("reading issue #%d: %w", number, err)
	}
	return issue, nil
}

func (client githubClient) save(number int, payload fields) (int, error) {
	if labels, ok := payload["labels"].([]string); ok && len(labels) != 0 {
		if err := client.ensureLabels(labels); err != nil {
			return 0, err
		}
	}
	if number != 0 {
		_, err := client.api("PATCH", fmt.Sprintf("/issues/%d", number), payload)
		return number, err
	}
	data, err := client.api("POST", "/issues", payload)
	if err != nil {
		return 0, err
	}
	var created githubIssue
	if err := json.Unmarshal(data, &created); err != nil {
		return 0, fmt.Errorf("reading created issue: %w", err)
	}
	if created.Number <= 0 {
		return 0, fmt.Errorf("GitHub did not return a number for the created issue")
	}
	return created.Number, nil
}

func (client githubClient) ensureLabels(labels []string) error {
	pages, err := listPages[namedLabel](client, "/labels?per_page=100")
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, page := range pages {
		for _, label := range page {
			known[strings.ToLower(label.Name)] = true
		}
	}
	for _, label := range labels {
		name := strings.ToLower(label)
		if known[name] {
			continue
		}
		if _, err := client.api("POST", "/labels", fields{"name": label}); err != nil {
			return err
		}
		known[name] = true
	}
	return nil
}
