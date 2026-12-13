# Effective Go (digest)

Source: *Effective Go*, the Go team's guide to writing clear, idiomatic Go, at
https://go.dev/doc/effective_go . Written in 2009 and kept online as the canonical
statement of the language's idioms. It predates modules, generics, `context`, and error
wrapping, so read it for idiom and reasoning, and use the other references for those
newer topics.

## Formatting

- gofmt decides layout. Don't argue about it and don't hand-align. Tabs for
  indentation; no line-length limit, but wrap long lines with an extra tab indent.
- Fewer parentheses than C: `if`, `for`, and `switch` take none, and operator precedence
  is shorter, so spacing in `x<<8 + y<<16` reads as it binds.

## Commentary

- `//` line comments are the norm; `/* */` is for package comments in old code and for
  disabling large blocks.
- Every exported name has a doc comment, a complete sentence starting with the name, so
  `go doc` output and grep both work: `// Compile parses a regular expression and ...`.
- Group related declarations so one comment can cover them, as with a block of error
  variables.

## Names

- Visibility is the case of the first letter, so names carry semantic weight.
- **Package names:** short, concise, lowercase, single words, no underscores or
  mixedCaps. The package name is the default import name and the base name of its
  directory (`encoding/base64` is imported as `base64`). Don't worry about collisions;
  the importer can rename.
- **Use the package name to avoid stutter:** `bufio.Reader`, not `bufio.BufReader`;
  `ring.New`, not `ring.NewRing`, since `ring` exports only one type. A long doc comment
  is better than a long name.
- **Getters:** no `Get` prefix. Field `owner`, getter `Owner()`, setter `SetOwner()`.
- **Interface names:** one-method interfaces take the method name plus `-er`: `Reader`,
  `Writer`, `Formatter`, `CloseNotifier`. Honor canonical method names and signatures:
  call your string converter `String`, not `ToString`, and give `Read`, `Write`, `Close`,
  `Flush` their standard signatures and meanings or pick different names.
- **MixedCaps**, never underscores, for multiword names.

## Semicolons

The lexer inserts them, so an opening brace can't go on its own line:
`if i < f() {`, never `if i < f()` newline `{`.

## Control structures

- `if` and `switch` accept an init statement: `if err := file.Chmod(0664); err != nil`.
- When an `if` body ends in `break`, `continue`, `goto`, or `return`, omit the `else`.
  Code reads well when the successful flow runs down the page and error cases are
  handled as they arise and return.
- **Redeclaration:** `:=` may reuse an existing variable in the same scope if at least
  one other variable on the left is new; this is why `f, err :=` followed by
  `d, err :=` works.
- `for` is the only loop: C-style, condition-only, or infinite. `range` iterates over
  slices, arrays, strings (by rune), maps, channels, integers, and iterator functions. Use
  the blank identifier for unwanted values: `for _, v := range s`.
- `switch` has no automatic fall through; cases can list several values
  (`case ' ', '?', '&':`). An expressionless `switch` replaces `if`-`else` chains.
  `break` inside a `switch` exits the switch; use a label to exit an enclosing loop.
- **Type switch:** `switch t := t.(type) { case bool: ...; case *int: ... }` reuses the
  name with the right type in each case.

## Functions

- Multiple return values replace in-band errors and out-parameters:
  `func (file *File) Write(b []byte) (n int, err error)`.
- Named results document the meaning of same-typed results and are initialized to
  zero; a bare `return` returns their current values. Use sparingly.
- `defer` runs at function return, in LIFO order. Arguments are evaluated when `defer`
  executes, not when the call runs. Put the `defer f.Close()` right after the successful
  open so release sits next to acquire.

## Data

- `new(T)` returns a pointer to a zeroed `T`. **Design data structures so the zero value
  is useful without further initialization**, like `bytes.Buffer` and `sync.Mutex`.
- Composite literals (`&File{fd: fd, name: name}`) create and initialize in one
  expression; returning the address of a local is fine, the variable outlives the call.
- `make` builds slices, maps, and channels only, returning an initialized (not zeroed)
  value of the type, not a pointer.
