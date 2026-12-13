# YAML reference for gh sync-issues

The file is one YAML document containing a sequence of issue mappings.

| Key | Type | Notes |
| --- | --- | --- |
| `number` | positive integer | Present: update that issue. Absent: create a new issue and write the number back. |
| `title` | string | Required for new issues. |
| `body` | string | Omit to keep the current body. The managed stacked PR block in the body is preserved when the body changes. |
| `assignees` | list of strings | GitHub logins. `[]` clears. Omit to keep. |
| `labels` | list of strings | Missing labels are created (case-insensitive match against existing labels). `[]` clears. Omit to keep. |
| `milestone` | string | Exact title of an existing milestone. Must be non-empty and unambiguous. |
| `id` | string | YAML-local identifier, unique within the file. Never sent to GitHub. |
| `parent` | string | `id` of another entry in the file; links as a sub-issue. |
| `stacked_prs` | list of ids | Direct children of this entry, in implementation order. `[]` removes the block. |
| `project` | mapping | `owner` (login), `number` (positive int), `fields` (name -> text). Unknown keys are rejected. |

Unknown keys on an entry that has a `number` are ignored; on a new entry they are an error.

## Order of operations in push

1. Resolve milestone titles to numbers (error if missing or ambiguous).
2. Check sub-issue links against GitHub (error if a child already has a different parent).
3. Check stacked PR blocks and Projects v2 fields/projects (reads only).
4. Create/update issues in file order. New numbers are written to the file immediately.
5. Apply links, stacked PR blocks, and project item/field changes.

On failure after step 4 begins, the error lists created issues and incomplete operations; rerun the same push.

## Plan validation errors

- `duplicate issue ID "x"`
- `... references unknown parent "x"`
- `parent cycle involving issue ID "x"`
- `...: stacked_prs entry "x" must reference a direct child` (also raised when the parent has no `id`)
- `...: duplicate stacked_prs entry "x"`
- `issue #N appears more than once in the plan`
- `number must be a positive integer`

## Behaviours worth remembering

- `pull` reads open issues from GitHub's repository issues API with pagination. Treat the result as a list of issues; check for entries you do not expect (for example pull requests) before pushing it back.
- `push` rewrites the YAML through a YAML encoder when it records numbers: content and comments are kept, but formatting (indentation) is normalised. Symlinks are resolved so the symlink itself is kept.
- Closing/reopening issues, comments, and issue types are not supported.
