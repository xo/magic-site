// robots.txt: every crawler may read every page, the twins and llms.txt
// included, and the sitemap is named (D9). Starlight writes the sitemap when
// the build has a site.
import type { APIRoute } from "astro";
import { defaultSite } from "../lib/site.mjs";

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL(defaultSite);
  const text = [
    "User-agent: *",
    "Allow: /",
    "",
    `Sitemap: ${new URL("/sitemap-index.xml", base)}`,
    "",
  ].join("\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
