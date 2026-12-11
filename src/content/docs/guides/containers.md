---
title: Name the format inside a container
description: Name the format inside a zip file, a Compound File or a Mobipocket book, such as XPS, CBZ, OpenRaster or an encrypted Office file, with the package container.
sidebar:
  order: 7
---

libmagic names some formats only by their container. It names an XPS
document, a comic book archive and most Android packages as a zip file, and
an encrypted Office Open XML file as an encrypted Compound File. The
package `container` reads the container and names the format inside.

::program{name="containers"}

## When to ask container

magic does not import `container`, so a program that does not need it does
not pay for it. Ask `container.Detect` when `magic.Detect` gives:

- `application/octet-stream` with the description `Microsoft OOXML`,
- a zip file,
- a Compound File, such as `CDFV2 Encrypted`,
- or a Mobipocket book.

For a file that holds none of its formats, `container.Detect` returns
`container.Unknown`, and the answer of magic stands.

## The formats

`container.Detect` finds XPS, OpenXPS, OpenDocument, Office Open XML, the
files of iWork, CBZ, APK, IPA, Krita and OpenRaster in a zip file. It finds
an encrypted Office Open XML file, Visio and Publisher in a Compound File,
and AZW3 in a Mobipocket book.

It reads only the directory of the container and a few small members.
`container.Limits` caps what it reads, so that a damaged or hostile file
cannot make it hang or use all the memory.
