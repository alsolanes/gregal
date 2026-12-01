// Penell flotant de l'escriptori (internament «mascota»): una finestreta sense marc, transparent i
// sempre a sobre que fa de mirall de l'estat de l'app (repòs, treballant,
// esperant, fet, error). La pàgina de confiança li envia l'estat (via
// preload.js → main.js) i aquest mòdul el reenvia a mascot.html. Només
// existeix si l'usuari l'activa a Preferències (gregal_desktop_mascot = '1').
// Un clic curt torna el focus a la finestra principal; mantenir premut i
// moure l'arrossega (ho fa mascot-view.js amb pointer events i aquí es mou
// la finestra, sempre dins de l'àrea útil de la pantalla). Es pot plegar en
// un puntet, enganxar a un racó o amagar (apaga la preferència). Recorda la
// posició i si és plegat en un JSON propi, amb les precaucions de
// window-state.js.
// Mode «vora» (el dock dels vents): deixat a tocar de la vora dreta o
// esquerra (no en un racó), es torna una pestanya de 64×132 enganxada a la
// vora amb la cara d'un vent, les novetats i un «+». La pàgina de confiança
// li diu quin vent (setWind); el clic i el «+» tornen a la pàgina (onDock).
// Arrossegar-la amunt i avall la mou per la vora; cap endins, torna a penell.
// És una opció (DOCK_PREF_KEY, apagada per defecte): apagada, la vora fa el
// que feia abans, l'imant de sempre.
const fs = require('fs');
const path = require('path');
const { pathToFileURL } = require('url');

const PREF_KEY = 'gregal_desktop_mascot';
const DOCK_PREF_KEY = 'gregal_desktop_mascot_dock';
const MOODS = new Set(['idle', 'working', 'waiting', 'done', 'error']);
const SIZE = 120;
// Plegat: un puntet de 32 px dins d'una finestra de 40 (l'ombra hi cap).
const COLLAPSED_SIZE = 40;
const STATE_FILE = 'mascot-window.json';
const MARGIN = 24;
// En deixar-lo a menys d'això d'una vora, s'hi enganxa (a MARGIN).
const MAGNET = 32;
// Desplaçament màxim que s'accepta en un arrossegament (en píxels DIP).
const MAX_DRAG = 20000;
// La pestanya de la vora.
const EDGE_W = 64;
const EDGE_H = 132;
const EDGES = new Set(['left', 'right']);
// Arrossegar la pestanya cap endins més d'això la torna a penell.
const UNDOCK = 48;
// La cara del vent arriba com a PNG en data URL; més d'això no és una cara.
const MAX_FACE = 300000;

// Textos dels controls: la finestreta no carrega i18n.js.
const STRINGS = {
    ca: {
        collapse: 'Plega (Esc)', expand: 'Desplega', snap: 'Enganxa a un racó', hide: 'Amaga (es torna a activar a Preferències)', drag: 'Clica per obrir Gregal · mantén premut i mou per arrossegar',
        open: 'Obre %s', news: '%d novetats', newsOne: '1 novetat', newChat: 'Conversa nova amb %s', pin: 'Fixa %s', follow: 'El de l’última conversa', panel: 'Torna al penell', hideShort: 'Amaga',
    },
    en: {
        collapse: 'Minimize (Esc)', expand: 'Expand', snap: 'Snap to a corner', hide: 'Hide (turn it back on in Preferences)', drag: 'Click to open Gregal · hold and move to drag',
        open: 'Open %s', news: '%d new', newsOne: '1 new', newChat: 'New conversation with %s', pin: 'Pin %s', follow: 'The one from the last conversation', panel: 'Back to the panel', hideShort: 'Hide',
    },
};

function positionPath(dir) {
    return path.join(dir, STATE_FILE);
}

