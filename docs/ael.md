# CLI and YAML drift checks

The AEL contract covers the pull and push commands, issue YAML compatibility, and the read-only guarantee for push dry-runs. AEL 0.2.0 indexes Go functions and tests. The bindings in `.ael/bindings.k` tie the contract to those symbols, and `.ael/ael.lock` records the approved signatures and verifiers.

Install the same development tool used in CI and run both checks from the repository root.

```sh
npm install --global @0xff-ai/ael@0.2.0
ael check --no-daemon --strict
go test -count=1 ./...
```

AEL checks that the bound symbols and verifier tests still exist and match the lock. The Go test command runs the offline behavior checks using a fake GitHub backend. Both commands must succeed in the PR workflow. The workflow checks against the PR base and uses `--yes` so reviewed spec and lock changes can land through a PR.

When changing a contract or verifier intentionally, inspect the behavior and spec together. Use `ael scan --path main.go --anchors` to look up Go anchors and `ael contract main.go` to inspect the obligations on the CLI implementation. Review the output from `ael lock --no-daemon` and the lock diff, then run `ael check --no-daemon --strict --yes` and the tests again.

## Signature-locked operations

Besides `push`, `pull`, and the CLI and YAML interfaces, each synchronization feature has its own operation in `.ael/system.k`. The bindings lock the signatures of the main entry functions, so changing a parameter or return type is reported as `drift/signature-changed`.

| Operation | Invariant | Locked functions |
| --- | --- | --- |
| `validate_plan` | `validated_issue_plan` | `validateIssuePlan`, `incompletePush` |
| `sync_milestones` | `named_milestones` | `resolveMilestones` |
| `sync_sub_issues` | `sub_issue_sync` | `prepareSubIssues` |
| `order_stacked_prs` | `stacked_pr_order` | `prepareStackOrders`, `renderStackBlock`, `composeStackBody` |
| `sync_projects` | `project_version_sync` | `prepareProjects`, `readProject`, `githubClient::project`, `githubClient::projectItems` |

Small helpers are not locked. When adding a feature, add an operation that preserves its invariant and bind its entry functions with `code`.

## Demonstrate signature drift

In a disposable checkout of this commit, add an unused variadic parameter to the bound `run` function. Existing callers still compile, so this shows a change that the Go compiler alone accepts.

```sh
python3 - <<'PY'
from pathlib import Path

path = Path("main.go")
source = path.read_text()
old = "func run(args []string, out io.Writer, command ghCommand) error {"
new = "func run(args []string, out io.Writer, command ghCommand, _ ...bool) error {"
assert source.count(old) == 1
path.write_text(source.replace(old, new))
PY
go build ./...
ael check --no-daemon --strict
```

The final command exits nonzero with `drift/signature-changed` for `run`. Discard the demonstration checkout after the check.

To reproduce a behavior regression in a fresh disposable checkout, replace `if dryRun {` in `push` with `if false {` and run the dry-run verifier.

```sh
go test -count=1 -run '^TestAELCLIContract$/^dry_run_is_read_only$'
```

The test exits nonzero because the fake `gh` rejects the attempted `PATCH` of issue #8.
