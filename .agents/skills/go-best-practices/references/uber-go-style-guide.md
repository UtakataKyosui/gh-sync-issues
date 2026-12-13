# Uber Go Style Guide (digest)

Source: *Uber Go Style Guide*, https://github.com/uber-go/guide/blob/master/style.md .
Conventions from one of the largest production Go codebases, written as concrete
Bad/Good pairs. More prescriptive than the Google guide, and strongest on concurrency,
errors, and API hazards. Cite as "Uber Go Style Guide: <section>".

Where Uber differs from the other sources, the main `SKILL.md` notes it. The two places
this skill deliberately departs from Uber are marked **(we differ)** below.

## Guidelines

- **Pointers to interfaces:** almost never needed. Pass interfaces as values; the
  underlying data can still be a pointer.
- **Verify interface compliance** at compile time where it matters (exported types that
  must implement an interface as part of their API contract):
  `var _ http.Handler = (*Handler)(nil)`. The right-hand side is the zero value of the
  asserted type: `nil` for pointer types, `LogHandler{}` for structs.
- **Receivers and interfaces:** value-receiver methods can be called on values and
  pointers; pointer-receiver methods only on pointers or addressable values. A value
  type satisfies an interface only if all its methods have value receivers.
- **Zero-value mutexes are valid:** `var mu sync.Mutex`, not `mu := new(sync.Mutex)`.
  Don't embed the mutex in a struct, even an unexported one; use a named `mu` field so
  `Lock`/`Unlock` don't become part of the type's API.
- **Copy slices and maps at boundaries:** when receiving a slice or map you'll store,
  copy it (the caller may mutate it later). When returning internal state, return a
  copy. Today, `slices.Clone` and `maps.Clone`.
- **Defer to clean up** files and locks. The overhead is tiny; the readability and
  safety gain is large. Only avoid it where you've measured nanosecond-level hot paths.
- **Channel size is one or none.** Any other size needs scrutiny: how was it chosen,
  what prevents it filling under load, and what happens when it does?
- **Start enums at one** (`iota + 1`) so the zero value means "unset", unless the zero
  value is the sensible default.
- **Use `time`:** `time.Time` for instants, `time.Duration` for periods. With external
  systems, use `time.Time`/`Duration` through flags, JSON (`time.Time` marshals as
  RFC 3339), and SQL; when you can't, put the unit in the field name (`IntervalMillis`)
  and use RFC 3339 for timestamp strings.

### Errors

- **Error types**, by need:

  | Caller needs to match? | Message | Use |
  |---|---|---|
  | No | static | `errors.New` |
  | No | dynamic | `fmt.Errorf` |
  | Yes | static | top-level `var` with `errors.New` |
  | Yes | dynamic | custom `error` type |

  Exporting a sentinel or type makes it part of your public API.
- **Error wrapping:** return the error as-is when there's no context to add; otherwise
  `fmt.Errorf` with `%w` if callers should be able to match the cause, `%v` to
  obfuscate it. Keep context succinct; avoid "failed to", which piles up as the error
  climbs the stack: `"new store: %w"`, not `"failed to create new store: %w"`.
- **Error naming:** sentinels use `Err` (exported) or `err` (unexported) prefix:
  `ErrBrokenLink`, `errNotFound`. Custom error types use the `Error` suffix:
  `NotFoundError`, `resolveError`.
- **Handle errors once:** a caller should do one thing with an error: return it
  (wrapped or not), log it and degrade gracefully, match it and handle it, or wrap and
  return it. Not log and return; that produces noisy duplicate logs.
- **Handle type assertion failures:** always the comma-ok form; a single-return
  assertion panics on the wrong type.
- **Don't panic** in production code; return errors. Panics are for truly irrecoverable
  situations such as nil dereferences. Program initialization is the exception:
  `template.Must` at startup is fine. In tests, prefer `t.Fatal` to panic.
- **Use typed atomics.** Uber recommends `go.uber.org/atomic`. **(we differ)** Since
  Go 1.19 the standard `sync/atomic` has typed `atomic.Int64`, `atomic.Bool`, and
  `atomic.Pointer[T]`, which give the same safety without a dependency.
- **Avoid mutable globals.** Use dependency injection: put the function or value in a
  struct field so tests can replace it without patching package state.
- **Avoid embedding types in public structs.** Embedding leaks the inner type's
  implementation, makes it impossible to evolve, and obscures documentation. Write the
  delegating methods by hand; it's more typing and much safer.
- **Avoid using built-in names** (`error`, `string`, `len`, `copy`, `new`) as variables,
  fields, or functions. Shadowing them causes confusing bugs; `go vet` won't catch all
  of them.
- **Avoid `init()`.** Where unavoidable, it must be completely deterministic, not depend
  on other `init` ordering, not access global or environment state, and not do I/O.
  Prefer package-level `var` initialized by a function, or explicit setup.
- **Exit in main:** only `main` calls `os.Exit` or `log.Fatal*`; everything else returns
  errors. **Exit once:** put the program's logic in `run() error` and have `main` call
  `os.Exit` in one place, so deferred cleanups in `run` always execute.
- **Use field tags in marshaled structs** (`json:"price"`), so a Go-side rename can't
  break the wire contract.
