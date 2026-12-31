package tools

// Accions de l'eina browser i el lot (batch). Cada acció que toca la pàgina
// torna què ha fet i, al final, què ha canviat (AXChanges): el model no
// necessita una lectura sencera després de cada clic. En un lot, el diff es
// fa un sol cop al final.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// jsInstrument s'injecta a cada document (i al que ja hi ha): guarda la
// consola, els errors, les peticions fetch/XHR i els diàlegs. Els diàlegs
// (alert/confirm/prompt) bloquegen el JavaScript i, amb ell, el CDP: es
// responen sols (confirm = cancel·lar) i l'agent ho veu i pot repetir amb
// dialog accept:true.
const jsInstrument = `(() => {
  if (window.__gregal) return;
  const g = window.__gregal = {log: [], net: [], dialogs: [], answer: null, seenLog: 0, seenDlg: 0};
  const push = (a, x) => { a.push(x); if (a.length > 300) a.shift(); };
  const str = v => { try { return typeof v === 'string' ? v : JSON.stringify(v); } catch (e) { return String(v); } };
  for (const lv of ['log', 'info', 'warn', 'error', 'debug']) {
    const o = console[lv];
    console[lv] = function (...a) { try { push(g.log, {lv, m: a.map(str).join(' ').slice(0, 500)}); } catch (e) {} return o.apply(this, a); };
  }
  addEventListener('error', e => push(g.log, {lv: 'error', m: String(e.message || e) + (e.filename ? ' @ ' + e.filename + ':' + e.lineno : '')}));
  addEventListener('unhandledrejection', e => push(g.log, {lv: 'error', m: 'unhandled rejection: ' + str(e.reason && e.reason.message || e.reason)}));
  const of = window.fetch;
  if (of) window.fetch = function (i, o) {
    const t0 = Date.now(), u = String(i && i.url || i), m = (o && o.method) || (i && i.method) || 'GET';
    return of.apply(this, arguments).then(r => { push(g.net, {m, u, s: r.status, ms: Date.now() - t0}); return r; },
      e => { push(g.net, {m, u, s: 0, err: String(e), ms: Date.now() - t0}); throw e; });
  };
  const X = XMLHttpRequest.prototype, oo = X.open, os = X.send;
  X.open = function (m, u) { this.__g = {m, u: String(u)}; return oo.apply(this, arguments); };
  X.send = function () { const t0 = Date.now(), me = this; this.addEventListener('loadend', () => { if (me.__g) push(g.net, {m: me.__g.m, u: me.__g.u, s: me.status, ms: Date.now() - t0}); }); return os.apply(this, arguments); };
  const ans = (kind, msg, def) => { const a = g.answer; g.answer = null; const v = a !== null ? a : def; push(g.dialogs, {kind, msg: String(msg).slice(0, 300), v: str(v)}); return v; };
  window.alert = function (m) { ans('alert', m, undefined); };
  window.confirm = function (m) { return !!ans('confirm', m, false); };
  window.prompt = function (m, d) { const r = ans('prompt', m, null); return r === true ? (d == null ? '' : d) : r; };
})()`

// jsStayInside: al navegador propi de l'agent, un enllaç o un formulari que
// obriria una altra app de l'ordinador (mailto:, tel:…) no l'obre: queda
// apuntat com un diàleg i l'agent sap què hauria passat.
const jsStayInside = `(() => {
  const g = window.__gregal;
  if (!g || g.inside) return;
  g.inside = true;
  const leaves = u => { try { u = new URL(u, document.baseURI); } catch (e) { return false; }
    if (/^(https?|file|blob|data|about|javascript|chrome|chrome-error|devtools):$/.test(u.protocol)) return false;
    g.dialogs.push({kind: 'app', msg: u.href.slice(0, 300), v: ''}); return true; };
  addEventListener('click', e => { const a = e.target.closest && e.target.closest('a[href]'); if (a && !e.defaultPrevented && leaves(a.href)) e.preventDefault(); });
  if (window.navigation) navigation.addEventListener('navigate', e => { if (e.cancelable && leaves(e.destination.url)) e.preventDefault(); });
  const open = window.open;
  window.open = function (u) { return u && leaves(u) ? null : open.apply(this, arguments); };
})()`

// instrument posa jsInstrument a la pàgina actual i a les que vindran.
func (b *Browser) instrument() {
	js := jsInstrument
	if b.oc != nil {
		js += ";\n" + jsStayInside
	}
	_, _ = b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": js})
	_, _ = b.eval(js)
}

// pageNews és el que la pàgina ha dit des de l'última acció: diàlegs i
// errors de consola nous. Curt: va enganxat a cada acció.
func (b *Browser) pageNews() string {
	v, err := b.evalString(`(() => { const g = window.__gregal; if (!g) return '';
	  const d = g.dialogs.slice(g.seenDlg); g.seenDlg = g.dialogs.length;
	  const e = g.log.filter(x => x.lv === 'error').slice(-50); const fresh = g.log.length - g.seenLog; g.seenLog = g.log.length;
	  const errs = fresh > 0 ? g.log.slice(-fresh).filter(x => x.lv === 'error') : [];
	  return JSON.stringify({d, errs: errs.slice(-3).map(x => x.m), n: errs.length}); })()`)
	if err != nil || v == "" {
		return ""
	}
	var news struct {
		D []struct {
			Kind string `json:"kind"`
			Msg  string `json:"msg"`
			V    string `json:"v"`
		} `json:"d"`
		Errs []string `json:"errs"`
		N    int      `json:"n"`
	}
	if json.Unmarshal([]byte(v), &news) != nil {
		return ""
	}
	var out []string
	for _, d := range news.D {
		if d.Kind == "app" {
			out = append(out, fmt.Sprintf("The page handed this to another app (mail, phone…): %q. For a visitor it opens there; here nothing was opened or sent.", d.Msg))
			continue
		}
		line := fmt.Sprintf("A %s dialog appeared: %q", d.Kind, d.Msg)
		if d.Kind == "confirm" && d.V == "false" {
			line += " → it was CANCELLED. If it must be accepted: first dialog accept:true, then repeat the action (one call: batch [{action:dialog, accept:true}, {action:click, target:…}])."
		} else if d.Kind == "confirm" && d.V == "true" {
			line += " → accepted (it confirms the action the user approved)."
		} else if d.Kind == "prompt" && d.V == "null" {
			line += " → it was dismissed. To answer it, call dialog text:\"…\" and repeat the action."
		}
		out = append(out, line)
	}
	if news.N > 0 {
		out = append(out, fmt.Sprintf("%d new console error(s): %s", news.N, strings.Join(news.Errs, " · ")))
	}
	return strings.Join(out, "\n")
}

// Console torna els últims missatges de consola.
func (b *Browser) Console(errorsOnly bool) (string, error) {
	v, err := b.evalString(`JSON.stringify((window.__gregal || {log: []}).log.slice(-60))`)
	if err != nil {
		return "", err
	}
	var logs []struct {
		Lv string `json:"lv"`
		M  string `json:"m"`
	}
	_ = json.Unmarshal([]byte(v), &logs)
	var out strings.Builder
	n := 0
	for _, l := range logs {
		if errorsOnly && l.Lv != "error" && l.Lv != "warn" {
			continue
		}
		fmt.Fprintf(&out, "[%s] %s\n", l.Lv, l.M)
		n++
	}
	if n == 0 {
		return "No console messages since Gregal attached to this page.", nil
	}
	return truncate(out.String(), MaxOutputChars), nil
}

