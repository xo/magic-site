---
title: Read from a file system of your own
description: Identify the files of a file system that your program gives, such as files in memory, with magic.DetectFS and the magic.FS interface.
sidebar:
  order: 5
---

`magic.DetectFS` identifies a file in a file system that the program gives.
It never calls the `os` package for the file, so the files can be in
memory, in an archive, or on a remote store.

::program{name="filesystem"}

## The FS interface

`magic.FS` asks what `file` asks of a file system:

| Method | What it does |
| --- | --- |
| `Open(name)` | opens a file to read |
| `Stat(name)` | describes a file, and follows a symbolic link |
| `Lstat(name)` | describes a file, and does not follow a link |
| `ReadLink(name)` | returns the target of a link |
| `Access(name, mode)` | tells whether the file can be written or run |

The program gives these methods to an `fstest.MapFS`, which has `Open`
already. A file that `Open` returns as an `io.ReaderAt`, as an `*os.File`
is, gives the same answer as `DetectFile`.

## A file that cannot be opened

`DetectFS` gives the text that `file` prints for a file that it cannot
open, and no error. The program shows it for `site/missing.png`. With
`magic.WithErrors()`, `DetectFS` returns the error instead.
[Errors](/guides/errors/) shows it.