- **Don't fire-and-forget goroutines.** Every goroutine must have a predictable stop
  time or a way to be signaled to stop, and code must be able to wait for it.
  `go.uber.org/goleak` can check for leaks in tests. Wait with `sync.WaitGroup` for
  many or a `done` channel for one. **No goroutines in `init()`**; expose an object
  with a `Shutdown`/`Close` method that stops and waits.

## Performance (hot paths only)

- **Prefer `strconv` over `fmt`** for converting primitives to and from strings; it's
  about twice as fast and allocates less.
- **Avoid repeated string-to-byte conversions:** convert once outside the loop.
- **Specify container capacity:** `make(map[K]V, hint)` and `make([]T, 0, n)` when the
  size is known, to avoid regrowth. Map hints don't guarantee no allocation; slice
  capacity does.

## Style

- **Avoid overly long lines:** soft limit of 99 characters. **(we differ)** The Go team
  and Google set no limit and say to break lines by meaning, not length; this skill
  follows them, though a very long line usually means a name or expression needs work.
- **Be consistent:** within a package at least; consistency beats any single rule.
- **Group similar declarations** in `import`, `const`, `var`, and `type` blocks; group
  only related things. Group local variables declared together too.
- **Import group ordering:** standard library, then everything else, separated by a
  blank line.
- **Package names:** lowercase, no underscores or capitals, short and succinct, not
  plural, and not `common`, `util`, `shared`, or `lib`.
- **Function names:** `MixedCaps`; tests may use underscores to group cases
  (`TestMyFunction_WhatIsBeingTested`).
- **Import aliasing:** required only when the package name doesn't match the last path
  element (`client "example.com/client-go"`, or versioned paths such as `trace/v2`).
  Otherwise only to resolve conflicts.
- **Function grouping and ordering:** sort functions in rough call order, grouped by
  receiver. Exported functions come first, after `struct`, `const`, and `var`
  definitions. `newXYZ`/`NewXYZ` appears right after the type, before its methods.
  Plain utility functions go at the end of the file.
- **Reduce nesting:** handle errors and special cases first and return early or
  `continue`. **Unnecessary else:** if both branches set a variable, set the default
  first and override in an `if`.
- **Top-level variable declarations:** `var _s = F()` without a type unless the type
  differs from the expression's (`var _e error = F()` when `F` returns a concrete type).
- **Prefix unexported globals with `_`:** Uber's rule, to make globals visible at use
  sites; errors use the `err` prefix instead. **(we differ)** The standard library,
  the Go team, and Google don't do this, and it's not idiomatic outside Uber. Follow it
  only in a codebase that already does.
- **Embedding in structs:** embedded fields go at the top of the field list, separated
  by a blank line. Embed only when it adds tangible benefit, and never a mutex. An
  embedded type should not affect the outer type's zero-value usefulness or expose
  unrelated methods.
- **Local variable declarations:** `:=` when setting an explicit value; `var` when the
  zero value is intended (`var filtered []int`).
- **nil is a valid slice:** return `nil` rather than `[]int{}`; check `len(s) == 0`;
  the zero-value slice is usable with `append` immediately.
- **Reduce scope of variables:** `if err := os.WriteFile(...); err != nil`, unless the
  result is needed after the `if`. Don't reduce scope where it would add nesting.
- **Avoid naked parameters:** add C-style comments for unclear literals:
  `printInfo("foo", true /* isLocal */, true /* done */)`. Better, replace naked
  `bool`s with custom types: `type Region int` with named constants.
- **Use raw string literals** to avoid escaping.
- **Initializing structs:** always use field names (except in small test tables with
  three or fewer fields). Omit zero-value fields unless they add context. Use
  `var user User` for an all-zero struct. Use `&T{Name: "x"}` rather than `new(T)`
  followed by assignments.
- **Initializing maps:** `make(map[K]V)` for empty maps populated later (with a size
  hint if known); a map literal for a fixed set of entries.
- **Format strings outside Printf:** declare them `const` so `go vet` can check them.
- **Naming Printf-style functions:** end with `f` (`Wrapf`) so `go vet` checks their
  format strings automatically.

## Patterns

- **Test tables:** use table-driven tests with subtests for repeated logic. Name the
  slice `tests` and each case `tt` (Uber's convention; `tc` is equally common), and
  use `give`/`want` prefixes for inputs and outputs.
- **Avoid unnecessary complexity in table tests:** if cases need conditional
  assertions, mock setup branching, or several `shouldX` flags, split them into
  separate tests. A table should have a single, simple execution path.
- **Parallel tests:** with `t.Parallel()`, every case runs concurrently, so cases must
  not share mutable state. (Since Go 1.22 the loop variable is per-iteration, so the
  old `tt := tt` copy is no longer needed.)
- **Functional options:** an opaque `Option` interface (with an unexported `apply`
  method) and `WithX` constructors, accepted as `...Option`. Use for optional arguments
  in constructors and public APIs you expect to grow, especially with three or more
  arguments. Implement options as an interface rather than closures, so they can be
  compared, printed, and tested.

## Linting

Lint consistently across a codebase. Minimum set: `errcheck`, `goimports`, `revive`
(the successor to the deprecated `golint`), `govet`, and `staticcheck`, run through
`golangci-lint`.
