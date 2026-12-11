---
title: TinyGo and WebAssembly
description: Build magic with TinyGo, and for WebAssembly in a browser or a WASI runtime. magic is pure Go, so it builds for every target of Go.
sidebar:
  order: 10
---

magic is pure Go, so a program that imports it builds for every target of
Go. That includes WebAssembly, in a browser (`js/wasm`) and in a WASI
runtime (`wasip1/wasm`).

## WebAssembly in a browser

[The demo](/start/demo/) of this site is magic, built for `js/wasm`. Its
program is in the folder
[demo](https://github.com/xo/magic-site/tree/main/demo) of the repository
of the site, and the site builds it with:

```bash
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o magic.wasm ./demo
```

The demo also holds the package `walk`, its formats, `container` and the
four decoders. Its file is about 10 MB, and about 3 MB with gzip. A program
that holds only the package `magic` is smaller.

## TinyGo

magic builds with TinyGo 0.45, for Linux and for WebAssembly (`wasip1`,
`wasip2` and `js`). The CI of magic runs its tests with TinyGo. The package
`walk` needs `os.Root`, which TinyGo does not have.

```bash
tinygo build -o magic.wasm -target=wasip1 .
```

Built this way with TinyGo 0.45, [the first program](/start/first-program/)
is a WASI module of 3.5 MB.

## Memory

The engine holds about 10 MB of rules in memory after its first call. It
decodes them from the program once, and every later call uses them.
