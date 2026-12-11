// The editor components of the site, for the Markdown body of a page. Each
// one turns a directive of the Markdown into a form and back. Each directive
// is one that src/lib/directives.mjs reads. See docs/CONTENT.md.

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

const nameField = (label) => ({
  name: "name",
  label,
  widget: "string",
  pattern: ["^[a-z0-9][a-z0-9-]*$", "Use a-z, 0-9 and -"],
});

// ::program{name="first-program"}
CMS.registerEditorComponent({
  id: "program",
  label: "Program of a guide",
  fields: [nameField("Tutorial (a folder of tutorials/)")],
  pattern: /^::program\{name="([a-z0-9-]+)"\}$/m,
  fromBlock: (match) => ({ name: match[1] }),
  toBlock: ({ name }) => `::program{name="${name ?? ""}"}`,
  toPreview: ({ name }) =>
    `<p><strong>The program tutorials/${escape(name)}/main.go and its output</strong></p>`,
});

// ::demo
CMS.registerEditorComponent({
  id: "demo",
  label: "Demo",
  fields: [],
  pattern: /^::demo$/m,
  fromBlock: () => ({}),
  toBlock: () => "::demo",
  toPreview: () => "<p><strong>The demo that identifies a file in the browser</strong></p>",
});
