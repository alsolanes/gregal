// Commit, PR i worktrees des de la pàgina Canvis.
//
// Els diàlegs són accions de l'usuari: el que s'hi escriu va tal qual a
// /api/git/commit, /api/git/pr o /api/worktrees/apply. «Suggereix» només
// omple el camp amb una proposta del rol chat feta a partir del diff.

import { t as T } from './i18n.js';

const G = () => window.gregal;
const $ = id => document.getElementById(id);

async function j(url, opts) {
  const r = await G().api(url, opts);
  if (!r.ok) throw Object.assign(new Error((await r.text()).trim() || ('HTTP ' + r.status)), { status: r.status });
  return r.json();
}

function el(tag, cls, text) {
  const n = document.createElement(tag);
  if (cls) n.className = cls;
  if (text != null) n.textContent = text;
  return n;
}

function btn(label, cls, onclick) {
  const b = el('button', cls || 'ghost', label);
  b.type = 'button';
  b.onclick = onclick;
  return b;
}

// modal crea un <dialog> amb títol, pista, cos i fila d'accions.
function modal(title, hint) {
  const d = el('dialog', 'gitflow-dialog');
  const heading = el('h2', '', title);
  d.setAttribute('aria-label', title);
  d.append(heading);
  if (hint) d.append(el('p', 'gitflow-hint', hint));
  const body = el('div', 'gitflow-body');
  const status = el('p', 'gitflow-status');
  status.setAttribute('role', 'status');
  const actions = el('div', 'gitflow-actions');
  d.append(body, status, actions);
  d.addEventListener('close', () => d.remove());
  document.body.append(d);
  return { d, body, status, actions };
}

function field(label, input) {
  const wrap = el('label', 'gitflow-field');
  wrap.append(el('span', '', label), input);
  return wrap;
}

function refreshChanges() { $('changesRefresh')?.click(); }

function report(ok, summary) {
  try { G().activityItem('git', ok ? T('git.done') : T('git.failed').replace(/:\s*$/, ''), summary, ok ? 'ok' : 'bad'); } catch (e) {}
}

// busy desactiva els botons mentre dura una petició.
async function busy(m, fn) {
  const bs = [...m.actions.querySelectorAll('button')];
  bs.forEach(b => { b.disabled = true; });
  try { return await fn(); }
  finally { bs.forEach(b => { b.disabled = false; }); }
}

async function suggest(m, kind, apply) {
  m.status.textContent = T('git.suggesting');
  try {
    const r = await j('/api/git/suggest', { method: 'POST', body: JSON.stringify({ kind }) });
    apply(r);
    m.status.textContent = '';
  } catch (e) { m.status.textContent = T('git.failed') + e.message; }
}

function selection(rows) {
  const files = rows.filter(row => row.check.checked).map(row => row.file);
  if (!files.length || files.some(f => !f.path || !f.revision)) return null;
  return {
    paths: files.map(f => f.path),
    revisions: Object.fromEntries(files.map(f => [f.path, f.revision])),
  };
}

