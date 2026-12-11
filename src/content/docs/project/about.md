---
title: About
description: Who makes magic, its license and the licenses of the code that it translates, where to ask a question, and the related xo projects.
sidebar:
  order: 6
---

magic is one of the `xo` projects. Its source is
[github.com/xo/magic](https://github.com/xo/magic), and the source of this
site is [github.com/xo/magic-site](https://github.com/xo/magic-site).

## License

The code of magic that is not a translation, such as the API and the
tests, is under the MIT license. The port translates `file`, which is under
its own BSD license, and the walker translates binwalk-ng, which is under
the MIT license. A program that ships magic must reproduce these notices in
its documentation. The
[README](https://github.com/xo/magic/blob/main/README.md#license) of magic
lists each one.

## Ask a question

Ask on [GitHub Discussions](https://github.com/xo/magic/discussions) or
report a bug in the [issues](https://github.com/xo/magic/issues) of magic.
A problem with this site goes in the issues of
[magic-site](https://github.com/xo/magic-site/issues).

## Related projects

Several `xo` projects port a library of C or Rust to pure Go, as magic
does:

| Project | What it is |
| --- | --- |
| [okage](https://github.com/xo/okage) | a Go port of tiny-skia and resvg, which draws 2D graphics and SVG images |
| [transit](https://github.com/xo/transit) | a Go port of tree-sitter, a parser of source code. It colors the Go code of this site |
| [rline](https://github.com/xo/rline) | a readline package for Go, which reads a line of text that a person edits |
| [zuzu](https://github.com/xo/zuzu) | draws DOT graphs, Mermaid diagrams, and Vega and Vega-Lite charts |
| [usql](https://github.com/xo/usql) | a command line client for SQL and NoSQL databases |

[iv](https://github.com/kenshaw/iv), an image viewer for the terminal, uses
magic to find the type of each file that it shows.
