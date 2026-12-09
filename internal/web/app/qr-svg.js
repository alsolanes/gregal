// qrSvg dibuixa el QR que dona el servidor (files de «0» i «1», sense marge)
// amb quatre mòduls de marge blanc; null si no n'hi ha.
export function qrSvg(rows) {
  if (!Array.isArray(rows) || !rows.length || !rows.every(r => typeof r === 'string' && r.length === rows.length && /^[01]+$/.test(r))) return null;
  const n = rows.length, m = 4, size = n + 2 * m;
  let d = '';
  rows.forEach((row, y) => { for (let x = 0; x < n; x++) if (row[x] === '1') d += `M${x + m} ${y + m}h1v1h-1z`; });
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('viewBox', `0 0 ${size} ${size}`);
  svg.setAttribute('class', 'pf-qr');
  svg.setAttribute('role', 'img');
  svg.setAttribute('shape-rendering', 'crispEdges');
  const bg = document.createElementNS(ns, 'rect');
  bg.setAttribute('width', size); bg.setAttribute('height', size); bg.setAttribute('fill', '#fff');
  const path = document.createElementNS(ns, 'path');
  path.setAttribute('d', d); path.setAttribute('fill', '#000');
  svg.append(bg, path);
  return svg;
}
