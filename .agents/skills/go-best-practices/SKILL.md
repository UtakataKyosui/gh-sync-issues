---
name: go-best-practices
description: >-
  Write simple, idiomatic, maintainable Go. Use this skill whenever you write, review,
  refactor, debug, or explain Go code: new packages, functions, types, interfaces, error
  handling, goroutines and channels, context plumbing, generics, tests, benchmarks,
  go.mod, or doc comments. Trigger on any mention of Go, Golang, .go files, go.mod,
  gofmt, go vet, golangci-lint, goroutines, or the Go standard library, even when the user
  does not ask for "best practices" or "idiomatic" code. Synthesized from Effective Go,
  the Go Code Review Comments, the Google Go Style Guide, the Uber Go Style Guide, and the
  official Go doc-comment and module-compatibility guidance.
---

# Go best practices

Distilled from the official Go guidance and the two most widely used company style
guides, with a digest of each in `references/`. Where they disagree, this file says which
to follow and why. When a codebase already has its own consistent convention, follow it:
local consistency beats any rule here except correctness.

## 1. Mindset

- **Clarity first, then simplicity, then concision.** That is the Google guide's priority
  order, and it settles most arguments. Code is read far more than it is written; optimize
  for the reader who arrives cold, not for the fewest keystrokes.
- **Write Go-shaped code.** Don't port Java, Python, or Rust habits: no class
  hierarchies, getters named `GetX`, exceptions-as-panics, `Result`-style wrappers,
  interfaces declared next to their only implementation, or `utils` packages. Use plain
  structs, small interfaces, explicit error returns, and composition.
- **Least mechanism.** Reach for the simplest tool that does the job, in this order: core
  language constructs (structs, slices, maps, channels), then the standard library, then
  a well-known dependency, then something new. Don't add generics, reflection, channels,
  or a framework where a function and a `for` loop will do.
- **Make the zero value useful.** A `bytes.Buffer` or `sync.Mutex` works without a
  constructor. Design types so `var x T` is ready to use, or is obviously invalid and
  rejected, never subtly broken.
- **Application code is not library code.** Exported APIs that other modules import must
  follow the compatibility rules (section 11) strictly. Application code, `main`
  packages, and `internal/` code should favor directness: concrete types, no speculative
  interfaces, no option machinery for one caller.
- **Let the tools do the work.** gofmt owns formatting, `go vet` and linters own
  mechanical checks, the race detector owns data races. Spend your attention on design.

## 2. Before you hand back code

Read the `go` directive in `go.mod` first. It decides which language features and
standard library APIs you may use; never write code for a newer Go than the module
declares. Then run these and fix everything they report:

```bash
gofmt -l -w .            # or goimports, which also fixes import groups
go vet ./...
go test -race ./...
golangci-lint run        # if the project has a config, or use lints/.golangci.yml
go fix -diff ./...       # Go 1.26+: shows modernizer rewrites; apply with go fix ./...
```

- Fix a finding rather than silencing it. When a linter is wrong for one line, use
  `//nolint:name // reason` on that line only. Never a bare `//nolint` and never a
  file-wide one.
- `go mod tidy` before handing back any change that touches imports. Run `govulncheck
  ./...` when adding or upgrading dependencies.
- If the project has no linter config, suggest `lints/.golangci.yml` from
  https://github.com/brrock/BeautifulGo.

## 3. Naming

Names are the most-read documentation you write. Go's rules are short and strict:

| Item | Form | Examples |
|---|---|---|
| Packages | short, lowercase, one word, no `_` | `http`, `bufio`, `orders` |
| Exported identifiers | `MixedCaps` | `ReadAll`, `MaxRetries` |
| Unexported identifiers | `mixedCaps` | `parseLine`, `maxRetries` |
| Constants | `MixedCaps`, never `ALL_CAPS` | `DefaultTimeout` |
| Initialisms | one consistent case | `ID`, `URL`, `HTTPClient`, `userID`, `xmlHTTPRequest` |
| Receivers | one or two letters from the type, same on every method | `func (c *Client)` |
| One-method interfaces | method name plus `-er` | `Reader`, `Stringer`, `Notifier` |
| Error variables | `Err` prefix | `ErrNotFound`, `errClosed` |
| Error types | `Error` suffix | `NotFoundError`, `SyntaxError` |

- **Length tracks scope.** `i`, `r`, `buf` are right in a five-line loop; a package-level
  variable needs a descriptive name. Don't encode the type in the name (`userSlice`,
  `nameString`).
