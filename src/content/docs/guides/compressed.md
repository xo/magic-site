---
title: Look inside compressed data
description: Identify what is inside gzip, bzip2, xz or zstd data with WithDecompress and the decoders of github.com/xo/magic/compress, as file -z does.
sidebar:
  order: 4
---

By default, magic names compressed data by its compression, such as `gzip
compressed data`. With `magic.WithDecompress()`, it also decodes the data
and names what is inside, as `file -z` does.

::program{name="compressed"}

## Import the decoders that you need

`WithDecompress` decodes a format only when the program imports its
decoder, as a program imports the driver of `database/sql`. Each decoder
adds to the size of the program, so a program imports only the ones that
it needs:

```go
import (
	_ "github.com/xo/magic/compress/bzip2" // bzip2
	_ "github.com/xo/magic/compress/xz"    // xz and lzma
	_ "github.com/xo/magic/compress/zlib"  // gzip and zlib
	_ "github.com/xo/magic/compress/zstd"  // zstd
)
```

`compress/xz` and `compress/zstd` are Go modules of their own, because they
need other modules. Get them with `go get` too.

For a format with no decoder, magic answers as libmagic does when it was
built without the library and finds no program that decodes it. magic
never runs a program.

## The two options

| Option | What it gives | Flag of `file` |
| --- | --- | --- |
| `WithDecompress()` | what is inside, and the compression in parentheses | `-z` |
| `WithUncompressNoReport()` | what is inside, and not the compression | `-Z` |

With `WithDecompress`, `ContentType()` also gives the type of the
compressed data, after `compressed-encoding=`, as `file -z -i` prints it.
