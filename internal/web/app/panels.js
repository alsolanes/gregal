// Gregal 1.1 — panells de l'escriptori.
//
// index.html continua sent la conversa; aquí hi ha el que converteix la
// finestra en una eina de treball: pestanyes de sessió, revisió de canvis
// amb accepta/descarta per hunk, arbre de fitxers, terminal de processos
// llargs i un composer amb ordres / i mencions @.
//
// El pont amb la pàgina és window.gregal (api, refresh, sys, activityItem…).

import { office } from './office.js';
import { convs, projectIcons, transcriptTurns } from './convs.js';
import { prefs } from './prefs.js';
import { collective } from './collective.js';
import { attach } from './attach.js';
import { aplica as aplicaIdioma, t as T, tEn, defineixPerDefecte, idioma } from './i18n.js';
import { flows } from './flows.js';
import { workshop } from './workshop.js';
import { shellTerm } from './shell-term.js';

const G = () => window.gregal;
const $ = id => document.getElementById(id);
const esc = s => String(s == null ? '' : s)
  .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

async function j(url, opts) {
  const r = await G().api(url, opts);
  if (!r.ok) throw new Error((await r.text()) || ('HTTP ' + r.status));
  return r.json();
}

function renderSessionTranscript(transcript, busy) {
  const cards = new Map();
  let grouped = false, groupTools = 0, lastAssistantText = '', toolCount = 0, activeGroup = null;
  const closeGroup = (failed, stopped) => {
    if (grouped) G().endWorkGroup({ tools: groupTools, failed: !!failed, stopped: !!stopped });
    grouped = false; activeGroup = null;
    groupTools = 0;
  };
  // Un bloc per torn i la resposta final a fora, com en directe (convs.js).
  const plan = transcriptTurns(transcript);
  (Array.isArray(transcript) ? transcript : []).forEach((m, i) => {
    if (!m || typeof m !== 'object') return;
    if (m.role === 'user') {
      closeGroup(false);
      if ((m.content || '').trim()) G().add('u', '', G().md(m.content));
      return;
    }
    if (m.role === 'assistant') {
      const calls = Array.isArray(m.tool_calls) ? m.tool_calls : [];
      if (plan.inGroup.has(i) && !grouped && G().beginWorkGroup) { activeGroup = G().beginWorkGroup(); grouped = true; }
      if (!plan.inGroup.has(i)) closeGroup(false);
      if ((m.content || '').trim()) {
        lastAssistantText = m.content.trim();
        const el = G().add('a', '', G().md(m.content));
        if (grouped && el) { if (!plan.finals.has(i)) el.classList.add('working'); G().intoWorkGroup?.(el); }
      }
      calls.forEach(call => {
        const fn = call && call.function || {};
        const card = G().toolCard?.(fn.name || '', fn.arguments || '');
        if (call && call.id) cards.set(call.id, { card, name: fn.name || '' });
        groupTools++; toolCount++;
      });
      if (plan.unfinished.has(i) && !(busy && i === transcript.length - 1)) closeGroup(false, true);
      return;
    }
    if (m.role === 'tool') {
      const hit = cards.get(m.tool_call_id);
      if (hit) {
        G().toolCardDone?.(hit.card, hit.name || m.name || '', m.content || '');
        cards.delete(m.tool_call_id);
      } else {
        G().toolCardDone?.(null, m.name || 'tool', m.content || '');
      }
    }
    // Un torn acabat sense resposta (aturat): el bloc es queda obert.
    if (plan.unfinished.has(i) && !(busy && i === transcript.length - 1)) closeGroup(false, true);
  });
  const pendingCards = Array.from(cards.values()).map(hit => hit.card).filter(Boolean);
  if (busy) {
    if (!grouped && G().beginWorkGroup) { activeGroup = G().beginWorkGroup(); grouped = true; }
  } else {
    pendingCards.forEach(card => {
      card.classList?.remove('pending'); card.classList?.add('interrupted');
      const mark = card.querySelector?.('.tspin'); if (mark) mark.textContent = '■';
      G().stepChips?.(card);
    });
    closeGroup(pendingCards.length > 0);
  }
  return { pendingCards, lastAssistantText, steps: toolCount, tools: toolCount, workGroup: activeGroup };
}

// Quan una sessió encara treballa, la conversa desada només té el missatge
// de l'usuari. Reconstruïm el tram visible a partir dels events durables del
// torn perquè canviar de pestanya no faci desaparèixer el progrés.
function renderActiveRunEvents(events) {
  const pending = new Map();
  let grouped = false, activeGroup = null, toolCount = 0, lastAssistantText = '';
  let tokenText = '', liveElement = null, liveText = '', lastKind = '';
  const flushTokens = () => {
    if (!tokenText) return;
    const text = tokenText; tokenText = '';
    const el = G().add('a', '', G().md(text));
    if (grouped && el) G().intoWorkGroup?.(el);
    lastAssistantText = text.trim();
    liveElement = el; liveText = text;
  };
  const payload = e => {
    if (!e || !e.payload) return {};
    if (typeof e.payload === 'object') return e.payload;
    try { return JSON.parse(e.payload); } catch (x) { return {}; }
  };
  (Array.isArray(events) ? events : []).forEach(e => {
    if (!e || !e.kind) return;
    if (e.kind === 'progress' || e.kind === 'run_queued' || e.kind === 'run_started') return;
    const d = payload(e);
    lastKind = e.kind;
    if (e.kind === 'token') { tokenText += e.text || ''; return; }
    // El torn va refer la crida: el text que duia aquell intent ja no val.
    if (e.kind === 'steer_restart') { tokenText = ''; return; }
    flushTokens();
    if (e.kind === 'thinking') {
      const text = String(d.text || e.text || '').replace(/^💭\s*/, '').trim();
      if (text) {
        const row = G().add('t', '', '<details class="tool thinking"><summary><span class="tspin" aria-hidden="true"></span><b>' + esc(T('ui.thinking')) + '</b></summary><div class="out">' + G().md(text.slice(0, 2000)) + '</div></details>');
        if (grouped && row) G().intoWorkGroup?.(row);
      }
    } else if (e.kind === 'tool_call') {
      if (!grouped && G().beginWorkGroup) { activeGroup = G().beginWorkGroup(); grouped = true; }
      const name = String(d.name || e.text || T('actk.tool'));
      const card = G().toolCard?.(name, d.args || '');
      if (d.id && card?.dataset) card.dataset.callId = d.id;
      const list = pending.get(name) || []; list.push(card); pending.set(name, list);
      toolCount++;
    } else if (e.kind === 'visual_checkpoint') {
      window.gregalVisual?.(activeGroup, d);
    } else if (e.kind === 'tool_result') {
      const name = String(d.name || T('actk.tool'));
      const list = pending.get(name) || [];
      const idx = d.id ? list.findIndex(el => el?.dataset?.callId === d.id) : -1;
      G().toolCardDone?.((idx < 0 ? list.shift() : list.splice(idx,1)[0]) || null, name, d.output || e.text || '', null, d.exit_code);
      window.gregalVisual?.(activeGroup, d);
      if (list.length) pending.set(name, list); else pending.delete(name);
    } else if (e.kind === 'text') {
      const text = String(e.text || d.text || '').trim();
      if (text && text !== lastAssistantText) {
        const el = G().add('a', '', G().md(text));
        if (grouped && el) G().intoWorkGroup?.(el);
        lastAssistantText = text;
      }
    } else if (e.kind === 'error' || e.kind === 'blocked' || e.kind === 'review' || e.kind === 'activity') {
      const text = String(e.text || '').trim();
      if (text) {
        const row = G().add('t', '', '<div class="tool">' + esc(text) + '</div>');
        if (grouped && row) G().intoWorkGroup?.(row);
      }
    }
  });
  flushTokens();
  const pendingCards = Array.from(pending.values()).flat().filter(Boolean);
  return { pendingCards, lastAssistantText, steps: toolCount, tools: toolCount, workGroup: activeGroup,
    liveElement: lastKind === 'token' ? liveElement : null, liveText: lastKind === 'token' ? liveText : '' };
}

async function activeRunEvents(id) {
  const headers = { 'X-Gregal-Session': id };
  const activeResp = await G().api('/api/active', { headers });
  if (!activeResp.ok) return null;
  const activeData = await activeResp.json();
  const active = activeData.active;
  const pendingKeys = new Set(activeData.pending_interactions || []);
  if (!active || active.task == null) return null;
  const events = [];
  let after = 0;
  // Cada petició té un màxim de 500 events; el cursor permet recuperar una
  // execució llarga sense truncar el seu inici.
  for (;;) {
    const resp = await G().api('/api/v2/events?session=' + encodeURIComponent(id) + '&run_id=' + encodeURIComponent(active.id) + '&after=' + after + '&limit=500', { headers });
    if (!resp.ok) throw new Error(await resp.text());
    const data = await resp.json();
    const batch = Array.isArray(data.events) ? data.events : [];
    events.push(...batch.filter(e => Number(e.run_id) === Number(active.id)));
    const next = Number(data.next) || after;
    if (!batch.length || next <= after) break;
    after = next;
    if (batch.length < 500) break;
  }
  const terminal = events.find(e => ['run_completed','run_failed','run_cancelled'].includes(e.kind));
  const pending = events.filter(e => ['approve_request','question_request'].includes(e.kind)).flatMap(e => {
    let value = e.payload || {};
    if (typeof value === 'string') { try { value = JSON.parse(value); } catch (x) { return []; } }
    return pendingKeys.has(value.key) ? [{ event: e.kind, value }] : [];
  });
  return { active, events, next: terminal ? Number(terminal.id) - 1 : after, pending: terminal ? [] : pending };
}

// ---------------------------------------------------------------- sessions