- Arrays are values and rarely used directly. **Slices** wrap arrays and are the normal
  way to handle sequences; they share the underlying array, so a function that modifies
  slice elements affects the caller's data. `append` may reallocate, so always use its
  result: `s = append(s, x)`.
- **Maps** need `make` or a literal before writing. Lookup of a missing key returns the
  zero value; use the comma-ok form to tell absence from zero: `v, ok := m[k]`.
  `delete(m, k)` is safe even if the key is missing.
- **Printing:** `%v` prints any value (`%+v` adds field names, `%#v` Go syntax), `%T`
  the type, `%q` a quoted string. Implement `String() string` to control how a type
  prints, and don't call `Sprintf` with the receiver's own `%s` inside `String`, which
  recurses forever.

## Initialization

- Constants are built at compile time; `iota` enumerates. Attach a `String` method to
  enumerated types so they print usefully.
- Package `var` initializers can call functions and run before `init`. Each file can
  have `init` functions for setup that can't be expressed as declarations, such as
  verifying program state; keep them rare.

## Methods

- Methods can be declared on any named type in the package, not just structs.
- **Value methods can be invoked on pointers and values; pointer methods only on
  pointers** (Go takes the address automatically for addressable values). Choose pointer
  receivers when the method modifies the receiver.

## Interfaces and other types

- Interfaces specify behavior; a type implements one simply by having the methods.
  Interfaces with one or two methods are common, and a type can implement many.
- **Generality:** if a type exists only to implement an interface and has no other
  exported methods, export the constructor returning the interface and keep the type
  unexported (`crc32.NewIEEE` returns `hash.Hash32`). This is a tool for hiding a
  single implementation, not a reason to wrap every type.
- Type assertions: `str, ok := value.(string)` never panics; without `ok` a failed
  assertion panics.
- Check interface satisfaction at compile time only when no other conversion would:
  `var _ json.Marshaler = (*RawMessage)(nil)`. Don't do this for every interface.
- `http.HandlerFunc` shows the pattern of making a function type satisfy an interface.

## The blank identifier

- Discard values you don't need: `_, err := os.Stat(path)`. Never discard an error to
  make code "work".
- Silence unused imports and variables only temporarily while developing.
- `import _ "net/http/pprof"` imports a package for its side effects only.

## Embedding

- Embedding an interface in an interface unions their method sets (`ReadWriter`).
- Embedding a type in a struct promotes its methods: `bufio.ReadWriter` embeds
  `*Reader` and `*Writer`. The receiver of a promoted method is still the inner value.
  Embedding is not subclassing: the inner type doesn't know about the outer one.
- A field or method of the outer type hides one of the same name from embedded types.

## Concurrency

- **"Do not communicate by sharing memory; instead, share memory by communicating."**
  Pass ownership of data through channels so only one goroutine touches it at a time.
- Goroutines are cheap; prefix any call with `go`. A function literal launched with `go`
  is a closure over its variables.
- Unbuffered channels synchronize; buffered channels can act as semaphores to limit
  concurrency.
- Channels of channels let a client send a request carrying its own reply channel.
- **Parallelization:** split independent work across goroutines and collect results;
  `runtime.NumCPU()` reports available cores (`GOMAXPROCS` already defaults sensibly).
- A leaky buffer (a buffered channel of free buffers with a `select` default) recycles
  allocations without blocking.

## Errors

- Library routines return an `error` as their last result. Error strings identify their
  origin, with a prefix naming the operation or package: `open /etc/passwx: no such
  file or directory` comes from `*PathError`, whose fields let callers inspect details.
- Callers that care about the exact error use a type switch or assertion (today,
  `errors.As`) to get at the fields.
- **Panic** is for unrecoverable situations, such as an impossible state or failed
  initialization. Real library functions avoid it; return an error instead.
- **Recover** only inside deferred functions, to stop a panicking goroutine (such as a
  server's handler) from taking down the program, or to convert a package's internal
  panics into errors at its API boundary. Never expose such panics to callers.
