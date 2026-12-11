# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain files,
and any static host serves it. GitHub Pages serves it at
`https://magic.xoxo.sh` (D8). This document says what the build needs, and
how the site is published.

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

`pnpm run build` runs `scripts/prepare.mjs`, then `astro build`. The prepare
step needs Go 1.27.1 or later. It builds the demo for `js/wasm`, colors the Go
code with the module `highlight/`, writes `public/og.png`, and writes the
editor in `public/admin/`. These variables change the build:

| Variable       | What it sets                                                                                          | Default                                  |
| -------------- | ----------------------------------------------------------------------------------------------------- | ---------------------------------------- |
| `SITE_URL`     | the address of the site, for the canonical links, the sitemap, the twins, `llms.txt` and `robots.txt` | `https://magic.xoxo.sh`                  |
| `CMS_AUTH_URL` | the service that signs an editor in to GitHub                                                         | none, so an editor signs in with a token |

## GitHub Pages

GitHub Pages serves the site (D8). `.github/workflows/site.yml` runs the
local check for every push and pull request. On `main`, it then publishes
`dist/` to GitHub Pages, when the variable `PAGES_ENABLED` of the repository is
`true`.

A maintainer sets up the repository once:

1. In the settings of Pages, set the source to "GitHub Actions". Before that,
   Pages builds the files of `main` as they are, which is the source of the
   site and not the site.
2. Set the variable `PAGES_ENABLED` of the repository to `true`.
3. Turn on "Enforce HTTPS" when GitHub has the certificate of the domain.

`public/CNAME` holds `magic.xoxo.sh`, the custom domain of Pages. The DNS
record of `magic.xoxo.sh` is set up outside this repository. On 2026-12-11,
the name did not resolve yet.

## What GitHub Pages does for the site

- It serves a folder as its `index.html`, and `dist/404.html` for a path that
  does not exist.
- It serves each `.md` file as `text/markdown`, and each `.txt` file as
  `text/plain`.
- It serves `demo/magic.wasm.gz` as it is. The page decodes it, and decodes it
  only when it still starts with the magic number of gzip, so a host that
  adds `Content-Encoding: gzip` works too.
- It sets the cache time of every file to 10 minutes.

The pages load no script from another host, such as analytics (D5).

## After the first deploy

`docs/BACKLOG.md` lists the work outside this repository that makes the site
easy to find, such as Search Console and the link from the repository of
magic. A maintainer does each item.

## The editor

The editor is at `/admin/`. A save is a commit to `main`. The site shows the
change after the host builds `main` again.

An editor signs in with a GitHub token that can write to `xo/magic-site`: a
fine-grained token with "Contents: read and write" for that repository.
"Sign In with GitHub" needs the service of `CMS_AUTH_URL`.
