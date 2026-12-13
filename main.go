package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

type fields map[string]any

func main() {
	if err := run(os.Args[1:], os.Stdout, gh); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, command ghCommand) error {
	const usage = "Usage: gh sync-issues <pull|push> [options] FILE"
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(out, usage)
		return nil
	}
	action := args[0]
	if action != "pull" && action != "push" {
		return fmt.Errorf("unknown command %q\n%s", action, usage)
	}

	flags := pflag.NewFlagSet(action, pflag.ContinueOnError)
	flags.SetOutput(out)
	flags.Usage = func() {
		fmt.Fprintf(out, "Usage: gh sync-issues %s [options] FILE\n", action)
		flags.PrintDefaults()
	}
	repo := flags.String("repo", "", "Repository as OWNER/NAME (defaults to the current repository)")
	dryRun, updateInput := false, true
	if action == "push" {
		flags.BoolVarP(&dryRun, "dry-run", "n", false, "Show changes without writing to GitHub or the input file")
		flags.BoolVar(&updateInput, "update-input", true, "Record created issue numbers in the input file")
		flags.Var(noUpdateInput{&updateInput}, "no-update-input", "Leave the input file unchanged")
		flags.Lookup("no-update-input").NoOptDefVal = "true"
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("%s requires exactly one YAML filename", action)
	}
	path := flags.Arg(0)

	if action == "pull" {
		client, err := openGitHub(command, *repo)
		if err != nil {
			return err
		}
		issues, err := client.list()
		if err != nil {
			return err
		}
		return writeYAML(path, issues)
	}

	input, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	document, issues, err := readIssues(input)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if updateInput && !dryRun {
		// Resolve symlinks so replacing the file leaves the symlink intact.
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
	}
	client, err := openGitHub(command, *repo)
	if err != nil {
		return err
	}
	return push(client, out, path, document, issues, dryRun, updateInput)
}

type noUpdateInput struct{ target *bool }

func (flag noUpdateInput) String() string { return "false" }
func (flag noUpdateInput) Type() string   { return "bool" }
func (flag noUpdateInput) Set(value string) error {
	disable, err := strconv.ParseBool(value)
	if err == nil {
		*flag.target = !disable
	}
	return err
}

type inputIssue struct {
	number    int
	node      *yaml.Node
	fields    fields
	id        string
	parent    string
	stack     []string
	milestone string
	project   *projectSpec
}

func readIssues(input []byte) (*yaml.Node, []inputIssue, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(input))
	var document, extra yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return nil, nil, fmt.Errorf("expected a YAML sequence: %w", err)
	}
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, nil, errors.New("expected a single YAML document")
	}
	root := document.Content[0]
	if root.Kind != yaml.SequenceNode {
		return nil, nil, errors.New("expected a YAML sequence of issues")
	}
	issues := make([]inputIssue, 0, len(root.Content))
	for index, node := range root.Content {
		issue, err := readIssue(node)
		if err != nil {
			return nil, nil, fmt.Errorf("issue %d: %w", index+1, err)
		}
		issues = append(issues, issue)
	}
	if err := validateIssuePlan(issues); err != nil {
		return nil, nil, err
	}
	return &document, issues, nil
}

func readIssue(node *yaml.Node) (inputIssue, error) {
	issue := inputIssue{node: node, fields: fields{}}
	if node.Kind != yaml.MappingNode {
		return issue, errors.New("expected a mapping")
	}
	var values map[string]any
	if err := node.Decode(&values); err != nil {
		return issue, err
	}
	if value, ok := values["number"]; ok {
		number, err := strconv.Atoi(fmt.Sprint(value))
		if err != nil || number <= 0 {
			return issue, errors.New("number must be a positive integer")
		}
		issue.number = number
	}

	for key, value := range values {
		switch key {
		case "number":
		case "milestone":
			name, ok := value.(string)
			if !ok || strings.TrimSpace(name) == "" {
				return issue, errors.New("milestone must be a non-empty title")
			}
			issue.milestone = name
		case "project":
			spec, err := readProject(value)
			if err != nil {
				return issue, err
			}
			issue.project = spec
		case "id", "parent":
			name, ok := value.(string)
			if !ok || strings.TrimSpace(name) == "" {
				return issue, fmt.Errorf("%s must be a non-empty string", key)
			}
			if key == "id" {
				issue.id = name
			} else {
				issue.parent = name
			}
		case "stacked_prs":
			list, ok := value.([]any)
			if !ok {
				return issue, errors.New("stacked_prs must be a sequence of IDs")
			}
			issue.stack = make([]string, 0, len(list))
			for _, item := range list {
				id, ok := item.(string)
				if !ok || strings.TrimSpace(id) == "" {
					return issue, errors.New("stacked_prs must contain only non-empty string IDs")
				}
				issue.stack = append(issue.stack, id)
			}
		case "title", "body":
			if _, ok := value.(string); !ok && value != nil {
				return issue, fmt.Errorf("%s must be a string", key)
			}
			issue.fields[key] = value
		case "labels", "assignees":
			if value == nil {
				issue.fields[key] = nil
				continue
			}
			items, ok := value.([]any)
			if !ok {
				return issue, fmt.Errorf("%s must be a sequence of strings", key)
			}
			names := make([]string, 0, len(items))
			for _, item := range items {
				name, ok := item.(string)
				if !ok {
					return issue, fmt.Errorf("%s must contain only strings", key)
				}
				names = append(names, name)
			}
			issue.fields[key] = names
		default:
			if issue.number == 0 {
				return issue, fmt.Errorf("unknown field %q", key)
			}
		}
	}
	if issue.number == 0 && issue.fields["title"] == nil {
		return issue, errors.New("all new issues must have a title")
	}
	return issue, nil
}

