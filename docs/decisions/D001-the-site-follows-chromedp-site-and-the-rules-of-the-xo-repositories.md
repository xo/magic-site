# D1. The site follows chromedp-site and the rules of the xo repositories

Status: Decided.

The maintainer decided on 2026-12-11 that the site of magic is a new
repository, `xo/magic-site`, patterned on `chromedp/chromedp-site`. The
site copies its shape: Astro and Starlight, pages in Markdown, directives,
the Markdown twins, the colors of transit, the web editor, and the local
check.

The repository follows the rules of every `xo` repository for coding
agents (dbmeta D110), which magic adopts too (magic D15):

- The root holds four documents: `README.md`, `AGENTS.md`, `CLAUDE.md` and
  `CONTRIBUTING.md`. Every other document goes in `docs/`.
- `CLAUDE.md` holds one line, `@AGENTS.md`.
- The skills `simple-english` and `go-pedantry` are ordinary folders in
  `.agents/skills/` and `.claude/skills/`, the same as those of magic, and
  `skills-lock.json` names their source.
- An agent stages changes for review, and commits and pushes only when a
  maintainer says so.

The site has no recordings of Chrome, and no table of examples, which
chromedp-site has. Its programs are the guides of `tutorials/`, and its
interactive part is the demo of D7.
