---
title: Move from the cgo package
description: Move a program from magic v0.4.1, which wrapped libmagic with cgo, to the pure Go port, with a table that maps the old API to the new one.
sidebar:
  order: 4
---

Up to v0.4.1, magic wrapped libmagic with cgo, and carried static archives
of it for eight targets. The port is the next minor version, and its API is
new. It has no handle to open and close, and one `Result` holds every form
of the answer.

| v0.4.1 | The port |
| --- | --- |
| `m, err := magic.New(magic.MimeType)`, then `m.Buffer(buf)` | `r, err := magic.Detect(ctx, buf)`, then `r.MIME` |
| `m.File(name)` | `magic.DetectFile(ctx, name)` |
| `magic.None` | `r.Description` |
| `magic.MimeEncoding` | `r.Charset` |
| `magic.Mime` | `r.ContentType()` |
| `magic.Extension` | `r.Extensions` |
| `magic.Apple` | `r.Apple` |
| `magic.Continue` | `magic.WithAll()` |
| `magic.Compress` | `magic.WithDecompress()`, and a decoder from `compress/` |
| `m.Close()` | nothing. The port has no handle |
| `magic.Version()` | `magic.FileVersion` |
| `magic.MagicDB()` | nothing. The port has no `.mgc` file |

A file that cannot be opened is now an error of `DetectFile`. libmagic gave
the text `cannot open` instead. `magic.DetectFS` still gives that text.
