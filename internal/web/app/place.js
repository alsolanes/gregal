// place: on treballa Gregal ara (aquest ordinador o un servidor) i a quins
// llocs pots anar, per a Configuració › Compte i connexió i la xapa de la
// capçalera. Sense DOM: prefs.js en pinta el resultat.
//
// A l'escriptori ho diu el procés principal (gregalDesktop.connection); al
// navegador, l'adreça de la pàgina: una adreça de loopback és aquest
// ordinador, qualsevol altra és un servidor.
const LOOPBACK = /^(localhost|127(?:\.\d{1,3}){3}|\[::1\]|::1)$/i;

export function placeInfo(desktop, location) {
  const d = desktop && typeof desktop === 'object' ? desktop : null;
  if (d && d.connection) {
    const c = d.connection;
    const server = c.mode === 'server';
    const canSwitch = !c.locked && typeof d.switchConnection === 'function';
    const places = [{ to: 'local', label: '', local: true, current: !server }];
    if (server) places.push({ to: '', label: c.label || '', user: c.user || '', current: true });
    for (const s of c.servers || []) places.push({ to: s.url, label: s.label || s.url, user: s.user || '', current: false });
    return {
      app: 'desktop', kind: server ? 'server' : 'local', label: server ? c.label || '' : '', user: server ? c.user || '' : '',
      locked: !!c.locked, places: canSwitch ? places : places.filter(p => p.current),
      canAdd: !c.locked && typeof d.openConnection === 'function',
    };
  }
  const host = String(location && location.hostname || '');
  const local = !host || LOOPBACK.test(host);
  return { app: 'web', kind: local ? 'local' : 'server', label: local ? '' : String(location.host || host), user: '', locked: true, places: [], canAdd: false };
}

// placeText: les frases de la capçalera i de la secció, en català o anglès.
export function placeText(info, en) {
  const L = (ca, eng) => (en ? eng : ca);
  const who = info.user ? L(' com a ', ' as ') + info.user : '';
  const where = info.kind === 'server'
    ? L('Treballes al servidor ', 'You are working on the server ') + info.label + who
    : L('Treballes en aquest ordinador', 'You are working on this computer');
  const chip = info.kind === 'server' ? info.label : L('Aquest ordinador', 'This computer');
  const help = L('Les converses, els projectes i els vents es queden on es creen: les d’aquest ordinador no es veuen al servidor, ni al revés. Canviar de lloc no esborra res.',
    'Conversations, projects and winds stay where they were created: those on this computer are not seen on the server, nor the other way round. Switching place deletes nothing.');
  const locked = info.app === 'desktop' && info.locked ? L('El lloc el fixa GREGAL_URL en obrir l’app.', 'The place is set by GREGAL_URL when the app opened.') : '';
  return { where, chip, help, locked };
}
