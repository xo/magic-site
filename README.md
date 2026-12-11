# magic-site

The site of [magic](https://github.com/xo/magic), a pure Go port of libmagic,
at [magic.xoxo.sh](https://magic.xoxo.sh).

The site holds the guides of magic, each with a complete Go program that a
test runs, a demo that runs magic in the browser as WebAssembly, and a
comparison with the other Go packages that detect the type of a file. Each
page is also served as Markdown, for coding agents, and
[/llms.txt](https://magic.xoxo.sh/llms.txt) lists them.

## Build it

You need Node.js 22.23.4 or later, pnpm 12.26.0, and Go 1.27.1 or later.

```bash
pnpm install
pnpm run dev
```

`pnpm run build` writes the site to `dist/`.
[CONTRIBUTING.md](CONTRIBUTING.md) says how to change a page and how to check
a change.

## License

The code and the pages of this site are under the MIT license, in
[LICENSE](LICENSE). The sample files of `tutorials/` are copies of the
samples of magic.
