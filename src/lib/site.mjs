// The facts of the site that more than one file needs: its address, and the
// version of magic that go.mod pins. The pages, the twins, llms.txt and the
// JSON-LD of the head read them here, so they agree.

import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there. See
// directives.mjs.
const root = pathToFileURL(process.cwd() + "/");

/** The address of the site when the build has no other (D8). */
export const defaultSite = "https://magic.xoxo.sh";

/** The import path of magic, which is also its repository. */
export const modulePath = "github.com/xo/magic";

/** The one-line definition of magic, which the head, llms.txt and the home page use. */
export const summary =
  "magic is a pure Go port of libmagic, the library of the file command. It identifies the type of a file or of bytes: the description, the MIME type, the charset and the extensions, with no cgo. Its package walk finds the files that are embedded in a firmware image, as binwalk does.";

/** magicVersion returns the version of magic that go.mod requires, such as v0.10.3. */
export function magicVersion() {
  const mod = readFileSync(new URL("go.mod", root), "utf8");
  const m = /^\s*github\.com\/xo\/magic (v\S+)/m.exec(mod);
  if (!m) throw new Error("go.mod does not require github.com/xo/magic");
  return m[1];
}
