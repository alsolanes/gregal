// Un error del torn, llegible: un títol curt i el text sencer plegat a
// «Detalls». El servidor envia la cadena tal com la va rebre («⚠️ agent:
// error: provider http://…: HTTP 401: {"error":{"message":"…"}}»): el títol
// en treu els prefixos, l'adreça i el JSON, i es queda amb el codi i el
// missatge. T tradueix una clau d'i18n. Pura: també la carreguen els tests.
(function (root) {
  const esc = s => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

  function errorParts(raw, T) {
    const text = String(raw || '').trim();
    let net = text.replace(/^[\s⚠️!]+/u, '').replace(/^(agent|error|agent · error)\s*:\s*/i, '').replace(/^error\s*:\s*/i, '');
    const http = /HTTP (\d{3})\s*:?\s*([\s\S]*)$/.exec(net);
    let title = '';
    if (http) {
      let msg = http[2].trim();
      try {
        const j = JSON.parse(msg);
        msg = (j && (j.error && (j.error.message || j.error)) || j.message || j.detail) || '';
      } catch (e) {
        const m = /"message"\s*:\s*"([^"]+)"/.exec(msg);
        msg = m ? m[1] : msg.length > 160 ? '' : msg;
      }
      title = T('err.http').replace('{code}', http[1]) + (typeof msg === 'string' && msg ? ': ' + msg : '');
    } else {
      // Sense codi: la primera línia, sense l'adreça del proveïdor.
      title = net.split('\n')[0].replace(/provider \S+:\s*/i, '');
    }
    if (title.length > 220) title = title.slice(0, 217) + '…';
    return { title: title || T('err.generic'), detail: text && text !== title ? text : '' };
  }

  function errorHTML(raw, T) {
    const p = errorParts(raw, T);
    const ico = '<svg class="err-ico" viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">' +
      '<circle cx="8" cy="8" r="6.5"/><path d="M8 4.8v3.8M8 11v.2" stroke-linecap="round"/></svg>';
    const detail = p.detail ? '<details class="err-detail"><summary>' + esc(T('err.details')) + '</summary><pre>' + esc(p.detail) + '</pre></details>' : '';
    return ico + '<div class="err-text"><span class="err-title">' + esc(p.title) + '</span>' + detail + '</div>';
  }

  const api = { errorParts, errorHTML };
  if (typeof module !== 'undefined' && module.exports) module.exports = api;
  else root.gregalErrorCard = api;
})(typeof window !== 'undefined' ? window : globalThis);
