---
title: Extract the files
description: Write the files that the walker finds in a firmware image to a folder with walk.Extract and an os.Root, which keeps every file and link inside the folder.
sidebar:
  order: 2
---

`walk.Extract` writes the members of a match under an `os.Root`, as binwalk
writes them under the folder of the match. The root keeps every file and
every link of the extraction inside its folder, so a hostile image cannot
write outside it.

This program makes an image with a tar file that is compressed with gzip.
It walks the image to depth 1, so the walker also finds the tar file in the
decoded gzip data, and it extracts each match to a folder of its own.

::program{name="extract"}

## What Extract does

- It writes no device. A device, a FIFO or a socket is a regular file that
  names it, as binwalk writes it.
- When the extraction fails, it removes what it wrote, and its error wraps
  `walk.ErrNotExtracted`.
- `walk.WithMaxOutput(n)` caps the bytes that an extraction writes.

A file with holes is written as a sparse file, as binwalk-ng writes it.
`WithMaxOutput` does not count the holes, so a header of a few bytes can
make a file of up to 16 GiB. Extract only to a file system that keeps
sparse files, or that has room for such a file.
