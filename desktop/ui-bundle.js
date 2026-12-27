"use strict";
// La interfície va dins l'app. Connectada a un servidor remot, l'escriptori no baixa la web pel túnel:
// la treu una vegada del backend que porta a dins (gregal --export-ui) i serveix des del disc
// /, /vents i /app/*. Al servidor només li demana la resta (/api/…), amb el mateix origen i les
// mateixes galetes. Així un intermediari (Cloudflare) no pot deixar l'app trencada amb una còpia
// vella o un 404 guardat d'un fitxer de la web.
const fs = require("fs");
const path = require("path");
const { execFile } = require("child_process");

const TYPES = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".json": "application/json",
  ".webmanifest": "application/manifest+json",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".webp": "image/webp",
  ".woff2": "font/woff2",
  ".ico": "image/x-icon",
};

// prepare exporta la web del backend a <dir>/<version> la primera vegada (a una carpeta temporal i
// després la reanomena, perquè una exportació a mitges no compti) i esborra les d'altres versions.
// Torna la carpeta, o null si no hi ha backend o l'exportació falla: llavors l'app fa com abans.
let exportGeneration = 0;
async function prepare({ binary, dir, version, run = execFileP }) {
  if (!binary || !dir || !version) return null;
  const target = path.join(dir, version);
  // Dues compilacions locals poden tenir la mateixa versió.
  const stat = fs.statSync(binary, { throwIfNoEntry: false });
  const stamp = stat ? `${stat.size}:${stat.mtimeMs}` : "";
  const marker = ".backend";
  if (fs.existsSync(path.join(target, "ui.json"))) {
    try {
      if (fs.readFileSync(path.join(target, marker), "utf8") === stamp) return target;
    } catch { /* Actualitza també les còpies antigues sense marca. */ }
  }
  const tmp = `${target}.tmp-${process.pid}`;
  try {
    fs.rmSync(tmp, { recursive: true, force: true });
    await run(binary, ["--export-ui", tmp]);
    if (!fs.existsSync(path.join(tmp, "ui.json"))) throw new Error("export-ui sense ui.json");
    fs.writeFileSync(path.join(tmp, marker), stamp);
    fs.rmSync(target, { recursive: true, force: true });
    fs.renameSync(tmp, target);
    exportGeneration++;
  } catch (e) {
    fs.rmSync(tmp, { recursive: true, force: true });
    return null;
  }
  for (const old of fs.readdirSync(dir)) {
    if (old !== version) fs.rmSync(path.join(dir, old), { recursive: true, force: true });
  }
  return target;
}

function execFileP(file, args) {
  return new Promise((resolve, reject) => {
    execFile(file, args, { timeout: 60000, windowsHide: true }, err => (err ? reject(err) : resolve()));
  });
}

// localFile: el fitxer de la web exportada per a aquesta ruta, o null (llavors va al servidor).
function assetPath(root, pathname) {
  if (!root) return null;
  let p;
  try { p = decodeURIComponent(pathname); } catch (e) { return null; }
  if (p === "/" || p === "") return path.join(root, "index.html");
  if (p === "/vents" || p.startsWith("/vents/")) return path.join(root, "vents.html");
  if (!p.startsWith("/app/")) return null;
  const file = path.resolve(root, "." + p);
  if (!file.startsWith(path.resolve(root, "app") + path.sep)) return null;
  return file;
}

function localFile(root, pathname) {
  const file = assetPath(root, pathname);
  if (!file) return null;
  try { return fs.statSync(file).isFile() ? file : null; } catch (e) { return null; }
}

// readProtocol: el protocol de l'API que parla la web exportada (ui.json).
function readProtocol(root) {
  try { return JSON.parse(fs.readFileSync(path.join(root, "ui.json"), "utf8")).protocol || ""; } catch (e) { return ""; }
}

// install fa que la sessió serveixi la web exportada per a l'origen del servidor connectat. root()
// torna la carpeta o null quan no s'ha de fer servir (servidor local, protocol diferent…); base() és
// l'adreça del servidor. La resta de peticions surten tal qual.
function install(ses, { root, base }) {
  // Only immutable assets extracted from our backend. Never cache API data,
  // session responses or HTML. A same-version re-export also invalidates it.
  const cache = new Map();
  let generation, lastDir, size = 0;
  const limit = 8 * 1024 * 1024;
  async function asset(dir, file) {
    if (generation !== exportGeneration || dir !== lastDir) {
      cache.clear();
      generation = exportGeneration;
      lastDir = dir;
      size = 0;
    }
    if (cache.has(file)) return cache.get(file);
    const current = generation;
    const bytes = await fs.promises.readFile(file);
    if (current === generation && generation === exportGeneration && lastDir === dir &&
        bytes.length <= limit && !file.endsWith(".html") && !cache.has(file)) {
      while (cache.size >= 512 || size + bytes.length > limit) {
        const oldest = cache.keys().next().value;
        size -= cache.get(oldest).length;
        cache.delete(oldest);
      }
      cache.set(file, bytes);
      size += bytes.length;
    }
    return bytes;
  }
  const handler = async req => {
    const dir = root();
    if (dir && (req.method === "GET" || req.method === "HEAD")) {
      let u, b;
      try { u = new URL(req.url); b = new URL(base()); } catch (e) { u = null; }
      const file = u && u.origin === b.origin ? assetPath(dir, u.pathname) : null;
      if (file) {
        let body = null;
        try {
          if (req.method === "HEAD") {
            if (!(await fs.promises.stat(file)).isFile()) return ses.fetch(req, { bypassCustomProtocolHandlers: true });
          } else body = await asset(dir, file);
        } catch (err) {
          if (!["ENOENT", "EISDIR", "ENOTDIR"].includes(err.code)) throw err;
          return ses.fetch(req, { bypassCustomProtocolHandlers: true });
        }
        return new Response(body, { headers: { "content-type": TYPES[path.extname(file)] || "application/octet-stream", "cache-control": "no-store" } });
      }
    }
    return ses.fetch(req, { bypassCustomProtocolHandlers: true });
  };
  ses.protocol.handle("http", handler);
  ses.protocol.handle("https", handler);
}

// Chromium can reuse the versioned assets from the managed server directly.
// Going through protocol.handle + ses.fetch for every local module forces
// a round trip through the Electron main process, even on a cache hit.
function routing(ses, options) {
  let attached = false;
  return () => {
    const needed = !!options.root();
    if (attached === needed) return;
    if (needed) {
      install(ses, options);
    } else {
      ses.protocol.unhandle("http");
      ses.protocol.unhandle("https");
    }
    attached = needed;
  };
}

module.exports = { prepare, localFile, readProtocol, install, routing };