- **Don't stutter.** The package name is part of every call site: `http.Server`, not
  `http.HTTPServer`; `orders.New`, not `orders.NewOrders` when it returns the package's
  main type. `bufio.Reader` and `io.Reader` coexist happily.
- **No `Get` prefix on getters:** `u.Name()`, `u.SetName(n)`. Use `Compute`/`Fetch`/`Load`
  when the call does real work, so readers know it's expensive.
- **Never name a package `util`, `common`, `helpers`, `misc`, `models`, `types`, or
  `base`.** Name it after what it provides, so call sites read well: `stringset.New()`,
  not `util.NewStringSet()`.
- **Receivers are never `this` or `self`.**
- **Don't shadow builtins or packages:** no variables named `len`, `new`, `error`,
  `string`, `copy`, `url`, or `path` when the package is imported nearby.

## 4. Packages and program structure

- **Package by responsibility, not by kind.** `orders`, `billing`, `storage`, never
  `models`, `controllers`, `interfaces`. A package should be describable in one sentence
  (its package comment). Split when a package acquires a second purpose, not by line
  count; many tiny packages are worse than one cohesive medium one.
- **Layout:** a simple module is one package at the root. Commands go in `cmd/<name>/`.
  Code no other module should import goes under `internal/`. A `pkg/` directory adds
  nothing; don't create one. Never a `src/` directory.
- **No mutable package-level state.** Globals make tests order-dependent and code
  impossible to run twice in one process. Pass dependencies explicitly, usually as fields
  of a struct the caller constructs. Package-level `var`s are fine for constants Go can't
  express as `const` (a compiled `regexp`, a lookup table) and for sentinel errors.
- **Avoid `init()`.** Use it only for deterministic setup that can't fail and touches
  nothing outside the package: no I/O, no environment reads, no goroutines, no flag
  parsing. Prefer an explicit constructor or a `var x = build()` expression.
- **`main` is thin.** It parses flags, wires dependencies, and calls `run`. Only `main`
  may exit the process; do it once:

  ```go
  func main() {
  	if err := run(os.Args[1:], os.Stdout); err != nil {
  		fmt.Fprintln(os.Stderr, err)
  		os.Exit(1)
  	}
  }
  ```

  `log.Fatal` and `os.Exit` skip deferred calls; never call them from library code or
  from anywhere but `main`.
- **Imports** are grouped: standard library, a blank line, everything else (goimports does
  this). Rename an import only to resolve a collision or a meaningless name such as a
  generated `pb` package. No dot imports outside tests that need them for a cycle. Blank
  imports (`import _ "embed"`, drivers) belong only in `main` packages and tests.

## 5. Types and API design

### Interfaces

- **Accept interfaces, return concrete types.** A function that takes `io.Reader` works
  with files, buffers, and network streams. A constructor that returns `*Client` lets you
  add methods later without breaking anyone; returning an interface freezes the method set.
- **Define interfaces where they are used, not where they are implemented.** The consumer
  declares the two methods it needs; the producer just returns a struct. This is what
  makes Go interfaces cheap. Don't export an interface next to its only implementation
  "for mocking": the test can declare its own.
- **Don't invent an interface before there is a second implementation or a real test
  need.** Keep them small; the bigger the interface, the weaker the abstraction.
- **Never use a pointer to an interface.** An interface value already holds a pointer.
- **Assert compliance at compile time** when a type must satisfy an interface it is not
  otherwise checked against:

  ```go
  var _ http.Handler = (*Server)(nil)
  ```

### Receivers and values

- Use a **pointer receiver** when the method mutates the receiver, the struct holds a
  `sync.Mutex` or similar no-copy field, or the struct is large. Use a value receiver
  for small immutable types (`time.Time`), maps, funcs, and chans. **Don't mix:** if any
  method needs a pointer receiver, give them all one.
- **Pass values, not pointers, to save copies** of small structs, strings, slices, maps,
  interfaces, and funcs; they are already cheap headers. Use a pointer when the callee
  must mutate, the value is large, or `nil` is a meaningful "absent".
- Don't copy a value whose methods are on the pointer type (`bytes.Buffer`, anything
  holding a mutex); `go vet`'s copylocks check catches the mutex case.

### Structs, constructors, and options

- **Initialize with field names** for any struct from another package (`go vet` checks
  this) and for any struct with more than two fields. Omit zero-valued fields. Use
  `var cfg Config` for a zero value and `&T{...}` rather than `new(T)` plus assignments.
