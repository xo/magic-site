---
title: Walk a firmware image
description: Find the files that are embedded in a firmware image from Go with the package walk, a pure Go port of binwalk-ng, and list the members of each match.
sidebar:
  order: 1
---

The package `walk` finds the files that are embedded in a binary file,
such as a firmware image, as binwalk does. It follows
[binwalk-ng](https://github.com/binwalk-ng/binwalk-ng), the fork of binwalk
that is maintained. It has the 115 signatures of binwalk-ng, with the same
names and descriptions, and gives the same matches.

This program makes a small image, with a gzip stream and a zip file after a
header of zeros, and walks it.

::program{name="walk"}

## Import the formats

A program imports the formats that it needs, as it imports the decoders of
`compress/`. The package `walk/format/all` imports every format:

```go
import _ "github.com/xo/magic/walk/format/all"
```

Each group of formats is a package of its own, such as
`walk/format/compressed`, `walk/format/filesystem` or
`walk/format/firmware`. `walk.WithFormats` and `walk.WithoutFormats` choose
formats by the names of binwalk, such as `gzip` or `squashfs`.

## The functions

| Function | What it walks |
| --- | --- |
| `walk.WalkBytes(ctx, data)` | bytes in memory |
| `walk.WalkFile(ctx, name)` | the file at a path |
| `walk.Walk(ctx, r, size)` | an `io.ReaderAt` of a known size |

Each one returns an iterator of `*walk.Entry`. An entry gives the format,
the description, the offset and the size of a match, and how confident the
walker is.

## Members

`Entry.Members` gives the files of a match in memory, such as the files of
a zip file or the data of a gzip stream. `walk.WithDepth(n)` also walks the
members of each match, as `binwalk -M` does. [Extract the
files](/walk/extract/) writes the members to a folder.

## What the walker needs

binwalk extracts many formats with other programs, such as 7-Zip,
sasquatch and tsk_recover. The walker runs no program. It writes what those
programs write. The formats of xz, lzma and zstd need the decoders
`compress/xz` and `compress/zstd`.

The formats build only on a system where an `int` has 64 bits, as binwalk
does. On another system, the package builds and finds no format.