// Network torna les peticions de la pàgina: fetch/XHR registrades i els
// recursos que han fallat (Resource Timing).
func (b *Browser) Network(failedOnly bool) (string, error) {
	v, err := b.evalString(`JSON.stringify({net: (window.__gregal || {net: []}).net.slice(-80),
	  res: performance.getEntriesByType('resource').filter(r => (r.responseStatus || 0) >= 400).slice(-30).map(r => ({u: r.name, s: r.responseStatus, t: r.initiatorType}))})`)
	if err != nil {
		return "", err
	}
	var n struct {
		Net []struct {
			M   string `json:"m"`
			U   string `json:"u"`
			S   int    `json:"s"`
			Ms  int    `json:"ms"`
			Err string `json:"err"`
		} `json:"net"`
		Res []struct {
			U string `json:"u"`
			S int    `json:"s"`
			T string `json:"t"`
		} `json:"res"`
	}
	_ = json.Unmarshal([]byte(v), &n)
	var out strings.Builder
	for _, r := range n.Net {
		if failedOnly && r.S > 0 && r.S < 400 {
			continue
		}
		st := strconv.Itoa(r.S)
		if r.S == 0 {
			st = "failed " + r.Err
		}
		fmt.Fprintf(&out, "%s %s → %s (%d ms)\n", r.M, truncateInline(r.U, 160), st, r.Ms)
	}
	for _, r := range n.Res {
		fmt.Fprintf(&out, "%s %s → %d\n", r.T, truncateInline(r.U, 160), r.S)
	}
	if out.Len() == 0 {
		return "No requests recorded (fetch/XHR since Gregal attached, failed resources).", nil
	}
	return truncate(out.String(), MaxOutputChars), nil
}

// Dialog prepara la resposta del proper diàleg (accept, o el text d'un prompt).
func (b *Browser) Dialog(accept bool, text string) (string, error) {
	val := "false"
	switch {
	case text != "":
		val = jsonStr(text)
	case accept:
		val = "true"
	}
	if _, err := b.eval(`(() => { if (window.__gregal) window.__gregal.answer = ` + val + `; return true; })()`); err != nil {
		return "", err
	}
	// Un diàleg natiu obert abans d'instrumentar bloqueja la pàgina: es respon.
	_, _ = b.call("Page.handleJavaScriptDialog", map[string]any{"accept": accept || text != "", "promptText": text})
	return "the next dialog will be answered: " + map[bool]string{true: "accept", false: "cancel"}[accept || text != ""] + ". Now repeat the action that opens it.", nil
}

// Wait espera que aparegui un text, que en desaparegui un altre, un selector
// o, sense res, que la pàgina deixi de canviar.
func (b *Browser) Wait(text, gone, selector string, secs float64) (string, error) {
	ms := int(secs * 1000)
	if ms <= 0 || ms > 30000 {
		ms = 10000
	}
	if text == "" && gone == "" && selector == "" {
		if secs > 0 {
			time.Sleep(time.Duration(ms) * time.Millisecond)
			return fmt.Sprintf("waited %.1f s", float64(ms)/1000), nil
		}
		v, err := b.evalString(fmt.Sprintf(`new Promise(res => { const t0 = Date.now(); let last = Date.now();
		  const mo = new MutationObserver(() => { last = Date.now(); }); mo.observe(document, {subtree: true, childList: true, attributes: true, characterData: true});
		  const f = () => { if (document.readyState === 'complete' && Date.now() - last > 500) { mo.disconnect(); return res('quiet:' + (Date.now() - t0)); }
		    if (Date.now() - t0 > %d) { mo.disconnect(); return res('timeout'); } setTimeout(f, 100); }; f(); })`, ms))
		if err != nil {
			return "", err
		}
		if v == "timeout" {
			return "the page kept changing; continuing anyway", nil
		}
		return "page settled after " + strings.TrimPrefix(v, "quiet:") + " ms", nil
	}
	v, err := b.evalString(fmt.Sprintf(`new Promise(res => { const T = %s, G = %s, S = %s, t0 = Date.now();
	  const f = () => { const body = document.body ? document.body.innerText : ''; let ok = true;
	    if (T && !body.includes(T)) ok = false; if (G && body.includes(G)) ok = false;
	    if (S) { try { if (!document.querySelector(S)) ok = false; } catch (e) { ok = false; } }
	    if (ok) return res('ok:' + (Date.now() - t0)); if (Date.now() - t0 > %d) return res('timeout'); setTimeout(f, 150); }; f(); })`,
		jsonStr(text), jsonStr(gone), jsonStr(selector), ms))
	if err != nil {
		return "", err
	}
	if v == "timeout" {
		return "", fmt.Errorf("browser: waited %d s and the condition did not happen", ms/1000)
	}
	return "condition met after " + strings.TrimPrefix(v, "ok:") + " ms", nil
}

// Scroll fa rodar la roda del ratolí a sobre d'un punt (o al centre).
func (b *Browser) Scroll(x, y float64, direction string, amount int) (string, error) {
	if amount <= 0 {
		amount = 3
	}
	if x == 0 && y == 0 {
		x, y = 400, 300
		if raw, err := b.call("Page.getLayoutMetrics", nil); err == nil {
			var m struct {
				V struct {
					W float64 `json:"clientWidth"`
					H float64 `json:"clientHeight"`
				} `json:"cssLayoutViewport"`
			}
			if json.Unmarshal(raw, &m) == nil && m.V.W > 0 {
				x, y = m.V.W/2, m.V.H/2
			}
		}
	}
	dx, dy := 0.0, 0.0
	step := float64(amount) * 120
	switch direction {
	case "up":
		dy = -step
	case "left":
		dx = -step
	case "right":
		dx = step
	default:
		direction = "down"
		dy = step
	}
	b.emitComputer(ComputerScroll, computerPoint{x: x, y: y, dir: direction})
	if _, err := b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseWheel", "x": x, "y": y, "deltaX": dx, "deltaY": dy}); err != nil {
		return "", err
	}
	time.Sleep(350 * time.Millisecond)
	return fmt.Sprintf("scrolled %s %d", direction, amount), nil
}

// ClickXY clica en coordenades d'una captura (per a llenços: Sheets, mapes,
// jocs). Les coordenades són píxels de la captura: es passen a CSS.
func (b *Browser) ClickXY(x, y float64, button string, count int) (string, error) {
	b.mu.Lock()
	scale := b.shotScale
	b.mu.Unlock()
	if scale <= 0 {
		scale = 1
	}
	if err := b.checkPersonalControl(fmt.Sprintf("document.elementFromPoint(%f,%f)", x/scale, y/scale)); err != nil {
		return "", err
	}
	b.emitComputer(ComputerClick, computerPoint{x: x / scale, y: y / scale})
	if err := b.mouse(x/scale, y/scale, button, count, 0); err != nil {
		return "", err
	}
	return fmt.Sprintf("clicked at (%.0f, %.0f)", x, y), nil
}

