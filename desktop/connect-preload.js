'use strict';
// Pont de la finestra «Connexió» (connect.html). Només el que la finestra
// necessita: cap token hi arriba, i la contrasenya va directa al procés
// principal, que la passa al servidor i l'oblida.
const { contextBridge, ipcRenderer } = require('electron');

contextBridge.exposeInMainWorld('gregalConnect', {
    view: () => ipcRenderer.invoke('gregal:conn-view'),
    probe: input => ipcRenderer.invoke('gregal:conn-probe', String(input || '').slice(0, 300)),
    signIn: req => ipcRenderer.invoke('gregal:conn-signin', {
        server: String(req?.server || '').slice(0, 300),
        method: String(req?.method || ''),
        user: String(req?.user || '').slice(0, 80),
        password: String(req?.password || '').slice(0, 512),
        code: String(req?.code || '').slice(0, 128),
        name: String(req?.name || '').slice(0, 80),
        key: String(req?.key || '').slice(0, 512),
    }),
    use: url => ipcRenderer.invoke('gregal:conn-use', String(url || '').slice(0, 300)),
    useLocal: () => ipcRenderer.invoke('gregal:conn-local'),
    forget: url => ipcRenderer.invoke('gregal:conn-forget', String(url || '').slice(0, 300)),
    close: () => ipcRenderer.send('gregal:conn-close'),
});
