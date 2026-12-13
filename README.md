# Synchronise Github Issues

This extension to [gh](https://github.com/cli/cli) is designed to synchronise issues
to/from a Github repository for a local YAML file for faster editing.

I have been using this for bulk creation and reorganisation of issues for project
management purposes which I can do much more efficiently in a local file. That means
that presently only a limited set of Github's issue functionality is exposed, in
particular only the following fields are supported:

- `title`: the main issue title
- `body`: that is the first text box
- `assignees`: a list of Github usernames
- `labels`: a list of string labels (these are created if they don't exist)
- `milestone`: the exact title of an existing repository milestone (push fails if
  it is not found or the title is ambiguous)
- `project`: a GitHub Projects v2 item with `owner`, `number`, and TEXT `fields`

Not yet supported:

- `comments`

## Getting Started

Sign in with `gh auth login`, then install the extension from a published release:
```bash
gh extension install UtakataKyosui/gh-sync-issues
```

To install a local checkout with Go 1.24 or newer:

```bash
go build -o gh-sync-issues .
gh extension install .
```

The first time you run you'll probably want to pull down any existing issues. That can be done by running
```bash
$ gh sync-issues pull issuesfile.yaml
```
which will try to identify the current repo and pull any existing issues into the
`issuesfile.yaml` file. To specify a different repository, use the `--repo OWNER/NAME`
option (accepted by both `pull` and `push`).

After making changes to the file you'll likely want to push the changes back up. This can be done using
```bash
$ gh sync-issues push issuesfile.yaml
```
Use `-n` or `--dry-run` to preview changes without writing to GitHub or the YAML file.
New issue numbers are written back to the file by default. Use `--no-update-input`
to keep the file as-is, or `--update-input` to explicitly enable writeback.
For existing issues, omit fields you want to keep and use `[]` to clear labels
or assignees.

Use a unique `id` to reference an issue from the same file. Set `parent` to that
ID to add a sub-issue after both issue numbers are known. Forward references
work. A sub-issue that already belongs to a different parent requires resolving
that relationship in GitHub before pushing.

Set `stacked_prs` on a parent to a list of its direct child IDs to show the
implementation order for Stacked PRs. Push adds one managed block of links to
the parent body and keeps the rest of the body. Reruns update the block in
place, omitting the key keeps it, and `stacked_prs: []` removes it. Branches and
pull requests are not created. Use `-n` to preview the order.

Set `project` to add an issue to a user or organization Projects v2 board and set
TEXT fields such as a version:

```yaml
- number: 8
  project:
    owner: my-org
    number: 42
    fields:
      Version: "1.2.0"
```
Push checks that the project and fields exist and are TEXT before writing. Items
already in the project are reused, fields with the same value are not rewritten,
and omitting `project` or a field leaves it unchanged. The token needs the
`project` scope (`gh auth refresh -s project`). After a partial failure, rerun push with the recorded numbers to continue.

Pulling into a file that has `id`, `parent`, `stacked_prs`, or `project` keeps the
plan. Pull updates only `title`, `body`, `assignees`, `labels`, and `milestone` of
entries matched by `number`. Entry order, plan fields, entries without a number,
and numbered entries GitHub did not list (for example closed issues) stay as they
are, and newly listed issues are appended. The managed stacked PR block is not
copied into `body`. Files without a plan are overwritten as before.

## Example File

```yaml
- title: A new issue
  body: |-
    This issue will be added.
    When pushed, a number field will be added to this entry.
  assignees: [jrs65]

- number: 8
  title: An issue to update
  body: |-
    Any changed info here will be synced to issue 8 in the repo.
  assignees: []
  labels: [label]
```

## Agent Skill

An Agent Skill that teaches coding agents how to use this extension is available
through the [skills](https://github.com/vercel-labs/skills) CLI:

```bash
npx skills add UtakataKyosui/gh-sync-issues -s gh-sync-issues
```

## Development

Run the offline tests, which use a fake GitHub backend, with `go test ./...`.
The pull and push CLI contract and the YAML plan features are also checked with
[AEL](docs/ael.md), and the CI test cache is described in [docs/ci.md](docs/ci.md).
