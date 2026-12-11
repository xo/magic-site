// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { defaultSite, magicVersion, modulePath, summary } from "../lib/site.mjs";
import { groups, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL(defaultSite);
  const all = await pages();
  const lines = [
    "# magic",
    "",
    `> ${summary}`,
    "",
    `Install it with \`go get ${modulePath}\`. Its import path is ${modulePath}, and it needs Go 1.27 or later and no C compiler. This site follows ${modulePath} ${magicVersion()}. The API reference is at https://pkg.go.dev/${modulePath}, and the source at https://${modulePath}.`,
    "",
    "Each link below is the Markdown of a page. Each guide holds a complete program, which a test of the site runs, and its output. /llms-full.txt holds every page in one file.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  lines.push(
    "",
    "## Optional",
    "",
    `- [API reference](https://pkg.go.dev/${modulePath}): every function, type and option, with examples.`,
    `- [README](https://${modulePath}/blob/main/README.md): the package, its options, and how it is tested.`,
    `- [Every page in one file](${new URL("/llms-full.txt", base)})`
  );
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
