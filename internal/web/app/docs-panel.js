// Panell lateral dels documents vius del projecte (internal/gdocs). S'obre
// sol quan l'agent escriu un document (event doc_changed del torn) i el
// segueix en directe amb /api/docs/{id}/stream; la vista és doc-view.js.
// El botó «Gregal Docs» de la barra lateral hi obre l'inici (doc-home.js).
import { idioma } from './i18n.js';
import { parseFrame } from './runs.js';
import { importTypes, importIssue, saveError, chooseExport, confirmImport, libraryDrop } from './docs-files.js';

const $ = id => document.getElementById(id);
const tx = (ca, en) => (idioma() === 'en' ? en : ca);
const G = () => window.gregal;
// L'API dels documents respon els errors com a {error}: se'n mostra el text.
const errorText = async r => { const t = await r.text(); try { return JSON.parse(t).error || t; } catch { return t; } };
// scope 'mine': un document de «Els meus documents», no del projecte.
// theme: el tema del document obert ("" = el per defecte).
const state = { id: '', visible: false, scope: '', kind: '', title: '', theme: '' };
// studio: Gregal Docs a pantalla completa (docs-studio.js, docs-ai.js, docs-studio.css),
// amb la portada i l'assistent al costat del document. Sense, el panell
// lateral de sempre al costat del xat. La finestra pròpia (doc-page.js) hi
// és sempre.
const standalone = !!window.gregalDocsStandalone;
let studio = false, spaceNav;
let ctrl = null, live = null;
const extras = () => window.gregalDocWorkspace;
function cleanup() {
  ctrl?.abort();
  clearDrag?.();
  state.ai?.destroy?.();
  state.ai=null;
  const chat=$('docsAI');
  if(chat?.dataset)delete chat.dataset.doc;
  releaseView();
}
function releaseView() {
  live?.ui?.destroy();
  live?.view.destroy?.();
  live?.edit.destroy?.();
  live = null;
}
async function flush() {
  const active = live;
  if (!active?.view.flush) return true;
  try {
    const saved = await active.view.flush();
    return live === active && saved !== false && !active.view.dirty;
  } catch (e) {
    if (live === active) active.edit.error(e.message || String(e));
    return false;
  }
}
function afterSave(fn) {
  if (live?.view.dirty) return flush().then(ok => { if (ok) return fn(); });
  return fn();
}


const pane = document.createElement('aside');
pane.id = 'docsPanel';
pane.hidden = true;
pane.innerHTML = '<header><button id="docsHome" type="button"></button><button id="docsFile" type="button" aria-haspopup="menu" aria-expanded="false" aria-controls="docsFileMenu"></button>' +
  '<span id="docsKind" aria-hidden="true"></span><select id="docsList"></select><input id="docsRename" type="text" maxlength="200" hidden>' +
  '<span class="ds-spacer"></span><button id="docsTheme" type="button" aria-haspopup="dialog" aria-expanded="false"></button><a id="docsDownload"></a><button id="docsAIBtn" type="button"></button>' +
  '<button id="docsExpand" type="button"></button><button id="docsWindow" type="button"></button><button id="docsClose" type="button">×</button></header>' +
  '<div id="docsFileMenu" role="menu" hidden></div><input id="docsImportFile" type="file" hidden ' + (standalone ? '' : 'multiple ') + 'accept="' + importTypes + '">' +
  '<div id="docsThemes" role="dialog" hidden></div><input id="docsThemeFile" type="file" hidden accept=".thmx,.dotx,.docx,.dotm,.docm,.potx,.pptx,.potm,.pptm,.xltx,.xlsx,.xml">' +
  '<div id="docsMain"><div id="docsBody" class="body"></div><aside id="docsAI" hidden></aside></div>';