const sizeFor = collapsed => (collapsed ? COLLAPSED_SIZE : SIZE);
// Mida de la finestra: quadrada (penell o puntet) o la pestanya de la vora.
// Les funcions de posició accepten un número (quadrat) o {w, h}.
const dimsFor = (collapsed, edge) => (edge ? { w: EDGE_W, h: EDGE_H } : { w: sizeFor(collapsed), h: sizeFor(collapsed) });
const wOf = size => (typeof size === 'number' ? size : size.w);
const hOf = size => (typeof size === 'number' ? size : size.h);

function primaryArea(screen) {
    try { return screen && screen.getPrimaryDisplay().workArea || null; } catch (_) { return null; }
}

// Àrea útil de la pantalla on cau el centre de la finestra (o la més
// propera); si no se'n sap res, la principal.
function workAreaFor(screen, x, y, size) {
    const cx = Math.round(x + wOf(size) / 2), cy = Math.round(y + hOf(size) / 2);
    try {
        if (screen && typeof screen.getDisplayNearestPoint === 'function') {
            const d = screen.getDisplayNearestPoint({ x: cx, y: cy });
            if (d && (d.workArea || d.bounds)) return d.workArea || d.bounds;
        }
    } catch (_) {}
    try {
        const displays = screen ? screen.getAllDisplays() : [];
        const hit = displays.find(d => {
            const a = d.workArea || d.bounds;
            return a && cx >= a.x && cx < a.x + a.width && cy >= a.y && cy < a.y + a.height;
        });
        if (hit) return hit.workArea || hit.bounds;
    } catch (_) {}
    return primaryArea(screen);
}

// Manté la finestra sencera dins de l'àrea.
function clampToArea(pos, size, area) {
    if (!area) return { x: Math.round(pos.x), y: Math.round(pos.y) };
    const maxX = area.x + Math.max(0, area.width - wOf(size));
    const maxY = area.y + Math.max(0, area.height - hOf(size));
    return {
        x: Math.round(Math.min(Math.max(pos.x, area.x), maxX)),
        y: Math.round(Math.min(Math.max(pos.y, area.y), maxY)),
    };
}

// En deixar-la prop d'una vora, s'hi enganxa amb el marge habitual.
function magnet(pos, size, area) {
    if (!area) return pos;
    let { x, y } = pos;
    const right = area.x + area.width - size - MARGIN, bottom = area.y + area.height - size - MARGIN;
    if (x - area.x < MAGNET) x = area.x + MARGIN;
    else if (area.x + area.width - (x + size) < MAGNET) x = right;
    if (y - area.y < MAGNET) y = area.y + MARGIN;
    else if (area.y + area.height - (y + size) < MAGNET) y = bottom;
    return clampToArea({ x, y }, size, area);
}

// Deixat a prop de la vora dreta o esquerra (però no en un racó, que és
// del penell), s'hi enganxa com a pestanya. Torna 'left', 'right' o null.
function edgeOf(pos, size, area) {
    if (!area) return null;
    const w = wOf(size), h = hOf(size);
    const nearTop = pos.y - area.y < MAGNET, nearBottom = area.y + area.height - (pos.y + h) < MAGNET;
    if (nearTop || nearBottom) return null;
    if (pos.x - area.x < MAGNET) return 'left';
    if (area.x + area.width - (pos.x + w) < MAGNET) return 'right';
    return null;
}

// On va la pestanya: a tocar de la vora, amb el centre a l'alçada `cy`.
function dockAt(edge, cy, area) {
    if (!area) return { x: 0, y: Math.round(cy - EDGE_H / 2) };
    const x = edge === 'left' ? area.x : area.x + area.width - EDGE_W;
    return clampToArea({ x, y: cy - EDGE_H / 2 }, { w: EDGE_W, h: EDGE_H }, area);
}

// Els quatre racons, en sentit horari: dalt-esquerra, dalt-dreta,
// baix-dreta, baix-esquerra.
function corners(size, area) {
    const l = area.x + MARGIN, t = area.y + MARGIN;
    const r = area.x + area.width - size - MARGIN, b = area.y + area.height - size - MARGIN;
    return [{ x: l, y: t }, { x: r, y: t }, { x: r, y: b }, { x: l, y: b }].map(p => clampToArea(p, size, area));
}

