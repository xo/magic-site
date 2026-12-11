---
title: Errors
description: Handle the errors of magic. WithErrors returns a DetectError that names the forms that failed, and a context that is done stops a detection with ErrStopped.
sidebar:
  order: 6
---

magic returns an error when the context of the call is done, when an option
is not valid, when `DetectFile` cannot open the file, and when a reader
fails. With `magic.WithErrors()`, it also returns the errors that libmagic
reports, as `file -E` does.

::program{name="errors"}

## WithErrors and DetectError

libmagic finds each form of an answer with a call of its own, and each call
can fail on its own. With `WithErrors`, a detection where some forms fail
returns a `Result` with the forms that worked, and a `*magic.DetectError`:

- `Forms` names each form that failed, such as `magic.FormDescription`.
- `Errs` holds the error of each form, at the same index.
- `Failed(form)` tells whether a form failed.

A form that is `""` and did not fail is the answer of libmagic, which gives
no answer for some forms. For a broken link, the description fails, and
`MIME` is `inode/symlink`.

`DetectError` has `Unwrap() []error`, so `errors.Is` and `errors.As` find
each error. The text of the error is the text of libmagic, after the prefix
`magic: `.

## A context that is done

A detection stops between two rules when its context is done. The error
wraps `magic.ErrStopped` and the error of the context, so
`errors.Is(err, context.DeadlineExceeded)` finds a timeout. Give a large
file or a slow reader a context with a deadline.