export const sessions = {
  current: 'default',
  _error: '',
  _lastList: [],
  _lastOkAt: 0,
  _drafts: null,
  _draftKey: 'gregal_draft_sessions',
  drafts() {
    if (this._drafts) return this._drafts;
    try {
      const saved = JSON.parse(localStorage.getItem(this._draftKey) || '{}');
      this._drafts = saved && typeof saved === 'object' && !Array.isArray(saved) ? saved : {};
    } catch (e) { this._drafts = {}; }
    return this._drafts;
  },
  hasUnsent(id) {
    return !!(this.drafts()[id]?.trim() || G().hasDraftExtras?.(id));
  },
  cycle(direction) {
    const list = this._lastList;
    const index = list.findIndex(s => s.id === this.current);
    if (index < 0 || list.length < 2) return;
    const id = list[(index + direction + list.length) % list.length].id;
    return this.switchTo(id).then(() => { if (this.current === id) $('in')?.focus?.(); });
  },
  saveDraft() {
    const input = $('in');
    if (!input) return;
    const drafts = this.drafts();
    const before = drafts[this.current];
    if (input.value) drafts[this.current] = input.value;
    else delete drafts[this.current];
    try { localStorage.setItem(this._draftKey, JSON.stringify(drafts)); } catch (e) {}
    if (before !== input.value && convs.drawDrafts) {
      clearTimeout(this._draftTimer);
      this._draftTimer = setTimeout(() => convs.drawDrafts?.(), 220);
    }
  },
  restoreDraft(id) {
    const input = $('in');
    if (!input) return;
    input.value = this.drafts()[id] || '';
    input.dispatchEvent(new Event('input'));
  },
  setError(message) {
    this._error = message || '';
    this._firma = null;
    this.render(this._lastList);
  },
  async init() {
    try { this.current = localStorage.getItem('gregal_session') || 'default'; } catch (e) {}
    window.gregalSession = this.current;
    const input = $('in');
    if (input) input.addEventListener('input', () => this.saveDraft());
    this.restoreDraft(this.current);
    const save = () => this.saveDraft();
    window.addEventListener('pagehide', save);
    window.addEventListener('beforeunload', save);
    await this.switchTo(this.current);
  },
  _listVersion: 0,
  async list() {
    const version = ++this._listVersion;
    try {
      const list = (await j('/api/sessions/live')).sessions || [];
      if (version !== this._listVersion) return this._lastList;
      this._lastList = list;
      this._lastOkAt = Date.now();
      this._error = '';
      return list;
    } catch (e) {
      if (version === this._listVersion) this._error = T('sessions.loadFailed') + String(e.message || e);
      return this._lastList;
    }
  },
  // Accepta la llista ja demanada: el sondeig de cada 5s la demanava, i
  // després render() la tornava a demanar. Dues peticions cada cinc segons
  // per pintar la mateixa fila.
  async render(llista) {
    const bar = $('sessionTabs');
    if (!bar) return;
    const list = llista || await this.list();
    convs.updateLiveSessions?.(list);
    // Si res no ha canviat, no toquem el DOM: repintar la barra mentre
    // arrossegues o cliques és part del que es notava.
    const pending = window.gregalPendingInteractions;
    // Espera resposta: ho diu el servidor (val després de recarregar) o
    // l'event que ha rebut aquesta pestanya.
    const waits = s => !!(s.waiting || pending?.has(s.id));
    // El projecte hi ha de ser: la pestanya principal en duu el nom, i sense
    // ell canviar de carpeta no la repintava (deia l'antic).
    const firma = list.map(s => s.id + ':' + (s.busy ? 1 : 0) + ':' + (waits(s) ? 1 : 0) + ':' + (s.title || '') + ':' + (s.project || '') + ':' + (s.worktree || '')).join('|') + '#' + this.current + '#' + this._error + '#' + document.body.classList.contains('tabs-inline');
    if (firma === this._firma) return;
    this._firma = firma;
    document.dispatchEvent?.(new CustomEvent('gregal:live-sessions'));
    // Amb una sola sessió la pestanya no aporta res: la barra queda com a
    // franja de títol amb ＋ i ⎇＋ (calma.css amaga la pestanya sola).
    bar.classList.toggle('single', list.length <= 1);
    bar.innerHTML = '';
    // La carpeta ja la diu el xip de la capçalera, al costat mateix de les
    // pestanyes: posar-la també a cada pestanya feia que «proj» hi sortís dues
    // vegades. Només s'hi afegeix quan la sessió treballa en una altra.
    const aqui = (list.find(s => s.id === this.current) || {}).project || '';
    list.forEach(s => {
      const tab = document.createElement('button');
      tab.dataset.sessionId = s.id;
      tab.className = 'session-tab' + (s.id === this.current ? ' active' : '') + (s.busy ? ' busy' : '') + (waits(s) ? ' needs-input' : '');
      // Una sessió encara sense missatges no té títol: mai no s'ha de veure l'id intern.
      const fora = s.project && s.project !== aqui ? s.project : '';
      const name = s.title || (s.id === 'default'
        ? (fora || T('sessions.main'))
        : (fora ? T('sessions.untitled') + ' · ' + fora : T('sessions.untitled')));
      // El tooltip diu on treballa: nom, ruta sencera i, si n'és, el worktree.
      tab.title = name + '\n' + (s.cwd || '') + (s.worktree ? '\n' + T('sessions.worktreeBadge') + s.worktree : '') +
        (waits(s) ? T('sessions.needsInput') : s.busy ? T('sessions.working') : '');
      // Sessió dins d'un git worktree aïllat: la pestanya ho diu.
      const wt = s.worktree ? '<span class="wt-badge" title="' + esc(T('sessions.worktreeBadge') + s.worktree) + '">⎇ ' + esc(s.worktree) + '</span>' : '';
      const status = waits(s)
        ? '<span class="session-state needs-input">' + esc(T('sessions.needsInputLabel')) + '</span>'
        : s.busy ? '<span class="session-state working" role="img" aria-label="' + esc(T('sessions.workingLabel')) + '"><i></i><i></i><i></i></span>' : '';
      tab.innerHTML = '<span class="dot"></span><span class="nm">' + esc(name) + '</span>' + wt +
        status + (s.id === 'default' ? '' : '<span class="x" title="' + esc(s.busy ? T('sessions.closeBusy') : T('btn.close')) + '" aria-label="' + esc(s.busy ? T('sessions.closeBusy') : T('btn.close')) + '">' + ((window.gregalIcon && window.gregalIcon('close')) || '×') + '</span>');
      tab.onclick = e => {
        if (e.target.closest && e.target.closest('.x')) { this.close(s.id); return; }
        this.switchTo(s.id);
      };
      bar.appendChild(tab);
    });
    if (this._error) {
      const error = document.createElement('span');
      error.className = 'session-error';
      error.textContent = this._error;
      error.title = this._error;
      error.style.cssText = 'align-self:center;color:var(--red);font-size:var(--t1);max-width:260px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap';
      bar.appendChild(error);
    }
    const plus = document.createElement('button');
    plus.className = 'session-tab new';
    // Icones del mateix joc que la barra lateral (shell-icons.js); si no hi
    // és, el glif de sempre.
    const icona = (nom, glif) => (window.gregalIcon && window.gregalIcon(nom)) || esc(glif);
    plus.innerHTML = icona('plus', '＋');
    plus.title = T('sessions.newTitle');
    plus.setAttribute('aria-label', T('sessions.newTitle'));
    plus.onclick = () => this.open();
    const iso = document.createElement('button');
    iso.className = 'session-tab new worktree';
    iso.innerHTML = icona('branchPlus', '⎇＋');
    iso.title = T('sessions.newWorktree');
    iso.setAttribute('aria-label', T('sessions.newWorktree'));
    iso.onclick = () => this.openWorktree();
    // Les converses ja són al lateral: actualitzem el títol de la sessió activa a la capçalera.
    const cur = list.find(s => s.id === this.current);
    const titleEl = $('topSessionTitle');
    if (titleEl) {
      const t = cur ? (cur.title || (cur.id === 'default' ? '' : T('sessions.untitled'))) : '';
      titleEl.textContent = t;
      titleEl.title = cur ? (t ? t + '\n' : '') + (cur.cwd || '') : '';
      titleEl.hidden = !t;
    }
    const solo = true;
    document.querySelectorAll('#topSessionNew').forEach(el => el.remove());
    const crumb = document.querySelector('#top .project-heading');
    if (solo && crumb) {
      const box = document.createElement('span');
      box.id = 'topSessionNew';
      plus.className = 'icon-btn top-session-new';
      iso.className = 'icon-btn top-session-new worktree';
      box.append(plus, iso);
      crumb.appendChild(box);
    } else if (document.body.classList.contains('tabs-inline')) {
      // Una sola barra: ＋ i ⎇＋ queden fora de la tira que es desplaça, a
      // la dreta de les pestanyes; si no, amb moltes pestanyes no es veien.
      const box = document.createElement('span');
      box.id = 'topSessionNew';
      plus.className = 'icon-btn top-session-new';
      iso.className = 'icon-btn top-session-new worktree';
      box.append(plus, iso);
      bar.after(box);
    } else bar.append(plus, iso);
    this.revealActive();
  },
  // La pestanya activa sempre a la vista, encara que n'hi hagi moltes. Es fa
  // al quadre següent: en moure la barra (una barra ↔ dues) el navegador en
  // reinicia el desplaçament i encara no l'ha tornada a mesurar.
  revealActive() {
    const fes = () => {
      const bar = $('sessionTabs'), activa = bar && bar.querySelector('.session-tab.active');
      if (!activa || !activa.getBoundingClientRect || bar.scrollWidth <= bar.clientWidth) return;
      const a = activa.getBoundingClientRect(), b = bar.getBoundingClientRect();
      if (a.left < b.left) bar.scrollLeft -= b.left - a.left + 8;
      else if (a.right > b.right - 28) bar.scrollLeft += a.right - b.right + 36;
    };
    if (typeof requestAnimationFrame === 'function') requestAnimationFrame(fes); else fes();
  },
  // Sessió aïllada: worktree nou (branca gregal/<nom>) i una pestanya que hi
  // treballa. El repo principal no es toca fins a «Porta al repo principal».
  async openWorktree() {
    const suggested = 's-' + new Date().toISOString().slice(5, 16).replace(/[-T:]/g, '');
    const name = await window.gregalAsk(T('sessions.worktreeName'), suggested);
    if (name == null) return;
    try {
      const r = await j('/api/worktrees', { method: 'POST', body: JSON.stringify({ name: name.trim() }) });
      if (r.session && r.session.id) await this.switchTo(r.session.id);
    } catch (e) {
      this.setError(T('sessions.worktreeFailed') + String(e.message || e));
    }
  },
  async open(cwd) {
    const r = await j('/api/sessions/open', { method: 'POST', body: JSON.stringify({ cwd: cwd || '' }) });
    await this.switchTo(r.id);
    await convs.load();
    // Una sessió nova és per escriure-hi: amb el focus al document, el que
    // s'escrivia després de Ctrl+T no anava enlloc.
    if (this.current === r.id) $('in')?.focus?.();
  },
  _switchVersion: 0,
  _loadedSession: '',
  _loadingSession: '',
  isLoading(id) { return this._loadingSession === id; },
  async switchTo(id, options = {}) {
    if (!options.force && id === this.current && this._loadedSession === id) {
      if (!options.background) G().setView('agent');
      return G().state;
    }
    const version = ++this._switchVersion;
    this.saveDraft();
    if (this._loadedSession === this.current) G().saveSessionView?.(this.current);
    this.current = id;
    window.gregalSession = id;
    convs.setActiveBySession?.(id, this._lastList);
    const saved = G().restoreSessionView?.(id);
    this._loadedSession = saved ? id : '';
    this._loadingSession = id;
    this.restoreDraft(id);
    if (!options.background) G().setView('agent');
    G().onSessionSwitch(id, saved?.state);
    try { localStorage.setItem('gregal_session', id); } catch (e) {}
    // Cached nodes are visible before the first network round trip. Each
    // handler has retained the events received while its tab was hidden.
    const handler = window.gregalRunEventHandlers?.get(id);
    if (saved) { this._loadingSession = ''; handler?.flushPending?.(); }
    const main = $('main');
    if (!saved && main) main.innerHTML = '';
    try {
      const st = await G().refresh({ conversation: true });
      if (version !== this._switchVersion) return st;
      const trans = st?.transcript || [];
      const unchanged = saved && (handler || (st?.transcript_version
        ? saved.state?.transcript_version === st.transcript_version
        : JSON.stringify(saved.state?.transcript) === JSON.stringify(trans)));
      let restored, replay;
      if (!unchanged) {
        this._loadingSession = id;
        if (main) main.innerHTML = '';
        restored = renderSessionTranscript(trans, !!st?.agent_busy);
      }
      if (st?.agent_busy && !handler) {
          try {
            replay = await activeRunEvents(id);
            if (version !== this._switchVersion) return st;
            if (replay?.active) {
              if (unchanged) {
                if (main) main.innerHTML = '';
                restored = renderSessionTranscript(trans, true);
              }
              const runState = renderActiveRunEvents(replay.events);
              restored = Object.assign(restored, {
                clock: window.gregalRuns?.createRunClock?.(replay.active, replay.events),
                pendingCards: runState.pendingCards,
                summaryEvents: replay.events.filter(e => ['tool_call','tool_result','autonomous_checkpoint'].includes(e.kind)),
                liveElement: runState.liveElement, liveText: runState.liveText,
                lastAssistantText: runState.lastAssistantText || restored.lastAssistantText,
                steps: restored.steps + runState.steps,
                tools: restored.tools + runState.tools,
                workGroup: runState.workGroup || restored.workGroup,
              });
            }
          } catch (e) { /* Keep the transcript visible if event replay fails. */ }
      }
      this._loadedSession = id;
      this._loadingSession = '';
      const currentHandler = window.gregalRunEventHandlers?.get(id);
      if (!unchanged && currentHandler?.restoreTranscript) currentHandler.restoreTranscript(restored);
      currentHandler?.flushPending?.();
      if (!currentHandler && replay?.active) G().attachActiveRun?.(replay.active, restored, replay.next, replay.pending);
      G().onSessionSwitch(id, st);
      if (!unchanged && !currentHandler && !replay?.active && st?.last_run_id) {
        window.gregalRuns?.restoreSummary?.(st, id, () => version === this._switchVersion &&
          id === this.current && !G().isSending?.() && st.transcript_version === G().state?.transcript_version);
      }
      if (!options.background && st?.agent_busy && !handler && !replay?.active) G().sys(T('sessions.stillWorking'));
      this.render();
      return st;
    } catch (e) {
      if (version === this._switchVersion) {
        this._loadingSession = '';
        G().sys(T('conv.open.error') + String(e.message || e));
      }
    }
  },
  _observedLive: new Map(),
  _syncing: false,
  async syncCurrent(list) {
    const id = this.current;
    const live = list.find(item => item.id === id);
    if (!live) return;
    const signature = [!!live.busy, live.msgs, live.conversation].join(':');
    const previous = this._observedLive.get(id);
    this._observedLive.set(id, signature);
    // A local turn (including a plan) owns the view. A remote busy flag
    // without an attached reader also lights the stop button, but must be
    // retried and reconciled when the remote finishes.
    const local = G().ownsTurn?.(id) ?? G().isSending?.();
    if (this._syncing || this.isLoading(id) || window.gregalRunEventHandlers?.has(id) || local) return;
    if (!live.busy && !G().isSending?.() && (previous === undefined || previous === signature)) return;
    this._syncing = true;
    // Polling refreshes session data without navigating away from Winds,
    // scheduled tasks, or whichever workspace the user is viewing.
    try { await this.switchTo(id, { force: true, background: true }); }
    finally { this._syncing = false; }
  },
  async close(id) {
    const session = this._lastList.find(s => s.id === id);
    const warnings = [];
    if (session?.busy) warnings.push(T('sessions.closeBusyConfirm'));
    if (this.hasUnsent(id)) warnings.push(T('sessions.closeDraftConfirm'));
    if (warnings.length && !await (globalThis.gregalConfirm||confirm)(warnings.join('\n'), {
      danger:true, ok:T('sessions.closeConfirmAction'),
    })) return;
    try {
      await j('/api/sessions/close', { method: 'POST', body: JSON.stringify({ id }) });
    } catch (e) {
      this.setError(T('sessions.closeFailed') + String(e.message || e));
      G().sys(T('sessions.closeFailedWithID') + id + ': ' + String(e.message || e));
      return;
    }
    convs.forgetSession(id);
    G().forgetSessionView?.(id);
    if (this.current === id) {
      this._loadedSession = '';
      await this.switchTo('default');
      delete this.drafts()[id];
      try { localStorage.setItem(this._draftKey, JSON.stringify(this.drafts())); } catch (e) {}
      return;
    }
    delete this.drafts()[id];
    try { localStorage.setItem(this._draftKey, JSON.stringify(this.drafts())); } catch (e) {}
    await this.render();
  },
};

