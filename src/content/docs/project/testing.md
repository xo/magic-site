---
title: How magic is tested
description: magic is tested against libmagic, built from the source of file at the same commit, on thousands of files and damaged copies, and the walker against binwalk-ng.
sidebar:
  order: 2
---

magic gives the answers of libmagic, so its tests compare it with libmagic
itself. The numbers on this page come from the
[README](https://github.com/xo/magic/blob/main/README.md) of magic.

## The port of libmagic

The test module of magic builds libmagic from the source of `file`, at the
commit that the port follows, and links it into an oracle program. It then
asks magic and the oracle the same questions and compares the answers:

- 162 files, and 2,623 cut, damaged and compressed copies of them.
- 14 combinations of flags, such as `MAGIC_MIME_TYPE`, `MAGIC_CONTINUE` and
  `MAGIC_COMPRESS`.
- Each file as bytes and as a file.

Every answer is the same, except 30. In those 30, a decoder of Go reads
damaged compressed data in another way than the C library. All 116 tests of
`file` pass.

## Following file

magic follows the commits of `file` after the release 5.48. Each new commit
of `file` is read, ported, and tested with the oracle built at that commit.
The repository of magic keeps a ledger with one line for each commit of
`file`, and the commit of magic that ports it.

## The walker

The package `walk` is tested in the same way against binwalk-ng, built from
its source at the commit that the walker follows. The tests compare the
matches, and the files that each extraction writes.

## The examples of this site

Each program on this site is in the folder
[tutorials](https://github.com/xo/magic-site/tree/main/tutorials) of the
repository of the site. A test runs each program and compares what it
prints with the output on its page. So each program works with the version
of magic in the [go.mod](https://github.com/xo/magic-site/blob/main/go.mod)
of the site.
