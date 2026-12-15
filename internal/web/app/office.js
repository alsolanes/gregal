// office: documents Word/Excel/PowerPoint (i PDF) com a ciutadans de primera.
//
// Abans la pàgina Office era un formulari: tria fitxer, un <pre> amb el text i
// camps per posar un valor a una cel·la o substituir text a mà. El que es vol
// és: deixar caure el document, veure'l en una subfinestra lateral que es
// queda mentre parles amb l'agent, i demanar-li coses ("resumeix", "corregeix
// l'ortografia", "posa el total a B12") que ell fa amb office_read/office_edit
// sobre el fitxer real. Quan acaba el torn, el document es rellegeix sol.
//
// El servidor ja ho permetia: /api/office/upload desa el fitxer al disc i
// torna la ruta; les eines de l'agent treballen amb rutes. Faltava la UI.
const $ = id => document.getElementById(id);
const G = () => window.gregal;
import { t as T } from './i18n.js';

const esc = s => String(s == null ? '' : s)
  .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

const KIND_LABEL = { docx: 'Word', xlsx: 'Excel', pptx: 'PowerPoint', pdf: 'PDF' };
// Documents del projecte que la subfinestra sap pintar per extensió.
const PROJECT_KINDS = { docx: 'docx', xlsx: 'xlsx', xlsm: 'xlsx', pptx: 'pptx', png: 'image', jpg: 'image', jpeg: 'image', gif: 'image', webp: 'image', svg: 'image' };
const message = (key, values = {}) => T(key).replace(/\{(\w+)\}/g, (match, name) => values[name] == null ? match : String(values[name]));

// lletraCol converteix un índex de columna en la seva lletra (0→A, 26→AA),
// com a l'Excel: sense això, a la columna dotze no saps quina mires i no
// pots dir-li a l'agent «posa el total a L12».
import { visualControls } from './workbench-controls.js';

function lletraCol(i) {
  let s = '';
  for (i += 1; i > 0; i = Math.floor((i - 1) / 26)) s = String.fromCharCode(65 + (i - 1) % 26) + s;
  return s;
}

const AMPLE_MIN = 340, CLAU_AMPLE = 'gregal_doc_ample';

// ampleDesat recupera l'amplada de la subfinestra. El màxim es calcula en
// cada moment: si desaves 1200px en un monitor gran i després obres el
// portàtil, el xat es quedava sense espai.
function maxAmple() { return Math.max(AMPLE_MIN, window.innerWidth - 420); }
function posaAmple(px) {
  const v = Math.round(Math.min(Math.max(px, AMPLE_MIN), maxAmple()));
  document.documentElement.style.setProperty('--doc-w', v + 'px');
  return v;
}

// Peticions ràpides per tipus: una frase que l'agent entén i que fa servir
// les eines office. L'usuari pot escriure la seva a més.
const QUICK = {
  // Una imatge del projecte: res de «Resumeix» ni «Tradueix» (F4).
  image: [
    ['office.quick.describe', 'office.prompt.imageDescribe'],
    ['office.quick.extractText', 'office.prompt.imageText'],
    ['office.quick.review', 'office.prompt.visualReview'],
  ],
  docx: [
    ['office.quick.summarize', 'office.prompt.docSummary'],
    ['office.quick.correct', 'office.prompt.docCorrect'],
    ['office.quick.translate', 'office.prompt.docTranslate'],
    ['office.quick.tone', 'office.prompt.docTone'],
    ['office.quick.review', 'office.prompt.visualReview'],
  ],
  xlsx: [
    ['office.quick.data', 'office.prompt.sheetExplain'],
    ['office.quick.errors', 'office.prompt.sheetErrors'],
    ['office.quick.value', 'office.prompt.sheetValue'],
    ['office.quick.review', 'office.prompt.visualReview'],
  ],
  pdf: [
    ['office.quick.summarize', 'office.prompt.pdfSummary'],
    ['office.quick.keyData', 'office.prompt.pdfExtract'],
    ['office.quick.fillForm', 'office.prompt.pdfFill'],
    ['office.quick.stamp', 'office.prompt.pdfStamp'],
  ],
  pptx: [
    ['office.quick.summarize', 'office.prompt.slidesSummary'],
    ['office.quick.correct', 'office.prompt.slidesCorrect'],
    ['office.quick.notes', 'office.prompt.slidesNotes'],
    ['office.quick.review', 'office.prompt.visualReview'],
  ],
};

// DOC_RE són els documents que es poden pujar (el servidor ho torna a
// comprovar). El clip del xat i el despatx dels vents també hi pugen.
export const DOC_RE = /\.(pdf|docx|xlsx|pptx)$/i;
export const DOC_MAX = 25 * 1024 * 1024;

// uploadDocument puja un fitxer a /api/office/upload i torna
// {id, kind, name, path}. La ruta és el que es dona a l'agent (@ruta).
export async function uploadDocument(f) {
  if (!DOC_RE.test(f.name)) throw new Error(T('office.formats'));
  if (f.size > DOC_MAX) throw new Error(T('office.tooLarge'));
  const buf = new Uint8Array(await f.arrayBuffer());
  let bin = ''; const CH = 0x8000;
  for (let i = 0; i < buf.length; i += CH) bin += String.fromCharCode.apply(null, buf.subarray(i, i + CH));
  const up = await G().api('/api/office/upload', { method: 'POST', body: JSON.stringify({ name: f.name, data: btoa(bin) }) });
  if (!up.ok) throw new Error(await up.text());
  const d = await up.json();
  return { id: d.id, kind: d.kind, name: d.name || f.name, path: d.path, text: '' };
}