// Projecte = workspace persistent de la sessió nova. A l'escriptori usa el
// selector natiu; al navegador recau en el selector de workspaces existent.
async function nouProjecte() {
  if (window.gregalDesktop && window.gregalDesktop.chooseFolder) {
    const dir = await window.gregalDesktop.chooseFolder();
    if (!dir) return;
    try {
      // Desa el projecte al registre de workspaces i obre una sessió lligada
      // a la mateixa carpeta. Així el projecte reapareix a la sidebar després
      // de reiniciar el desktop, i la conversa conserva el seu context.
      await sessions.open(dir);
      G().setView('agent');
      G().sys(T('sessions.projectCreated') + dir);
    }
    catch (e) { G().sys(T('sessions.projectCreateFailed') + e.message); }
    return;
  }
  await workspaces.pick({ create: true });
}

// ------------------------------------------------------------------ canvis

// La capçalera canvia de forma (una barra / dues) en fer la finestra més
// ampla o més estreta: les pestanyes i els ＋ s'han de tornar a col·locar.
if (typeof document.addEventListener === 'function') document.addEventListener('gregal:tabs-inline', () => { sessions.render().then(() => sessions.revealActive()); });
// I cada cop que la tira canvia d'amplada (finestra, ＋ que entren o surten):
// l'esdeveniment de la media query arriba abans que la finestra s'hagi mesurat.
if (typeof ResizeObserver === 'function' && typeof document.getElementById === 'function') {
  const tira = document.getElementById('sessionTabs');
  if (tira) new ResizeObserver(() => sessions.revealActive()).observe(tira);
}

const reviewOwner = () => JSON.stringify([window.gregalSession || 'default', G().state?.cwd || '']);
// Personal workspace files stay collapsed and require an explicit choice
// even when all other tracked changes are selected.
function localFile(f) {
  const local = /(?:^|\/)(?:\.gregal|\.ssh|node_modules|\.env(?:\.[^/]*)?|config\.ya?ml|(?:secrets?|credentials?)(?:\.[^/]*)?|id_(?:rsa|ed25519)|[^/]+\.(?:key|pem|p12|pfx|jks|keystore))(?:\/|$)/i;
  return local.test(f.path) || (f.status === 'renamed' && local.test(f.old_path));
}
export const changes = {
  data: null,
  snapshot() {
    if (this.owner !== reviewOwner() || !this.data?.files?.length) return null;
    const owner = this.owner;
    return {
      current: () => owner === reviewOwner(),
      preview: f => this.preview(f, owner),
      branch: this.data.branch,
      files: this.data.files.map(f => ({ ...f, local: localFile(f) })),
    };
  },
  async preview(file, owner) {
    if (owner !== reviewOwner()) throw new Error(T('changes.stale'));
    const data = await j('/api/diff?path=' + encodeURIComponent(file.path));
    const full = data.files?.find(f => f.path === file.path);
    if (owner !== reviewOwner() || !full?.revision || full.deferred ||
        file.untracked !== full.untracked || file.revision && file.revision !== full.revision) {
      throw new Error(T('changes.stale'));
    }
    return full;
  },
  generation: 0,
  reviewed: new Set(),
  expanded: new Map(),
  async load() {
    const box = $('changesBody');
    if (!box) return;
    const generation = ++this.generation, owner = reviewOwner();
    const current = () => generation === this.generation && owner === reviewOwner();
    if (owner !== this.owner) {
      this.data = null; this.owner = owner; this.reviewed.clear();
      box.replaceChildren();
      this.expanded.clear();
      if ($('changesFilter')) { $('changesFilter').value = ''; $('changesFilter').hidden = true; }
      for (const id of ['changesSummary', 'changesCommit', 'changesPR']) if ($(id)) $(id).hidden = true;
    }
    try {
      const data = await j('/api/diff?list=1');
      if (!current()) return;
      this.data = data;
    } catch (e) {
      if (!current()) return;
      this.data = null;
      box.innerHTML = '<div class="activity-empty">' + esc(T('changes.loadFailed')) + esc(e.message) + '</div>';
      for (const id of ['changesSummary', 'changesCommit', 'changesPR']) if ($(id)) $(id).hidden = true;
      return;
    }
    this.render();
    document.dispatchEvent(new CustomEvent('gregal:changes-loaded'));
  },
  render() {
    const box = $('changesBody');
    const sum = $('changesSummary');
    const d = this.data || { files: [] };
    // Sense canvis, el servidor pot enviar files: null (una llista buida de
    // Go surt així en JSON) i aquí petava en llegir-ne la mida.
    if (!Array.isArray(d.files)) d.files = [];
    if (sum) {
      sum.removeAttribute('data-i18n');
      sum.innerHTML = '<strong>' + d.files.length + ' ' + T(d.files.length === 1 ? 'changes.oneFile' : 'changes.fileCount') + '</strong>' +
        (d.files.some(f => f.deferred && f.untracked) ? '' :
          '<span class="dfstat"><b class="add">+' + Number(d.added || 0) + '</b> <b class="del">−' + Number(d.removed || 0) + '</b></span>') +
        (d.branch ? '<span class="review-branch" title="' + esc(d.branch) + '">' + esc(d.branch) + '</span>' : '');
      // Sense canvis, el missatge buit de sota ja ho diu: no cal dir-ho dues vegades.
      sum.hidden = !d.files.length;
    }
    // Fer commit sense res a desar, o una PR sense branca, no porta enlloc.
    const commit = $('changesCommit'), pr = $('changesPR');
    if (commit) commit.hidden = !d.files.length;
    if (pr) pr.hidden = !d.branch;
    const filter = $('changesFilter');
    if (filter) {
      filter.hidden = d.files.length <= 8;
      if (filter.hidden) filter.value = '';
      filter.oninput = () => this.renderList();
    }
    if (!d.files.length) {
      box.innerHTML = '<div class="activity-empty">' + esc(T(d.partial ? 'changes.partial' : 'changes.empty')) + '</div>';
      return;
    }
    const paths = new Set(d.files.map(f => f.path));
    for (const p of this.expanded.keys()) if (!paths.has(p)) this.expanded.delete(p);
    const active = new Set(d.files.map(f => f.revision));
    for (const stamp of this.reviewed) if (!active.has(stamp.split(':')[0])) this.reviewed.delete(stamp);
    this.renderList();
  },
  reveal(path) {
    const filter = $('changesFilter'), box = $('changesBody');
    if (!box || this.owner !== reviewOwner() || !this.data?.files?.some(f => f.path === path)) return;
    const find = () => Array.from(box.querySelectorAll('.diff-file')).find(el => el.dataset.path === path);
    let card = find();
    if (!card && filter) {
      filter.value = path;
      this.renderList();
      card = find();
    }
    return card;
  },
  renderList() {
    const d = this.data, box = $('changesBody');
    if (!box || !d?.files?.length || this.owner !== reviewOwner()) return;
    const query = $('changesFilter')?.value.trim().toLowerCase();
    const results = query ? d.files.filter(f => [f.path, f.old_path].some(p => p?.toLowerCase().includes(query))) : d.files;
    const fragment = document.createDocumentFragment();
    if (d.partial) {
      const notice = document.createElement('p');
      notice.className = 'diff-limit'; notice.textContent = T('changes.partial');
      fragment.appendChild(notice);
    }
    if (!results.length) {
      const empty = document.createElement('div');
      empty.className = 'activity-empty'; empty.textContent = T('changes.noResults');
      fragment.appendChild(empty);
    }
    const more = document.createElement('button');
    more.className = 'ghost diff-more';
    let index = 0;
    const append = parent => {
      const end = Math.min(results.length, index + 60);
      for (; index < end; index++) {
        const f = results[index];
        const initial = !query && index < 4 && !f.deferred && !localFile(f) && f.hunks?.length <= 3;
        parent.appendChild(this.fileCard(f, this.expanded.get(f.path) ?? initial));
      }
      if (index < results.length) {
        more.textContent = T('changes.more') + '  ·  ' + index + ' / ' + results.length;
        parent.appendChild(more);
      }
    };
    append(fragment);
    more.onclick = () => {
      more.remove();
      const next = document.createDocumentFragment();
      append(next);
      const first = next.querySelector('summary');
      box.appendChild(next);
      first?.focus({preventScroll:true});
    };
    box.replaceChildren(fragment);
  },
  fileCard(f, expanded) {
    const wrap = document.createElement('details');
    wrap.className = 'diff-file';
    wrap.dataset.path = f.path;
    wrap.open = !!expanded;
    const badge = esc(T({ added: 'changes.added', deleted: 'changes.deleted', renamed: 'changes.renamed' }[f.status] || 'changes.modified'));
    const head = document.createElement('summary');
    head.innerHTML = '<span class="dfname" title="' + esc(f.path) + '">' + esc(f.path) + '</span>' +
      '<span class="dfbadge ' + esc(f.status) + '">' + badge + '</span>' +
      (f.deferred && !f.revision ? '' : '<span class="dfstat"><b class="add">+' + f.added + '</b> <b class="del">−' + f.removed + '</b></span>');
    wrap.appendChild(head);
    wrap.addEventListener('toggle', () => {
      if (wrap.isConnected) this.expanded.set(f.path, wrap.open);
    });
    if (f.deferred) {
      const notice = document.createElement('div');
      notice.className = 'diff-loading';
      notice.setAttribute('role','status');
      wrap.appendChild(notice);
      const owner = this.owner;
      wrap.ontoggle = async () => {
        if (!wrap.open || !wrap.isConnected || wrap.hasAttribute('aria-busy')) return;
        wrap.setAttribute('aria-busy','true');
        notice.textContent = T('ui.loading');
        try {
          const full = await this.preview(f, owner);
          if (!wrap.isConnected || !wrap.open) return;
          // A commit opened after review must use this revision, even
          // when the body was loaded separately from the list.
          Object.assign(f, {revision:full.revision, added:full.added, removed:full.removed});
          const card = this.fileCard(full, true);
          const focused = document.activeElement === head;
          wrap.replaceWith(card);
          if (focused) card.querySelector('summary').focus({preventScroll:true});
        } catch (e) {
          notice.textContent = T('changes.loadFailed') + e.message;
        } finally { wrap.removeAttribute('aria-busy'); }
      };
      return wrap;
    }
    const actions = document.createElement('div');
    actions.className = 'diff-actions';
    if (f.status !== 'deleted') {
      const open = document.createElement('button');
      open.className = 'ghost tiny diff-open';
      open.textContent = T('changes.openFile');
      open.title = T('changes.openFileTitle');
      open.onclick = () => files.view(f.path);
      actions.appendChild(open);
    }
    if (!f.truncated && (f.untracked || f.hunks?.length)) {
      const kill = document.createElement('button');
      kill.className = 'ghost tiny diff-restore';
      kill.textContent = T('changes.discardFile');
      kill.onclick = () => this.discard(f, null, kill);
      actions.appendChild(kill);
    }
    if (actions.childElementCount) wrap.appendChild(actions);
    if (f.truncated) {
      const notice = document.createElement('p');
      notice.className = 'diff-limit'; notice.textContent = T('changes.truncated');
      wrap.appendChild(notice);
    }
    if (f.binary) {
      const b = document.createElement('div');
      b.className = 'activity-empty';
      b.textContent = T('changes.binary');
      wrap.appendChild(b);
      return wrap;
    }
    const populate = () => {
      if (!wrap.open || wrap.dataset.ready) return;
      wrap.dataset.ready = '1';
      (f.hunks || []).forEach((h, i) => wrap.appendChild(this.hunkBlock(f, h, i)));
    };
    wrap.ontoggle = populate;
    populate();
    return wrap;
  },
  hunkBlock(f, h, i) {
    const box = document.createElement('div');
    box.className = 'diff-hunk';
    const bar = document.createElement('div');
    bar.className = 'hunk-bar';
    const first = h.lines?.find(line => line.kind !== 'ctx');
    const location = first?.new || first?.old;
    bar.innerHTML = '<code title="' + esc(h.header) + '">' +
      (location ? T('changes.line') + ' ' + location : esc(h.header)) + '</code>';
    const drop = document.createElement('button');
    drop.className = 'ghost tiny diff-restore';
    drop.textContent = T('changes.discardHunk');
    drop.title = T('changes.restoreHunkTitle');
    drop.onclick = () => this.discard(f, i, drop);
    const keep = document.createElement('button');
    keep.className = 'ghost tiny ok';
    keep.title = T('changes.acceptHunkTitle');
    const stamp = f.revision && f.revision + ':' + i;
    const mark = accepted => {
      box.classList.toggle('accepted', accepted);
      keep.setAttribute('aria-pressed', String(accepted));
      keep.textContent = T(accepted ? 'changes.reviewed' : 'changes.acceptHunk');
      if (stamp) accepted ? this.reviewed.add(stamp) : this.reviewed.delete(stamp);
    };
    mark(!!stamp && this.reviewed.has(stamp));
    keep.onclick = () => mark(!box.classList.contains('accepted'));
    bar.appendChild(keep);
    if (!f.truncated && !f.untracked && f.hunks.length > 1) bar.appendChild(drop);
    box.appendChild(bar);
    const pre = document.createElement('div');
    pre.className = 'diff-lines';
    pre.innerHTML = (h.lines || []).map(l => {
      const sign = l.kind === 'add' ? '+' : l.kind === 'del' ? '−' : ' ';
      const num = l.kind === 'add' ? (l.new || '') : (l.old || '');
      return '<div class="dl ' + l.kind + '"><span class="ln">' + num + '</span>' +
        '<span class="sg">' + sign + '</span><span class="tx">' + esc(l.text) + '</span></div>';
    }).join('');
    box.appendChild(pre);
    return box;
  },
  async discard(file, hunk, button) {
    if (button.disabled || this.owner !== reviewOwner()) return;
    const payload = { path: file.path, revision: file.revision, ...(hunk == null ? {} : {hunk}) };
    const owner = this.owner;
    const message = T(file.untracked ? 'changes.confirmDelete' : hunk == null ? 'changes.confirmDiscard' : 'changes.confirmBlock');
    if (!await (globalThis.gregalConfirm||confirm)(message + file.path + '?', {
      danger:true, ok:T(hunk == null ? 'changes.discardFile' : 'changes.discardHunk'),
    })) return;
    if (owner !== reviewOwner() || !button.isConnected) return;
    button.disabled = true;
    try {
      await j('/api/diff/discard', { method: 'POST', body: JSON.stringify(payload) });
      if (owner !== reviewOwner()) return;
      // El resum del servidor és en català; el detall es compon aquí.
      G().activityItem('canvis', T('changes.discarded'), payload.path + (payload.hunk != null ? ' (hunk ' + (payload.hunk + 1) + ')' : ''), 'ok');
    } catch (e) {
      if (owner !== reviewOwner()) return;
      G().activityItem('canvis', T('changes.discardFailed').replace(/:\s*$/, ''), String(e.message || e), 'bad');
      alert(T('changes.discardFailed') + e.message);
    }
    document.dispatchEvent(new CustomEvent('gregal:project-edited'));
    await this.load();
    if (owner === reviewOwner()) files.load();
  },
};

