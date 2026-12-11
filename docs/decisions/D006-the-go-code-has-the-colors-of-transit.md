# D6. The Go code has the colors of transit

Status: Proposed.

The Go code of the site is colored by the Go grammar of transit, the
port of tree-sitter of the `xo` projects, with its style `onedark`, as on
chromedp-site. `scripts/prepare.mjs` runs `highlight/` before each build.
`highlight/` is a module of its own, because transit needs a newer Go than
magic.
