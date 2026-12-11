---
title: Questions
description: Answers to common questions about magic, the pure Go port of libmagic. Its rules, its version of file, its safety with untrusted files, and how it differs from the file command.
sidebar:
  order: 3
---

## Does magic need libmagic or cgo?

No. magic is libmagic translated to Go, with the rules of `file` compiled
into the package. It needs Go 1.27 or later and nothing else.

## Which version of file does magic copy?

magic gives the answers of libmagic 5.48, and of the commits of `file`
after that release, to the commit that its ledger names.
`magic.FileVersion` is `"5.48"`.

## Can I add rules of my own?

No. The rules of `file` are compiled into the package, and a program cannot
add rules. `magic.WithExtraRules()` adds the few rules of magic itself.
[More exact types](/guides/extra-rules/) lists them.

## Is magic safe for files that I do not trust?

magic reads at most the limit of `WithLimit`, 7 MiB by default, from the
start and from the end of a file. A detection stops when its context is
done. The test module of magic runs it on thousands of cut and damaged
files.

A type is not a check of safety. A file whose type magic names can still
hold data that harms the program that opens it.

## Is it safe to call from many goroutines?

Yes. Every function is safe to call from many goroutines at once. magic has
no handle, and keeps no state between calls.

## Why is the MIME type application/octet-stream for my file?

libmagic has no MIME type for many formats that it describes, such as a
time zone file. magic gives the same answer. The `Description` still names
the format. For a zip file or a Compound File, the package `container` can
name the format inside. [Name the format inside a
container](/guides/containers/) shows it.

## How is magic different from the file command?

magic is a library, not a program. It runs no outside program, so it
decodes compressed data only with the decoders that a program imports. It
returns an error for a file that `DetectFile` cannot open, where `file`
prints a description. `DetectFS` prints the description as `file` does.

## What came before this version?

Up to v0.4.1, magic wrapped libmagic with cgo. [Move from the cgo
package](/project/migrate/) maps the old API to the new one.