// Check the text as well as the box. A flex item can shrink while its
// unbreakable text runs off the phone, even when the page clips overflow.
const jsOverflow = `(() => {
  const w = document.documentElement.clientWidth, out = [];
  let panels = 0, hiddenControls = 0;
  for (const e of document.querySelectorAll('body *')) {
    const r = e.getBoundingClientRect();
    if (!r.width || !r.height) continue;
    if (e.clientHeight > 0 && e.scrollHeight > e.clientHeight + 1 &&
        r.bottom > 0 && r.top < innerHeight && /^(auto|scroll)$/.test(getComputedStyle(e).overflowY)) {
      panels++;
      for (const control of e.querySelectorAll('button,select,input,[role="button"]')) {
        const box = control.getBoundingClientRect();
        if (box.width && box.height && (box.top >= r.bottom || box.bottom <= r.top)) hiddenControls++;
      }
    }
    let right = r.right;
    if (right <= w + 1 && !e.childElementCount && e.scrollWidth > e.clientWidth + 1 &&
        e.textContent.trim() && getComputedStyle(e).overflowX === 'visible') {
      const range = document.createRange();
      range.selectNodeContents(e);
      right = Math.max(right, range.getBoundingClientRect().right);
    }
    if (right > w + 1) {
      const c = typeof e.className === 'string' && e.className.trim() ? '.' + e.className.trim().split(/\s+/).join('.') : '';
      out.push(e.tagName.toLowerCase() + (e.id ? '#' + e.id : '') + c + ' (' + Math.round(right) + 'px)');
      if (out.length >= 8) break;
    }
  }
  // Measure only. Do not copy words, labels, URLs or form values into
  // the report. A responsive rule hiding a BR can join two words.
  let joinedBreaks = 0, examined = 0;
  for (const br of document.querySelectorAll('h1 br,h2 br,h3 br,h4 br,h5 br,h6 br,label br,button br,p br,summary br')) {
    if (++examined > 256) break;
    const parent = br.parentElement;
    if (parent.isContentEditable || !parent.getClientRects().length || getComputedStyle(br).display !== 'none') continue;
    if (getComputedStyle(parent).visibility !== 'visible') continue;
    const left = br.previousSibling, right = br.nextSibling;
    if (left?.nodeType === 3 && right?.nodeType === 3 &&
        /\p{L}$/u.test(left.nodeValue) && /^\p{L}/u.test(right.nodeValue)) joinedBreaks++;
  }
  // Geometry only. These are the visible boxes of enabled native fields,
  // not the full touch area of their labels. Ignore inline toggles.
  const touch = {small:0, min:1000, detached:0};
  if (w<=700) {
    let count=0;
    for(const input of document.querySelectorAll('input,select,textarea,button')){
      if(++count>64)break;
      if(input.matches(':disabled,[aria-disabled="true"]') || ['checkbox','radio','range','color','file','image'].includes(input.type))continue;
      if(input.checkVisibility && !input.checkVisibility({opacityProperty:true,visibilityProperty:true}))continue;
      const r=input.getBoundingClientRect();
      if(r.left<0 || r.right>w+1 || r.top<0 || r.bottom>innerHeight+1 || r.width<48 || r.height<8)continue;
      if(!input.contains(document.elementFromPoint(r.left+r.width/2,r.top+r.height/2)))continue;
      if(Math.round(r.height)<32){
        touch.small++;
        touch.min=Math.min(touch.min,Math.round(r.height));
      }
      if(input.labels?.length!==1)continue;
      const label=input.labels[0];
      if(label.contains(input) || label.getClientRects().length!==1)continue;
      if(label.checkVisibility && !label.checkVisibility({opacityProperty:true,visibilityProperty:true}))continue;
      const l=label.getBoundingClientRect(), gap=r.top-l.bottom;
      if(l.top<0 || l.right>w+1 || l.width<24 || l.height<10 || gap<0 || gap>36)continue;
      if(l.left-r.right>=w*.15 && label.contains(document.elementFromPoint(l.left+l.width/2,l.top+l.height/2)))touch.detached++;
    }
  }
  // A row's column width can become a large field height when the
  // parent switches direction. Only report repeated space measured
  // below simple labeled fields in the same narrow group.
  let fieldGap = 0;
  if (w <= 700) {
    const groups = new Map();
    let seen = 0;
    for (const input of document.querySelectorAll('input:not([type="hidden"]),select')) {
      if (++seen > 32) break;
      const field = input.parentElement, group = field?.parentElement;
      if (!group || field.childNodes.length > 10 || field.children.length > 2 || field.lastElementChild !== input) continue;
      if (field.children.length === 2 && field.firstElementChild.tagName !== 'LABEL') continue;
      if (Array.from(field.childNodes).some(n => n.nodeType === 3 && n.nodeValue.trim())) continue;
      const r = field.getBoundingClientRect(), box = input.getBoundingClientRect();
      if (box.width < 80 || box.height < 20 || box.bottom <= 0 || box.top >= innerHeight || r.width < w*.4) continue;
      const space = Math.floor(r.bottom - box.bottom);
      if (space < 80 || space < box.height*1.5) continue;
      const parent = getComputedStyle(group), child = getComputedStyle(field);
      if (!parent.display.endsWith('flex') || parent.flexDirection !== 'column' || child.visibility !== 'visible') continue;
      if (!child.flexBasis.endsWith('px') || parseFloat(child.flexBasis) < 96) continue;
      if (['::before','::after'].some(p => !['none','normal'].includes(getComputedStyle(field,p).content))) continue;
      if (input.checkVisibility && !input.checkVisibility({opacityProperty:true,visibilityProperty:true})) continue;
      if (!input.contains(document.elementFromPoint(box.left + box.width/2, box.top + box.height/2))) continue;
      if (groups.has(group)) fieldGap = Math.max(fieldGap, Math.min(groups.get(group), space));
      groups.set(group,space);
    }
  }
  // Report only numeric geometry for whole content items. A center hit
  // reduces false positives from a clipped panel, dialog or sticky overlay.
  let wholeItems = 0, firstTop = null, tested = 0;
  for (const e of document.querySelectorAll('main article,main li,main [role="listitem"],[role="main"] article,[role="main"] [role="listitem"]')) {
    if (++tested > 32) break;
    if (e.closest('nav,aside,footer,[role="navigation"]') || e.parentElement?.closest('article,li,[role="listitem"]')) continue;
    const r = e.getBoundingClientRect();
    if (r.width < 80 || r.height < 32 || r.top < 0 || r.bottom > innerHeight || r.left < 0 || r.right > w+1) continue;
    if (e.checkVisibility && !e.checkVisibility({opacityProperty:true,visibilityProperty:true})) continue;
    if (!e.contains(document.elementFromPoint(r.left + r.width/2, r.top + r.height/2))) continue;
    wholeItems++;
    firstTop = Math.min(firstTop ?? Infinity, Math.round(r.top));
  }
  // A floating panel normally covers the form behind it. Measure the
  // panel and its own controls while open, without reading any labels.
  let popup = null, candidates = 0;
  for (const e of document.querySelectorAll('dialog[open],[role="dialog"],[role="alertdialog"],[popover]')) {
    if (++candidates > 16) break;
    const r = e.getBoundingClientRect();
    if (!r.width || !r.height || r.right <= 0 || r.left >= w || r.bottom <= 0 || r.top >= innerHeight) continue;
    if (e.checkVisibility && !e.checkVisibility({opacityProperty:true,visibilityProperty:true})) continue;
    const form = e.closest('form')?.getBoundingClientRect();
    const inForm = form && form.width > 0;
    const info = {
      left: Math.floor(r.left), right: Math.ceil(r.right), width: w,
      top: Math.floor(r.top), bottom: Math.ceil(r.bottom), height: innerHeight,
      formOver: inForm ? Math.ceil(Math.max(0,form.left-r.left,r.right-form.right)) : null,
      whole: 0, sampled: 0
    };
    let tried = 0;
    for (const control of e.querySelectorAll('button,a[href],input,select,textarea,[role="button"],[role="option"]')) {
      if (++tried > 64) break;
      const b = control.getBoundingClientRect();
      if (!b.width || !b.height || control.matches(':disabled,[aria-disabled="true"]')) continue;
      if (control.checkVisibility && !control.checkVisibility({opacityProperty:true,visibilityProperty:true})) continue;
      info.sampled++;
      if (b.left<0 || b.right>w+1 || b.top<0 || b.bottom>innerHeight+1) continue;
      if (control.contains(document.elementFromPoint(b.left+b.width/2,b.top+b.height/2))) info.whole++;
    }
    if (info.sampled > 0 && (!popup || info.whole > popup.whole)) popup = info;
  }
  // Bounded hit tests, without reading image data, form content or URLs.
  // This is a framing hint only. Layers with pointer-events:none may be absent.
  let lowerPanel = false, sampledCovers = 0;
  const solidLayer = el => {
    const style=getComputedStyle(el), bg=style.backgroundColor;
    const alpha=bg.startsWith('rgb(') ? 1 : Number(bg.match(/^rgba\([^)]*,\s*([\d.]+)\)$/)?.[1]);
    return alpha * Number(style.opacity) >= .8;
  };
  const shadedLowerThird = (img, box) => {
    const left = Math.max(box.left, 0), right = Math.min(box.right, w);
    const top = Math.max(box.top, 0), bottom = Math.min(box.bottom, innerHeight);
    if (right-left < w*.5 || bottom-top < innerHeight*.25) return false;
    let covered = 0;
    for (const v of [.75,.91]) {
      for (const u of [.1,.3,.5,.7,.9]) {
        const layers = document.elementsFromPoint(left+(right-left)*u, top+(bottom-top)*v);
        const index = layers.indexOf(img);
        if (index <= 0) continue;
        for (const el of layers.slice(0, Math.min(index,16))) {
          if (el.contains(img)) continue;
          if (solidLayer(el)) {
            covered++;
            break;
          }
        }
      }
    }
    return covered >= 7;
  };
` + jsCoverFraming + `
  let framing, measuredFrames=0;
  let coverWidth = 100, coverHeight = 100;
  for (const img of document.images) {
    if (!img.naturalWidth || !img.naturalHeight || img.clientWidth < w * .5 || img.clientHeight < innerHeight * .25) continue;
    const box = img.getBoundingClientRect();
    if (box.bottom <= 0 || box.top >= innerHeight || box.right <= 0 || box.left >= w) continue;
    const css = getComputedStyle(img);
    if (css.objectFit !== 'cover' || css.visibility !== 'visible' || css.opacity === '0') continue;
    const ratio = img.clientWidth * img.naturalHeight / (img.clientHeight * img.naturalWidth);
    if (!framing && measuredFrames++<2) framing=sourceFraming(img,box,css);
    if (ratio < .45 && !lowerPanel && sampledCovers++ < 2) lowerPanel = shadedLowerThird(img, box);
    coverWidth = Math.min(coverWidth, Math.round(100 * ratio));
    coverHeight = Math.min(coverHeight, Math.round(100 / ratio));
  }
  const root = document.scrollingElement || document.documentElement;
  const sw = root.scrollWidth;
  const overflow = out.length || sw > w + 1 ? 'page ' + sw + 'px wide for a ' + w + 'px screen; wider elements: ' + (out.join(', ') || 'none found') : '';
  return JSON.stringify({overflow, popup, touch, fieldGap, wholeItems, firstTop, panels, hiddenControls, joinedBreaks, coverWidth, coverHeight, lowerPanel, framing, below: Math.max(0, root.scrollHeight - document.documentElement.clientHeight)});
})()`

