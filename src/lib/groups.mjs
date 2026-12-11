// The groups of the sidebar, in its order, with the folder of src/content/docs
// that holds the pages of each. astro.config.mjs makes the sidebar from them,
// and src/lib/twins.ts orders llms.txt and llms-full.txt by them. A new
// folder of pages also needs a file in cms/collections/. See docs/CONTENT.md.

/** @type {[string, string][]} */
export const groups = [
  ["Get started", "start"],
  ["Guides", "guides"],
  ["Find embedded files", "walk"],
  ["Project", "project"],
];
