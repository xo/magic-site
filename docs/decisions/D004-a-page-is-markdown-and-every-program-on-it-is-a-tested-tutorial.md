# D4. A page is Markdown, and every program on it is a tested tutorial

Status: Proposed.

A page is a `.md` file, so that the web editor can open it. Anything that
is more than Markdown is a leaf directive, in `src/lib/directives.mjs`, with
an editor component in `cms/editor.js`:

- `::program{name="x"}` shows `tutorials/x/main.go`, the links to its
  sample files and its output, `tutorials/x/expected.txt`.
- `::demo` shows the demo of D7.

A page never holds a copy of a tutorial. `TestTutorials` in `tutorials/`
builds and runs each program in its folder, and compares what it prints
with its `expected.txt`. So every program on the site works with the magic
of `go.mod`, and a new version of magic that changes an answer fails the
test until a person reads the change.

A short code block in a page, which is not a whole program, is allowed for
an import or a command. A block that calls the API must compile.
