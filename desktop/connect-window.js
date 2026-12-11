'use strict';
// La finestra «Connexió» (connect.html): triar entre Aquest ordinador i un
// servidor, provar l'adreça, entrar i canviar sense reiniciar. Tota la feina
// amb el servidor i el token es fa aquí (procés principal); la finestra
// només rep el que ha de pintar (connection.js view()).
const path = require('node:path');
const { normalizeServer, resolveServer } = require('./connection');
const api = require('./connection-api');

function createConnectWindow({ BrowserWindow, ipcMain, getMainWin, store, fetchImpl, pageOptions, theme, envLocked, switchTo, dir }) {
    let win = null;
    const fromMe = event => !!win && !win.isDestroyed() && event.sender === win.webContents && event.senderFrame === win.webContents.mainFrame;
    const str = (v, max) => typeof v === 'string' && v.length <= max ? v : '';

    function centredOn(parent, w, h) {
        const b = parent && !parent.isDestroyed() && parent.getBounds ? parent.getBounds() : null;
        if (!b) return { center: true };
        return { x: Math.round(b.x + (b.width - w) / 2), y: Math.round(b.y + Math.max(0, (b.height - h) / 2)) };
    }

    function open() {
        if (win && !win.isDestroyed()) { win.show(); win.focus(); return win; }
        const parent = getMainWin();
        const t = theme();
        const W = 560, H = 680;
        win = new BrowserWindow({
            parent: parent && !parent.isDestroyed() ? parent : undefined,
            modal: false,
            width: W, height: H, minWidth: 420, minHeight: 520,
            // Al mig de la finestra de Gregal (amb una finestra pare, Electron la
            // deixava a la cantonada); sense, al mig de la pantalla.
            ...centredOn(parent, W, H),
            show: false, resizable: true, minimizable: false, maximizable: false, fullscreenable: false,
            backgroundColor: t.bg, title: 'Gregal', autoHideMenuBar: true,
            // Sense la barra superposada: a Windows no hi sortia la × de tancar.
            // La pàgina en porta una de pròpia (connect.html, #closeWin).
            titleBarStyle: 'hidden',
            webPreferences: { preload: path.join(dir, 'connect-preload.js'), contextIsolation: true, nodeIntegration: false, sandbox: true },
        });
        win.removeMenu?.();
        win.webContents.setWindowOpenHandler(() => ({ action: 'deny' }));
        win.webContents.on('will-navigate', e => e.preventDefault());
        win.once('ready-to-show', () => win && !win.isDestroyed() && win.show());
        win.once('closed', () => { win = null; });
        win.loadFile(path.join(dir, 'connect.html'), pageOptions()).catch(() => {});
        return win;
    }

    // Canvia la connexió de l'app i tanca la finestra si ha anat bé.
    async function use(target) {
        const ok = await switchTo(target);
        if (ok && win && !win.isDestroyed()) setTimeout(() => win && !win.isDestroyed() && win.close(), 350);
        return ok;
    }

    ipcMain.handle('gregal:conn-view', event => fromMe(event) ? { ...store.view(), envLocked } : null);
    ipcMain.handle('gregal:conn-probe', async (event, input) => {
        if (!fromMe(event)) return null;
        // Una adreça o un compte («carla@gregal.example.org»): del compte en surt el servidor.
        const n = resolveServer(str(input, 300));
        if (n.error) return { error: n.error };
        return { url: n.url, insecure: n.insecure, ...(n.user ? { user: n.user } : {}), ...(await api.probe(fetchImpl, n.url)) };
    });
    ipcMain.handle('gregal:conn-signin', async (event, req) => {
        if (!fromMe(event) || !req || typeof req !== 'object' || envLocked) return { ok: false, error: 'invalid' };
        const n = resolveServer(str(req.server, 300));
        if (n.error) return { ok: false, error: n.error };
        let r;
        // Amb un compte a l'adreça, l'usuari és el del compte: només cal la contrasenya.
        if (req.method === 'login') r = await api.login(fetchImpl, n.url, (n.user || str(req.user, 80)).trim(), str(req.password, 512));
        else if (req.method === 'invite') r = await api.register(fetchImpl, n.url, str(req.code, 128).trim(), str(req.name, 80).trim(), str(req.password, 512));
        else if (req.method === 'key') r = await api.withKey(fetchImpl, n.url, str(req.key, 512).trim());
        else return { ok: false, error: 'invalid' };
        if (!r.ok) return { ok: false, error: r.error };
        try { store.remember(n.url, r); } catch { return { ok: false, error: 'no-secure-storage' }; }
        store.useServer(n.url);
        const ok = await use({ url: n.url, token: r.token });
        return ok ? { ok: true } : { ok: false, error: 'unreachable' };
    });
    ipcMain.handle('gregal:conn-use', async (event, url) => {
        if (!fromMe(event) || envLocked) return { ok: false, error: 'invalid' };
        const n = normalizeServer(str(url, 300));
        const token = n.url ? store.token(n.url) : '';
        if (!token) return { ok: false, error: 'signed-out' };
        const v = await api.verify(fetchImpl, n.url, token);
        if (!v.ok) {
            // Un token caducat o revocat: cal tornar a entrar.
            if (v.error === 'bad-key') { store.signOut(n.url); return { ok: false, error: 'expired' }; }
            return { ok: false, error: v.error };
        }
        store.useServer(n.url);
        return (await use({ url: n.url, token })) ? { ok: true } : { ok: false, error: 'unreachable' };
    });
    ipcMain.handle('gregal:conn-local', async event => {
        if (!fromMe(event) || envLocked) return { ok: false };
        store.useLocal();
        return { ok: await use({ local: true }) };
    });
    ipcMain.handle('gregal:conn-forget', async (event, url) => {
        if (!fromMe(event)) return null;
        const n = normalizeServer(str(url, 300));
        const wasCurrent = !!n.url && store.view().current === n.url;
        if (n.url) store.forget(n.url);
        // Oblidar el servidor on ets: l'app torna a Aquest ordinador.
        if (wasCurrent && !envLocked) await switchTo({ local: true });
        return { ...store.view(), envLocked };
    });
    ipcMain.on('gregal:conn-close', event => { if (fromMe(event)) win.close(); });

    return { open, isOpen: () => !!win && !win.isDestroyed() };
}

module.exports = { createConnectWindow };