- **Constructors** are `New` (when the package has one main type) or `NewThing`. Return
  `(*Thing, error)` when construction can fail. Skip the constructor entirely when the
  zero value works.
- **Many parameters:** up to about three, use plain parameters. Beyond that, or when
  most callers pass defaults, take an options struct (`func Dial(addr string, opts
  DialOptions)`): it is greppable, documented in one place, and grows compatibly. Use
  functional options (`func WithTimeout(d time.Duration) Option`) only in a library
  whose options are many, take arguments or validation, and that most callers leave
  unset. Uber recommends functional options for optional constructor arguments in
  general; Google warns they need substantially more code and should earn it. We
  follow Google: option structs are less mechanism.
- **No naked `bool` parameters in exported or widely called functions.** `Print(doc,
  true)` is unreadable and can't grow a third mode. Use a named type with constants, or
  two functions (`Print`, `PrintDraft`). For an unavoidable bare literal, add a C-style
  comment: `cache.Start(ctx, true /* warm */)`.
- **Enums** are a named integer type with `iota` constants and a `String` method
  (`go generate` with `stringer` is fine). Decide what the zero value means: either a
  deliberate default or an explicit `Unknown`. Uber says start at one so the zero value
  is invalid; that's the right default when there's no sensible default value.
- **Don't embed types in exported structs** unless you want their entire method set as
  part of your API forever. Embedding `sync.Mutex` exports `Lock` and `Unlock`. Use a
  named field instead. Embedding is fine for unexported types and for interface
  composition.
- **Add field tags to every struct that is marshaled** (`json:"user_id"`), so renaming a
  Go field can't silently change the wire format. Use `omitzero` (Go 1.24+) rather than
  `omitempty` for structs and `time.Time`.
- **Use `time.Duration` and `time.Time`,** never bare ints, for spans and instants.
  When a config format forces an int, put the unit in the name: `TimeoutSeconds`.

### Slices and maps

- **Copy slices and maps at API boundaries** when you store a caller's slice or return
  your internal one, or both sides can mutate the same backing array. Use `slices.Clone`
  and `maps.Clone`.
- **Prefer nil slices:** `var s []string`, not `s := []string{}`. Test emptiness with
  `len(s) == 0`, never `s == nil`. The exception is data encoded to JSON, where nil
  becomes `null` and an empty slice becomes `[]`; return an empty slice when the
  difference is part of the contract.
- **Give `make` a size hint** when you know it: `make([]T, 0, len(in))`,
  `make(map[K]V, len(in))`.
- **Map iteration order is random.** Sort keys (`slices.Sorted(maps.Keys(m))`) before
  producing output or comparing results.

### Generics

Use type parameters when the same code would otherwise be written for several types,
such as containers and `slices`-style algorithms, or where you'd reach for `any` plus
type switches. Don't make a function generic because its element type "doesn't matter":
if there is one instantiation in practice, write it for that type. If types share
behavior, an ordinary interface parameter is usually simpler. Use `any`, not
`interface{}`, and constraints from `cmp` (`cmp.Ordered`) and the standard library.
Go 1.27 adds generic methods; still keep generic code to where it removes real
duplication.

## 6. Errors

### Returning errors

- **Errors are values; return them, last.** `func Load(path string) (*Config, error)`.
  Return the `error` interface type, never a concrete `*MyError`, because a nil
  `*MyError` stored in an `error` is non-nil and causes a classic bug.
- **When err is non-nil, the other results are unspecified** unless documented. Callers
  check `err` first and don't use the value.
- **No in-band errors.** Return `(value, ok bool)` or an error, not `-1`, `""`, or
  `nil` meaning "not found".
- **Handle each error exactly once:** return it (with context) or log it and degrade,
  never both. Logging and returning produces the same failure several times up the stack.
- **Never discard an error silently.** `_ = f.Close()` needs a comment saying why it's
  safe. A deferred `Close` on a file you wrote must have its error checked, because
  that's where a failed flush shows up.
- **Indent the error path, not the happy path:**

  ```go
  f, err := os.Open(path)
  if err != nil {
  	return fmt.Errorf("open config: %w", err)
  }
  defer f.Close()
  ```

### Wrapping and context

- **Add context that the caller doesn't have** (the path, the ID, the operation) and put
  `%w` at the end: `fmt.Errorf("parse %s line %d: %w", path, n, err)`. That way the
  message reads outermost first: `load config: parse app.toml line 3: invalid key`.