export function commitDialog() {
  const changes = window.gregalPanels?.changes;
  let review = changes?.snapshot();
  if (!review) { refreshChanges(); return; }
  const m = modal(T('git.commitTitle'), T('git.commitHint'));
  m.d.classList.add('git-commit');
  const msg = el('textarea', 'gitflow-text');
  msg.rows = 4;
  const count = el('strong');
  count.setAttribute('aria-live', 'polite');
  const filter = el('input', 'diff-filter');
  filter.type = 'search';
  filter.placeholder = T('changes.filter');
  filter.setAttribute('aria-label', filter.placeholder);
  const list = el('div', 'git-files');
  const empty = el('div', 'activity-empty', T('changes.noResults'));
  list.setAttribute('role', 'group');
  list.setAttribute('aria-label', T('git.selected'));
  let rows = [], pending = false, previous = '', stale = false, request;
  let onlySelected = false;
  const showPick = btn(T('git.showPick'), 'ghost tiny git-show-pick', () => {
    onlySelected = !onlySelected;
    filter.value = '';
    applyFilter();
    list.scrollTop = 0;
  });
  const filters = el('div', 'git-filters');
  filters.append(filter, showPick);
  function applyFilter() {
    const query = filter.value.trim().toLowerCase();
    if (!rows.some(r => r.check.checked)) onlySelected = false;
    let hidden = 0;
    for (const {row, file, check} of rows) {
      const match = !query || [file.path, file.old_path].some(p => p?.toLowerCase().includes(query));
      row.hidden = onlySelected ? !check.checked : !match;
      if (row.hidden && check.checked) hidden++;
    }
    empty.hidden = rows.some(r => !r.row.hidden);
    showPick.setAttribute('aria-pressed',String(onlySelected));
    showPick.textContent = onlySelected ? T('git.showAll') :
      hidden ? T('git.outside').replace('{n}',hidden) : T('git.showPick');
    showPick.disabled = !rows.some(r => r.check.checked);
    filter.disabled = onlySelected;
  }
  filter.oninput = () => { applyFilter(); list.scrollTop = 0; };
  const tracked = btn(T('git.tracked'), 'ghost tiny', () => {
    for (const {file, check} of rows) if (!file.untracked && !file.local && !file.truncated && file.revision) check.checked = true;
    update();
  });
  const clear = btn(T('git.clear'), 'ghost tiny', () => {
    for (const {check} of rows) check.checked = false;
    update();
  });
  const head = el('div', 'git-files-head');
  head.append(count, tracked, clear);
  const undo = btn(T('git.restore'), 'ghost tiny', () => {
    msg.value = previous; undo.hidden = true; msg.focus(); update();
  });
  undo.hidden = true;
  const propose = btn(T('git.suggest'), 'ghost', () => submit(true));
  const cancel = btn(T('git.cancel'), 'ghost', () => m.d.close());
  const commit = btn(T('git.commitDo'), 'primary', () => submit(false));
  const reload = btn(T('git.reviewAgain'), 'ghost', async () => {
    if (!review.current()) { m.d.close(); refreshChanges(); return; }
    reload.disabled = true;
    await changes.load();
    const next = changes.snapshot();
    if (!review.current() || !next) { m.d.close(); return; }
    review = next;
    render(false);
    m.status.textContent = T('git.stale');
    stale = false; reload.disabled = false; update();
  });
  function update() {
    const n = rows.filter(row => row.check.checked).length;
    count.textContent = T('git.files') + '  ' + n + ' / ' + rows.length;
    const locked = pending || stale;
    const loading = rows.some(r => r.check.checked && !r.file.revision);
    if (loading && !stale) m.status.textContent = T('changes.reading');
    else if (m.status.textContent === T('changes.reading')) m.status.textContent = '';
    tracked.disabled = locked || !rows.some(r => !r.file.local && !r.file.untracked && !r.file.truncated && r.file.revision && !r.check.checked);
    clear.disabled = locked || !n;
    for (const {check} of rows) check.disabled = locked;
    if (!filters.hidden) applyFilter();
    undo.disabled = pending;
    cancel.disabled = pending && !request;
    msg.readOnly = pending;
    propose.disabled = locked || !n || loading;
    commit.disabled = propose.disabled || !msg.value.trim();
    reload.hidden = !stale;
  }
  function render(preselect) {
    list.replaceChildren();
    rows = review.files.map(file => {
      const row = el('label', 'git-file');
      const check = el('input');
      check.type = 'checkbox';
      check.checked = preselect && !file.local && !file.untracked && !file.truncated && !!file.revision;
      const name = file.status === 'renamed' ? file.old_path + ' → ' + file.path : file.path;
      const path = el('span', 'git-path', name);
      path.title = name;
      row.append(check, path);
      if (file.local || file.untracked) row.append(el('span', 'git-note', T(file.local ? 'git.local' : 'git.new')));
      else if (file.status === 'deleted') row.append(el('span', 'git-note', T('changes.deleted')));
      const delta = el('span', 'dfstat');
      if (file.added) delta.append(el('b', 'add', '+' + file.added));
      if (file.removed) delta.append(el('b', 'del', '−' + file.removed));
      row.append(delta);
      list.append(row);
      check.onchange = async () => {
        if (!check.checked || file.revision || !file.deferred) return;
        try {
          const full = await review.preview(file);
          if (!row.isConnected || !check.checked || file.revision) return;
          file.revision = full.revision;
          if (full.added) delta.append(el('b','add','+' + full.added));
        } catch (e) {
          if (!row.isConnected || !check.checked || file.revision) return;
          stale = true;
          m.status.textContent = T('git.failed') + e.message;
          check.checked = false;
        }
        update();
      };
      return { file, check, row };
    });
    filters.hidden = rows.length <= 8;
    onlySelected = false;
    filter.value = '';
    empty.hidden = true;
    list.append(empty);
  }
  async function submit(suggesting) {
    const pick = selection(rows);
    if (pending || stale || (!suggesting && !msg.value.trim())) return;
    if (!pick || !review.current()) {
      stale = true; m.status.textContent = T('git.stale'); update(); return;
    }
    const payload = suggesting ? {kind: 'commit', ...pick} : {message: msg.value, ...pick};
    request = suggesting ? new AbortController() : null;
    pending = true; update();
    m.status.textContent = suggesting ? T('git.suggesting') : '';
    try {
      const result = await j(suggesting ? '/api/git/suggest' : '/api/git/commit',
        { method: 'POST', body: JSON.stringify(payload), signal: request?.signal });
      if (!review.current() || !m.d.open) { m.d.close(); return; }
      if (suggesting) {
        previous = msg.value; msg.value = result.message || previous;
        undo.hidden = !previous || previous === msg.value;
        m.status.textContent = '';
      } else {
        report(true, result.summary); m.d.close(); refreshChanges();
      }
    } catch (e) {
      stale = e.status === 409;
      m.status.textContent = T('git.failed') + e.message;
      if (!suggesting && review.current()) report(false, e.message);
    } finally { pending = false; update(); }
  }
  m.d.addEventListener('cancel', e => { if (pending && !request) e.preventDefault(); });
  m.d.addEventListener('close', () => request?.abort());
  list.onchange = update;
  msg.oninput = () => { commit.disabled = pending || stale || propose.disabled || !msg.value.trim(); };
  m.body.append(head, filters, list, field(T('git.message'), msg), undo);
  m.actions.append(propose, reload, cancel, commit);
  render(true);
  update();
  m.d.showModal();
  (propose.disabled ? (filters.hidden ? rows[0].check : filter) : msg).focus();
}

