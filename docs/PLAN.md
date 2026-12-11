# Plan

The site of magic shows what magic does, with a tested program for each task,
and lets a reader try it on a file of their own. It is easy to find for a
person who searches for a Go package that detects the type of a file, and
easy to read for a coding agent.

## The pages

| Group               | Pages                                                                                                                                                                                                                                |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Get started         | Install, Your first program, Try it in your browser                                                                                                                                                                                  |
| Guides              | Identify files, Check an upload in an HTTP server, Keep every match, Look inside compressed data, Read from a file system of your own, Errors, Name the format inside a container, More exact types, Options, TinyGo and WebAssembly |
| Find embedded files | Walk a firmware image, Extract the files                                                                                                                                                                                             |
| Project             | Compare magic with other Go packages, How magic is tested, Questions, Move from the cgo package, For coding agents, About                                                                                                            |

## Open questions

The maintainers answer these. Do not decide one on your own.

1. The source of GitHub Pages is still the branch `main`, and the variable
   `PAGES_ENABLED` is not set. W7 holds the change of the settings.
2. Is a demo of about 3 MB with gzip right for the page, or must the demo
   hold only the package `magic`, which is smaller? W4 measures it.
3. Does the site get a sign-in service for the editor, as `CMS_AUTH_URL`, or
   do editors use a token?
4. Must the README of magic, and its documentation on pkg.go.dev, link to the
   site? W1 holds the change, which is in another repository.