// Si ja és a un racó, passa al següent (horari); si no, al més proper.
function nextCorner(pos, size, area) {
    if (!area) return pos;
    const cs = corners(size, area);
    const at = cs.findIndex(c => Math.abs(c.x - pos.x) <= 2 && Math.abs(c.y - pos.y) <= 2);
    if (at >= 0) return cs[(at + 1) % cs.length];
    let best = cs[0], dist = Infinity;
    for (const c of cs) {
        const d = (c.x - pos.x) ** 2 + (c.y - pos.y) ** 2;
        if (d < dist) { dist = d; best = c; }
    }
    return best;
}

// Canviar de mida (plegar/desplegar) sense que salti: es manté la vora més
// propera de l'àrea (a la meitat dreta, la dreta; a baix, la de baix).
function resizeAnchored(pos, oldSize, newSize, area) {
    let x = pos.x, y = pos.y;
    if (area) {
        const cx = pos.x + oldSize / 2, cy = pos.y + oldSize / 2;
        if (cx > area.x + area.width / 2) x = pos.x + oldSize - newSize;
        if (cy > area.y + area.height / 2) y = pos.y + oldSize - newSize;
    }
    return clampToArea({ x, y }, newSize, area);
}

// La posició només val si cau dins d'alguna pantalla (un monitor
// desconnectat deixaria la mascota invisible); si no, a baix a la dreta de
// la pantalla principal. Torna també si era plegada o enganxada a una vora
// (llavors a tocar de la vora de la pantalla on és, encara que hagi canviat).
function loadPosition(dir, screen) {
    let pos = null;
    let collapsed = false;
    let edge = null;
    try {
        const raw = JSON.parse(fs.readFileSync(positionPath(dir), 'utf8'));
        edge = EDGES.has(raw.edge) ? raw.edge : null;
        collapsed = !edge && raw.collapsed === true;
        if (Number.isFinite(raw.x) && Number.isFinite(raw.y) && raw.x > -2000 && raw.x < 10000 && raw.y > -2000 && raw.y < 10000) {
            pos = { x: Math.round(raw.x), y: Math.round(raw.y) };
        }
    } catch (_) { /* sense fitxer o corromput: posició per defecte */ }
    const size = dimsFor(collapsed, edge);
    let displays = [];
    try { displays = screen ? screen.getAllDisplays() : []; } catch (_) { displays = []; }
    if (pos && displays.length) {
        const cx = pos.x + size.w / 2, cy = pos.y + size.h / 2;
        const hit = displays.find(d => {
            const a = d.workArea || d.bounds;
            return a && cx >= a.x && cx < a.x + a.width && cy >= a.y && cy < a.y + a.height;
        });
        const area = hit && (hit.workArea || hit.bounds);
        pos = !area ? null : edge ? dockAt(edge, cy, area) : clampToArea(pos, size, area);
    }
    const out = edge ? { edge } : collapsed ? { collapsed: true } : {};
    if (pos) return { ...pos, ...out };
    const a = primaryArea(screen);
    if (a && edge) return { ...dockAt(edge, a.y + a.height / 2, a), ...out };
    if (a) return { x: a.x + a.width - size.w - MARGIN, y: a.y + a.height - size.h - MARGIN, ...out };
    return out;
}

function savePosition(dir, pos) {
    try {
        if (!pos || !Number.isFinite(pos.x) || !Number.isFinite(pos.y)) return false;
        fs.mkdirSync(dir, { recursive: true });
        const data = { x: Math.round(pos.x), y: Math.round(pos.y) };
        if (EDGES.has(pos.edge)) data.edge = pos.edge;
        else if (pos.collapsed === true) data.collapsed = true;
        fs.writeFileSync(positionPath(dir), JSON.stringify(data), 'utf8');
        return true;
    } catch (_) {
        return false;
    }
}

