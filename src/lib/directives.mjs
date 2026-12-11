// The directives of the pages, and their text for the Markdown twins of the
// pages. A page is Markdown with these leaf directives, each on a line of its
// own (D4):
//
//   ::program{name="first-program"}
//   ::demo
//
// ::program shows the program of tutorials/<name>/, the sample files that it
// reads, and its expected output. ::demo shows the demo that identifies a
// file in the browser (D7). A wrong directive stops the build. The functions
// of this file give the HTML of the site and the Markdown of the twins
// (src/pages/[...slug].md.ts), so both show the same facts. See
// docs/CONTENT.md.

import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { codeHTML } from "./highlight.mjs";
import { pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there. Vite bundles
// this file for the endpoints of src/pages/, so a path relative to the file
// does not work.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;

/** The address of the repository on GitHub, for the links to the files. */
export const repoURL = "https://github.com/xo/magic-site";

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** checkName throws when name is not the name of a tutorial. */
function checkName(directive, name, where) {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::${directive} needs name="<name>", with a-z, 0-9 and -`);
  }
}

/** samples returns the names of the sample files of a tutorial, in order. */
function samples(dir) {
  const path = new URL("samples/", dir);
  if (!existsSync(path)) return [];
  return readdirSync(path)
    .filter((f) => statSync(new URL(f, path)).isFile())
    .sort();
}

/**
 * programMarkdown returns the program of the tutorial tutorials/<name>/, its
 * sample files and its expected output, as Markdown. The site and the twins
 * use the same text. The code is read from the files, so a page never holds
 * a copy.
 */
export function programMarkdown(name, where = "a page") {
  checkName("program", name, where);
  const dir = new URL(`tutorials/${name}/`, root);
  if (!existsSync(new URL("main.go", dir))) {
    throw new Error(`${where}: tutorials/${name}/main.go does not exist`);
  }
  const expected = new URL("expected.txt", dir);
  if (!existsSync(expected)) {
    throw new Error(
      `${where}: tutorials/${name}/expected.txt does not exist. Write it with MAGIC_SITE_UPDATE=1 go test ./tutorials/`
    );
  }
  const fence = (lang, title, text) =>
    "````" + lang + ` title="${title}"\n` + text.replace(/\n+$/, "") + "\n````";
  const out = [fence("go", "main.go", readFileSync(new URL("main.go", dir), "utf8"))];
  const files = samples(dir);
  const folder = `${repoURL}/tree/main/tutorials/${name}`;
  if (files.length > 0) {
    const links = files.map((f) => `[${f}](${folder}/samples/${f})`).join(", ");
    out.push(
      `The program reads the sample files of the folder \`samples\`: ${links}. ` +
        `They come from the tests of magic. In [the folder of the program](${folder}), \`go run .\` prints:`
    );
  } else {
    out.push(`In [the folder of the program](${folder}), \`go run .\` prints:`);
  }
  out.push(fence("text", "Output", readFileSync(expected, "utf8")));
  return out.join("\n\n");
}

/**
 * programSite returns a tutorial for a page of the site: the Go file as a
 * code block with the colors of transit, and the rest as Markdown. The twins
 * use programMarkdown, which has the same text.
 */
export function programSite(name, where = "a page") {
  return programMarkdown(name, where).replace(
    /^````go title="([^"]+)"\n([\s\S]*?)\n````$/gm,
    (fence, title, text) => {
      const html = codeHTML(text, title);
      return html ? `\n${html}\n` : fence;
    }
  );
}

/**
 * demoHTML returns the demo: a place to drop a file, and the report of
 * magic. src/scripts/demo.ts loads magic as WebAssembly when a reader gives
 * a file, and fills in the report. The file never leaves the browser (D7).
 */
export function demoHTML() {
  return (
    `<section class="mg-demo not-content" aria-label="Identify a file in this browser">` +
    `<label class="mg-demo__drop" for="mg-demo-file">` +
    `<span class="mg-demo__title">Drop a file here, or choose one</span>` +
    `<span class="mg-demo__note">magic runs in this page as WebAssembly. The file stays on your computer.</span>` +
    `<input id="mg-demo-file" class="mg-demo__input" type="file" />` +
    `</label>` +
    `<p class="mg-demo__status" role="status" aria-live="polite"></p>` +
    `<div class="mg-demo__report" hidden></div>` +
    `<noscript><p>The demo needs JavaScript and WebAssembly. ` +
    `The guides show the same answers as Go programs.</p></noscript>` +
    `</section>`
  );
}

/** demoMarkdown returns the text of the demo for a Markdown twin. */
export function demoMarkdown() {
  return [
    "Demo: the HTML page holds a place to drop a file. The page then loads magic, compiled to WebAssembly",
    "from the program demo/ of the repository of the site, and shows what magic says of the file: the description,",
    "the MIME type, the charset, the extensions, every match, what is inside compressed data, the format inside a",
    "container, and the files that the package walk finds in it. The file is read in the browser and is not sent anywhere.",
    "An agent gets the same answers by running a Go program with magic, as the guides show.",
  ].join(" ");
}

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages and for llms-full.txt.
 */
export function expand(markdown, where) {
  return markdown.replace(
    /^::(program|demo)(?:\[([^\]]*)\])?(?:\{([^}]*)\})?[ \t]*$/gm,
    (_, directive, _caption = "", attrs = "") => {
      if (directive === "demo") return demoMarkdown();
      const name = /name="([^"]*)"/.exec(attrs)?.[1] ?? "";
      return programMarkdown(name, where);
    }
  );
}

/**
 * The Satteri plugin of the two directives.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "magic-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? decodeURIComponent(new URL(ctx.fileURL).pathname) : "a page";
      switch (node.name) {
        case "program":
          return { raw: programSite(node.attributes?.name ?? "", where), mdxExpressions: false };
        case "demo":
          return { raw: demoHTML(), mdxExpressions: false };
      }
    },
    // A code block of Go gets the colors of transit (D6). The other code
    // blocks, and a Go text that highlight.json does not hold, stay with
    // Expressive Code.
    code(node) {
      if (node.lang !== "go") return;
      const title = /title="([^"]*)"/.exec(node.meta ?? "")?.[1] ?? "";
      const html = codeHTML(node.value, title);
      if (html) return { raw: html, mdxExpressions: false };
    },
  };
}
