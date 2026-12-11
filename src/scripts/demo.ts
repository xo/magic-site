// The demo of the page /demo/ (D7). When a reader gives a file, it loads
// magic, which scripts/prepare.mjs builds from demo/ as WebAssembly into
// public/demo/, and shows the report of magicIdentify. The file is read in
// the browser and is not sent anywhere. The report holds text from the file,
// so this script writes it with textContent and never as HTML.

interface Entry {
  offset: number;
  format: string;
  description: string;
}

interface Report {
  name: string;
  size: number;
  description: string;
  mime: string;
  charset: string;
  contentType: string;
  extensions: string[] | null;
  apple: string;
  keepGoing: string;
  inside: string;
  insideMime: string;
  container: string;
  embedded: Entry[] | null;
  more: boolean;
  error: string;
}

declare global {
  interface Window {
    Go: new () => {
      importObject: WebAssembly.Imports;
      run(i: WebAssembly.Instance): Promise<void>;
    };
    magicIdentify?: (name: string, data: Uint8Array) => string;
  }
}

/** The largest file that the demo reads, so that a tab does not run out of memory. */
const maxSize = 256 << 20;

let loading: Promise<void> | undefined;

/** loadScript adds a script of this site to the page. */
function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const s = document.createElement("script");
    s.src = src;
    s.onload = () => resolve();
    s.onerror = () => reject(new Error(`cannot load ${src}`));
    document.head.append(s);
  });
}

/**
 * wasmBytes fetches magic.wasm.gz. A host can send it already decoded, with
 * Content-Encoding: gzip, so the bytes are decoded here only when they still
 * start with the magic number of gzip.
 */
async function wasmBytes(): Promise<ArrayBuffer> {
  const res = await fetch("/demo/magic.wasm.gz");
  if (!res.ok) throw new Error(`cannot load magic: ${res.status} ${res.statusText}`);
  const buf = await res.arrayBuffer();
  const head = new Uint8Array(buf, 0, 2);
  if (head[0] !== 0x1f || head[1] !== 0x8b) return buf;
  const stream = new Blob([buf]).stream().pipeThrough(new DecompressionStream("gzip"));
  return new Response(stream).arrayBuffer();
}

/** load loads magic once, and resolves when magicIdentify is ready. */
function load(): Promise<void> {
  loading ??= (async () => {
    await loadScript("/demo/wasm_exec.js");
    const go = new window.Go();
    const { instance } = await WebAssembly.instantiate(await wasmBytes(), go.importObject);
    const ready = new Promise<void>((resolve) =>
      window.addEventListener("magic-ready", () => resolve(), { once: true })
    );
    void go.run(instance);
    await ready;
  })();
  return loading;
}

/** el returns a new element with text. */
function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  text = "",
  cls = ""
): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (text) e.textContent = text;
  if (cls) e.className = cls;
  return e;
}

/** bytes returns a size for a person, such as 4,062 bytes. */
function bytes(n: number): string {
  return `${n.toLocaleString("en-US")} byte${n === 1 ? "" : "s"}`;
}

/** render writes the report into box. */
function render(box: HTMLElement, r: Report): void {
  box.replaceChildren();
  box.append(el("h3", r.name));
  const dl = el("dl", "", "mg-demo__fields");
  const row = (term: string, value: string, code = true) => {
    if (!value) return;
    dl.append(el("dt", term));
    const dd = el("dd");
    dd.append(code ? el("code", value) : document.createTextNode(value));
    dl.append(dd);
  };
  row("Size", bytes(r.size), false);
  row("Description", r.description);
  row("MIME", r.mime);
  row("Charset", r.charset);
  row("ContentType()", r.contentType);
  row("Extensions", (r.extensions ?? []).join(", "));
  row("Apple", r.apple);
  row("Inside the compressed data", r.inside && `${r.inside} (${r.insideMime})`);
  row("The format in the container", r.container);
  box.append(dl);

  if (r.keepGoing) {
    box.append(el("h4", "Every match, as file --keep-going prints it"));
    box.append(el("pre", r.keepGoing, "mg-demo__pre"));
  }

  const found = r.embedded ?? [];
  box.append(el("h4", "Files that walk finds in it, as binwalk finds them"));
  if (found.length === 0) {
    box.append(el("p", "None."));
  } else {
    const table = el("table", "", "mg-demo__table");
    const head = el("tr");
    for (const h of ["Offset", "Format", "Description"]) head.append(el("th", h));
    table.append(el("thead"));
    table.tHead!.append(head);
    const body = el("tbody");
    for (const e of found) {
      const tr = el("tr");
      const off = el("td");
      off.append(el("code", "0x" + e.offset.toString(16)));
      tr.append(off, el("td", e.format), el("td", e.description));
      body.append(tr);
    }
    table.append(body);
    box.append(table);
    if (r.more) box.append(el("p", "The list stops at 64 matches."));
  }
  if (r.error) box.append(el("p", `Error: ${r.error}`, "mg-demo__error"));
  box.hidden = false;
}

/** identify reads file and shows its report. */
async function identify(root: HTMLElement, file: File): Promise<void> {
  const status = root.querySelector<HTMLElement>(".mg-demo__status")!;
  const box = root.querySelector<HTMLElement>(".mg-demo__report")!;
  if (file.size > maxSize) {
    status.textContent = `${file.name} has ${bytes(file.size)}. The demo reads files of up to 256 MiB.`;
    return;
  }
  try {
    if (!window.magicIdentify) {
      status.textContent = "Loading magic, about 3 MB, once...";
      await load();
    }
    status.textContent = `Reading ${file.name}...`;
    const data = new Uint8Array(await file.arrayBuffer());
    const report = JSON.parse(window.magicIdentify!(file.name, data)) as Report;
    render(box, report);
    status.textContent = `magic identified ${file.name}.`;
  } catch (err) {
    status.textContent = `The demo failed: ${err instanceof Error ? err.message : String(err)}`;
  }
}

/** bind connects the input and the drop area of each demo of the page. */
function bind(): void {
  for (const root of document.querySelectorAll<HTMLElement>(".mg-demo")) {
    if (root.dataset.bound) continue;
    root.dataset.bound = "true";
    const input = root.querySelector<HTMLInputElement>(".mg-demo__input")!;
    const drop = root.querySelector<HTMLElement>(".mg-demo__drop")!;
    input.addEventListener("change", () => {
      const f = input.files?.[0];
      if (f) void identify(root, f);
    });
    drop.addEventListener("dragover", (e) => {
      e.preventDefault();
      drop.classList.add("mg-demo__drop--over");
    });
    drop.addEventListener("dragleave", () => drop.classList.remove("mg-demo__drop--over"));
    drop.addEventListener("drop", (e) => {
      e.preventDefault();
      drop.classList.remove("mg-demo__drop--over");
      const f = e.dataTransfer?.files?.[0];
      if (f) void identify(root, f);
    });
  }
}

bind();
document.addEventListener("astro:page-load", bind);

export {};
