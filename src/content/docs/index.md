---
title: "magic: file type detection in pure Go"
description: magic identifies the type of a file or of bytes in Go, as the file command does. A pure Go port of libmagic with no cgo, and a binwalk for Go.
tableOfContents: false
prev: false
next:
  link: /start/install/
  label: Install
hero:
  title: The file command, in pure Go
  tagline: magic identifies the type of a file or of bytes, with the same answers as libmagic, the library of the file command. It needs no cgo, no C compiler and no libmagic.
  image:
    file: ../../assets/logo.svg
    alt: The logo of magic, a document, a magic wand and the Go gopher
  actions:
    - text: Install
      link: /start/install/
      variant: secondary
    - text: Write your first program
      link: /start/first-program/
      icon: right-arrow
      variant: primary
    - text: Try it in your browser
      link: /start/demo/
      variant: minimal
---

magic is a Go package. It reads the bytes of a file and says what they
are, as the `file` command does:

| Field | What it holds | Example |
| --- | --- | --- |
| `Description` | the text that `file` prints | `GIF image data, version 89a, 320 x 200` |
| `MIME` | the MIME type | `image/gif` |
| `Charset` | the MIME encoding | `binary` |
| `Extensions` | the usual extensions | `[gif]` |

```go
r, err := magic.Detect(ctx, data)
if err != nil {
	return err
}
fmt.Println(r.Description) // GIF image data, version 89a, 320 x 200
fmt.Println(r.MIME)        // image/gif
```

## What it is

magic is libmagic translated to Go, with the rules of `file` compiled into
the package. It gives the same description, MIME type, charset,
extensions and Apple code as libmagic 5.48 and the commits of `file` after
it.

magic is pure Go. It needs Go 1.27 or later, and nothing else. A program
that imports it builds for every target of Go, and for TinyGo and
WebAssembly.

The tests of magic build libmagic from the source of `file`, and compare
the two on thousands of files. [How magic is tested](/project/testing/)
gives the numbers.

The package `walk` finds the files that are embedded in a firmware image,
and extracts them, as binwalk-ng does. [Find embedded
files](/walk/walk-an-image/) shows how.

## Where to start

- [Install](/start/install/) magic, and [write your first
  program](/start/first-program/).
- [Try magic in your browser](/start/demo/) on a file of your own. It runs
  in the page as WebAssembly, and the file stays on your computer.
- [Check an upload in an HTTP server](/guides/http-uploads/) before you
  store it.
- [Compare magic with the other Go packages](/project/compare/) that
  detect a MIME type.

The source is [github.com/xo/magic](https://github.com/xo/magic), and the
API reference is on [pkg.go.dev](https://pkg.go.dev/github.com/xo/magic).
magic is under the MIT license.