export function quickActions(kind) {
  return (QUICK[kind] || QUICK.docx).map(([label, prompt]) => [T(label), T(prompt)]);
}

export const office = {
  doc: null,        // {id, kind, name, path, text}
  recent: [],       // documents d'aquesta sessió de navegador
  init() {
    const drop = $('offDrop'), pick = $('offPick');
    if (!drop || !pick) return;
    drop.addEventListener('click', () => pick.click());
    drop.addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pick.click(); } });
    pick.addEventListener('change', () => { const f = pick.files[0]; if (f) this.upload(f); pick.value = ''; });
    // Deixar caure a tota la pàgina Office, no només al requadre.
    const page = $('officePage');
    ['dragenter', 'dragover'].forEach(ev => page.addEventListener(ev, e => { e.preventDefault(); drop.classList.add('over'); }));
    ['dragleave', 'drop'].forEach(ev => page.addEventListener(ev, e => { e.preventDefault(); drop.classList.remove('over'); }));
    page.addEventListener('drop', e => { const f = e.dataTransfer?.files?.[0]; if (f) this.upload(f); });
    this.initGrip();
    $('docClose').onclick = () => this.close();
    const minBtn = $('docMin');
    if (minBtn) minBtn.onclick = () => this.minimize();
    const minBar = $('docMinBar');
    if (minBar) minBar.onclick = e => { if (!e.target.closest('#docMinClose') && !e.target.closest('#docRestoreBtn')) this.restore(); };
    const restoreBtn = $('docRestoreBtn');
    if (restoreBtn) restoreBtn.onclick = e => { e.stopPropagation(); this.restore(); };
    const minClose = $('docMinClose');
    if (minClose) minClose.onclick = e => { e.stopPropagation(); this.close(); };
    const chatBtn = $('docChatSession');
    if (chatBtn) chatBtn.onclick = () => this.chatSession();
    $('docDl').onclick = () => this.download();
    $('docOpenApp').onclick = () => this.openApp();
    $('docVista').onclick = () => this.toggleView();
    // El fitxer viu al servidor: obrir-lo amb el Word només té sentit si
    // el servidor és local (app d'escriptori). Fora d'allà, el botó sobra.
    if (!window.gregalDesktop) $('docOpenApp').hidden = true;
    $('docAskBtn').onclick = () => this.ask($('docAsk').value);
    $('docAsk').addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); this.ask($('docAsk').value); } });
    $('docOpenOffice').onclick = () => G().setView('office');
    this.renderRecent();
    // Aquest text es construeix aquí, no amb data-i18n: sense escoltar el
    // canvi d'idioma es quedava en la llengua que hi havia en pintar-lo.
    document.addEventListener('gregal:idioma', () => { this.renderRecent(); this.renderControls(); });
  },
  msg(t, bad) { const el = $('offMsg'); el.textContent = t || ''; el.classList.toggle('bad', !!bad); },
  async upload(f) {
    if (!DOC_RE.test(f.name)) { this.msg(T('office.formats'), true); return; }
    if (f.size > DOC_MAX) { this.msg(T('office.tooLarge'), true); return; }
    this.msg(message('office.uploading', { name: f.name }));
    try {
      this.remember(await uploadDocument(f));
      await this.read();
      this.msg('');
      this.renderRecent();
      this.openPane();
      G().activityItem('office', message('office.uploaded', { name: this.doc.name }), KIND_LABEL[this.doc.kind] || '', 'ok');
    } catch (e) { this.msg(String(e.message || e), true); }
  },
  // remember fa que el document pujat (des d'aquí o des del clip del xat)
  // sigui l'actual i surti als recents.
  remember(doc) {
    this.doc = doc;
    this.recent = [doc, ...this.recent.filter(r => r.id !== doc.id)].slice(0, 8);
  },
  async read() {
    if (!this.doc || this.doc.project) return;
    const r = await G().api('/api/office/read', { method: 'POST', body: JSON.stringify({ id: this.doc.id }) });
    if (!r.ok) { this.doc.text = message('office.readFailed', { error: await r.text() }); return; }
    const rd = await r.json();
    this.doc.text = rd.text || T('office.noText');
    this.doc.kind = this.doc.kind || rd.kind || '';
  },
  openPane() {
    const d = this.doc; if (!d) return;
    if (window.gregalCode&&document.body.classList.contains('has-tool-dock')) G().setView('agent');
    const textFile = d.kind === 'text';
    const pane = $('docPane');
    if (pane) pane.classList.toggle('doc-text-file', textFile);
    this.restore();
    this.tabTo(d);
    $('docName').textContent = d.name;
    // Insígnia del tipus al costat del nom (DOCX, XLSX…), amb el seu color.
    const tit = document.querySelector('#docPane .doc-title');
    if (tit) tit.dataset.ext = ((/\.([a-z0-9]+)$/i.exec(d.name || '') || [])[1] || '').toLowerCase().slice(0, 4);
    $('docKind').textContent = KIND_LABEL[d.kind] || (d.ext || d.kind || '').toUpperCase();
    // Un document del projecte ja és al disc: sense «Office», descarregar ni
    // xat del document (són del magatzem d'Office), i sense vista de text.
    ['docOpenOffice', 'docOpenApp', 'docDl', 'docChatSession', 'docVista'].forEach(id => { const el = $(id); if (el) el.hidden = textFile || !!d.project; });
    if (pane) pane.classList.toggle('doc-project', !!d.project);
    if (!textFile) {
      const openApp = $('docOpenApp'); if (openApp && !window.gregalDesktop) openApp.hidden = true;
    }
    // docx/xlsx/pptx: render fidel per defecte; si falla, text amb nota.
    // La vista es conserva en canviar de document.
    if (!d.view) d.view = 'vista';
    this.paintDoc();
    this.renderControls();
    $('docPane').hidden = false;
    document.body.classList.add('doc-open');
    // En pantalles estretes la subfinestra és una capa de tot l'ample: la
    // barra lateral no pot quedar oberta a sota.
    if (window.innerWidth <= 900 && window.setSide) window.setSide(false);
  },
  // paintDoc pinta text o render segons d.view.
  // initGrip munta l'agafador de l'esquerra. Amb teclat també: fletxes de
  // 24 px, que un separador que només va amb ratolí no el pot fer servir
  // tothom.
  renderControls() {
    const d = this.doc; if (!d) return;
    const app = $('docOpenApp');
    if (app) app.textContent = message('office.openWith', { app: d.kind === 'pdf' ? T('office.pdfViewer') : KIND_LABEL[d.kind] || T('office.application') });
    const toggle = $('docVista');
    if (toggle) toggle.textContent = T(d.view === 'vista' ? 'office.textView' : 'office.previewView');
    const q = $('docQuick'); if (!q) return;
    q.innerHTML = '';
    quickActions(d.kind).forEach(([label, prompt]) => {
      const button = document.createElement('button'); button.className = 'chip'; button.type = 'button'; button.textContent = label;
      button.onclick = () => { if (prompt.includes('___')) { $('docAsk').value = prompt; $('docAsk').focus(); } else this.ask(prompt); };
      q.appendChild(button);
    });
  },
  initGrip() {
    const grip = $('docGrip');
    if (!grip) return;
    let desat = 0;
    try { desat = parseInt(localStorage.getItem(CLAU_AMPLE), 10) || 0; } catch (e) {}
    if (desat) posaAmple(desat);

    const recorda = px => { try { localStorage.setItem(CLAU_AMPLE, String(px)); } catch (e) {} };
    grip.addEventListener('pointerdown', e => {
      e.preventDefault();
      grip.classList.add('arrossegant');
      document.body.classList.add('redimensionant');
      const mou = e2 => posaAmple(window.innerWidth - e2.clientX);
      const deixa = e2 => {
        window.removeEventListener('pointermove', mou);
        window.removeEventListener('pointerup', deixa);
        grip.classList.remove('arrossegant');
        document.body.classList.remove('redimensionant');
        recorda(posaAmple(window.innerWidth - e2.clientX));
      };
      window.addEventListener('pointermove', mou);
      window.addEventListener('pointerup', deixa);
    });
    grip.addEventListener('keydown', e => {
      const pas = e.key === 'ArrowLeft' ? 24 : e.key === 'ArrowRight' ? -24 : 0;
      if (!pas) return;
      e.preventDefault();
      const ara = parseInt(getComputedStyle(document.documentElement).getPropertyValue('--doc-w'), 10) || 520;
      recorda(posaAmple(ara + pas));
    });
    // En canviar la finestra, retalla si ja no hi cap.
    window.addEventListener('resize', () => {
      const ara = parseInt(getComputedStyle(document.documentElement).getPropertyValue('--doc-w'), 10) || 520;
      posaAmple(ara);
    });
  },

  async paintDoc() {
    const d = this.doc; if (!d) return;
    this._fitObs?.disconnect();
    this._slidesObs?.disconnect();
    if ($('docStatus')) $('docStatus').hidden=true;
    if (this._imgUrl) { URL.revokeObjectURL(this._imgUrl); this._imgUrl=null; }
    const box = $('docText'), tgl = $('docVista');
    if (d.kind === 'text') {
      // Les pestanyes de fulls d'un xlsx obert abans no es queden a sota.
      const fullsText = $('docSheets');
      if (fullsText) { fullsText.hidden = true; fullsText.innerHTML = ''; }
      // El text, acolorit segons el tipus de token (paraules clau, cadenes,
      // comentaris, números, funcions) amb el ressaltat del xat; els números
      // de línia són un canal a part, al final, que no s'hi barreja
      // (openFileRef compta el text sense ells).
      const text = String(d.text || '').replace(/\r\n?/g, '\n');
      const MD = window.gregalMD, ext = ((/\.([a-z0-9]+)$/i.exec(d.name || '') || [])[1] || '').toLowerCase();
      if (MD && MD.highlight && MD.esc && text.length < 400000) box.innerHTML = MD.highlight(MD.esc(text), ext);
      else box.textContent = text;
      const n = text.split('\n').length - (text.endsWith('\n') ? 1 : 0);
      const g = document.createElement('span');
      g.className = 'doc-gutter'; g.setAttribute('aria-hidden', 'true');
      g.textContent = Array.from({ length: Math.max(1, n) }, (_, i) => i + 1).join('\n');
      box.style.setProperty('--gutter', String(n).length + 'ch');
      box.appendChild(g);
      return;
    }
    // Les pestanyes de fulls són cosa de l'xlsx en vista fidel; renderXlsx
    // les torna a posar. Si no s'amaguessin, en obrir un docx darrere d'un
    // xlsx et quedaven les del llibre anterior.
    const fulls = $('docSheets');
    if (fulls) { fulls.hidden = true; fulls.innerHTML = ''; }
    if (tgl) {
      tgl.hidden = false;
      tgl.textContent = T(d.view === 'vista' ? 'office.textView' : 'office.previewView');
    }
    if (tgl && d.project) tgl.hidden = true;
    if (d.view === 'vista') {
      box.innerHTML = '<p class="off-open">' + esc(T('office.rendering')) + '</p>';
      try {
        if (d.kind === 'image') await this.renderImage(box);
        else if (d.kind === 'docx') await this.renderDocx(box);
        else if (d.kind === 'xlsx') await this.renderXlsx(box);
        else if (d.kind === 'pdf') await this.renderPdf(box);
        else await this.renderPptx(box);
        this.paintStatus();
      } catch (e) {
        box.innerHTML = this.preview(d.text);
        this.msgPane(message('office.previewFailed', { error: e.message || e }));
      }
      return;
    }
    box.innerHTML = this.preview(d.text);
  },
  toggleView() {
    const d = this.doc; if (!d) return;
    d.view = d.view === 'vista' ? 'text' : 'vista';
    this.paintDoc();
  },
  // Llibreries vendoritzades (/app/vendor/*): càrrega mandrosa, una vegada.
  _libs: {},
  ensureLib(name, files) {
    if (this._libs[name]) return this._libs[name];
    this._libs[name] = (async () => {
      for (const f of files) {
        await new Promise((res, rej) => {
          const s = document.createElement('script');
          s.src = '/app/vendor/' + f + '?v=1';
          s.onload = res;
          s.onerror = () => rej(new Error(message('office.loadFailed', { file: f })));
          document.head.appendChild(s);
        });
      }
    })();
    return this._libs[name];
  },
  async docBytes() {
    if (this.doc.project) {
      const p = await G().api('/api/file?raw=1&path=' + encodeURIComponent(this.doc.path) + '&v=' + Date.now());
      if (!p.ok) throw new Error(await p.text());
      return p.arrayBuffer();
    }
    const r = await G().api('/api/office/download?id=' + encodeURIComponent(this.doc.id) + '&v=' + Date.now());
    if (!r.ok) throw new Error(await r.text());
    return r.arrayBuffer();
  },
  // Barra d'estat del visor, com la d'un editor: què hi ha (pàgines,
  // diapositives) a l'esquerra i el zoom (− 80 % + · Ajusta) a la dreta.
  paintStatus() {
    const d = this.doc, box = $('docText');
    let bar = $('docStatus');
    if (!bar && box) { bar = document.createElement('div'); bar.id = 'docStatus'; bar.className = 'doc-status'; box.after(bar); }
    if (!bar) return;
    const visor = d && d.view === 'vista' && ['docx', 'pptx', 'image', 'pdf'].includes(d.kind);
    bar.hidden = !visor;
    if (!visor) return;
    const n = d.kind === 'docx' ? box.querySelectorAll('section.gregal-docx').length : d.kind === 'pptx' ? box.querySelectorAll('.pptx-slide').length : 0;
    const info = d.kind === 'docx' ? T(n === 1 ? 'office.page1' : 'office.pages').replace('{n}', n)
      : d.kind === 'pptx' ? T(n === 1 ? 'office.slide1' : 'office.slides').replace('{n}', n) : (d.ext || '').toUpperCase();
    if (d.kind !== 'docx') {
      visualControls(box,bar,d,d.kind==='pdf' ? 'PDF' : info);
      return;
    }
    const zoomable = d.kind === 'docx';
    bar.innerHTML = '<span class="doc-status-info">' + esc(info) + '</span>' + (zoomable
      ? '<span class="doc-zoom"><button type="button" data-z="-" title="' + esc(T('office.zoomOut')) + '" aria-label="' + esc(T('office.zoomOut')) + '">−</button>' +
        '<span class="doc-zoom-v">' + Math.round((this._zoomNow || 1) * 100) + '%</span>' +
        '<button type="button" data-z="+" title="' + esc(T('office.zoomIn')) + '" aria-label="' + esc(T('office.zoomIn')) + '">+</button>' +
        '<button type="button" data-z="fit" class="doc-zoom-fit' + (d.zoom ? '' : ' on') + '">' + esc(T('office.fit')) + '</button></span>' : '');
    bar.querySelectorAll('[data-z]').forEach(b => b.onclick = () => {
      const ara = this._zoomNow || 1;
      d.zoom = b.dataset.z === 'fit' ? null : Math.max(0.3, Math.min(2, Math.round((ara + (b.dataset.z === '+' ? 0.1 : -0.1)) * 10) / 10));
      const wrap = box.querySelector('.gregal-docx-wrapper');
      if (wrap && d.zoom) { wrap.style.zoom = String(d.zoom); this._zoomNow = d.zoom; this.paintStatus(); }
      else this._fitObs && this.fitPages(box, '.gregal-docx-wrapper', 'section.gregal-docx');
    });
  },
  // Una imatge del projecte, ajustada a l'amplada sobre un fons neutre.
  async renderImage(box) {
    const current=this.doc;
    const buf = await this.docBytes();
    if(this.doc!==current||current.view!=='vista')return;
    const type = this.doc.ext === 'svg' ? 'image/svg+xml' : 'image/' + (this.doc.ext === 'jpg' ? 'jpeg' : this.doc.ext);
    if (this._imgUrl) URL.revokeObjectURL(this._imgUrl);
    this._imgUrl = URL.createObjectURL(new Blob([buf], { type }));
    box.innerHTML = '<div class="doc-image"><img alt="" src="' + this._imgUrl + '"></div>';
  },
  // El docx es veu com el paper: la pàgina amb la seva mida i marges de
  // debò, escalada a l'amplada de la subfinestra (com un visor de Word).
  // Abans es pintava fluida (ignoreWidth) en una columna estreta i les
  // taules amples quedaven tallades.
  async renderDocx(box) {
    await this.ensureLib('docx', ['jszip.min.js', 'docx-preview.min.js']);
    const buf = await this.docBytes();
    box.innerHTML = '';
    await window.docx.renderAsync(buf, box, null, {
      className: 'gregal-docx', inWrapper: true, ignoreWidth: false,
      ignoreHeight: false, ignoreFonts: false, breakPages: true,
      renderHeaders: true, renderFooters: true, renderFootnotes: true,
    });
    this.fitPages(box, '.gregal-docx-wrapper', 'section.gregal-docx');
  },
  // fitPages escala les pàgines perquè hi càpiguen d'amplada (mai més grans
  // que la mida real) i ho torna a fer quan la subfinestra canvia d'amplada.
  fitPages(box, wrapSel, pageSel) {
    const wrap = box.querySelector(wrapSel);
    if (!wrap) return;
    const fit = () => {
      const page = wrap.querySelector(pageSel);
      if (!page) return;
      wrap.style.zoom = '';
      const w = page.offsetWidth, room = box.clientWidth - 32;
      // Zoom triat a mà (− / +) o, per defecte, ajustat a l'amplada.
      const z = this.doc && this.doc.zoom ? this.doc.zoom : (w > 0 && room > 0 ? Math.min(1, room / w) : 1);
      wrap.style.zoom = String(z);
      this._zoomNow = z;
      this.paintStatus();
    };
    fit();
    this._fitObs?.disconnect();
    if (typeof ResizeObserver === 'function') { this._fitObs = new ResizeObserver(fit); this._fitObs.observe(box); }
  },
  async renderXlsx(box) {
    await this.ensureLib('xlsx', ['xlsx.mini.min.js']);
    const buf = await this.docBytes();
    const wb = window.XLSX.read(buf, { type: 'array' });
    if (!wb.SheetNames.length) throw new Error(T('office.noSheets'));
    const d = this.doc;
    if (!d.sheet || !wb.SheetNames.includes(d.sheet)) d.sheet = wb.SheetNames[0];
    const ws = wb.Sheets[d.sheet];
    const rows = window.XLSX.utils.sheet_to_json(ws, { header: 1, raw: true, defval: '' });
    // Prou columnes per al full, no 20 fixes: un pressupost en té trenta i
    // les que sobraven es perdien sense dir-ho.
    const MAXCOL = 60, MAXFILA = 800;
    const cols = Math.min(MAXCOL, rows.reduce((n, r) => Math.max(n, r.length), 0));
    const visibles = rows.slice(0, MAXFILA);

    let html = '<div class="doc-scroll"><table class="doc-grid"><thead><tr><th></th>';
    for (let c = 0; c < cols; c++) html += '<th>' + lletraCol(c) + '</th>';
    html += '</tr></thead><tbody>';
    // Una primera fila tota de text sobre files amb números és la capçalera
    // de la taula: es destaca i queda fixa en desplaçar, com a l'Excel.
    const textual = r => r.some(v => v !== '' && v != null) && r.every(v => v === '' || v == null || typeof v === 'string');
    const capcalera = visibles.length > 1 && textual(visibles[0]) && visibles.slice(1, 6).some(r => r.some(v => typeof v === 'number'));
    const nf = new Intl.NumberFormat(document.documentElement.lang || undefined, { maximumFractionDigits: 6 });
    visibles.forEach((cells, i) => {
      html += '<tr' + (capcalera && i === 0 ? ' class="cap"' : '') + '><th>' + (i + 1) + '</th>';
      for (let c = 0; c < cols; c++) {
        const v = cells[c];
        const buit = v == null || v === '';
        const num = !buit && typeof v === 'number';
        html += '<td class="' + (buit ? 'buida' : num ? 'num' : '') + '"' + (num ? ' title="' + esc(String(v)) + '"' : '') + '>' + esc(buit ? '' : num ? nf.format(v) : String(v)) + '</td>';
      }
      html += '</tr>';
    });
    html += '</tbody></table></div>';
    const avisos = [];
    if (rows.length > MAXFILA) avisos.push(T('office.rowsShown').replace('{n}', rows.length).replace('{max}', MAXFILA));
    if (rows.some(r => r.length > MAXCOL)) avisos.push(T('office.colsOver').replace('{max}', MAXCOL));
    if (avisos.length) html += '<p class="off-open">… ' + esc(avisos.join(' · ')) + '. ' + esc(T('office.agentReadsAll')) + '</p>';
    box.innerHTML = rows.length ? html : '<p class="off-open">' + esc(T('office.emptySheet')) + '</p>';

    // Les pestanyes viuen fora de la zona que fa scroll: sempre a la vista,
    // com a l'Excel. Surten encara que n'hi hagi una de sola: saber com es
    // diu el full és part de llegir-lo.
    this.pintaFulls(wb.SheetNames, d.sheet);
  },

  pintaFulls(noms, actual) {
    const barra = $('docSheets');
    if (!barra) return;
    barra.hidden = !noms || !noms.length;
    if (barra.hidden) return;
    barra.innerHTML = noms.map(n =>
      '<button role="tab" aria-selected="' + (n === actual) + '" class="' + (n === actual ? 'on' : '') +
      '" data-sh="' + esc(n) + '" title="' + esc(n) + '">' + esc(n) + '</button>').join('');
    barra.querySelectorAll('[data-sh]').forEach(b => b.onclick = () => {
      this.doc.sheet = b.dataset.sh;
      this.paintDoc();
    });
  },
  // renderPptx pinta la diapo actual en canvas amb navegació. Chart.js cal
  // en carregar la llibreria (sense ell el factory peta en silenci).
  async renderPptx(box) {
    await this.ensureLib('pptx', ['jszip.min.js', 'chart.umd.min.js', 'PptxViewJS.min.js']);
    if (!window.PptxViewJS || typeof window.PptxViewJS.PPTXViewer !== 'function') {
      throw new Error(T('office.pptxUnavailable'));
    }
    const buf = await this.docBytes();
    // Totes les diapos una sota l'altra, numerades, com la tira d'un visor de
    // presentacions: abans només se'n veia una amb fletxes ‹ ›.
    const probe = document.createElement('canvas');
    probe.width = 1280; probe.height = 720;
    const v = new window.PptxViewJS.PPTXViewer({ canvas: probe });
    await v.loadFile(buf);
    const total = v.getSlideCount();
    if (!total) throw new Error(T('office.noSlides'));
    const strip=document.createElement('div');
    strip.className='pptx-strip';
    box.replaceChildren(strip);
    // Keep the entire deck navigable, limiting live canvases to nearby slides.
    const figures=Array.from({length:total},(_,i)=>{
      const fig=document.createElement('figure');fig.className='pptx-slide';
      fig.innerHTML='<div class="slide-surface"></div><figcaption>'+(i+1)+' / '+total+'</figcaption>';
      strip.append(fig);return fig;
    });
    let queue=Promise.resolve();
    const mount=(fig,i)=>{
      const surface=fig.firstChild;
      if(surface.firstChild)return;
      const canvas=document.createElement('canvas');
      canvas.width=1280;canvas.height=720;canvas.className='pptx-canvas';surface.append(canvas);
      queue=queue.then(async()=>{if(canvas.isConnected)await v.render(canvas,{slideIndex:i});})
        .catch(err=>{if(canvas.isConnected)surface.textContent=String(err.message||err);});
    };
    if(typeof IntersectionObserver==='undefined'){
      figures.forEach(mount);await queue;return;
    }
    const indices=new Map(figures.map((fig,i)=>[fig,i]));
    this._slidesObs=new IntersectionObserver(entries=>{
      for(const row of entries){
        if(row.isIntersecting)mount(row.target,indices.get(row.target));
        else row.target.firstChild.replaceChildren();
      }
    },{root:box,rootMargin:'800px 0px'});
    figures.forEach(fig=>this._slidesObs.observe(fig));
  },
  // renderPdf ensenya les pàgines com a imatges que fa el servidor
  // (pdftoppm o Windows.Data.Pdf). Sense rasteritzador, es cau al text.
  async renderPdf(box) {
    const current=this.doc, wrap=document.createElement('div');
    wrap.className='pdf-strip';
    let page=1;
    const more=document.createElement('button');
    more.type='button';more.className='doc-next-pages';
    more.textContent=document.documentElement.lang==='ca'?'Mostra més pàgines':'Show more pages';
    const load=async()=>{
      more.disabled=true;
      try {
        const r=await G().api('/api/office/render',{method:'POST',body:JSON.stringify({id:current.id,pages:page+'-'+(page+3)})});
        if(!r.ok)throw new Error(await r.text());
        const d=await r.json();
        if(this.doc!==current||current.view!=='vista')return;
        if(!d.images?.length)throw new Error(T('office.pdfNoRender'));
        for(const src of d.images){
          const img=document.createElement('img');img.className='pdf-page';img.src=src;img.alt='PDF · '+page++;wrap.append(img);
        }
        more.hidden=d.pages ? page>d.pages : d.images.length<4;
      } finally { more.disabled=false; }
    };
    await load();
    if(this.doc!==current||current.view!=='vista')return;
    box.replaceChildren(wrap,more);
    more.onclick=()=>load().then(()=>this.paintStatus()).catch(e=>this.msgPane(e.message));
  },
  minimize() {
    if (!this.doc) return;
    const pane = $('docPane');
    if (!pane) return;
    pane.classList.add('minimized');
    document.body.classList.add('doc-minimized');
    if ($('docMinName')) $('docMinName').textContent = this.doc.name;
    if ($('docMinKind')) $('docMinKind').textContent = KIND_LABEL[this.doc.kind] || this.doc.kind || '';
    const icon = this.doc.kind === 'xlsx' ? '📊' : this.doc.kind === 'pptx' ? '📽️' : this.doc.kind === 'pdf' ? '📕' : '📄';
    if ($('docMinIcon')) $('docMinIcon').textContent = icon;
  },
  restore() {
    const pane = $('docPane');
    if (pane) pane.classList.remove('minimized');
    document.body.classList.remove('doc-minimized');
  },
  async chatSession() {
    if (!this.doc) return;
    G().setView('agent');
    const P = window.gregalPanels;
    let existent = null;
    if (P && P.convs && P.convs.items) {
      existent = P.convs.items.find(c => (c.title || c.name || '').includes(this.doc.name));
    }
    if (existent && P.convs.obre) {
      await P.convs.obre(existent.name);
      this.msgPane(message('office.sessionResumed', { name: this.doc.name }));
    } else {
      if (G().newChat) await G().newChat();
      const input = $('in');
      if (input) {
        input.value = message('office.reviewPrompt', { path: this.doc.path });
        input.dispatchEvent(new Event('input'));
        input.focus();
      }
      this.msgPane(message('office.chatOpened', { name: this.doc.name }));
    }
  },
  // Pestanyes dels documents oberts a la subfinestra (com les d'un editor):
  // obrir un altre fitxer ja no substitueix l'anterior sense manera de
  // tornar-hi. Clau: la ruta (fitxers de text) o l'id (documents pujats).
  tabs: [],
  tabKey(d) { return d && (d.path ? 'p:' + d.path : 'i:' + d.id); },
  tabTo(d) {
    const k = this.tabKey(d);
    const i = this.tabs.findIndex(t => this.tabKey(t) === k);
    if (i >= 0) this.tabs[i] = d; else this.tabs.push(d);
    if (this.tabs.length > 8) this.tabs.shift();
    this.paintTabs();
  },
  paintTabs() {
    const head = document.querySelector('#docPane .doc-head');
    if (!head) return;
    let bar = $('docTabs');
    if (!bar) {
      bar = document.createElement('div');
      bar.id = 'docTabs'; bar.className = 'doc-tabs'; bar.setAttribute('role', 'tablist');
      head.prepend(bar);
    }
    const actual = this.tabKey(this.doc);
    bar.replaceChildren(...this.tabs.map(t => {
      const tab = document.createElement('div');
      const on = this.tabKey(t) === actual;
      tab.className = 'doc-tab' + (on ? ' on' : '');
      const b = document.createElement('button');
      b.type = 'button'; b.className = 'doc-tab-name'; b.setAttribute('role', 'tab');
      b.setAttribute('aria-selected', String(on));
      b.title = t.path || t.name; b.textContent = t.name;
      const ext = (/\.([a-z0-9]+)$/i.exec(t.name || '') || [])[1];
      if (ext) b.dataset.ext = ext.toLowerCase().slice(0, 4);
      b.onclick = () => { if (!on) { this.doc = t; this.openPane(); } };
      const x = document.createElement('button');
      x.type = 'button'; x.className = 'doc-tab-x'; x.textContent = '×';
      x.title = x.ariaLabel = T('office.close');
      x.onclick = () => this.closeTab(t);
      tab.append(b, x);
      return tab;
    }));
    document.querySelector('#docPane')?.classList.toggle('has-tabs', this.tabs.length > 1);
    // L'activa sempre a la vista: amb quatre o més es quedava tallada sota
    // els botons de la capçalera (F3).
    bar.querySelector('.doc-tab.on')?.scrollIntoView?.({ inline: 'nearest', block: 'nearest' });
  },
  closeTab(t) {
    const k = this.tabKey(t);
    this.tabs = this.tabs.filter(x => this.tabKey(x) !== k);
    if (this.tabKey(this.doc) !== k) { this.paintTabs(); return; }
    const next = this.tabs[this.tabs.length - 1];
    if (!next) { this.close(); return; }
    this.doc = next; this.openPane();
  },
  close() {
    this._slidesObs?.disconnect();
    this._fitObs?.disconnect();
    if (this._imgUrl) { URL.revokeObjectURL(this._imgUrl); this._imgUrl = null; }
    this.tabs = [];
    this.paintTabs();
    this.restore();
    $('docPane').hidden = true;
    document.body.classList.remove('doc-open');
    $('docPane')?.classList.remove('doc-text-file');
    const fulls = $('docSheets');
    if (fulls) { fulls.hidden = true; fulls.innerHTML = ''; }
  },
  open(id) {
    const d = this.recent.find(r => r.id === id); if (!d) return;
    this.doc = d; this.read().then(() => this.openPane());
  },
  async openTextFile(path,line,end) {
    // Un document o una imatge del projecte (l'informe.docx que ha fet
    // l'agent) es veu fidel a la subfinestra, com un d'Office pujat: abans
    // sortia «Fitxer binari». Els bytes, de /api/file?raw=1.
    const ext = ((/\.([a-z0-9]+)$/i.exec(path) || [])[1] || '').toLowerCase();
    const kind = PROJECT_KINDS[ext];
    if(!kind && window.gregalCode)return window.gregalCode.open(path,line,end);
    if (kind) {
      this.doc = { kind, name: path.split(/[\\/]/).pop() || path, ext, path, project: true, text: '', view: 'vista' };
      this.openPane();
      return;
    }
    try {
      const r = await G().api('/api/file?path=' + encodeURIComponent(path));
      if (!r.ok) throw new Error(await r.text());
      const file = await r.json();
      if (file.binary || file.too_big) throw new Error(T(file.binary ? 'office.binaryFile' : 'office.displayTooLarge'));
      this.doc = { kind: 'text', name: path.split(/[\\/]/).pop() || path, path, text: String(file.content || ''), view: 'text' };
      this.openPane();
    } catch (e) { G().sys(message('office.openFailed', { error: e.message })); }
  },
  // Vista HTML del text extret: seccions ([FULL]/- Diapo N -), titulars
  // ([Heading1]/[Títol]) i taules (files amb " | "). Tot escapant HTML.
  preview(text) {
    const lines = String(text || '').split('\n');
    let html = '', table = [];
    const flushTable = () => {
      if (!table.length) return;
      html += '<table class="doc-table"><tbody>';
      table.forEach(cells => {
        html += '<tr>' + cells.map(c => '<td>' + esc(c) + '</td>').join('') + '</tr>';
      });
      html += '</tbody></table>';
      table = [];
    };
    lines.forEach(raw => {
      const l = raw.replace(/\s+$/, '');
      if (!l.trim()) { flushTable(); return; }
      let m;
      if ((m = l.match(/^\[(FULL[^\]]*)\]\s*(.*)$/)) || (m = l.match(/^-\s*(Diapo\s+\d+)\s*-?\s*(.*)$/))) {
        flushTable();
        html += '<h4 class="doc-sec">' + esc(m[1]) + (m[2] ? ' · ' + esc(m[2]) : '') + '</h4>';
      } else if ((m = l.match(/^\[([^\]]+)\]\s*(.*)$/))) {
        flushTable();
        if (/head|títol|titol|title/i.test(m[1])) html += '<h3>' + esc(m[2] || m[1]) + '</h3>';
        else html += '<p>' + esc(l) + '</p>';
      } else if (l.includes(' | ')) {
        table.push(l.split(' | ').slice(0, 20));
      } else {
        flushTable();
        html += '<p>' + esc(l) + '</p>';
      }
    });
    flushTable();
    return html || '<p class="off-open">' + esc(T('office.noReadableText')) + '</p>';
  },
  // openApp obre el document amb el Word/Excel/PowerPoint de debò (només
  // desktop: el fitxer és al servidor local). Mentre sigui obert, Windows
  // bloqueja l'escriptura: cal tancar-lo per tornar a editar.
  async openApp() {
    if (!this.doc) return;
    try {
      const r = await G().api('/api/office/open', { method: 'POST', body: JSON.stringify({ id: this.doc.id }) });
      if (!r.ok) { this.msgPane(await r.text()); return; }
      const d = await r.json();
      this.msgPane((d.result || T('office.opened')) + '.');
      G().activityItem('office', message('office.openFile', { name: this.doc.name }), T('office.associatedApp'), 'ok');
    } catch (e) { this.msgPane(String(e.message || e)); }
  },
  // ask envia la petició a l'agent amb el document adjunt (@ruta): el
  // servidor n'adjunta el text al prompt i l'agent hi pot escriure amb
  // office_edit. La subfinestra es queda oberta: veus el document mentre
  // l'agent treballa i es rellegeix quan acaba. Si el tens obert al Word,
  // l'edició fallarà bloquejada: tanca'l primer.
  ask(text) {
    text = (text || '').trim();
    if (!text || !this.doc) return;
    if (text.includes('___')) { this.msgPane(T('office.fillPlaceholders')); return; }
    G().setView('agent');
    const input = $('in');
    input.value = text + ' @' + this.doc.path;
    $('docAsk').value = '';
    $('send').click();
    this.msgPane(T('office.requested'));
  },
  msgPane(t) { const el = $('docMsg'); el.textContent = t || ''; if (t) setTimeout(() => { if (el.textContent === t) el.textContent = ''; }, 6000); },
  // refresh es crida quan acaba un torn: si l'agent ha tocat el document, es
  // veu de seguida.
  async refresh() {
    window.gregalCode?.refresh();
    if (!this.doc || $('docPane').hidden) return;
    const before = this.doc.text;
    // Un fitxer del projecte (sense id d'Office) es torna a llegir del disc:
    // read() el donava per «caducat» en acabar cada torn.
    if (this.doc.kind === 'text' && this.doc.path) {
      try {
        const r = await G().api('/api/file?path=' + encodeURIComponent(this.doc.path));
        const f = r.ok ? await r.json() : null;
        if (f && !f.binary && !f.too_big) this.doc.text = String(f.content || '');
      } catch (e) { /* es queda el que hi havia */ }
    } else await this.read();
    this.paintDoc();
    if (this.doc.text !== before) this.msgPane(T('office.updated'));
  },
  async download() {
    if (!this.doc) return;
    try {
      const r = await G().api('/api/office/download?id=' + encodeURIComponent(this.doc.id));
      if (!r.ok) { this.msgPane(await r.text()); return; }
      const blob = await r.blob();
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob); a.download = this.doc.name || 'document';
      document.body.appendChild(a); a.click(); a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 5000);
      this.msgPane(T('office.downloaded'));
    } catch (e) { this.msgPane(String(e.message || e)); }
  },
  renderRecent() {
    const el = $('offRecent'); if (!el) return;
    if (!this.recent.length) { el.innerHTML = '<div class="activity-empty">' + T('office.buit') + '</div>'; return; }
    el.innerHTML = this.recent.map(d =>
      '<button type="button" class="off-row" data-id="' + esc(d.id) + '"><span class="off-kind">' + esc(KIND_LABEL[d.kind] || d.kind) + '</span><b>' + esc(d.name) + '</b><span class="off-open">' + esc(T('office.open')) + ' ›</span></button>').join('');
    el.querySelectorAll('.off-row').forEach(b => b.onclick = () => this.open(b.dataset.id));
  },
};