$('workbench').append(pane);
const clearDrag = extras() ? libraryDrop(pane, tx, importFiles) : null;
const style = document.createElement('style');
// Les icones del panell són màscares: es pinten amb currentColor o amb el
// color del tipus de document, en tots els temes.
const mask = d => 'url("data:image/svg+xml,' + encodeURIComponent('<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#000" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="' + d + '"/></svg>') + '")';
const ICON = {
  doc: 'M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7zM14 2v5h6M16 13H8M16 17H8M10 9H8',
  deck: 'M2 3h20M21 3v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V3M7 21l5-5 5 5',
  sheet: 'M3 5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2zM3 9h18M3 15h18M9 3v18',
  download: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M7 10l5 5 5-5M12 15V3',
  window: 'M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6',
  close: 'M18 6 6 18M6 6l12 12',
  plus: 'M12 5v14M5 12h14',
  upload: 'M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4M17 8l-5-5-5 5M12 3v12',
  chevron: 'M6 9l6 6 6-6',
  folder: 'M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9l-.8-1.2A2 2 0 0 0 7.9 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2z',
  copy: 'M8 8h12v12H8zM4 16V4h12',
  pencil: 'M12 20h9M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z',
  trash: 'M3 6h18M8 6V4h8v2M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6M10 11v6M14 11v6',
  image: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM21 15l-5-5L5 21M10 8.5a1.5 1.5 0 1 1-3 0 1.5 1.5 0 0 1 3 0',
};
const glyph = (d, size = 16) => 'content:"";flex:none;width:' + size + 'px;height:' + size + 'px;background:currentColor;-webkit-mask:' + mask(d) + ' center/contain no-repeat;mask:' + mask(d) + ' center/contain no-repeat';
// Botó del panell: secundari (vora) o primari (color d'accent, com .ws-btn.primari).
const BTN = 'display:inline-flex;align-items:center;justify-content:center;gap:6px;height:30px;box-sizing:border-box;padding:0 11px;border:1px solid var(--line-hi);border-radius:6px;background:var(--surface);color:var(--ink);cursor:pointer;font-weight:500;font-size:var(--t2);line-height:1;font-family:inherit;text-decoration:none;white-space:nowrap;transition:background-color .15s,border-color .15s,color .15s';
const PRIMARY = 'background:var(--accent);border-color:var(--accent);color:var(--bg);font-weight:600';
style.textContent = '#docsPanel[hidden]{display:none}#docsPanel{flex:0 0 460px;width:460px;min-width:0;border-left:1px solid var(--line);display:flex;flex-direction:column;background:var(--panel);color:var(--ink);overflow:hidden}' +
  '#docsPanel :is(button,a,select,input,textarea):focus-visible{outline:2px solid var(--accent);outline-offset:1px}' +
  // Capçalera: el títol del document (la llista), la descàrrega i dues icones.
  // En un panell estret, els botons passen a una segona fila abans que el títol desaparegui.
  '#docsPanel header{display:flex;flex-wrap:wrap;gap:4px;align-items:center;min-height:48px;box-sizing:border-box;padding:8px 8px 8px 10px;border-bottom:1px solid var(--line)}' +
  '#docsList{flex:1 1 9em;min-width:7em;height:32px;padding:0 6px;border:1px solid transparent;border-radius:6px;background:transparent;color:var(--ink);font-weight:600;font-size:var(--t3);line-height:1;font-family:inherit;text-overflow:ellipsis;cursor:pointer;transition:border-color .15s,background-color .15s}' +
  '#docsList option{background:var(--panel);color:var(--ink);font-weight:400}' +
  // La descàrrega és un botó amb el format escrit, que no s'encongeix fins a quedar-se en una icona.
  '#docsDownload{' + BTN + ';flex:none}#docsDownload::before{' + glyph(ICON.download, 15) + '}#docsDownload[hidden]{display:none}' +
  // «Fitxer»: el menú del document (obre un fitxer d'Office, duplica, canvia el nom, baixa, esborra).
  '#docsFile{' + BTN + ';flex:none;gap:4px;padding:0 8px 0 10px;border-color:transparent;background:transparent}#docsFile::after{' + glyph(ICON.chevron, 13) + ';opacity:.7}#docsFile[aria-expanded="true"]{background:var(--accent-soft-hi)}' +
  '#docsRename{flex:1 1 9em;min-width:7em;height:32px;box-sizing:border-box;padding:0 9px;border:1px solid var(--accent);border-radius:6px;background:var(--bg);color:var(--ink);font-weight:600;font-size:var(--t3);font-family:inherit}#docsRename[hidden]{display:none}' +
  '#docsFileMenu{position:absolute;z-index:6;top:48px;left:8px;width:min(290px,calc(100% - 16px));display:flex;flex-direction:column;box-sizing:border-box;padding:5px;border:1px solid var(--line-hi);border-radius:10px;background:var(--panel);box-shadow:0 12px 32px -10px rgba(0,0,0,.45)}#docsFileMenu[hidden]{display:none}' +
  '#docsFileMenu button{display:grid;grid-template-columns:18px minmax(0,1fr);align-items:center;column-gap:10px;width:100%;padding:7px 9px;border:0;border-radius:7px;background:transparent;color:var(--ink);cursor:pointer;font:inherit;font-size:var(--t2);text-align:left}#docsFileMenu button[hidden]{display:none}' +
  '#docsFileMenu button::before{content:"";width:16px;height:16px;background:currentColor;-webkit-mask:var(--icon) center/contain no-repeat;mask:var(--icon) center/contain no-repeat;color:var(--muted)}#docsFileMenu small{grid-column:2;color:var(--muted);font-size:var(--t1)}' +
  '#docsFileMenu hr{width:100%;margin:4px 0;border:0;border-top:1px solid var(--line)}#docsFileMenu hr[hidden]{display:none}' +
  '#docsFileMenu .file-open{--icon:' + mask(ICON.folder) + '}#docsFileMenu .file-dup{--icon:' + mask(ICON.copy) + '}#docsFileMenu .file-rename{--icon:' + mask(ICON.pencil) + '}#docsFileMenu .file-download{--icon:' + mask(ICON.download) + '}' +
  '#docsFileMenu .file-delete{--icon:' + mask(ICON.trash) + ';color:var(--red)}#docsFileMenu .file-delete::before{color:var(--red)}' +
  '@media(hover:hover){#docsFile:hover{background:var(--hover-alt)}#docsFileMenu button:hover{background:var(--hover-alt)}}#docsFileMenu button:focus-visible{outline:2px solid var(--accent);outline-offset:-2px}' +
  '#docsWindow,#docsClose{display:inline-grid;place-items:center;width:30px;height:30px;padding:0;border:0;border-radius:6px;background:transparent;color:var(--muted);cursor:pointer;font-size:0;transition:background-color .15s,color .15s}' +
  '#docsWindow::before{' + glyph(ICON.window) + '}#docsClose::before{' + glyph(ICON.close, 18) + '}#docsClose{margin-left:auto}' +
  '#docsBody{flex:1;overflow:auto;overscroll-behavior:contain;padding:16px 20px}' +
  // Selector de temes: un desplegable sota la capçalera amb una mostra de cada tema.
  '#docsPanel{position:relative}' +
  '#docsThemes{position:absolute;z-index:5;top:48px;right:8px;width:min(340px,calc(100% - 16px));max-height:min(70vh,560px);display:flex;flex-direction:column;box-sizing:border-box;border:1px solid var(--line-hi);border-radius:10px;background:var(--panel);box-shadow:0 12px 32px -10px rgba(0,0,0,.45);overflow:hidden}#docsThemes[hidden]{display:none}' +
  '#docsThemes h3{margin:0;padding:10px 12px 6px;font-size:var(--t2);font-weight:600;color:var(--muted)}#docsThemes .themes-list{flex:1;overflow:auto;padding:0 6px 6px}' +
  '#docsThemes .theme-row{display:grid;grid-template-columns:auto minmax(0,1fr) auto;align-items:center;gap:10px;padding:2px 6px 2px 0;border-radius:8px}#docsThemes .theme-row[aria-current="true"]{background:var(--accent-soft-hi)}' +
  '#docsThemes .theme-pick{display:grid;grid-template-columns:auto minmax(0,1fr);align-items:center;gap:10px;grid-column:1/3;min-width:0;padding:4px 6px;border:0;border-radius:8px;background:transparent;color:var(--ink);cursor:pointer;font:inherit;font-size:var(--t2);text-align:left}#docsThemes .theme-pick small{display:block;color:var(--muted);font-size:var(--t1);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}' +
  '#docsThemes .theme-swatch{display:grid;grid-template-columns:repeat(4,10px);grid-template-rows:14px 7px;width:40px;border-radius:4px;overflow:hidden;box-shadow:inset 0 0 0 1px var(--line)}#docsThemes .theme-swatch i:first-child{grid-column:1/-1}' +
  '#docsThemes .theme-del{width:24px;height:24px;padding:0;border:0;border-radius:6px;background:transparent;color:var(--muted);cursor:pointer;font-size:0}#docsThemes .theme-del::before{' + glyph(ICON.close, 14) + '}' +
  '#docsThemes footer{display:flex;flex-wrap:wrap;gap:6px;padding:8px 10px;border-top:1px solid var(--line)}#docsThemes footer button{' + BTN + ';height:28px;padding:0 9px}#docsThemes footer .theme-import::before{' + glyph(ICON.upload, 14) + '}#docsThemes footer .theme-thmx::before{' + glyph(ICON.download, 14) + '}' +
  '@media(hover:hover){#docsThemes .theme-row:hover{background:var(--hover-alt)}#docsThemes .theme-del:hover{background:var(--hover);color:var(--ink)}#docsThemes footer button:hover{background:var(--surface-hi)}}' +
  '@media(hover:hover){#docsList:hover{border-color:var(--line-hi);background:var(--hover)}#docsDownload:hover{background:var(--surface-hi)}#docsWindow:hover,#docsClose:hover{background:var(--hover-alt);color:var(--ink)}}' +
  // Editor de text (doc-view.js): la barra d'eines queda a dalt en fer scroll,
  // en grups d'icones separats per una línia, i l'estil en desplegables compactes.
  '#docsBody .doc-toolbar{position:sticky;top:0;z-index:2;display:flex;flex-wrap:wrap;align-items:center;gap:4px 0;margin:0 -16px 24px;padding:6px 10px;border-bottom:1px solid var(--line);background:var(--panel);box-shadow:0 8px 16px -14px var(--ombra)}' +
  // A la finestra pròpia, més ampla que la pàgina, la barra va centrada sobre la pàgina.
  '@container (min-width:720px){#docsBody .doc-toolbar{justify-content:center}}' +
  '#docsBody .doc-tools,#docsBody .doc-style{display:flex;flex-wrap:wrap;align-items:center;gap:1px;padding:0 5px;border-left:1px solid var(--line)}#docsBody .doc-tools:first-child{padding-left:0;border-left:0}' +
  '#docsBody .doc-toolbar button{display:inline-grid;place-items:center;width:28px;height:28px;padding:0;border:0;border-radius:6px;background:transparent;color:var(--muted);cursor:pointer;font-weight:600;font-size:var(--t2);line-height:1;font-family:inherit;transition:background-color .15s,color .15s}' +
  '#docsBody .doc-icon{width:18px;height:18px}#docsBody .doc-toolbar button[aria-pressed="true"]{background:var(--accent-soft-hi);color:var(--ink)}#docsBody .doc-toolbar button:disabled{opacity:.35;cursor:default}' +
  '#docsBody .doc-pick{position:relative;display:inline-flex;align-items:center;height:28px;border-radius:6px;color:var(--muted);transition:background-color .15s,color .15s}' +
  '#docsBody .doc-pick select{appearance:none;-webkit-appearance:none;height:28px;max-width:11em;padding:0 20px 0 7px;border:0;border-radius:6px;background:transparent;color:var(--ink);font-weight:500;font-size:var(--t2);line-height:1;font-family:inherit;text-overflow:ellipsis;cursor:pointer}' +
  '#docsBody .doc-pick select option{background:var(--panel);color:var(--ink)}' +
  '#docsBody .doc-chevron{position:absolute;right:4px;width:12px;height:12px;pointer-events:none}' +
  // Color, ressaltat i alineació: la icona, i el desplegable transparent al damunt.
  '#docsBody .doc-pick-icon{width:42px;padding-left:6px;box-sizing:border-box}#docsBody .doc-pick-icon select{position:absolute;inset:0;width:100%;max-width:none;padding:0;color:transparent}' +
  '#docsBody .doc-pick-color::after,#docsBody .doc-pick-bg::after{content:"";position:absolute;left:7px;bottom:3px;width:16px;height:3px;border-radius:1px;background:var(--swatch,currentColor);box-shadow:inset 0 0 0 1px var(--line-hi);pointer-events:none}' +
  '#docsBody .doc-pick-color .doc-icon,#docsBody .doc-pick-bg .doc-icon{width:16px;height:16px;margin-top:-4px}#docsBody .doc-pick-align .doc-icon{width:16px;height:16px}' +
  '#docsBody .doc-pick:focus-within{outline:2px solid var(--accent);outline-offset:-2px}#docsBody .doc-pick select:focus-visible{outline:none}' +
  '#docsBody .doc-ask{flex-basis:100%;box-sizing:border-box;display:flex;flex-wrap:wrap;align-items:center;gap:6px 8px;padding:6px 4px 2px;font-size:var(--t2);color:var(--muted)}#docsBody .doc-ask input{flex:1 1 8em;min-width:0;width:0;padding:5px 8px;border:1px solid var(--line-hi);border-radius:6px;background:var(--bg);color:var(--ink);font:var(--t2) system-ui,sans-serif}#docsBody .doc-toolbar .doc-ask button{width:auto;padding:0 10px;border:1px solid var(--line-hi);color:var(--ink)}#docsBody .doc-toolbar .doc-ask button[type=submit]{background:var(--accent);border-color:var(--accent);color:var(--on-accent,#fff)}' +
  '@media(hover:hover){#docsBody .doc-toolbar button:not(:disabled):hover,#docsBody .doc-pick:hover{background:var(--hover-alt);color:var(--ink)}}' +
  '#docsBody .ProseMirror{outline:none;min-height:50vh;white-space:pre-wrap}#docsBody .doc-empty::before{content:attr(data-placeholder);position:absolute;color:var(--muted);pointer-events:none}' +
  // Taules i imatges (081) a la pàgina: la primera fila és la capçalera, com la del Word exportat.
  '#docsBody .ProseMirror table{border-collapse:collapse;margin:8px 0}#docsBody .ProseMirror td{border:1px solid var(--line-hi);padding:4px 8px;min-width:48px;vertical-align:top}' +
  '#docsBody .ProseMirror tr:first-child td{font-weight:600;background:var(--surface)}#docsBody .doc-editor tr:first-child td{font-weight:700;background:var(--doc-primary);color:#fff}#docsBody .ProseMirror img{max-width:100%}' +
  // Inici de Gregal Docs (doc-home.js): crear a dalt, i els documents en llista amb la icona del tipus.
  '.docs-home{display:flex;flex-direction:column;gap:6px;max-width:720px;margin:0 auto}.docs-home h2{margin:2px 0 10px;font-size:var(--t5);font-weight:650;letter-spacing:-.01em}' +
  '.docs-home h3{margin:18px 0 4px;font-size:var(--t2);font-weight:600;color:var(--muted)}' +
  '.docs-kind-doc{--kind:var(--accent);--kind-icon:' + mask(ICON.doc) + '}.docs-kind-deck{--kind:var(--amber);--kind-icon:' + mask(ICON.deck) + '}.docs-kind-sheet{--kind:var(--green);--kind-icon:' + mask(ICON.sheet) + '}' +
  '.docs-home-new{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px}' +
  '.docs-home-new input{grid-column:1/-1;height:38px;box-sizing:border-box;padding:0 12px;border:1px solid var(--line-hi);border-radius:8px;background:var(--bg);color:var(--ink);font:inherit}' +
  '.docs-home-new button{position:relative;display:flex;flex-direction:column;align-items:flex-start;gap:10px;min-width:0;padding:12px;border:1px solid var(--line);border-radius:10px;background:var(--surface);color:var(--ink);cursor:pointer;font-weight:600;font-size:var(--t2);line-height:1.3;font-family:inherit;text-align:left;transition:border-color .15s,background-color .15s}' +
  '.docs-home-new button::before{content:"";width:32px;height:32px;border-radius:8px;background:color-mix(in srgb,var(--kind) 16%,transparent)}' +
  '.docs-home-new button::after{content:"";position:absolute;left:20px;top:20px;width:18px;height:18px;background:var(--kind);-webkit-mask:var(--kind-icon) center/contain no-repeat;mask:var(--kind-icon) center/contain no-repeat}' +
  '.docs-home-item{display:grid;grid-template-columns:auto minmax(0,1fr);column-gap:12px;align-items:center;width:100%;padding:8px 10px;border:0;border-radius:8px;background:transparent;color:var(--ink);text-align:left;cursor:pointer;font:inherit;transition:background-color .15s}' +
  '.docs-kind{grid-row:1/3;display:grid;place-items:center;width:34px;height:34px;border-radius:8px;background:color-mix(in srgb,var(--kind) 16%,transparent);color:var(--kind)}' +
  '.docs-kind::before{content:"";width:18px;height:18px;background:currentColor;-webkit-mask:var(--kind-icon) center/contain no-repeat;mask:var(--kind-icon) center/contain no-repeat}' +
  '.docs-home-title{font-weight:550;overflow-wrap:anywhere}.docs-home-meta{font-size:var(--t2);color:var(--muted)}' +
  '.docs-home-empty{margin:4px 0;padding:18px;border:1px dashed var(--line-hi);border-radius:10px;font-size:var(--t2);color:var(--muted);text-align:center}' +
  '@media(hover:hover){.docs-home-item:hover{background:var(--hover-alt)}.docs-home-new button:hover{border-color:var(--kind);background:var(--surface-hi)}}' +
  // L'avís d'un conflicte amb l'agent (els tres editors).
  '#docsBody .doc-conflict{margin:8px 0;padding:10px 12px;border:1px solid var(--line);border-left:3px solid var(--amber);border-radius:8px;background:var(--amber-soft);color:var(--ink)}#docsBody .doc-conflict p:first-child{margin-top:0;font-weight:600}' +
  '#docsBody .doc-conflict button{' + BTN + ';margin:0 6px 0 0}' +
  // Un document de text és una pàgina A4 blanca en tots dos temes, com a
  // Word, amb els valors del docx que n'exporta (/api/docs/theme, en punts
  // sense unitat). --u és un punt, o menys quan el panell és més estret que
  // la pàgina: tota la pàgina s'encongeix igual.
  '#docsBody.doc-paper{container-type:inline-size;background:color-mix(in srgb,var(--ink) 10%,var(--panel));padding:0 16px 32px}' +
  '#docsBody .doc-editor{--u:min(1pt,100cqw / var(--doc-page-w));box-sizing:border-box;width:calc(var(--doc-page-w) * var(--u));min-height:calc(var(--doc-page-w) * 1.414 * var(--u));margin:0 auto;' +
  'padding:calc(var(--doc-margin-top) * var(--u)) calc(var(--doc-margin-side) * var(--u));border-radius:2px;background:#fff;color:var(--doc-text);box-shadow:0 0 0 1px rgba(0,0,0,.05),0 1px 3px rgba(0,0,0,.12),0 14px 32px -14px rgba(0,0,0,.4);' +
  'font-family:var(--doc-body-font),sans-serif;font-size:calc(var(--doc-body-size) * var(--u));line-height:1.15;overflow-wrap:break-word}' +
  // En un tema fosc la pàgina és fosca, que a les fosques el blanc enlluerna:
  // els colors del docx (text i títols foscos) passen als del tema. Els temes
  // clars són aquests cinc; la resta (dark, calma, opencode, grok) són foscos.
  ':root:not([data-theme="light"]) #docsBody .doc-editor{background:var(--surface);' +
  '--doc-text:var(--text);--doc-muted:var(--muted);--doc-h1-color:var(--ink);--doc-h2-color:var(--ink);--doc-h3-color:var(--ink);--doc-light:var(--surface-hi);--doc-table-border:var(--line-hi);--doc-accent:var(--accent-hi);' +
  'box-shadow:0 0 0 1px var(--line),0 14px 32px -14px rgba(0,0,0,.6)}' +
  // Els colors del xat (.body strong, li…) no hi entren: tot surt del tema.
  '#docsBody .doc-editor *{color:inherit}#docsBody .doc-editor li>ul,#docsBody .doc-editor li>ol{margin-bottom:0}' +
  '#docsBody .doc-editor ::selection{background:color-mix(in srgb,var(--doc-accent) 28%,transparent)}' +
  '#docsBody .doc-editor h1{margin:1.2em 0 .4em;font-family:var(--doc-heading-font),sans-serif;font-size:calc(var(--doc-h1-size) * var(--u));color:var(--doc-h1-color);line-height:1.15}' +
  '#docsBody .doc-editor h2{margin:1.1em 0 .35em;font-family:var(--doc-heading-font),sans-serif;font-size:calc(var(--doc-h2-size) * var(--u));color:var(--doc-h2-color);line-height:1.15}' +
  '#docsBody .doc-editor h3{margin:1em 0 .3em;font-family:var(--doc-heading-font),sans-serif;font-size:calc(var(--doc-h3-size) * var(--u));color:var(--doc-h3-color);line-height:1.15}' +
  '#docsBody .doc-editor p{margin:0 0 calc(var(--doc-space-after) * var(--u))}' +
  '#docsBody .doc-editor ul,#docsBody .doc-editor ol{margin:0 0 calc(var(--doc-space-after) * var(--u));padding-left:calc(36 * var(--u))}' +
  '#docsBody .doc-editor blockquote{margin:calc(6 * var(--u)) calc(28 * var(--u)) calc(10 * var(--u));padding:0 0 0 calc(12 * var(--u));border-left:calc(2.25 * var(--u)) solid var(--doc-accent);color:var(--doc-muted);font-style:italic}' +
  '#docsBody .doc-editor .codeblock{margin:0 0 calc(var(--doc-space-after) * var(--u));border:0;border-radius:0;background:none}#docsBody .doc-editor .codehead{display:none}' +
  '#docsBody .doc-editor pre{margin:0;padding:calc(4 * var(--u)) calc(8.5 * var(--u));border:0;border-radius:0;background:var(--doc-light);color:var(--doc-text);font-family:var(--doc-code-font),monospace;font-size:calc(var(--doc-code-size) * var(--u));white-space:pre-wrap}' +
  '#docsBody .doc-editor code{padding:0;border:0;background:var(--doc-light);color:inherit;font-family:var(--doc-code-font),monospace;font-size:.9em}#docsBody .doc-editor pre code{font-size:inherit;background:none}' +
  '#docsBody .doc-editor a{color:var(--doc-accent);text-decoration:underline}#docsBody .doc-editor img{max-width:100%;height:auto}' +
  '#docsBody .doc-editor hr{border:0;border-top:calc(.75 * var(--u)) solid var(--doc-muted);margin:calc(12 * var(--u)) 0}' +
  '#docsBody .doc-editor .md-table-scroll{overflow-x:auto;margin:0 0 calc(var(--doc-space-after) * var(--u))}#docsBody .doc-editor table{border-collapse:collapse;width:100%;margin:0;font-size:inherit}' +
  '#docsBody .doc-editor td{padding:calc(2.85 * var(--u)) calc(5.4 * var(--u));border:calc(.5 * var(--u)) solid var(--doc-table-border);background:transparent;color:var(--doc-text);text-align:left}' +
  '#docsBody .doc-editor th{padding:calc(2.85 * var(--u)) calc(5.4 * var(--u));border:calc(.5 * var(--u)) solid var(--doc-table-border);background:var(--doc-primary);color:#fff;font-weight:700;text-align:left}' +
  '#docsBody .doc-editor tbody tr:nth-child(even) td{background:var(--doc-light)}' +
  '#docsBody .doc-editor .doc-empty{color:var(--doc-muted)}#docsBody .doc-editor .doc-conflict{color:inherit;border-left-color:var(--doc-accent)}' +
  // Diapositives (deck-view.js) amb els colors del tema per defecte del pptx
  // (ooxml «default»): una diapositiva és blanca en tots dos temes, com a
  // PowerPoint, amb el seu número al marge com les miniatures.
  '#docsBody .deck-slides{counter-reset:slide}' +
  '#docsBody .deck-slide{position:relative;margin:0 0 16px;padding-left:24px;container-type:inline-size;cursor:pointer;counter-increment:slide}' +
  '#docsBody .deck-slide::before{content:counter(slide);position:absolute;left:0;top:1px;width:16px;text-align:right;font-size:var(--t1);font-weight:600;font-variant-numeric:tabular-nums;color:var(--faint)}' +
  '#docsBody .slide{position:relative;aspect-ratio:16/9;box-sizing:border-box;overflow:hidden;padding:6cqw 7cqw;border-radius:6px;box-shadow:0 0 0 1px rgba(0,0,0,.06),0 1px 3px rgba(0,0,0,.14),0 10px 24px -12px rgba(0,0,0,.4);background:#fff;color:var(--deck-text,#222);font:3cqw/1.35 var(--deck-body-font,Calibri),system-ui,sans-serif;transition:box-shadow .15s}' +
  '@media(hover:hover){#docsBody .deck-slide:hover .slide{box-shadow:0 0 0 2px var(--accent),0 1px 3px rgba(0,0,0,.14),0 10px 24px -12px rgba(0,0,0,.4)}#docsBody .deck-slide:hover::before{color:var(--ink)}}' +
  '#docsBody .slide h2{margin:0 0 3cqw;color:var(--deck-dark,#1F2A44);font-family:var(--deck-heading-font,Calibri),system-ui,sans-serif;font-size:5.5cqw;line-height:1.15}#docsBody .slide h2::after{content:"";display:block;width:6cqw;height:.4cqw;margin-top:1.2cqw;background:var(--deck-rule,transparent)}#docsBody .slide h3{margin:0 0 1cqw;font-size:3.4cqw;color:var(--deck-primary,#1F4E79)}' +
  '#docsBody .slide p,#docsBody .slide ul{margin:0 0 1.5cqw}#docsBody .slide ul{padding-left:1.2em}#docsBody .slide-cols{display:flex;gap:5cqw}#docsBody .slide-cols>div{flex:1;min-width:0}#docsBody .slide-image .slide-cols>div{flex:42}#docsBody .slide-image .slide-cols>div:first-child{flex:58}#docsBody .slide img{max-width:100%;max-height:30cqw}' +
  '#docsBody .slide-title,#docsBody .slide-closing,#docsBody .slide-section{display:flex;flex-direction:column;justify-content:center;background:var(--deck-dark,#1F2A44);color:var(--deck-sub,#EAF1F8)}#docsBody .slide-section{background:var(--deck-dark,#1F2A44)}' +
  '#docsBody .slide-title h2,#docsBody .slide-closing h2,#docsBody .slide-section h2{border:0;color:#fff;font-size:7cqw}' +
  '#docsBody .slide-number{font-size:14cqw;font-weight:700;color:var(--deck-accent,#2E86AB);font-family:var(--deck-heading-font,Calibri),system-ui,sans-serif;line-height:1.1}#docsBody .slide-chart{color:var(--deck-muted,#6B7280);font-style:italic}' +
  // Les caixes que la persona ha mogut o redimensionat (deck-view.js), les taules i el formulari d'imatge.
  // La nansa de redimensionar és ::before: el ::after del títol és el filet del tema.
  '#docsBody .slide [data-box]{position:relative}#docsBody .slide .slide-box{position:absolute;margin:0;box-sizing:border-box;overflow:hidden}#docsBody .slide .slide-box img{width:100%;height:100%;max-height:none;object-fit:contain}#docsBody .slide .slide-pic img{display:block;margin:0 auto}#docsBody .slide table{border-collapse:collapse;font-size:2.2cqw}#docsBody .slide th{background:var(--deck-primary,#1F4E79);color:#fff;text-align:left}#docsBody .slide th,#docsBody .slide td{padding:.5cqw 1cqw;border-bottom:1px solid #D0D0D0}#docsBody .slide .slide-moving{outline:1px solid var(--accent);opacity:.85;z-index:1}@media(hover:hover){#docsBody .deck-slide:hover .slide [data-box]:hover{outline:1px dashed var(--accent);outline-offset:2px}#docsBody .deck-slide:hover .slide [data-box]:hover::before{content:"";position:absolute;right:-5px;bottom:-5px;width:7px;height:7px;border:1px solid var(--accent);background:#fff;pointer-events:none}}#docsBody .deck-slide:focus-visible{outline:2px solid var(--accent);outline-offset:3px;border-radius:6px}#docsBody .deck-image-field{display:flex;gap:6px}#docsBody .deck-image-field input{flex:1}#docsBody .deck-image-field button{flex:none}' +
  // Gràfics (SVG com el pptx), formes, fons i els layouts dibuixats (hero,
  // quote, steps, cards): mides en cqw, 1 punt del pptx = 100/960 cqw.
  '#docsBody .slide:has(.slide-chart){display:flex;flex-direction:column}#docsBody .slide>.slide-chart:not(.slide-box),#docsBody .slide-cols:has(>.slide-chart){flex:1;min-height:0}#docsBody .slide-chart{display:flex;min-height:0}#docsBody .slide-chart-svg{width:100%;height:100%;overflow:visible}#docsBody .slide-chart-svg text{font-family:var(--deck-body-font,Calibri),system-ui,sans-serif}' +
  '#docsBody .slide .slide-shape{overflow:visible}#docsBody .slide-shape-svg{position:absolute;inset:0;width:100%;height:100%;overflow:visible}#docsBody .slide-shape-text{position:absolute;inset:0;display:flex;flex-direction:column;justify-content:center;padding:.375cqw .75cqw;overflow:hidden;text-align:center;font-size:1.875cqw;line-height:1.2}#docsBody .slide-shape-text p{margin:0}#docsBody .slide-shape-line .slide-shape-svg{min-width:1px;min-height:1px}#docsBody .slide-shape-line::before{content:"";position:absolute;inset:-6px}' +
  '#docsBody .slide-bg-image{background-size:cover;background-position:center}' +
  '#docsBody .slide-hero{background:var(--deck-dark,#1F2A44);color:#fff}#docsBody .slide .slide-cover img{width:100%;height:100%;max-height:none;object-fit:cover}#docsBody .slide-scrim{position:absolute;inset:0;background:linear-gradient(rgba(0,0,0,0) 30%,rgba(0,0,0,.7));pointer-events:none}#docsBody .slide-hero h2{margin:0;padding:0;border:0;color:#fff;font-size:5cqw;line-height:1.1}#docsBody .slide-hero p{color:#F2F2F2;font-size:2.083cqw}#docsBody .slide-anchor-b{display:flex;flex-direction:column;justify-content:flex-end}#docsBody .slide h2.slide-drawn-title{margin:0;padding:0;border:0;font-size:3.75cqw;line-height:.95}' +
  '#docsBody .slide-quote{background:var(--deck-light,#EAF1F8)}#docsBody .slide-quote-title{font-weight:700;font-size:2.083cqw;color:var(--deck-primary,#1F4E79)}#docsBody .slide-quote-text{display:flex;flex-direction:column;justify-content:center;text-align:center;font-style:italic;font-size:3.333cqw;line-height:1.2;color:var(--deck-dark,#1F2A44)}#docsBody .slide-quote-text p,#docsBody .slide-quote-text ul{margin:0}#docsBody .slide-quote-mark{font-style:normal;font-weight:700;font-size:10cqw;line-height:.6;color:var(--deck-accent,#2E86AB)}#docsBody .slide-quote-by{text-align:center;font-size:1.875cqw;color:var(--deck-muted,#6B7280)}' +
  '#docsBody .slide-stepbar{display:flex;gap:2cqw;align-items:flex-start}#docsBody .slide-step{flex:1;min-width:0;display:flex;flex-direction:column;align-items:center;text-align:center;line-height:1.2}#docsBody .slide-step-dot{position:relative;z-index:1;display:flex;flex:none;align-items:center;justify-content:center;width:var(--d);height:var(--d);margin-bottom:2.5cqw;border-radius:50%;background:var(--deck-accent,#2E86AB);color:#fff;font-weight:700;font-size:2.083cqw}#docsBody .slide-step b{font-size:2.083cqw;color:var(--deck-dark,#1F2A44)}#docsBody .slide-step span:not(.slide-step-dot){margin-top:.6cqw;font-size:1.5625cqw;color:var(--deck-text,#222)}#docsBody .slide-steps-line{position:absolute;height:.156cqw;background:var(--deck-muted,#6B7280)}' +
  '#docsBody .slide-cardgrid{display:grid;gap:2cqw}#docsBody .slide-card{display:flex;flex-direction:column;gap:.6cqw;min-width:0;min-height:0;overflow:hidden;box-sizing:border-box;padding:1.5cqw;border-radius:var(--r);background:var(--deck-light,#EAF1F8);line-height:1.2}#docsBody .slide-card b{font-size:2.083cqw;color:var(--deck-primary,#1F4E79)}#docsBody .slide-card span{font-size:1.5625cqw;color:var(--deck-text,#222)}' +
  // El fons i les formes al formulari.
  '#docsBody .deck-extra{display:flex;flex-direction:column;gap:8px;min-width:0;margin:0;padding:10px 12px;border:1px solid var(--line);border-radius:8px}#docsBody .deck-extra legend{padding:0 4px;font-size:var(--t1);font-weight:600;letter-spacing:.06em;text-transform:uppercase;color:var(--faint)}' +
  '#docsBody .deck-color{display:flex;gap:6px;align-items:center}#docsBody .deck-form .deck-color input[type=color]{flex:none;width:40px;height:32px;padding:2px}#docsBody .deck-shape,#docsBody .deck-shape-add{display:flex;gap:6px;flex-wrap:wrap;align-items:center}#docsBody .deck-shapes{display:flex;flex-direction:column;gap:6px}#docsBody .deck-form .deck-shape select{width:auto}#docsBody .deck-form .deck-shape>input{flex:1;width:auto;min-width:120px}#docsBody .deck-form .deck-shape-front{flex-direction:row;align-items:center;gap:4px}#docsBody .deck-form .deck-shape-front input{width:auto}' +
  '#docsBody .deck-form{display:flex;flex-direction:column;gap:10px;padding:14px;border:1px solid var(--line-hi);border-radius:10px;background:var(--surface);cursor:auto}#docsBody .deck-form h3{margin:0;font-size:var(--t1);font-weight:600;letter-spacing:.06em;text-transform:uppercase;color:var(--faint)}' +
  '#docsBody .deck-form label{display:flex;flex-direction:column;gap:4px;font-size:var(--t2);font-weight:500;color:var(--muted)}#docsBody .deck-form input,#docsBody .deck-form select,#docsBody .deck-form textarea{box-sizing:border-box;width:100%;padding:7px 9px;border:1px solid var(--line-hi);border-radius:6px;background:var(--bg);color:var(--ink);font:var(--t2)/1.5 system-ui,sans-serif}' +
  '#docsBody .deck-form-buttons,#docsBody .deck-add{display:flex;gap:6px;flex-wrap:wrap}#docsBody .deck-empty{margin:0 0 16px;padding:28px 18px;border:1px dashed var(--line-hi);border-radius:10px;color:var(--muted);text-align:center}' +
  '#docsBody .deck-form button,#docsBody .deck-add button,#docsBody .deck-add select{' + BTN + '}' +
  '#docsBody .deck-form-buttons button:first-child,#docsBody .deck-add button{' + PRIMARY + '}#docsBody .deck-form-buttons button:last-child{margin-left:auto;color:var(--red)}' +
  '#docsBody .deck-add{align-items:center;justify-content:center;margin-left:24px;padding:12px;border:1px dashed var(--line-hi);border-radius:10px}#docsBody .deck-add button::before{' + glyph(ICON.plus, 14) + '}#docsBody .deck-add .deck-add-image{' + BTN + '}#docsBody .deck-add .deck-add-image::before{' + glyph(ICON.image, 14) + '}' +
  // Fulls de càlcul (sheet-view.js): les files fan 24px, com ROW_H.
  '#docsBody .sheet-tabs{display:flex;gap:2px;flex-wrap:wrap;align-items:flex-end;margin-bottom:10px;border-bottom:1px solid var(--line)}' +
  '#docsBody .sheet-tabs button{display:inline-flex;align-items:center;gap:5px;margin-bottom:-1px;padding:7px 12px;border:0;border-bottom:2px solid transparent;border-radius:6px 6px 0 0;background:transparent;color:var(--muted);cursor:pointer;font-weight:500;font-size:var(--t2);line-height:1.2;font-family:inherit;transition:background-color .15s,color .15s}' +
  '#docsBody .sheet-tabs .on{border-bottom-color:var(--accent);color:var(--ink);font-weight:600}#docsBody .sheet-tabs .sheet-add::before{' + glyph(ICON.plus, 13) + '}' +
  '@media(hover:hover){#docsBody .sheet-tabs button:hover{background:var(--hover-alt);color:var(--ink)}}' +
  '#docsBody .sheet-bar{position:relative;display:flex;gap:6px;align-items:center;margin-bottom:10px}' +
  '#docsBody .sheet-ref{display:grid;place-items:center;flex:none;width:60px;height:30px;box-sizing:border-box;border:1px solid var(--line-hi);border-radius:6px;background:var(--surface);font:600 var(--t2) ui-monospace,monospace;color:var(--ink)}' +
  '#docsBody .sheet-ref::after{content:"fx";position:absolute;left:78px;color:var(--faint);font:italic 600 var(--t2)/1 Georgia,serif;pointer-events:none}' +
  '#docsBody .sheet-formula{flex:1;min-width:0;height:30px;box-sizing:border-box;padding:0 9px 0 30px;border:1px solid var(--line-hi);border-radius:6px;background:var(--bg);color:var(--ink);font:var(--t2) ui-monospace,monospace}' +
  '#docsBody .sheet-grid{overflow:auto;overscroll-behavior:contain;scroll-padding:24px 0 0 40px;max-height:calc(100vh - 200px);border:1px solid var(--line-hi);border-radius:8px;background:var(--surface);outline:none}#docsBody .sheet-grid:focus-visible{outline:2px solid var(--accent);outline-offset:1px}' +
  '#docsBody .sheet-grid table{border-collapse:collapse;font-size:var(--t2);font-variant-numeric:tabular-nums}' +
  '#docsBody .sheet-grid th,#docsBody .sheet-grid td{height:24px;box-sizing:border-box;padding:0 6px;border:1px solid var(--line);white-space:nowrap}' +
  '#docsBody .sheet-grid td{min-width:72px;max-width:180px;overflow:hidden;text-overflow:ellipsis;cursor:cell;color:var(--ink)}#docsBody .sheet-grid td.num{text-align:right}' +
  '#docsBody .sheet-grid th{position:sticky;background:color-mix(in srgb,var(--ink) 5%,var(--surface));color:var(--muted);font-weight:500;font-size:var(--t1)}#docsBody .sheet-grid thead th{top:0;z-index:1;border-top:0}#docsBody .sheet-grid tbody th{left:0;min-width:40px;text-align:right;border-left:0}' +
  '#docsBody .sheet-grid thead th:first-child{left:0;z-index:2}#docsBody .sheet-grid tr:has(td.sel)>th{background:var(--accent-soft-hi);color:var(--ink)}' +
  '#docsBody .sheet-grid td.sel{outline:2px solid var(--accent,#2E86AB);outline-offset:-2px;background:var(--accent-soft)}' +
  '@media(max-width:1000px){#docsPanel{position:fixed;inset:92px 0 0 auto;width:min(100%,560px);z-index:30;box-shadow:-4px 0 16px #0003}}';
