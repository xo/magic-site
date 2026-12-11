---
title: Install
description: Add magic to a Go module. It needs Go 1.27 or later, and no C compiler, cgo or libmagic.
sidebar:
  order: 1
---

magic needs Go 1.27 or later. It needs no C compiler, no cgo and no
libmagic on the computer.

## Add magic to a module

In the folder of your Go module, run:

```bash
go get github.com/xo/magic
```

The import path is `github.com/xo/magic`:

```go
import "github.com/xo/magic"
```

## The packages of the module

The module `github.com/xo/magic` holds the package `magic` and these
packages. A program imports only the ones it uses, and pays for no other.

| Import path | What it does |
| --- | --- |
| `github.com/xo/magic` | identifies the type of a file or of bytes, as `file` does |
| `github.com/xo/magic/walk` | finds the files that are embedded in a binary file, as binwalk does |
| `github.com/xo/magic/walk/format/all` | the formats of the walker. Import it for its side effect |
| `github.com/xo/magic/container` | names the format inside a zip file, a Compound File or a Mobipocket book |
| `github.com/xo/magic/cfb` | reads Compound Files, the container of Office files before 2007 |
| `github.com/xo/magic/compress/zlib` | decodes gzip and zlib for `WithDecompress` |
| `github.com/xo/magic/compress/bzip2` | decodes bzip2 for `WithDecompress` |

## The decoders that are modules of their own

The decoders of xz and zstd need other modules, so each one is a module
of its own. Get them with `go get` too, if you use them:

```bash
go get github.com/xo/magic/compress/xz github.com/xo/magic/compress/zstd
```

[Look inside compressed data](/guides/compressed/) tells how a program uses
them.

## Size

A program that prints the MIME type of a file grows by about 1 MB with
magic, stripped, on linux/amd64. Most of it is the compiled rules. The
decoders add 45 KB for `zlib`, 74 KB for `bzip2`, 442 KB for `xz` and
594 KB for `zstd`.

Next, [write your first program](/start/first-program/).
