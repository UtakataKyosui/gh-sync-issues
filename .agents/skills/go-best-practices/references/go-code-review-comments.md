# Go Code Review Comments and Test Comments (digest)

Sources: the Go wiki's *Go Code Review Comments*, https://go.dev/wiki/CodeReviewComments ,
and its companion *Go Test Comments*, https://go.dev/wiki/TestComments . Common review
feedback on Go code, maintained by the Go team as a supplement to Effective Go. Each rule
below keeps the wiki's section name, which is how reviewers cite it.

## Code Review Comments

- **Gofmt.** Run gofmt (or goimports) on every change; most mechanical style debates are
  then settled.
- **Comment Sentences.** Comments documenting declarations are full sentences, start
  with the name being described, and end with a period.
- **Contexts.** `context.Context` carries security credentials, tracing, deadlines, and
  cancellation across API and process boundaries. Functions that use one take it as
  their first parameter: `func F(ctx context.Context, ...)`. A function that's never
  request-specific may use `context.Background()`, but err on the side of passing one.
  Don't add a Context field to a struct type; add a `ctx` parameter to each method that
  needs it (exception: methods whose signature must match an interface in a library you
  don't control). Don't create custom Context types or use interfaces other than
  `context.Context` in signatures. Put application data in parameters, receivers,
  globals, or, if it truly belongs there, a Context value. Contexts are immutable, so
  it's fine to pass the same one to several calls sharing a deadline and cancellation.
- **Copying.** Be careful copying a struct from another package: copying a
  `bytes.Buffer` makes the copy alias the original's array. Don't copy a value of type
  `T` if its methods are on `*T`.
- **Crypto Rand.** Never use `math/rand` or `math/rand/v2` to generate keys, even
  throwaway ones. Use `crypto/rand.Reader`, or `crypto/rand.Text` for text.
- **Declaring Empty Slices.** Prefer `var t []string` (a nil slice) to `t := []string{}`.
  They're functionally equivalent for `len`, `cap`, and `append`. Exception: when encoding
  JSON, a nil slice encodes to `null` and `[]string{}` to `[]`. Don't design interfaces
  that distinguish nil and empty slices; that leads to subtle bugs.
- **Doc Comments.** All top-level exported names have doc comments, as should
  non-trivial unexported declarations.
- **Don't Panic.** Don't use panic for normal error handling. Use `error` and multiple
  return values.
- **Error Strings.** Not capitalized (unless they begin with a proper noun or acronym)
  and no trailing punctuation, because they're usually printed after other context:
  `fmt.Errorf("something bad")`, so that `log.Printf("Reading %s: %v", filename, err)`
  doesn't produce a capital letter mid-message. Logging, which is line-oriented, is
  different.
- **Examples.** When adding a new package, include examples of intended usage: a
  runnable `Example` function or a simple test demonstrating a full call sequence.
- **Goroutine Lifetimes.** When you spawn goroutines, make it clear when or whether they
  exit. Goroutines leak when blocked on channel sends or receives; the garbage collector
  won't terminate one blocked on an unreachable channel. Even a goroutine that doesn't
  leak makes trouble if left running when no longer needed, as it can modify data no
  longer in use. Keep concurrent code simple enough that lifetimes are obvious, or
  document when and why goroutines exit.
- **Handle Errors.** Don't discard errors with `_`. If a function returns an error,
  check it: handle it, return it, or, in truly exceptional situations, panic.
- **Imports.** Avoid renaming imports except to avoid a collision; good package names
  shouldn't need renaming. Rename the most local or project-specific import on collision.
  Organize in groups with blank lines between them; the standard library is always the
  first group.
- **Import Blank.** Packages imported only for side effects (`import _ "pkg"`) belong in
  the main package or in tests that need them.
- **Import Dot.** `import .` is useful only in tests that can't be in the package being
  tested because of import cycles. Don't use it otherwise; it hides where names come from.
- **In-Band Errors.** Don't return `-1`, `nil`, or `""` to signal errors or missing
  results. Return an additional value: an `error`, or a `bool` named `ok`. This prevents
  callers from using a result as if it were valid, and makes code like
  `Parse(Lookup(key))` a compile error instead of a silent bug.
- **Indent Error Flow.** Keep the normal code path at minimal indentation and indent the
  error handling, dealing with it first. Don't write `if err != nil { ... } else
  { normal code }`; write `if err != nil { return }` then the normal code. If an `if`
  has an init statement whose variable is used afterward, move the declaration to its
  own line.
- **Initialisms.** Words that are initialisms or acronyms have a consistent case:
  `URL` or `url`, never `Url`; `ServeHTTP`, not `ServeHttp`; `appID`, not `appId`;
  `xmlHTTPRequest` or `XMLHTTPRequest`. This applies to generated code from protocol
  buffers too, where you can.
- **Interfaces.** Interfaces generally belong in the package that uses values of the
  interface type, not the package that implements them. The implementing package returns
  concrete (usually pointer or struct) types, so new methods can be added without
  extensive refactoring. Don't define interfaces on the implementor side "for mocking";
  design the API so it can be tested using the real implementation's public API. Don't
  define interfaces before they are used: without a realistic example of usage it's too
  hard to see whether an interface is even necessary, let alone what methods it needs.
- **Line Length.** No rigid limit. Avoid uncomfortably long lines, but don't add line
  breaks just to keep lines short when they're more readable long. Long lines usually
  come from long names; fix the names. Break lines by meaning, not by length.
- **Mixed Caps.** `MixedCaps` or `mixedCaps`, never underscores, even where other
  languages' conventions differ: an unexported constant is `maxLength`, not `MaxLength`
  or `MAX_LENGTH`.
- **Named Result Parameters.** Don't name results just to avoid declaring a variable
  inside the function; that trades minor brevity for verbose docs. Name them when a
  function returns two or more of the same type (`(lat, long float64)`), or when a
  deferred closure must change a result.
- **Naked Returns.** A bare `return` with named results is fine only in small functions.
  In medium-sized ones, be explicit.
- **Package Comments.** Must appear adjacent to the package clause with no blank line,
  in the form `// Package math provides ...`. For `main`, use `// Binary seedgen ...` or
  `// Command seedgen ...` naming the binary.
- **Package Names.** All references to names in a package use the package name, so you
  can omit it from identifiers: in `chubby`, the type is `File` (clients write
  `chubby.File`), not `ChubbyFile`. Avoid meaningless names such as `util`, `common`,
  `misc`, `api`, `types`, and `interfaces`.
- **Pass Values.** Don't pass pointers as function arguments just to save a few bytes.
  If a function refers to its argument `x` only as `*x` throughout, it shouldn't take a
  pointer. This doesn't apply to large structs or small structs that might grow.
- **Receiver Names.** A short abbreviation of the type, often one or two letters (`c` or
  `cl` for `Client`), used consistently across all methods. Never generic names such as
  `me`, `this`, or `self`.
- **Receiver Type.** Pointer when the method mutates the receiver, when the receiver
  contains a `sync.Mutex` or similar, when it's a large struct or array, or when in doubt.
  Value for maps, funcs, chans, slices that aren't resliced, and small immutable types
  such as `time.Time` or basic types. Don't mix receiver types on one type; choose
  pointers or values for all of its methods.
- **Synchronous Functions.** Prefer synchronous functions, which return results directly
  or finish callbacks and channel operations before returning, to asynchronous ones.
  They keep goroutines localized, are easier to reason about, and are easier to test.
  Callers who need concurrency can add it by calling from a goroutine; removing
  unnecessary concurrency at the call site is hard or impossible.
- **Useful Test Failures.** Failure messages say what was wrong, with what inputs, what
  was actually got, and what was expected:
  `t.Errorf("Foo(%q) = %d; want %d", tt.in, got, tt.want)`. Note the order: actual
  before expected. If that's a lot of typing, use a table-driven test.
- **Variable Names.** Short rather than long, especially for local variables with limited
  scope: `c` over `lineCount`, `i` over `sliceIndex`. The further from its declaration
  a name is used, the more descriptive it must be. Receivers: one or two letters. Common
  variables such as loop indices and readers: a single letter (`i`, `r`). Unusual
  things and globals: more descriptive names.

## Test Comments

- **Assert Libraries.** Avoid them. They either stop the test early (so you see one
  failure at a time) or omit relevant context about what the test was doing. Use plain
  `if` comparisons and helpful `t.Errorf` messages, with `cmp` for complex values.
- **Choose Human-Readable Subtest Names.** `t.Run` names show up in output and in
  `-run` filters; make them readable and avoid characters that need escaping.
- **Compare Full Structures.** Compare whole structs or slices with `cmp.Equal` /
  `cmp.Diff` rather than field by field, so new fields are covered automatically.
- **Compare Stable Results.** Don't compare output that depends on things you don't
  control, such as `json.Marshal` byte output or map order. Parse it and compare the
  semantic content.
- **Equality Comparison and Diffs.** `==` for scalars; `cmp.Equal` for structs and
  slices, with options for unexported fields or approximate floats; `cmp.Diff` to show
  what differs. `reflect.DeepEqual` is fragile (it compares unexported fields and
  treats nil and empty differently) and gives no diff.
- **Got before Want.** Print the actual value first: `YourFunc(%v) = %v, want %v`.
  For diffs, state the direction: `(-want +got)`.
- **Identify the Function.** Name the function under test in the message:
  `YourFunc(%v) = %v, want %v`, not just `got %v, want %v`.
- **Identify the Input.** Include the input when it's short; for large inputs, give the
  test case a descriptive name and print that.
- **Keep Going.** Use `t.Error` so one run reports every failure. Use `t.Fatal` only
  when a failure makes later checks meaningless, such as a failed setup.
- **Mark Test Helpers.** A helper that fails a test calls `t.Helper()` so failures are
  reported at the caller's line. Helpers fail on setup problems; don't hide the test's
  own assertions in them.
- **Print Diffs.** For large outputs, print a diff rather than both values in full.
- **Table-Driven Tests vs Multiple Test Functions.** Use a table when many cases share
  the same logic. When cases need different setup or checks, write separate test
  functions; a table full of booleans that switch logic is harder to read than separate
  tests.
- **Test Error Semantics.** Check that an error is the right kind with `errors.Is` or
  `errors.As`, or just that it's non-nil when that's all callers care about. Don't
  compare error strings; messages change.
