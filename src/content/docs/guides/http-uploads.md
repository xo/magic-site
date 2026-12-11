---
title: Check an upload in an HTTP server
description: Accept an upload in a Go HTTP handler only when magic names it as an allowed MIME type, and compare the answer with http.DetectContentType.
sidebar:
  order: 2
---

A client says what it uploads in the header `Content-Type`, and a file name
has an extension. Neither one tells what the bytes are. This handler reads
the first 64 KiB of the body, asks magic what they are, and accepts only a
PNG image, a GIF image or a PDF document.

::program{name="upload"}

## Why the handler reads the start of the body

Most rules of libmagic read the start of the data. The handler reads the
first 64 KiB with `io.LimitReader`, gives them to `magic.Detect`, and reads
the rest of the body only when the type is allowed.

`magic.DetectReader` also reads from an `io.Reader`, up to the limit of
`WithLimit`, which is 7 MiB by default. It does not give back the bytes that
it read, so a handler that stores the upload reads the start itself, as
this one does.

## magic and http.DetectContentType

`http.DetectContentType` of the standard library reads at most 512 bytes,
and knows a short list of formats. For the ELF program and the shell script,
it says `application/octet-stream` and `text/plain`. magic names them
both, so the handler can refuse them by their type.

A type is not a check of safety. A valid PNG image can still hold data
that harms a program that reads it. Decode an upload with a library that
you trust, and limit its size.

[Compare magic with the other Go packages](/project/compare/) shows more
files.
