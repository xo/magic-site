# D10. The comparison with other packages comes from a tested program

Status: Proposed.

The page `/project/compare/` compares magic with `net/http`,
gabriel-vasile/mimetype and h2non/filetype. Its answers come from the
tutorial `compare`, which runs the four packages on the same files, and
which the test of the tutorials runs. So the answers on the page are what
the versions of `go.mod` give, and a new version that changes an answer
fails the test.

The page states where another package does better, such as the MIME type
of a time zone file, and says which package fits which need. A fair page is
one that a reader trusts and links to.

The sizes on the page were measured by hand on 2026-12-11. W5 makes a
program that measures them.
