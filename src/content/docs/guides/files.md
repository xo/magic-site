---
title: Identify files
description: Identify the files of a folder with magic.DetectFile, as the file command does. A folder, a link, a pipe or a device is named by its kind.
sidebar:
  order: 1
---

`magic.DetectFile` identifies the file at a path, as `file` does. It reads
the file and gives the same `Result` as `Detect`.

::program{name="files"}

## Files that are not regular

A folder, a link, a pipe or a device is named by its kind, as `file` names
it. A folder is `directory`, with the MIME type `inode/directory`. By
default, a symbolic link is named as a link, such as `symbolic link to
photo.jpg`. With `magic.WithFollowSymlinks()`, `DetectFile` identifies the
target of the link.

`DetectFile` does not read a device unless you give `magic.WithDevices()`.

## A file that cannot be opened

A file that cannot be found or opened is an error, which wraps the error of
the `os` package. The program checks it with `errors.Is(err,
fs.ErrNotExist)`.

`file` prints a description of such a file instead, such as `cannot open
'x' (No such file or directory)`. `magic.DetectFS` gives that description.
[Read from a file system of your own](/guides/file-systems/) shows it.

## A large file

magic reads at most 7 MiB from the start of a file, as libmagic does. A
rule can also read from the end of a file, so `DetectFile` reads up to
7 MiB from the end too. `magic.WithLimit(n)` changes the number of bytes.
