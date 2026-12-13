# Google Go Style Guide (digest)

Source: Google's Go style documents at https://google.github.io/styleguide/go/ , in
three parts: the **Guide** (normative principles), **Decisions** (normative rulings on
specific questions), and **Best Practices** (advice that isn't mandatory). Google is the
largest Go codebase in the world, so the guide favors readability by strangers over
local cleverness. Cite as "Google Go Style Guide, Decisions: <section>" and so on.

## Guide: style principles, in priority order

1. **Clarity.** The reader can tell what the code does and why. Name things well, add
   comments where the why isn't obvious, use whitespace and structure to group ideas.
2. **Simplicity.** The code accomplishes its goal in the simplest way. Simple code reads
   top to bottom, doesn't assume prior knowledge, has no needless abstraction, and makes
   mundane things look mundane and interesting things look interesting.
3. **Concision.** High signal to noise: no repetitive code, extraneous syntax, opaque
   names, or unnecessary abstraction. Common idioms such as `if err := f(); err != nil`
   are concise because readers recognize them; a subtle deviation (`if err == nil`)
   needs a comment to "boost the signal".
4. **Maintainability.** Easy to modify correctly: APIs that grow gracefully, no hidden
   critical details, predictable names, dependencies kept minimal, tests with clear
   failure messages.
5. **Consistency.** With the broader codebase, the team, and the package. Consistency
   never overrides the principles above.

**Least mechanism:** prefer, in order, a core language construct (channel, slice, map,
loop, struct), then a standard library tool, then an existing core library, before
introducing new dependencies or building your own. A `map[string]bool` beats a set
library when it does the job.

Core guidelines: gofmt formatting; `MixedCaps`; no fixed line length (refactor rather
than split a too-long line, and don't split before an indentation change); names are
not too long, don't repeat context, and match the existing style locally.

## Decisions

### Naming

- **Underscores:** not in names, except in generated code, test/benchmark/example
  function names (`TestFoo_bar`), and low-level OS/cgo interop.
- **Package names:** concise, lowercase, no underscores or mixed case
  (`tabwriter`, not `tab_writer`). Avoid names likely shadowed by common variables
  (`count`), and meaningless names: `util`, `utility`, `common`, `helper`, `models`.
  When importing a package with an underscore name, rename it to a valid Go name.
- **Receiver names:** short (one or two letters), an abbreviation of the type, and the
  same on every method: `func (t Tray)`, `func (ri *ResearchInfo)`,
  `func (w *ReportWriter)`, `func (s *Scanner)`.
- **Constant names:** `MixedCaps` like everything else, named for their role not their
  value: `MaxPacketSize`, not `MAX_PACKET_SIZE` or `kMaxBufferSize` or `Twelve`.
- **Initialisms:** keep the case uniform: `XMLAPI`, `iOS` (unexported `iOS`, exported
  `IOS`), `gRPC` (`GRPC`), `DDoS`, `ID` (`userID`, never `userId`), `DB`, `Txn`.
- **Getters:** no `Get`/`get` prefix; start with the noun: `Counts()`, not
  `GetCounts()`. When the function is expensive or remote, use `Compute` or `Fetch` so
  the cost is visible.
- **Variable names:** length proportional to scope, inversely to how often used. A
  one-word name such as `count` or `options` is a good start; add words to
  disambiguate. Drop words that the type or context make obvious (`users`, not
  `userSlice`). Single letters are fine for receivers, familiar types (`r` for
  `io.Reader`, `w` for `io.Writer`), loop indices, and short-lived coordinates.
- **Repetition:** don't repeat the package (`widget.New`, not `widget.NewWidget`), the
  type (`var numUsers int`, not `var numUsersInt int`), the receiver, or surrounding
  context. A method on `*Project` named `ProjectName` should be `Name`.

### Commentary

- Keep comments readable on narrow screens (~80 columns), but don't break URLs.
- **Doc comments** on every exported name and on unexported names with non-obvious
  behavior. Full sentences starting with the name. Struct fields can be documented in
  groups.
- **Comment sentences:** doc comments are capitalized, punctuated sentences; end-of-line
  field comments can be fragments.
- **Examples:** provide runnable examples for packages, in test files, so they're
  compiled and shown in godoc.
- **Named result parameters:** name them when it helps the docs (two results of the
  same type, or the caller must act on a result such as a `cancel` func). Don't name
  them only to enable naked returns. Naked returns are fine only in small functions.
- **Package comments:** immediately above `package`, in one file only, starting with
  `// Package name`. For `main` packages, describe the binary: `// The seed_generator
  command is a utility that ...`. Long ones go in `doc.go`.

### Imports

- Rename only to avoid collisions (rename the most local one) or for generated
  protocol buffer packages (`foopb`). Renamed names follow package-name rules.
- Group as: standard library, then other packages (project, then vendored, if a team
  wants more). goimports produces this.
- **Blank imports** (`import _`) only in main packages and tests; libraries should not
  force side-effecting imports on their users. Exceptions: `embed`, and dependency
  checks.
- **Dot imports:** never.

### Errors

- **Returning errors:** `error` is the last result. Return `nil` explicitly for success.
  Exported functions return the `error` interface, not a concrete error type, because a
  nil concrete pointer converts to a non-nil interface.
- **Error strings:** lowercase, no trailing punctuation, since they're wrapped. Full
  sentences are fine for user-facing messages displayed separately.
- **Handle errors:** deliberately: handle and address it, return it, or in rare cases
  `log.Fatal` or panic. Ignoring an error needs a comment explaining why it is safe.
- **In-band errors:** don't return special values; use multiple returns, such as
  `(value, ok)` or `(value, error)`.
- **Indent error flow:** handle errors first and return; keep the normal path
  unindented. Avoid `if x, err := f(); err != nil { } else { use x }`.

### Language

- **Literal formatting:** use field names in struct literals for types from other
  packages. Omit zero-value fields when that's clear. Closing brace aligned with the
  opening line's indentation; repeated type names in slice/map literals can be elided.
- **Nil slices:** prefer `var s []T`. Don't write APIs that distinguish nil from empty;
  check `len(s) == 0`. Return nil, not an empty literal, unless serialization demands it.
- **Indentation confusion:** don't break a line where the rest would align with an
  indented block; it hides where the block starts.
- **Function formatting:** keep signatures on one line where reasonable; if too long,
  factor out locals or an options struct rather than splitting arguments arbitrarily.
  Don't add comments to positional arguments that a better design would remove.
- **Conditionals and loops:** don't split an `if` condition across lines without
  reason; extract named booleans instead. `switch` with `case` values on one line.
  `break` in a `switch` doesn't break a loop; use labels.
- **Copying:** don't copy structs that contain a `sync.Mutex` or whose methods use
  pointer receivers to internal state (`bytes.Buffer`).
- **Don't panic:** use errors. `log.Fatal` is acceptable in `main` and initialization.
- **Must functions:** `MustXYZ` helpers that panic are only for initialization at
  program startup (package-level vars, `init`) and test helpers (where they should call
  `t.Fatal` instead). Never call them on user input.
- **Goroutine lifetimes:** when you spawn a goroutine, make it clear when and whether
  it exits. Leaked goroutines hold memory and can mutate data no longer used. Use
  `sync.WaitGroup` or `context` cancellation, and keep concurrent code simple enough
  that lifetimes are obvious.
- **Interfaces:** belong in the consuming package. Don't export an interface the user
  doesn't need; don't define one before it's used; don't use interfaces just for
  testing when the real implementation works. Return concrete types.
- **Generics:** allowed where they meet real requirements. Don't use them just because
  an algorithm doesn't care about element type; if there's only one instantiation,
  write it for that type. If types share a unifying interface, model it with the
  interface. Don't use generics to build DSLs or assertion frameworks.
- **Pass values:** don't pass pointers to save bytes. Applies to `string`, interfaces,
  and small structs; not to large structs or protocol buffer messages.
- **Receiver type:** pointer if the method mutates, the struct has a mutex or must not
  be copied, or it's large; value for small plain data, maps, funcs, chans. Be
  consistent within a type. When in doubt, use a pointer.
- **`switch` and `break`:** no `break` at the end of a case; it's redundant.
- **Synchronous functions:** prefer them; callers add concurrency.
- **Type aliases:** use `type T1 T2` for new types; aliases (`type T1 = T2`) only to
  help migrate code between packages.
- **Use `%q`** to print strings in messages, so empty strings and control characters
  are visible.
- **Use `any`** rather than `interface{}` in new code.

### Common libraries

- **Flags:** define in `main` only, in `snake_case` names with `MixedCaps` variables.
  Libraries take configuration as parameters, never as their own flags.
- **Logging:** Google uses `glog`, a leveled variant of `log`. Prefer the
  non-formatting call (`log.Info(v)`) when there's nothing to format. Outside Google,
  `log/slog` fills this role.
- **Contexts:** first parameter, named `ctx`; never a struct field; never custom
  context types or interfaces. Exceptions: HTTP handlers use `req.Context()`; entry
  points (`main`, `init`, tests) start from `context.Background()`.
- **crypto/rand** for keys and anything security sensitive, never `math/rand`.

### Tests

- **Useful test failures:** a failure message names the function, its input, the
  result, and the expected result: `YourFunc(%v) = %v, want %v`. Got before want.
- **Assertion libraries:** don't create or use them. Use `cmp` and `fmt`; tests are
  Go code, and plain comparisons produce better messages.
- **Full structure comparisons:** compare whole structs with `cmp.Diff` instead of field
  by field; print the diff with `(-want +got)`.
- **Compare stable results:** don't depend on output you don't own (JSON byte layout,
  `proto` text format); parse and compare semantically.
- **Keep going:** `t.Error` over `t.Fatal` unless later checks would be meaningless.
  In table tests, `t.Fatal` in a subtest only ends that subtest.
- **Test error semantics:** `errors.Is`/`cmpopts.EquateErrors`, not string matching.
- **Subtests:** readable names without spaces or slashes; don't depend on running
  them in isolation.
- **Table-driven tests:** when many cases share logic. Use separate tests rather than
  conditional logic inside a table. Identify rows by name, not index.
- **Test helpers:** call `t.Helper()`; use `t.Fatal` for setup failures; don't hide the
  assertion that the test is about.
- **Test package:** same package for internals; `_test` package for black-box tests and
  examples.
- **Use package `testing`,** not a third-party framework.

## Best Practices

### Naming

- Function names shouldn't repeat parameter types, the receiver, or the package:
  `func (c *Config) WriteTo(w io.Writer)`, not `WriteConfigTo`. Functions that return
  something get noun-like names; functions that do something get verb names. Encode
  the type difference only when there are several variants: `ParseInt`, `ParseInt64`.
- **Test doubles:** put them in a package named by appending `test` to the production
  package (`creditcardtest`), and name doubles for their behavior (`AlwaysCharges`,
  `AlwaysDeclines`, or `Stub`/`Fake`/`Spy`).
- **Shadowing:** don't shadow variables in a way that changes meaning, such as
  `ctx, cancel := context.WithTimeout(ctx, ...)` inside an `if` block, which leaves the
  outer `ctx` without the deadline.
- **Util packages:** name packages for what they provide (`stringset`, `spannerutil` is
  borderline, `util` never).

### Package size

Put types that clients use together, or whose implementations are tightly coupled, in
the same package. Split conceptually distinct pieces into small packages with good
names. File size is flexible; split files by what maintainers need to find, not by
type. There's no "one type per file" rule.

### Errors

- **Error structure:** give callers something to match on (sentinels, typed errors)
  when they need to distinguish cases. Use `errors.Is` and `errors.As`, not string
  matching.
- **Adding information:** add context the underlying error lacks (the file, the
  operation) and don't duplicate what's already there (`os.Open` already includes
  the path). Use `%w` when callers should be able to inspect the cause, `%v` at
  system boundaries (RPC, storage) to avoid leaking internals into the API.
- **Placement of `%w`:** at the end, `"...: %w"`, so the message reads newest to
  oldest. Exception: a sentinel can go at the start (`"%w: details"`) to categorize.
- **Logging errors:** don't log and return; let the caller decide. Watch for PII. Use
  ERROR level for actionable problems.
- **Program initialization:** errors during startup can be fatal: return them up to
  `main`, which reports them and exits.
- **When to panic:** for invariant violations that indicate a bug (the API is being
  misused in a way that can't be expressed as an error), and in `Must` init helpers.
  Not for runtime conditions such as I/O or bad input. A library that panics
  internally to unwind should recover before the panic crosses its API.

### Documentation

- **Parameters:** document only non-obvious or error-prone ones; don't list every
  parameter.
- **Contexts:** cancellation of a ctx is assumed to interrupt the call and return
  `ctx.Err()`; don't restate it. Document behavior that differs.
- **Concurrency:** read-only operations are assumed safe for concurrent use and
  mutating ones are not; document anything else (including whether a type is safe for
  concurrent use when it's ambiguous).
- **Cleanup:** document explicit cleanup requirements, such as closing a response body
  or stopping a ticker.
- **Errors:** document significant sentinel errors and error types callers can expect,
  and whether they're returned as pointers.
- **Godoc formatting:** blank line separates paragraphs; indent code blocks; headings
  with `#`; links with `[Name]`.
- **Signal boosting:** comment a line that looks like a common idiom but isn't
  (`if err == nil { // if NO error`).

### Variable declarations

- `:=` for initialization with a non-zero value. `var x T` for zero values that are
  ready to use later (`var buf bytes.Buffer`). Declare close to first use.
- Composite literals for known initial values; `make` with a size hint only when the
  size is known and it matters, with a comment if it's not obvious why.
- Specify **channel direction** in parameters and fields where possible.

### Function argument lists

- **Option structure:** collect arguments into a struct passed last when there are many
  of them; fields are self-documenting and can be omitted or grow without breaking
  callers. Export the struct only if it's used in an exported function. Don't put
  `context.Context` in it.
- **Variadic options:** functions returning closures passed as `...Option`. Use them
  when most callers need no options, options are many or rarely used, take arguments,
  or need validation. They require substantially more code, so use them only when the
  advantages outweigh the overhead.

### Complex command-line interfaces

Use a subcommand library such as `cobra` or `subcommands` for multi-command CLIs;
otherwise the standard `flag` package.

### Tests

- **Leave testing to the `Test` function:** helpers prepare data; the test function
  does the checks. Prefer validation functions that return errors over helpers that
  call `t.Error` themselves.
- **Use real transports** (an in-process server through `httptest` or a fake backend)
  rather than hand-written client mocks.
- **`t.Error` vs `t.Fatal`:** keep going when you can.
- **Error handling in helpers:** `t.Fatal` for setup failures, with a message that says
  what failed. Never call `t.Fatal` from a goroutine other than the test's.
- **Use field names in struct literals** in table tests.
- **Keep setup scoped:** set up in the tests that need it, not in a global `init` or
  `TestMain`, unless setup is expensive and shared. Use `sync.Once` to amortize.

### String concatenation

`+` for a few strings; `fmt.Sprintf` when formatting; `strings.Builder` when building
piecemeal in a loop; `` ` `` raw strings for constant multi-line text.

### Global state

Libraries must not force clients to use global state: no exported package-level
variables that control behavior for all callers, no registration functions mutating
global maps as the only API. Provide instance values (`registry := sidecar.New()`) and,
if convenient, a default instance built on top. Global state is acceptable only when
it's logically constant, unobservable (a cache), doesn't leak outside the process, or
unpredictability is the point (`math/rand`).

### Interfaces

- **Avoid unnecessary interfaces.** Don't create one for a single implementation, "for
  the future", or only for mocking. Use the concrete type.
- **Interface ownership:** the consumer defines the interface with the methods it
  needs. A producer may export an interface when it's the natural abstraction for many
  implementations (`io.Reader`).
- **Designing effective interfaces:** keep them small; take interfaces and return
  concrete types; document what implementations must guarantee.
