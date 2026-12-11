# D8. The site is at https://magic.xoxo.sh

Status: Decided.

The maintainer decided on 2026-12-11 that the site is at
`https://magic.xoxo.sh`, a subdomain of `xoxo.sh`. Another session of the
maintainer set up its host. It turned on GitHub Pages for this repository, with
the custom domain `magic.xoxo.sh`.

The site deploys as chromedp-site does. The workflow
`.github/workflows/site.yml` builds `dist/` and publishes it to GitHub Pages
from `main`, when the variable `PAGES_ENABLED` of the repository is `true`.
`public/CNAME` holds the domain, so every deploy keeps it. `docs/DEPLOY.md`
lists the settings of the repository that this needs.

`SITE_URL` sets the address for a build at another address, such as a
preview.
