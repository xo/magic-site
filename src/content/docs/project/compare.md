---
title: Compare magic with other Go packages
description: How magic differs from net/http.DetectContentType, gabriel-vasile/mimetype and h2non/filetype, with the answers of each on the same files and the size each adds to a program.
sidebar:
  order: 1
---

Go has three other common ways to find the type of a file: the function
`DetectContentType` of `net/http`,
[gabriel-vasile/mimetype](https://github.com/gabriel-vasile/mimetype) and
[h2non/filetype](https://github.com/h2non/filetype). This page compares
them with magic. A program of the site gives the answers of each one on the
same files, and a test of the site runs it, so the answers below are
current.

## The answers on the same files

The program uses mimetype v1.4.16 and filetype v1.1.3, the versions in the
[go.mod](https://github.com/xo/magic-site/blob/main/go.mod) of the site.

::program{name="compare"}

## What the answers show

- mimetype gave the same MIME type as magic for 8 of the 10 files. For the
  time zone file, it gave `application/tzif`, and magic gave
  `application/octet-stream`, because libmagic has no MIME type for it.
- For the XPS document, magic gave `application/octet-stream`, as libmagic
  does, and the other packages gave `application/zip`. The package
  `container` of magic names it as XPS. [Name the format inside a
  container](/guides/containers/) shows it.
- net/http named the Office files as zip files, and the JSON, CSV, shell
  script and PGM files as plain text.
- filetype knows binary formats by their header. It named none of the text
  formats.
- Only magic describes the content, as `file` does.

## The differences

| | magic | net/http | mimetype | filetype |
| --- | --- | --- | --- | --- |
| Gives the answers of the `file` command | yes | no | no | no |
| Describes the content, such as the size of an image | yes | no | no | no |
| Gives a charset | for every file | for text | for text | no |
| Bytes that it reads by default | 7 MiB from the start, and 7 MiB from the end of a file | 512 | 4,096 | 8,192 of a file |
| Looks inside compressed data | yes, with `WithDecompress` | no | no | no |
| Finds the files embedded in a file | yes, with `walk` | no | no | no |
| Needs cgo | no | no | no | no |
| Size that it adds to a program | 1,053 KB | in the standard library | 414 KB | 78 KB |

The sizes were measured on 2026-12-11. Each one is what a package adds to a
program that prints the MIME type of a file, built with Go 1.27.4 for
linux/amd64 with `-ldflags='-s -w'`.
Most of the size of magic is the compiled rules of `file`. A program that
calls `http.DetectContentType` and no other part of `net/http` grows by
1,958 KB, but most programs that use it are HTTP servers that have
`net/http` already.

## Which one to use

Use magic when you need what `file` says: the same description, MIME type
and charset, for the many formats that the rules of `file` know. magic is
also the choice when you look inside compressed data or find the files in
a firmware image.

Use mimetype when a MIME type of a common format is enough, and the size of
the program counts. Use filetype when you need only the type of a binary
format from its header. Use `http.DetectContentType` in an HTTP server, for
the `Content-Type` of a response, which is what it is for.