// ----------------------------------------------------------------- fitxers

export const files = {
  open: new Set(),
  async load(path,force=false) {
    if(window.gregalCode&&!path)return window.gregalCode.load(force);
    const box = $('treeBody');
    if (!box) return;
    try {
      const r = await j('/api/tree?depth=2&path=' + encodeURIComponent(path || ''));
      box.innerHTML = '';
      box.appendChild(this.nodeList(r.entries || []));
    } catch (e) {
      box.innerHTML = '<div class="activity-empty">' + esc(e.message) + '</div>';
    }
  },
  nodeList(entries) {
    const ul = document.createElement('div');
    ul.className = 'tree-list';
    entries.forEach(e => ul.appendChild(this.node(e)));
    return ul;
  },
  node(e) {
    const row = document.createElement('div');
    row.className = 'tree-node' + (e.dir ? ' dir' : '');
    const btn = document.createElement('button');
    btn.className = 'tree-row';
    btn.innerHTML = '<span class="ti">' + (e.dir ? '▸' : '·') + '</span><span class="tn">' + esc(e.name) + '</span>' +
      (e.status ? '<span class="tst ' + esc(e.status) + '">' + esc(e.status) + '</span>' : '');
    const kids = document.createElement('div');
    kids.className = 'tree-kids';
    kids.hidden = true;
    if (e.dir) {
      if (e.children && e.children.length) kids.appendChild(this.nodeList(e.children));
      btn.onclick = async () => {
        kids.hidden = !kids.hidden;
        btn.querySelector('.ti').textContent = kids.hidden ? '▸' : '▾';
        if (!kids.hidden && !kids.childElementCount) {
          const r = await j('/api/tree?depth=2&path=' + encodeURIComponent(e.path));
          kids.appendChild(this.nodeList(r.entries || []));
        }
      };
    } else {
      btn.onclick = () => this.view(e.path);
      btn.ondblclick = () => G().mention(e.path);
    }
    row.append(btn, kids);
    return row;
  },
  async view(path,line,end) {
    // La previsualització viu a la subfinestra lateral perquè el xat i el
    // fitxer es puguin veure alhora. El panell Fitxers continua servint per
    // navegar l'arbre.
    if (office && office.openTextFile) { await office.openTextFile(path,line,end); return; }
    const pane = $('fileView');
    if (!pane) return;
    pane.innerHTML = '<div class="activity-empty">' + esc(T('files.loading')) + esc(path) + '…</div>';
    try {
      const r = await j('/api/file?path=' + encodeURIComponent(path));
      if (r.binary) { pane.innerHTML = '<div class="activity-empty">' + esc(T('files.binary')) + r.size + esc(T('files.bytes')) + '</div>'; return; }
      if (r.too_big) { pane.innerHTML = '<div class="activity-empty">' + esc(T('files.tooLarge')) + r.size + esc(T('files.bytes')) + '</div>'; return; }
      const lines = String(r.content).split('\n');
      pane.innerHTML = '<div class="fv-head"><b>' + esc(path) + '</b>' +
        '<button class="ghost tiny" id="fvMention">' + esc(T('files.addToMessage')) + '</button></div>' +
        '<div class="fv-body">' + lines.map((l, i) =>
          '<div class="fl"><span class="ln">' + (i + 1) + '</span><span class="tx">' + esc(l) + '</span></div>').join('') + '</div>';
      $('fvMention').onclick = () => G().mention(path);
    } catch (e) {
      pane.innerHTML = '<div class="activity-empty">' + esc(e.message) + '</div>';
    }
  },
  // Llista plana per a l'autocompleció de @.
  cache: null,
  async paths() {
    const key=G()?.state?.cwd;
    if (this.cache&&key===this.cacheRoot) return this.cache;
    try {
      const r = await j('/api/tree?depth=5');
      const out = [];
      const walk = ns => ns.forEach(n => { if (n.dir) walk(n.children || []); else out.push(n.path); });
      walk(r.entries || []);
      if(key!==G()?.state?.cwd)return [];
      this.cache = out;
      this.cacheRoot=key;
      setTimeout(() => { if(this.cache===out)this.cache = null; }, 30000);
      return out;
    } catch (e) { return []; }
  },
};

// ---------------------------------------------------------------- navegador

export const browser = {
  ready: false,
  init() {
    const url = $('browserUrl'), go = $('browserGo');
    if (!url || !go) return;
    const view = $('browserView'), frame = $('browserFrame');
    this.ready = true;
    const desktop = !!window.gregalDesktop && view && typeof view.loadURL === 'function';
    if (!desktop && view) view.style.display = 'none';
    if (!desktop && frame) frame.style.display = 'block';
    // Una adreça (amb o sense esquema, també localhost:3000) hi va; la resta
    // es cerca. La mateixa regla que la barra del navegador de l'agent.
    const normalitza = raw => {
      const v = String(raw || '').trim();
      if (!v) return '';
      if (/^https?:\/\//i.test(v)) {
        try { const u = new URL(v); return /^https?:$/.test(u.protocol) && !u.username && !u.password ? u.href : ''; } catch (e) { return ''; }
      }
      const local = /^(localhost|127\.0\.0\.1|\[::1\])(:\d+)?(\/|$)/i.test(v);
      if (!/\s/.test(v) && (local || /^[^\s/]+\.[a-z]{2,}(:\d+)?(\/.*)?$/i.test(v))) {
        try { return new URL((local ? 'http://' : 'https://') + v).href; } catch (e) { /* cerca */ }
      }
      return 'https://duckduckgo.com/?q=' + encodeURIComponent(v);
    };
    let current = '', loading = false;
    const icona = d => '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="' + d + '"/></svg>';
    const RELOAD = 'M20 11a8 8 0 1 0-2.3 5.7 M20 5v6h-6', STOP = 'M6 6l12 12 M18 6L6 18';
    const estat = () => {
      const reload = $('browserReload');
      reload.innerHTML = icona(loading ? STOP : RELOAD);
      reload.title = T(loading ? 'agentBrowser.stop' : 'browser.reload');
      reload.setAttribute('aria-label', reload.title);
      $('browserProgress')?.classList.toggle('loading', loading);
      $('browserAddress')?.classList.toggle('secure', /^https:/i.test(current));
      $('browserExternal').disabled = !current;
      if (desktop) {
        try { $('browserBack').disabled = !view.canGoBack(); $('browserForward').disabled = !view.canGoForward(); } catch (e) {}
      }
    };
    const navigate = () => {
      const v = normalitza(url.value);
      if (!v) { G().sys(T('browser.invalidAddress')); return; }
      url.value = v;
      current = v;
      $('browserEmpty').hidden = true;
      if (desktop) view.loadURL(v).catch?.(() => {}); else frame.src = v;
      estat();
    };
    go.onclick = navigate;
    url.onkeydown = e => {
      if (e.key === 'Enter') { e.preventDefault(); navigate(); url.blur(); }
      if (e.key === 'Escape') { url.value = current; url.blur(); }
    };
    url.onfocus = () => url.select();
    $('browserBack').onclick = () => desktop ? view.goBack() : history.back();
    $('browserForward').onclick = () => desktop ? view.goForward() : history.forward();
    $('browserReload').onclick = () => desktop ? (loading ? view.stop() : view.reload()) : (frame.src = frame.src);
    $('browserExternal').onclick = () => { if (current) window.open(current, '_blank', 'noopener'); };
    $('browserAttach').onclick = () => {
      const v = current || normalitza(url.value); if (!v) return;
      G().setComposer(T('browser.reviewPrompt') + v);
    };
    if (desktop) {
      const setURL = e => { current = e.url === 'about:blank' ? '' : e.url; if (document.activeElement !== url) url.value = current; estat(); };
      view.addEventListener('did-navigate', setURL);
      view.addEventListener('did-navigate-in-page', setURL);
      view.addEventListener('did-start-loading', () => { loading = true; estat(); });
      view.addEventListener('did-stop-loading', () => { loading = false; estat(); });
      view.addEventListener('did-fail-load', e => { if (e.errorCode !== -3) G().sys(T('nav.browser') + ': ' + e.errorDescription); });
    }
    estat();
  },
};

