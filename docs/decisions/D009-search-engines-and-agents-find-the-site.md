# D9. Search engines and agents find the site

Status: Proposed.

The maintainer asked on 2026-12-11 for a site that is easy to find. The
session asked GPT-6 Astra and Gemini 3.1 Pro, and the sessions of
transit-site and hail-site, which asked the same models. They agreed on
these points, and the site does each one:

- The HTML is the canonical form. Starlight writes the canonical link, the
  description, the Open Graph tags and the sitemap.
- The image of a link, `/og.png`, is 1200 by 630 pixels, with the logo and
  one line. `scripts/og.mjs` writes it.
- The home page has JSON-LD for a `WebSite` and a `SoftwareSourceCode`,
  with the repository, the license and the version. Every other page has a
  `TechArticle` and a `BreadcrumbList`. The site has no `FAQPage` or
  `HowTo` JSON-LD, because Google no longer shows them for a site such as
  this.
- Each page has a Markdown twin at its address with `.md`. The head links
  to it with `<link rel="alternate" type="text/markdown">`, and the footer
  links to it as text, because few agents read the head.
- `/llms.txt` lists the twins, and `/llms-full.txt` holds every page. They
  help agents. Google Search does not read them.
- `/robots.txt` allows every crawler, and names the sitemap.
- The title and the description of each page name the task, such as
  "Check an upload in an HTTP server", in the words a person searches with.
- The comparison with the other Go packages comes from a tested program
  (D10).

The models also named work outside this repository. Each one is in
`docs/BACKLOG.md`, because a maintainer does it: the homepage and topics
of the repository of magic, a link from the README and the documentation of
magic, Search Console and Bing Webmaster Tools, and a listing in
awesome-go.

The module path stays `github.com/xo/magic`. The site serves no `go-import`
meta tag, because a vanity path that differs from `go.mod` breaks
`go get`.
