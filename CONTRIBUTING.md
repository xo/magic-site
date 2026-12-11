# Contributing

## Setup

You need Node.js 22.23.4 or later, pnpm 12.26.0, and Go 1.27.1 or later.

```bash
pnpm install
pnpm run dev
```

The site uses pnpm only. `package.json` names pnpm in `devEngines`, so npm
refuses to install the packages or to run a script. `pnpm-lock.yaml` is the
only lock file, and `pnpm-workspace.yaml` holds the settings of pnpm.

`pnpm run dev` and `pnpm run build` first run `scripts/prepare.mjs`. It
builds the demo for WebAssembly with the Go of your computer, colors the Go
code, writes the image of a link, and writes the editor.

## Change a page

Open the page in `src/content/docs/`, or in the editor at
`http://localhost:4321/admin/`. [docs/CONTENT.md](docs/CONTENT.md) says how a
page is written and how to add a tutorial.

## Before you open a pull request

```bash
bash scripts/precommit.sh
```

The last line says whether the change passes. The check runs gofmt,
`go vet`, `go test`, the tests of `src/lib/`, prettier, `astro check`, the
build, and a check of the built pages.

## The test of the tutorials

The test in `tutorials/` runs each tutorial with `go run`, as a reader does,
and compares its output with its `expected.txt`:

```bash
go test -count=1 ./tutorials/
```

If a change of a tutorial or of magic changes an output on purpose, write
the new output, and read the difference before you commit it:

```bash
MAGIC_SITE_UPDATE=1 go test -count=1 ./tutorials/
```

## Rules

- One pull request does one thing.
- A durable choice gets a decision in `docs/decisions/`.
- Known work goes in `docs/BACKLOG.md`, with the next `W` number.
- Never commit a password, a token, or the address of a private server.

## Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. The standing rules in
[AGENTS.md](AGENTS.md) say when to load each.

`skills-lock.json` names the source of each skill. The `skills` command, a
package of the npm registry, writes that file, and version 1.7.0 is the one
used here. It writes each skill into two folders. Codex and the other agents
read `.agents/skills/<name>`, and Claude Code reads `.claude/skills/<name>`.

To add a skill or to update one, run this in the repository root:

```bash
pnpm dlx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
```

```bash
pnpm dlx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link. A Windows checkout writes a symbolic link as a text file, and
Claude Code then loads no skill and says nothing. `TestSkillsAreCopies` fails
on a link, on a missing copy, and when the two folders differ. See D1.

`.claude/settings.local.json` holds the Claude Code permissions of one person.
The root `.gitignore` ignores it.