func changesFor(wanted, current fields) fields {
	changes := fields{}
	for key, value := range wanted {
		old := current[key]
		if text, ok := value.(string); ok {
			if previous, ok := old.(string); ok &&
				strings.ReplaceAll(text, "\r\n", "\n") == strings.ReplaceAll(previous, "\r\n", "\n") {
				continue
			}
		}
		if !reflect.DeepEqual(value, old) {
			changes[key] = value
		}
	}
	return changes
}

func push(client githubClient, out io.Writer, path string, document *yaml.Node, issues []inputIssue, dryRun, updateInput bool) error {
	if err := resolveMilestones(client, issues); err != nil {
		return err
	}
	related, err := prepareSubIssues(client, issues)
	if err != nil {
		return err
	}
	stackOrders, err := prepareStackOrders(client, issues)
	if err != nil {
		return err
	}
	related = append(related, stackOrders...)
	projectOperations, err := prepareProjects(client, issues)
	if err != nil {
		return err
	}
	related = append(related, projectOperations...)
	var created []string
	for i := range issues {
		issue := &issues[i]
		wasNew := issue.number == 0
		err := pushIssue(client, out, path, document, issue, dryRun, updateInput)
		if wasNew && issue.number != 0 {
			created = append(created, issue.reference(i))
		}
		if err != nil {
			pending := []string{"sync " + issue.reference(i)}
			for j := i + 1; j < len(issues); j++ {
				pending = append(pending, "sync "+issues[j].reference(j))
			}
			return incompletePush(err, created, append(pending, describeOperations(related)...))
		}
	}
	for i, operation := range related {
		if dryRun {
			fmt.Fprintf(out, "%s (dry run).\n", operation.describe())
			continue
		}
		if err := operation.apply(); err != nil {
			return incompletePush(err, created, describeOperations(related[i:]))
		}
		fmt.Fprintln(out, operation.describe()+".")
	}
	return nil
}

func pushIssue(client githubClient, out io.Writer, path string, document *yaml.Node, issue *inputIssue, dryRun, updateInput bool) error {
	payload := issue.fields
	if issue.number != 0 {
		current, err := client.get(issue.number)
		if err != nil {
			return err
		}
		currentFields := current.fields()
		managedBlock := ""
		if body, ok := currentFields["body"].(string); ok {
			if text, block, found := splitStackBlock(body); found {
				managedBlock = block
				currentFields["body"] = nil
				if text != "" {
					currentFields["body"] = text
				}
			}
		}
		payload = changesFor(payload, currentFields)
		if text, changed := payload["body"]; changed && managedBlock != "" {
			bodyText, _ := text.(string)
			payload["body"] = composeStackBody(bodyText, managedBlock)
		}
		if len(payload) == 0 {
			return nil
		}
		fmt.Fprintf(out, "=== Updating existing issue (#%d) ===\nChanges:\n", issue.number)
	} else {
		if issue.id != "" {
			fmt.Fprintf(out, "=== Adding new issue (%s) ===\n", issue.id)
		} else {
			fmt.Fprintln(out, "=== Adding new issue ===")
		}
		for key, value := range payload {
			if value == nil {
				delete(payload, key)
			}
		}
	}
	preview := payload
	if _, changed := payload["milestone"]; changed {
		preview = make(fields, len(payload))
		for key, value := range payload {
			preview[key] = value
		}
		preview["milestone"] = issue.milestone
	}
	if err := encodeYAML(out, preview); err != nil {
		return err
	}
	if dryRun {
		if issue.number == 0 {
			fmt.Fprint(out, "\nNot added (dry run).\n\n")
		} else {
			fmt.Fprint(out, "\nNot updated (dry run).\n\n")
		}
		return nil
	}
	number, err := client.save(issue.number, payload)
	if err != nil {
		return err
	}
	if issue.number != 0 {
		fmt.Fprintln(out, "Updated.")
		return nil
	}
	issue.number = number
	fmt.Fprintf(out, "Added (#%d).\n", number)
	if !updateInput {
		fmt.Fprintln(out, "=== Not updating input file. UPDATE MANUALLY ===")
		return nil
	}
	var value yaml.Node
	if err := value.Encode(number); err != nil {
		return err
	}
	key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "number"}
	issue.node.Content = append([]*yaml.Node{key, &value}, issue.node.Content...)
	fmt.Fprintln(out, "=== Updating input file ===")
	if err := replaceInput(path, document); err != nil {
		return fmt.Errorf("recording created issue #%d in %s: %w", number, path, err)
	}
	return nil
}

func encodeYAML(out io.Writer, value any) error {
	encoder := yaml.NewEncoder(out)
	encoder.SetIndent(2)
	if err := encoder.Encode(value); err != nil {
		return err
	}
	return encoder.Close()
}

func writeYAML(path string, value any) error {
	var output bytes.Buffer
	if err := encodeYAML(&output, value); err != nil {
		return err
	}
	return os.WriteFile(path, output.Bytes(), 0666)
}

func replaceInput(path string, document *yaml.Node) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".gh-sync-issues-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := encodeYAML(file, document)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	if err := os.Chmod(file.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
