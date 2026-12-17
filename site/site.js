// Gregal: la web. Tres coses: l'idioma, la rosa dels vents i el camp de vent.
(() => {
  'use strict';
  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => [...r.querySelectorAll(s)];

  // Idioma: el català és al document; l'anglès, als atributs data-en.
  const TITOLS = {
    ca: 'Gregal · L’assistent que viu al teu servidor',
    en: 'Gregal · The assistant that lives on your server',
  };
  let lang = 'ca';
  function posaLang(l) {
    if (l === lang) return;
    for (const e of $$('[data-en]')) {
      if (e.dataset.ca === undefined) e.dataset.ca = e.innerHTML;
      e.innerHTML = l === 'en' ? e.dataset.en : e.dataset.ca;
    }
    for (const a of $$('[data-href-en]')) {
      if (!a.dataset.hrefCa) a.dataset.hrefCa = a.getAttribute('href');
      a.setAttribute('href', l === 'en' ? a.dataset.hrefEn : a.dataset.hrefCa);
    }
    lang = l;
    document.documentElement.lang = l;
    document.title = TITOLS[l];
    const b = $('#lang');
    b.textContent = l === 'en' ? 'CA' : 'EN';
    b.setAttribute('aria-label', l === 'en' ? 'Canvia la llengua al català' : 'Change language to English');
    try { localStorage.setItem('gregal_site_lang', l); } catch (e) {}
  }
  let desat = '';
  try { desat = localStorage.getItem('gregal_site_lang') || ''; } catch (e) {}
  const vol = desat || (/^(ca|es|oc|gl|eu)\b/i.test(navigator.language || '') ? 'ca' : 'en');
  posaLang(vol);
  $('#lang').addEventListener('click', () => posaLang(lang === 'en' ? 'ca' : 'en'));

  // La rosa: sis rumbs, sis espais. L'agulla gira cap al triat.
  const dial = $('.rosa-dial');
  const tabs = $$('[role=tab]', dial);
  const panels = $$('.rosa-panels article');
  const ticks = $('.ticks', dial);
  for (let i = 0; i < 24; i++) {
    const l = document.createElementNS('http://www.w3.org/2000/svg', 'line');
    const llarg = i % 4 === 0 ? 14 : 7;
    l.setAttribute('y1', -150); l.setAttribute('y2', -150 + llarg);
    l.setAttribute('transform', `rotate(${i * 15})`);
    ticks.append(l);
  }
  const radi = () => dial.style.setProperty('--r', dial.clientWidth * 0.47 + 'px');
  radi(); addEventListener('resize', radi);
  let girat = 0;
  function tria(tab, focus) {
    for (const t of tabs) { const on = t === tab; t.setAttribute('aria-selected', on); t.tabIndex = on ? 0 : -1; }
    for (const p of panels) p.hidden = p.dataset.k !== tab.dataset.k;
    // El camí més curt: l'agulla no fa la volta sencera per anar al rumb del costat.
    const a = parseFloat(tab.style.getPropertyValue('--a'));
    girat += ((a - girat) % 360 + 540) % 360 - 180;
    $('#agulla').style.transform = `rotate(${girat}deg)`;
    if (focus) tab.focus();
  }
  tabs.forEach((t, i) => {
    t.addEventListener('click', () => tria(t));
    t.addEventListener('keydown', e => {
      const d = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
      if (!d) return;
      e.preventDefault();
      tria(tabs[(i + d + tabs.length) % tabs.length], true);
    });
  });
  tria(tabs[0]);

  // Copia les ordres.
  for (const b of $$('.copy')) b.addEventListener('click', async () => {
    try { await navigator.clipboard.writeText(b.dataset.copy); } catch (e) { return; }
    const abans = b.textContent;
    b.textContent = lang === 'en' ? 'Copied' : 'Copiat';
    setTimeout(() => { b.textContent = abans; }, 1400);
  });

  // El vent: ratxes que segueixen un camp suau, de ponent a llevant amb el
  // gir del gregal. Amb «menys moviment» es pinta un sol cop i prou.
  const c = $('#vent');
  const g = c.getContext('2d');
  const quiet = matchMedia('(prefers-reduced-motion: reduce)').matches;
  let W = 0, H = 0, ratxes = [], viu = true, t = 0;
  const camp = (x, y, k) => {
    const u = x / W, v = y / H;
    return Math.sin(v * 5.2 + k * .22) * .42 + Math.cos(u * 3.4 - k * .15) * .3 + (v - .45) * .5;
  };
  const nova = (inici) => ({
    x: inici ? Math.random() * W : -20, y: Math.random() * H,
    v: 1.2 + Math.random() * 2.6, vida: 90 + Math.random() * 220, a: .16 + Math.random() * .5,
  });
  function mida() {
    const dpr = Math.min(devicePixelRatio || 1, 2);
    W = c.clientWidth; H = c.clientHeight;
    c.width = W * dpr; c.height = H * dpr;
    g.setTransform(dpr, 0, 0, dpr, 0, 0);
    g.fillStyle = '#0D1417'; g.fillRect(0, 0, W, H);
    ratxes = Array.from({ length: Math.round(Math.min(700, W * H / 1900)) }, () => nova(true));
  }
  function pas() {
    g.fillStyle = 'rgba(13,20,23,.045)';
    g.fillRect(0, 0, W, H);
    g.lineWidth = 1.1; g.lineCap = 'round';
    for (let i = 0; i < ratxes.length; i++) {
      const r = ratxes[i];
      const ang = camp(r.x, r.y, t);
      const nx = r.x + Math.cos(ang) * r.v, ny = r.y + Math.sin(ang) * r.v;
      g.strokeStyle = `rgba(127,178,229,${r.a})`;
      g.beginPath(); g.moveTo(r.x, r.y); g.lineTo(nx, ny); g.stroke();
      r.x = nx; r.y = ny;
      if (--r.vida < 0 || nx > W + 20 || ny < -20 || ny > H + 20) ratxes[i] = nova(false);
    }
    t += .016;
  }
  function bucle() { if (viu) pas(); requestAnimationFrame(bucle); }
  mida();
  addEventListener('resize', mida);
  if (quiet) { for (let i = 0; i < 260; i++) pas(); }
  else {
    for (let i = 0; i < 90; i++) pas();
    new IntersectionObserver(e => { viu = e[0].isIntersecting; }).observe(c);
    document.addEventListener('visibilitychange', () => { if (document.hidden) viu = false; else viu = true; });
    bucle();
  }
})();
