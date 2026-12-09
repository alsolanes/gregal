// Vista d'una presentació viva (gdocs kind deck): una diapositiva 16:9 per
// bloc, pintada a partir dels seus camps, i els events `block` aplicats al
// seu lloc. Un clic en una diapositiva n'obre el formulari del layout; les
// regles d'edició i de conflicte són les de doc-view.js. La referència és el
// pptx exportat: aquí només cal reconèixer-hi el layout.
// Com a PowerPoint, cada element (títol, text, columnes, xifra, imatge,
// gràfic) es pot arrossegar i, des de les vores, redimensionar: la caixa
// es desa a slide.boxes en fraccions de la diapositiva, i el pptx la fa
// servir tal qual. Les imatges es pugen des del disc, s'enganxen o
// s'arrosseguen a la diapositiva o al formulari.
// UMD: window.gregalDeckView al navegador, require() als tests de Node.
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.gregalDeckView = api;
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';

  const LAYOUTS = {
    title: ['Portada', 'Title'], section: ['Secció', 'Section'], content: ['Contingut', 'Content'],
    two_columns: ['Dues columnes', 'Two columns'], comparison: ['Comparació', 'Comparison'],
    big_number: ['Xifra gran', 'Big number'], image: ['Imatge', 'Image'], title_only: ['Només títol', 'Title only'],
    blank: ['En blanc', 'Blank'], closing: ['Tancament', 'Closing'],
  };
  const COLS = ['title', 'left_title', 'left', 'right_title', 'right'];
  // Els camps que el formulari ensenya per a cada layout, com els fa servir
  // el constructor (ooxml.buildSlide); les notes hi són sempre.
  const FIELDS = {
    title: ['title', 'subtitle'], section: ['title', 'subtitle'], closing: ['title', 'subtitle'],
    content: ['title', 'body', 'bullets', 'image'], two_columns: COLS, comparison: COLS,
    big_number: ['title', 'number', 'caption'], image: ['title', 'image', 'body'], title_only: ['title', 'image'], blank: ['image'],
  };
  const LABELS = {
    title: ['Títol', 'Title'], subtitle: ['Subtítol', 'Subtitle'], body: ['Text', 'Text'],
    bullets: ['Punts, un per línia', 'Bullets, one per line'], left_title: ["Títol de l'esquerra", 'Left heading'],
    left: ['Columna esquerra', 'Left column'], right_title: ['Títol de la dreta', 'Right heading'],
    right: ['Columna dreta', 'Right column'], number: ['Xifra', 'Number'], caption: ['Peu', 'Caption'],
    image: ['Imatge (puja-la, enganxa-la o arrossega-la aquí; o una URL)', 'Image (upload, paste or drop it here; or a URL)'],
    notes: ['Notes del presentador', 'Speaker notes'],
  };
  const LONG = ['body', 'bullets', 'left', 'right', 'notes'];

  const esc = s => String(s ?? '').replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
  // docImage torna el nom d'una imatge de la carpeta del document
  // (images/<nom>), o null, com imageName de doc-view.js.
  const docImage = src => /^images\/([^/\\:]+)$/.exec(src || '')?.[1].replace(/^\.\.?$/, '') || null;
  // imageFiles són les imatges que el constructor sap posar d'una llista
  // de fitxers (un drop, un paste o un <input type=file>).
  const imageFiles = list => [...(list || [])].filter(f => /^image\/(png|jpeg|gif)$/.test(f.type || ''));

  const clamp = (v, lo, hi) => Math.min(Math.max(v, lo), hi);
  const round = v => Math.round(v * 10000) / 10000;
  const MIN = 0.03; // la caixa més petita, en fracció de la diapositiva
  // moveBox mou (mode '') o redimensiona des de les vores (n, s, e, w i
  // les cantonades, com 'se') la caixa b; dx i dy són fraccions de la
  // diapositiva. La caixa no surt mai de la diapositiva. En moure, el
  // centre s'enganxa al centre de la diapositiva i les vores als marges.
  function moveBox(b, dx, dy, mode) {
    let { x, y, w, h } = b;
    if (!mode) {
      x = clamp(x + dx, 0, 1 - w);
      y = clamp(y + dy, 0, 1 - h);
      const snap = (v, size) => {
        for (const t of [0.5 - size / 2, 0.05, 0.95 - size]) if (Math.abs(v - t) < 0.01) return t;
        return v;
      };
      x = clamp(snap(x, w), 0, 1 - w);
      y = clamp(snap(y, h), 0, 1 - h);
    } else {
      if (mode.includes('e')) w = clamp(w + dx, MIN, 1 - x);
      if (mode.includes('s')) h = clamp(h + dy, MIN, 1 - y);
      if (mode.includes('w')) { const nx = clamp(x + dx, 0, x + w - MIN); w += x - nx; x = nx; }
      if (mode.includes('n')) { const ny = clamp(y + dy, 0, y + h - MIN); h += y - ny; y = ny; }
    }
    return { x: round(x), y: round(y), w: round(w), h: round(h) };
  }
  // boxOf és el rectangle r (getBoundingClientRect) en fraccions de la diapositiva S.
  function boxOf(r, S) {
    const x = clamp((r.left - S.left) / S.width, 0, 1 - MIN), y = clamp((r.top - S.top) / S.height, 0, 1 - MIN);
    return { x: round(x), y: round(y), w: round(clamp(r.width / S.width, MIN, 1 - x)), h: round(clamp(r.height / S.height, MIN, 1 - y)) };
  }
  // edgeAt diu per quina vora del rectangle r s'agafa l'element ('' = pel mig).
  function edgeAt(px, py, r) {
    const e = Math.min(8, r.width / 4, r.height / 4);
    let m = '';
    if (py - r.top < e) m += 'n';
    else if (r.bottom - py < e) m += 's';
    if (px - r.left < e) m += 'w';
    else if (r.right - px < e) m += 'e';
    return m;
  }
  const CURSOR = { n: 'ns-resize', s: 'ns-resize', e: 'ew-resize', w: 'ew-resize', ne: 'nesw-resize', sw: 'nesw-resize', nw: 'nwse-resize', se: 'nwse-resize' };
  const pct = v => round(Number(v) * 100) + '%';
  const boxStyle = b => ({ left: pct(b.x), top: pct(b.y), width: pct(b.w), height: pct(b.h) });

  // slideHTML dibuixa una diapositiva; render passa markdown a HTML. Cada
  // element que es pot moure porta data-box amb el seu rol (els de
  // ooxml.SlideBoxRoles) i, si la persona l'ha col·locat, la seva caixa.
  function slideHTML(s, render) {
    const boxes = s.boxes || {};
    const md = x => (x ? render(x) : '');
    const at = (role, tag, cls, inner) => {
      const b = boxes[role];
      const c = [cls, b && 'slide-box'].filter(Boolean).join(' ');
      const st = b ? ' style="' + Object.entries(boxStyle(b)).map(([k, v]) => k + ':' + v).join(';') + '"' : '';
      return '<' + tag + ' data-box="' + role + '"' + (c ? ' class="' + c + '"' : '') + st + '>' + inner + '</' + tag + '>';
    };
    // slot deixa el lloc d'una columna moguda a mà, perquè l'altra no s'hi posi.
    const slot = (role, html) => (boxes[role] ? '<div></div>' + html : html);
    const title = s.title ? at('title', 'h2', '', esc(s.title)) : '';
    const bodyInner = md(s.body) + (s.bullets?.length ? '<ul>' + s.bullets.map(b => '<li>' + esc(b.trim()) + '</li>').join('') + '</ul>' : '');
    const body = () => (bodyInner ? at('body', 'div', '', bodyInner) : '');
    const col = (role, h, x) => at(role, 'div', '', (h ? '<h3>' + esc(h) + '</h3>' : '') + md(x));
    // Una imatge de la carpeta del document es carrega després (data-doc-image),
    // amb la sessió; una URL http, tal qual; qualsevol altra ruta, pel nom.
    const img = src => (docImage(src) ? '<img alt="" draggable="false" data-doc-image="' + esc(src) + '">'
      : /^https?:\/\//.test(src) ? '<img alt="" draggable="false" src="' + esc(src) + '">' : '<p>' + esc(src) + '</p>');
    const picture = () => (s.image ? at('image', 'div', 'slide-pic', img(s.image)) : '');
    const table = () => '<table>' + s.table.map((r, i) => '<tr>' + r.map(c => (i ? '<td>' : '<th>') + esc(c) + (i ? '</td>' : '</th>')).join('') + '</tr>').join('') + '</table>';
    // visual és el que el pptx posa a l'espai del contingut: un gràfic, una taula o una imatge.
    const visual = () => (s.chart ? at('visual', 'div', 'slide-chart', esc(s.chart.title || s.chart.type))
      : s.table?.length ? at('visual', 'div', 'slide-table', table()) : picture());
    let inner;
    switch (s.layout) {
      case 'title': case 'section': case 'closing':
        inner = title + (s.subtitle || s.body ? at('subtitle', 'p', '', esc(s.subtitle || s.body)) : '');
        break;
      case 'two_columns': case 'comparison': {
        const right = s.right || s.right_title || !(s.chart || s.table?.length || s.image) ? slot('right', col('right', s.right_title, s.right)) : slot(s.chart || s.table?.length ? 'visual' : 'image', visual());
        inner = title + '<div class="slide-cols">' + slot('left', col('left', s.left_title, s.left)) + right + '</div>';
        break;
      }
      case 'big_number':
        inner = title + at('number', 'div', 'slide-number', esc(s.number)) + (s.caption ? at('caption', 'p', '', esc(s.caption)) : '');
        break;
      case 'image': {
        // Com el layout del pptx: la imatge a l'esquerra i el text al costat.
        const pic = s.image ? slot('image', picture()) : s.chart || s.table?.length ? slot('visual', visual()) : '';
        inner = title + '<div class="slide-cols">' + (pic || '<div></div>') + (bodyInner ? slot('body', body()) : '<div></div>') + '</div>';
        break;
      }
      default:
        inner = title + body() + visual();
    }
    return '<div class="slide slide-' + esc(s.layout) + '">' + inner + '</div>';
  }

  // view pinta la presentació doc dins box. edit desa els canvis com a
  // doc-view.js: put(id, slide, base), post(after, slide) i del(id, base)
  // tornen {status, body}; tx(ca, en) tria l'idioma i error(msg) diu els
  // errors que no són un 409. upload(file) puja una imatge ({status, body:
  // {path}}) i image(nom) és la promesa de l'URL d'una imatge del document.
  function view(box, doc, render, edit) {
    const D = box.ownerDocument, tx = edit.tx;
    const el = (tag, cls, text) => {
      const e = D.createElement(tag);
      if (cls) e.className = cls;
      if (text !== undefined) e.textContent = text;
      return e;
    };
    const list = el('div', 'deck-slides');
    const els = new Map();
    const slides = new Map(); // id → {slide, version}: l'últim que se'n sap
    const base = doc.version;
    let version = doc.version, editing = null, current = '', dragged = null;
    // images posa a les <img> d'una imatge del document l'URL que en dona edit.image.
    const images = e => {
      for (const img of e.querySelectorAll?.('img[data-doc-image]') || []) {
        const name = docImage(img.dataset.docImage);
        if (name && edit.image) edit.image(name).then(url => { img.src = url; }, err => edit.error(err.message || String(err)));
      }
    };
    const paint = (e, id) => { e.innerHTML = slideHTML(slides.get(id).slide, render); images(e); };
    const repaint = id => { const e = els.get(id); if (e && slides.has(id) && editing?.el !== e) paint(e, id); };
    const make = b => {
      const e = el('div', 'doc-block deck-slide');
      e.dataset.id = b.id;
      // Es pot triar amb el teclat, i llavors s'hi pot enganxar una imatge.
      e.tabIndex = 0;
      slides.set(b.id, { slide: b.slide || {}, version: b.version });
      paint(e, b.id);
      // El clic d'un botó del formulari (Cancel·la) arriba aquí quan ja s'ha
      // tancat: no l'ha de tornar a obrir. Un enllaç tampoc, ni el clic que
      // acaba d'arrossegar un element.
      e.onclick = ev => {
        if (dragged?.el === e && Date.now() - dragged.at < 500) { dragged = null; return; }
        if (editing?.el === e || ev.target?.closest?.('form, a')) return;
        if (!editing) return open(b.id);
        return leave().then(ok => { if (ok) open(b.id); });
      };
      e.onkeydown = ev => {
        if ((ev.key === 'Enter' || ev.key === ' ') && ev.target === e) { ev.preventDefault(); e.onclick(ev); }
      };
      e.onpointerdown = ev => grab(ev, b.id, e);
      e.onpointermove = ev => hover(ev, e);
      e.ondragover = ev => { if (ev.dataTransfer?.types?.includes?.('Files')) ev.preventDefault(); };
      e.ondrop = ev => {
        const files = imageFiles(ev.dataTransfer?.files);
        if (!files.length || editing?.el === e) return;
        ev.preventDefault();
        addImage(b.id, files[0]);
      };
      e.onpaste = ev => {
        const files = imageFiles(ev.clipboardData?.files);
        if (!files.length || editing?.el === e) return;
        ev.preventDefault();
        addImage(b.id, files[0]);
      };
      els.set(b.id, e);
      return e;
    };
    const empty = el('p', 'deck-empty', tx('Encara no hi ha cap diapositiva.', 'No slides yet.'));
    let emptyShown = false;
    const syncEmpty = () => {
      if (!els.size === emptyShown) return;
      emptyShown = !els.size;
      if (emptyShown) list.append(empty);
      else empty.remove();
    };
    list.replaceChildren(...doc.blocks.map(make));
    syncEmpty();

    // La barra de «Diapositiva nova»: el layout es tria d'una llista. «Imatge»
    // fa una diapositiva nova amb una imatge del disc; una imatge
    // arrossegada a la barra, també.
    const bar = el('div', 'deck-add');
    const pick = el('select');
    pick.setAttribute('aria-label', tx('Layout de la diapositiva nova', 'Layout of the new slide'));
    for (const [k, [ca, en]] of Object.entries(LAYOUTS)) {
      const o = el('option', '', tx(ca, en));
      o.value = k;
      pick.append(o);
    }
    pick.value = 'content';
    const add = el('button', '', tx('Diapositiva nova', 'New slide'));
    add.type = 'button';
    add.onclick = () => insert(pick.value);
    const file = el('input');
    Object.assign(file, { type: 'file', accept: 'image/png,image/jpeg,image/gif', hidden: true });
    file.onchange = () => {
      const f = imageFiles(file.files)[0];
      file.value = '';
      if (f) addImage('', f);
    };
    const addPic = el('button', 'deck-add-image', tx('Imatge', 'Image'));
    addPic.type = 'button';
    addPic.title = tx('Diapositiva nova amb una imatge del disc', 'New slide with an image from disk');
    addPic.onclick = () => file.click();
    bar.ondragover = ev => { if (ev.dataTransfer?.types?.includes?.('Files')) ev.preventDefault(); };
    bar.ondrop = ev => {
      const files = imageFiles(ev.dataTransfer?.files);
      if (!files.length) return;
      ev.preventDefault();
      addImage('', files[0]);
    };
    bar.append(pick, add, addPic, file);
    box.replaceChildren(list, bar);

    // read és la diapositiva del formulari: els camps que no s'hi veuen
    // (un gràfic, una taula, les caixes) es queden com eren, menys les
    // caixes si la persona ha tornat al layout.
    function read(me) {
      const s = { ...me.slide, layout: me.layout };
      for (const [k, f] of Object.entries(me.fields)) {
        const lines = f.value.split('\n').map(x => x.trimEnd()).filter(x => x.trim());
        const v = f.value.trim();
        if (k === 'bullets' ? lines.length : v) s[k] = k === 'bullets' ? lines : v;
        else delete s[k];
      }
      if (me.reset) delete s.boxes;
      return s;
    }

    function open(id) {
      if (editing && !editing.saving) close(editing);
      current = id;
      const e = els.get(id), slide = slides.get(id).slide;
      const me = { id, el: e, slide, layout: slide.layout, base: slides.get(id).version, fields: {}, conflict: false, saving: false, reset: false };
      const form = el('form', 'deck-form');
      const layout = el('select');
      for (const [k, [ca, en]] of Object.entries(LAYOUTS)) {
        const o = el('option', '', tx(ca, en));
        o.value = k;
        layout.append(o);
      }
      layout.value = slide.layout;
      const pickLabel = el('label', '', tx('Layout', 'Layout'));
      pickLabel.append(layout);
      const btn = (text, fn) => { const b = el('button', '', text); b.type = 'button'; b.onclick = fn; return b; };
      const row = el('div', 'deck-form-buttons');
      row.append(btn(tx('Desa', 'Save'), () => save(me)), btn(tx('Cancel·la', 'Cancel'), () => close(me)));
      // Si s'han mogut elements, es pot tornar a les posicions del layout.
      if (slide.boxes && Object.keys(slide.boxes).length) {
        const reset = btn(tx('Torna a les posicions del layout', 'Reset positions'), () => { me.reset = true; reset.remove(); });
        row.append(reset);
      }
      row.append(btn(tx('Esborra la diapositiva', 'Delete slide'), () => remove(me)));
      form.append(pickLabel, row);
      // fill posa els camps del layout triat; el que s'hi ha escrit es
      // queda en els camps que el nou layout també té. La imatge porta el
      // botó de pujar-ne una del disc.
      const fill = () => {
        const old = me.fields;
        for (const f of Object.values(old)) (f.closest?.('label') || f.parentNode).remove();
        me.fields = {};
        for (const k of [...(FIELDS[me.layout] || []), 'notes']) {
          const label = el('label', '', tx(...LABELS[k]));
          const f = el(LONG.includes(k) ? 'textarea' : 'input');
          f.value = old[k] ? old[k].value : k === 'bullets' ? (me.slide.bullets || []).join('\n') : me.slide[k] || '';
          if (LONG.includes(k)) f.rows = f.value.split('\n').length + 1;
          if (k === 'image') {
            const up = el('input');
            Object.assign(up, { type: 'file', accept: 'image/png,image/jpeg,image/gif', hidden: true });
            up.onchange = () => {
              const file = imageFiles(up.files)[0];
              up.value = '';
              if (file) formImage(me, file);
            };
            const line = el('span', 'deck-image-field');
            line.append(f, btn(tx('Puja una imatge…', 'Upload an image…'), () => up.click()), up);
            label.append(line);
          } else label.append(f);
          form.insertBefore(label, row);
          me.fields[k] = f;
        }
      };
      me.relayout = v => { me.layout = layout.value = v; fill(); };
      layout.onchange = () => { me.layout = layout.value; fill(); };
      fill();
      form.onsubmit = ev => { ev.preventDefault(); save(me); };
      // Una imatge enganxada o arrossegada al formulari va al camp de la imatge.
      const take = list => {
        const files = imageFiles(list);
        if (files.length) formImage(me, files[0]);
        return files.length > 0;
      };
      form.onpaste = ev => { if (take(ev.clipboardData?.files)) ev.preventDefault(); };
      form.ondragover = ev => { if (ev.dataTransfer?.types?.includes?.('Files')) ev.preventDefault(); };
      form.ondrop = ev => { if (take(ev.dataTransfer?.files)) ev.preventDefault(); };
      me.form = form;
      me.opened = JSON.stringify(read(me));
      e.innerHTML = '';
      e.append(form);
      editing = me;
      Object.values(me.fields)[0]?.focus();
      return me;
    }

    // upload puja una imatge i en torna la ruta (images/<nom>), o null.
    async function upload(f) {
      let r;
      try {
        r = await edit.upload(f);
      } catch (err) {
        edit.error(err.message || String(err));
        return null;
      }
      if (r.status !== 200) { edit.error(r.body.error || String(r.status)); return null; }
      return r.body.path;
    }

    // formImage posa una imatge pujada al camp del formulari; un layout que
    // no té imatge passa a ser el d'imatge.
    async function formImage(me, f) {
      const path = await upload(f);
      if (!path || editing !== me) return;
      if (!me.fields.image) me.relayout('image');
      me.fields.image.value = path;
    }

    function close(me) {
      if (editing === me) editing = null;
      if (slides.has(me.id)) paint(me.el, me.id);
      else { me.el.remove(); els.delete(me.id); }
      syncEmpty();
    }

    // send fa una crida de l'editor; done rep la resposta d'un 200, i
    // failed, si hi és, encapçala els errors.
    async function send(me, call, done, failed) {
      if (me.saving) return;
      me.saving = true;
      const fail = m => edit.error(failed ? failed + ': ' + m : m);
      let r;
      try {
        r = await call();
      } catch (err) {
        // El formulari es queda com està per tornar-ho a provar.
        fail(err.message || String(err));
        return;
      } finally {
        me.saving = false;
      }
      if (r.status === 409) { conflict(me, r.body.block); return; }
      if (r.status !== 200) { fail(r.body.error || String(r.status)); return; }
      done(r.body);
      close(me);
    }

    function save(me) {
      const s = read(me);
      // Sense tocar no es desa: el que s'ha obert pot ser més vell que el de l'agent.
      if (!me.conflict && JSON.stringify(s) === me.opened) { close(me); return Promise.resolve(); }
      return send(me, () => edit.put(me.id, s, me.base), b => slides.set(me.id, { slide: b.block.slide, version: b.block.version }));
    }

    function remove(me) {
      return send(me, () => edit.del(me.id, me.base), () => { slides.delete(me.id); if (current === me.id) current = ''; },
        tx("No s'ha pogut esborrar la diapositiva", 'Could not delete the slide'));
    }

    // leave deixa el formulari obert per anar a una altra diapositiva: el
    // que s'hi ha escrit es desa abans. Després d'un 409 s'hi queda, perquè
    // la persona triï entre desar-lo (trepitja l'agent) i cancel·lar-lo.
    async function leave() {
      const me = editing;
      if (!me || me.saving) return true;
      if (me.conflict) { Object.values(me.fields)[0]?.focus(); return false; }
      await save(me);
      return editing !== me;
    }

    // conflict ensenya la diapositiva d'ara a sobre del formulari, que es
    // queda amb el que la persona hi ha escrit; desar-lo la trepitja.
    function conflict(me, b) {
      slides.set(me.id, { slide: b.slide, version: b.version });
      me.slide = b.slide;
      me.base = b.version;
      me.conflict = true;
      me.notice ||= el('div', 'doc-conflict');
      me.notice.innerHTML = '<p>' + esc(tx("L'agent ha canviat aquesta diapositiva", 'The agent changed this slide')) + '</p>' + slideHTML(b.slide, render);
      images(me.notice);
      me.form.insertBefore(me.notice, me.form.firstChild);
    }

    // insert posa una diapositiva buida del layout (o la diapositiva
    // slide, sense formulari) després de l'actual (la darrera oberta, o la
    // darrera de totes) i n'obre el formulari.
    async function insert(layout, slide) {
      if (!(await leave())) return;
      const after = els.has(current) ? current : [...els.keys()].at(-1) || '';
      let r;
      try {
        r = await edit.post(after, slide || { layout });
      } catch (err) {
        edit.error(err.message || String(err));
        return;
      }
      if (r.status !== 200) { edit.error(r.body.error || String(r.status)); return; }
      let at = after;
      for (const b of r.body.blocks) {
        ctl.apply({ op: 'insert', block: b, after: at, version: r.body.version });
        at = b.id;
      }
      if (slide) current = at;
      else open(at);
    }

    // update desa un canvi d'una diapositiva fet sense formulari (una
    // caixa moguda, una imatge deixada a sobre): es veu de seguida i, si el
    // servidor no el vol, torna a ser el d'abans. Un 409 ensenya la de
    // l'agent. Els canvis d'una mateixa vista van un rere l'altre perquè
    // cadascun parteixi de la versió que ha deixat l'anterior.
    let queue = Promise.resolve();
    function update(id, change, failed) {
      queue = queue.then(async () => {
        const cur = slides.get(id);
        if (!cur) return;
        const slide = change(cur.slide);
        slides.set(id, { slide, version: cur.version });
        repaint(id);
        let r;
        try {
          r = await edit.put(id, slide, cur.version);
        } catch (err) {
          r = { status: 0, body: { error: err.message || String(err) } };
        }
        if (r.status === 200 || r.status === 409) {
          slides.set(id, { slide: r.body.block.slide || {}, version: r.body.block.version });
          if (r.status === 409) edit.error(tx("L'agent havia canviat aquesta diapositiva: torna-ho a fer", 'The agent had changed this slide: do it again'));
        } else {
          if (slides.get(id)?.slide === slide) slides.set(id, cur);
          edit.error(failed + ': ' + (r.body.error || r.status));
        }
        repaint(id);
      });
      return queue;
    }

    // place desa la caixa b (fraccions de la diapositiva) de l'element role.
    function place(id, role, b) {
      return update(id, s => ({ ...s, boxes: { ...(s.boxes || {}), [role]: b } }),
        tx("No s'ha pogut moure l'element", 'Could not move the element'));
    }

    // addImage puja f i la posa a la diapositiva id si el seu layout té
    // imatge; si no (o sense id), fa una diapositiva d'imatge nova després.
    async function addImage(id, f) {
      const path = await upload(f);
      if (!path) return;
      const cur = slides.get(id);
      if (cur && FIELDS[cur.slide.layout]?.includes('image')) {
        return update(id, s => ({ ...s, image: path }), tx("No s'ha pogut posar la imatge", 'Could not add the image'));
      }
      if (cur) current = id;
      return insert('image', { layout: 'image', image: path });
    }

    // grab agafa l'element de la diapositiva on es prem: arrossegar-lo pel
    // mig el mou, i per una vora el redimensiona. Un clic sense moure's obre
    // el formulari com sempre.
    function grab(ev, id, e) {
      if (ev.button !== 0 || editing?.el === e) return;
      const t = ev.target?.closest?.('[data-box]'), sl = e.querySelector?.('.slide');
      if (!t || !sl) return;
      const S = sl.getBoundingClientRect(), r = t.getBoundingClientRect();
      const mode = edgeAt(ev.clientX, ev.clientY, r), start = boxOf(r, S), x0 = ev.clientX, y0 = ev.clientY;
      let b = null;
      ev.preventDefault();
      e.setPointerCapture?.(ev.pointerId);
      e.onpointermove = m => {
        if (!b && Math.hypot(m.clientX - x0, m.clientY - y0) < 4) return;
        b = moveBox(start, (m.clientX - x0) / S.width, (m.clientY - y0) / S.height, mode);
        t.classList.add('slide-box', 'slide-moving');
        Object.assign(t.style, boxStyle(b));
      };
      e.onpointerup = e.onpointercancel = up => {
        e.onpointermove = m => hover(m, e);
        e.onpointerup = e.onpointercancel = null;
        if (!b) return;
        t.classList.remove('slide-moving');
        if (up.type === 'pointercancel') { repaint(id); return; }
        // El clic que ve de deixar-lo anar no obre el formulari.
        dragged = { el: e, at: Date.now() };
        place(id, t.dataset.box, b);
      };
    }

    // hover ensenya amb el cursor si l'element es mou o es redimensiona.
    function hover(ev, e) {
      const t = ev.target?.closest?.('[data-box]');
      e.style.cursor = !t || editing?.el === e ? '' : CURSOR[edgeAt(ev.clientX, ev.clientY, t.getBoundingClientRect())] || 'move';
    }

    const ctl = {
      get version() { return version; },
      get editing() { return editing; },
      open,
      place,
      addImage,
      save: () => editing && save(editing),
      cancel: () => editing && close(editing),
      // apply aplica un event `block` com doc-view.js: la diapositiva que la
      // persona edita no es repinta, el formulari es queda com està.
      apply(c) {
        if (c.version <= base) return false;
        version = Math.max(version, c.version);
        const id = c.block.id, e = els.get(id);
        const mine = editing?.id === id;
        if (c.op === 'insert' && !e) {
          const ref = c.after ? els.get(c.after)?.nextSibling : list.firstChild;
          list.insertBefore(make(c.block), ref || null);
        } else if (c.op === 'replace' && e) {
          slides.set(id, { slide: c.block.slide || {}, version: c.block.version });
          if (!mine) paint(e, id);
        } else if (c.op === 'delete' && e) {
          slides.delete(id);
          if (!mine) { e.remove(); els.delete(id); }
        }
        syncEmpty();
        return true;
      },
    };
    return ctl;
  }

  return { view, slideHTML, moveBox, boxOf, edgeAt, imageFiles, docImage };
});