// ---------------------------------------------------------------- terminal

export const term = {
  procs: [],
  async load() {
    shellTerm.open();
    const box = $('procList');
    if (!box) return;
    try {
      const r = await j('/api/exec');
      this.procs = r.procs || [];
    } catch (e) { this.procs = []; }
    box.innerHTML = '';
    if (!this.procs.length) {
      box.innerHTML = '<div class="activity-empty">' + esc(T('terminal.empty')) + '</div>';
      return;
    }
    this.procs.forEach(p => {
      const row = document.createElement('div');
      row.className = 'proc-row' + (p.running ? ' running' : '');
      row.innerHTML = '<span class="dot"></span><code>' + esc(p.cmd) + '</code>' +
        '<span class="pstate">' + esc(p.running ? T('terminal.running') : T('terminal.exitCode') + (p.exit == null ? '?' : p.exit)) + '</span>';
      const open = document.createElement('button');
      open.className = 'ghost tiny';
      open.textContent = T('terminal.output');
      open.onclick = () => this.watch(p.id);
      row.appendChild(open);
      if (p.running) {
        const kill = document.createElement('button');
        kill.className = 'ghost tiny';
        kill.textContent = T('terminal.stop');
        kill.onclick = async () => { await j('/api/exec/kill', { method: 'POST', body: JSON.stringify({ id: p.id }) }); this.load(); };
        row.appendChild(kill);
      }
      box.appendChild(row);
    });
  },
  async run(cmd) {
    if (!cmd.trim()) return;
    try {
      const r = await j('/api/exec', { method: 'POST', body: JSON.stringify({ cmd }) });
      G().activityItem('procés', cmd.slice(0, 60), T('terminal.started'), 'warn');
      await this.load();
      this.watch(r.id);
    } catch (e) {
      $('procOut').textContent = T('terminal.startFailed') + e.message;
    }
  },
  timer: null,
  async watch(id) {
    clearInterval(this.timer);
    const out = $('procOut');
    out.textContent = '';
    let from = 0;
    const tick = async () => {
      try {
        const r = await j('/api/exec/output?id=' + encodeURIComponent(id) + '&from=' + from);
        (r.lines || []).forEach(l => {
          from = l.n;
          const d = document.createElement('div');
          d.className = 'pl ' + l.stream;
          d.textContent = l.text;
          out.appendChild(d);
        });
        out.scrollTop = out.scrollHeight;
        if (r.done) { clearInterval(this.timer); this.load(); }
      } catch (e) { clearInterval(this.timer); }
    };
    await tick();
    this.timer = setInterval(tick, 500);
  },
};

// ---------------------------------------------------------------- composer

// Cada ordre té el nom català de sempre i un d'anglès: a la llista surt el
// de l'idioma de la UI, però s'accepten tots dos. La descripció és una clau
// perquè la llista es construeix en carregar el mòdul, abans de l'idioma.
const COMMANDS = [
  { cmd: '/mode', en: '/mode', desc: 'keys.modeCycle', run: () => G().setMode(G().nextMode()) },
  { cmd: '/model', en: '/model', desc: 'cmd.model', run: () => models.open() },
  { cmd: '/canvis', en: '/changes', desc: 'cmd.changes', run: () => G().setView('canvis') },
  { cmd: '/fitxers', en: '/files', desc: 'cmd.files', run: () => G().setView('fitxers') },
  { cmd: '/coneixement', en: '/knowledge', desc: 'cmd.knowledge', run: () => G().setView('knowledge') },
  { cmd: '/terminal', en: '/terminal', desc: 'cmd.terminal', run: () => G().setView('terminal') },
  { cmd: '/nova', en: '/new', desc: 'cmd.newSession', run: () => sessions.open() },
  { cmd: '/atura', en: '/stop', desc: 'cmd.stop', run: () => j('/api/agent/cancel', { method: 'POST', body: '{}' }) },
  { cmd: '/desfes', en: '/undo', desc: 'cmd.undo', run: () => $('rewindBtn').click() },
  { cmd: '/compara', en: '/compare', desc: 'cmd.compare', run: () => $('parallelBtn').click() },
  { cmd: '/pla', en: '/plan', desc: 'cmd.plan', run: () => G().setMode('plan') },
  // /debug <tasca>: mode depuració per a aquest torn (app/caps.js l'intercepta en enviar).
  { cmd: '/debug', en: '/debug', desc: 'cmd.debug', run: () => { const i = $('in'); i.value = '/debug ' + i.value.trimStart(); } },
  { cmd: '/objectiu', en: '/goal', desc: 'cmd.goalMode', run: () => G().setMode('goal') },
  { cmd: '/autonom', en: '/auto', desc: 'cmd.autoMode', run: () => window.gregalSetPerm && window.gregalSetPerm('full') },
  { cmd: '/objectius', en: '/goals', desc: 'cmd.goals', run: () => G().setView('backlog') },
  { cmd: '/equip', en: '/team', desc: 'cmd.equip', run: () => G().setView('equip') },
  { cmd: '/activitat', en: '/activity', desc: 'cmd.activity', run: () => G().setView('activitat') },
  { cmd: '/permissiu', en: '/permissive', desc: 'cmd.permissive', run: () => $('permBtn').click() },
];

// mcpPrompts: els prompts MCP per a la paleta (memòria de 30 s).
let mcpPromptCache = { at: 0, list: [] };
async function mcpPrompts() {
  if (Date.now() - mcpPromptCache.at < 30000) return mcpPromptCache.list;
  try {
    const d = await j('/api/mcp');
    mcpPromptCache = { at: Date.now(), list: Array.isArray(d.prompts) ? d.prompts : [] };
  } catch (e) { mcpPromptCache = { at: Date.now(), list: [] }; }
  return mcpPromptCache.list;
}

// runMcpPrompt demana els arguments, expandeix el prompt al servidor i el
// deixa al compositor.
async function runMcpPrompt(p) {
  const args = {};
  for (const a of (p.arguments || [])) {
    const name = String(a).replace(/\*$/, '');
    const v = await window.gregalAsk(p.command + ' · ' + name + (String(a).endsWith('*') ? ' *' : ''), '');
    if (v === null) return;
    if (v.trim()) args[name] = v.trim();
  }
  try {
    const d = await j('/api/mcp/prompt', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ text: p.command, args }) });

    const input = $('in');
    input.value = d.text || '';
    input.dispatchEvent(new Event('input'));
    input.focus();
  } catch (e) { window.alert(e.message || String(e)); }
}

