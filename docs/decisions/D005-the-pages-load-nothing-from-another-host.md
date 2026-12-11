# D5. The pages load nothing from another host

Status: Proposed.

A page loads no script, style, font, image or frame from another host,
and the site has no analytics. `scripts/check-dist.mjs` checks the built
pages. The demo loads magic and the loader of Go from this site. The editor
at `/admin/` is the one exception, because it talks to GitHub.

A reader of the demo can trust that the file stays in the page, because the
page loads nothing that could send it.
