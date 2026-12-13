# Go Doc Comments (digest)

Source: *Go Doc Comments*, https://go.dev/doc/comment , the official specification of
what doc comments should say and the syntax `go doc`, pkg.go.dev, and gopls render.
gofmt reformats doc comments to the canonical syntax since Go 1.19.

A doc comment is the comment immediately before a top-level `package`, `const`,
`func`, `type`, or `var` declaration, with no blank line in between. Every exported
(capitalized) name should have one.

## What to say, by declaration kind

- **Packages:** introduce the package and give whatever information is relevant to the
  package as a whole. Start with `// Package name ...`:
  `// Package path implements utility routines for manipulating slash-separated paths.`
  One package comment per package; a long one goes in `doc.go`. Link to specs or
  overviews where useful.
- **Commands:** describe the program's behavior, not its Go symbols. Start with the
  program's name, capitalized as the first word of a sentence:
  `// Gofmt formats Go programs.` Document invocation and flags, usually as an
  indented usage block.
- **Types:** explain what each instance represents or provides:
  `// A Reader serves content from a ZIP archive.` Starting with "A" or "An" plus the
  name is fine for types. By default, a type is assumed safe for use by only one
  goroutine at a time; if it gives stronger guarantees, say so:
  `// A Regexp is safe for concurrent use by multiple goroutines, except for ...`.
  Explain what the zero value means if it's useful. Document exported fields, either in
  the type's comment or with per-field comments.
- **Funcs and methods:** say what the function returns or, for functions called for side
  effects, what it does. Refer to parameters and results by name, without backquotes
  (so avoid parameter names such as `a` that read as ordinary words). For a `bool`
  result, use "reports whether": `// HasPrefix reports whether the string s begins with
  prefix.` Say explicitly when special cases (nil, empty, negative) behave differently.
  Top-level functions are assumed safe to call from multiple goroutines; methods are
  assumed not to be unless the type or method says so.
- **Consts:** a grouped block can have one comment introducing the group, with short
  end-of-line comments on members. Typed constants are listed with their type in docs,
  so the type's comment often covers them.
- **Vars:** same as consts. Sentinel error groups usually get a one-line comment each,
  or a group comment: `// Errors returned by Read.`

## Syntax

- **Paragraphs:** spans of unindented, non-blank lines. gofmt preserves line breaks, so
  semantic linefeeds (one sentence or clause per line) are fine.
- **Notes:** `// BUG(who): text` in the package body (not a doc comment) is collected
  into a Bugs section.
- **Deprecations:** a paragraph starting `Deprecated: ` marks the item deprecated, and
  tools warn about uses. Say what to use instead and since when if relevant:
  `// Deprecated: Use [NewCipher] instead.`
- **Headings:** a line starting `# ` followed by text, surrounded by blank lines, in a
  package or command comment. (The old implicit-heading rule is gone.)
- **Links:** `[text]: URL` link targets at the end of the comment, referenced as
  `[text]`. Bare URLs are auto-linked.
- **Doc links:** `[Name]`, `[Name.Method]`, `[pkg]`, `[pkg.Name]`, and `[*pkg.Name]`
  link to Go identifiers, resolved with the file's imports. Use them generously for
  related APIs.
- **Lists:** lines starting with `-`, `*`, `+`, `•` (bullets) or a number followed by
  `.` or `)` (numbered), indented. gofmt rewrites them to a canonical form with a
  blank line before and after only when the list is "loose".
- **Code blocks:** any span of indented or blank lines not starting a list. Indent code
  with a tab after `//`. Always preceded and followed by a blank `//` line.
- **Directives:** comments such as `//go:generate` or `//go:build` (no space after
  `//`) aren't part of the doc text; gofmt moves them to the end of the comment.

## Common mistakes

- **Accidental code blocks.** Any indented line becomes code. A wrapped list item or
  command line indented with spaces becomes a separate code block and renders badly.
  Use a proper list (marker plus indent) or don't indent continuations.
- **Unindented lists and JSON** run together into one paragraph. Indent them.
- **Restating the name or signature.** `// Close closes.` says nothing. Say what the
  reader can't see: errors, ownership, concurrency, side effects, and edge cases.
- **Comments not adjacent to the declaration.** A blank line between comment and
  declaration means the comment isn't a doc comment at all.

## Examples, which are also docs

Runnable examples in `_test.go` files appear in documentation next to the item they
name and run as tests when they have an output comment:

- `func Example()` documents the package; `func ExampleParse()` the function `Parse`;
  `func ExampleVersion_String()` the method `Version.String`; add a lowercase suffix
  for variants: `func ExampleParse_prerelease()`.
- End with `// Output:` and the exact expected stdout, or `// Unordered output:` when
  order doesn't matter. Without an output comment the example compiles but doesn't run.
- Write them in the external `pkg_test` package so they use only the exported API, as
  a user would.
- `go doc -ex` (Go 1.27+) lists a package's examples.
