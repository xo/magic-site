---
title: Your first program
description: Identify bytes and a string with magic.Detect, and read the description, the MIME type, the charset and the extensions of the Result.
sidebar:
  order: 2
---

This program identifies 13 bytes of a GIF image and a short shell script.
`magic.Detect` takes bytes or a string, and returns a `Result` that holds
every form of the answer at once.

::program{name="first-program"}

## What the program shows

- `Description` is the text that `file` prints.
- `MIME` is the MIME type, and `Charset` is the MIME encoding. A binary
  format has the charset `binary`.
- `ContentType()` joins the two as an HTTP header, as `file -i` prints
  them.
- `Extensions` holds the usual extensions without the dot, or nil when no
  rule gives one.

Bytes that match no rule are `data`, with the MIME type
`application/octet-stream`. No bytes are `empty`.

## The context

Each function of magic takes a `context.Context` first. A detection stops
between two rules when the context is done. [Errors](/guides/errors/) shows
the error that it then returns.

Every function is safe to call from many goroutines at once. magic has no
handle to open or close, and keeps no state between calls.

Next, [identify the files of a folder](/guides/files/).