- **Don't say "failed to" or "error"** in wrapping text; every layer would repeat it.
  `"open config: ..."`, not `"failed to open config: ..."`.
- **Error strings are lowercase, with no trailing punctuation,** because they get
  wrapped into longer messages. Proper nouns and acronyms keep their case.
- **`%w` vs `%v`:** `%w` makes the wrapped error part of your API, since callers can match
  it with `errors.Is`. Use `%v` at a boundary where you deliberately hide an
  implementation detail (don't leak `*pq.Error` from a storage-agnostic package).
- **Inspect with `errors.Is` and `errors.As`** (or `errors.AsType` on Go 1.26+), never
  `==` or a type assertion on a possibly-wrapped error, and never by matching the
  message string.
- **Combine several errors with `errors.Join`,** for example from cleanup or validation.

### Designing error values

| Callers need to... | Message is... | Provide |
|---|---|---|
| Not distinguish it | static | `errors.New` inline |
| Not distinguish it | dynamic | `fmt.Errorf` |
| Match it | static | exported sentinel: `var ErrNotFound = errors.New("not found")` |
| Match it and read fields | dynamic | exported type: `type NotFoundError struct{ Key string }` |

Export a sentinel or type only when callers really need to branch on it; each one is a
compatibility promise. Error types implement `Error() string` on the pointer or value
consistently and implement `Unwrap() error` if they wrap a cause.

### Panics

- **Don't panic for ordinary errors.** A panic means a programmer bug or an impossible
  state. Never let a panic escape a library's public API to report bad input.
- `MustX` helpers that panic are fine only for program initialization with constant
  input: `regexp.MustCompile` in a package-level `var`, or test setup.
- Use `recover` only at a boundary that must stay up (an HTTP server already does this
  per request) and convert to an error there. Don't use panic/recover as control flow.
- **Always use the comma-ok form for type assertions** unless a failure is a bug you want
  to crash on: `s, ok := v.(string)`.

## 7. Everyday idioms

- **Keep the happy path at the left margin.** Return early; no `else` after a block that
  returns. Deep nesting is the strongest single smell in Go code.
- **Scope variables tightly:** `if err := d.Decode(&v); err != nil { ... }`. Don't
  shorten so far that a name's scope ends before its last use reads clearly.
- **Declarations:** `var x T` for an intentional zero value, `x := value` otherwise.
  Group related `const`, `var`, and `type` declarations in parenthesized blocks.
- **`switch` over long `if`/`else if` chains.** Remember `break` inside a `switch` in a
  `for` loop breaks the switch; use a labeled `break`.
- **Strings:** `+` for joining two or three pieces, `fmt.Sprintf` when formatting,
  `strings.Builder` when building in a loop, `strings.Join` for lists. `strconv` for
  number conversions (faster and clearer than `fmt.Sprint`). Use `%q` for values in
  messages so empty and whitespace strings are visible. Raw strings (`` `...` ``) avoid
  escaping.
- **Named results** only when they document two results of the same type or a deferred
  closure must modify the result. **Naked returns** only in functions a few lines long.
- **Use the modern standard library**, gated on the module's `go` version:
  `slices`, `maps`, `cmp`, `min`/`max`, `clear` (1.21); `for i := range n` and
  per-iteration loop variables, so no more `x := x` copies (1.22); iterator functions
  and `iter.Seq` (1.23); `strings.Lines`, `strings.SplitSeq`, `omitzero`, `os.Root` for
  untrusted paths, `t.Context`, `b.Loop`, `go tool` dependencies (1.24);
  `sync.WaitGroup.Go`, `testing/synctest` (1.25); `errors.AsType`, `new(expr)` for
  pointers to values (1.26). `go fix ./...` applies many of these automatically.
- **Logging:** `log/slog` with key-value attributes for structured logs in services;
  `fmt.Fprintln(os.Stderr, ...)` is fine for a CLI's own output. Libraries generally
  don't log; they return errors and let the application decide.
- **Randomness:** `crypto/rand` for keys, tokens, and anything secret
  (`rand.Text`, 1.24+, gives a ready-made token); `math/rand/v2` for everything else.

## 8. Concurrency

- **Every goroutine needs a known way to stop.** Before writing `go`, know who waits for
  it and what makes it exit: a closed channel, a cancelled `context`, or the end of its
  input. A goroutine blocked forever on a channel is a leak. No goroutines in `init`.
- **Wait for goroutines** with `sync.WaitGroup` (`wg.Go(func() {...})` on Go 1.25+) or
  `golang.org/x/sync/errgroup` when they can fail. A type that starts background work
  has a `Close` or `Stop` method that stops and waits for it.
- **Prefer synchronous APIs.** Return results directly; let the caller add concurrency.
  It's easy to wrap a synchronous call in a goroutine and nearly impossible to undo an
  asynchronous one.
- **`context.Context`** is the first parameter, named `ctx`, of anything that does I/O,
  blocks, or calls something that does. Never store it in a struct, never pass `nil`
  (use `context.TODO()`), and never define your own context type. Always `defer
  cancel()` right after `context.WithTimeout`/`WithCancel`. Use context values only for
  request-scoped data that crosses API boundaries (trace IDs), never for optional
  parameters.
- **Channels** are for passing ownership and signaling. Buffer size is zero or one;
  anything bigger needs a comment on how the size was chosen and what happens when it
  fills. Declare direction in signatures (`<-chan T`, `chan<- T`). The sender closes,
  never the receiver.
- **Mutexes** guard state; use them rather than channels when that's all you need. The
  zero value is ready, so don't allocate one with `new`. Put the mutex directly above the
  fields it guards, keep critical sections short, never hold a lock while calling
  unknown code or doing I/O, and use `defer mu.Unlock()` unless the section is a hot
  path. Use typed atomics (`atomic.Int64`, `atomic.Pointer[T]`) for single values.
- **Run tests with `-race`.** A data race is undefined behavior in Go, not a benign
  glitch, and the race detector finds most of them.
- Document whether a type is safe for concurrent use; assume it isn't unless it says so.

## 9. Documentation and comments

- **Every exported name gets a doc comment,** a full sentence that starts with the name:
  `// Parse reads a semantic version string and ...` (types may start "A" or "An":
  `// A Reader serves ...`). Boolean functions say "reports whether". Every package gets one package
  comment, `// Package semver parses ...`, in exactly one file (`doc.go` if long).
- Use doc-comment syntax: `[Name]` and `[pkg.Name]` links, `# Heading`, lists, and
  indented code blocks. Start a paragraph with `Deprecated:` to deprecate an identifier,
  saying what to use instead.
- **Document what the signature can't say:** which errors callers can match, whether
  `nil` is allowed, who closes what, concurrency safety, and non-obvious cost. Don't
  restate the name ("Remove removes"). Don't document that a ctx-taking function honors
  cancellation; that's assumed.
- **Write runnable examples** (`func ExampleParse()` with an `// Output:` comment) for
  important APIs; they are compiled, tested, and shown in the docs.
- `//` comments explain why, not what. `// TODO(name or issue): ...` for known gaps.
  Comment on a non-obvious constant's origin. No commented-out code.

## 10. Tests

- **Use the standard `testing` package** and plain comparisons. Failure messages name the
  function, the input, and give got before want:

  ```go
  if got := Abs(tc.in); got != tc.want {
  	t.Errorf("Abs(%v) = %v, want %v", tc.in, got, tc.want)
  }
  ```

- **Compare whole structs with `cmp.Diff`** (`github.com/google/go-cmp`) and print the
  diff with the direction labeled: `t.Errorf("Load() mismatch (-want +got):\n%s", diff)`.
- **No assertion libraries in new code.** The Go wiki and the Google guide reject them
  because they stop at the first failure and produce generic messages. If the project
  already uses `testify` consistently, follow the project.
- **Table-driven tests** when cases share logic, with named fields and `t.Run(tc.name,
  ...)` subtests with readable names. Write separate test functions when cases need
  different logic; don't grow a table full of flags and branches.
- **`t.Error` to keep going, `t.Fatal` when continuing is pointless,** such as a failed
  setup. Never call `t.Fatal` from a goroutine other than the test's own.
- **Test helpers** call `t.Helper()` first, and use `t.Cleanup`, `t.TempDir`,
  `t.Setenv`, and `t.Context()` (1.24+) instead of hand-rolled teardown.
- **Test behavior, not implementation.** Check error semantics with `errors.Is`/`As`,
  not message text. Prefer real implementations and fakes (an in-memory store,
  `httptest.Server`) to mocks that assert call sequences.
- **Black-box tests** go in `package foo_test` and use only the exported API; white-box
  tests of internals stay in `package foo`. Shared fakes for other packages' tests go in
  a `footest` package.
- **Make time and concurrency testable:** inject a clock or use `testing/synctest`
  (1.25+) rather than `time.Sleep` in tests.
- **Fuzz** parsers of untrusted input with `func FuzzXxx(f *testing.F)`. Benchmark with
  `for b.Loop()` (1.24+) and compare runs with `benchstat`.

## 11. Modules and compatibility

- **Dependencies cost** build time, supply-chain exposure, and upgrade work. Prefer the
  standard library; add a dependency only for real value. Commit `go.sum`. Track dev
  tools with the `tool` directive in `go.mod` (1.24+), not a `tools.go` file.
- **The `go` directive is the oldest Go you support.** Don't raise it casually: it forces
  every importer to upgrade.
- **For exported packages, every exported identifier is a promise.** Compatible
  changes: adding functions, adding methods to concrete types, adding fields to structs
  callers construct with field names, adding options to an options struct. Breaking
  changes: changing a signature, adding a method to an exported interface, removing or
  renaming anything, or making a comparable struct non-comparable.
- **Evolve instead of break:** add `QueryContext` beside `Query`, mark the old one
  `Deprecated:`, and keep it working. A breaking redesign is a new major version with a
  `/v2` module path.
- Keep options structs and returned concrete types, not interfaces, in APIs you expect
  to grow; both can be extended compatibly.

## 12. Performance

Measure before optimizing: write a benchmark, profile with `pprof`, and compare with
`benchstat`. Then, in rough order of payoff: preallocate slices and maps with known
sizes; `strconv` instead of `fmt` for conversions; build strings with `strings.Builder`;
avoid converting the same string to `[]byte` repeatedly; reuse buffers in hot loops;
reach for `sync.Pool` only with profiling evidence. Don't trade clarity for speed in code
that isn't hot.

## 13. Changing someone else's code

- Fix every smell the request is about, not just the easy ones: ignored errors, panics
  on bad input, `GetX` getters, `bool` parameters, deep nesting, stuttering names,
  mutable globals, goroutines without a stop, nondeterministic map order in output,
  `interface{}` everywhere.
- Keep behavior identical unless changing it is the point: the same results, the same
  output bytes, the same errors callers match on. Turning a panic or `os.Exit` in
  library code into a returned error is the change callers want. Changing an exported
  signature is not free; when you must, list the before and after and why.
- Preserve quirks you don't understand and flag them instead of silently fixing them.
- When the code has no tests, pin current behavior with a few before you refactor.

## 14. Final checklist

Before returning Go code, confirm:

- gofmt, `go vet`, and `go test -race` are clean; the code compiles against the
  module's `go` version.
- Every error is handled once: returned with `%w` context at the end, or deliberately
  handled. No `_ =` on an error without a comment; no panics for expected failures.
- Only `main` calls `os.Exit` or `log.Fatal`.
- Names: no stutter, no `Get` prefixes, correct initialisms, no `util` packages.
- Interfaces are small and defined by consumers; functions return concrete types.
- No naked `bool` parameters in exported APIs; enums are typed constants.
- Every goroutine has an owner who waits for it and a way to stop; `ctx` is the first
  parameter of blocking calls.
- Map iteration order never reaches output or test comparisons.
- Exported names have doc comments that start with the name.
- Tests are table-driven where it helps, report got and want, and use no assertion
  library unless the project already does.

## References

Read these when you need the reasoning behind a rule or a full checklist. Each is a
condensed digest of one source.

- `references/effective-go.md` (https://go.dev/doc/effective_go): the language's own
  idioms: formatting, naming, control flow, data, interfaces, embedding, concurrency.
- `references/go-code-review-comments.md` (https://go.dev/wiki/CodeReviewComments and
  https://go.dev/wiki/TestComments): the Go team's review checklist and test advice.
- `references/google-go-style-guide.md` (https://google.github.io/styleguide/go/):
  style principles, decisions, and best practices: naming, errors, docs, tests, options.
- `references/uber-go-style-guide.md` (https://github.com/uber-go/guide): concrete
  production rules: interfaces, mutexes, errors, goroutines, performance, patterns.
- `references/doc-comments.md` (https://go.dev/doc/comment): doc comment syntax and
  what each kind of declaration should say.
- `references/modules-and-modern-go.md` (https://go.dev/doc/modules/layout,
  https://go.dev/blog/module-compatibility, release notes): module layout, API
  evolution, and which features arrived in which Go version.
