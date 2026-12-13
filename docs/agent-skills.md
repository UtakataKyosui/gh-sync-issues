# Agent skills

Open this repository in Codex and select a skill with `$skill-name` in your
prompt. The project copies live under `.agents/skills/`.

| Skill | When to use it | Pinned source | License |
| --- | --- | --- | --- |
| `go-best-practices` | Port an existing command to Go or implement a Go change. | [brrock/BeautifulGo 1.0.0 (d02dfef)](https://github.com/brrock/BeautifulGo/tree/d02dfefb101bd0f2aa74157bbe8fe2b623409318/skills/go-best-practices) | [MIT](../.agents/skills/go-best-practices/LICENSE) |
| `go-review` | Review a Go file, package, or diff for correctness and idiomatic Go. | [brrock/BeautifulGo 1.0.0 (d02dfef)](https://github.com/brrock/BeautifulGo/tree/d02dfefb101bd0f2aa74157bbe8fe2b623409318/skills/go-review) | [MIT](../.agents/skills/go-review/LICENSE) |
| `cli-creator` | Design or revise an agent-facing CLI, including command discovery, JSON output, and dry runs. | [openai/skills (49f948f)](https://github.com/openai/skills/tree/49f948faa9258a0c61caceaf225e179651397431/skills/.curated/cli-creator) | [Apache-2.0](../.agents/skills/cli-creator/LICENSE.txt) |
| `cli-ux` | Design agent-friendly arguments, flags, help, and non-interactive behavior. | [vercel/vercel (155eacf)](https://github.com/vercel/vercel/tree/155eacfa16840e68ae54bc50ee72fc8e16733857/packages/cli/.agents/skills/cli-ux) | [Apache-2.0](../.agents/skills/cli-ux/LICENSE) |

For example, ask “Use `$go-best-practices` to port this command while
preserving its exit codes,” or “Use `$go-review` to review the Go diff.”
Use `$cli-creator` alongside `$go-best-practices` when designing a new Go
command that agents will call. Use `$cli-ux` when choosing argument and flag
conventions or ensuring a command can run without prompts. Apply its general
CLI guidance to this Go project, with Vercel-specific commands and helpers
serving as examples.

BeautifulGo is maintained by brrock and builds on Morgan Linton’s
BeautifulRust. The shipped skills include the Go reference digests.
BeautifulGo’s evaluation fixtures and optional lint configuration are
available upstream. [BeautifulRust](https://github.com/morganlinton/BeautifulRust)
[BeautifulGo lint configuration](https://github.com/brrock/BeautifulGo/blob/d02dfefb101bd0f2aa74157bbe8fe2b623409318/lints/.golangci.yml)

OpenAI’s CLI Creator includes its command-design reference and Codex agent
metadata. To update a skill, review the upstream diff and license, copy the
skill and its companion files from the selected commit, and update the pin
above.
