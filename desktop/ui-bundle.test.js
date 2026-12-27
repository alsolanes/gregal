"use strict";
const test = require("node:test");
const assert = require("node:assert");
const fs = require("fs");
const os = require("os");
const path = require("path");
const { prepare, localFile, readProtocol, install, routing } = require("./ui-bundle");

test("el servidor local utilitza la memòria cau de Chromium i el remot manté la interfície inclosa", () => {
  const changes = [];
  const ses = { protocol: {
    handle: scheme => changes.push("+" + scheme),
    unhandle: scheme => changes.push("-" + scheme),
  } };
  let dir = null;
  const sync = routing(ses, { root: () => dir, base: () => "https://gregal.example.org" });
  sync();
  assert.deepEqual(changes, []);
  dir = "ui";
  sync();
  sync();
  assert.deepEqual(changes, ["+http", "+https"]);
  dir = null;
  sync();
  sync();
  assert.deepEqual(changes, ["+http", "+https", "-http", "-https"]);
  dir = "ui";
  sync();
  assert.deepEqual(changes.slice(4), ["+http", "+https"]);
});

function fakeExport(file, args) {
  const out = args[1];
  fs.mkdirSync(path.join(out, "app"), { recursive: true });
  fs.writeFileSync(path.join(out, "index.html"), "<html>codi</html>");
  fs.writeFileSync(path.join(out, "vents.html"), "<html>vents</html>");
  fs.writeFileSync(path.join(out, "app", "i18n-boot.js"), "root.gregalGreeting = () => 'hola';");
  fs.writeFileSync(path.join(out, "ui.json"), JSON.stringify({ protocol: "gregal.v1" }));
  return Promise.resolve();
}

test("exporta una vegada per versió i esborra les velles", async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ui-"));
  let runs = 0;
  const run = (f, a) => { runs++; return fakeExport(f, a); };
  fs.mkdirSync(path.join(dir, "2.0.1"));
  const root = await prepare({ binary: "gregal", dir, version: "2.0.2", run });
  assert.strictEqual(root, path.join(dir, "2.0.2"));
  assert.strictEqual(readProtocol(root), "gregal.v1");
  assert.deepStrictEqual(fs.readdirSync(dir), ["2.0.2"]);
  await prepare({ binary: "gregal", dir, version: "2.0.2", run });
  assert.strictEqual(runs, 1);
});

test("si l'exportació falla, no queda res a mitges i l'app fa com abans", async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ui-"));
  const run = (f, a) => { fs.mkdirSync(a[1]); return Promise.reject(new Error("vell")); };
  assert.strictEqual(await prepare({ binary: "gregal", dir, version: "2.0.2", run }), null);
  assert.deepStrictEqual(fs.readdirSync(dir), []);
  assert.strictEqual(await prepare({ binary: "", dir, version: "2.0.2", run }), null);
});

test("només la web surt del disc, i mai de fora de la carpeta", async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ui-"));
  const root = await prepare({ binary: "gregal", dir, version: "1", run: fakeExport });
  assert.strictEqual(localFile(root, "/"), path.join(root, "index.html"));
  assert.strictEqual(localFile(root, "/vents/xat/3"), path.join(root, "vents.html"));
  assert.strictEqual(localFile(root, "/app/i18n-boot.js"), path.join(root, "app", "i18n-boot.js"));
  assert.strictEqual(localFile(root, "/app/no-hi-es.js"), null); // al servidor
  assert.strictEqual(localFile(root, "/api/health"), null);
  assert.strictEqual(localFile(root, "/app/../ui.json"), null);
  assert.strictEqual(localFile(root, "/app/%2e%2e/ui.json"), null);
  assert.strictEqual(localFile(null, "/"), null);
});

test("la sessió serveix la web del disc per al servidor connectat i deixa passar la resta", async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ui-"));
  const root = await prepare({ binary: "gregal", dir, version: "1", run: fakeExport });
  const handlers = {};
  const passed = [];
  const ses = {
    protocol: { handle: (scheme, fn) => { handlers[scheme] = fn; } },
    fetch: (req, opts) => { passed.push([req.url, opts.bypassCustomProtocolHandlers]); return Promise.resolve(new Response("remot")); },
  };
  let on = root;
  install(ses, { root: () => on, base: () => "https://gregal.example.org" });
  const get = (url, method = "GET") => handlers[new URL(url).protocol.slice(0, -1)]({ url, method });

  let res = await get("https://gregal.example.org/app/i18n-boot.js?fgv=abc");
  assert.match(await res.text(), /gregalGreeting/);
  assert.match(res.headers.get("content-type"), /javascript/);
  assert.strictEqual(res.headers.get("cache-control"), "no-store");
  assert.strictEqual(await (await get("https://gregal.example.org/vents/")).text(), "<html>vents</html>");

  for (const url of ["https://gregal.example.org/api/state", "https://altre.example.org/", "http://gregal.example.org/"]) {
    assert.strictEqual(await (await get(url)).text(), "remot", url);
  }
  assert.strictEqual(await (await get("https://gregal.example.org/", "POST")).text(), "remot");
  on = null; // servidor local o protocol diferent: tot al servidor
  assert.strictEqual(await (await get("https://gregal.example.org/")).text(), "remot");
  assert.ok(passed.every(([, bypass]) => bypass === true));
});
test("renova la interfície quan canvia el backend sense canviar la versió", async t => {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), "ui-rebuild-"));
  t.after(() => fs.rmSync(root, {recursive:true, force:true}));
  const binary = path.join(root, "backend");
  let runs = 0;
  const opts = {binary, dir:path.join(root, "ui"), version:"2.0.23",
    run: (f,a) => { runs++; return fakeExport(f,a); }};
  fs.writeFileSync(binary, "a");
  await prepare(opts);
  await prepare(opts);
  fs.writeFileSync(binary, "new");
  await prepare(opts);
  assert.strictEqual(runs, 2);
});
test("cached assets follow the active bundle and never retain API data", async t => {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "gregal-assets-"));
  t.after(() => fs.rmSync(tmp, {recursive:true, force:true}));
  let dir, get, n = 0;
  const ses = {protocol:{handle:(_,fn)=>{get=fn}},fetch:async()=>new Response(String(++n))};
  install(ses,{root:()=>dir,base:()=>"https://local.invalid"});
  const read = async pathname => (await get({url:"https://local.invalid"+pathname,method:"GET"})).text();
  for (const id of ["one","two"]) {
    dir=path.join(tmp,id);
    fs.mkdirSync(path.join(dir,"app"),{recursive:true});
    fs.writeFileSync(path.join(dir,"app","x.js"),id);
    assert.equal(await read("/app/x.js"),id);
    assert.equal(await read("/app/x.js"),id);
    assert.notEqual(await read("/api/state"),await read("/api/state"));
  }
});
