# magic-site backlog

This file records the planned work for the site. Each item names the files
it touches, so that the work can start without finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three
rules govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status
in that heading, as in `## W1. Link to the site from magic: Done`.

## W1. Link to the site from magic

A maintainer adds the address of the site in the repository of magic:

- The field "Website" of the repository `xo/magic` on GitHub, and the topics
  `go`, `golang`, `libmagic`, `file-type`, `mime-type`, `mime`,
  `content-type`, `binwalk`, `firmware` and `webassembly`.
- A link near the top of the `README.md` of magic.
- A link in the package documentation of magic, in `doc.go` or `magic.go`, so
  that pkg.go.dev shows it.

Each one is in another repository, so this repository does not do it (D9).

## W2. Tell search engines of the site

After the first deploy, a maintainer:

- Adds `https://magic.xoxo.sh` to Google Search Console and to Bing
  Webmaster Tools, proves that they own it, and sends the sitemap,
  `https://magic.xoxo.sh/sitemap-index.xml`.
- Tells IndexNow of the pages, through Bing Webmaster Tools.
- Asks to list magic in awesome-go, under "Files" or "Utilities", with a link
  to the repository.

## W3. A sign-in service for the editor

The editor needs a service at `CMS_AUTH_URL` for "Sign In with GitHub".
Until then, an editor signs in with a token. See `docs/DEPLOY.md`.

## W4. A smaller demo

The demo is about 10 MB, and about 3 MB with gzip, because it holds `walk`,
its formats, `container` and four decoders. Measure the demo with only the
package `magic` and the decoder of gzip, and ask a maintainer whether the
walker stays in the demo. Files: `demo/`, `scripts/prepare.mjs`.

## W5. Measure the sizes of the comparison with a program

The page `/project/compare/` gives the size that each package adds to a
program, measured by hand on 2026-12-11 (D10). A test that builds the four
small programs and writes the table would keep the numbers current. Files:
`tutorials/`, `src/content/docs/project/compare.md`.

## W6. A page of the formats

A page that lists the formats that magic knows, from the rules of `file`,
and the formats of the walker, would answer the question "does magic know
this format?". It needs a program that lists them, which magic does not
export.

## W7. Publish the site with the workflow

On 2026-12-11, the source of GitHub Pages became "GitHub Actions", and the
variable `PAGES_ENABLED` of the repository became `true`. The workflow
publishes the site from `main`. One step is left: turn on "Enforce HTTPS"
when the name `magic.xoxo.sh` resolves and GitHub has its certificate. See
`docs/DEPLOY.md`.
