// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";
import { groups } from "./src/lib/groups.mjs";

// SITE_URL is the address that the build is published at (D8).
const site = process.env.SITE_URL ?? "https://magic.xoxo.sh";

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: { processor: satteri({ mdastPlugins: [directives()] }) },
  integrations: [
    starlight({
      title: "magic",
      description:
        "Identify the type of a file or of bytes in pure Go, as the file command does: a port of libmagic with no cgo, and a binwalk for Go.",
      logo: { src: "./src/assets/logo.svg", replacesTitle: true, alt: "magic" },
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/magic" }],
      editLink: { baseUrl: "https://github.com/xo/magic-site/edit/main/" },
      customCss: ["./src/styles/site.css"],
      // The image that a link to the site shows in a chat or a feed (D9).
      head: [
        { tag: "meta", attrs: { property: "og:image", content: new URL("/og.png", site).href } },
        { tag: "meta", attrs: { property: "og:image:width", content: "1200" } },
        { tag: "meta", attrs: { property: "og:image:height", content: "630" } },
        {
          tag: "meta",
          attrs: { property: "og:image:alt", content: "magic: the file command, in pure Go" },
        },
        { tag: "meta", attrs: { name: "twitter:image", content: new URL("/og.png", site).href } },
      ],
      // The Go code has the colors of the style onedark of transit (D6).
      // The other code blocks take the same theme of Shiki, so that every
      // code block looks the same.
      expressiveCode: { themes: ["one-dark-pro"] },
      components: { Head: "./src/components/Head.astro", Footer: "./src/components/Footer.astro" },
      // A link to a page that does not exist stops the build. A link to a
      // file of public/ passes. The editor at /admin/ is a directory of
      // public/ that scripts/prepare.mjs makes, and the twins and llms.txt
      // are endpoints of src/pages/, so they are named here.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/admin" ||
            link === "/admin/" ||
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link.endsWith(".md"),
        }),
      ],
      sidebar: groups.map(([label, directory]) => ({
        label,
        items: [{ autogenerate: { directory } }],
      })),
    }),
  ],
});
