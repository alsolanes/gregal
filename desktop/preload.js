// Pont segur entre la finestra i Electron. La pàgina es carrega des de
// 127.0.0.1 i no ha de tenir mai accés directe a node: tot passa per aquí,
// amb contextIsolation activat i una superfície mínima.
const { contextBridge, ipcRenderer } = require("electron");
const preferences = ipcRenderer.sendSync('gregal:preferences');
const connection = ipcRenderer.sendSync('gregal:connection');

contextBridge.exposeInMainWorld("gregalDesktop", {
    preferences: preferences.values,
    preferenceKeys: preferences.keys,
    apiToken: connection.token,
    // «gregal» (Codi i Vents) o «jocs»: cada instal·lador només porta els seus productes.
    edition: connection.edition || 'gregal',
    // On és connectada l'app: { mode: 'local' | 'server', label, user, locked }.
    connection: connection.connection ? {
        mode: connection.connection.mode === 'server' ? 'server' : 'local',
        label: String(connection.connection.label || '').slice(0, 200),
        user: String(connection.connection.user || '').slice(0, 80),
        locked: !!connection.connection.locked,
        // Servidors on ja has entrat (sense token), per canviar-hi d'un toc.
        servers: Array.isArray(connection.connection.servers) ? connection.connection.servers.slice(0, 8).map(s => ({
            url: String(s.url || '').slice(0, 300), label: String(s.label || '').slice(0, 200), user: String(s.user || '').slice(0, 80),
        })) : [],
    } : null,
    // Canvia d'un toc a 'local' (Aquest ordinador) o a l'adreça d'un servidor desat.
    switchConnection: target => ipcRenderer.invoke('gregal:switch-connection', target === 'local' ? 'local' : String(target || '').slice(0, 300)),
    // Obre la finestra «Connexió» (Aquest ordinador o un servidor).
    openConnection: pane => ipcRenderer.send('gregal:open-connection', pane === 'server' ? 'server' : ''),
    savePreference: (key, value) => ipcRenderer.send('gregal:preference-save', key, value),
    // La versió d'Electron queda exposada només mitjançant IPC de confiança.
    getUpdateStatus: () => ipcRenderer.invoke('gregal:update-status'),
    checkForUpdates: () => ipcRenderer.invoke('gregal:update-check'),
    downloadUpdate: () => ipcRenderer.invoke('gregal:update-download'),
    installUpdate: () => ipcRenderer.invoke('gregal:update-install'),
    openUpdatePage: () => ipcRenderer.invoke('gregal:update-page'),
    // La finestra no té barra de títol del sistema: la capçalera de la
    // pàgina fa de barra (arrossegable) i deixa lloc als botons natius.
    frameless: true,
    platform: process.platform,
    // Diàleg natiu per triar el projecte de la sessió.
    chooseFolder: () => ipcRenderer.invoke("gregal:choose-folder"),
    saveDocCopy: query => ipcRenderer.invoke('gregal:save-doc-copy', query),
    saveDocPDF: name => ipcRenderer.invoke('gregal:save-doc-pdf', String(name || '').slice(0,4096)),
    setupChromeExtension: () => ipcRenderer.invoke('gregal:chrome-extension'),
    // Complement de Word: 'install', 'remove' o 'status'.
    wordAddin: action => ipcRenderer.invoke('gregal:word-addin', action),
    persistentRunning: running => ipcRenderer.send('gregal:persistent-running', running === true),
    // Notificació nativa quan la finestra no té focus.
    // open: què ha d'obrir si la persona la toca ("session:<id>", "novetat:<id>").
    notify: (title, body, open) => ipcRenderer.invoke("gregal:notify", { title, body, open: typeof open === 'string' ? open.slice(0, 210) : '' }),
    // La persona ha tocat un avís: la pàgina obre el que deia `open`.
    onNotificationOpen: cb => {
        const listener = (_e, open) => cb(String(open || '').slice(0, 210));
        ipcRenderer.on('gregal:notification-open', listener);
        return () => ipcRenderer.removeListener('gregal:notification-open', listener);
    },
    // Reintent d'arrencada del backend des de la pantalla d'error
    retryBackend: () => ipcRenderer.invoke("gregal:retry-backend"),
    // Per què no ha arrencat (codi de sortida, port, últimes línies del log)
    // i ensenyar el fitxer de log: només per a la pantalla d'error.
    startupError: () => ipcRenderer.invoke("gregal:startup-error"),
    openBackendLog: () => ipcRenderer.invoke("gregal:open-backend-log"),
    // Els botons de finestra els pinta el sistema i no saben res del CSS:
    // amb el color escrit a mà, en tema clar sortia un requadre fosc a
    // dalt a la dreta. La pàgina li passa els colors del tema actiu.
    setTitleBar: (color, symbolColor) => ipcRenderer.invoke("gregal:titlebar", { color, symbolColor }),
    // Estat de l'actualització automàtica (si n'hi ha).
    // Amb removeListener: cada reload acumulava handlers i un Ctrl+T obria
    // dues sessions. Ara es desregistra l'anterior abans de posar-ne un de nou.
    onUpdate: cb => {
        const listener = (_e, data) => cb(data);
        ipcRenderer.on('gregal:update', listener);
        return () => ipcRenderer.removeListener('gregal:update', listener);
    },
    // Navegador de l'agent (browser-bridge.js): el procés principal demana
    // mostrar el panell ('show') i diu qui mana ('active'/'released'); la
    // pàgina torna l'id del webview quan és a punt.
    onAgentBrowser: cb => {
        const listener = (_e, state) => cb(state && typeof state === 'object' ? state : String(state));
        ipcRenderer.on('gregal:agent-browser', listener);
        return () => ipcRenderer.removeListener('gregal:agent-browser', listener);
    },
    agentBrowserReady: (id, session = '') => ipcRenderer.send('gregal:agent-browser-ready', Number(id), String(session)),
    // Resposta de l'usuari al «passa-m'ho» de l'agent: true «Fet», false «Cancel·la».
    agentBrowserHandoff: (id, done) => ipcRenderer.send('gregal:agent-browser-handoff', String(id).slice(0, 32), done === true),
    // Mascota flotant (mascot-window.js): la pàgina n'envia l'ànim i una
    // etiqueta traduïda; el procés principal valida i la reenvia.
    mascotWindow: true,
    mascotState: (mood, label) => ipcRenderer.send('gregal:mascot-state', String(mood), String(label || '').slice(0, 200)),
    // La pestanya de la vora (mode «vora» del penell): la pàgina li diu quin
    // vent hi va (amb la cara en PNG i les novetats) i rep els clics.
    mascotWind: info => ipcRenderer.send('gregal:mascot-wind', info && typeof info === 'object' ? {
        id: String(info.id || '').slice(0, 64),
        name: String(info.name || '').slice(0, 60),
        color: String(info.color || '').slice(0, 7),
        face: typeof info.face === 'string' && info.face.length <= 300000 ? info.face : '',
        news: Number.isInteger(info.news) ? info.news : 0,
        pinned: String(info.pinned || '').slice(0, 64),
        choices: Array.isArray(info.choices) ? info.choices.slice(0, 12).map(c => ({ id: String(c && c.id || '').slice(0, 64), name: String(c && c.name || '').slice(0, 60) })) : [],
    } : null),
    onDock: cb => {
        const listener = (_e, msg) => {
            if (!msg || typeof msg !== 'object' || !['open', 'new', 'pin'].includes(msg.action)) return;
            cb({ action: msg.action, id: String(msg.id || '').slice(0, 64) });
        };
        ipcRenderer.on('gregal:dock', listener);
        return () => ipcRenderer.removeListener('gregal:dock', listener);
    },
    // La mascota s'ha amagat des d'ella mateixa (o una altra preferència ha
    // canviat al procés principal): la pàgina actualitza el seu mirall.
    onPreferenceChanged: cb => {
        const listener = (_e, key, value) => cb(String(key), value == null ? null : String(value));
        ipcRenderer.on('gregal:preference-changed', listener);
        return () => ipcRenderer.removeListener('gregal:preference-changed', listener);
    },
    // Obre un document viu en una finestra pròpia (doc-window.js), una per document.
    openDocWindow: (id, session, scope) => ipcRenderer.invoke('gregal:open-doc', String(id).slice(0, 64), String(session || 'default').slice(0, 64), scope === 'mine' ? 'mine' : ''),
    // Obre la carpeta del projecte de la sessió a l'explorador del sistema.
    // Només s'envia l'id de sessió: la ruta la resol el procés principal.
    openWorkspaceFolder: session => ipcRenderer.invoke('gregal:open-workspace', String(session || 'default').slice(0, 64)),
    // Dreceres del menú que la pàgina ha d'atendre.
    onCommand: cb => { ipcRenderer.removeAllListeners("gregal:command"); ipcRenderer.on("gregal:command", (_e, name) => cb(name)); },
});