document.head.append(style);
// L'aspecte del mode studio és a part, perquè la finestra pròpia també el tingui.
const studioCss = document.createElement('link');
studioCss.rel = 'stylesheet';
studioCss.href = '/app/docs-studio.css';
document.head.append(studioCss);
const workspaceCSS = document.createElement('link');
workspaceCSS.rel = 'stylesheet';
workspaceCSS.href = '/app/docs-workspace.css';
document.head.append(workspaceCSS);
let libraryButton=null;
if(!standalone&&extras()){
  const libraryCSS=document.createElement('link');
  libraryCSS.rel='stylesheet';libraryCSS.href='/app/docs-library.css';
  document.head.append(libraryCSS);
  const title=tx('Biblioteca','Library');
  libraryButton=extras().button('folder',title,()=>showLibrary(),title);
  libraryButton.id='docsLibrary';libraryButton.hidden=true;
  // El botó es crea abans de saber l'idioma triat: es torna a etiquetar quan canvia.
  document.addEventListener('gregal:idioma',()=>{
    const now=tx('Biblioteca','Library');
    libraryButton.title=now;libraryButton.setAttribute('aria-label',now);
    const span=libraryButton.querySelector('span');if(span)span.textContent=now;
  });
  $('docsFile').after(libraryButton);
}
async function showLibrary(initial='all',startScope='mine'){
  const active=ctrl;
  if(!active||active.signal.aborted||state.id||!extras()||standalone)return;
  closeFileMenu();
  const st=G().state||{};
  const project=window.gregalProduct==='codi'&&G().viewActual?.()!=='vents'&&st.cwd?(st.project||st.cwd):'';
  try{
    const {openLibrary}=await import('./docs-library.js');
    if(ctrl!==active||active.signal.aborted)return;
    openLibrary({pane,t:tx,ui:extras(),open,home,api:G().api,signal:active.signal,project,initial,startScope});
  }catch(e){if(!active.signal.aborted)notice(String(e.message||e),true);}
}