// models: selector de proveïdor i model. El que es tria fa tota la feina.
// /api/models llista el que cada proveïdor anuncia ara mateix i
// /api/model valida abans de fixar l'override. Abans a la web
// només es podia escriure el nom a mà als proveïdors.
export const models = {
  requestId: 0, box: null, data: null, all: [], filtered: [], idx: 0, busy: false,
  recentKey: 'gregal_recent_models',
  recents() {
    try {
      const value = JSON.parse(localStorage.getItem(this.recentKey) || '[]');
      return Array.isArray(value) ? [...new Set(value.filter(x => typeof x === 'string'))].slice(0, 8) : [];
    } catch (e) { return []; }
  },
  remember(model) {
    const list = [model, ...this.recents().filter(x => x !== model)].slice(0, 8);
    try { localStorage.setItem(this.recentKey, JSON.stringify(list)); } catch (e) {}
    return list;
  },
  init() {
    const pill = $('modelPill');
    if (!pill) return;
    pill.addEventListener('click', e => { e.stopPropagation(); this.box && !this.box.hidden ? this.close() : this.open(); });
    window.addEventListener('resize', () => { if(this.box && !this.box.hidden) this.place(); });
    document.addEventListener('click', e => { if (this.box && !this.box.hidden && !this.box.contains(e.target)) this.close(); });
    document.addEventListener('keydown', e => { if (e.key === 'Escape' && this.box && !this.box.hidden) this.close(); });
  },
  ensure() {
    if (this.box) return this.box;
    this.box = document.createElement('div');
    this.box.id = 'mpick';
    this.box.hidden = true;
    this.box.innerHTML =
      '<div class="mp-tab-page" data-page="models">' +
        '<div class="mp-subhead">' +
          '<span>' + T('models.taskModel') + '</span>' +
        '</div>' +
        '<div class="mp-search-wrap">' +
          '<span class="mp-search-icon" aria-hidden="true">' + ((window.gregalIcon && window.gregalIcon('search')) || '') + '</span>' +
          '<input class="mp-search" placeholder="' + T('models.filterPlaceholder') + '" aria-label="' + T('models.filterLabel') + '" autocomplete="off">' +
        '</div>' +
        '<div class="mp-filters" hidden></div>' +
        '<div class="mp-list" role="listbox"></div>' +
      '</div>' +
      // Raonament i imatges: els dos ajustos que van amb el model, a la vista.
      '<div class="mp-think" hidden></div>' +
      '<div class="mp-images" hidden></div>' +
      '<div class="mp-foot"></div>';
    document.body.appendChild(this.box);

    const s = this.box.querySelector('.mp-search');
    s.addEventListener('input', () => { this.idx = 0; this.draw(); });
    s.addEventListener('keydown', e => this.key(e));
    return this.box;
  },
  place() {
    const pill = this.anchor?.isConnected ? this.anchor : $('modelPill');
    const r = pill.getBoundingClientRect();
    const w = Math.min(472, window.innerWidth - 16);
    const above = r.top > window.innerHeight / 2;
    const available = above ? r.top - 14 : window.innerHeight - r.bottom - 14;
    this.box.style.top = above ? 'auto' : (r.bottom + 6) + 'px';
    this.box.style.bottom = above ? (window.innerHeight - r.top + 6) + 'px' : 'auto';
    const height=Math.min(630,window.innerHeight-24);
    if(available<Math.min(490,height)){
      this.box.style.top=Math.max(12,Math.min(window.innerHeight-height-12,r.top-height/2))+'px';
      this.box.style.bottom='auto';
      this.box.style.maxHeight=height+'px';
    }else this.box.style.maxHeight=Math.min(height,available)+'px';
    this.box.style.left = Math.max(8, Math.min(r.left, window.innerWidth - w - 8)) + 'px';
    this.box.style.width = w + 'px';
  },
  async open(anchor, refresh = false, saved) {
    this.anchor = anchor?.nodeType === 1 ? anchor : null;
    this.ensure();
    this.place();
    this.box.hidden = false;
    $('modelPill').setAttribute('aria-expanded','true');
    const request = ++this.requestId;
    const reload = filters => this.open(this.anchor, true, filters);
    const providerInfo = j('/api/providers').catch(() => ({}));
    this.all = []; this.filtered = []; this.matches = null;
    this.box.querySelectorAll('.model-total,.model-manage,.model-reload').forEach(node => node.remove());
    this.box.querySelectorAll('.mp-filters,.mp-think,.mp-images').forEach(node => { node.hidden = true; });
    this.box.querySelector('.mp-list').innerHTML = '<div class="mp-empty">' + T('models.fetching') + '</div>';
    this.box.querySelector('.mp-foot').textContent = '';
    const s = this.box.querySelector('.mp-search'); if (!refresh) s.value = ''; s.focus();
    try {
      const response = await j(refresh ? '/api/models?refresh=1' : '/api/models');
      if (request !== this.requestId) return;
      this.data = response;
    } catch (e) {
      if (request !== this.requestId) return;
      window.gregalModelFilters(this.box.querySelector('.mp-filters'), this.box.querySelector('.mp-subhead'),
        s, [], () => {}, () => this.close(), reload, saved);
      this.box.querySelector('.mp-list').innerHTML = '<div class="mp-empty mp-err">' + esc(e.message || e) + '</div>';
      return;
    }
    const cur = String(this.data.current || '').replace(/ \(override\)$/, '');
    // kinds/caps (servidors nous): les imatges i els embeddings no són models
    // de xat; abans sortien barrejats i triar-ne un trencava la conversa.
    const kinds = this.data.kinds || {}, caps = this.data.caps || {};
    this.all = [];
    this.images = [];
    Object.keys(this.data.models || {}).sort().forEach(p => {
      new Set(this.data.models[p] || []).forEach(m => {
        const sel = p + '/' + m, kind = kinds[sel] || 'chat';
        const item = { prov: p, id: m, sel, cur: sel === cur, caps: caps[sel] || {} };
        if (kind === 'chat') this.all.push(item);
        else if (kind === 'image') this.images.push(item);
      });
    });
    const recents = this.recents();
    this.all.forEach(m => { m.recent = recents.indexOf(m.sel); });
    this.all.sort((a, b) => {
      const ar = a.recent < 0 ? Infinity : a.recent, br = b.recent < 0 ? Infinity : b.recent;
      return ar - br || a.prov.localeCompare(b.prov) || a.id.localeCompare(b.id);
    });
    // Proveïdors desconnectats en un acordió plegat discret per no carregar el menú:
    const errs = Object.entries(this.data.errors || {});
    let footHTML = '';
    if (this.data.selected_available === false) {
      const selected = this.data.selected_override || T('models.selectedFallback');
      footHTML += '<div class="mp-err">' + esc(T('models.selectedUnavailable')) + esc(selected) + esc(T('models.selectedUnavailableSuffix')) +
        '</div>';
    }
    if (errs.length) {
      const summaryText = errs.length === 1
        ? esc(T('models.providerOfflineOne')) + esc(errs[0][0]) + ')'
        : errs.length + esc(T('models.providerOfflineMany')) + errs.map(e => esc(e[0])).join(', ') + ')';
      footHTML +=
        '<details class="mp-offline">' +
          '<summary class="mp-offline-sum">' +
            '<span class="mp-offline-dot"></span>' +
            '<span>' + summaryText + '</span>' +
            '<span class="mp-offline-caret">▾</span>' +
          '</summary>' +
          '<div class="mp-offline-body">' +
            errs.map(([p, m]) => '<div class="mp-offline-row"><b>' + esc(p) + ':</b> ' + esc(m) + '</div>').join('') +
          '</div>' +
        '</details>';
    }
    this.box.querySelector('.mp-foot').innerHTML = footHTML;

    this.idx = saved || s.value.trim() ? 0 : Math.max(0, this.all.findIndex(m => m.cur));
    for (const m of this.all) m.search = (m.sel + ' ' + this.nice(m.id)).toLowerCase();
    this.matches = window.gregalModelFilters(this.box.querySelector('.mp-filters'),
      this.box.querySelector('.mp-subhead'), s, this.all, () => { this.idx = 0; this.draw(); }, () => this.close(), reload, saved);
    this.drawThink();
    this.draw();
    const info = await providerInfo;
    if (request !== this.requestId) return;
    this.drawImages(info);
  },

  // nice: el nom bonic d'un model (catàleg o derivat de l'id).
  nice(id) {
    return (this.data?.names && this.data.names[id]) || (window.gregalModelName ? window.gregalModelName(id) : id);
  },

  // capsHTML: pistes curtes del que sap fer el model (veu imatges, raona, context).
  capsHTML(c) {
    const out = [];
    if (c.vision) out.push('<span class="mp-cap" title="' + esc(T('models.capVisionHelp')) + '">' + esc(T('models.capVision')) + '</span>');
    if (c.reasoning) out.push('<span class="mp-cap" title="' + esc(T('models.capReasonHelp')) + '">' + esc(T('models.capReason')) + '</span>');
    if (c.context >= 1000) out.push('<span class="mp-cap mp-ctx" title="' + esc(T('models.capContextHelp')) + '">' + Math.round(c.context / 1024) + 'k</span>');
    return out.join('');
  },

  // drawThink: el nivell de raonament com a botons, si el model raona.
  drawThink() {
    const box = this.box.querySelector('.mp-think');
    const th = window.gregalThink;
    const opts = th && th.options ? th.options() : [];
    box.hidden = !opts.length;
    if (!opts.length) { box.innerHTML = ''; return; }
    const cur = th.level();
    box.innerHTML = '<div class="mp-sec-head">' + esc(T('models.thinking')) + '</div>' +
      '<div class="mp-seg" role="radiogroup" aria-label="' + esc(T('models.thinking')) + '">' +
      opts.map(l => '<button type="button" role="radio" aria-checked="' + (l === cur) + '" class="' + (l === cur ? 'on' : '') +
        '" data-l="' + esc(l) + '" title="' + esc(th.help(l)) + '">' + esc(th.label(l)) + '</button>').join('') + '</div>';
    box.querySelectorAll('[data-l]').forEach(b => b.onclick = async e => {
      e.stopPropagation();
      box.querySelectorAll('[data-l]').forEach(x => { x.classList.toggle('on', x === b); x.setAttribute('aria-checked', String(x === b)); });
      for (const x of box.querySelectorAll('[data-l]')) x.disabled=true;
      await th.choose(b.dataset.l);
      this.drawThink();
    });
  },

  // drawImages: d'on surten les imatges i, plegat, per canviar-ho.
  async drawImages(data) {
    const box = this.box.querySelector('.mp-images');
    let info = null;
    try { info = (data || await j('/api/providers')).images || null; } catch (e) {}
    // Servidors antics no diuen res de les imatges: la fila no surt.
    if (!info) { box.hidden = true; return; }
    box.hidden = false;
    const now = info.mode === 'off' ? T('models.imagesOff')
      : info.mode === 'model' ? this.nice(info.model)
      : T('models.imagesAuto');
    const row = (prov, model, title, sub, on) =>
      '<button type="button" class="mp-img-opt' + (on ? ' on' : '') + '" data-prov="' + esc(prov) + '" data-model="' + esc(model) + '">' +
      '<span class="mp-mark">' + (on ? '✓' : '') + '</span><span class="mp-img-name">' + esc(title) + '</span>' +
      (sub ? '<span class="mp-img-sub">' + esc(sub) + '</span>' : '') + '</button>';
    let opts = row('', '', T('models.imagesAuto'), T('models.imagesAutoHelp'), info.mode === 'auto');
    this.images.forEach(m => {
      opts += row(m.prov, m.id, this.nice(m.id), m.prov, info.mode === 'model' && info.provider === m.prov && info.model === m.id);
    });
    if (!this.images.length) opts += '<div class="mp-img-none">' + esc(T('models.imagesNone')) + '</div>';
    opts += row('-', 'off', T('models.imagesOff'), '', info.mode === 'off');
    box.innerHTML = '<details class="mp-img"><summary><span class="mp-sec-head">' + esc(T('models.images')) + '</span>' +
      '<span class="mp-img-now">' + esc(now) + '</span><span class="mp-img-caret" aria-hidden="true">›</span></summary>' +
      '<div class="mp-img-list">' + opts + '</div><div class="mp-img-msg" role="status"></div></details>';
    box.querySelectorAll('.mp-img-opt').forEach(b => b.onclick = async e => {
      e.stopPropagation();
      const msg = box.querySelector('.mp-img-msg');
      const off = b.dataset.model === 'off';
      // «Desactivades» deixa el rol amb model off; «Automàtic» el treu.
      const body = { action: 'rol', role: 'image', provider: off ? (info.provider || this.images[0]?.prov || Object.keys(this.data.models || {})[0] || '') : b.dataset.prov, model: b.dataset.model };
      try {
        const r = await G().api('/api/providers', { method: 'POST', body: JSON.stringify(body) });
        if (!r.ok) throw new Error(await r.text());
        await this.drawImages();
        this.box.querySelector('.mp-img')?.setAttribute('open', '');
      } catch (err) { msg.textContent = String(err.message || err); }
    });
  },

  close() {
    if (!this.box) return;
    this.requestId++;
    $('modelPill').setAttribute('aria-expanded','false');
    const dins = this.box.contains(document.activeElement);
    this.box.hidden = true;
    // En seleccionar un model el focus quedava al cercador ocult del picker;
    // l'usuari escrivia però el missatge anava a un input invisible.
    if (dins) $('in')?.focus();
  },
  draw() {
    if (!this.matches) return;
    const {result,wrap} = this.matches();
    this.filtered = result;
    const list = this.box.querySelector('.mp-list');
    if (!this.filtered.length) {
      const errs = Object.keys(this.data?.errors || {});
      const empty = this.all.length
        ? T('models.noMatch')
        : errs.length
          ? T('models.noneAvailable')
          : T('models.noneListed');
      list.innerHTML = '<div class="mp-empty' + (this.all.length ? '' : ' mp-none') + '">' + esc(empty) + '</div>';
      return;
    }
    if (this.idx >= this.filtered.length) this.idx = 0;
    let html = '';
    // Cada model en dues línies: la insígnia de la seva família (la inicial sobre un color propi), el nom i, a sota,
    // d'on surt i què sap fer. Abans era un nom pla en una llista d'una línia.
    const itemHTML = (m, i, showProv) => {
      const nice = this.nice(m.id), fam = (window.gregalModelName?.family?.(m.id)) || '';
      const key = fam || m.prov || nice, hue = [...key].reduce((h, c) => (h * 31 + c.charCodeAt(0)) % 360, 7);
      const caps = this.capsHTML(m.caps || {});
      const source = [showProv ? m.prov : '', m.id.includes('/') ? m.id : ''].filter(Boolean).join(' · ');
      const from = source ? '<span class="mp-from">' + esc(source) + '</span>' : '';
      return '<div class="mp-item' + (i === this.idx ? ' on' : '') + (m.cur ? ' cur' : '') + '" data-i="' + i + '" role="option" aria-selected="' + (m.cur) + '">' +
        '<span class="mp-badge" style="--mb-h:' + hue + '" aria-hidden="true">' + esc((fam || nice || m.id).charAt(0).toUpperCase()) + '</span>' +
        '<span class="mp-text"><span class="mp-id" title="' + esc(m.sel) + '">' + esc(nice) + '</span>' +
          (from || caps ? '<span class="mp-sub">' + from + '<span class="mp-caps">' + caps + '</span></span>' : '') + '</span>' +
        '<span class="mp-mark">' + (m.cur ? '✓' : '') + '</span>' +
      '</div>';
    };
    const indices = new Map(this.filtered.map((m,i) => [m,i]));
    const recent = this.filtered.filter(m => m.recent >= 0);
    if (recent.length) {
      html += '<div class="mp-prov">' + T('models.recent') + '</div>';
      recent.forEach(m => html += itemHTML(m, indices.get(m), true));
    }
    const rest = this.filtered.filter(m => m.recent < 0);
    const counts = new Map();
    for (const m of rest) counts.set(m.prov, (counts.get(m.prov) || 0) + 1);
    let lastProv = '';
    rest.forEach(m => {
      const i = indices.get(m);
      if (m.prov !== lastProv) {
        const n = counts.get(m.prov);
        html += '<div class="mp-prov"><span>' + esc(m.prov) + '</span><span class="mp-prov-n">' + n + '</span></div>'; lastProv = m.prov;
      }
      html += itemHTML(m, i);
    });
    list.innerHTML = html;
    list.querySelectorAll('.mp-item').forEach(el => {
      const m = this.filtered[+el.dataset.i];
      const next = el.nextSibling;
      list.insertBefore(wrap(el,m.sel),next);
      el.onclick = () => { this.idx = +el.dataset.i; this.pick(); };
    });
    const on = list.querySelector('.mp-item.on'); if (on) on.scrollIntoView({ block: 'nearest' });
  },
  key(e) {
    if (e.isComposing || !this.filtered.length) return;
    if (e.key === 'Enter') { e.preventDefault(); this.pick(); return; }
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    e.preventDefault();
    const list = this.box.querySelector('.mp-list');
    list.querySelector('.mp-item.on')?.classList.remove('on');
    const n = this.filtered.length;
    this.idx = (this.idx + (e.key === 'ArrowDown' ? 1 : -1) + n) % n;
    const row = list.querySelector('[data-i="' + this.idx + '"]');
    row.classList.add('on');
    row.scrollIntoView({block:'nearest'});
  },
  async pick() {
    const m = this.filtered[this.idx];
    if (!m || this.busy) return;
    this.busy = true;
    const request = this.requestId;
    const foot = this.box.querySelector('.mp-foot');
    foot.innerHTML = '<div class="mp-subhead">' + T('models.validating') + esc(m.sel) + '…</div>';
    try {
      // G().api posa el token Bearer si n'hi ha; el servidor valida que el
      // proveïdor anunciï el model abans de fixar res.
      const res = await G().api('/api/model', { method: 'POST', body: JSON.stringify({ model: m.sel }) });
      if (!res.ok) throw new Error(await res.text());
      this.remember(m.sel);
      // Amb el fil buit, cap línia (tapava la salutació): el xip del model ja diu el nou
      // nom i fa un flaix. Amb conversa, un separador discret amb el nom bonic.
      const nice = (window.gregalModelName && window.gregalModelName(m.id)) || m.id;
      if (document.querySelector('#log .msg.u')) {
        G().add('sys', '', '<span class="model-switch" title="' + esc(m.sel) + '">⇄ ' + esc(T('models.nowAnswers')) + ' <b>' + esc(nice) + '</b></span>');
      }
      const pill = document.getElementById('modelPill');
      if (pill) { pill.classList.remove('mp-flash'); void pill.offsetWidth; pill.classList.add('mp-flash'); setTimeout(() => pill.classList.remove('mp-flash'), 1400); }
      G().activityItem('model', m.sel, '', 'ok');
      if (request === this.requestId) this.close();
      else if (!this.box.hidden) this.open(this.anchor, true);
      G().refresh();
    } catch (e) {
      if (request !== this.requestId) return;
      foot.innerHTML = '<div class="mp-err">' + esc(e.message || e) + '</div>';
    } finally { this.busy = false; }
  },
};

