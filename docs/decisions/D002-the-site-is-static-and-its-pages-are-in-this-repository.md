# D2. The site is static and its pages are in this repository

Status: Proposed.

The site is the folder `dist/` that `pnpm run build` makes. Any static
host serves it. The pages are Markdown files in `src/content/docs/`, so a
change of a page is a change of this repository, with its review and its
history. The web editor at `/admin/` edits the same files, and a save is a
commit to `main`.
