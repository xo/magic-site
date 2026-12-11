---
title: For coding agents
description: The Markdown of each page, llms.txt and llms-full.txt, and rules that help a coding agent write Go code with magic.
sidebar:
  order: 5
---

The site gives every page as Markdown, for coding agents and other programs
that read it.

| Address | What it holds |
| --- | --- |
| [/llms.txt](/llms.txt) | a list of every page, with a link to its Markdown |
| [/llms-full.txt](/llms-full.txt) | every page as Markdown, in one file |
| the address of a page with `.md`, such as [/start/install.md](/start/install.md) | the Markdown of that page |

Each page links to its Markdown in its head, with
`<link rel="alternate" type="text/markdown">`, and at its foot.

## The programs are tested

The Markdown of a guide holds the complete program and its expected output.
A test of the site runs each program and compares what it prints with that
output. So a program works with the version of magic in the
[go.mod](https://github.com/xo/magic-site/blob/main/go.mod) of the site.

## Rules that help

- The import path is `github.com/xo/magic`. Install it with `go get
  github.com/xo/magic`. It needs Go 1.27 or later and no cgo.
- Pass a `context.Context` first to each function of magic.
- Read the forms of the answer from one `Result`: `Description`, `MIME`,
  `Charset`, `Extensions`, `Apple`, and `ContentType()`. Do not call magic
  once for each form.
- `WithDecompress` decodes only the formats whose decoder the program
  imports, such as `_ "github.com/xo/magic/compress/zlib"`.
- `walk` finds formats only when the program imports them, such as
  `_ "github.com/xo/magic/walk/format/all"`.
- `DetectFile` returns an error for a file that it cannot open. `DetectFS`
  returns the description that `file` prints.
- Check a name of the API on [pkg.go.dev](https://pkg.go.dev/github.com/xo/magic)
  before you use it.
