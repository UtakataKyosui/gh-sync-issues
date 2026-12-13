---
name: go-review
description: >-
  Review existing Go code for correctness, idiom, API design, error handling,
  concurrency safety, and maintainability, and produce a prioritized report where every
  finding cites the rule it breaks and gives a concrete fix. Use this whenever the user
  asks to review, audit, critique, grade, or "check" Go code, a package, a module, a .go
  file, a diff, or a pull request, or asks what is wrong with their Go or how to make it
  more idiomatic, even if they don't say "review". Pairs with the go-best-practices
  skill, which covers writing new code.
---

# Go review

Review Go code against the same rules the `go-best-practices` skill uses for writing it,
and report what to change. The output is a review, not a rewrite: the reader decides what
to fix. Only rewrite code when the user asks for that.

## 1. Decide the scope

- **What to read.** Review exactly what the user pointed at: a file, a package, a
  module, or a diff. For a diff, review the changed lines and anything they break, not
  the whole file.
- **Library or application.** An exported package that other modules import is held to
  the API and compatibility rules strictly. `main` packages, `internal/` packages, and
  services get the simplicity rules instead: concrete types, no speculative interfaces,
  no option machinery for one caller. Say which you assumed at the top of the report.
- **The Go version,** from the `go` directive in `go.mod`, so you don't recommend
  features the module can't use (for example `wg.Go` needs 1.25, `errors.AsType` 1.26).
- **Local convention.** If the codebase is consistent about something the guides leave
  open (testify, functional options, a logging library), don't flag it.

## 2. Run the tools first, if you can

If a Go toolchain is available, run these from the module root and fold the results into
the report. They catch the mechanical issues, which leaves you free for design.

```bash
gofmt -l .
go vet ./...
go test -race ./...
golangci-lint run   # with the project's config, or BeautifulGo's lints/.golangci.yml
```

Don't paste raw tool output. Group repeated warnings into one finding and skip noise that
doesn't matter for this code. If the tools aren't available, say so in the report and
review by reading.

## 3. What to look for, in priority order

Work through these in order. The first two categories are where real bugs live.

**Correctness and concurrency**

- Data races: shared maps or fields written from goroutines without a lock, or a
  `sync.Mutex` copied by value (value receivers on a struct holding one).
- Goroutine leaks: a `go` statement with no way to stop and nobody waiting for it, a
  send on an unbuffered channel nobody will receive, a ticker never stopped.
- Context misuse: `ctx` stored in a struct, not first, not passed down, a `cancel` that
  is never called, or `context.Background()` in the middle of a request path.
- Nil hazards: a nil map written to, a typed nil pointer returned as a non-nil `error`,
  type assertions without comma-ok on outside data, dereferencing a result after
  ignoring its error.
- Resource leaks: files, response bodies, rows, or tickers not closed on every path;
  `defer` inside a loop that holds resources until the function returns.
- Process exits from library code: `log.Fatal`, `os.Exit`, or `panic` on bad input
  outside `main`.

**Error handling**

- Ignored errors: `_ =` or a dropped return without a comment, an unchecked `Close` on a
  written file.
- Errors that lose information: no context added, `%v` where callers need `%w`,
  messages without the path, ID, or value that failed.
- Errors handled twice: logged and also returned.
- Errors that can't be matched: comparisons with `==` or string matching on wrapped
  errors instead of `errors.Is`/`errors.As`, or a needed sentinel that isn't exported.
- Style: capitalized or punctuated error strings, "failed to" chains, `%w` not at the end.

**API design** (strict for exported packages)

- Interfaces declared next to their only implementation, interfaces returned from
  constructors, large interfaces, pointers to interfaces.
- Naked `bool` parameters and long positional parameter lists that want an options
  struct.
- Mutable package-level state, `init()` doing I/O or reading the environment.
- Internal slices and maps returned or stored without copying.
- Exported struct embedding that leaks a method set (`sync.Mutex`, a base type).
- Mixed pointer and value receivers on one type.
- Compatibility traps: exported interfaces likely to need new methods, signatures likely
  to need a `context.Context`.

**Idiom and clarity**

- Nesting where an early return would do; `else` after `return`.
- Naming: stutter (`user.UserService`), `GetX` getters, wrong initialisms (`Id`, `Url`),
  `this`/`self` receivers, `util`/`common` packages, `ALL_CAPS` constants.
- `interface{}` where `any` or a concrete type fits; generics with one instantiation.
- Map iteration order leaking into output or tests.
- Hand-written loops the module's Go version replaces with `slices`, `maps`, `min`/`max`,
  or `range` over an int.
- `fmt.Sprint` for number conversions, `+` concatenation in loops.

**Documentation and tests**

- Exported names without doc comments, comments that don't start with the name, or that
  restate it.
- Logic with no tests; tests that only restate constants; failure messages without got
  and want; `t.Fatal` from a spawned goroutine; `time.Sleep` for synchronization.

The `go-best-practices` skill and its `references/` folder hold the full rules and their
reasoning. If it is installed, read the relevant reference when a finding needs a rule
you're unsure of. Otherwise, rely on the summary above.

## 4. Write the report

Use this structure:

~~~markdown
# Go review: <what was reviewed>

<One paragraph: what the code does, library or application, overall verdict, and the
single most important thing to fix. Say whether vet, the race detector, and tests were
run.>

## Must fix
### 1. <Short title> (`store/store.go:42`)
**Rule:** <rule and source, e.g. "Handle errors (Go Code Review Comments)" or
"Don't fire-and-forget goroutines (Uber Go Style Guide)">
**Problem:** <what is wrong and the concrete consequence, one or two sentences>
**Fix:**
```go
<the smallest code change that fixes it>
```

## Should fix
### 2. ...

## Consider
### 3. ...

## What's already good
- <2 to 4 specific things the code does well>
~~~

How to sort findings:

- **Must fix** means a bug, a data race or leak, a reachable panic or process exit, an
  ignored error that loses data, or an API mistake that becomes a breaking change once
  published.
- **Should fix** means it works but violates a rule with a real cost, such as worse error
  messages, harder testing, or a confusing API.
- **Consider** means style, naming, and polish.

Rules for each finding:

- **Cite a location** as `file:line` for every finding (write `whole file` for one with
  no single location, such as missing tests), and cite the rule with its source: Effective
  Go, Go Code Review Comments, Go Test Comments, the Google Go Style Guide (Decisions or
  Best Practices), the Uber Go Style Guide, Go Doc Comments, or a named vet/linter check
  such as `copylocks` or `errcheck`. A reader should be able to look the rule up.
- **Show the fix as code**, kept to the lines that change. Don't rewrite whole functions.
- **Group repeats.** One finding for "five ignored `strconv` errors", listing the lines,
  rather than five findings.
- **Respect intent.** If something looks deliberate, such as a documented quirk or a
  comment explaining it, mention it under Consider with the trade-off. Don't mark it
  Must fix.
- **Keep it proportionate.** For a short file, five to ten findings is plenty. Don't pad
  the list, and don't hide a real bug among style nits.
- **"What's already good" is required.** It tells the author what to keep and makes the
  rest credible.

## 5. Offer the lints

If the project has no golangci-lint config, end the report by suggesting the BeautifulGo
config (`lints/.golangci.yml` in https://github.com/brrock/BeautifulGo). Name two
or three findings from this review it would have caught automatically.