const store = {
  get: k => { try { return localStorage.getItem(k); } catch (e) { return null; } },
  set: (k, v) => { try { if (v) localStorage.setItem(k, v); else localStorage.removeItem(k); } catch (e) { /* sense desar */ } },
};
function setStudio(on) {
  studio = !!(on || standalone);
  if (studio && !standalone && window.gregalSpaces && !spaceNav) {
    const {trigger, switcher} = window.gregalSpaces;
    spaceNav = switcher($('docsHome'));
    spaceNav.prepend(trigger());
    pane.querySelector('header').prepend(spaceNav);
    $('docsHome').title = tx('Gregal Docs · Tots els documents', 'Gregal Docs · All documents');
  }
  if (spaceNav) {
    (studio ? $('docsTheme') : $('docsKind')).before($('docsFile'));
  }
  pane.classList.toggle('studio', studio);
  document.body?.classList.toggle('docs-studio-on', studio);
  if (standalone) document.body?.classList.toggle('docs-standalone', true);
  $('docsAI').hidden = true;
}
function close() { return afterSave(() => { cleanup(); state.visible = false; pane.hidden = true; setStudio(false); }); }
// Només la × (la persona) ho avisa: el lateral d'un xat de vent (126) no el torna a obrir sol.
$('docsClose').onclick = () => afterSave(() => { close(); document.dispatchEvent(new CustomEvent('gregal:docsclosed')); });
$('docsList').onchange = e => open(e.target.value, state.scope);
$('docsHome').onclick = () => home();
$('docsExpand').onclick = () => { setStudio(true); if (state.id) mountAI(); };
// L'assistent obert o tancat es recorda; per defecte, obert.
// Només s'obre sol on hi cap al costat de la pàgina; en una pantalla
// estreta (el mòbil) taparia el document i s'obre amb el botó.
const aiWanted = () => store.get('gregal_docs_ai') !== '0' && !!window.matchMedia?.('(min-width: 1101px)').matches;
$('docsAIBtn').onclick = () => {
  const on = $('docsAI').hidden;
  store.set('gregal_docs_ai', on ? '1' : '0');
  if (on) mountAI()?.focus();
  else { $('docsAI').hidden = true; $('docsAIBtn').setAttribute('aria-pressed', 'false'); }
};
// L'exportació vol la clau, que un enllaç no porta: es baixa amb G().api.
// attach.js ho fa amb els enllaços del xat, però no és a la finestra pròpia.
$('docsDownload').onclick = e => {
  e.preventDefault();
  const href = $('docsDownload').href;
  return save(href, new URL(href, location.href).searchParams.get('name'));
};
function notice(message,bad=false){
  if(bad&&live?.ui){live.ui.error(message);return;}
  if(!extras()){if(bad)G().sys(message);return;}
  pane.querySelector('.gf-status')?.remove();
  const status=extras().element('div','gf-status',message);
  status.setAttribute('role',bad?'alert':'status');
  if(bad)status.classList.add('gf-fail');
  pane.append(status);
  setTimeout(()=>status.remove(),bad?9000:3400);
}