// ScreenshotAtWidth mostra la pàgina com un mòbil (o l'amplada que es
// demani) amb l'emulació del mateix Chrome, en fa la captura i diu què hi
// sobresurt; després torna la mida d'abans. Sense això, per comprovar una
// web al mòbil el model instal·lava puppeteer i escrivia scripts de mesura
// (desenes de passos en una web senzilla).
func (b *Browser) ScreenshotAtWidth(width float64) (string, string, error) {
	return b.ScreenshotAtSize(width, 0, -1)
}

// ScreenshotAtSize també admet l'alçada útil del visor, sense les barres
// del telèfon. En un joc, uns pocs píxels poden amagar tota una fila. Amb top
// >= 0 la captura comença en aquell punt: la pàgina té una altra alçada quan no
// s'emula, i un desplaçament fet abans no arriba on el model volia mirar.
func (b *Browser) ScreenshotAtSize(width, height, top float64) (string, string, error) {
	w, h, mobile := viewportSize(width, height)
	if err := b.emulateViewport(w, h, mobile); err != nil {
		return "", "", err
	}
	defer b.clearViewport()
	return b.captureViewport(w, h, mobile, top)
}

func (b *Browser) emulateViewport(w, h int, mobile bool) error {
	// Un telèfon es veu a densitat 2, com a la mà: a 1 el text petit i els
	// detalls surten borrosos i el model no hi veu els defectes.
	scale := 1
	if mobile {
		scale = 2
	}
	if _, err := b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": scale, "mobile": mobile}); err != nil {
		return err
	}
	touch := map[string]any{"enabled": mobile}
	if mobile {
		touch["maxTouchPoints"] = 5
	}
	if _, err := b.call("Emulation.setTouchEmulationEnabled", touch); err != nil {
		b.clearViewport()
		return err
	}
	return nil
}

func (b *Browser) clearViewport() {
	_, _ = b.call("Emulation.clearDeviceMetricsOverride", map[string]any{})
	_, _ = b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": false})
	b.mu.Lock()
	b.shotScale = 0
	b.mu.Unlock()
}

func (b *Browser) captureViewport(w, h int, mobile bool, top float64) (string, string, error) {
	time.Sleep(350 * time.Millisecond) // el reflow i les media queries
	if top >= 0 {
		_, _ = b.evalString(fmt.Sprintf("scrollTo({top: %f, behavior: 'instant'})", top))
		time.Sleep(350 * time.Millisecond) // el que apareix en desplaçar-se
	}
	metrics, evalErr := b.evalString(jsOverflow)
	img, _, err := b.ScreenshotRegion(nil)
	if err != nil {
		return "", "", err
	}
	note := fmt.Sprintf(" at %d px wide × %d px high", w, h)
	if mobile {
		note += " (phone emulation)"
	}
	note += layoutNote(metrics, evalErr)
	if y, err := b.evalString("String(Math.round(scrollY))"); err == nil {
		note += " · image starts at y=" + y + " (y:N shows the page from there)"
	}
	return img, note + " · the browser is back to its normal size; do not click x/y from this image", nil
}

type panelMeasurement struct {
	Left, Right, Width, Top, Bottom, Height, Whole, Sampled int
	FormOver                                                *int
}

