---
title: Keep every match
description: Keep every match of the rules with WithAll, as file --keep-going does, and read each one from Result.Matches.
sidebar:
  order: 3
---

By default, a `Result` describes the first rule that matches, as `file`
prints it. With `magic.WithAll()`, magic keeps every match, as `file
--keep-going` does. A later match can be more exact than the first.

::program{name="all-matches"}

## What the program shows

Both files are Compound Files, the container of Office files before 2007.
The first match names only the container. The second match reads the
container and names the program that wrote it: Word, and Windows Installer.

With `WithAll`, `Matches` holds one `Match` for each match, and
`Description` holds each match on a line of its own, after the first with
the prefix `- `. The last match, `data`, is the answer that libmagic adds
when it has read every rule.

To name the format inside a container from Go, the package `container` is
more direct. [Name the format inside a container](/guides/containers/)
shows it.
