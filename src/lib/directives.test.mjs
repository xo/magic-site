// Tests of src/lib/directives.mjs, which read the tutorials of the
// repository. Run them with node --test "src/lib/*.test.mjs".
import assert from "node:assert/strict";
import { test } from "node:test";
import { demoHTML, expand, programMarkdown } from "./directives.mjs";

test("expand replaces each directive with Markdown", () => {
  const md = expand('Intro.\n\n::program{name="first-program"}\n\n::demo\n', "test");
  assert.doesNotMatch(md, /^::/m);
  assert.match(md, /````go title="main.go"/);
  assert.match(md, /````text title="Output"/);
  assert.match(md, /^Demo: /m);
});

test("a program shows the output of expected.txt", () => {
  const md = programMarkdown("first-program", "test");
  assert.match(md, /GIF image data, version 89a, 320 x 200/);
});

test("a program links its sample files", () => {
  const md = programMarkdown("files", "test");
  assert.match(
    md,
    /\[utf8\.txt\]\(https:\/\/github\.com\/xo\/magic-site\/tree\/main\/tutorials\/files\/samples\/utf8\.txt\)/
  );
});

test("the demo has a file input and a status for screen readers", () => {
  const html = demoHTML();
  assert.match(html, /<input id="mg-demo-file"[^>]*type="file"/);
  assert.match(html, /role="status"/);
});

test("a wrong directive stops the build", () => {
  assert.throws(() => programMarkdown("no-such-tutorial", "test"), /does not exist/);
  assert.throws(() => programMarkdown("Bad Name", "test"), /name=/);
  assert.throws(() => expand("::program", "test"), /name=/);
});