func (p *panelMeasurement) note() string {
	if p == nil || p.Width < 1 || p.Height < 1 || p.Left >= p.Right || p.Top >= p.Bottom || p.Sampled < 1 || p.Sampled > 64 || p.Whole < 0 || p.Whole > p.Sampled {
		return ""
	}
	extra := ""
	if p.FormOver != nil {
		if *p.FormOver <= 1 {
			extra = ", within the form width"
		} else {
			extra = fmt.Sprintf(", extends up to %d px beyond the form", *p.FormOver)
		}
	}
	return fmt.Sprintf(" · open dialog x=%d..%d y=%d..%d on %d×%d CSS px%s. %d/%d sampled enabled controls fit in the viewport with centers exposed. Covering the page behind it can be intentional. Check access and dismissal", p.Left, p.Right, p.Top, p.Bottom, p.Width, p.Height, extra, p.Whole, p.Sampled)
}

// layoutNote says what the person would have to scroll to: the image alone
// ends at the fold and does not show that a board or a button lies below it.
func layoutNote(metrics string, err error) string {
	var layout struct {
		Popup                                 *panelMeasurement
		Framing                               *coverFrame
		Touch                                 struct{ Small, Min, Detached int }
		Overflow                              string
		Below                                 *int
		WholeItems, FirstTop, FieldGap        int
		Panels, HiddenControls                int
		JoinedBreaks, CoverWidth, CoverHeight int
		LowerPanel                            bool
	}
	if err != nil || json.Unmarshal([]byte(metrics), &layout) != nil || layout.Below == nil {
		return " · layout measurements unavailable"
	}
	sides := " · nothing overflows horizontally"
	if layout.Overflow != "" {
		sides = " · OVERFLOW: " + layout.Overflow
	}
	note := sides + fmt.Sprintf(" · %d px of vertical scroll", *layout.Below) + layout.Popup.note()
	if layout.WholeItems > 0 && layout.WholeItems <= 32 && layout.FirstTop >= 0 {
		note += fmt.Sprintf(" · %d article/list item box(es) inside this viewport with centers exposed, first starts at y=%d CSS px", layout.WholeItems, layout.FirstTop)
	}
	if n := layout.Touch.Small; n >= 2 && n <= 64 && layout.Touch.Min >= 8 && layout.Touch.Min < 32 {
		note += fmt.Sprintf(" · %d visible mobile controls under 32 CSS px tall, smallest %d px. Check tap comfort and spacing", n, layout.Touch.Min)
	}
	if n := layout.Touch.Detached; n > 0 && n <= 64 {
		note += fmt.Sprintf(" · %d label(s) at the right of a preceding line with the associated control far to the left on the next. Check the wrap at this width and keep each pair together", n)
	}
	if layout.FieldGap >= 80 && layout.FieldGap <= 8192 {
		note += fmt.Sprintf(" · at least %d CSS px below each of two controls inside stacked fields. A fixed flex-basis may now set height instead of width. Check spacing and try flex-basis:auto in the column layout", layout.FieldGap)
	}
	if layout.Panels > 0 {
		note += fmt.Sprintf(" · scrollable panels: %d, controls outside panel view: %d", layout.Panels, layout.HiddenControls)
	}
	if layout.JoinedBreaks > 0 {
		note += fmt.Sprintf(" · %d hidden line break(s) joining letters. Check spacing at this width", layout.JoinedBreaks)
	}
	note += layout.Framing.note()
	note += coverNote(layout.CoverWidth, "width") + coverNote(layout.CoverHeight, "height")
	if layout.LowerPanel && layout.CoverWidth > 0 && layout.CoverWidth < 45 {
		note += " · foreground backgrounds also overlap most sampled points in the lower third of a tightly cropped image. If the subject is hidden, try an image area with its own height above the controls, then compare at this width"
	}
	return note
}

// A tight crop can be entirely intentional. It calls for checking the
// subject in the rendered page, never automatic reframing.
func coverNote(percent int, dimension string) string {
	if percent < 1 || percent >= 45 {
		return ""
	}
	return fmt.Sprintf(" · a large cover image shows about %d%% of its source %s. Check whether the subject remains visible", percent, dimension)
}

func viewportSize(width, height float64) (w, h int, mobile bool) {
	if !(width >= 240 && width <= 2560) {
		width = 390
	}
	w, h, mobile = viewportFor(width)
	if height >= 200 && height <= 2560 {
		h = int(height)
		// A phone on its side still has touch input and a mobile viewport.
		mobile = mobile || (w < 1024 && h < 600)
	}
	return
}

// viewportFor és la finestra que s'emula per a una amplada: un telèfon té
// proporcions de telèfon, una tauleta de tauleta en vertical i un escriptori
// d'escriptori. Abans tot tenia proporcions de telèfon: a 1280 px la captura
// feia 1280×2770 i, a densitat 2, 560 KB per imatge.
func viewportFor(width float64) (w, h int, mobile bool) {
	w = int(width)
	switch {
	case w < 600:
		return w, w * 844 / 390, true
	case w < 1024:
		return w, w * 4 / 3, w < 820
	default:
		return w, w * 10 / 16, false
	}
}

// ScreenshotRegion fa la captura (o un tros ampliat) i recorda l'escala
// perquè click_xy pugui fer servir les coordenades de la imatge.
func (b *Browser) ScreenshotRegion(region []float64) (string, string, error) {
	dpr := 1.0
	if v, err := b.evalString("String(window.devicePixelRatio || 1)"); err == nil {
		if f, e := strconv.ParseFloat(v, 64); e == nil && f > 0 {
			dpr = f
		}
	}
	params := map[string]any{"format": "jpeg", "quality": 85}
	note := ""
	if len(region) == 4 && region[2] > region[0] && region[3] > region[1] {
		params["clip"] = map[string]any{"x": region[0] / dpr, "y": region[1] / dpr, "width": (region[2] - region[0]) / dpr, "height": (region[3] - region[1]) / dpr, "scale": 2}
		note = " (zoomed region; click_xy still uses full-screenshot coordinates)"
	} else {
		b.mu.Lock()
		b.shotScale = dpr
		b.mu.Unlock()
	}
	res, err := b.call("Page.captureScreenshot", params)
	if err != nil {
		return "", "", err
	}
	var r struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(res, &r); err != nil || r.Data == "" {
		return "", "", fmt.Errorf("browser: captura buida")
	}
	if len(r.Data)*3/4 > MaxImageBytes {
		return "", "", fmt.Errorf("browser: captura massa gran")
	}
	return "data:image/jpeg;base64," + r.Data, note, nil
}

// ---- tecles ----

var keyNames = map[string]struct {
	code string
	vk   int
	text string
}{
	"Enter": {"Enter", 13, "\r"}, "Tab": {"Tab", 9, "\t"}, "Escape": {"Escape", 27, ""},
	"Backspace": {"Backspace", 8, ""}, "Delete": {"Delete", 46, ""}, "Space": {"Space", 32, " "},
	"ArrowDown": {"ArrowDown", 40, ""}, "ArrowUp": {"ArrowUp", 38, ""}, "ArrowLeft": {"ArrowLeft", 37, ""},
	"ArrowRight": {"ArrowRight", 39, ""}, "PageDown": {"PageDown", 34, ""}, "PageUp": {"PageUp", 33, ""},
	"Home": {"Home", 36, ""}, "End": {"End", 35, ""},
}

