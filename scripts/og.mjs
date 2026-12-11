// Writes public/og.png, the image of 1200 by 630 pixels that a link to the
// site shows in a chat or a feed (D9): the logo of magic and one line that
// says what it is. scripts/prepare.mjs runs it before each build. The text
// takes a sans-serif font of the computer that builds the site.
//
//   node scripts/og.mjs

import sharp from "sharp";
import { readFile } from "node:fs/promises";
import { join } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const width = 1200;
const height = 630;

const logo = await sharp(await readFile(join(root, "src", "assets", "logo.svg")))
  .resize({ width: 900 })
  .png()
  .toBuffer();
const meta = await sharp(logo).metadata();

const text = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}">
  <rect width="100%" height="100%" fill="#ffffff"/>
  <text x="50%" y="560" text-anchor="middle" font-family="sans-serif" font-size="40" fill="#2a1d6e">The file command, in pure Go. No cgo.</text>
</svg>`;

await sharp(Buffer.from(text))
  .composite([{ input: logo, top: 40, left: Math.round((width - (meta.width ?? 900)) / 2) }])
  .png()
  .toFile(join(root, "public", "og.png"));
console.log("og: wrote public/og.png");
