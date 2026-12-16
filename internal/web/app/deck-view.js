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
    hero: ['Imatge a tota la diapositiva', 'Full-bleed image'], quote: ['Cita', 'Quote'], steps: ['Passos', 'Steps'], cards: ['Targetes', 'Cards'],
  };
  // Les caixes on els layouts dibuixats (hero, quote, steps, cards) posen
  // cada element, en fraccions de la diapositiva: les mateixes que
  // ooxml.LayoutBoxes (un test de Go les compara).
  const LAYOUT_BOXES = {"hero":{"image":{"x":0,"y":0,"w":1,"h":1},"title":{"x":0.075,"y":0.4,"w":0.75,"h":0.32},"subtitle":{"x":0.075,"y":0.74,"w":0.75,"h":0.14}},"quote":{"title":{"x":0.0375,"y":0.06,"w":0.925,"h":0.1},"body":{"x":0.1,"y":0.16,"w":0.8,"h":0.52},"caption":{"x":0.1,"y":0.72,"w":0.8,"h":0.1}},"steps":{"title":{"x":0.0375,"y":0.0554,"w":0.925,"h":0.1458},"body":{"x":0.0375,"y":0.3,"w":0.925,"h":0.55}},"cards":{"title":{"x":0.0375,"y":0.0554,"w":0.925,"h":0.1458},"body":{"x":0.0375,"y":0.2275,"w":0.925,"h":0.6908}}};
  const COLS = ['title', 'left_title', 'left', 'right_title', 'right'];
  // Els camps que el formulari ensenya per a cada layout, com els fa servir
  // el constructor (ooxml.buildSlide); les notes hi són sempre.
  const FIELDS = {
    title: ['title', 'subtitle'], section: ['title', 'subtitle'], closing: ['title', 'subtitle'],
    content: ['title', 'body', 'bullets', 'image'], two_columns: COLS, comparison: COLS,
    big_number: ['title', 'number', 'caption'], image: ['title', 'image', 'body'], title_only: ['title', 'image'], blank: ['image'],
    hero: ['title', 'subtitle', 'image'], quote: ['title', 'body', 'caption'], steps: ['title', 'bullets'], cards: ['title', 'bullets'],
  };
  const LABELS = {
    title: ['Títol', 'Title'], subtitle: ['Subtítol', 'Subtitle'], body: ['Text', 'Text'],
    bullets: ['Punts, un per línia', 'Bullets, one per line'], left_title: ["Títol de l'esquerra", 'Left heading'],
    left: ['Columna esquerra', 'Left column'], right_title: ['Títol de la dreta', 'Right heading'],
    right: ['Columna dreta', 'Right column'], number: ['Xifra', 'Number'], caption: ['Peu', 'Caption'],
    image: ['Imatge (puja-la, enganxa-la o arrossega-la aquí; o una URL)', 'Image (upload, paste or drop it here; or a URL)'],
    notes: ['Notes del presentador', 'Speaker notes'],
    items: ['Un per línia: «Títol: text»', 'One per line: “Heading: text”'],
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
  function moveBox(b, dx, dy, mode, magnet = true) {
    let { x, y, w, h } = b;
    if (!mode) {
      x = clamp(x + dx, 0, 1 - w);
      y = clamp(y + dy, 0, 1 - h);
      const snap = (v, size) => {
        if (!magnet) return v;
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

  // ---------- colors, formes i gràfics ----------

  // Els colors amb nom del tema (ooxml.ThemeColors), amb els valors del
  // tema per defecte si el document no en té.
  const THEME = {
    primary: 'var(--deck-primary,#1F4E79)', dark: 'var(--deck-dark,#1F2A44)', accent: 'var(--deck-accent,#2E86AB)',
    accent2: 'var(--deck-accent2,#F18F01)', light: 'var(--deck-light,#EAF1F8)', text: 'var(--deck-text,#222222)',
    muted: 'var(--deck-muted,#6B7280)', white: '#FFFFFF', black: '#000000',
  };
  // color torna el CSS d'un color d'una forma o d'un fons (un nom del tema o
  // un hex RRGGBB), o '' si és «none», buit o no s'entén.
  function color(c, def) {
    c = String(c || def || '').trim();
    if (!c || c.toLowerCase() === 'none') return '';
    if (THEME[c.toLowerCase()]) return THEME[c.toLowerCase()];
    return /^#?[0-9a-f]{6}$/i.test(c) ? '#' + c.replace('#', '').toUpperCase() : '';
  }
  // Una diapositiva fa 960 punts d'ample (13,333"): 1 punt són 100/960 cqw,
  // i als SVG (1000 unitats per l'ample de la diapositiva), 1000/960.
  const CQW = 100 / 960, PT = 1000 / 960;
  const SLIDE_H = 562.5; // l'alçada de la diapositiva en unitats SVG (16:9)
  const num = v => Math.round(v * 100) / 100;

  // shapeHTML dibuixa la forma i de la diapositiva com ooxml.addShapes: la
  // mateixa geometria preset (rect, roundRect, ellipse, rightArrow, line).
  function shapeHTML(sh, i, render) {
    const W = num(sh.w * 1000), H = num(sh.h * SLIDE_H);
    const st = boxStyle(sh);
    let css = Object.entries(st).map(([k, v]) => k + ':' + v).join(';');
    if (sh.rotate) css += ';transform:rotate(' + Number(sh.rotate) + 'deg)';
    let svg;
    if (sh.type === 'line') {
      // Un SVG sense alçada (o amplada) no es pinta: una línia recta en té 1px.
      const [y1, y2] = !Number(sh.h) ? ['0', '0'] : sh.flip ? ['100%', '0'] : ['0', '100%'];
      const x2 = Number(sh.w) ? '100%' : '0';
      svg = '<svg class="slide-shape-svg" aria-hidden="true"><line x1="0" y1="' + y1 + '" x2="' + x2 + '" y2="' + y2 + '" style="stroke:' + (color(sh.line, 'dark') || 'transparent') + ';stroke-width:' + num(2 * CQW * 1000) / 1000 + 'cqw"/></svg>';
    } else {
      const fill = color(sh.fill, 'accent') || 'none', line = color(sh.line);
      const paint = ' style="fill:' + fill + ';stroke:' + (line || 'none') + ';stroke-width:' + num(PT) + '"';
      let g;
      if (sh.type === 'ellipse') g = '<ellipse cx="' + W / 2 + '" cy="' + H / 2 + '" rx="' + W / 2 + '" ry="' + H / 2 + '"' + paint + '/>';
      else if (sh.type === 'arrow') {
        // rightArrow: el tronc fa mitja alçada i la punta, mig costat curt.
        const hl = Math.min(W, H) / 2, a = H / 4, b = H * 3 / 4, x = num(W - hl);
        g = '<polygon points="0,' + a + ' ' + x + ',' + a + ' ' + x + ',0 ' + W + ',' + H / 2 + ' ' + x + ',' + H + ' ' + x + ',' + b + ' 0,' + b + '"' + paint + '/>';
      } else {
        const r = sh.type === 'rounded' ? num(Math.min(W, H) * 0.16667) : 0;
        g = '<rect width="' + W + '" height="' + H + '" rx="' + r + '"' + paint + '/>';
      }
      svg = '<svg class="slide-shape-svg" viewBox="0 0 ' + W + ' ' + H + '" preserveAspectRatio="none" aria-hidden="true">' + g + '</svg>';
      if (sh.text) {
        const tc = color(sh.color) || (fill === 'none' ? THEME.text : '#FFFFFF');
        svg += '<div class="slide-shape-text" style="color:' + tc + '">' + render(sh.text) + '</div>';
      }
    }
    return '<div data-box="shape:' + i + '" class="slide-box slide-shape slide-shape-' + esc(sh.type) + '" style="' + esc(css) + '">' + svg + '</div>';
  }

  // fmtNumber fa la funció que escriu un valor d'un gràfic amb el format
  // numèric d'Excel de num_format (prou per a «0», «0.0», «#,##0», «0%»,
  // «#,##0 "€"»…); sense format, com «General».
  function fmtNumber(code) {
    if (!code || /^general$/i.test(code)) return v => v.toLocaleString(undefined, { useGrouping: false, maximumFractionDigits: 6 });
    code = String(code).split(';')[0];
    const m = /[#0][#0,]*(\.[#0]+)?/.exec(code.replace(/"[^"]*"/g, x => ' '.repeat(x.length)));
    if (!m) return v => String(v);
    const lit = x => x.replace(/["\\]/g, '');
    const pre = lit(code.slice(0, m.index)), post = lit(code.slice(m.index + m[0].length));
    const dec = m[1] ? m[1].length - 1 : 0, pct = post.includes('%');
    return v => pre + (pct ? v * 100 : v).toLocaleString(undefined, { useGrouping: m[0].includes(','), minimumFractionDigits: dec, maximumFractionDigits: dec }) + post;
  }
  // niceScale tria l'escala de l'eix de valors com l'automàtica d'Office:
  // des del zero, un 5% d'aire més enllà de les dades i un pas rodó per a
  // unes n divisions.
  function niceScale(lo, hi, n = 5) {
    lo = Math.min(0, lo);
    hi = Math.max(0, hi);
    if (hi === lo) hi = lo + 1;
    const air = (hi - lo) * 0.05;
    if (hi > 0) hi += air;
    if (lo < 0) lo -= air;
    const rough = (hi - lo) / n, mag = Math.pow(10, Math.floor(Math.log10(rough))), f = rough / mag;
    const step = (f < 1.5 ? 1 : f < 3 ? 2 : f < 7 ? 5 : 10) * mag;
    const min = Math.floor(lo / step + 1e-9) * step, max = Math.ceil(hi / step - 1e-9) * step;
    const ticks = [];
    for (let v = min; v <= max + step / 2; v += step) ticks.push(+v.toFixed(10));
    return { min, max, ticks };
  }

  // chartSVG dibuixa un gràfic com el del pptx (ooxml.chartXML): els
  // mateixos tipus, colors, etiquetes de dades, eixos, llegenda i títol. W i
  // H són la mida de la caixa en unitats de 1/1000 de l'ample de la
  // diapositiva, de manera que les lletres fan els punts del pptx.
  function chartSVG(c, W, H, compact = false) {
    const cats = c.categories || [], series = (c.series || []).filter(x => x && Array.isArray(x.values));
    if (!cats.length || !series.length) return '<p>' + esc(c.title || c.type || '') + '</p>';
    W = num(W);
    H = num(H);
    const type = String(c.type || 'column').toLowerCase(), pie = type === 'pie' || type === 'doughnut';
    const pal = compact ? ['#174C60','#27AF96','#F9AB54','#5975DF','#BE5481','#638495','#924FBC','#CD6241'] : [THEME.primary, THEME.accent, THEME.accent2, THEME.muted, THEME.dark, '#A5A5A5'];
    const fmt = fmtNumber(c.num_format);
    const out = [];
    const text = (x, y, t, size, fill, o = {}) => out.push('<text x="' + num(x) + '" y="' + num(y) + '" font-size="' + num(size * PT) + '"' +
      (o.anchor ? ' text-anchor="' + o.anchor + '"' : '') + (o.bold ? ' font-weight="700"' : '') + (o.base ? ' dominant-baseline="' + o.base + '"' : '') +
      ' style="fill:' + fill + '">' + esc(t) + '</text>');
    const tw = (t, size) => String(t).length * 0.55 * size * PT;
    const pad = 8 * PT;
    let top = pad, bottom = H - pad;
    if (c.title) {
      text(W / 2, top, c.title, 16, THEME.dark, { anchor: 'middle', bold: true, base: 'hanging' });
      top += 16 * PT * 1.6;
    }
    // La llegenda, a sota: les categories d'un pastís, o les sèries.
    if (pie || series.length > 1) {
      const names = pie ? cats : series.map(x => x.name || '');
      const item = n => (7 + 4) * PT + tw(n, 14) + 12 * PT;
      const rows = [[]];
      let w = 0;
      for (const [i, n] of names.entries()) {
        if (w + item(n) > W - 2 * pad && rows.at(-1).length) { rows.push([]); w = 0; }
        rows.at(-1).push(i);
        w += item(n);
      }
      const lh = 14 * PT * 1.4;
      bottom -= rows.length * lh + 4 * PT;
      rows.forEach((r, k) => {
        const total = r.reduce((a, i) => a + item(names[i]), 0) - 12 * PT;
        let x = (W - total) / 2;
        const y = bottom + 4 * PT + k * lh + lh / 2;
        for (const i of r) {
          out.push('<rect x="' + num(x) + '" y="' + num(y - 3.5 * PT) + '" width="' + num(7 * PT) + '" height="' + num(7 * PT) + '" style="fill:' + pal[i % pal.length] + '"/>');
          text(x + 11 * PT, y, names[i], 14, THEME.text, { base: 'central' });
          x += item(names[i]);
        }
      });
    }
    const labels = !compact && cats.length * series.length <= 12;
    if (pie) {
      const vals = series[0].values.map(v => Math.max(0, Number(v) || 0)), sum = vals.reduce((a, b) => a + b, 0) || 1;
      const cx = W / 2, cy = (top + bottom) / 2, r = Math.max(1, Math.min(W - 2 * pad, bottom - top) / 2), r0 = type === 'doughnut' ? r * 0.55 : 0;
      const pt = (a, rr) => num(cx + rr * Math.sin(a)) + ',' + num(cy - rr * Math.cos(a));
      let a = 0;
      vals.forEach((v, i) => {
        const da = v / sum * 2 * Math.PI, b = a + da, big = da > Math.PI ? 1 : 0;
        const st = ' style="fill:' + pal[i % pal.length] + ';stroke:#FFFFFF;stroke-width:' + num(PT) + '"';
        if (da >= 2 * Math.PI - 1e-9) {
          out.push(r0 ? '<path d="M' + pt(0, r) + 'A' + r + ',' + r + ' 0 1 1 ' + pt(Math.PI, r) + 'A' + r + ',' + r + ' 0 1 1 ' + pt(0, r) + 'M' + pt(0, r0) + 'A' + r0 + ',' + r0 + ' 0 1 0 ' + pt(Math.PI, r0) + 'A' + r0 + ',' + r0 + ' 0 1 0 ' + pt(0, r0) + 'Z" fill-rule="evenodd"' + st + '/>'
            : '<circle cx="' + num(cx) + '" cy="' + num(cy) + '" r="' + num(r) + '"' + st + '/>');
        } else if (da > 0) {
          out.push('<path d="M' + (r0 ? pt(a, r0) : num(cx) + ',' + num(cy)) + 'L' + pt(a, r) + 'A' + num(r) + ',' + num(r) + ' 0 ' + big + ' 1 ' + pt(b, r) +
            (r0 ? 'L' + pt(b, r0) + 'A' + num(r0) + ',' + num(r0) + ' 0 ' + big + ' 0 ' + pt(a, r0) : '') + 'Z"' + st + '/>');
        }
        if (cats.length <= 6 && v > 0) {
          const m = a + da / 2, rr = r0 ? (r + r0) / 2 : r * 0.62;
          text(cx + rr * Math.sin(m), cy - rr * Math.cos(m), Math.round(v / sum * 100) + '%', 14, '#FFFFFF', { anchor: 'middle', bold: true, base: 'central' });
        }
        a = b;
      });
      return '<svg class="slide-chart-svg" viewBox="0 0 ' + W + ' ' + H + '" role="img" aria-label="' + esc(c.title || type) + '">' + out.join('') + '</svg>';
    }
    const all = series.flatMap(x => x.values.map(Number).filter(Number.isFinite));
    const bar = type === 'bar', line = type === 'line';
    // L'eix de valors d'unes barres horitzontals és llarg: hi caben més divisions.
    const sc = niceScale(Math.min(...all), Math.max(...all), compact ? 4 : bar ? 8 : 5);
    // Eixos: les categories a sota (a l'esquerra en barres horitzontals), els valors a l'altre.
    const valW = Math.max(...sc.ticks.map(v => tw(fmt(v), 13))) + 6 * PT;
    const catW = bar ? Math.max(...cats.map(x => tw(x, 14))) + 6 * PT : 0;
    const x0 = pad + (bar ? catW : valW), x1 = W - pad - (compact && bar ? valW/2 : 0), y0 = top + (labels && !bar ? 14 * PT * 1.2 : 0), y1 = bottom - (bar ? 13 : 14) * PT * 1.4;
    const span = sc.max - sc.min || 1;
    const vx = v => x0 + (v - sc.min) / span * (x1 - x0), vy = v => y1 - (v - sc.min) / span * (y1 - y0);
    for (const v of sc.ticks) {
      if (bar) {
        out.push('<line x1="' + num(vx(v)) + '" y1="' + num(y0) + '" x2="' + num(vx(v)) + '" y2="' + num(y1) + '" style="stroke:#E5E5E5;stroke-width:' + num(0.5 * PT) + '"/>');
        text(vx(v), y1 + 4 * PT, fmt(v), 13, THEME.muted, { anchor: 'middle', base: 'hanging' });
      } else {
        out.push('<line x1="' + num(x0) + '" y1="' + num(vy(v)) + '" x2="' + num(x1) + '" y2="' + num(vy(v)) + '" style="stroke:#E5E5E5;stroke-width:' + num(0.5 * PT) + '"/>');
        text(x0 - 4 * PT, vy(v), fmt(v), 13, THEME.muted, { anchor: 'end', base: 'central' });
      }
    }
    const n = series.length, slot = ((bar ? y1 - y0 : x1 - x0)) / cats.length;
    // Barres agrupades: gapWidth 80 i overlap -10, com el pptx.
    const bw = slot / (n * 1.1 - 0.1 + 0.8);
    cats.forEach((cat, i) => {
      if (bar) text(x0 - 4 * PT, y1 - (i + 0.5) * slot, cat, 14, THEME.muted, { anchor: 'end', base: 'central' });
      else text(x0 + (i + 0.5) * slot, y1 + 4 * PT, cat, 14, THEME.muted, { anchor: 'middle', base: 'hanging' });
    });
    series.forEach((ser, j) => {
      const col = pal[j % pal.length], vals = ser.values.map(Number);
      if (line) {
        const pts = vals.map((v, i) => [x0 + (i + 0.5) * slot, vy(v)]);
        out.push('<polyline points="' + pts.map(p => num(p[0]) + ',' + num(p[1])).join(' ') + '" style="fill:none;stroke:' + col + ';stroke-width:' + num(2.5 * PT) + ';stroke-linecap:round;stroke-linejoin:round"/>');
        pts.forEach(([x, y], i) => {
          out.push('<circle cx="' + num(x) + '" cy="' + num(y) + '" r="' + num(3 * PT) + '" style="fill:' + col + '"/>');
          if (labels) text(x, y - 6 * PT, fmt(vals[i]), 14, THEME.text, { anchor: 'middle', bold: true });
        });
        return;
      }
      vals.forEach((v, i) => {
        if (!Number.isFinite(v)) return;
        const a = Math.min(0, v), b = Math.max(0, v);
        if (bar) {
          const y = y1 - i * slot - 0.4 * bw - (j + 1) * bw - j * 0.1 * bw;
          out.push('<rect x="' + num(vx(a)) + '" y="' + num(y) + '" width="' + num(vx(b) - vx(a)) + '" height="' + num(bw) + '" style="fill:' + col + '"/>');
          if (labels) text(v < 0 ? vx(v) - 4 * PT : vx(v) + 4 * PT, y + bw / 2, fmt(v), 14, THEME.text, { anchor: v < 0 ? 'end' : 'start', bold: true, base: 'central' });
        } else {
          const x = x0 + i * slot + 0.4 * bw + j * 1.1 * bw;
          out.push('<rect x="' + num(x) + '" y="' + num(vy(b)) + '" width="' + num(bw) + '" height="' + num(vy(a) - vy(b)) + '" style="fill:' + col + '"/>');
          if (labels) text(x + bw / 2, v < 0 ? vy(v) + 4 * PT : vy(v) - 4 * PT, fmt(v), 14, THEME.text, { anchor: 'middle', bold: true, base: v < 0 ? 'hanging' : 'auto' });
        }
      });
    });
    // L'eix de categories passa pel zero.
    out.push(bar ? '<line x1="' + num(vx(0)) + '" y1="' + num(y0) + '" x2="' + num(vx(0)) + '" y2="' + num(y1) + '" style="stroke:#BFBFBF;stroke-width:' + num(0.75 * PT) + '"/>'
      : '<line x1="' + num(x0) + '" y1="' + num(vy(0)) + '" x2="' + num(x1) + '" y2="' + num(vy(0)) + '" style="stroke:#BFBFBF;stroke-width:' + num(0.75 * PT) + '"/>');
    return '<svg class="slide-chart-svg" viewBox="0 0 ' + W + ' ' + H + '" role="img" aria-label="' + esc(c.title || type) + '">' + out.join('') + '</svg>';
  }

  // chartSize és la mida (unitats SVG) que el pptx dona al gràfic d'una
  // diapositiva: la seva caixa o la del layout (ooxml.buildSlide).
  function chartSize(s) {
    const b = s.boxes?.visual;
    if (b) return [b.w * 1000, b.h * SLIDE_H];
    const md = !!(s.body || s.bullets?.length), H = 388.6;
    switch (s.layout) {
      case 'two_columns': case 'comparison': return [443.8, H];
      case 'image': return [536.5, H];
      case 'title_only': return [925, md ? H - 65.6 : H];
      case 'blank': return [925, md ? 422 : 487.5];
      default: return [925, md ? H - 82 : H];
    }
  }

  // slideItems són els elements d'una diapositiva steps o cards, com
  // ooxml.SlideItems: [encapçalament, text], partits pel primer «: ».
  function slideItems(s) {
    const lines = s.bullets?.length ? s.bullets : String(s.body || '').split('\n');
    return lines.map(l => l.trim().replace(/^(- |• )/, '').trim()).filter(Boolean).map(l => {
      const i = l.indexOf(': ');
      return i > 0 && l.slice(0, i).trim() ? [l.slice(0, i).trim(), l.slice(i + 2).trim()] : [l, ''];
    });
  }
  // cardGrid són les columnes i les files de n targetes (ooxml.CardGrid).
  function cardGrid(n) {
    const cols = n <= 3 ? Math.max(n, 1) : n === 4 ? 2 : 3;
    return [cols, Math.max(1, Math.ceil(n / cols))];
  }

  // slideHTML dibuixa una diapositiva; render passa markdown a HTML. Cada
  // element que es pot moure porta data-box amb el seu rol (els de
  // ooxml.SlideBoxRoles, o shape:<i> per a les formes) i, si la persona l'ha
  // col·locat (o el layout és dels dibuixats), la seva caixa.
  function slideHTML(s, render) {
    const boxes = s.boxes || {};
    const drawn = LAYOUT_BOXES[s.layout];
    const md = x => (x ? render(x) : '');
    const at = (role, tag, cls, inner, extra) => {
      const b = boxes[role] || drawn?.[role];
      const c = [cls, b && 'slide-box'].filter(Boolean).join(' ');
      const st = b || extra ? ' style="' + [...(b ? Object.entries(boxStyle(b)).map(([k, v]) => k + ':' + v) : []), ...(extra ? [extra] : [])].join(';') + '"' : '';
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
    const visual = () => (s.chart ? at('visual', 'div', 'slide-chart', chartSVG(s.chart, ...chartSize(s)))
      : s.table?.length ? at('visual', 'div', 'slide-table', table()) : picture());
    const shapes = front => (s.shapes || []).map((sh, i) => (!!sh.front === front ? shapeHTML(sh, i, render) : '')).join('');
    let inner, backdrop = '';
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
      case 'hero': {
        // La imatge omple la seva caixa (tota la diapositiva) i un vel fosc
        // fa llegible el text, com ooxml.heroBackdrop.
        backdrop = (s.image ? at('image', 'div', 'slide-cover', img(s.image)) : '') + '<div class="slide-scrim"></div>';
        const sub = s.subtitle || s.body;
        inner = (s.title ? at('title', 'h2', 'slide-anchor-b', esc(s.title)) : '') + (sub ? at('subtitle', 'p', '', esc(sub)) : '');
        break;
      }
      case 'quote':
        inner = (s.title ? at('title', 'p', 'slide-quote-title', esc(s.title)) : '') +
          (bodyInner ? at('body', 'div', 'slide-quote-text', '<span class="slide-quote-mark" aria-hidden="true">“</span>' + bodyInner) : '') +
          (s.caption ? at('caption', 'p', 'slide-quote-by', '— ' + esc(s.caption)) : '');
        break;
      case 'steps': case 'cards': {
        // Com ooxml.buildDrawn: la geometria surt de la caixa, en cqw.
        const items = slideItems(s), b = boxes.body || drawn.body, wc = b.w * 100, hc = b.h * 56.25;
        let html = '', extra = '';
        if (items.length && s.layout === 'steps') {
          const n = items.length, cw = (wc - (n - 1) * 2) / n, d = Math.min(7, cw * 0.6);
          extra = '--d:' + num(d) + 'cqw';
          if (n > 1) html += '<i class="slide-steps-line" style="left:' + num(cw / 2) + 'cqw;right:' + num(cw / 2) + 'cqw;top:' + num(d / 2 - 0.078) + 'cqw"></i>';
          html += items.map(([h, t], i) => '<div class="slide-step"><span class="slide-step-dot">' + (i + 1) + '</span><b>' + esc(h) + '</b>' + (t ? '<span>' + esc(t) + '</span>' : '') + '</div>').join('');
        } else if (items.length) {
          const [cols, rows] = cardGrid(items.length), cw = (wc - (cols - 1) * 2) / cols, ch = (hc - (rows - 1) * 2) / rows;
          extra = 'grid-template-columns:repeat(' + cols + ',1fr);grid-template-rows:repeat(' + rows + ',1fr);--r:' + num(Math.min(cw, ch) * 0.08) + 'cqw';
          html = items.map(([h, t]) => '<div class="slide-card"><b>' + esc(h) + '</b>' + (t ? '<span>' + esc(t) + '</span>' : '') + '</div>').join('');
        }
        // La classe no és slide-<layout>, que ja és la de la diapositiva.
        inner = (s.title ? at('title', 'h2', 'slide-anchor-b slide-drawn-title', esc(s.title)) : '') + (html ? at('body', 'div', s.layout === 'steps' ? 'slide-stepbar' : 'slide-cardgrid', html, extra) : '');
        break;
      }
      default:
        inner = title + body() + visual();
    }
    // El fons propi: un color i, a sobre, una imatge que l'omple.
    const bg = s.background || {};
    const bgCSS = [color(bg.color) && 'background-color:' + color(bg.color), /^https?:\/\//.test(bg.image || '') && 'background-image:url(' + JSON.stringify(bg.image) + ')'].filter(Boolean).join(';');
    const bgAttr = (bgCSS ? ' style="' + esc(bgCSS) + '"' : '') + (docImage(bg.image) ? ' data-doc-bg="' + esc(bg.image) + '"' : '');
    return '<div class="slide slide-' + esc(s.layout) + (bg.image ? ' slide-bg-image' : '') + '"' + bgAttr + '>' + backdrop + shapes(false) + inner + shapes(true) + '</div>';
  }

  // Els motius són formes natives del PowerPoint. Les formes de la persona
  // i les caixes ajustades a mà sobreviuen a un canvi d'estil.
  function designSlide(slide, motif) {
    const dark = ['title', 'closing', 'section', 'hero'].includes(slide.layout);
    const shapes = (slide.shapes || []).filter(x => !x.motif);
    const accents = [];
    function add(type,x,y,w,h,fill,line) {
      accents.push({ type,x,y,w,h,fill,motif,...(line ? {line} : {}) });
    }
    const dot = (x,y,r,fill,line) => add('ellipse',x-r,y-r*16/9,r*2,r*32/9,fill,line);
    const cover = dark && !slide.background?.image && slide.layout!=='hero';
    if (cover && motif) {
      add('rect',0,0,1,1,{orbit:'#082D38',press:'#261F32',tide:'#122053'}[motif]);
    }
    if (motif === 'orbit') {
      if(cover) {
        for(let i=0;i<8;i++)dot(.74,.49,.25-i*.014,'none','#23515B');
        dot(.748,.49,.135,'#194351');
      }
      const ink = dark ? '#79E2D6' : '#126862';
      const sun = dark ? '#FFB775' : '#EB6949';
      for (let i=0;i<5;i++) dot(.915,.15,.046+i*.008,'none',ink);
      dot(.915,.15,.031,sun);
      dot(.867,.073,.009,sun);
      add('rect',.065,.932,.108,.011,ink);
      add('rect',.18,.932,.024,.011,sun);
    } else if (motif === 'press') {
      if(cover) {
        add('rect',.7,.056,.262,.887,'#432537');
        dot(.83,.33,.111,'#883D44');
        add('rect',.719,.594,.222,.3,'#693640');
      }
      const ink = dark ? '#FFF1DD' : '#2B2C3F';
      add('rect',.038,.052,.924,.01,ink);
      add('rect',.038,.943,.924,.01,ink);
        add('rect',.017,.052,.011,.115,'#FA5943');
      for (let i=0;i<3;i++) add('rect',.849+.04*i,.902,.033,.026,['#FA5943','#FDAC56',ink][i]);
    } else if (motif === 'tide') {
      if(cover) {
        for(let i=0;i<9;i++){
          const h=.12+.54*(1+Math.sin(i*.65))*.5;
          add('rounded',.575+i*.046,.775-h,.036,h,['#233877','#26488B','#26568E'][i%3]);
        }
      }
      const colors=dark?['#8583FC','#91CCFF','#90E2CB']:['#584CCA','#3488BD','#148576'];
      for (let i=0;i<12;i++) {
        const h=.025+.068*(1+Math.cos(i*.64))*.5;
        add('rounded',.691+i*.024,.946-h,.014,h,colors[Math.floor(i/4)]);
      }
      add('rect',.017,.057,.011,.136,colors[0]);
    }
    const next={ ...slide, shapes:[...accents,...shapes] };
    if (!next.shapes.length) delete next.shapes;
    return next;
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
    const studioAPI = D.defaultView?.gregalDeckWorkspace;
    let studio,disposed=false;
    const pending = new Set();
    const status = code => { if(!disposed)edit.status?.(code,version); };
    const dirtyForm = () => editing && (editing.conflict||JSON.stringify(read(editing))!==editing.opened);
    const dirty = () => !!(pending.size||dirtyForm()||studio?.dirty);
    function job(fn){
      if(disposed)return Promise.resolve(false);
      status('saving');
      let work;
      try{work=Promise.resolve(fn());}catch(e){work=Promise.reject(e);}
      pending.add(work);
      const finish=()=>{
        pending.delete(work);
        if(!pending.size)studio?.sync();
      };
      return work.then(result=>{
        finish();
        if(result===false)status('error');
        else status(pending.size?'saving':dirty()?'pending':'saved');
        return result;
      },err=>{
        finish();status('error');
        if(!disposed)edit.error(err.message||String(err));
        return false;
      });
    }
    async function flush(){
      if(disposed)return false;
      while(pending.size){
        const results=await Promise.allSettled([...pending]);
        if(results.some(s=>s.status==='rejected'||s.value===false)||disposed)return false;
      }
      if(studio&&!await studio.flush())return false;
      if(editing&&!await leave())return false;
      return !disposed&&!dirty();
    }
    const ids=()=>Array.from(list.children,e=>e.dataset?.id).filter(id=>slides.has(id));
    const setFocus=id=>{
      if(!slides.has(id))return;
      if(current!==id)selected=null;
      current=id;studio?.sync();
    };
    const latest=(id,b)=>{
      if(!b||!slides.has(id)||slides.get(id).version>b.version)return;
      slides.set(id,{slide:b.slide||{},version:b.version});
    };
    function logChange(id,before,after,travel){
      let t=undoMoves.get(id);
      if(!t||before.version!==t.version)t={undo:[],redo:[]};
      if(travel)t[travel].pop();
      else t.redo=[];
      const stack=t[travel==='undo'?'redo':'undo'];
      stack.push(before.slide);
      if(stack.length>50)stack.shift();
      t.version=after.version;
      undoMoves.set(id,t);
    }
    function canUndo(id,key='undo'){
      const state=undoMoves.get(id);
      return !!(state&&state.version===slides.get(id)?.version&&state[key]?.length);
    }
    function travel(id,key='undo'){
      if(!canUndo(id,key))return Promise.resolve(false);
      return update(id,()=>undoMoves.get(id)[key].at(-1),tx('No s’ha pogut desfer','Could not undo'),key);
    }
    if(studioAPI)current=doc.blocks[0]?.id||'';
    // images posa a les <img> d'una imatge del document l'URL que en dona edit.image.
    // Els fons (data-doc-bg) igual, com a background-image.
    const images = e => {
      const tasks=[];
      const load = (src, set) => {
        const name = docImage(src);
        if (name && edit.image) tasks.push(edit.image(name).then(set, err => edit.error(err.message || String(err))));
      };
      for (const img of e.querySelectorAll?.('img[data-doc-image]') || []) load(img.dataset.docImage, url => { img.src = url; });
      for (const sl of e.querySelectorAll?.('[data-doc-bg]') || []) load(sl.dataset.docBg, url => { sl.style.backgroundImage = 'url(' + JSON.stringify(url) + ')'; });
      return Promise.all(tasks);
    };
    let selected = null;
    const undoMoves = new Map();
    const paint = (e, id) => {
      if(disposed||studio?.hold(id))return;
      if(studioAPI&&current!==id){e.dataset.stale='true';return;}
      if(studioAPI)delete e.dataset.stale;
      e.innerHTML = slideHTML(slides.get(id).slide, render);
      images(e);
      if (e.querySelector?.('.slide')) layoutTools(e,id);
    };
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
        if (editing?.el === e || ev.target?.closest?.('form, a, .deck-tools, .ds-handle')) return;
        if(studio?.hold(b.id))return;
        const part = ev.target?.closest?.('[data-box]');
        if(part&&ev.detail===2&&studio?.inline(part,b.id))return;
        if (part && ev.detail !== 2) { selectPart(e,b.id,part.dataset.box); return; }
        if (!part && selected?.id===b.id) { selectPart(e,b.id,null); return; }
        if (studio)return studio.details(b.id);
        if (!editing) return open(b.id);
        return leave().then(ok => { if (ok) open(b.id); });
      };
      e.onkeydown = ev => {
        if (ev.target === e && selected?.id === b.id && nudge(ev,e,b.id)) return;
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
    const empty = el('div', 'deck-empty', tx('Encara no hi ha cap diapositiva.', 'No slides yet.'));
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
    pick.setAttribute('aria-label', tx('Disposició de la diapositiva nova', 'Layout of the new slide'));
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
    addPic.title = tx('Diapositiva nova amb una imatge', 'New slide with an image');
    addPic.onclick = () => edit.pickImage ? edit.pickImage(f=>addImage('',f)) : file.click();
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
      const bg = { color: me.bg.color(), image: me.bg.image.value.trim() };
      for (const k of Object.keys(bg)) if (!bg[k]) delete bg[k];
      if (Object.keys(bg).length) s.background = bg;
      else delete s.background;
      if (me.shapes.length) s.shapes = me.shapes.map(x => ({ ...x }));
      else delete s.shapes;
      return s;
    }

    // colorPicker és un selector de color: els del tema (que segueixen el
    // tema del document), «cap» si none, o un de lliure. get() en torna el
    // valor del camp: un nom, un hex #RRGGBB o '' (el de per defecte).
    function colorPicker(value, def, none) {
      const wrap = el('span', 'deck-color');
      const pick = el('select'), free = el('input');
      Object.assign(free, { type: 'color', hidden: true });
      const names = [['', def], ['primary', tx('Primari', 'Primary')], ['dark', tx('Fosc', 'Dark')], ['accent', tx('Accent', 'Accent')],
        ['accent2', tx('Accent 2', 'Accent 2')], ['light', tx('Clar', 'Light')], ['text', tx('Text', 'Text')], ['muted', tx('Gris', 'Grey')],
        ['white', tx('Blanc', 'White')], ['black', tx('Negre', 'Black')], ...(none ? [['none', tx('Cap', 'None')]] : []), ['custom', tx('Un altre…', 'Other…')]];
      for (const [k, label] of names) {
        const o = el('option', '', label);
        o.value = k;
        pick.append(o);
      }
      const v = String(value || '');
      if (/^#?[0-9a-f]{6}$/i.test(v)) { pick.value = 'custom'; free.value = '#' + v.replace('#', '').toLowerCase(); free.hidden = false; }
      else pick.value = names.some(([k]) => k === v.toLowerCase()) ? v.toLowerCase() : '';
      pick.onchange = () => { free.hidden = pick.value !== 'custom'; wrap.onchange?.(); };
      free.oninput = () => wrap.onchange?.();
      wrap.append(pick, free);
      wrap.get = () => (pick.value === 'custom' ? (free.value || '#000000').toUpperCase() : pick.value);
      return wrap;
    }

    // SHAPES són les formes que el formulari afegeix, amb la seva caixa
    // inicial al mig de la diapositiva (un cercle, per a l'el·lipse).
    const SHAPES = {
      rect: [tx('Rectangle', 'Rectangle'), { x: 0.35, y: 0.3, w: 0.3, h: 0.3 }],
      rounded: [tx('Arrodonit', 'Rounded'), { x: 0.35, y: 0.3, w: 0.3, h: 0.3 }],
      ellipse: [tx('El·lipse', 'Ellipse'), { x: 0.4, y: 0.32, w: 0.2, h: 0.3556 }],
      arrow: [tx('Fletxa', 'Arrow'), { x: 0.4, y: 0.44, w: 0.2, h: 0.12 }],
      line: [tx('Línia', 'Line'), { x: 0.3, y: 0.5, w: 0.4, h: 0 }],
    };

    // extras posa al formulari el fons de la diapositiva i les formes.
    function extras(me, form, before, btn) {
      const sec = (ca, en) => { const f = el('fieldset', 'deck-extra'); f.append(el('legend', '', tx(ca, en))); form.insertBefore(f, before); return f; };
      const bgBox = sec('Fons', 'Background');
      me.extrasAt = bgBox;
      const bgColor = colorPicker(me.slide.background?.color, tx('El de la diapositiva', 'From the layout'), false);
      const cl = el('label', '', tx('Color', 'Colour'));
      cl.append(bgColor);
      const image = el('input');
      image.value = me.slide.background?.image || '';
      const up = el('input');
      Object.assign(up, { type: 'file', accept: 'image/png,image/jpeg,image/gif', hidden: true });
      up.onchange = async () => {
        const file = imageFiles(up.files)[0];
        up.value = '';
        const path = file && await upload(file);
        if (path) image.value = path;
      };
      const il = el('label', '', tx('Imatge de fons (omple la diapositiva)', 'Background image (fills the slide)'));
      const line = el('span', 'deck-image-field');
      line.append(image, btn(tx('Tria una imatge…', 'Choose image…'), () => edit.pickImage ? edit.pickImage(async f=>{const path=await upload(f);if(path)image.value=path;}) : up.click()), up);
      il.append(line);
      bgBox.append(cl, il);
      me.bg = { color: bgColor.get, image };

      const shBox = sec('Formes', 'Shapes');
      const list = el('div', 'deck-shapes');
      const rows = () => {
        list.replaceChildren(...me.shapes.map((sh, i) => {
          const row = el('div', 'deck-shape');
          const kind = el('select');
          kind.setAttribute('aria-label', tx('Tipus de forma', 'Shape type'));
          for (const [k, [label]] of Object.entries(SHAPES)) { const o = el('option', '', label); o.value = k; kind.append(o); }
          kind.value = sh.type;
          kind.onchange = () => {
            const was = sh.type;
            sh.type = kind.value;
            // Una línia no té farciment ni alçada mínima; una forma, sí.
            if (sh.type === 'line' && was !== 'line') { delete sh.fill; delete sh.text; }
            if (sh.type !== 'line' && was === 'line') { sh.h = Math.max(sh.h, 0.1); sh.w = Math.max(sh.w, 0.1); sh.y = Math.min(sh.y, 1 - sh.h); sh.x = Math.min(sh.x, 1 - sh.w); }
            rows();
          };
          const isLine = sh.type === 'line';
          const paint = colorPicker(isLine ? sh.line : sh.fill, isLine ? tx('Fosc', 'Dark') : tx('Accent', 'Accent'), !isLine);
          paint.setAttribute?.('aria-label', isLine ? tx('Color de la línia', 'Line colour') : tx('Farciment', 'Fill'));
          paint.onchange = () => { const v = paint.get(); const k = isLine ? 'line' : 'fill'; if (v) sh[k] = v; else delete sh[k]; };
          row.append(kind, paint);
          if (!isLine) {
            const text = el('input');
            text.placeholder = tx('Text', 'Text');
            text.value = sh.text || '';
            text.oninput = () => { if (text.value.trim()) sh.text = text.value; else delete sh.text; };
            row.append(text);
          }
          const front = el('input');
          front.type = 'checkbox';
          front.checked = !!sh.front;
          front.onchange = () => { if (front.checked) sh.front = true; else delete sh.front; };
          const fl = el('label', 'deck-shape-front', tx('A sobre', 'In front'));
          fl.append(front);
          row.append(fl, btn(tx('Treu', 'Remove'), () => { me.shapes.splice(i, 1); rows(); }));
          return row;
        }));
      };
      const add = el('div', 'deck-shape-add');
      for (const [k, [label, b]] of Object.entries(SHAPES)) {
        add.append(btn('+ ' + label, () => { me.shapes.push(k === 'line' ? { type: k, ...b, line: 'dark' } : { type: k, ...b }); rows(); }));
      }
      rows();
      shBox.append(list, add);
    }

    function open(id) {
      if(disposed||!slides.has(id)||editing?.saving)return;
      if (editing) close(editing);
      current = id;
      const e = els.get(id), slide = slides.get(id).slide;
      const me = { id, el: e, slide, layout: slide.layout, base: slides.get(id).version, fields: {}, conflict: false, saving: false, reset: false,
        shapes: (slide.shapes || []).map(x => ({ ...x })) };
      const form = el('form', 'deck-form');
      const layout = el('select');
      for (const [k, [ca, en]] of Object.entries(LAYOUTS)) {
        const o = el('option', '', tx(ca, en));
        o.value = k;
        layout.append(o);
      }
      layout.value = slide.layout;
      const pickLabel = el('label', '', tx('Disposició', 'Layout'));
      pickLabel.append(layout);
      const btn = (text, fn) => { const b = el('button', '', text); b.type = 'button'; b.onclick = fn; return b; };
      const row = el('div', 'deck-form-buttons');
      row.append(btn(tx('Desa', 'Save'), () => save(me)), btn(tx('Cancel·la', 'Cancel'), () => close(me)));
      // Si s'han mogut elements, es pot tornar a les posicions del layout.
      if (slide.boxes && Object.keys(slide.boxes).length) {
        const reset = btn(tx('Torna a les posicions inicials', 'Reset positions'), () => { me.reset = true; reset.remove(); });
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
          const label = el('label', '', tx(...LABELS[k === 'bullets' && LAYOUT_BOXES[me.layout] ? 'items' : k]));
          const f = el(LONG.includes(k) ? 'textarea' : 'input');
          f.dataset.field=k;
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
            line.append(f, btn(tx('Tria una imatge…', 'Choose image…'), () => edit.pickImage ? edit.pickImage(file=>formImage(me,file)) : up.click()), up);
            label.append(line);
          } else label.append(f);
          form.insertBefore(label, me.extrasAt || row);
          me.fields[k] = f;
        }
      };
      extras(me, form, row, btn);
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
      editing = me;
      if(studio)studio.form(me);
      else {
        e.innerHTML = '';
        e.append(form);
      }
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
      studio?.dismiss(me);
      if(disposed)return;
      if (slides.has(me.id)) paint(me.el, me.id);
      else { me.el.remove(); els.delete(me.id); }
      syncEmpty();
      studio?.sync();
      status(dirty()?'pending':'saved');
    }

    // send fa una crida de l'editor; done rep la resposta d'un 200, i
    // failed, si hi és, encapçala els errors.
    function send(me, call, done, failed) {
      if(me.saving)return me.saving;
      me.form.inert=true;
      me.saving=job(async()=>{
        const r=await call();
        if(disposed)return false;
        if(r.status===409&&r.body.block){conflict(me,r.body.block);return false;}
        if(r.status!==200)throw Error((failed?failed+' · ':'')+(r.body.error||r.status));
        version=Math.max(version,r.body.version||0);
        done(r.body);
        close(me);
        return true;
      }).finally(()=>{
        me.saving=false;
        me.form.inert=false;
        if(me.conflict)status('conflict');
      });
      return me.saving;
    }
    function save(me) {
      const s=read(me),before=slides.get(me.id);
      if(!me.conflict&&JSON.stringify(s)===me.opened){close(me);return Promise.resolve(true);}
      return send(me,()=>edit.put(me.id,s,me.base),b=>{
        if(before&&before.version===me.base)logChange(me.id,before,b.block);
        latest(me.id,b.block);
      });
    }
    function remove(me) {
      if(studio&&!confirm(tx('Vols suprimir la diapositiva?','Delete this slide?')))return false;
      return send(me,()=>edit.del(me.id,me.base),()=>{
        slides.delete(me.id);undoMoves.delete(me.id);
        if(current===me.id)current='';
      },tx('No s’ha pogut esborrar la diapositiva','Could not delete the slide'));
    }

    // leave deixa el formulari obert per anar a una altra diapositiva: el
    // que s'hi ha escrit es desa abans. Després d'un 409 s'hi queda, perquè
    // la persona triï entre desar-lo (trepitja l'agent) i cancel·lar-lo.
    async function leave() {
      const me = editing;
      if (!me) return true;
      if(me.saving)return me.saving;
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
    async function insert(layout,slide){
      if(!await flush())return false;
      const after=els.has(current)?current:ids().at(-1)||'';
      return job(async()=>{
        const r=await edit.post(after,slide||{layout});
        if(disposed)return false;
        if(r.status!==200)throw Error(r.body.error||String(r.status));
        let at=after;
        for(const b of r.body.blocks){
          ctl.apply({op:'insert',block:b,after:at,version:r.body.version});
          at=b.id;
        }
        setFocus(at);
        if(!slide)open(at);
        return true;
      });
    }

    async function arrange(id,position){
      if(!await flush())return false;
      const order=ids(),from=order.indexOf(id);
      if(from<0||position===from||position<0||position>=order.length)return false;
      order.splice(from,1);
      const after=position?order[position-1]:'';
      return job(async()=>{
        const result=await edit.move(id,after,version);
        if(disposed)return false;
        if(result.status!==200)throw Error(result.body.error||String(result.status));
        const book=result.body;
        if(book.version>=version){
          for(const b of book.blocks)latest(b.id,b);
          ctl.apply({op:'order',order:book.blocks.map(b=>b.id),version:book.version});
        }
        setFocus(id);
        return true;
      });
    }

    // One edit at a time. Out-of-order HTTP replies must not overwrite
    // a newer slide already seen on the live stream.
    let queue=Promise.resolve();
    function update(id,change,failed,travelKey){
      return job(()=>{
        const step=queue.then(async()=>{
          const cur=slides.get(id);
          if(disposed||!cur)return false;
          if(travelKey&&!canUndo(id,travelKey))return false;
          const slide=change(cur.slide);
          if(!slide)return false;
          slides.set(id,{slide,version:cur.version});
          repaint(id);
          let r;
          try{r=await edit.put(id,slide,cur.version);}
          catch(e){r={status:0,body:{error:e.message||String(e)}};}
          if(disposed)return false;
          if(r.status===200){
            version=Math.max(version,r.body.version||0);
            logChange(id,cur,r.body.block,travelKey);
            latest(id,r.body.block);
          }else if(r.status===409&&r.body.block){
            undoMoves.delete(id);latest(id,r.body.block);
            edit.error(tx('L’assistent ha canviat la diapositiva. Revisa-la i torna-ho a provar.','The agent had changed this slide. Review it and try again.'));
          }else{
            if(slides.get(id)?.slide===slide)slides.set(id,cur);
            edit.error((failed||tx('No s’ha desat','Could not save'))+': '+(r.body.error||r.status));
          }
          repaint(id);
          return r.status===200;
        });
        queue=step.catch(()=>{});
        return step;
      });
    }

    // place desa la caixa b (fraccions de la diapositiva) de l'element
    // role; una forma (shape:<i>) la porta a la seva entrada de slide.shapes.
    function looseBoxes(sl) {
      // Captura els altres elements abans de treure'n un del flux de text.
      const rect=sl.getBoundingClientRect();
      return Object.fromEntries([...sl.querySelectorAll('[data-box]:not(.slide-box)')]
        .map(t=>[t.dataset.box,boxOf(t.getBoundingClientRect(),rect)]));
    }
    function place(id, role, b, anchors = {}) {
      const i = shapeIndex(role);
      return update(id, s => (i < 0 ? { ...s, boxes: { ...anchors, ...(s.boxes || {}), [role]: b } }
        : { ...s, shapes: (s.shapes || []).map((x, k) => (k === i ? { ...x, ...b } : x)) }),
      tx("No s'ha pogut moure l'element", 'Could not move the element'));
    }
    function shapeIndex(role) {
      return /^shape:\d+$/.test(role || '') ? Number(role.slice(6)) : -1;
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

    function bounds(e,t,id) {
      const sh=slides.get(id).slide.shapes?.[shapeIndex(t.dataset.box)];
      return sh || boxOf(t.getBoundingClientRect(),e.querySelector('.slide').getBoundingClientRect());
    }
    function highlight(e,id) {
      const sl=e.querySelector('.slide');
      sl.querySelector('.ds-frame')?.remove();
      const role=selected?.id===id ? selected.role : '';
      const t=[...sl.querySelectorAll('[data-box]')].find(x=>x.dataset.box===role);
      e.querySelector('.ds-part').value=t ? role : '';
      e.querySelector('.ds-center').disabled=!t;
      if (!t) return;
      const frame=el('div','ds-frame');
      Object.assign(frame.style,boxStyle(bounds(e,t,id)));
      for(const dir of ['nw','ne','se','sw']) {
        const h=el('i','ds-handle');
        h.dataset.edge=dir; h.style.cursor=CURSOR[dir];frame.append(h);
      }
      sl.append(frame);
    }
    function selectPart(e,id,role) {
      const prior=selected && els.get(selected.id);
      if (prior && prior!==e && prior.querySelector('.ds-frame')) {
        prior.querySelector('.ds-frame').remove();
        prior.querySelector('.ds-part').value='';
        prior.querySelector('.ds-center').disabled=true;
      }
      selected=role?{id,role}:null;
      current=id;
      highlight(e,id);
      e.focus({preventScroll:true});
    }
    function nudge(ev,e,id) {
      if(ev.key==='Escape'){selectPart(e,id,null);return true;}
      const dir={ArrowUp:[0,-1],ArrowDown:[0,1],ArrowLeft:[-1,0],ArrowRight:[1,0]}[ev.key];
      if(!dir)return false;
      const t=[...e.querySelectorAll('[data-box]')].find(x=>x.dataset.box===selected.role);
      if(!t)return false;
      ev.preventDefault();ev.stopPropagation();
      const b=bounds(e,t,id), step=ev.shiftKey ? .02 : .002;
      const next=moveBox(b,dir[0]*step,dir[1]*step*16/9,ev.altKey?'se':'',false);
      place(id,t.dataset.box,next,looseBoxes(e.querySelector('.slide')));
      return true;
    }
    function layoutTools(e,id) {
      const s=slides.get(id).slide, tools=el('div','deck-tools');
      tools.setAttribute('role','group');
      tools.setAttribute('aria-label',tx('Disseny de la diapositiva','Slide design'));
      const button=(name,action,cls='')=>{
        const b=el('button',cls,name);b.type='button';b.onclick=ev=>{ev.stopPropagation();action();};return b;
      };
      tools.title=tx('Arrossega o fes servir les fletxes. Alt + fletxa canvia la mida. Doble clic per editar.','Drag or use arrow keys. Alt + arrow resizes. Double-click to edit.');
      const part=el('select','ds-part');
      part.setAttribute('aria-label',tx('Selecciona un element','Select element'));
      const option=(value,text)=>{const o=el('option','',text);o.value=value;part.append(o);};
      option('',tx('Mou elements','Move elements'));
      const names={title:tx('Títol','Title'),subtitle:tx('Subtítol','Subtitle'),body:tx('Text','Text'),image:tx('Imatge','Image'),visual:tx('Gràfic o taula','Chart or table'),left:tx('Esquerra','Left'),right:tx('Dreta','Right'),number:tx('Xifra','Number'),caption:tx('Peu','Caption')};
      for(const t of e.querySelectorAll('[data-box]')){
        const role=t.dataset.box;
        option(role,names[role]||tx('Forma ','Shape ')+(shapeIndex(role)+1));
      }
      part.onchange=()=>selectPart(e,id,part.value);
      const center=button(tx('Centra','Center'),()=>{
        const t=[...e.querySelectorAll('[data-box]')].find(x=>x.dataset.box===part.value);
        if(t){const {w,h}=bounds(e,t,id);place(id,part.value,{x:round((1-w)/2),y:round((1-h)/2),w,h},looseBoxes(e.querySelector('.slide')));}
      },'ds-center');
      const undo=button('↶',()=>travel(id));
      undo.title=tx('Desfés el darrer canvi de disseny','Undo last design change');
      undo.setAttribute('aria-label',undo.title);
      undo.disabled=!canUndo(id);
      const styles=el('div','ds-motifs');
      const active=s.shapes?.find(x=>x.motif)?.motif||'';
      for(const [key,name] of [['',tx('Original','Original')],['orbit',tx('Òrbita','Orbit')],['press',tx('Editorial','Editorial')],['tide',tx('Onada','Wave')]]){
        const b=button('',()=>{
          if(key===active)return;
          selected=null;
          update(id,slide=>designSlide(slide,key),tx('No s’ha pogut aplicar el disseny','Could not apply design'));
        },'ds-motif');
        b.dataset.motif=key;
        b.title=name;b.setAttribute('aria-label',name);b.setAttribute('aria-pressed',String(active===key));
        styles.append(b);
      }
      tools.append(part,center,undo,styles,button(tx('Edita','Edit'),async()=>{if(studio)return studio.details(id);if(await leave())open(id);}));
      e.prepend(tools);
      highlight(e,id);
    }

    // grab agafa l'element de la diapositiva on es prem: arrossegar-lo pel
    // mig el mou, i per una vora el redimensiona. Un clic sense moure's obre
    // el formulari com sempre.
    function grab(ev, id, e) {
      if (ev.button !== 0 || editing?.el === e || ev.target?.closest?.('a')||studio?.hold(id)) return;
      const edge=ev.target?.dataset?.edge;
      const t = edge ? [...e.querySelectorAll('[data-box]')].find(x=>x.dataset.box===selected?.role) : ev.target?.closest?.('[data-box]'), sl = e.querySelector?.('.slide');
      if (!t || !sl) return;
      const S = sl.getBoundingClientRect();
      let r = t.getBoundingClientRect(), start = boxOf(r, S), mode;
      // Una forma parteix de la seva caixa (girada, el rectangle de la
      // pantalla és més gran); una línia s'agafa amb uns quants píxels de
      // marge i, si és recta, no es fa més gruixuda.
      const sh = slides.get(id).slide.shapes?.[shapeIndex(t.dataset.box)];
      if (sh) {
        start = { x: sh.x, y: sh.y, w: sh.w, h: sh.h };
        if (sh.type === 'line') {
          r = { left: r.left - 6, right: r.right + 6, top: r.top - 6, bottom: r.bottom + 6, width: r.width + 12, height: r.height + 12 };
          mode = edgeAt(ev.clientX, ev.clientY, r);
          if (!sh.h) mode = mode.replace(/[ns]/g, '');
          if (!sh.w) mode = mode.replace(/[ew]/g, '');
        }
      }
      mode = edge || mode || edgeAt(ev.clientX, ev.clientY, r);
      if (!edge) selectPart(e,id,t.dataset.box);
      const frame=sl.querySelector('.ds-frame');
      const anchors = t.classList.contains('slide-box') ? {} : looseBoxes(sl);
      const x0 = ev.clientX, y0 = ev.clientY;
      let b = null;
      ev.preventDefault();
      (edge ? ev.target : t).setPointerCapture?.(ev.pointerId);
      e.onpointermove = m => {
        if (!b && Math.hypot(m.clientX - x0, m.clientY - y0) < 4) return;
        if (!b) for (const other of sl.querySelectorAll('[data-box]:not(.slide-box)')) {
          if (other !== t && anchors[other.dataset.box]) {
            other.classList.add('slide-box');
            Object.assign(other.style,boxStyle(anchors[other.dataset.box]));
          }
        }
        b = moveBox(start, (m.clientX - x0) / S.width, (m.clientY - y0) / S.height, mode);
        t.classList.add('slide-box', 'slide-moving');
        Object.assign(t.style, boxStyle(b));
        if (frame) Object.assign(frame.style,boxStyle(b));
        sl.classList.toggle('ds-x',Math.abs(b.x+b.w/2-.5)<.0002);
        sl.classList.toggle('ds-y',Math.abs(b.y+b.h/2-.5)<.0002);
      };
      e.onpointerup = e.onpointercancel = up => {
        e.onpointermove = m => hover(m, e);
        e.onpointerup = e.onpointercancel = null;
        sl.classList.remove('ds-x','ds-y');
        if (!b) return;
        t.classList.remove('slide-moving');
        if (up.type === 'pointercancel') { repaint(id); return; }
        // El clic que ve de deixar-lo anar no obre el formulari.
        dragged = { el: e, at: Date.now() };
        place(id, t.dataset.box, b, anchors);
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
      get current() {return current;},
      get dirty() {return dirty();},
      get busy() {return pending.size>0;},
      get order() {return ids();},
      flush, insert, arrange,update,read,travel,canUndo,setFocus,status,
      drop(){
        if(!slides.has(current))return false;
        const id=current,v=slides.get(id).version;
        return job(async()=>{
          const r=await edit.del(id,v);
          if(r.status!==200)throw Error(r.body.error||tx('No s’ha pogut suprimir la diapositiva.','Could not delete the slide.'));
          ctl.apply({op:'delete',block:{id},version:r.body.version});
          if(!slides.size){current='';studio?.sync();}
          return true;
        });
      },
      draw(id){const e=els.get(id);if(e&&slides.has(id))paint(e,id);},
      clear(){selected=null;},
      print:()=>studio?.print(),
      locate:({block})=>{if(!studio||!slides.has(block))return false;studio.goto(block);return true;},
      selection:()=>slides.has(current)?{block:current,quote:(slides.get(current).slide.title||tx('Diapositiva ','Slide ')+(ids().indexOf(current)+1)).slice(0,240)}:{block:'',quote:''},
      destroy(){disposed=true;studio?.destroy();},
      open,
      place,
      addImage,
      save: () => editing && save(editing),
      cancel: () => editing && close(editing),
      // apply aplica un event `block` com doc-view.js: la diapositiva que la
      // persona edita no es repinta, el formulari es queda com està.
      apply(c) {
        if (c.version <= base || disposed) return false;
        if(c.op==='order'){
          if(c.version<version||c.order?.length!==slides.size||!c.order.every(id=>els.has(id)))return false;
          version=c.version;
          if(c.order.length)list.replaceChildren(...c.order.map(id=>els.get(id)));
          studio?.sync();
          return true;
        }
        if(!c.block)return false;
        version = Math.max(version, c.version);
        const id = c.block.id, e = els.get(id);
        const mine = editing?.id === id;
        if (c.op === 'insert' && !e) {
          const ref = c.after ? els.get(c.after)?.nextSibling : list.firstChild;
          list.insertBefore(make(c.block), ref || null);
        } else if (c.op === 'replace' && e) {
          if(c.block.version<slides.get(id)?.version)return false;
          latest(id,c.block);
          if (!mine) paint(e, id);
        } else if (c.op === 'delete' && e) {
          slides.delete(id);undoMoves.delete(id);
          if (!mine) { e.remove(); els.delete(id); }
        }
        syncEmpty();
        studio?.sync();
        return true;
      },
    };
    if(studioAPI){
      studio=studioAPI.mount({box,edit,render,ctl,slides,els,list,bar,images,tx,empty,insert});
      studio.sync();
    }
    return ctl;
  }

  return { view, designSlide, slideHTML, moveBox, boxOf, edgeAt, imageFiles, docImage, chartSVG, fmtNumber, niceScale, slideItems, cardGrid, color, LAYOUT_BOXES };
});
