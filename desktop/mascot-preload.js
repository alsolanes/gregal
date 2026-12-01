// Pont mínim de la mascota flotant (mascot.html): rep l'estat que li passa
// el procés principal, pot demanar tornar a la finestra principal i
// moure's, plegar-se, enganxar-se a un racó o amagar-se. Res més: sense
// node, amb contextIsolation i sandbox. El procés principal torna a validar
// cada missatge (mascot-window.js).
const { contextBridge, ipcRenderer } = require('electron');

const text = v => String(v == null ? '' : v).slice(0, 200);
// El vent de la pestanya (ja validat al procés principal): només el que
// es pinta.
const FACE = /^data:image\/png;base64,[A-Za-z0-9+/]+={0,2}$/;
const wind = w => (w && typeof w === 'object' && typeof w.id === 'string' ? {
    id: text(w.id),
    name: text(w.name || w.id),
    color: typeof w.color === 'string' && /^#[0-9A-Fa-f]{6}$/.test(w.color) ? w.color : '',
    face: typeof w.face === 'string' && w.face.length <= 300000 && FACE.test(w.face) ? w.face : '',
    news: Number.isInteger(w.news) && w.news > 0 ? Math.min(w.news, 999) : 0,
} : null);

contextBridge.exposeInMainWorld('gregalMascot', {
    onState: cb => {
        const listener = (_e, data) => {
            const s = data && typeof data.strings === 'object' && data.strings ? data.strings : {};
            cb({
                mood: String(data && data.mood || 'idle'),
                label: String(data && data.label || ''),
                collapsed: !!(data && data.collapsed === true),
                edge: data && (data.edge === 'left' || data.edge === 'right') ? data.edge : '',
                wind: wind(data && data.wind),
                strings: {
                    collapse: text(s.collapse), expand: text(s.expand), snap: text(s.snap), hide: text(s.hide), drag: text(s.drag),
                    open: text(s.open), news: text(s.news), newsOne: text(s.newsOne), newChat: text(s.newChat),
                },
            });
        };
        ipcRenderer.on('gregal:mascot-state', listener);
        return () => ipcRenderer.removeListener('gregal:mascot-state', listener);
    },
    activate: () => ipcRenderer.send('gregal:mascot-activate'),
    // phase: 'start' | 'move' | 'end'; dx/dy: desplaçament del punter des
    // de l'inici, en píxels de pantalla.
    drag: (phase, dx, dy) => ipcRenderer.send('gregal:mascot-drag', String(phase), Math.round(Number(dx) || 0), Math.round(Number(dy) || 0)),
    setCollapsed: on => ipcRenderer.send('gregal:mascot-collapse', on === true),
    snap: () => ipcRenderer.send('gregal:mascot-snap'),
    hide: () => ipcRenderer.send('gregal:mascot-hide'),
    // La pestanya de la vora: obrir el vent, conversa nova i el menú del clic dret.
    openWind: () => ipcRenderer.send('gregal:mascot-open-wind'),
    newChat: () => ipcRenderer.send('gregal:mascot-new-chat'),
    menu: () => ipcRenderer.send('gregal:mascot-menu'),
});