// Coordinates and key presses can activate a button without an AX ref.
// Inspect the caption, never the contents of a form field.
func (b *Browser) checkPersonalControl(element string) error {
	label, err := b.evalString(`(() => {
	  const e = (` + element + `)?.closest('button,a,[role=button],input[type=submit],input[type=button]');
	  if (!e) return '';
	  const caption = e.matches('input[type=submit],input[type=button]') ? e.value : '';
	  return (e.innerText || caption || e.getAttribute('aria-label') || '').trim().slice(0, 100);
	})()`)
	if err != nil {
		return err
	}
	if needsHandoff(label) {
		return errPersonalControl
	}
	return nil
}

// maxHold limita quanta estona es pot mantenir premuda una tecla.
const maxHold = 10 * time.Second

// pressFor prem una tecla. Amb segons la manté premuda i n'adjunta una captura
// feta abans de deixar-la anar: és quan es veu què fa (un joc, un teclat).
func (b *Browser) pressFor(key string, seconds float64, changes func(string) (string, []string, error)) (string, []string, error) {
	if seconds <= 0 {
		if err := b.pressCombo(key); err != nil {
			return "", nil, err
		}
		return changes("pressed " + key)
	}
	hold := min(time.Duration(seconds*float64(time.Second)), maxHold)
	var img string
	err := b.holdCombo(key, func() {
		time.Sleep(hold)
		img, _, _ = b.ScreenshotRegion(nil)
	})
	if err != nil {
		return "", nil, err
	}
	msg := fmt.Sprintf("held %s for %.1f s", key, hold.Seconds())
	if img == "" {
		return changes(msg)
	}
	out, imgs, err := changes(msg + "; the attached screenshot was taken while it was still down")
	return out, append(imgs, img), err
}

// pressCombo prem una tecla o combinació: «Enter», «Control+a», «Shift+Tab»,
// «Meta+Enter», «F5», «x».
func (b *Browser) pressCombo(combo string) error { return b.holdCombo(combo, nil) }

// holdCombo prem la tecla i crida mentre, si n'hi ha, abans de deixar-la anar.
func (b *Browser) holdCombo(combo string, mentre func()) error {
	mods, key, err := splitCombo(combo)
	if err != nil {
		return err
	}
	switch strings.ToLower(key) {
	case "enter", "return", "numpadenter", "space", " ":
		if err := b.checkPersonalControl("document.activeElement"); err != nil {
			return err
		}
	}
	code, vk, text, err := keyCode(key)
	if err != nil {
		return err
	}
	if key == "Space" {
		key = " " // és el que llegeixen les pàgines a event.key
	}
	if mods&(2|4) != 0 {
		text = "" // amb Control/Meta és una drecera, no text
	}
	down := map[string]any{"type": "keyDown", "key": key, "code": code, "windowsVirtualKeyCode": vk, "nativeVirtualKeyCode": vk, "modifiers": mods}
	if text != "" {
		down["text"] = text
		down["unmodifiedText"] = text
	}
	if _, err := b.call("Input.dispatchKeyEvent", down); err != nil {
		return err
	}
	if mentre != nil {
		mentre()
	}
	_, err = b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": key, "code": code, "windowsVirtualKeyCode": vk, "nativeVirtualKeyCode": vk, "modifiers": mods})
	time.Sleep(250 * time.Millisecond)
	_ = b.esperaCarrega()
	return err
}

// splitCombo separa els modificadors (en els bits de CDP) de la tecla.
func splitCombo(combo string) (mods int, key string, err error) {
	parts := strings.Split(combo, "+")
	if strings.HasSuffix(combo, "++") || combo == "+" {
		parts = append(strings.Split(strings.TrimSuffix(combo, "++"), "+"), "+")
	}
	key = parts[len(parts)-1]
	for _, m := range parts[:len(parts)-1] {
		switch strings.ToLower(m) {
		case "alt", "option":
			mods |= 1
		case "control", "ctrl":
			mods |= 2
		case "meta", "cmd", "command", "win":
			mods |= 4
		case "shift":
			mods |= 8
		default:
			return 0, "", fmt.Errorf("browser: modificador %q desconegut (Alt, Control, Meta, Shift)", m)
		}
	}
	return mods, key, nil
}

// keyCode diu el codi, el codi virtual i el text d'una tecla.
func keyCode(key string) (code string, vk int, text string, err error) {
	if k, ok := keyNames[key]; ok {
		code, vk, text = k.code, k.vk, k.text
	} else if n, err := strconv.Atoi(strings.TrimPrefix(key, "F")); err == nil && strings.HasPrefix(key, "F") && n >= 1 && n <= 12 {
		code, vk = key, 111+n
	} else if r := []rune(key); len(r) == 1 {
		text = key
		up := strings.ToUpper(key)
		switch {
		case up[0] >= 'A' && up[0] <= 'Z':
			code, vk = "Key"+up, int(up[0])
		case up[0] >= '0' && up[0] <= '9':
			code, vk = "Digit"+up, int(up[0])
		}
	} else {
		return "", 0, "", fmt.Errorf("browser: tecla %q no suportada (Enter, Tab, Escape, Backspace, Delete, Arrow*, Page*, Home, End, F1-F12, una lletra; amb Control+/Shift+/Alt+/Meta+)", key)
	}
	return code, vk, text, nil
}

// ---- despatx ----

// browserArgs llegeix els arguments d'una crida (o d'un pas d'un lot).
type browserArgs map[string]any

