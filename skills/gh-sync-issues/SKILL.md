---
name: gh-sync-issues
description: Use the `gh sync-issues` GitHub CLI extension to sync GitHub Issues with a local YAML file. Use when the user wants to bulk-create, bulk-edit, or reorganise GitHub issues from a plan, pull existing issues into a file, preview changes with a dry run, set labels, assignees, milestones, or Projects v2 text fields in bulk, link parent and sub-issues, or record a Stacked PR order. Also use when a YAML issue file or a `gh sync-issues pull/push` command appears in the task.
license: MIT
---

# gh-sync-issues

`gh sync-issues` is a `gh` extension that synchronises GitHub Issues with a local YAML sequence. Edit many issues in a file, preview with `--dry-run`, then push. It only covers the fields listed below; it does not close issues, edit comments, or create branches or pull requests.

## Setup and preflight

```bash
gh auth status                                   # must be logged in to github.com
gh extension install UtakataKyosui/gh-sync-issues
gh sync-issues --help                            # prints: Usage: gh sync-issues <pull|push> [options] FILE
```

- If not logged in, ask the user to run `gh auth login` (do not try to work around it).
- Only `github.com` is supported.
- Without `--repo OWNER/NAME`, the repository of the current directory is used (`gh repo view`). Always pass `--repo` when the working directory is not the target repository.
- Projects v2 needs the `project` scope: `gh auth refresh -s project`.

## Command reference

```text
gh sync-issues pull [--repo OWNER/NAME] FILE
gh sync-issues push [--repo OWNER/NAME] [-n|--dry-run] [--update-input|--no-update-input] FILE
```

- `push` writes new issue numbers back into FILE by default (`--update-input` is the default). `--no-update-input` keeps FILE untouched.
- `-n` / `--dry-run` reads from GitHub (so authentication is still required) but writes nothing to GitHub or to FILE.
- FILE must be a single YAML document that is a sequence of mappings.

## Use case 1: pull existing issues for bulk editing

```bash
gh sync-issues pull issues.yaml --repo my-org/my-repo
```

Produces one entry per open issue:

```yaml
- number: 8
  title: An issue to update
  body: |-
    Body text.
  assignees: [alice]
  labels: [bug]
  milestone: v1.0      # only present when the issue has one (exact title)
```

Notes:
- Only open issues are listed, so closed issues do not appear.
- Pulling into a file that has no plan fields (`id`, `parent`, `stacked_prs`, `project`) overwrites the file. Back it up or commit it first if it has hand edits.
- Pulling into a file that has plan fields is a merge: only `title`, `body`, `assignees`, `labels`, `milestone` of entries matched by `number` are refreshed. Order, plan fields, unnumbered entries and numbered entries GitHub did not list stay; newly listed issues are appended.

## Use case 2: create many issues from a plan

Write entries without `number`. Every new issue needs a `title`; unknown keys on a new entry are an error.

```yaml
- title: Add login page
  body: |-
    Implement the login form.
  assignees: [alice]
  labels: [feature, frontend]   # missing labels are created automatically
- title: Add logout
  labels: [feature]
```

```bash
gh sync-issues push plan.yaml --dry-run --repo my-org/my-repo   # review first
gh sync-issues push plan.yaml --repo my-org/my-repo             # then apply
```

After a real push, each created entry gets `number: N` prepended in `plan.yaml`. A second push then updates those issues instead of creating duplicates.

## Use case 3: preview a diff with --dry-run

```bash
gh sync-issues push issues.yaml -n
```

For existing issues only changed fields are printed (`=== Updating existing issue (#8) ===`). Unchanged issues print nothing. New issues print `=== Adding new issue ===` and `Not added (dry run).` Link, stack-order, and project operations print as `... (dry run).` Always run this before the real push and show the user the output.

## Use case 4: bulk edit labels and assignees

```yaml
- number: 12
  labels: [bug, triage]       # replaces the whole label set
  assignees: []               # [] clears all assignees
- number: 13
  labels: []                  # clears labels
  # title/body/assignees omitted: left unchanged on GitHub
```

Omitted fields are kept as they are on GitHub. `[]` is the only way to clear labels or assignees. To clear a body, set `body:` to an empty string.

## Use case 5: milestone

```yaml
- number: 14
  milestone: v1.0
```

The value is the exact title of an existing milestone (open or closed). Push fails before writing if it is not found or the title matches more than one milestone. A milestone cannot be created or cleared from YAML.

## Use case 6: parent / sub-issues

Give issues an `id` (any unique string, local to the file) and point children at it with `parent`. Forward references work.

```yaml
- id: epic
  title: Authentication
- id: login
  parent: epic
  title: Login page
- id: logout
  parent: epic
  title: Logout
```

Push creates all issues first, then links each child as a sub-issue of its parent. Re-running is safe: already linked children are skipped. A child that already belongs to a different parent makes push stop with an error before any writes; resolve that in GitHub first. `id`, `parent` and `stacked_prs` live only in the YAML.

## Use case 7: Stacked PR order

On a parent, list its direct children's `id`s in implementation order:

```yaml
- id: epic
  title: Authentication
  stacked_prs: [model, api, ui]
- id: model
  parent: epic
  title: Data model
- id: api
  parent: epic
  title: API
- id: ui
  parent: epic
  title: UI
```

Push adds one managed block (between `<!-- gh-sync-issues:stacked-prs:start -->` and `...:end -->`) to the parent body listing `#N` in order and leaves the rest of the body alone. Rules: the parent needs an `id`, every entry must be a direct child (`parent:` equals the parent `id`), no duplicates. Re-running updates the block in place; omitting `stacked_prs` keeps it; `stacked_prs: []` removes it. Branches and pull requests are never created. `pull` strips the managed block from `body`.

## Use case 8: Projects v2 text fields (for example a version)

```yaml
- number: 8
  project:
    owner: my-org      # user or organization login
    number: 42         # project number
    fields:
      Version: "1.2.0" # TEXT fields only
```

```bash
gh auth refresh -s project
gh sync-issues push release.yaml --dry-run
gh sync-issues push release.yaml
```

Push validates the project and fields (they must exist and be TEXT) before writing anything, adds the issue to the project if needed, and only rewrites fields whose value differs. Omitting `project` or a field leaves it unchanged. Single-select, number, and date fields are not supported.

## Failure handling

- `resolving current repository` / auth errors: run `gh auth status`, pass `--repo`, or ask the user to `gh auth login`.
- `push stopped: ...` prints `Created issues:` and `Incomplete operations:`. Fix the cause and rerun the same push. With the default `--update-input`, created issues already have their `number` in the file, so nothing is duplicated.
- Do not use `--no-update-input` for a plan that creates issues unless you will record the printed numbers into the file by hand (`=== Not updating input file. UPDATE MANUALLY ===`); otherwise a rerun creates duplicates.
- Validation errors (`duplicate issue ID`, `references unknown parent`, `parent cycle`, `stacked_prs entry ... must reference a direct child`, `all new issues must have a title`, `issue #N appears more than once`) happen before any write.
- Never edit the numbers of existing entries unless you mean to target a different issue.

See [references/yaml-reference.md](references/yaml-reference.md) for the full field table and validation rules.
