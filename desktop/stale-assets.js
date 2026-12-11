'use strict';
// Un 404 d'un fitxer de la web (/app/…) que un intermediari ha deixat guardat (Cloudflare hi posa
// max-age=14400) deixa l'app trencada hores després d'haver arreglat el servidor: Ctrl+R torna a fer
// servir la còpia. Un cop per arrencada, l'app buida la memòria cau i recarrega sense fer-la servir.

function isStaleAsset(url, status, base) {
    if (status !== 404) return false;
    try {
        const u = new URL(url), b = new URL(base);
        return u.origin === b.origin && u.pathname.startsWith('/app/');
    } catch {
        return false;
    }
}

async function hardReload(win) {
    if (!win || win.isDestroyed()) return;
    await win.webContents.session.clearCache();
    if (!win.isDestroyed()) win.webContents.reloadIgnoringCache();
}

function watch(win, base) {
    let done = false;
    win.webContents.session.webRequest.onCompleted({ urls: ['*://*/app/*'] }, (d) => {
        if (done || win.isDestroyed() || !isStaleAsset(d.url, d.statusCode, base())) return;
        done = true;
        hardReload(win).catch(() => {});
    });
}

module.exports = { isStaleAsset, hardReload, watch };