export const composer = {
  box: null, items: [], idx: 0, kind: null,
  init() {
    const input = $('in');
    if (!input) return;
    this.box = document.createElement('div');
    this.box.id = 'suggest';
    this.box.hidden = true;
    $('box').appendChild(this.box);
    input.addEventListener('input', () => this.update());
    input.addEventListener('keydown', e => this.key(e), true);
    document.addEventListener('click', e => { if (!this.box.contains(e.target)) this.hide(); });
  },
  hide() { this.box.hidden = true; this.items = []; this.kind = null; },
  token() {
    const input = $('in');
    const upto = input.value.slice(0, input.selectionStart);
    const m = upto.match(/(^|\s)([/@])([^\s]*)$/);
    return m ? { sign: m[2], word: m[3], start: upto.length - m[3].length - 1 } : null;
  },
  async update() {
    const t = this.token();
    if (!t) { this.hide(); return; }
    if (t.sign === '/') {
      this.kind = '/';
      const ca = idioma() === 'ca';
      this.items = COMMANDS.filter(c => c.cmd.startsWith('/' + t.word) || c.en.startsWith('/' + t.word)).slice(0, 8)
        .map(c => ({ cmd: ca ? c.cmd : c.en, desc: T(c.desc), run: c.run }));
      // Prompts dels servidors MCP (/mcp__servidor__prompt): s'expandeixen
      // al compositor perquè la persona els revisi abans d'enviar.
      const prompts = (await mcpPrompts()).filter(p => p.command.startsWith('/' + t.word));
      this.items = this.items.concat(prompts.slice(0, Math.max(0, 8 - this.items.length))
        .map(p => ({ cmd: p.command, desc: p.description || T('cmd.mcpPrompt'), run: () => runMcpPrompt(p) })));
    } else {
      this.kind = '@';
      const all = await files.paths();
      const q = t.word.toLowerCase();
      this.items = all.filter(p => p.toLowerCase().includes(q)).slice(0, 8).map(p => ({ cmd: p, desc: '' }));
    }
    this.idx = 0;
    this.draw();
  },
  draw() {
    if (!this.items.length) { this.hide(); return; }
    this.box.innerHTML = this.items.map((it, i) =>
      '<div class="sg-item' + (i === this.idx ? ' on' : '') + '" data-i="' + i + '"><b>' + esc(it.cmd) + '</b>' +
      (it.desc ? '<span>' + esc(it.desc) + '</span>' : '') + '</div>').join('');
    this.box.hidden = false;
    this.box.querySelectorAll('.sg-item').forEach(el =>
      el.onclick = () => { this.idx = +el.dataset.i; this.pick(); });
  },
  key(e) {
    if (this.box.hidden || !this.items.length) return;
    if (e.key === 'ArrowDown') { e.preventDefault(); this.idx = (this.idx + 1) % this.items.length; this.draw(); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); this.idx = (this.idx - 1 + this.items.length) % this.items.length; this.draw(); }
    else if (e.key === 'Enter' || e.key === 'Tab') { e.preventDefault(); e.stopPropagation(); this.pick(); }
    else if (e.key === 'Escape') { this.hide(); }
  },
  pick() {
    const it = this.items[this.idx];
    const t = this.token();
    if (!it || !t) return;
    const input = $('in');
    if (this.kind === '/') {
      input.value = input.value.slice(0, t.start) + input.value.slice(input.selectionStart);
      this.hide();
      if (it.run) it.run();
      input.focus();
      return;
    }
    input.value = input.value.slice(0, t.start) + '@' + it.cmd + ' ' + input.value.slice(input.selectionStart);
    this.hide();
    input.focus();
  },
};

// --------------------------------------------------------------------- HUD

export const hud = {
  cost: 0,
  set(text) { const el = $('hudCost'); if (el) el.textContent = text; },
  addCost(usd) {
    this.cost += usd || 0;
    if (this.cost > 0) this.set('$' + this.cost.toFixed(4));
  },
};

// ------------------------------------------------------------------ arrencada

export function boot() {
  // L'idioma, primer de tot: si no, la finestra surt en català i salta a
  // l'anglès un cop carregada, i es veu el salt.
  window.gregalT = T;
  window.gregalTEn = tEn;
  // Si aquest navegador no ha triat idioma, mana el config del servidor:
  // refresh() ens porta el valor i crida aquesta funcio.
  window.gregalLang = defineixPerDefecte;
  aplicaIdioma();
  // Se sincronitza el nom, però triar-lo és opcional dins d'«El meu equip».
  // La primera visita ja permet escriure sense haver de tancar cap diàleg.
  setTimeout(() => collective.refresh({ask:false}), 1500);
  composer.init();
  sessions.init();
  workshop.init();
  const runBtn = $('procRun'), cmdIn = $('procCmd');
  if (runBtn) runBtn.onclick = () => { term.run(cmdIn.value); cmdIn.value = ''; };
  if (cmdIn) cmdIn.onkeydown = e => { if (e.key === 'Enter') { term.run(cmdIn.value); cmdIn.value = ''; } };
  const refreshBtn = $('changesRefresh');
  if (refreshBtn) refreshBtn.onclick = () => {
    document.dispatchEvent(new CustomEvent('gregal:project-edited'));
    changes.load();
  };
  const treeRefresh = $('treeRefresh');
  if (treeRefresh) treeRefresh.onclick = () => { files.cache = null; files.load("",true); };
  const wsBtn = $('wsBtn');
  if (wsBtn) wsBtn.onclick = () => workspaces.pick();
  const newProject = $('newproject');
  if (newProject) newProject.onclick = () => nouProjecte();
  const sideCompactBtn = $('sideCompact');
  if (sideCompactBtn) sideCompactBtn.onclick = () => {
    const side = $('side');
    if (!side || mobile.matches) return;
    const compact = !side.classList.contains('compact');
    side.classList.toggle('compact', compact);
    sideCompactBtn.dataset.i18nTitle = compact ? 'ui.sidebarExpand' : 'ui.sidebarCompact';
    sideCompactBtn.title = T(sideCompactBtn.dataset.i18nTitle);
    sideCompactBtn.setAttribute('aria-pressed', compact ? 'true' : 'false');
    try { localStorage.setItem('gregal_side_compact', compact ? '1' : '0'); } catch (e) {}
  };
  document.querySelectorAll('[data-inspector]').forEach(b => b.onclick = () => {
    const view = b.dataset.inspector || 'agent';
    if (view === 'agent') { G().setView('agent'); $('in')?.focus(); return; }
    G().setView(view);
  });
  const convToggle = $('convToggle');
  if (convToggle) convToggle.onclick = () => {
    const search = $('convSearch'), list = $('convs');
    const hidden = list && !list.hidden;
    // A la barra neta la cerca és a dalt i busca a tota la llista: no es plega amb «Altres».
    if (search && !search.closest('.side-quick')) search.hidden = hidden;
    if (list) list.hidden = hidden;
    convToggle.setAttribute('aria-expanded', hidden ? 'false' : 'true');
  };
  // El nom del projecte a la capçalera és dins del xip de la carpeta
  // (app/folder.js), que ja obre el selector.
  const workspaceButton = $('activeWorkspace');
  if (workspaceButton) workspaceButton.onclick = () => workspaces.pick();
  document.addEventListener('keydown', e => {
    if (!(e.ctrlKey || e.metaKey)) return;
    if (e.key === 't') { e.preventDefault(); sessions.open(); }
    else if (e.key === 'd') { e.preventDefault(); G().setView('canvis'); }
    else if (e.key === 'e') { e.preventDefault(); G().setView('fitxers'); files.load(); }
    else if (e.key === 'g') { e.preventDefault(); G().setView('grafs'); }
  });
  // Canvis i Fitxers són de Codi: des dels Vents, la drecera hi porta i Codi
  // obre la vista en arrencar (no es queda sense fer res).
  const enCodi = () => !window.gregalProduct || window.gregalProduct === 'codi';
  document.addEventListener('keydown', e => {
    if (e.key !== 'Tab' || !e.ctrlKey || e.altKey || !window.gregalDesktop || !enCodi() || e.isComposing ||
        G().hasOpenLayer?.() || window.gregalPalette?.isOpen?.()) return;
    e.preventDefault(); e.stopPropagation();
    sessions.cycle(e.shiftKey ? -1 : 1);
  }, true);
  const aCodi = view => { try { sessionStorage.setItem('gregal_obre_vista', view); } catch (e) {} location.href = window.gregalDesktop ? '/' : '/codi/'; };
  if (enCodi()) {
    let vista = null;
    try { vista = sessionStorage.getItem('gregal_obre_vista'); sessionStorage.removeItem('gregal_obre_vista'); } catch (e) {}
    if (vista === 'navegador') G().setView('navegador');
    else if (vista === 'canvis') { G().setView('canvis'); }
    else if (vista === 'fitxers') { G().setView('fitxers'); files.load(); }
  }
  // Dreceres del menú natiu de l'escriptori.
  if (window.gregalDesktop && window.gregalDesktop.onCommand) {
    window.gregalDesktop.onCommand(name => {
      if ((name === 'changes' || name === 'files') && !enCodi()) aCodi(name === 'changes' ? 'canvis' : 'fitxers');
      else if (name === 'open-project') workspaces.pick();
      // Menú «Configuració…»: directament a Compte i connexió.
      else if (name === 'settings') prefs.obre('account');
      else if (name === 'new-session') sessions.open();
      else if (name === 'changes') { G().setView('canvis'); }
      else if (name === 'files') { G().setView('fitxers'); files.load(); }
      // Ctrl+Alt+N (global): una nota nova al full de notes, sigui on sigui
      // (Codi o Vents), sense canviar de pàgina.
      else if (name === 'quick-note') {
        if (window.gregalQuickNotes) window.gregalQuickNotes.newNote();
        else if (window.gregalWindsNotes && document.body.classList.contains('shell-winds')) window.gregalWindsNotes(true);
        else location.href = '/vents/#notes-capture';
      }
    });
  }
  models.init();
  office.init();
  browser.init();
  convs.init();
  prefs.init();
  attach.init();
  window.gregalPanels = { sessions, changes, files, browser, term, composer, hud, workspaces, models, office, convs, prefs, attach, flows, workshop };
  // Les pestanyes alienes no s'actualitzaven mentre treballaven (render només
  // a boot i a done). Polling lleuger: si alguna sessió està busy, repinta.
  // Fora de línia el sondeig s'espaia (un cop cada 15 s) i, quan torna,
  // repinta tot: és api() qui marca l'estat, aquí només es respecta.
  let nextSessionPoll = 0, pollingSessions = false;
  setInterval(async () => {
    if (document.hidden || pollingSessions || Date.now() < nextSessionPoll) return;
    pollingSessions = true;
    const delay = window.gregalOffline ? 15000 : G()?.viewActual() === 'workshop' ? 1500 : 5000;
    nextSessionPoll = Date.now() + delay;
    try {
      const list = await sessions.list();
      sessions.syncCurrent(list).catch(() => {});
      if (G()?.viewActual() === 'workshop') await workshop.update(list);
      await sessions.render(list);
    } catch (e) {} finally { pollingSessions = false; }
  }, 1000);
  const retry = document.getElementById('offlineRetry');
  if (retry) retry.onclick = () => { G().refresh(); };
  // El que es pinta des d'aquí no porta data-i18n: en canviar d'idioma es
  // torna a pintar el que es veu, i el selector de models es refà en obrir-lo.
  document.addEventListener('gregal:idioma', () => {
    if (sessions._lastList.length) { sessions._firma = null; sessions.render(sessions._lastList); }
    if (changes.data) changes.render();
    if (G()?.viewActual?.() === 'terminal') term.load();
    if (models.box && models.box.hidden) { models.box.remove(); models.box = null; }
  });
}

