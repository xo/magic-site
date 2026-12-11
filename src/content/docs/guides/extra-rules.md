---
title: More exact types
description: WithExtraRules adds the rules of magic that libmagic does not have, for a more exact MIME type of FictionBook and EMF files.
sidebar:
  order: 8
---

By default, each answer of magic is the answer of libmagic. With
`magic.WithExtraRules()`, magic adds a few rules of its own. Each one gives
a more exact answer for a format that libmagic names in general terms.

::program{name="extra-rules"}

## The rules

| Format | libmagic | `WithExtraRules` |
| --- | --- | --- |
| FictionBook 2 | `text/xml`, "XML 1.0 document" | `application/x-fictionbook+xml`, "FictionBook document", `fb2` |
| EMF | `application/octet-stream` | `image/emf`, with the extension `emf` |

A rule replaces the description, the MIME type or the extensions where it
gives one. The charset, and each form that the rule does not give, stay as
libmagic gives them.
