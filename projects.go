package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// projectSpec is the validated project setting of one YAML issue.
type projectSpec struct {
	owner  string
	number int
	fields map[string]string
}

var projectOwnerPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?$`)

func readProject(value any) (*projectSpec, error) {
	values, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("project must be a mapping")
	}
	spec := &projectSpec{fields: map[string]string{}}
	for key, item := range values {
		switch key {
		case "owner":
			owner, ok := item.(string)
			if !ok || !projectOwnerPattern.MatchString(owner) {
				return nil, errors.New("project.owner must be a user or organization login")
			}
			spec.owner = owner
		case "number":
			number, ok := item.(int)
			if !ok || number <= 0 {
				return nil, errors.New("project.number must be a positive integer")
			}
			spec.number = number
		case "fields":
			fieldValues, ok := item.(map[string]any)
			if !ok {
				return nil, errors.New("project.fields must be a mapping of field names to text")
			}
			for name, text := range fieldValues {
				text, ok := text.(string)
				if !ok || strings.TrimSpace(name) == "" {
					return nil, fmt.Errorf("project.fields.%s must be a text value", name)
				}
				spec.fields[name] = text
			}
		default:
			return nil, fmt.Errorf("unknown project field %q", key)
		}
	}
	if spec.owner == "" || spec.number == 0 {
		return nil, errors.New("project requires owner and number")
	}
	return spec, nil
}

type projectField struct{ ID, Name, DataType string }

type projectInfo struct {
	ID     string
	Title  string
	Fields struct {
		PageInfo struct{ HasNextPage bool }
		Nodes    []projectField
	}
}

type projectItem struct {
	ID      string
	Project struct{ ID string }
	Values  struct {
		Nodes []struct {
			Text  string
			Field struct{ ID string }
		}
	} `json:"fieldValues"`
}

const (
	projectQuery  = `query($owner:String!,$number:Int!){repositoryOwner(login:$owner){... on ProjectV2Owner{projectV2(number:$number){id title fields(first:100){pageInfo{hasNextPage} nodes{... on ProjectV2FieldCommon{id name dataType}}}}}}}`
	itemsQuery    = `query($id:ID!){node(id:$id){... on Issue{projectItems(first:100){pageInfo{hasNextPage} nodes{id project{id} fieldValues(first:100){nodes{... on ProjectV2ItemFieldTextValue{text field{... on ProjectV2FieldCommon{id}}}}}}}}}}`
	addItemQuery  = `mutation($project:ID!,$content:ID!){addProjectV2ItemById(input:{projectId:$project,contentId:$content}){item{id}}}`
	setFieldQuery = `mutation($project:ID!,$item:ID!,$field:ID!,$text:String!){updateProjectV2ItemFieldValue(input:{projectId:$project,itemId:$item,fieldId:$field,value:{text:$text}}){projectV2Item{id}}}`
)

// graphql runs one GraphQL request and decodes its data payload into result.
func (client githubClient) graphql(query string, variables fields, result any) error {
	input, err := json.Marshal(fields{"query": query, "variables": variables})
	if err != nil {
		return err
	}
	data, err := client.command(input, "api", "--hostname", "github.com", "--method", "POST", "graphql", "--input", "-")
	if err != nil {
		return fmt.Errorf("POST graphql: %w", err)
	}
	var response struct {
		Data   json.RawMessage
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return fmt.Errorf("reading GraphQL response: %w", err)
	}
	if len(response.Errors) != 0 {
		return fmt.Errorf("GraphQL: %s", response.Errors[0].Message)
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal(response.Data, result)
}

func (client githubClient) project(owner string, number int) (projectInfo, error) {
	var result struct {
		RepositoryOwner *struct{ ProjectV2 *projectInfo }
	}
	if err := client.graphql(projectQuery, fields{"owner": owner, "number": number}, &result); err != nil {
		return projectInfo{}, err
	}
	if result.RepositoryOwner == nil || result.RepositoryOwner.ProjectV2 == nil {
		return projectInfo{}, fmt.Errorf("project %s/%d was not found", owner, number)
	}
	return *result.RepositoryOwner.ProjectV2, nil
}

func (client githubClient) projectItems(nodeID string) ([]projectItem, error) {
	var result struct {
		Node struct {
			ProjectItems struct {
				PageInfo struct{ HasNextPage bool }
				Nodes    []projectItem
			}
		}
	}
	if err := client.graphql(itemsQuery, fields{"id": nodeID}, &result); err != nil {
		return nil, err
	}
	if result.Node.ProjectItems.PageInfo.HasNextPage {
		return nil, errors.New("issue belongs to too many projects to inspect")
	}
	return result.Node.ProjectItems.Nodes, nil
}

// projectTarget tracks the project item of one issue between preparation and apply.
type projectTarget struct {
	issue  *inputIssue
	index  int
	spec   *projectSpec
	info   projectInfo
	nodeID string
	itemID string
}

func (target *projectTarget) label() string {
	return fmt.Sprintf("project %s/%d", target.spec.owner, target.spec.number)
}

// prepareProjects validates every project and field, then plans the missing
// item additions and text updates. It only reads from GitHub.
func prepareProjects(client githubClient, issues []inputIssue) ([]issueOperation, error) {
	type projectKey struct {
		owner  string
		number int
	}
	known := map[projectKey]projectInfo{}
	var operations []issueOperation
	for i := range issues {
		issue := &issues[i]
		spec := issue.project
		if spec == nil {
			continue
		}
		key := projectKey{spec.owner, spec.number}
		info, cached := known[key]
		if !cached {
			var err error
			if info, err = client.project(spec.owner, spec.number); err != nil {
				return nil, fmt.Errorf("%s: %w", issue.reference(i), err)
			}
			known[key] = info
		}
		target := &projectTarget{issue: issue, index: i, spec: spec, info: info}
		names := make([]string, 0, len(spec.fields))
		for name := range spec.fields {
			names = append(names, name)
		}
		sort.Strings(names)
		fieldIDs := make(map[string]string, len(names))
		for _, name := range names {
			id := ""
			for _, field := range info.Fields.Nodes {
				if field.Name == name {
					if field.DataType != "TEXT" {
						return nil, fmt.Errorf("%s: %s field %q is %s, expected TEXT", issue.reference(i), target.label(), name, field.DataType)
					}
					id = field.ID
				}
			}
			if id == "" {
				reason := "was not found"
				if info.Fields.PageInfo.HasNextPage {
					reason = "was not found in the first 100 fields"
				}
				return nil, fmt.Errorf("%s: %s field %q %s", issue.reference(i), target.label(), name, reason)
			}
			fieldIDs[name] = id
		}

		current := map[string]string{}
		if issue.number != 0 {
			github, err := client.get(issue.number)
			if err != nil {
				return nil, err
			}
			if github.NodeID == "" {
				return nil, fmt.Errorf("GitHub did not return a node ID for issue #%d", issue.number)
			}
			target.nodeID = github.NodeID
			items, err := client.projectItems(github.NodeID)
			if err != nil {
				return nil, err
			}
			for _, item := range items {
				if item.Project.ID != info.ID {
					continue
				}
				target.itemID = item.ID
				for _, value := range item.Values.Nodes {
					if value.Field.ID != "" {
						current[value.Field.ID] = value.Text
					}
				}
				break
			}
		}
		if target.itemID == "" {
			operations = append(operations, target.addOperation(client))
		}
		for _, name := range names {
			text := spec.fields[name]
			if previous, ok := current[fieldIDs[name]]; ok && target.itemID != "" && previous == text {
				continue
			}
			operations = append(operations, target.fieldOperation(client, name, fieldIDs[name], text))
		}
	}
	return operations, nil
}

func (target *projectTarget) addOperation(client githubClient) issueOperation {
	return issueOperation{
		describe: func() string {
			return fmt.Sprintf("Add %s to %s", target.issue.reference(target.index), target.label())
		},
		apply: func() error {
			nodeID := target.nodeID
			if nodeID == "" {
				github, err := client.get(target.issue.number)
				if err != nil {
					return err
				}
				if github.NodeID == "" {
					return fmt.Errorf("GitHub did not return a node ID for issue #%d", target.issue.number)
				}
				nodeID = github.NodeID
			}
			var result struct {
				AddProjectV2ItemById struct{ Item struct{ ID string } }
			}
			err := client.graphql(addItemQuery, fields{"project": target.info.ID, "content": nodeID}, &result)
			if err != nil {
				return err
			}
			target.itemID = result.AddProjectV2ItemById.Item.ID
			if target.itemID == "" {
				return fmt.Errorf("GitHub did not return a project item for issue #%d", target.issue.number)
			}
			return nil
		},
	}
}

func (target *projectTarget) fieldOperation(client githubClient, name, fieldID, text string) issueOperation {
	return issueOperation{
		describe: func() string {
			return fmt.Sprintf("Set %s of %s in %s to %q", name, target.issue.reference(target.index), target.label(), text)
		},
		apply: func() error {
			return client.graphql(setFieldQuery,
				fields{"project": target.info.ID, "item": target.itemID, "field": fieldID, "text": text}, nil)
		},
	}
}
