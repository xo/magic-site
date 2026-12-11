---
title: Try it in your browser
description: Identify a file of your own with magic, compiled to WebAssembly. The file is read in this page and is not sent anywhere.
sidebar:
  order: 3
---

Give the demo a file. It loads magic, compiled from Go to WebAssembly,
and shows what magic says of the file. The first file loads about 3 MB.

::demo

## What the demo shows

| Line | What it is | The Go that gives it |
| --- | --- | --- |
| Description, MIME, Charset, ContentType() | the answer of `file` | `magic.Detect(ctx, data)` |
| Extensions, Apple | the usual extensions, and the code of classic Mac OS | the same `Result` |
| Inside the compressed data | what `file -Z` names inside gzip, bzip2, xz or zstd data | `magic.WithUncompressNoReport()` |
| The format in the container | the format inside a zip file or a Compound File | `container.Detect` |
| Every match | the text of `file --keep-going` | `magic.WithAll()` |
| Files that walk finds | each file embedded in the data, as binwalk finds it | `walk.WalkBytes` |

## Your file stays on your computer

The page reads the file with the File API of the browser, and passes its
bytes to magic in the same page. It does not send the file to a server.
The site loads no script from another host. The demo reads files of up to
256 MiB.

## The program of the demo

The demo is a Go program, in the folder
[demo](https://github.com/xo/magic-site/tree/main/demo) of the repository of
the site. Built for WebAssembly, it gives the page one function. Built for
your computer, it prints the same report as JSON. In a checkout of that
repository, run:

```bash
go run ./demo photo.jpg
```
