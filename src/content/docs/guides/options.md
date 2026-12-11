---
title: Options
description: Every option of magic, and the flag of libmagic or of the file command that it copies.
sidebar:
  order: 9
---

Each function of magic takes options after its source. An option changes
how a call detects:

```go
r, err := magic.DetectFile(ctx, name, magic.WithDecompress(), magic.WithLimit(1<<20))
```

| Option | What it does | Flag of libmagic |
| --- | --- | --- |
| `WithAll()` | keeps every match, in `Matches` and on the lines of `Description` | `MAGIC_CONTINUE` |
| `WithDecompress()` | identifies what is inside compressed data | `MAGIC_COMPRESS` |
| `WithUncompressNoReport()` | identifies what is inside compressed data, and does not name the compression | `MAGIC_COMPRESS_TRANSP` |
| `WithLimit(n)` | reads and examines n bytes. The default is 7 MiB, and 0 reads none | `bytes_max` |
| `WithRaw()` | keeps the characters that cannot be printed, which are octal escapes by default | `MAGIC_RAW` |
| `WithFollowSymlinks()` | identifies the target of a link | `MAGIC_SYMLINK` |
| `WithDevices()` | reads a device | `MAGIC_DEVICES` |
| `WithErrors()` | returns an error where libmagic reports one | `MAGIC_ERROR` |
| `WithoutCheck(c)` | turns off one built-in test, such as `magic.CheckJSON` | `MAGIC_NO_CHECK_*` |
| `WithExtraRules()` | adds the rules of magic that libmagic does not have | none |

An option that is not valid, such as a negative limit, makes the call
return an error.

## The functions

| Function | What it reads |
| --- | --- |
| `Detect(ctx, src)` | bytes or a string |
| `DetectFile(ctx, name)` | the file at a path |
| `DetectFS(ctx, fsys, name)` | a file in a file system that the program gives |
| `DetectReader(ctx, r)` | an `io.Reader`, up to the limit |
| `DetectReaderAt(ctx, r, size)` | an `io.ReaderAt` of a known size |

A rule can read from the end of a file. `DetectReaderAt` reads there, so it
gives the same answer as a file. `DetectReader` cannot, so its answer can
differ for data that is longer than what it reads.

The [API reference](https://pkg.go.dev/github.com/xo/magic) has every type
and its documentation.
