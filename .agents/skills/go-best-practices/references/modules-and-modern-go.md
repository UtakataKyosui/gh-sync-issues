# Modules, compatibility, and modern Go (digest)

Sources:

- *Organizing a Go module*, https://go.dev/doc/modules/layout
- *Keeping Your Modules Compatible*, https://go.dev/blog/module-compatibility
- *Working with Errors in Go 1.13*, https://go.dev/blog/go1.13-errors
- The Go release notes, https://go.dev/doc/devel/release (1.18 through 1.27)

Read this when laying out a module, changing an exported API, or deciding whether a
language feature or library function is available at the module's `go` version.

## Module layout

- **Basic package:** all code in the module root. `go.mod` says
  `module github.com/someuser/modname`, and the package name matches the last path
  element. Split code across several files freely; tests sit beside the code.
- **Basic command:** a `main` package at the root, installable with
  `go install github.com/someuser/modname@latest`.
- **Supporting packages:** put them under `internal/`. Code in `internal/` can be
  imported only from within the module's tree, so its API can change freely. The Go
  team recommends keeping packages in `internal` as much as possible.
- **Multiple packages:** subdirectories, each one importable package
  (`modname/auth`, `modname/hash`). Shared non-public code still goes in `internal/`.
- **Multiple commands:** `cmd/<name>/main.go` for each binary.
- **Server projects:** typically not imported by others, so keep almost everything in
  `internal/`, with commands under `cmd/`. Non-Go files (OpenAPI specs, configs, web
  assets) can live in their own top-level directories.
- There is no official `pkg/` convention, and `src/` doesn't belong in a Go module.

## Keeping modules compatible

**The rule: add, don't change or remove.** A breaking change to a v1+ module needs a new
major version with a `/vN` path suffix, which is hard on every user. Usually you can
avoid it.

- **No change to a function signature is backward compatible,** not even adding a
  variadic parameter: `var f func(string) = pkg.Run` stops compiling. Add a new
  function instead, as `database/sql` added `QueryContext` beside `Query`, with the old
  one calling the new one.
- **Plan for optional arguments** with an options struct (`tls.Dial(network, addr,
  config *Config)`) or option functions (`grpc.Dial(target, opts...)`). The blog calls
  the choice largely a matter of style; both extend compatibly. A config struct can
  also be the receiver of the new method (`net.ListenConfig.Listen`).
- **Adding a method to an exported interface breaks every implementation.** Define a
  new interface with the method and check for it dynamically (`archive/tar` checks
  whether its `io.Reader` is also an `io.Seeker`). Better, return concrete types from
  constructors so you can add methods later. If users must not implement an interface,
  give it an unexported method, as `testing.TB` does.
- **Behavior changes break users too,** even when code still compiles. Add a
  configuration method instead of changing defaults
  (`json.Decoder.DisallowUnknownFields`).
- **Structs:** adding fields is usually safe (callers use keyed literals). But adding a
  non-comparable field (slice, map, func) to an all-comparable struct breaks users who
  compare it or use it as a map key. Prevent comparison up front, if you want that, with
  a `_ [0]func()` field.
- Tooling: `gorelease` (golang.org/x/exp) reports incompatible changes before a release.

## Errors since Go 1.13

- An error can wrap another by implementing `Unwrap() error` (or `Unwrap() []error`
  for multiple, Go 1.20+). `fmt.Errorf` with `%w` produces one.
- `errors.Is(err, ErrNotFound)` walks the chain comparing to a value;
  `errors.As(err, &target)` walks it looking for a type. Use them instead of `==` and
  type assertions on anything that might be wrapped. Go 1.26 adds the generic
  `errors.AsType[*PathError](err)`, which returns the value and an ok bool.
- A type can define `Is(target error) bool` or `As(any) bool` to customize matching.
- **Whether to wrap:** wrapping makes the wrapped error part of your API. Wrap when you
  promise callers they can inspect it; use `%v` when the underlying error is an
  implementation detail. In the blog's words: "Do not wrap an error when doing so
  would expose implementation details."
- Errors and package APIs: document which errors a function can return. Return sentinels
  or types callers can test with `errors.Is`/`As`, and don't make callers match strings.

## Which Go added what

