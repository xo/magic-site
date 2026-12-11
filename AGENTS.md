# Rules for agents working on magic-site

This repository is the site of magic, at `https://magic.xoxo.sh`. magic is a
pure Go port of libmagic, in `xo/magic`. The site is a static site built with
Astro and Starlight. Its pages are Markdown files in this repository, and
people edit them on the site with Sveltia CMS. Its programs are Go programs
in `tutorials/`, which a test runs, and its demo is magic compiled to
WebAssembly, in `demo/`. This file holds the rules that an agent can break
without noticing. The reasons are in the documents listed below.

## Standing rules

These rules hold in every `xo` repository, for every coding agent (dbmeta
D110, which D1 adopts).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                              | Document                                             |
| ----------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page, or adding a tutorial                  | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Building the site, and what its host must do                      | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| The plan of the pages, and the questions open for the maintainers | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                  | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                    | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills               | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                              | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, add a
row for it or delete it.

## Hard rules

1. Do not edit generated files. `scripts/prepare.mjs` makes each of them
   before a build, and none is committed:
   - `public/admin/`, from `cms/`.
   - `src/data/generated/highlight.json`, from the Go code of the site (D6).
   - `public/og.png`, from `src/assets/logo.svg` (D9).
   - `public/demo/`, from `demo/` (D7).

   Change the source, then build again.

2. A page is a `.md` file, never `.mdx`, so that the web editor can open it.
   Anything that is more than Markdown is a directive: `::program` or
   `::demo`. A directive is in `src/lib/directives.mjs` and has an editor
   component in `cms/editor.js`. Add or change both in the same change. D4
   says why.

3. A page never holds a copy of a program. `::program{name="x"}` reads
   `tutorials/x/main.go` and its `expected.txt`, and the Markdown twin of the
   page shows the same files (D9). `TestEveryTutorialIsOnAPage` fails on a
   name with no tutorial, and on a tutorial that is on no page.

4. Every program that the site shows must run with the magic of `go.mod`. A
   tutorial prints what its `expected.txt` holds, and `go test ./tutorials/`
   checks it. Check a name of the API with `go doc` before you write it in a
   page, and compile a snippet before you show it.

5. An expected output is the same on every computer and at every time: no
   time of day, no temporary path, and no order of a map. The test runs each
   program with `TZ=UTC`.

6. A fact about magic on a page, such as a number of tests, a size or a
   version, comes from the README of magic, from its tests, or from a
   measure that the page dates. Do not round a number up, and do not guess.

7. A field of a page is in two places: the schema in `src/content.config.ts`
   and the editor fields in `cms/fields/page.yml` or `cms/collections/`.
   Change both in the same change. A new folder of pages also needs a group
   in `src/lib/groups.mjs` and a file in `cms/collections/`.

8. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/check-dist.mjs` checks the built
   pages. The web editor at `/admin/` is the one exception. D5 says why.

9. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
   `docs/`. See D1.

10. Backlog identifiers are append only. Never reuse a `W` number and never
    renumber one. See the rules at the top of `docs/BACKLOG.md`.

11. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact (`saveExact` in
    `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. Use the words of magic: a "detection" is one call of `Detect` or
its siblings, a "form" is one part of the answer, such as the description or
the MIME type, and a "rule" is a line of the rules of `file`. In the pages of
the walker, a "match" is a file that the walker finds, and a "member" is a
file inside a match.

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet`, `go test`, the same for the module `highlight/`, the
tests of `src/lib/`, prettier, `astro check`, the build, and a check of the
built pages, and prints one verdict on its last line. `go test` runs each
tutorial and the tests of the demo.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./demo/...`, `./internal/...` and `./tutorials/...`, and never
`./...`. `highlight/` is a module of its own, because transit needs Go
1.27.1. Run `go` commands for it with `go -C highlight`.

## A new version of magic

When magic has a new release, update `go.mod` with `go get
github.com/xo/magic@latest`, and run the local check. A tutorial whose output
changed fails. Read the change in the release notes of magic, then write the
new outputs with `MAGIC_SITE_UPDATE=1 go test ./tutorials/`, and update a
page whose text names the old answer.

## Sibling repositories

| Repository               | What it holds                                                      |
| ------------------------ | ------------------------------------------------------------------ |
| `xo/magic`               | the package that the site documents. `go.mod` pins its release     |
| `xo/transit`             | the Go grammar and the style `onedark` that color the Go code (D6) |
| `chromedp/chromedp-site` | the site that this one copies (D1)                                 |

Do not change a sibling repository from here. If magic must change for a
page, add an item to `docs/BACKLOG.md` here and tell a maintainer.