// ------------------------------------------------------------- workspaces

export const workspaces = {
  // El selector és el mateix a l'escriptori i al navegador: recents,
  // navegador de carpetes del servidor i ruta a mà. A l'escriptori, a
  // més, el diàleg natiu del sistema. Abans al navegador era un prompt()
  // amb una llista numerada, i al Windows escriure una ruta sense
  // equivocar-se era la part més lenta d'obrir un projecte.
  async pick(options = {}) {
    if (document.querySelector('.ws-overlay')) return;
    const t = k => (typeof window.gregalT === 'function' && window.gregalT(k)) || '';
    const esc = x => String(x == null ? '' : x).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    const ov = document.createElement('div');
    ov.className = 'ws-overlay';
    ov.innerHTML =
      '<div class="ws-box" role="dialog" aria-modal="true" aria-labelledby="wsTitle">' +
      '<h3 id="wsTitle">' + esc(options.title || (options.create ? (t('ws.nouProjecte') || 'New project') : (t('ws.titol') || 'Project for this session'))) + '<button class="x" aria-label="' + esc(t('btn.close') || 'Close') + '">×</button></h3>' +
      '<div class="ws-sec">' + esc(t('ws.recents') || 'Recent') + '</div><div class="ws-list" id="wsRecents"><div class="ws-item"><span>' + esc(t('ui.loading') || 'Loading…') + '</span></div></div>' +
      '<div class="ws-sec">' + esc(t('ws.navega') || 'Browse') + '</div>' +
      '<div class="ws-path"><input id="wsPath" spellcheck="false" placeholder="' + esc(t('ws.ruta') || 'Folder path (Enter to go)') + '"/>' +
      (window.gregalDesktop && window.gregalDesktop.chooseFolder ? '<button class="ws-btn" id="wsNatiu">' + esc(t('ws.dialeg') || 'System dialog…') + '</button>' : '') + '</div>' +
      '<div class="ws-crumbs" id="wsCrumbs"></div><div class="ws-dirs" id="wsDirs"></div>' +
      '<div class="ws-foot"><span class="info" id="wsInfo"></span>' +
      '<button class="ws-btn" id="wsCancel">' + esc(t('ws.cancella') || 'Cancel') + '</button>' +
      '<button class="ws-btn primari" id="wsTria">' + esc(options.chooseLabel || (options.create ? (t('ws.creaProjecte') || 'Create project') : (t('ws.tria') || 'Choose this folder'))) + '</button></div></div>';
    document.body.appendChild(ov);
    const q = id => ov.querySelector('#' + id);
    let actual = '';
    const tanca = () => ov.remove();
    // onChoose: qui obre el selector només vol la carpeta (p. ex. una font
    // de coneixement) i no canviar el projecte de la sessió.
    const tria = async path => { if (await (options.onChoose ? options.onChoose(path) : this.set(path, options))) tanca(); };
    ov.querySelector('.x').onclick = tanca;
    q('wsCancel').onclick = tanca;
    ov.addEventListener('click', e => { if (e.target === ov) tanca(); });
    const onKey = e => { if (e.key === 'Escape') { tanca(); document.removeEventListener('keydown', onKey); } };
    document.addEventListener('keydown', onKey);
    // El camp es pot fer servir abans que arribin les dades: si l'usuari hi
    // escriu, la càrrega inicial no li ha de trepitjar el text.
    let escrit = false;
    q('wsPath').addEventListener('input', () => { escrit = true; });
    q('wsPath').focus();

    // Recents
    let recents = [], current = '';
    try { const r = await j('/api/workspaces'); recents = r.workspaces || []; current = r.current || ''; } catch (e) {}
    const rl = q('wsRecents');
    rl.innerHTML = recents.length ? recents.slice(0, 8).map(w => {
      // La icona real del projecte, la mateixa que la barra lateral.
      if (w.path) projectIcons.request(w.path);
      return '<div class="ws-item' + (w.path === current ? ' cur' : '') + '" data-p="' + esc(w.path) + '">' + (w.path ? projectIcons.span(w.path) : '') + '<b>' + esc(w.name || w.path) + '</b><span>' + esc(w.path) + '</span>' +
      (w.path === current ? '<span class="git">' + esc(t('ws.actual') || 'current') + '</span>' : '') + '</div>';
    }).join('')
      : '<div class="ws-item"><span>' + esc(t('ws.capRecent') || 'No recent projects.') + '</span></div>';
    rl.querySelectorAll('.ws-item[data-p]').forEach(el => { el.onclick = () => tria(el.dataset.p); });

    // Navegador
    // Cada navegació té número: una resposta que arriba tard (la inicial,
    // p. ex.) no pot pintar per sobre d'una de més nova.
    let torn = 0;
    const navega = async (path, inicial) => {
      const meu = ++torn;
      if (!inicial) escrit = false;
      let d;
      try { d = await j('/api/dirs' + (path ? '?path=' + encodeURIComponent(path) : '')); }
      catch (e) { if (meu === torn) { q('wsInfo').textContent = String(e.message || e); q('wsInfo').title = q('wsInfo').textContent; } return; }
      if (meu !== torn) return;
      actual = d.path;
      if (!(inicial && escrit)) q('wsPath').value = d.path;
      q('wsInfo').textContent = (d.git ? '⎇ ' : '') + d.path + (d.hidden ? ' · ' + d.hidden + ' ' + (t('ws.amagades') || 'hidden') : '');
      q('wsInfo').title = q('wsInfo').textContent;
      const parts = [];
      if (d.roots && d.roots.length > 1) parts.push('<button data-p="' + esc(d.roots[0]) + '" title="' + esc(d.roots.join(' · ')) + '">' + esc(t('ws.unitats') || 'Drives') + '</button>');
      if (d.home) parts.push('<button data-p="' + esc(d.home) + '">~</button>');
      if (d.parent) parts.push('<button data-p="' + esc(d.parent) + '">↑ ' + esc(t('ws.amunt') || 'up') + '</button>');
      // Engrunes: cada tros de la ruta és clicable.
      const sep = d.path.includes('\\') ? '\\' : '/';
      const trossos = d.path.split(/[\\/]+/).filter(Boolean);
      let acum = d.path.startsWith('/') ? '' : '';
      const crumbs = trossos.map((tr, i) => {
        acum = i === 0 ? (d.path.startsWith('/') ? '/' + tr : tr + (tr.endsWith(':') ? sep : '')) : acum.replace(/[\\/]$/, '') + sep + tr;
        return '<button data-p="' + esc(acum) + '">' + esc(tr.replace(/[\\/]$/, '')) + '</button>';
      });
      q('wsCrumbs').innerHTML = parts.join('') + (parts.length ? '<span>│</span>' : '') + crumbs.join('<span>›</span>');
      q('wsCrumbs').querySelectorAll('button').forEach(b => { b.onclick = () => navega(b.dataset.p); });
      let unitats = null;
      if (d.roots && d.roots.length > 1) {
        unitats = d.roots.map(r => '<button class="ws-dir" data-p="' + esc(r) + '">🖴 ' + esc(r) + '</button>').join('');
      }
      const llista = (d.dirs || []).map(e =>
        '<button class="ws-dir" data-p="' + esc(e.path) + '" title="' + esc(e.path) + '">📁 <span>' + esc(e.name) + '</span>' + (e.git ? '<span class="git">git</span>' : '') + '</button>').join('');
      q('wsDirs').innerHTML = llista || '<div class="ws-dir" style="color:var(--faint)">' + esc(t('ws.buida') || 'No subfolders.') + '</div>';
      q('wsDirs').querySelectorAll('.ws-dir[data-p]').forEach(b => {
        b.onclick = () => navega(b.dataset.p);
        b.ondblclick = () => tria(b.dataset.p);
      });
      q('wsCrumbs').dataset.unitats = unitats || '';
      const unitatsBtn = q('wsCrumbs').querySelector('button[title]');
      if (unitatsBtn && unitats) unitatsBtn.onclick = () => { q('wsDirs').innerHTML = unitats; q('wsDirs').querySelectorAll('.ws-dir').forEach(b => { b.onclick = () => navega(b.dataset.p); }); };
    };
    q('wsPath').addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); navega(q('wsPath').value.trim()); } });
    q('wsTria').onclick = () => tria(q('wsPath').value.trim() || actual);
    if (q('wsNatiu')) q('wsNatiu').onclick = async () => {
      const dir = await window.gregalDesktop.chooseFolder();
      if (dir) tria(dir);
    };
    await navega(current || '', true);
  },
  async set(path, options = {}) {
    try {
      if (options.create) {
        await sessions.open(path);
        G().setView('agent');
        return true;
      }
      await j('/api/workspaces', { method: 'POST', body: JSON.stringify({ path }) });
      files.cache = null;
      await G().refresh();
      files.load(); changes.load();
      if (window.gregalPanels && window.gregalPanels.convs) window.gregalPanels.convs.draw();
      // La pestanya duu el nom del projecte: sense repintar-la, deia
      // l'antic fins al missatge següent.
      if (window.gregalPanels && window.gregalPanels.sessions) window.gregalPanels.sessions.render();
      // Amb la conversa buida, l'avís deixava la pantalla inicial com una
      // sola línia «Projecte · …»: el canvi ja es veu a la capçalera.
      const conversa = document.getElementById('main');
      if (!options.quiet && conversa && conversa.classList.contains('on')) G().sys(T('ui.project') + ' · ' + path);
      return true;
    } catch (e) {
      alert(T('conv.open.error') + e.message);
      return false;
    }
  },
};