async function save(href, name) {
  const snapshot=live;
  if (live?.view.flush && !await flush()) return;
  if(snapshot!==live||!state.id)return;
  try {
    const native=window.gregalDesktop?.saveDocCopy;
    if(native&&live?.ui){
      const params=new URL(href,location.href).searchParams;
      const format=params.get('format'),sheet=params.get('sheet');
      const session=window.gregalSession||'default';
      const version=Math.max(live.revision||0,live.ui.version||0,live.view.version||0);
      const result=await native({name:state.title,format,version,session,id:state.id,scope:state.scope,...(sheet?{sheet}:{})});
      if(snapshot!==live||result?.canceled)return;
      if(!result?.ok)throw Error(saveError(result?.error,format,tx));
      notice(tx('Còpia desada','Copy saved')+' · '+format.toUpperCase());
      return;
    }
    const r = await G().api(href);
    if (!r.ok) throw new Error((await r.json().catch(()=>({}))).error || ('HTTP ' + r.status));
    const url = URL.createObjectURL(await r.blob());
    const a = document.createElement('a');
    a.href = url;
    a.download = name;
    a.click();
    setTimeout(() => URL.revokeObjectURL(url), 30000);
  } catch (err) {
    if(snapshot===live)notice(String(err.message || err),true);
  }
}

function saveAs() {
  if(!live?.ui||!state.id||!extras())return;
  closeFileMenu();closeThemes();
  const snapshot=live;
  chooseExport({pane,t:tx,ui:extras(),name:state.title,kind:state.kind,signal:ctrl.signal,pdf:!!live.ui.pdf,save:ext=>{
    if(snapshot!==live)return;
    if(ext==='pdf')return (live.ui.pdf||live.ui.print)();
    const name=state.title+'.'+ext;
    const sheet=live.view.sheetID;
    const param=sheet&&['csv','tsv'].includes(ext)?'&sheet='+encodeURIComponent(sheet):'';
    return save(withScope('/api/docs/'+encodeURIComponent(state.id)+'/export?format='+ext+'&name='+encodeURIComponent(name)+param,state.scope),name);
  }});
}
// Una finestra pròpia per al document (/app/doc/{id}), i el panell es tanca.
// A l'escriptori la crea el procés principal, una per document; al
// navegador, el nom de la finestra fa el mateix.
const withScope = (url, scope) => (scope ? url + (url.includes('?') ? '&' : '?') + 'scope=' + scope : url);

// ---- Temes: els de sèrie, les marques i els importats d'Office ----
// El tema es desa al document (PUT /api/docs/{id}/theme) i en surt la
// pàgina, les diapositives i l'exportació. Un .thmx, .dotx, .potx… s'importa
// com a tema per a tots els documents; d'un Word o un PowerPoint també se'n
// fa servir la plantilla en exportar.
const themes = { items: [], default: '' };

function closeThemes() {
  $('docsThemes').hidden = true;
  $('docsTheme').setAttribute('aria-expanded', 'false');
}

// themeChanged pinta el tema nou sense tornar a obrir el document.
async function themeChanged(name) {
  state.theme = name;
  if (!$('docsThemes').hidden) renderThemes();
  themeButton();
  if (state.kind === 'sheet') return;
  try {
    await paint($('docsBody'), state.scope, name);
  } catch (err) {
    G().sys(String(err.message || err));
  }
}

async function loadThemes(signal) {
  const r = await G().api('/api/doc-themes?lang=' + idioma(), { signal });
  if (!r.ok) throw new Error(await errorText(r));
  Object.assign(themes, await r.json());
  if (themes.custom?.name === state.theme) themes.items.unshift(themes.custom);
}

async function chooseTheme(name) {
  if (live?.view.dirty && !await flush()) return;
  const r = await G().api(withScope('/api/docs/' + encodeURIComponent(state.id) + '/theme', state.scope), {
    method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ theme: name }),
  });
  if (!r.ok) { G().sys((await r.json().catch(() => ({}))).error || r.statusText); return; }
  await themeChanged((await r.json()).theme || '');
}

function swatch(c) {
  const el = document.createElement('span');
  el.className = 'theme-swatch';
  el.setAttribute('aria-hidden', 'true');
  for (const k of ['primary', 'dark', 'accent', 'accent2', 'light']) {
    const i = document.createElement('i');
    i.style.background = c[k];
    el.append(i);
  }
  return el;
}

// El tema que es veu: el del document, o el per defecte si no en té (o si l'han esborrat).
const shownTheme = () => (themes.items.some(t => t.name === state.theme) ? state.theme : themes.default);

// themeButton posa al botó de la capçalera el nom i la mostra del tema que es veu.
function themeButton() {
  const b = $('docsTheme'), cur = themes.items.find(t => t.name === shownTheme());
  b.textContent = cur && cur.label !== 'Gregal' ? cur.label : tx('Tema', 'Theme');
  b.title = tx('Tema del document', 'Document theme') + (cur ? ' · ' + cur.label : '');
  b.setAttribute('aria-label', b.title);
  if (cur?.colors) { b.style.setProperty('--ds-sw1', cur.colors.primary); b.style.setProperty('--ds-sw2', cur.colors.accent2); }
}

function themeRow(t) {
  const current = shownTheme() === t.name;
  const row = document.createElement('div');
  row.className = 'theme-row';
  row.setAttribute('aria-current', String(current));
  const pick = document.createElement('button');
  pick.type = 'button';
  pick.className = 'theme-pick';
  const text = document.createElement('span');
  const name = document.createElement('span');
  name.textContent = t.label + (t.default ? ' · ' + tx('per defecte', 'default') : '');
  const meta = document.createElement('small');
  const fonts = t.heading_font === t.body_font ? t.heading_font : t.heading_font + ' / ' + t.body_font;
  const tpl = { docx: tx('plantilla de Word', 'Word template'), pptx: tx('plantilla de PowerPoint', 'PowerPoint template') }[t.template];
  meta.textContent = [fonts, t.source === 'brand' ? tx('marca', 'brand') : t.source === 'office' ? 'Office' : '', tpl].filter(Boolean).join(' · ');
  text.append(name, meta);
  pick.append(swatch(t.colors), text);
  pick.onclick = () => current ? closeThemes() : chooseTheme(t.default && !state.theme ? '' : t.name);
  row.append(pick);
  if (t.source === 'office') {
    const del = document.createElement('button');
    del.type = 'button';
    del.className = 'theme-del';
    del.textContent = del.title = tx('Esborra el tema importat', 'Remove the imported theme');
    del.onclick = async () => {
      if (!await (globalThis.gregalConfirm||confirm)(tx('Esborrar el tema «' + t.label + '»? Els documents que el fan servir tornaran al per defecte.', 'Remove the theme “' + t.label + '”? Documents using it go back to the default.'), { danger: true })) return;
      const r = await G().api('/api/doc-themes/' + encodeURIComponent(t.name), { method: 'DELETE' });
      if (!r.ok) { G().sys((await r.json().catch(() => ({}))).error || r.statusText); return; }
      await loadThemes();
      if (state.theme === t.name) await themeChanged('');
      renderThemes();
    };
    row.append(del);
  }
  return row;
}

function renderThemes() {
  const box = $('docsThemes');
  const groups = [
    ['builtin', tx('Temes', 'Themes')],
    ['brand', tx('Marques', 'Brands')],
    ['office', tx("Importats d'Office", 'Imported from Office')],
  ];
  const kids = [];
  for (const [src, title] of groups) {
    const items = themes.items.filter(t => t.source === src);
    if (!items.length) continue;
    const h = document.createElement('h3');
    h.textContent = title;
    kids.push(h, ...items.map(themeRow));
  }
  const list = document.createElement('div');
  list.className = 'themes-list';
  list.append(...kids);
  const foot = document.createElement('footer');
  const imp = document.createElement('button');
  imp.type = 'button';
  imp.className = 'theme-import';
  imp.textContent = tx("Importa d'Office…", 'Import from Office…');
  imp.title = tx('Un tema (.thmx) o una plantilla de Word, PowerPoint o Excel', 'A theme (.thmx) or a Word, PowerPoint or Excel template');
  imp.onclick = () => $('docsThemeFile').click();
  const thmx = document.createElement('button');
  thmx.type = 'button';
  thmx.className = 'theme-thmx';
  thmx.textContent = tx('Baixa per a Office', 'Download for Office');
  thmx.title = tx("El tema d'aquest document com a .thmx, per a Word, PowerPoint i Excel", "This document's theme as a .thmx, for Word, PowerPoint and Excel");
  thmx.onclick = () => {
    const cur = themes.items.find(t => t.name === shownTheme());
    save('/api/doc-themes/' + encodeURIComponent(shownTheme()) + '/thmx?lang=' + idioma(), (cur?.label || 'Gregal') + '.thmx');
  };
  foot.append(imp, thmx);
  box.replaceChildren(list, foot);
  box.setAttribute('aria-label', tx('Tema del document', 'Document theme'));
}

$('docsTheme').onclick = async () => {
  if (!$('docsThemes').hidden) { closeThemes(); return; }
  closeFileMenu();
  try {
    await loadThemes();
  } catch (err) {
    G().sys(String(err.message || err));
    return;
  }
  renderThemes();
  const b = $('docsTheme').getBoundingClientRect?.(), p = pane.getBoundingClientRect?.();
  if (b && p && b.width) Object.assign($('docsThemes').style, { top: Math.round(b.bottom - p.top + 6) + 'px', right: Math.max(8, Math.round(p.right - b.right)) + 'px' });
  $('docsThemes').hidden = false;
  $('docsTheme').setAttribute('aria-expanded', 'true');
  $('docsThemes').querySelector('[aria-current="true"] .theme-pick, .theme-pick')?.focus();
};
$('docsThemes').addEventListener('keydown', e => {
  if (e.key === 'Escape') { closeThemes(); $('docsTheme').focus(); }
});
document.addEventListener('pointerdown', e => {
  if (!$('docsThemes').hidden && !$('docsThemes').contains(e.target) && e.target !== $('docsTheme')) closeThemes();
  if (!$('docsFileMenu').hidden && !$('docsFileMenu').contains(e.target) && e.target !== $('docsFile')) closeFileMenu();
});
$('docsThemeFile').onchange = async e => {
  const file = e.target.files?.[0];
  e.target.value = '';
  if (!file) return;
  const r = await G().api('/api/doc-themes?lang=' + idioma() + '&filename=' + encodeURIComponent(file.name), { method: 'POST', body: file });
  const body = await r.json().catch(() => ({ error: r.statusText }));
  if (!r.ok) { G().sys(body.error || r.statusText); return; }
  await loadThemes();
  await chooseTheme(body.name);
  renderThemes();
};

