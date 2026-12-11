# D7. The demo runs magic in the browser as WebAssembly

Status: Proposed.

The page `/start/demo/` identifies a file that the reader gives, with
magic compiled to WebAssembly. The file is read with the File API, and its
bytes go to magic in the same page. It is not sent anywhere.

The program is `demo/`. Built for `js/wasm`, it gives the page one function,
`magicIdentify`. Built for another system, it prints the same report as
JSON, so its tests run with `go test`. The report holds the description,
the MIME type, the charset, the extensions, the Apple code, the text of
`--keep-going`, what is inside compressed data, the format inside a
container, and the matches of `walk`.

`scripts/prepare.mjs` builds it with the Go of the computer, and writes
`public/demo/magic.wasm.gz`, about 3 MB, and the `wasm_exec.js` of that
Go. Neither is committed. The page loads them only when a reader gives a
file. A host can send the file decoded, with `Content-Encoding: gzip`, so
`src/scripts/demo.ts` decodes it only when it still starts with the magic
number of gzip.

The demo shows what magic does better than a page of text, and gives a
reason to link to the site.
