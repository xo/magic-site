# Content

This document says how a page of the site is written, and how to add a
program to a page.

## Where the pages are

A page is a Markdown file in `src/content/docs/`. Its folder is its group in
the sidebar:

| Folder     | Group               | What it holds                                                                                    |
| ---------- | ------------------- | ------------------------------------------------------------------------------------------------ |
| `start/`   | Get started         | the install, the first program and the demo                                                      |
| `guides/`  | Guides              | one task of the package `magic` on each page                                                     |
| `walk/`    | Find embedded files | the package `walk`                                                                               |
| `project/` | Project             | the comparison, the tests, the questions, the migration, the page for agents, and the about page |

`index.md` is the home page. `src/lib/groups.mjs` names the groups, and the
sidebar, `llms.txt` and the twins read it. `sidebar.order` in the front matter
of a page sets its place in its group.

## The front matter

Each page has a `title` and a `description`. The description is the text
that a search engine and `llms.txt` show, so it names the task and the names
of the API that the page uses, in one or two sentences.

## A page with a program

A guide shows one program. The program is a tutorial: a folder of
`tutorials/` that holds `main.go`, its `expected.txt`, and its sample files
in `samples/`, if it reads any. A page shows it with a directive on a line
of its own:

```markdown
::program{name="files"}
```

The directive shows `main.go`, a link to its samples on GitHub, and the
output. The twin of the page shows the same files as Markdown.

To add a tutorial:

1. Make a folder `tutorials/<name>/` with a `main.go` of `package main`. The
   program prints the same output on every computer and at every time. It
   reads its files from `samples/`, or makes them in memory.
2. Write its output with
   `MAGIC_SITE_UPDATE=1 go test -count=1 -run 'TestTutorials/<name>' ./tutorials/`.
   Read the output, and make sure that it is what magic must answer.
3. Show it on a page with `::program{name="<name>"}`.

A sample file is a copy of a sample of magic, in its `testdata/`, or a file
that the site makes for the tutorial. Do not add a file that you cannot
share under the license of the site.

## The demo

`::demo` shows the demo of D7. The page `start/demo.md` holds it. Another
page can hold it too, but one demo on a page is the limit.

## How a page is written

- Load the `simple-english` skill first.
- The text before a program says what the program does. The text after it
  explains the output, and names the options and the functions of the
  program.
- A short code block that is not a whole program is for an import, a
  command or one call. It must compile in a program like the tutorial.
- A link to another page of the site is a path, such as `/guides/errors/`.
  The build fails on a link to a page that does not exist.
- A claim about another package, as on the page of the comparison, comes
  from a program of the site or from the source of that package, with its
  version.