// ---- «Fitxer»: obre un fitxer d'Office, duplica, canvia el nom, baixa, esborra ----
// A l'inici (cap document obert) només s'hi pot obrir un fitxer, que va a «Els
// meus documents»; amb un document obert, el nou va al mateix lloc que aquest.

function closeFileMenu() {
  $('docsFileMenu').hidden = true;
  $('docsFile').setAttribute('aria-expanded', 'false');
}

const failed = async r => G().sys((await r.json().catch(() => ({}))).error || r.statusText || ('HTTP ' + r.status));

function renderFileMenu() {
  const doc = !!state.id;
  const [format, label] = DOWNLOADS[state.kind] || DOWNLOADS.doc;
  const item = (cls, text, act, hint) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = cls;
    b.setAttribute('role', 'menuitem');
    b.textContent = text;
    if (cls.startsWith('extra-')) {
      const key = cls.slice(6);
      b.prepend(extras().icon(({pdf:'save',comments:'comment',proposals:'rename'})[key] || key));
    }
    if (hint) {
      const s = document.createElement('small');
      s.textContent = hint;
      b.append(s);
    }
    b.hidden = !doc && cls !== 'file-open';
    b.onclick = () => { closeFileMenu(); return act(); };
    return b;
  };
  const sep = () => { const h = document.createElement('hr'); h.hidden = !doc; return h; };
  const items = [
    item('file-open', tx('Obre un fitxer…', 'Open a file…'), () => $('docsImportFile').click(), 'Ctrl + O'),
    sep(),
    item('file-dup', tx('Fes-ne una còpia', 'Make a copy'), duplicate),
    item('file-rename', tx('Canvia el nom…', 'Rename…'), startRename),
    extras() ? item('file-download', tx('Desa una còpia…','Save a copy…'), saveAs, 'Ctrl + Shift + S') :
      item('file-download', label() + ' (.' + format + ')', () => $('docsDownload').onclick({ preventDefault() {} })),
    ...(extras() ? [
      ...(state.kind === 'doc' && live?.ui?.paper ? [item('extra-paper', tx('Configuració de pàgina…', 'Page setup…'), live.ui.paper)] : []),
      ...(live?.ui?.pdf ? [item('extra-pdf',tx('Desa en PDF…','Save as PDF…'),live.ui.pdf)] : []),
      item('extra-print', live?.ui?.pdf ? tx('Imprimeix…','Print…') : tx('Imprimeix o desa en PDF…', 'Print or save as PDF…'), () => live?.ui?.print()),
      item('extra-history', tx('Historial de versions…', 'Version history…'), () => live?.ui?.history()),
      item('extra-comments', tx('Comentaris…', 'Comments…'), () => live?.ui?.comments()),
      ...(live?.ui?.suggestions ? [item('extra-proposals',tx('Proposa un canvi…','Suggest a change…'),live.ui.suggestions,'Ctrl + Alt + J')] : []),
    ] : []),
    sep(),
    item('file-delete', tx('Mou a la paperera…', 'Move to trash…'), remove),
  ];
  $('docsFileMenu').replaceChildren(...items);
  $('docsFileMenu').setAttribute('aria-label', tx('Fitxer', 'File'));
  return items;
}

$('docsFile').onclick = () => {
  if (!$('docsFileMenu').hidden) { closeFileMenu(); return; }
  closeThemes();
  const items = renderFileMenu();
  // Just sota la capçalera, que en un panell estret fa dues files.
  $('docsFileMenu').style.top = (pane.querySelector('header')?.offsetHeight || 48) + 'px';
  $('docsFileMenu').hidden = false;
  const menu = $('docsFileMenu');
  menu.style.left = Math.max(8, Math.min($('docsFile').offsetLeft, pane.clientWidth - menu.offsetWidth - 8)) + 'px';
  $('docsFile').setAttribute('aria-expanded', 'true');
  items[0].focus?.();
};
// Fletxes amunt i avall entre les opcions; Esc tanca i torna al botó.
$('docsFileMenu').addEventListener('keydown', e => {
  if (e.key === 'Escape') { closeFileMenu(); $('docsFile').focus(); return; }
  if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
  e.preventDefault();
  const items = [...$('docsFileMenu').querySelectorAll('button:not([hidden])')];
  const i = items.indexOf(document.activeElement);
  items[(i + (e.key === 'ArrowDown' ? 1 : items.length - 1)) % items.length]?.focus();
});

window.addEventListener?.('keydown',e=>{
  if(pane.hidden||e.defaultPrevented||e.isComposing||e.altKey||e.shiftKey||!(e.ctrlKey||e.metaKey)||e.key.toLowerCase()!=='o')return;
  if(window.GregalAndroid||(!studio&&!pane.contains(e.target))||document.querySelector('dialog[open]'))return;
  e.preventDefault();e.stopPropagation();
  closeFileMenu();closeThemes();
  if(!e.repeat)$('docsImportFile').click();
},{capture:true});

$('docsImportFile').onchange = e => {
  const files=Array.from(e.target.files||[]);
  e.target.value='';
  return importFiles(files);
};

let importing=null;
async function importFiles(files,drop=false){
  if(!files.length||!ctrl||ctrl.signal.aborted||importing===ctrl)return;
  if(files.length>20){notice(tx('Importa fins a 20 fitxers alhora.','Import up to 20 files at once.'),true);return;}
  const scope=state.id?state.scope:'mine',my=ctrl;
  const upload=async file=>{
    const why=importIssue(file,tx);
    if(why)throw Error(why);
    const r=await G().api(withScope('/api/docs/import?filename='+encodeURIComponent(file.name),scope), {method:'POST',body:file,signal:my.signal});
    if(!r.ok)throw Error((await r.json().catch(()=>({}))).error||r.statusText||`HTTP ${r.status}`);
    return (await r.json()).id;
  };
  const finish=ids=>{
    if(my!==ctrl||my.signal.aborted||!ids.length)return;
    if(ids.length===1)return open(ids[0],scope);
    if(state.id)return list();
    return home().then(()=>notice(tx(`S’han importat ${ids.length} fitxers`,`${ids.length} files imported`)));
  };
  if(live?.view.dirty&&!await flush())return;
  if(ctrl!==my||my.signal.aborted)return;
  if(extras()&&(files.length>1||drop))return confirmImport({pane,t:tx,files,ui:extras(),signal:my.signal,scope,upload,finish});
  importing=my;
  try{
    notice(tx('Important…','Importing…'));
    return finish([await upload(files[0])]);
  }catch(e){if(my===ctrl&&!my.signal.aborted)notice(String(e.message||e),true);}
  finally{if(importing===my)importing=null;}
}

async function duplicate() {
  if (live?.view.dirty && !await flush()) return;
  const { id, scope } = state;
  const r = await G().api(withScope('/api/docs/' + encodeURIComponent(id) + '/duplicate', scope), {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ title: tx(/^h?[aeiouàèéíòóú]/i.test(state.title) ? "Còpia d'" : 'Còpia de ', 'Copy of ') + state.title }),
  });
  if (!r.ok) { await failed(r); return; }
  open((await r.json()).id, scope);
}

// El nom es canvia al lloc del títol: Retorn (o sortir del camp) el desa, Esc el deixa com era.
function startRename() {
  const input = $('docsRename');
  input.value = state.title;
  input.setAttribute('aria-label', tx('Nom del document', 'Document name'));
  $('docsList').hidden = true;
  input.hidden = false;
  input.focus?.();
  input.select?.();
}

function stopRename() {
  $('docsRename').hidden = true;
  $('docsList').hidden = !state.id;
}

async function rename() {
  const input = $('docsRename');
  if (input.hidden) return;
  const title = input.value.trim();
  stopRename();
  if (!title || title === state.title) return;
  const r = await G().api(withScope('/api/docs/' + encodeURIComponent(state.id), state.scope), {
    method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ title }),
  });
  if (!r.ok) { await failed(r); return; }
  titleChanged((await r.json()).title);
}
$('docsRename').onkeydown = e => {
  if (e.key === 'Enter') { e.preventDefault(); rename(); }
  if (e.key === 'Escape') { e.preventDefault(); stopRename(); $('docsFile').focus(); }
};
$('docsRename').onblur = () => rename();

// titleChanged posa el títol nou a la llista, a la descàrrega i a la finestra pròpia.
function titleChanged(title) {
  if (!title || !state.id) return;
  state.title = title;
  setDownload(state.id, state.scope, state.kind, title);
  list();
}

async function remove() {
  if (live?.view.dirty && !await flush()) return;
  const what = { deck: tx('la presentació', 'the presentation'), sheet: tx('el full de càlcul', 'the spreadsheet') }[state.kind] || tx('el document', 'the document');
  if(!await (globalThis.gregalConfirm||confirm)(tx('Vols moure '+what+' «'+state.title+'» a la paperera?','Move '+what+' “'+state.title+'” to trash?')))return;
  const before=ctrl,version=live?.ui&&Math.max(live.revision||0,live.ui.version||0,live.view.version||0);
  const url='/api/docs/'+encodeURIComponent(state.id)+(version?'?version='+version:'');
  try{
    const r=await G().api(withScope(url,state.scope),{method:'DELETE'});
    if(before!==ctrl)return;
    if(r.status===409){notice(tx('El document ha canviat. Revisa’l abans de moure’l a la paperera.','The document changed. Review it before moving it to trash.'),true);return;}
    if(!r.ok){await failed(r);return;}
    removed();
  }catch(e){if(before===ctrl)notice(e.message,true);}

}

// removed tanca un document que ja no hi és (esborrat aquí o en una altra
// finestra): es torna a l'inici; a la finestra pròpia, que no en té, s'avisa.
function removed() {
  cleanup();
  if (window.gregalDocStudio || window.gregalDocHome) { home(); return; }
  state.id = '';
  show(true);
  const p = document.createElement('p');
  p.className = 'docs-home-empty';
  p.textContent = tx('Aquest document s’ha esborrat.', 'This document was deleted.');
  $('docsBody').replaceChildren(p);
}

$('docsWindow').onclick = () => afterSave(() => {
  const s = window.gregalSession || 'default';
  if (window.gregalDesktop?.openDocWindow) window.gregalDesktop.openDocWindow(state.id, s, state.scope);
  else window.open(withScope('/app/doc/' + encodeURIComponent(state.id) + '?session=' + encodeURIComponent(s) + '&lang=' + idioma(), state.scope), 'gregal-doc-' + (state.scope ? state.scope + '-' : '') + state.id);
  $('docsClose').click();
});

async function list() {
  const old = ctrl;
  const r = await G().api(withScope('/api/docs', state.scope));
  if (!r.ok) return;
  const items = (await r.json()).items || [];
  if (old !== ctrl) return;
  $('docsList').replaceChildren(...items.map(d => new Option(d.title, d.id, false, d.id === state.id)));
}