Check the module's `go` directive before using anything here. `go vet`'s `stdversion`
check (run by `go test` from Go 1.27) reports standard library symbols too new for the
declared version.

| Go | Language | Library and tools |
|---|---|---|
| 1.18 | generics, `any`, `comparable` | fuzzing (`FuzzXxx`), workspaces (`go.work`) |
| 1.19 | | typed atomics (`atomic.Int64`, `atomic.Pointer[T]`), doc-comment links and lists |
| 1.20 | | `errors.Join`, multiple `%w` in one `Errorf`, `context.WithCancelCause` |
| 1.21 | `min`, `max`, `clear` builtins | `slices`, `maps`, `cmp`, `log/slog`, `sync.OnceFunc`/`OnceValue`, `context.AfterFunc`/`WithoutCancel`, `toolchain` directive |
| 1.22 | per-iteration loop variables, `range` over int | `math/rand/v2`, `net/http` method and wildcard patterns (`"GET /items/{id}"`), `cmp.Or`, `slices.Concat` |
| 1.23 | `range` over functions | `iter.Seq`/`Seq2`, `slices.All`/`Values`/`Collect`/`Sorted`, `maps.Keys`/`Values`, `unique`, timers collected when unreferenced |
| 1.24 | generic type aliases | `tool` directive in go.mod, `t.Context`, `t.Chdir`, `b.Loop`, `os.Root`, `strings.Lines`/`SplitSeq`/`FieldsSeq`, `json` `omitzero`, `crypto/rand.Text`, `weak`, `runtime.AddCleanup` |
| 1.25 | | `sync.WaitGroup.Go`, `testing/synctest`, `t.Attr`/`t.Output`, container-aware `GOMAXPROCS`, vet `waitgroup` and `hostport` checks |
| 1.26 | `new(expr)`, self-referential generic constraints | `errors.AsType`, `go fix` modernizers, `slog.NewMultiHandler`, `t.ArtifactDir`, Green Tea GC by default |
| 1.27 | generic methods, field selectors as struct literal keys | `encoding/json/v2` and `jsontext`, `uuid`, experimental `simd`, `go doc pkg@version` and `-ex` |

### Idioms these unlock

- **1.21+:** `slices.Contains`, `slices.Index`, `slices.SortFunc(s, func(a, b T) int {
  return cmp.Compare(a.X, b.X) })`, `slices.BinarySearch`, `maps.Clone`, `min(a, b)`
  instead of hand-written helpers. `log/slog` for structured logging:
  `slog.Info("request served", "path", r.URL.Path, "status", code)`.
- **1.22+:** goroutines and closures in loops capture a fresh variable per iteration,
  so delete `v := v` copies (`go fix` does this). `for i := range 10`. Route by method
  and path in the standard mux: `mux.HandleFunc("GET /users/{id}", h)` with
  `r.PathValue("id")`.
- **1.23+:** write iterators as `func(yield func(T) bool)` and expose them as
  `iter.Seq[T]`, for example `func (s *Set[T]) All() iter.Seq[T]`. Collect keys in
  order with `slices.Sorted(maps.Keys(m))`.
- **1.24+:** `for b.Loop() { ... }` in benchmarks (no `b.ResetTimer`, no sink
  variables needed). `ctx := t.Context()` in tests. `root, err := os.OpenRoot(dir)` to
  confine file access from untrusted names. `go get -tool golang.org/x/tools/cmd/stringer`
  then `go tool stringer`.
- **1.25+:** `wg.Go(func() { ... })` replaces `wg.Add(1)`, `go func() { defer
  wg.Done(); ... }()`. `synctest.Test(t, func(t *testing.T) { ... })` runs code in a
  bubble with a fake clock, so tests of timeouts run instantly and deterministically.
- **1.26+:** `if pe, ok := errors.AsType[*fs.PathError](err); ok { ... }`.
  `Age: new(30)` for optional pointer fields. Run `go fix ./...` to apply modernizers
  across a codebase.
- **1.27+:** a generic helper that belongs to a type can be a generic method. New code
  that reads or writes JSON can use `encoding/json/v2`, which is stricter (rejects
  invalid UTF-8 and duplicate names); the v1 API stays supported.