// Desplaçament d'un arrossegament: enters finits i raonables, o res.
function validDelta(dx, dy) {
    return Number.isInteger(dx) && Number.isInteger(dy) && Math.abs(dx) <= MAX_DRAG && Math.abs(dy) <= MAX_DRAG;
}

// El vent de la pestanya, tal com l'envia la pàgina de confiança: tot es
// torna a validar (id i noms curts, un color #rrggbb, la cara com a PNG en
// data URL i un comptador). Les opcions del menú (fixar un altre vent) són
// com a molt dotze. Torna null si no hi ha cap vent vàlid.
const WIND_ID = /^[A-Za-z0-9_.-]{1,64}$/;
const FACE_PNG = /^data:image\/png;base64,[A-Za-z0-9+/]+={0,2}$/;
function cleanWind(info) {
    if (!info || typeof info !== 'object' || typeof info.id !== 'string' || !WIND_ID.test(info.id)) return null;
    const name = typeof info.name === 'string' && info.name.trim() ? info.name.trim().slice(0, 60) : info.id;
    const color = typeof info.color === 'string' && /^#[0-9A-Fa-f]{6}$/.test(info.color) ? info.color : '';
    const face = typeof info.face === 'string' && info.face.length <= MAX_FACE && FACE_PNG.test(info.face) ? info.face : '';
    const news = Number.isInteger(info.news) && info.news > 0 ? Math.min(info.news, 999) : 0;
    const pinned = typeof info.pinned === 'string' && WIND_ID.test(info.pinned) ? info.pinned : '';
    const choices = [];
    for (const c of Array.isArray(info.choices) ? info.choices.slice(0, 12) : []) {
        if (c && typeof c.id === 'string' && WIND_ID.test(c.id) && !choices.some(x => x.id === c.id)) {
            choices.push({ id: c.id, name: typeof c.name === 'string' && c.name.trim() ? c.name.trim().slice(0, 60) : c.id });
        }
    }
    return { id: info.id, name, color, face, news, pinned, choices };
}