func (a browserArgs) str(k string) string {
	if v, ok := a[k].(string); ok {
		return strings.TrimSpace(v)
	}
	if v, ok := a[k].(float64); ok {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func (a browserArgs) num(k string) float64 {
	switch v := a[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f
	}
	return 0
}

func (a browserArgs) boolean(k string) bool {
	switch v := a[k].(type) {
	case bool:
		return v
	case string:
		return v == "true"
	}
	return false
}

func (a browserArgs) has(k string) bool { _, ok := a[k]; return ok }

func (a browserArgs) target() string {
	return firstNonEmpty(a.str("target"), a.str("ref"), a.str("selector"), a.str("element"))
}

// Accions de lectura: no canvien res a la pàgina.
var browserReadActions = map[string]bool{
	"open": true, "goto": true, "navigate": true, "read": true, "snapshot": true, "text": true, "find": true,
	"screenshot": true, "back": true, "forward": true, "reload": true, "where": true, "url": true,
	"close": true, "wait": true, "console": true, "network": true, "tabs": true, "tab_new": true,
	"tab_select": true, "tab_close": true, "scroll": true, "hover": true,
	// handoff no toca la pàgina: hi actua l'usuari mateix.
	"handoff": true, "ask_user": true,
}

// BrowserActionSegura diu si una acció només mira (obre, llegeix, captura,
// espera, desplaça) o si actua sobre la pàgina (clic, escriure, triar,
// pujar fitxers, JavaScript). Un lot és segur si tots els passos ho són.
func BrowserActionSegura(action string) bool {
	return browserReadActions[strings.ToLower(strings.TrimSpace(action))]
}

// BrowserCallSegura és BrowserActionSegura mirant també els passos d'un lot.
func BrowserCallSegura(args map[string]any) bool {
	a := browserArgs(args)
	act := strings.ToLower(a.str("action"))
	if act != "batch" {
		return BrowserActionSegura(act)
	}
	for _, s := range batchSteps(args) {
		if !BrowserActionSegura(browserArgs(s).str("action")) {
			return false
		}
	}
	return true
}

func batchSteps(args map[string]any) []map[string]any {
	raw, _ := args["steps"].([]any)
	var out []map[string]any
	for _, s := range raw {
		if m, ok := s.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// MaxBatchSteps és el màxim de passos d'un lot.
const MaxBatchSteps = 15

// browserDo executa una acció. quiet: sense el diff final (dins d'un lot).
func browserDo(b *Browser, action string, a browserArgs, quiet bool) (string, []string, error) {
	changes := func(msg string) (string, []string, error) {
		if quiet {
			return msg, nil, nil
		}
		return b.withNews(msg + "\n" + b.afterAction()), nil, nil
	}
	switch action {
	case "batch":
		return b.batch(a)
	case "open", "goto", "navigate":
		if err := b.Navigate(a.str("url")); err != nil {
			return "", nil, err
		}
		b.instrument()
		if quiet {
			return "opened " + b.On(), nil, nil
		}
		out, err := b.read(a)
		return b.withNews(out), nil, err
	case "read", "snapshot":
		out, err := b.read(a)
		return b.withNews(out), nil, err
	case "find":
		// Some models send the read filter as an action. Search the current
		// page with the same scope and limits as read, without navigation.
		term := firstNonEmpty(a.str("find"), a.str("text"), a.str("query"))
		if strings.TrimSpace(term) == "" {
			return "", nil, fmt.Errorf("browser find: missing search text")
		}
		filter := browserArgs{"find": term, "scope": a.str("scope"), "max_chars": a.num("max_chars")}
		out, err := b.read(filter)
		return b.withNews(out), nil, err
	case "text":
		out, err := b.Snapshot(WebFetchOpts{MaxChars: int(a.num("max_chars")), Find: a.str("find"), Raw: a.boolean("raw")})
		if i := strings.Index(out, "\n\nElements interactius"); i >= 0 {
			out = out[:i]
		}
		return out, nil, err
	case "click":
		t := a.target()
		if t == "" && (a.has("x") || a.has("y")) {
			msg, err := b.ClickXY(a.num("x"), a.num("y"), a.str("button"), int(a.num("count")))
			if err != nil {
				return "", nil, err
			}
			return changes(msg)
		}
		before := b.tabIDs()
		var msg string
		var err error
		if r, ok := b.refNode(t); ok {
			if needsHandoff(r.name) {
				return "", nil, errPersonalControl
			}
			// Un clic irreversible només arriba aquí si l'usuari l'ha
			// confirmat (BrowserGate): el «n'estàs segur?» de la pàgina és
			// la mateixa decisió i s'accepta sol.
			if IrreversibleName(r.name) {
				_, _ = b.eval(`(() => { if (window.__gregal) window.__gregal.answer = true; return true; })()`)
			}
			msg, err = b.ClickRef(r, a.str("button"), clickCount(a), modifierMask(a.str("modifiers")))
			if err == nil {
				time.Sleep(300 * time.Millisecond)
				_ = b.esperaCarrega()
			}
			if IrreversibleName(r.name) {
				_, _ = b.eval(`(() => { if (window.__gregal) window.__gregal.answer = null; return true; })()`)
			}
		} else {
			msg, err = b.Click(t)
			msg = strings.TrimSuffix(msg, ". Fes read per veure la pàgina nova.")
		}
		if err != nil {
			return "", nil, err
		}
		if t := b.followNewTab(before); t != "" {
			msg += "\n" + t
		}
		return changes(msg)
	case "type", "fill":
		t := a.target()
		clear := !a.has("clear") || a.boolean("clear")
		var msg string
		var err error
		if r, ok := b.refNode(t); ok {
			msg, err = b.TypeRef(r, a.str("text"), clear, a.boolean("enter") || a.boolean("submit"))
		} else {
			msg, err = b.typeSelector(t, a.str("text"), clear, a.boolean("enter") || a.boolean("submit"))
		}
		if err != nil {
			return "", nil, err
		}
		return changes(msg)
	case "select":
		r, ok := b.refNode(a.target())
		if !ok {
			return "", nil, fmt.Errorf("browser: select needs a ref from read (target:\"e12\")")
		}
		msg, err := b.SelectRef(r, firstNonEmpty(a.str("option"), a.str("value"), a.str("text")))
		if err != nil {
			return "", nil, err
		}
		return changes(msg)
	case "hover":
		r, ok := b.refNode(a.target())
		if !ok {
			return "", nil, fmt.Errorf("browser: hover needs a ref from read")
		}
		msg, err := b.HoverRef(r)
		if err != nil {
			return "", nil, err
		}
		time.Sleep(250 * time.Millisecond)
		return changes(msg)
	case "drag":
		from, ok1 := b.refNode(firstNonEmpty(a.str("from"), a.target()))
		to, ok2 := b.refNode(a.str("to"))
		if !ok1 || !ok2 {
			return "", nil, fmt.Errorf("browser: drag needs from:\"eN\" and to:\"eM\" refs")
		}
		msg, err := b.DragRef(from, to)
		if err != nil {
			return "", nil, err
		}
		return changes(msg)
	case "upload":
		r, ok := b.refNode(a.target())
		if !ok {
			return "", nil, fmt.Errorf("browser: upload needs the ref of the file input")
		}
		paths, err := uploadPaths(a)
		if err != nil {
			return "", nil, err
		}
		msg, err := b.UploadRef(r, paths)
		if err != nil {
			return "", nil, err
		}
		return changes(msg)
	case "scroll":
		x, y := 0.0, 0.0
		if r, ok := b.refNode(a.target()); ok {
			x, y, _ = b.nodePoint(r.node)
		}
		msg, err := b.Scroll(x, y, strings.ToLower(a.str("direction")), int(a.num("amount")))
		if err != nil {
			return "", nil, err
		}
		return changes(msg)
	case "press", "key":
		k := firstNonEmpty(a.str("key"), a.str("text"))
		return b.pressFor(k, a.num("seconds"), changes)
	case "wait":
		msg, err := b.Wait(a.str("text"), a.str("gone"), a.str("selector"), a.num("seconds"))
		if err != nil {
			return "", nil, err
		}
		return changes(msg)
	case "screenshot":
		var region []float64
		if rs, ok := a["region"].([]any); ok {
			for _, v := range rs {
				if f, ok := v.(float64); ok {
					region = append(region, f)
				}
			}
		}
		if w, h := a.num("width"), a.num("height"); w > 0 || h > 0 || a.boolean("mobile") {
			top := -1.0
			if _, ok := a["y"]; ok {
				top = a.num("y")
			}
			img, note, err := b.ScreenshotAtSize(w, h, top)
			if err != nil {
				return "", nil, err
			}
			return "screenshot attached" + note + " · " + b.On(), []string{img}, nil
		}
		img, note, err := b.ScreenshotRegion(region)
		if err != nil {
			return "", nil, err
		}
		if region == nil {
			if size, err := b.evalString("innerWidth + ' px wide × ' + innerHeight + ' px high'"); err == nil {
				note = " at " + size
			}
			note += layoutNote(b.evalString(jsOverflow))
		}
		return "screenshot attached" + note + " · " + b.On() + ". For canvas apps, click x/y uses this image's pixels.", []string{img}, nil
	case "back", "forward", "reload":
		var err error
		switch action {
		case "back":
			err = b.Back()
		case "forward":
			_, err = b.eval("history.forward()")
		default:
			_, err = b.call("Page.reload", map[string]any{})
		}
		if err != nil {
			return "", nil, err
		}
		time.Sleep(300 * time.Millisecond)
		_ = b.esperaCarrega()
		b.instrument()
		return changes(action)
	case "dialog":
		msg, err := b.Dialog(a.boolean("accept"), a.str("text"))
		return msg, nil, err
	case "console":
		out, err := b.Console(a.boolean("errors"))
		return out, nil, err
	case "network":
		out, err := b.Network(a.boolean("failed"))
		return out, nil, err
	case "eval", "js":
		out, err := b.Eval(a.str("js"))
		return out, nil, err
	case "where", "url":
		return b.On(), nil, nil
	case "tabs":
		out, err := b.Tabs()
		return out, nil, err
	case "tab_new":
		if err := b.NewTab(a.str("url")); err != nil {
			return "", nil, err
		}
		if quiet {
			return "new tab · " + b.On(), nil, nil
		}
		out, err := b.read(a)
		return out, nil, err
	case "tab_select":
		if err := b.SelectTab(a.str("tab")); err != nil {
			return "", nil, err
		}
		if quiet {
			return "tab · " + b.On(), nil, nil
		}
		out, err := b.read(a)
		return out, nil, err
	case "tab_close":
		msg, err := b.CloseTab(a.str("tab"))
		return msg, nil, err
	case "handoff", "ask_user":
		return browserHandoff(b, a)
	}
	return "", nil, fmt.Errorf("browser: unknown action %q (open, read, text, click, type, select, hover, drag, upload, scroll, press, wait, screenshot, back, forward, reload, dialog, console, network, tabs, tab_new, tab_select, tab_close, eval, handoff, batch, close)", action)
}

func clickCount(a browserArgs) int {
	if a.boolean("double") {
		return 2
	}
	return int(a.num("count"))
}

func modifierMask(s string) int {
	m := 0
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == '+' || r == ',' || r == ' ' }) {
		switch strings.ToLower(p) {
		case "alt":
			m |= 1
		case "control", "ctrl":
			m |= 2
		case "meta", "cmd":
			m |= 4
		case "shift":
			m |= 8
		}
	}
	return m
}

// uploadPaths resol els fitxers a pujar (relatius a la carpeta del projecte).
func uploadPaths(a browserArgs) ([]string, error) {
	var raw []string
	if p := firstNonEmpty(a.str("path"), a.str("file")); p != "" {
		raw = append(raw, p)
	}
	if ps, ok := a["paths"].([]any); ok {
		for _, p := range ps {
			if s, ok := p.(string); ok && strings.TrimSpace(s) != "" {
				raw = append(raw, strings.TrimSpace(s))
			}
		}
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("browser: upload needs path (or paths)")
	}
	dir := a.str("_dir")
	var out []string
	for _, p := range raw {
		if !filepath.IsAbs(p) && dir != "" {
			p = filepath.Join(dir, p)
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		if st, err := os.Stat(abs); err != nil || st.IsDir() {
			return nil, fmt.Errorf("browser: upload: %s is not a file", p)
		}
		out = append(out, abs)
	}
	return out, nil
}

// read és la lectura: arbre d'accessibilitat, o la de sempre si no n'hi ha.
func (b *Browser) read(a browserArgs) (string, error) {
	scope := 0
	if n, ok := axRefOf(a.str("scope")); ok {
		scope = n
	}
	if out, ok, err := b.AXRead(a.str("find"), scope); ok || err != nil {
		return out, err
	}
	b.mu.Lock()
	if b.ax != nil {
		b.ax.active = false
	}
	b.mu.Unlock()
	return b.Snapshot(WebFetchOpts{MaxChars: int(a.num("max_chars")), Find: a.str("find"), Raw: a.boolean("raw")})
}

// afterAction és el que s'enganxa a una acció: els canvis de la pàgina.
func (b *Browser) afterAction() string {
	if c := b.AXChanges(); c != "" {
		return c
	}
	return "Now on " + b.On() + ". Read the page to see it."
}

// withNews hi afegeix diàlegs i errors nous de la pàgina.
func (b *Browser) withNews(out string) string {
	if n := b.pageNews(); n != "" {
		return n + "\n\n" + out
	}
	return out
}

// batch executa diversos passos seguits en una sola crida (un sol torn del
// model). S'atura al primer error i diu fins on ha arribat; al final, un
// sol diff de la pàgina.
func (b *Browser) batch(a browserArgs) (string, []string, error) {
	steps := batchSteps(a)
	if len(steps) == 0 {
		return "", nil, fmt.Errorf("browser: batch needs steps: [{action:…}, …]")
	}
	if raw, _ := a["steps"].([]any); len(raw) != len(steps) {
		return "", nil, fmt.Errorf("browser: every batch step must be an action object")
	}
	if len(steps) > MaxBatchSteps {
		return "", nil, fmt.Errorf("browser: batch has %d steps (maximum %d)", len(steps), MaxBatchSteps)
	}
	var out []string
	var imgs []string
	expected := b.host()
	own := b.onOwnPreview()
	for i, s := range steps {
		sa := browserArgs(s)
		if dir := a.str("_dir"); dir != "" && !sa.has("_dir") {
			sa["_dir"] = dir
		}
		act := strings.ToLower(sa.str("action"))
		if act == "batch" || act == "close" || act == "handoff" || act == "ask_user" {
			return "", nil, fmt.Errorf("browser: step %d: %s is not allowed inside a batch", i+1, act)
		}
		// A redirect or a click in an earlier step may have landed on an
		// unreviewed host. Stop before typing, submitting or reading Chrome.
		if navigationTarget(act) {
			expected = browserDestination(sa)
		} else if i > 0 && (b.mode == BrowserModeChrome || !BrowserActionSegura(act)) {
			if host, err := b.liveHost(); err != nil || host != expected {
				return strings.Join(out, "\n"), imgs, fmt.Errorf("browser: step %d stopped because the destination changed or could not be verified. Earlier steps already ran", i+1)
			}
		}
		switch act {
		case "open", "goto", "navigate", "tab_new", "back", "forward", "tab_select", "tab_close":
			own = false // reviewed as any other page
		}
		// Approved only because it was the agent's own page: an earlier click
		// may have led to another one, even on this same computer.
		if own && lastingEffect(b, act, sa) != "" {
			if _, err := b.liveHost(); err != nil || !b.onOwnPreview() {
				return strings.Join(out, "\n"), imgs, fmt.Errorf("browser: step %d stopped because the page is no longer your own preview. Earlier steps already ran", i+1)
			}
		}
		msg, im, err := browserDo(b, act, sa, true)
		if err != nil {
			// Keep the successful steps and current page as external data.
			// The error itself drives the trace, review and retry logic.
			return b.withNews(strings.Join(out, "\n") + "\n\n" + b.afterAction()), imgs,
				fmt.Errorf("browser: step %d (%s) failed, batch stopped, %d step(s) not run: %w", i+1, act, len(steps)-i-1, err)
		}
		imgs = append(imgs, im...)
		limit := 300
		if act == "read" {
			// A 300-byte prefix often contains only the title and navigation.
			// Leave room for the states observed between clicks in this batch.
			limit = min(1600, 12000/len(steps))
		}
		out = append(out, fmt.Sprintf("%d. %s", i+1, truncateInline(msg, limit)))
	}
	return b.withNews(strings.Join(out, "\n") + "\n\n" + b.afterAction()), imgs, nil
}
