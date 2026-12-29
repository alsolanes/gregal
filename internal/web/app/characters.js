// Clay winds (tools/characters, task 112) where a wind's face is large: the
// mood's sprite sheet on a canvas, the body tinted with the wind's colour
// through its mask and the minairó's barretina with its own through the cap mask. The code-drawn face from winds.js shows until the sheet is
// ready and stays if it cannot load; it follows every mood, ready to come back.
(function (root) {
  'use strict';
  const doc = root.document, base = '/app/characters/', fade = 180;
  const clock = () => root.performance.now();
  const preference = root.matchMedia?.('(prefers-reduced-motion: reduce)');
  const reduced = () => !!preference?.matches;
  let manifest;
  const sheets = new Map(), ready = new Map(), players = new WeakMap(), running = new Set();
  const seen = root.IntersectionObserver && new root.IntersectionObserver(entries => {
    for (const e of entries) {
      const p = players.get(e.target);
      if (!p) continue;
      if (!e.target.isConnected) release(p);
      else p.visible = e.isIntersecting;
    }
    wake();
  });
  function release(p) {
    running.delete(p);
    seen?.unobserve(p.el);
    p.look = p.from = null;
  }
  // An off-screen face can be removed without ever crossing another
  // intersection threshold. No animation clock runs to clean it up then.
  if (root.MutationObserver && doc.documentElement) new root.MutationObserver(records => {
    if (!running.size || !records.some(r => Array.from(r.removedNodes).some(n => n.nodeType === 1))) return;
    let removed = false;
    for (const p of running) if (!p.el.isConnected) { release(p); removed = true; }
    if (removed) wake();
  }).observe(doc.documentElement, {subtree:true, childList:true});
  doc.addEventListener('visibilitychange', wake);
  preference?.addEventListener?.('change', () => {
    pointer = null;
    const now = clock();
    for (const p of running) {
      p.look = p.from = null;
      if (p.el.isConnected) draw(p, now);
    }
    wake();
  });
  // Coalesce pointer events before measuring faces. Touch gestures scroll
  // the conversation without requesting a new look sheet.
  let pointer = null;
  doc.addEventListener('pointermove', e => {
    if (reduced() || e.pointerType === 'touch' || doc.hidden) return;
    pointer = { x: e.clientX, y: e.clientY, at: clock() };
    for (const p of running) if (p.visible && p.mood === 'idle') { schedule(); break; }
  }, {passive:true});
  doc.addEventListener('pointerout', e => { if (!e.relatedTarget && pointer) { pointer = null; schedule(); } });
  function look(p, at) {
    if (reduced() || !p.visible || p.mood !== 'idle' || !p.el.isConnected) return;
    const r = p.el.getBoundingClientRect(), dx = at.x - r.left - r.width / 2, dy = at.y - r.top - r.height / 2;
    // The look sheet is 3 rows (up, level, down) of 3 columns (left, ahead, right); over the face it looks ahead.
    const a = Math.round(Math.atan2(dy, dx) / (Math.PI / 4)) * Math.PI / 4;
    const f = Math.hypot(dx, dy) < r.width / 4 ? 4 : 3 * (Math.round(Math.sin(a)) + 1) + Math.round(Math.cos(a)) + 1;
    if (p.look?.f === f) return;
    sheet(p.letter, 'look', p.color, p.cap).then(s => {
      if (pointer !== at || p.mood !== 'idle' || !p.visible || reduced() || !p.el.isConnected || clock()-at.at >= 2000) return;
      p.look = { sheet: s, f };
      schedule();
    }, error => root.console?.warn('clay wind: it does not look round', error));
  }

  function canvas(width, height) { const c = doc.createElement('canvas'); c.width = width; c.height = height; return c; }
  function image(src) {
    return new Promise((resolve, reject) => { const img = new root.Image(); img.onload = () => resolve(img); img.onerror = reject; img.src = src; });
  }
  // Multiply the clay by the colour as far as the mask covers it: the colour
  // where it is full, the clay as it is where it is empty (eyes, mouth, blush).
  function tint(pixels, mask, rgb) {
    for (let i = 0; i < pixels.length; i += 4) {
      const a = mask[i + 3] / 255;
      for (let c = 0; c < 3; c++) pixels[i + c] = Math.round(pixels[i + c] * (1 - a + a * rgb[c] / 255));
    }
    return pixels;
  }
  // Keep hot sheets bounded by their decoded RGBA size, not only their
  // number. A full-size idle animation alone occupies 6 MiB.
  const kept = 24, cacheBytes = 32 * 1024 * 1024;
  let bytes = 0;
  function cached(key) {
    const s = ready.get(key);
    if (s) { ready.delete(key); ready.set(key, s); }
    return s;
  }
  function keep(key, s) {
    s.key = key;
    s.bytes = s.frames * s.size * s.size * 4;
    if (s.bytes > cacheBytes) return;
    for (const [k, old] of ready) {
      if (ready.size < kept && bytes + s.bytes <= cacheBytes) break;
      bytes -= old.bytes;
      ready.delete(k);
    }
    bytes += s.bytes;
    ready.set(key, s);
  }
  function sheet(letter, mood, color, cap, still = false) {
    const key = letter + '/' + mood + '/' + color + cap + (still ? '/still' : '');
    if (ready.has(key)) return Promise.resolve(cached(key));
    if (!sheets.has(key)) {
      manifest ||= root.fetch(base + 'manifest.json').then(r => {
        if (!r.ok) throw new Error('characters-manifest');
        return r.json();
      }).catch(e => { manifest = null; throw e; });
      sheets.set(key, manifest.then(async m => {
        const spec = m.moods[mood], silhouette = Object.keys(m.silhouettes).find(k => m.silhouettes[k] === letter);
        if (!spec || !silhouette) throw new Error('characters-' + key);
        const file = pattern => base + pattern.replace('<silhouette>', silhouette).replace('<mood>', mood);
        const masks = [[m.mask, color], ...(m.caps || []).includes(silhouette) ? [[m.cap, cap]] : []];
        const [body, ...shapes] = await Promise.all([image(file(m.files)), ...masks.map(([pattern]) => image(file(pattern)))]);
        const size = m.size, full = spec.frames * size, width = still ? size : full;
        const from = still ? -(spec.still || 0) * size : 0, out = canvas(width, size), ctx = out.getContext('2d');
        ctx.drawImage(body, from, 0);
        const pixels = ctx.getImageData(0, 0, width, size);
        shapes.forEach((shape, i) => {
          const up = canvas(width, size).getContext('2d'), n = parseInt(masks[i][1].slice(1), 16);
          up.drawImage(shape, from, 0, full, size);
          tint(pixels.data, up.getImageData(0, 0, width, size).data, [n >> 16 & 255, n >> 8 & 255, n & 255]);
        });
        ctx.putImageData(pixels, 0, 0);
        const done = still ? { canvas: out, size, fps: m.fps, frames: 1, loop: false, still: 0 }
          : { canvas: out, size, fps: m.fps, frames: spec.frames, loop: spec.loop, still: spec.still || 0 };
        keep(key, done);
        return done;
      }).finally(() => sheets.delete(key)));
    }
    return sheets.get(key);
  }

  // Reduced motion holds one frame: the sheet's still (142: one with the prop in view), or the first.
  function frameOf(s, since, now) {
    if (reduced()) return s.still;
    const f = Math.floor(Math.max(0, now - since) * s.fps / 1000);
    return s.loop ? f % s.frames : Math.min(f, s.frames - 1);
  }
  function draw(p, now) {
    const t = p.from && !reduced() ? Math.max(0, Math.min(1, (now - p.fadeAt) / fade)) : 1;
    if (t >= 1) p.from = null;
    const shown = p.look ? p.look.sheet : p.now, f = p.look ? p.look.f : frameOf(p.now, p.at, now);
    const same = shown.canvas === p.drawn?.canvas && f === p.drawn.f && t === p.drawn.t;
    if (same) return;
    p.drawn = { canvas: shown.canvas, f, t };
    const ctx = p.el.getContext('2d'), size = p.now.size;
    ctx.clearRect(0, 0, size, size);
    // The two sheets add up, so the figure never thins out half way.
    if (p.from) {
      ctx.globalAlpha = 1 - t;
      ctx.drawImage(p.from.canvas, frameOf(p.from, p.fromAt, now) * size, 0, size, size, 0, 0, size, size);
      ctx.globalCompositeOperation = 'lighter';
    }
    ctx.globalAlpha = t;
    ctx.drawImage(shown.canvas, f * size, 0, size, size, 0, 0, size, size);
    ctx.globalAlpha = 1; ctx.globalCompositeOperation = 'source-over';
    if (p.badge) badge(ctx, size, p.badge, p.color);
    if (p.mood === 'waiting' && !p.w?.plainHeader) waiting(ctx, size, p.color);
  }
  // 159: a wind's trade on its clay figure, the trade chip's icon on a disc at
  // the bottom-right corner, where the figure leaves room beside its feet.
  function badge(ctx, size, icon, color) {
    const r = size * .15, cx = size * .82, cy = size * .8, unit = r * 1.25 / 16;
    ctx.save();
    ctx.beginPath(); ctx.arc(cx, cy, r, 0, 2 * Math.PI);
    ctx.fillStyle = '#FFFFFF'; ctx.fill();
    ctx.lineWidth = size * .012; ctx.strokeStyle = color; ctx.stroke();
    ctx.translate(cx - 8 * unit, cy - 8 * unit); ctx.scale(unit, unit);
    ctx.lineWidth = 1.6; ctx.lineCap = 'round'; ctx.lineJoin = 'round'; ctx.strokeStyle = '#262040';
    ctx.stroke(new root.Path2D(icon));
    ctx.restore();
  }
  // 168: a wind waiting for you says so on the figure, a speech bubble with «?» at the
  // top-right corner, white with the wind's colour like the badge, which keeps the bottom.
  function waiting(ctx, size, color) {
    const unit = size * .26 / 16;
    ctx.save();
    ctx.translate(size * .7, size * .04); ctx.scale(unit, unit);
    ctx.lineCap = 'round'; ctx.lineJoin = 'round';
    const bubble = new root.Path2D('M4 1h8a3 3 0 0 1 3 3v5a3 3 0 0 1-3 3H7l-3 3v-3a3 3 0 0 1-3-3V4a3 3 0 0 1 3-3Z');
    ctx.fillStyle = '#FFFFFF'; ctx.fill(bubble);
    ctx.lineWidth = size * .012 / unit; ctx.strokeStyle = color; ctx.stroke(bubble);
    ctx.lineWidth = 1.6; ctx.strokeStyle = '#262040';
    ctx.stroke(new root.Path2D('M6.2 5a1.9 1.9 0 1 1 2.6 1.8c-.6.3-.8.7-.8 1.3M8 10.2h.01'));
    ctx.restore();
  }
  // Share one clock. Cross-fades follow the display for 180 ms, then wake
  // only at the next sprite boundary. A completed one-shot uses no clock.
  let frame = 0, timer = 0;
  function active() {
    if (doc.hidden || reduced()) return false;
    for (const p of running) if (p.visible) return true;
    return false;
  }
  function wake() {
    if (active()) { schedule(); return; }
    if (frame) root.cancelAnimationFrame?.(frame);
    if (timer) root.clearTimeout(timer);
    frame = timer = 0;
  }
  function schedule(delay = 0) {
    if (frame || !active()) return;
    if (timer) { root.clearTimeout(timer); timer = 0; }
    if (delay > 20 && root.setTimeout) {
      timer = root.setTimeout(() => { timer = 0; schedule(); }, Math.ceil(delay));
    } else frame = root.requestAnimationFrame(tick);
  }
  function nextFrame(p, now) {
    if (p.from) return 0;
    if (p.look && pointer) return Math.max(0, pointer.at + 2000 - now);
    const s = p.now;
    if (!s.loop && frameOf(s, p.at, now) === s.frames - 1) return Infinity;
    const elapsed = Math.max(0, now - p.at), n = Math.floor(elapsed * s.fps / 1000);
    return (n + 1) * 1000 / s.fps - elapsed;
  }
  function tick(stamp) {
    frame = 0;
    if (!active()) return;
    const now = Math.max(stamp, clock());
    if (pointer && now - pointer.at >= 2000) pointer = null;
    let delay = Infinity;
    for (const p of running) {
      if (!p.el.isConnected) { if (p.placed) release(p); continue; }
      p.placed = true;
      if (!p.visible) continue;
      if (!pointer || p.mood !== 'idle') p.look = null;
      else if (p.pointer !== pointer) { p.pointer = pointer; look(p, pointer); }
      draw(p, now);
      delay = Math.min(delay, nextFrame(p, now));
    }
    if (Number.isFinite(delay)) schedule(delay);
  }

  function show(p, s, at = clock(), from = null) {
    const c = p.el = canvas(s.size, s.size);
    for (const name of ['class', 'data-wind', 'data-mood', 'aria-hidden', 'role', 'aria-label']) if (p.svg.getAttribute(name) !== null) c.setAttribute(name, p.svg.getAttribute(name));
    c.setAttribute('class', c.getAttribute('class') + ' winds-clay');
    p.now = s; p.at = at; p.visible = true;
    if (from && from.sheet !== s && !reduced() && !p.still) Object.assign(p, { from: from.sheet, fromAt: from.at, fadeAt: clock() });
    // A still face is drawn once (and again on a mood change): no animation loop for it.
    players.set(c, p);
    if (!p.still) { running.add(p); seen?.observe(c); }
    remember(p);
    draw(p, clock());
    schedule();
    return c;
  }
  // The sheet each wind showed last in each spot (the chat corner, a start
  // face): a face drawn again there goes on from it instead of popping.
  const last = new Map();
  function remember(p) {
    if (!p.w.id) return;
    last.delete(p.spot);
    if (last.size >= kept) last.delete(last.keys().next().value);
    last.set(p.spot, { look: p.letter + p.color + p.cap + p.still, key: p.now.key, mood: p.mood, at: p.at });
  }
  // Takes the face winds.js drew for a large spot and returns what to put on
  // the page: the clay when a sheet for it is already here, or that face,
  // swapped in place for the clay once its sheet loads. A `still` face holds
  // the sheet's still frame.
  const handed = new WeakMap();
  function play(svg, w, still = false) {
    // A face already handed here (winds.js plays the pelut and small Cares itself) or already clay stays as it is,
    // except that a caller playing it moves a face handed out still (167: the start faces call face(w) and play it).
    const known = handed.get(svg) || players.get(svg);
    if (known) { if (!still) animate(known); return svg; }
    // The clay is Cares, with its trade as a badge (159), or the minairó and the pelut in their own sheets; the other packs stay drawn.
    const avatar = svg.getAttribute('data-avatar');
    if (!w || (avatar && avatar !== 'minairo' && avatar !== 'pelut')) return svg;
    // The pre-rendered Pelut sheet is a ball. Keep the animated SVG for custom shapes.
    if (avatar === 'pelut' && (svg.getAttribute('data-shape') || 'o') !== 'o') return svg;
    const letter = avatar || ('onsguw'.includes(String(w.style || '')[2]) ? w.style[2] : 'o'), color = /^#[\da-f]{6}$/i.test(w.color || '') ? w.color : '#F5B45D';
    // The minairó's barretina colour, as winds.js picked it for this wind.
    const cap = svg.getAttribute('data-barretina') || '';
    const p = { w, svg, letter, color, cap, still, badge: root.gregalWinds.kitIcon(svg.getAttribute('data-kit')), mood: svg.getAttribute('data-mood') || 'idle', spot: w.id + '|' + svg.getAttribute('class') }, key = letter + '/' + p.mood + '/' + color + cap + (still ? '/still' : '');
    handed.set(svg, p);
    const before = w.id && last.get(p.spot);
    const same = before?.look === letter + color + cap + still && ready.has(before.key)
      ? { ...before, sheet: cached(before.key) } : null;
    if (ready.has(key)) return show(p, cached(key), same?.key === key ? same.at : clock(), same);
    const mood = p.mood;
    if (same) { p.mood = same.mood; return change(show(p, same.sheet, same.at), mood); }
    sheet(letter, mood, color, cap, still).then(s => {
      if (!svg.isConnected) return;
      const c = show(p, s);
      svg.replaceWith(c);
      if (still && !p.still) moving(p);
      if (svg.getAttribute('data-mood') !== mood) change(c, svg.getAttribute('data-mood'));
    }, error => { handed.delete(svg); root.console?.warn('clay wind: the drawn face stays', error); });
    return svg;
  }
  // A still face that starts moving: into the loop, on its mood's whole sheet. One not shown yet does it in play().
  function animate(p) {
    if (!p.still) return;
    p.still = false;
    if (!p.el) return;
    running.add(p); seen?.observe(p.el);
    moving(p);
  }
  function moving(p) {
    const mood = p.mood;
    sheet(p.letter, mood, p.color, p.cap).then(s => {
      if (p.mood !== mood) return;
      p.now = s; p.at = clock();
      remember(p);
      draw(p, p.at);
      schedule();
    }, error => root.console?.warn('clay wind: the still frame stays', error));
  }
  function change(el, mood) {
    const p = players.get(el);
    if (!p) return root.gregalWinds.mood(el, mood);
    if (mood === 'idle' && root.gregalWinds.hasNews(p.w.id)) mood = 'news';
    if (p.mood === mood) return el;
    p.mood = mood; p.look = null;
    root.gregalWinds.mood(p.svg, mood);
    for (const name of ['data-mood', 'aria-hidden', 'role', 'aria-label']) {
      if (p.svg.getAttribute(name) === null) el.removeAttribute(name); else el.setAttribute(name, p.svg.getAttribute(name));
    }
    // A still face that a caller set moving meanwhile (animate) has its whole sheet on the way: this one is stale.
    const still = p.still;
    sheet(p.letter, mood, p.color, p.cap, still).then(s => {
      if (p.mood !== mood || p.still !== still) return;
      if (!reduced() && !p.still) { p.from = p.now; p.fromAt = p.at; p.fadeAt = clock(); }
      p.now = s; p.at = clock();
      remember(p);
      draw(p, p.at);
      schedule();
    }, () => {
      if (p.mood !== mood) return;
      release(p);
      handed.delete(p.svg);
      el.replaceWith(p.svg);
      wake();
    });
    return el;
  }
  root.gregalCharacters = { play, mood: change, tint };
})(window);