export function prDialog() {
  const m = modal(T('git.prTitle'), T('git.prHint'));
  const title = el('input', 'gitflow-input');
  const body = el('textarea', 'gitflow-text');
  body.rows = 8;
  const base = el('input', 'gitflow-input');
  const draft = el('input');
  draft.type = 'checkbox';
  const draftRow = el('label', 'gitflow-check');
  draftRow.append(draft, el('span', '', T('git.draft')));
  m.body.append(field(T('git.title'), title), field(T('git.body'), body), field(T('git.base'), base), draftRow);
  m.actions.append(
    btn(T('git.suggest'), 'ghost', () => busy(m, () => suggest(m, 'pr', r => { title.value = r.title || ''; body.value = r.body || ''; }))),
    btn(T('git.cancel'), 'ghost', () => m.d.close()),
    btn(T('git.prDo'), 'primary', () => busy(m, async () => {
      if (!title.value.trim()) { title.focus(); return; }
      try {
        const r = await j('/api/git/pr', { method: 'POST', body: JSON.stringify({ title: title.value, body: body.value, base: base.value.trim(), draft: draft.checked }) });
        m.status.textContent = r.summary;
        report(true, r.summary);
        refreshChanges();
      } catch (e) { m.status.textContent = T('git.failed') + e.message; report(false, e.message); }
    })),
  );
  m.d.showModal();
  title.focus();
}

export async function worktreeDialog(name) {
  const m = modal(T('git.wtTitle') + ' · ' + name, T('git.wtHint'));
  const pre = el('pre', 'gitflow-diff', '…');
  m.body.append(pre);
  m.d.showModal();
  try {
    const r = await j('/api/worktrees/apply', { method: 'POST', body: JSON.stringify({ name, how: 'diff' }) });
    pre.textContent = (r.diff || '').trim() ? r.diff + (r.truncated ? '\n' + T('git.wtTruncated') : '') : T('git.wtEmpty');
  } catch (e) { pre.textContent = T('git.failed') + e.message; }
  const apply = how => busy(m, async () => {
    try {
      const r = await j('/api/worktrees/apply', { method: 'POST', body: JSON.stringify({ name, how }) });
      m.status.textContent = r.summary;
      report(true, r.summary);
    } catch (e) { m.status.textContent = T('git.failed') + e.message; report(false, e.message); }
  });
  m.actions.append(
    btn(T('git.cancel'), 'ghost', () => m.d.close()),
    btn(T('git.wtMerge'), 'ghost', () => apply('merge')),
    btn(T('git.wtPatch'), 'primary', () => apply('patch')),
  );
}

// El botó «Porta al repo principal» només surt a les sessions que treballen
// dins d'un worktree de gregal.
async function refreshWorktreeButton() {
  const b = $('changesWorktree');
  if (!b) return;
  try {
    const r = await j('/api/worktrees');
    b.hidden = !r.current;
    b.dataset.name = r.current || '';
  } catch (e) { b.hidden = true; }
}

function init() {
  const c = $('changesCommit'), p = $('changesPR'), w = $('changesWorktree');
  if (c) c.onclick = () => commitDialog();
  if (p) p.onclick = () => prDialog();
  if (w) w.onclick = () => { if (w.dataset.name) worktreeDialog(w.dataset.name); };
  const page = $('canvisPage');
  if (page && 'MutationObserver' in window) {
    new MutationObserver(() => { if (!page.hidden) refreshWorktreeButton(); })
      .observe(page, { attributes: true, attributeFilter: ['hidden'] });
  }
  $('changesRefresh')?.addEventListener('click', refreshWorktreeButton);
  window.gregalGitflow = { commitDialog, prDialog, worktreeDialog };
}

if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
else init();