// blockEdits desa a /api/docs/{id}/blocks el que la persona edita a la vista:
// el markdown d'un bloc de text, una diapositiva sencera (un objecte) o, en
// un full de càlcul, el cos tal qual ({cells} o {name}).
// Les fotos triades passen pel mateix circuit que un fitxer local.
// Els URL temporals només serveixen per a la graella de previsualització.
function pickPhoto(id, scope, accept) {
  const panel = document.createElement('dialog');
  panel.className = 'ds-photos';
  panel.setAttribute('aria-label',tx('Insereix una imatge','Insert an image'));
  panel.innerHTML = `<header><strong>${tx('Insereix una imatge','Insert an image')}</strong>
    <button type="button" class="ds-dismiss" aria-label="${tx('Tanca','Close')}">×</button></header>
    <button type="button" class="ds-design" hidden><canvas aria-hidden="true"></canvas>
      <span><strong>${tx('Crea amb l’Estudi gràfic','Create in Design studio')}</strong>
      <small>${tx('Plantilles, cartells i dissenys desats','Templates, posters and saved designs')}</small></span><i aria-hidden="true">↗</i></button>
    <button type="button" class="ds-local">＋ ${tx('Tria del dispositiu','Choose from device')}</button>
    <input type="file" accept="image/png,image/jpeg,image/gif" hidden>
    <form><input type="search" required maxlength="160" placeholder="${tx('Cerca fotos a Wikimedia Commons','Search Wikimedia Commons')}" aria-label="${tx('Cerca imatges','Search images')}">
    <button type="submit">${tx('Cerca','Search')}</button></form>
    <p role="status"></p><div class="ds-photo-grid"></div>`;
  const q = s=>panel.querySelector(s), file=q('[type=file]'), grid=q('.ds-photo-grid'), status=q('p');
  let active;
  const urls = [];
  function clear() {
    active?.abort();
    urls.splice(0).forEach(url=>URL.revokeObjectURL(url));
    grid.replaceChildren();
  }
  const activeView=live;
  async function choose(f,options) {
    if(panel.open)panel.close();
    if (state.id!==id || state.scope!==scope || !state.visible || live!==activeView) return false;
    try { return await accept(f,options); } catch(e) { G().sys(e.message);return false; }
  }
  if(window.gregalDesign && q('.ds-design')){
    const studio=q('.ds-design');studio.hidden=false;
    window.gregalDesignPreview?.(studio.querySelector('canvas'),0);
    studio.onclick=()=>{panel.close();window.gregalDesign(null,undefined,choose);};
  }
  q('.ds-dismiss').onclick = ()=>panel.close();
  q('.ds-local').onclick = ()=>file.click();
  file.onchange = ()=>{ if (file.files[0]) choose(file.files[0]); };
  q('form').onsubmit = async ev=>{
    ev.preventDefault();
    const text=q('[type=search]').value.trim();
    if(!text)return;
    clear();
    const {signal} = active = new AbortController();
    const get = async params=>{
      const r=await G().api(withScope('/api/docs/'+encodeURIComponent(id)+'/photos?'+new URLSearchParams(params),scope),{signal});
      if(!r.ok)throw new Error(r.statusText);
      return r;
    };
    status.textContent=tx('Cercant fotos…','Searching photos…');
    try {
      const hits=await (await get({q:text})).json();
      if(signal.aborted)return;
      await Promise.all(hits.map(async h=>{
        const tile=document.createElement('div'), pic=document.createElement('button'), link=document.createElement('a');
        pic.type='button';pic.disabled=true;pic.title=h.Title;
        link.href=h.Page;link.rel='noopener noreferrer';link.target='_blank';link.textContent=tx('Font i llicència','Source and licence');
        tile.append(pic,link);grid.append(tile);
        try {
          const blob=await (await get({img:h.Img})).blob();
          if(signal.aborted)return;
          const img=new Image();
          img.src=URL.createObjectURL(blob);urls.push(img.src);img.alt=h.Title;
          await img.decode();
          pic.append(img);pic.disabled=false;
          const ext=blob.type==='image/jpeg'?'jpg':blob.type.split('/')[1];
          pic.onclick=()=>choose(new File([blob],h.Title+'.'+ext,{type:blob.type}));
        }catch{tile.remove();}
      }));
      if(!signal.aborted)status.textContent=grid.children.length ? tx('Tria una foto. Comprova’n la llicència i els crèdits abans de publicar.','Choose a photo. Check the licence and attribution before publishing.') : tx('No hi ha fotos disponibles. Prova una altra cerca.','No photos available. Try another search.');
    }catch{if(!signal.aborted)status.textContent=tx('La cerca ha fallat. Torna-ho a provar.','Search failed. Try again.');}
  };
  panel.onclose=()=>{clear();panel.remove();};
  document.body.append(panel);
  panel.showModal();
  q('[type=search]').focus();
}

function blockEdits(id, scope, kind) {
  const url = '/api/docs/' + encodeURIComponent(id) + '/blocks';
  const send = async (path, method, body) => {
    const r = await G().api(withScope(url + path, scope), { method, headers: { 'Content-Type': 'application/json' }, body: body && JSON.stringify(body) });
    return { status: r.status, body: await r.json().catch(() => ({ error: r.statusText })) };
  };
  const body = v => (typeof v === 'string' ? { md: v } : kind === 'sheet' ? v : { slide: v });
  const images = new Map();
  const api = async (path, method, body, signal) => {
    const r = await G().api(withScope('/api/docs/' + encodeURIComponent(id) + path, scope), {
      signal, method, headers: { 'Content-Type': 'application/json' }, body: body && JSON.stringify(body),
    });
    return { status: r.status, body: await r.json().catch(() => ({ error: r.statusText })) };
  };
  return {
    api,
    batch: extras() && kind === 'doc' ? (edits, request_id) => api('/text', 'POST', { edits, request_id }) : null,
    move: (block, after, base) => api('/move', 'POST', { block, after, base_version: base }),
    status: (name, version) => { if (live?.id === id && live.scope === scope) live.ui?.status(name, version); },
    destroy() {
      for (const url of images.values()) url.then(u => URL.revokeObjectURL(u)).catch(() => {});
      images.clear();
    },
    put: (block, v, base) => send('/' + encodeURIComponent(block), 'PUT', { ...body(v), base_version: base }),
    post: (after, v) => send('', 'POST', { after, ...body(v) }),
    del: (block, base) => send('/' + encodeURIComponent(block) + '?base_version=' + base, 'DELETE'),
    notice: () => tx("L'agent ha canviat aquest bloc", 'The agent changed this block'),
    empty: () => tx('Escriu aquí…', 'Write here…'),
    error: m => live?.id === id && live.ui ? live.ui.error(m) : G().sys(m),
    tx,
    pageSetup: () => { if (live?.id === id && live.scope === scope) live.ui?.paper?.(); },
    pickImage: accept => pickPhoto(id, scope, accept),
    upload: async file => {
      const r = await G().api(withScope('/api/docs/' + encodeURIComponent(id) + '/images', scope), { method: 'POST', headers: { 'Content-Type': file.type }, body: file });
      return { status: r.status, body: await r.json().catch(() => ({ error: r.statusText })) };
    },
    // Les imatges es demanen amb G().api, que porta la sessió i el token que un <img> no porta.
    image: name => {
      if (!images.has(name)) {
        images.set(name, G().api(withScope('/api/docs/' + encodeURIComponent(id) + '/images/' + encodeURIComponent(name), scope))
          .then(async r => { if (!r.ok) throw new Error(await errorText(r)); return URL.createObjectURL(await r.blob()); }));
      }
      return images.get(name);
    },
  };
}

// mountAI obre l'assistent (docs-ai.js) per al document obert, si
// el mode studio hi és; no hi és als tests ni a l'app d'Android.
function mountAI() {
  const st = window.gregalDocAI;
  if (!studio || !st || !state.id) return null;
  const box = $('docsAI');
  if (box.dataset.doc !== state.scope + ':' + state.id) {
    box.dataset.doc = state.scope + ':' + state.id;
    state.ai = st.ai(box, { id: state.id, scope: state.scope, kind: state.kind, title: state.title }, {
      api: G().api, tx, lang: idioma(), beforeSend: flush,
      emptyDeck: () => state.kind === 'deck' && live?.view.order?.length === 0,
      version: () => Math.max(live?.revision||0,live?.view.version||0,live?.ui?.version||0),
      images: {
        pickImage: accept => live?.edit.pickImage(accept),
        upload: f => live?.edit.upload(f),
      },
      // El text seleccionat dins la pàgina, si n'hi ha.
      selection: () => {
        const s = window.getSelection?.();
        const n = s?.anchorNode;
        const value=s && !s.isCollapsed && n && $('docsBody').contains(n.nodeType === 1 ? n : n.parentNode) ? String(s).trim() : live?.view.selection?.()?.quote || '';
        return value.slice(0,4000);
      },
    });
  }
  box.hidden = false;
  $('docsAIBtn').setAttribute('aria-pressed', 'true');
  return state.ai;
}

// La descàrrega va en el format del document: una presentació en PowerPoint.
const DOWNLOADS = {
  doc: ['docx', () => tx('Descarrega en Word', 'Download as Word')],
  deck: ['pptx', () => tx('Descarrega en PowerPoint', 'Download as PowerPoint')],
  sheet: ['xlsx', () => tx('Descarrega en Excel', 'Download as Excel')],
};

// setDownload posa al botó de baixar l'exportació del document, amb el títol com a nom del fitxer.
function setDownload(id, scope, kind, title) {
  if (window.gregalDocsStandalone) document.title = title + ' · Gregal';
  const [format, label] = DOWNLOADS[kind] || DOWNLOADS.doc;
  const a = $('docsDownload');
  a.href = withScope('/api/docs/' + encodeURIComponent(id) + '/export?format=' + format + '&name=' + encodeURIComponent(title + '.' + format), scope);
  const app = {pptx:'PowerPoint', docx:'Word', xlsx:'Excel'}[format];
  a.textContent = studio && app ? app : label();
  a.title = label() + ' (.' + format + ')';
  a.setAttribute('aria-label', label());
}

// page posa al cos la pàgina d'un document de text amb el tema de
// l'exportació a Word, i a sobre el lloc de la barra d'eines, que queda
// fix en desplaçar la pàgina. Torna l'element on es pinta el document.
async function page(body, scope, my, theme) {
  await paint(body, scope, theme, my.signal);
  // L'editor (doc-view.js) hi posa la barra, fixa a dalt, i la pàgina .doc-editor.
  body.classList.toggle('doc-paper', true);
  return body;
}

// paint pinta el tema al cos: les propietats CSS de l'exportació a Word
// (la pàgina d'un document de text) i els colors de les diapositives, del
// tema theme ("" o un que ja no hi és = el per defecte).
async function paint(body, scope, theme, signal) {
  // Sense la llista de temes el document es veu igualment (sense el nom al botó).
  const [r] = await Promise.all([
    G().api(withScope('/api/docs/theme' + (theme ? '?name=' + encodeURIComponent(theme) : ''), scope), { signal }),
    themes.items.length ? null : loadThemes(signal).catch(() => {}),
  ]);
  if (!r.ok) throw new Error(await errorText(r));
  const t = await r.json();
  if (signal?.aborted || state.theme !== theme) return;
  for (const [k, v] of Object.entries(t.vars || {})) body.style.setProperty(k, v);
  themes.items = themes.items.filter(x => !x.name.startsWith('palette1-'));
  themes.custom = t.active?.name.startsWith('palette1-') ? t.active : null;
  if (themes.custom) themes.items.unshift(themes.custom);
  if (!$('docsThemes').hidden) renderThemes();
  const cur = themes.items.find(x => x.name === (t.name || shownTheme()));
  if (cur?.colors) {
    const c = cur.colors;
    const deck = { '--deck-dark': c.dark, '--deck-primary': c.primary, '--deck-accent': c.accent, '--deck-accent2': c.accent2, '--deck-light': c.light,
      '--deck-text': c.text, '--deck-muted': c.muted,
      // Com a PowerPoint: un tema amb filets (rules) els posa sota els títols i fa servir accent2 als subtítols foscos.
      '--deck-rule': cur.rules ? c.accent2 : 'transparent', '--deck-sub': cur.rules ? c.accent2 : c.accent, '--deck-heading-font': '"' + cur.heading_font + '"', '--deck-body-font': '"' + cur.body_font + '"' };
    for (const [k, v] of Object.entries(deck)) if (v && v !== '#') body.style.setProperty(k, v);
  }
  themeButton();
}