function createMascotWindow({ BrowserWindow, screen, dir, htmlPath, preloadPath, onActivate, onHide, onDock, Menu, lang, dockTab = false }) {
    // L'opció de la pestanya de la vora.
    let dockOn = dockTab === true;
    let win = null;
    let state = { mood: 'idle', label: '' };
    let collapsed = false;
    let edge = null;
    let wind = null;
    let drag = null;
    let saveTimer = null;
    let displayListener = null;
    const alive = () => !!win && !win.isDestroyed();
    const htmlURL = pathToFileURL(htmlPath).href;
    const strings = () => {
        let l = 'en';
        try { l = typeof lang === 'function' && lang() === 'ca' ? 'ca' : 'en'; } catch (_) {}
        return { ...STRINGS[l] };
    };

    function push() {
        if (alive()) win.webContents.send('gregal:mascot-state', { ...state, collapsed, edge, wind, strings: strings() });
    }
    const dims = () => dimsFor(collapsed, edge);

    function position() {
        const [x, y] = win.getPosition();
        return { x, y };
    }

    function persistNow() {
        if (!alive()) return;
        try { savePosition(dir, { ...position(), collapsed, edge }); } catch (_) {}
    }

    function remember() {
        clearTimeout(saveTimer);
        saveTimer = setTimeout(persistNow, 400);
    }

    // Sempre amb setBounds i la mida explícita: a Windows, setPosition en
    // pantalles amb escales diferents pot anar canviant la mida d'una
    // finestra no redimensionable.
    function moveTo(p, size) {
        const s = size || dims();
        win.setBounds({ x: p.x, y: p.y, width: wOf(s), height: hOf(s) });
    }

    function place(pos, size) {
        if (!alive()) return null;
        const s = size || dims();
        const p = clampToArea(pos, s, workAreaFor(screen, pos.x, pos.y, s));
        moveTo(p, s);
        return p;
    }

    // Canvis de pantalles (monitor desconnectat, resolució, barra de
    // tasques): la tornem a posar dins de l'àrea útil (la pestanya, a tocar
    // de la vora).
    function refit() {
        if (!alive()) return;
        const pos = position();
        if (edge) {
            const s = dims();
            moveTo(dockAt(edge, pos.y + s.h / 2, workAreaFor(screen, pos.x, pos.y, s)), s);
        } else place(pos);
        remember();
    }

    // Passar de penell a pestanya i al revés, mantenint el centre a la
    // mateixa alçada.
    function toEdge(side, cy, area) {
        edge = side;
        collapsed = false;
        moveTo(dockAt(side, cy, area), dims());
    }
    function toPanel(centre, area) {
        edge = null;
        const p = { x: centre.x - SIZE / 2, y: centre.y - SIZE / 2 };
        moveTo(magnet(clampToArea(p, SIZE, area), SIZE, area), SIZE);
    }

    // El penell que surt d'una pestanya: al costat de la mateixa vora, a la mateixa alçada.
    const panelCentre = (pos, side) => ({ x: side === 'left' ? pos.x + MARGIN + SIZE / 2 : pos.x + EDGE_W - MARGIN - SIZE / 2, y: pos.y + EDGE_H / 2 });
    function undock() {
        if (!alive() || !edge) return false;
        const pos = position();
        const area = workAreaFor(screen, pos.x, pos.y, dims());
        drag = null;
        toPanel(panelCentre(pos, edge), area);
        persistNow();
        push();
        return true;
    }

    // Menú del clic dret a la pestanya: fixar un altre vent (o seguir el de
    // l'última conversa), tornar a penell o amagar.
    function dockMenu() {
        const s = strings();
        const items = [];
        if (wind) {
            for (const c of wind.choices) items.push({ id: 'pin:' + c.id, label: s.pin.replace('%s', c.name), checked: wind.pinned === c.id });
            items.push({ id: 'follow', label: s.follow, checked: !wind.pinned });
            items.push({ id: '-' });
        }
        items.push({ id: 'panel', label: s.panel }, { id: 'hide', label: s.hideShort });
        return items;
    }
    function menuChoice(id) {
        if (typeof id !== 'string') return false;
        if (id === 'panel') return undock();
        if (id === 'hide') return api.hide();
        if (id === 'follow') return dock({ action: 'pin', id: '' });
        if (id.startsWith('pin:') && wind && wind.choices.some(c => c.id === id.slice(4))) return dock({ action: 'pin', id: id.slice(4) });
        return false;
    }
    function dock(msg) {
        if (typeof onDock !== 'function') return false;
        onDock(msg);
        return true;
    }

    function watchDisplays() {
        if (!screen || typeof screen.on !== 'function' || displayListener) return;
        displayListener = () => refit();
        for (const ev of ['display-removed', 'display-added', 'display-metrics-changed']) screen.on(ev, displayListener);
    }

    function unwatchDisplays() {
        if (!displayListener || !screen || typeof screen.removeListener !== 'function') { displayListener = null; return; }
        for (const ev of ['display-removed', 'display-added', 'display-metrics-changed']) screen.removeListener(ev, displayListener);
        displayListener = null;
    }

    function open() {
        if (alive()) return win;
        let pos = loadPosition(dir, screen);
        edge = EDGES.has(pos.edge) ? pos.edge : null;
        // Recordada com a pestanya però amb l'opció apagada: s'obre com a penell al costat.
        if (edge && !dockOn) {
            const c = panelCentre(pos, edge);
            const area = workAreaFor(screen, pos.x, pos.y, { w: EDGE_W, h: EDGE_H });
            pos = magnet(clampToArea({ x: c.x - SIZE / 2, y: c.y - SIZE / 2 }, SIZE, area), SIZE, area);
            edge = null;
        }
        collapsed = !edge && pos.collapsed === true;
        const size = dims();
        const w = new BrowserWindow({
            width: size.w,
            height: size.h,
            x: pos.x,
            y: pos.y,
            frame: false,
            transparent: true,
            backgroundColor: '#00000000',
            hasShadow: false,
            alwaysOnTop: true,
            skipTaskbar: true,
            resizable: false,
            maximizable: false,
            minimizable: false,
            fullscreenable: false,
            show: false,
            title: 'Gregal',
            webPreferences: {
                preload: preloadPath,
                contextIsolation: true,
                nodeIntegration: false,
                sandbox: true,
                webviewTag: false,
                spellcheck: false,
            },
        });
        win = w;
        // Res de navegar ni obrir finestres: és contingut local i prou.
        w.webContents.setWindowOpenHandler(() => ({ action: 'deny' }));
        w.webContents.on('will-navigate', event => event.preventDefault());
        w.webContents.on('did-finish-load', push);
        w.on('move', remember);
        w.once('ready-to-show', () => { if (!w.isDestroyed()) w.showInactive(); });
        w.once('closed', () => {
            clearTimeout(saveTimer);
            if (win === w) { win = null; drag = null; unwatchDisplays(); }
        });
        watchDisplays();
        w.loadFile(htmlPath);
        return w;
    }

    function close() {
        const w = win;
        clearTimeout(saveTimer);
        if (w && !w.isDestroyed()) persistNow();
        win = null;
        drag = null;
        unwatchDisplays();
        if (w && !w.isDestroyed()) w.close();
    }

    const api = {
        setEnabled(on) { if (on) open(); else close(); },
        // Estat que arriba de la pàgina de confiança: només els cinc ànims i
        // una etiqueta curta (ja traduïda) per al títol accessible.
        setState(mood, label) {
            if (typeof mood !== 'string' || !MOODS.has(mood)) return false;
            state = { mood, label: typeof label === 'string' ? label.slice(0, 200) : '' };
            push();
            return true;
        },
        // Els missatges de la mascota només s'accepten de la seva pròpia
        // finestra, del marc principal i amb mascot.html carregat.
        isSender(event) {
            if (!alive() || !event) return false;
            const frame = event.senderFrame;
            return event.sender === win.webContents && frame === win.webContents.mainFrame && !!frame && typeof frame.url === 'string' && frame.url.split(/[?#]/)[0] === htmlURL;
        },
        activate() { if (typeof onActivate === 'function') onActivate(); },
        // El vent de la pestanya (de la pàgina de confiança). Es guarda encara
        // que sigui en mode penell: en enganxar-lo a la vora ja el té. null
        // vol dir que la pàgina no té vents (Gregal Codi): sense vent no hi
        // ha pestanya, i si n'hi havia torna a ser penell.
        // L'opció de la pestanya, de Preferències: té efecte de seguida; apagada,
        // la pestanya que hi hagués torna a ser penell.
        setDock(on) {
            if (typeof on !== 'boolean') return false;
            dockOn = on;
            if (!on && edge) undock();
            return true;
        },
        isDock: () => dockOn,
        setWind(info) {
            if (info === null) {
                wind = null;
                if (!undock()) push();
                return true;
            }
            const next = cleanWind(info);
            if (!next) return false;
            wind = next;
            push();
            return true;
        },
        wind: () => (wind ? { ...wind, choices: wind.choices.map(c => ({ ...c })) } : null),
        // Clic a la cara i al «+» de la pestanya: a la pàgina principal.
        openWind() { return !!edge && !!wind && dock({ action: 'open', id: wind.id }); },
        newChat() { return !!edge && !!wind && dock({ action: 'new', id: wind.id }); },
        dockMenu,
        menuChoice,
        showMenu() {
            if (!alive() || !edge || !Menu || typeof Menu.buildFromTemplate !== 'function') return false;
            const template = dockMenu().map(item => (item.id === '-' ? { type: 'separator' }
                : { label: item.label, type: item.checked === undefined ? 'normal' : 'checkbox', checked: !!item.checked, click: () => menuChoice(item.id) }));
            Menu.buildFromTemplate(template).popup({ window: win });
            return true;
        },
        undock,
        // Arrossegament manual: 'start' fixa l'origen, 'move' hi suma el
        // desplaçament del punter (validat i limitat a la pantalla) i 'end'
        // l'enganxa a la vora si hi és a prop i desa la posició. Deixat a
        // tocar d'una vora lateral (no en un racó), es fa pestanya; la
        // pestanya es mou per la vora i, estirada cap endins, torna a penell.
        drag(phase, dx, dy) {
            if (!alive()) return false;
            if (phase === 'start') { drag = { ...position(), edge }; return true; }
            if (phase !== 'move' && phase !== 'end') return false;
            if (!drag) return false;
            if (!validDelta(dx, dy)) { if (phase === 'end') drag = null; return false; }
            const end = phase === 'end';
            if (drag.edge) {
                const area = workAreaFor(screen, drag.x, drag.y, { w: EDGE_W, h: EDGE_H });
                const cy = drag.y + EDGE_H / 2 + dy;
                const inward = drag.edge === 'left' ? dx : -dx;
                const was = edge;
                if (inward < UNDOCK) {
                    if (!edge) collapsed = false;
                    edge = drag.edge;
                    moveTo(dockAt(edge, cy, area), dims());
                } else {
                    const centre = { x: drag.x + EDGE_W / 2 + dx, y: cy };
                    edge = null;
                    if (end) toPanel(centre, area);
                    else moveTo(clampToArea({ x: centre.x - SIZE / 2, y: centre.y - SIZE / 2 }, SIZE, area), SIZE);
                }
                if (end) { drag = null; persistNow(); }
                if (edge !== was) push();
                return true;
            }
            const size = sizeFor(collapsed);
            let target = { x: drag.x + dx, y: drag.y + dy };
            const area = workAreaFor(screen, target.x, target.y, size);
            target = clampToArea(target, size, area);
            if (end) {
                drag = null;
                const side = wind && dockOn ? edgeOf(target, size, area) : null;
                if (side) {
                    toEdge(side, target.y + size / 2, area);
                    persistNow();
                    push();
                    return true;
                }
                target = magnet(target, size, area);
            }
            moveTo(target, size);
            if (end) persistNow();
            return true;
        },
        setCollapsed(on) {
            if (typeof on !== 'boolean' || !alive()) return false;
            // La pestanya no es plega: primer torna a penell.
            if (edge) return false;
            if (on === collapsed) { push(); return true; }
            const from = sizeFor(collapsed), to = sizeFor(on);
            const pos = position();
            const next = resizeAnchored(pos, from, to, workAreaFor(screen, pos.x, pos.y, from));
            collapsed = on;
            drag = null;
            place(next, to);
            persistNow();
            push();
            return true;
        },
        snap() {
            if (!alive() || edge) return false;
            const size = sizeFor(collapsed);
            const pos = position();
            const area = workAreaFor(screen, pos.x, pos.y, size);
            if (!area) return false;
            const p = nextCorner(pos, size, area);
            moveTo(p, size);
            persistNow();
            return true;
        },
        // Amagar des de la mateixa finestra: qui la crea apaga la
        // preferència (onHide) i la tanca.
        hide() {
            if (!alive()) return false;
            if (typeof onHide === 'function') onHide();
            close();
            return true;
        },
        isOpen: alive,
        isCollapsed: () => collapsed,
        edge: () => edge,
        state: () => ({ ...state }),
        refit,
        close,
    };
    return api;
}

module.exports = {
    createMascotWindow, loadPosition, savePosition, positionPath, clampToArea, magnet, nextCorner, resizeAnchored, workAreaFor, validDelta,
    edgeOf, dockAt, cleanWind,
    PREF_KEY, DOCK_PREF_KEY, MOODS, SIZE, COLLAPSED_SIZE, EDGE_W, EDGE_H, UNDOCK, MAGNET, MARGIN, STRINGS,
};