// write: el document és nou i s'obre amb el cursor al primer bloc.
async function follow(id, scope, my, write, ask, streamSignal) {
  const at = path => withScope('/api/docs/' + encodeURIComponent(id) + path, scope);
  const modern = !!extras();
  const r = await G().api(at(modern ? '/stream?snapshot=1' : '/stream'), { signal: streamSignal });
  if (!r.ok) throw Object.assign(new Error(await errorText(r)), {status:r.status});
  const rd = r.body.getReader(), dec = new TextDecoder();
  let buf = '';
  async function nextFrame() {
    for (;;) {
      const split = buf.indexOf('\n\n');
      if (split >= 0) {
        const f = parseFrame(buf.slice(0, split));
        buf = buf.slice(split + 2);
        if (f) return f;
      } else {
        const x = await rd.read();
        if (x.done) return null;
        buf += dec.decode(x.value, { stream: true });
      }
    }
  }
  let doc;
  if (modern && r.headers?.get('X-Gregal-Doc-Snapshot') === '1') {
    const frame = await nextFrame();
    if (frame?.name !== 'snapshot' || frame.data?.id !== id) throw new Error(tx('No s’ha rebut el document', 'Missing document snapshot'));
    doc = frame.data;
  } else {
    // Older servers only stream changes. Subscribe before taking a snapshot.
    const first = await G().api(at(''), { signal: my.signal });
    if (!first.ok) throw new Error(await errorText(first));
    doc = await first.json();
  }
  if (ctrl !== my || my.signal.aborted) return;
  // Subscribe before replacing an editor. A failed retry keeps the visible
  // document intact. An unchanged snapshot keeps the caret and undo stack.
  if (live) {
    if (modern && live.revision === doc.version) {
      live.ui?.network(true);
      live.ui?.event({op:'suggestions',version:doc.version,pending_suggestions:doc.pending_suggestions});
      return watch(live);
    }
    // A user could have typed while the snapshot was loading.
    if (live.view.dirty || live.view.version > doc.version) return;
    releaseView();
  }
  const kind = doc.kind || 'doc';
  Object.assign(state, { kind, title: doc.title });
  $('docsKind').className = 'docs-kind-' + kind;
  const view = { deck: window.gregalDeckView, sheet: window.gregalSheetView }[doc.kind] || window.gregalDocView;
  // Només un nom de la llista: el que no s'hi troba no era un tema.
  const before = 'gregal_doc_theme:' + scope + ':' + id, old = store.get(before);
  if (old && !themes.items.length) await loadThemes(my.signal).catch(() => {});
  if (old && themes.items.length) {
    store.set(before, '');
    if (!doc.theme && kind !== 'sheet' && themes.items.some(t => t.name === old)) {
      const t = await G().api(at('/theme'), { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ theme: old }), signal: my.signal });
      if (t.ok) doc.theme = (await t.json()).theme || '';
    }
  }
  state.theme = doc.theme || '';
  $('docsTheme').hidden = kind === 'sheet';
  let box = $('docsBody');
  if (modern && kind !== 'sheet') {
    if (view === window.gregalDocView) box.classList.toggle('doc-paper', true);
    paint(box, scope, state.theme, my.signal).catch(() => {});
  } else if (view === window.gregalDocView) box = await page(box, scope, my, state.theme);
  else if (kind === 'deck') await paint(box, scope, state.theme, my.signal);
  if (ctrl !== my || my.signal.aborted) return;
  setDownload(id, scope, kind, doc.title);
  const edit = blockEdits(id, scope, kind);
  const v = view.view(box, doc, window.gregalMD.render, edit);
  live = { id, scope, edit, view: v, revision:doc.version, change };
  live.ui = extras()?.mount({ pane, box, doc, tx, edit, view: v, flush,
    rename: startRename, getTitle: () => state.title, saveAs,
    reopen: () => { if (ctrl === my) open(id, scope); },
  });
  if (studio && (aiWanted() || ask)) mountAI();
  if (ask && ctrl === my && !my.signal.aborted) state.ai?.send(ask.text || ask, ask.source, true);
  if (write && view === window.gregalDocView) v.focus();
  function change(c) {
    if (!c || ctrl !== my || my.signal.aborted) return;
    live.revision=Math.max(live.revision,c.version||0);
    live.ui?.event(c);
    if (c.op === 'batch') { for (const item of c.batch || []) change(item); return; }
    if (c.op === 'theme') themeChanged(c.theme || '');
    else if (c.op === 'title') titleChanged(c.title || '');
    else if (c.op === 'remove') removed();
    else if (!['comments','paper','suggestions'].includes(c.op)) {
      v.apply(c);
      if (kind === 'deck') state.ai?.refreshHints?.();
    }
  }
  return watch(live);
  async function watch(active) {
    for (;;) {
      const frame = await nextFrame();
      if (ctrl !== my || my.signal.aborted || live !== active || !frame) return;
      if (frame.name === 'block') active.change(frame.data);
    }
  }
}

function show(home) {
  if(extras())pane.querySelector('.gf-status')?.remove();
  pane.hidden = false;
  for (const b of ['docsList', 'docsDownload', 'docsWindow', 'docsAIBtn', 'docsKind', 'docsTheme', 'docsExpand']) $(b).hidden = home;
  $('docsHome').hidden = home && !spaceNav;
  // Sense docs-ai.js (els tests, una pàgina que no el carrega) no hi ha assistent.
  if (!window.gregalDocAI) $('docsAIBtn').hidden = true;
  $('docsAI').hidden = true;
  closeThemes();
  closeFileMenu();
  stopRename();
  $('docsFile').textContent = tx('Fitxer', 'File');
  pane.classList.toggle('ds-at-home', home);
  if(libraryButton)libraryButton.hidden=!home;
  $('docsBody').classList.toggle('doc-paper', false);
  $('workbench').append(pane);
  // Un sol panell de feina al costat del xat: l'ordinador dels vents (winds-workspace.js) es tanca.
  document.dispatchEvent(new CustomEvent('gregal:workpane', { detail: 'docs' }));
}

// opts.ask: el que s'ha demanat a la portada («Crea-ho amb Gregal»), que
// l'assistent envia en obrir-se.
function open(id, scope = '', write = false, opts = {}) {
  if (live?.view.dirty) return afterSave(() => open(id, scope, write, opts));
  cleanup();
  const my = ctrl = new AbortController();
  Object.assign(state, { id, visible: true, scope, kind: '', title: '' });
  if (standalone || opts.studio) setStudio(true);
  show(false);
  // Els noms dels botons del mode studio (les icones les posa docs-studio.css).
  if (!spaceNav) {
    $('docsHome').textContent = tx('Documents', 'Documents');
    $('docsHome').title = tx('Tots els documents', 'All documents');
  }
  $('docsAIBtn').innerHTML = '<span class="ds-label">' + tx('Assistent', 'Assistant') + '</span>';
  $('docsAIBtn').title = tx("L'assistent: edita el document amb tu", 'The assistant: edits the document with you');
  $('docsAIBtn').setAttribute('aria-label', tx('Assistent Gregal', 'Gregal assistant'));
  $('docsExpand').textContent = $('docsExpand').title = tx('Obre a Gregal Docs', 'Open in Gregal Docs');
  $('docsList').setAttribute('aria-label', scope ? tx('Els meus documents', 'My documents') : tx('Documents del projecte', 'Project documents'));
  $('docsDownload').textContent = '';
  // Tots dos es veuen només amb la icona: el títol en diu el nom.
  $('docsWindow').textContent = $('docsWindow').title = tx('Obre en una finestra', 'Open in a window');
  themeButton();
  $('docsClose').setAttribute('aria-label', $('docsClose').title = tx('Tanca el document', 'Close the document'));
  list();
  let delay = 1000, timer, first = true;
  const active = () => ctrl === my && !my.signal.aborted && state.visible;
  function retry() {
    if (!active()) return;
    live?.ui?.network(false);
    timer = setTimeout(connect, delay);
    delay = Math.min(15000, Math.round(delay * 1.65));
  }
  my.signal.addEventListener('abort', () => clearTimeout(timer), {once:true});
  async function connect() {
    if (!active()) return;
    if (live?.view.dirty && !await flush()) { retry(); return; }
    if (!active()) return;
    const link = new AbortController();
    const end = () => link.abort();
    my.signal.addEventListener('abort', end, {once:true});
    const started = Date.now();
    try {
      await follow(id, scope, my, first && write, first ? opts.ask : null, link.signal);
    } catch (error) {
      if (!active()) return;
      if (error?.status === 404 && live && !live.view.dirty) { removed(); return; }
      const permanent = [400,401,403,404].includes(error?.status);
      if (permanent || first && !live) G().sys(String(error.message || error));
      if (permanent) { live?.ui?.network(false); return; }
    } finally {
      link.abort();
      my.signal.removeEventListener('abort', end);
    }
    // Never replay the original assistant brief on reconnect.
    if (live) first = false;
    if (Date.now() - started > 10000) delay = 1000;
    retry();
  }
  connect();
}

// home obre l'inici de Gregal Docs: «Els meus documents» i, a Codi, els
// del projecte obert.
async function home() {
  if (live?.view.dirty) return afterSave(home);
  cleanup();
  const my = ctrl = new AbortController();
  Object.assign(state, { id: '', visible: true, scope: '', kind: '', title: '' });
  if (window.gregalDocStudio) setStudio(true);
  show(true);
  $('docsClose').setAttribute('aria-label', $('docsClose').title = tx('Tanca Gregal Docs', 'Close Gregal Docs'));
  // Una llista que no es pot llegir és null: l'inici ho diu en aquella
  // llista i l'altra es veu igualment.
  const items = async scope => {
    const r = await G().api(withScope('/api/docs', scope), { signal: my.signal }).catch(() => null);
    if (!r?.ok) return null;
    return (await r.json()).items || [];
  };
  const st = G().state || {};
  const codi = window.gregalProduct === 'codi' && G().viewActual?.() !== 'vents' && st.cwd;
  try {
    const [mine, project] = await Promise.all([items('mine'), codi ? items('') : null]);
    if (ctrl !== my || my.signal.aborted) return;
    const lists = { mine, project: codi ? { name: st.project || st.cwd, items: project } : null };
    if (window.gregalDocStudio) window.gregalDocStudio.home($('docsBody'), lists, { tx, lang: idioma(), api: G().api, open, error: G().sys, library:libraryButton?showLibrary:null, importFile: () => $('docsImportFile').click() });
    else window.gregalDocHome.home($('docsBody'), lists, {
      tx, lang: idioma(), open,
      create: (title, kind) => window.gregalDocHome.newDoc(title, { api: G().api, open, error: G().sys, kind }),
    });
  } catch (e) {
    if (!my.signal.aborted) G().sys(String(e.message || e));
  }
}
$('docsHomeBtn')?.addEventListener('click', home);
$('topDocsBtn')?.addEventListener('click', () => (state.visible ? close() : home()));
// Un document del projecte és de la sessió d'abans: es tanca. Un dels meus
// documents no és de cap projecte i es queda; l'inici es torna a llegir.
document.addEventListener('gregal:session', () => {
  if (!state.visible) return;
  if (!state.id) home();
  else if (!state.scope) close();
});
document.addEventListener('gregal:workpane', e => {
  if (e.detail !== 'docs' && state.visible) close();
});

window.gregalDocs = {
  open, afterSave,
  // Tanca Gregal Docs (la barra d'icones, rail.js, en anar a Codi o Vents).
  close: () => $('docsClose').click(),
  // L'inici de Gregal Docs (la barra d'icones, rail.js, hi porta).
  home,
  changed(d) {
    if (window.gregalDocView.onDocChanged(state, d) === 'open') open(d.id, d.scope || '');
    else list();
    // Al final del banc de treball queda al davant dels altres panells.
    $('workbench').append(pane);
  },
};
