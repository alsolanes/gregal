package tools

// Navegador controlat per l'agent, sense extensions ni serveis externs:
// s'engega el Chrome o l'Edge de la màquina amb el port de depuració
// (Chrome DevTools Protocol) i un perfil propi del gregal, i s'hi parla per
// websocket (golang.org/x/net/websocket, que ja era dependència).
//
// Què hi guanya l'agent respecte de web_fetch: pàgines que només existeixen
// després d'executar JavaScript, aplicacions locals que està desenvolupant
// (localhost:3000), llocs on l'usuari ja ha iniciat sessió al perfil del
// gregal, i poder fer clic, escriure i mirar (captura) el resultat. El
// perfil viu a ~/.config/gregal/browser: l'usuari s'hi identifica un cop i
// queda; mai es toca el perfil personal del navegador.
//
// El model veu la pàgina com la veu a web_fetch (contingut principal en
// markdown) més una llista numerada d'elements interactius [n] (enllaços,
// botons, camps). click i type accepten aquest número, un selector CSS o
// un text visible. Res d'imatges tret que demani screenshot.
//
// Cada sessió conserva la seva pàgina i el seu canal CDP: els projectes
// que treballen alhora no comparteixen la pàgina activa.
//
// On viu el navegador ho diu browser.mode (browser_mode.go): a l'app
// d'escriptori, el panell de navegador de la mateixa app (pont CDP
// d'Electron, browser_app.go); a la resta, Chrome sense finestra
// (headless); amb `window`, la finestra visible de sempre (per iniciar
// sessió a mà). GREGAL_BROWSER_HEADLESS=1 força headless. Totes les
// accions parlen CDP per un cdpTransport: websocket al Chrome engegat o
// HTTP al pont de l'app; les ordres són les mateixes.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gregal/internal/profile"
)

// BrowserTimeout és el màxim per acció (navegar, avaluar).
const BrowserTimeout = 30 * time.Second

// Browser és la connexió viva amb el navegador d’una sessió.
type Browser struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	port int
	// t és el canal CDP (websocket al Chrome o pont de l'app).
	t cdpTransport
	// want és el mode demanat quan es va obrir (per saber si cal reobrir
	// si canvia el config); mode és el que ha quedat de debò.
	want, mode string
	// note s'afegeix un sol cop a la sortida de la propera acció (p. ex.
	// «el pont de l'app no hi és: headless»).
	note string
	// refs són els elements de l'última lectura ([n] → selector únic).
	refs map[int]string
	// launched diu si el procés l'hem engegat nosaltres (i el matarem).
	launched bool
	// actx: context del pas en marxa; call el consulta per tallar-se.
	actx context.Context
	// actScope: la sessió del pas en marxa (de qui és l'acció, B13).
	actScope string
	// ax: refs i última lectura de l'arbre d'accessibilitat (browser_ax.go).
	ax *axState
	// shotScale: píxels de captura per píxel CSS (click amb x/y).
	shotScale float64
	// tabID: la pestanya on parla el transport (Chrome engegat per nosaltres).
	tabID string
	// lastURL: on era la pàgina l'última vegada que es va mirar (permís de lloc).
	lastURL string
	// oc: el Chrome del propietari on aquesta sessió té la seua pestanya
	// (browser_ordinador.go). nil = transport propi (app, extensió, attach).
	oc *ownerChrome
	// attachOwner: amb el Chrome supervisat (GREGAL_BROWSER_CDP), la
	// sessió hi ha obert una pestanya pròpia que es tanca en acabar.
	attachOwner string
	attachTab   bool
}

var (
	browserMu       sync.Mutex
	browserInst     *Browser
	browserSessions = map[string]*Browser{}
	// browserExec i browserAttach permeten als tests apuntar a un servidor
	// CDP fals en comptes d'engegar un navegador.
	browserAttach = "" // "host:port" d'un CDP ja en marxa (GREGAL_BROWSER_CDP)
)

// BrowserExecutable troba el navegador: GREGAL_BROWSER, o els llocs
// habituals d'Edge i Chrome segons el sistema.
func BrowserExecutable() string {
	if v := strings.TrimSpace(os.Getenv("GREGAL_BROWSER")); v != "" {
		return v
	}
	var cands []string
	switch runtime.GOOS {
	case "windows":
		pf, pf86, local := os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")
		cands = []string{
			filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(local, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(pf, "Chromium", "Application", "chrome.exe"),
		}
	case "darwin":
		cands = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
		}
	default:
		for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"} {
			if p, err := exec.LookPath(n); err == nil {
				return p
			}
		}
	}
	for _, c := range cands {
		if c == "" {
			continue
		}
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// browserProfileDir és el perfil propi del gregal.
func browserProfileDir() string {
	if v := strings.TrimSpace(os.Getenv("GREGAL_BROWSER_PROFILE")); v != "" {
		return v
	}
	return filepath.Join(profile.ConfigDir(), "browser")
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// GetBrowser torna el navegador viu, engegant-lo si cal. Si el mode
// efectiu ha canviat (config recarregat), tanca l'anterior i n'obre un altre.
func GetBrowser() (*Browser, error) { return GetBrowserFor("") }

func GetBrowserFor(scope string) (*Browser, error) {
	return GetBrowserWant(scope, EffectiveBrowserMode())
}

// GetBrowserWant és GetBrowserFor amb el mode triat per la crida (chrome:true
// fa servir el Chrome de l'usuari encara que el config digui una altra cosa).
func GetBrowserWant(scope, want string) (*Browser, error) {
	browserMu.Lock()
	defer browserMu.Unlock()
	if scope != "" {
		previous := browserSessions[scope]
		if previous != nil && previous.alive() && previous.want == want {
			return previous, nil
		}
		if previous != nil {
			previous.closeIntern()
			delete(browserSessions, scope)
		}
		b, err := openBrowser(want, scope)
		if err != nil {
			return nil, err
		}
		b.want = want
		browserSessions[scope] = b
		return b, nil
	}
	if browserInst != nil && browserInst.alive() && browserInst.want == want {
		return browserInst, nil
	}
	if browserInst != nil {
		browserInst.closeIntern()
		browserInst = nil
	}
	b, err := openBrowser(want)
	if err != nil {
		return nil, err
	}
	b.want = want
	browserInst = b
	return b, nil
}

// openBrowser obre el navegador del mode demanat. GREGAL_BROWSER_CDP (o
// browserAttach als tests) mana sobre tot: és un CDP ja en marxa.
func openBrowser(want string, scopes ...string) (*Browser, error) {
	if attach := ordinadorAttachAddr(); attach != "" {
		if len(scopes) > 0 && scopes[0] != "" {
			return attachCDPScoped(attach, scopes[0])
		}
		return attachCDP(attach)
	}
	note := ""
	launch := launchChrome
	if len(scopes) > 0 && scopes[0] != "" {
		launch = func(headless bool) (*Browser, error) { return launchChromeScoped(headless, scopes...) }
	}
	switch want {
	case BrowserModeChrome:
		return openExtBrowser()
	case BrowserModeApp:
		bridge := browserAppBridge()
		if bridge == "" {
			note = "browser.mode is app but no desktop app browser bridge is available; using headless Chrome instead."
			break
		}
		b, err := openAppBrowser(bridge, scopes...)
		if err == nil {
			return b, nil
		}
		note = fmt.Sprintf("the desktop app browser is not available (%v); using headless Chrome instead.", err)
	case BrowserModeWindow:
		return launch(false)
	}
	b, err := launch(true)
	if err != nil {
		if note != "" {
			return nil, fmt.Errorf("%v (%s)", err, note)
		}
		return nil, err
	}
	b.note = note
	return b, nil
}

// attachCDP es connecta a un Chrome amb depuració que ja corre.
func attachCDP(attach string) (*Browser, error) {
	b := &Browser{refs: map[int]string{}, mode: "attach"}
	_, portS, err := net.SplitHostPort(attach)
	if err != nil {
		return nil, fmt.Errorf("browser: GREGAL_BROWSER_CDP ha de ser host:port: %v", err)
	}
	fmt.Sscanf(portS, "%d", &b.port)
	if err := b.esperaCDP(); err != nil {
		return nil, err
	}
	if err := b.connectaPagina(); err != nil {
		b.closeIntern()
		return nil, err
	}
	return b, nil
}

// launchChrome engega el Chrome/Edge de la màquina amb el perfil del
// gregal; headless sense finestra. És variable perquè els tests de mode
// el substitueixin (cap test engega un navegador de debò).
var launchChrome = func(headless bool) (*Browser, error) { return launchChromeScoped(headless) }

// launchChromeScoped obre el navegador de la sessió al Chrome del seu
// propietari (usuari o màquina local), amb el perfil persistent d'aquest i
// una pestanya pròpia. Abans hi havia un perfil per sessió i cada feina nova
// demanava un login nou (browser_ordinador.go).
func launchChromeScoped(headless bool, scopes ...string) (*Browser, error) {
	scope := ""
	if len(scopes) > 0 {
		scope = scopes[0]
	}
	return launchOwnerBrowser(headless, scope)
}

// attachCDPScoped és attachCDP per a una sessió: una pestanya pròpia al
// Chrome supervisat, mai la d'una altra feina, i només per al propietari.
func attachCDPScoped(attach, scope string) (*Browser, error) {
	if err := attachAllowed(scope); err != nil {
		return nil, err
	}
	b := &Browser{refs: map[int]string{}, mode: "attach"}
	_, portS, err := net.SplitHostPort(attach)
	if err != nil {
		return nil, fmt.Errorf("browser: GREGAL_BROWSER_CDP ha de ser host:port: %v", err)
	}
	fmt.Sscanf(portS, "%d", &b.port)
	if err := b.esperaCDP(); err != nil {
		return nil, err
	}
	if err := b.connectaWS(""); err != nil {
		b.closeIntern()
		return nil, err
	}
	b.attachOwner, b.attachTab = BrowserOwnerKey(scope), true
	ownerChromeMu.Lock()
	ordinadorAttachUsers[b.attachOwner]++
	ownerChromeMu.Unlock()
	return b, nil
}

func (b *Browser) alive() bool {
	return b != nil && b.t != nil && b.t.Alive()
}

// Mode és on corre el navegador: app, headless, window o attach.
func (b *Browser) Mode() string { return b.mode }

func (b *Browser) httpBase() string { return fmt.Sprintf("http://127.0.0.1:%d", b.port) }

// cdpHTTP és el client per als GET del CDP: amb topall, perquè un Chrome
// zombi que accepta la connexió i no respon penja http.Get per sempre
// (mesurat: 15 min de pas «browser» sense cap error).
var cdpHTTP = &http.Client{Timeout: 10 * time.Second}

// BrowserUnavailableAdvice és el que el model ha de fer sense navegador. Sense
// això, un vent que no podia obrir Chrome escrivia una bateria de tests amb
// jsdom (vint passos de més) per imitar-lo.
const BrowserUnavailableAdvice = "Do not imitate it with jsdom, puppeteer, playwright or your own scripts: check the code with a syntax check (node --check) and curl, finish the job, and say in one line that the visual check could not be done."

// esperaCDP espera que el port de depuració respongui (arrencada).
func (b *Browser) esperaCDP() error { return b.esperaCDPFor(15 * time.Second) }

func (b *Browser) esperaCDPFor(max time.Duration) error {
	dl := time.Now().Add(max)
	for time.Now().Before(dl) {
		resp, err := cdpHTTP.Get(b.httpBase() + "/json/version")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return nil
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return fmt.Errorf("browser: Chrome did not open its debugging port %d, so the browser is not available on this machine for now. %s", b.port, BrowserUnavailableAdvice)
}

// connectaPagina obre (o reutilitza) una pestanya i s'hi connecta.
func (b *Browser) connectaPagina() error {
	type tab struct {
		Type string `json:"type"`
		WS   string `json:"webSocketDebuggerUrl"`
		URL  string `json:"url"`
	}
	var tabs []tab
	if resp, err := cdpHTTP.Get(b.httpBase() + "/json/list"); err == nil {
		json.NewDecoder(resp.Body).Decode(&tabs)
		resp.Body.Close()
	}
	var ws string
	for _, t := range tabs {
		if t.Type == "page" && t.WS != "" {
			ws = t.WS
			break
		}
	}
	return b.connectaWS(ws)
}

// connectaWS obre el canal CDP amb la pestanya del websocket ws (o en crea
// una de nova si és buit).
func (b *Browser) connectaWS(ws string) error {
	type tab struct {
		WS string `json:"webSocketDebuggerUrl"`
	}
	if ws == "" {
		req, _ := http.NewRequest("PUT", b.httpBase()+"/json/new?about:blank", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("browser: no puc obrir pestanya: %v", err)
		}
		var t tab
		json.NewDecoder(resp.Body).Decode(&t)
		resp.Body.Close()
		ws = t.WS
	}
	if ws == "" {
		return fmt.Errorf("browser: cap pestanya amb depuració")
	}
	t, err := dialWSTransport(ws, b.httpBase())
	if err != nil {
		return err
	}
	if b.t != nil {
		b.t.Close()
	}
	b.t = t
	b.tabID = ws[strings.LastIndex(ws, "/")+1:]
	return b.prepara()
}

// prepara activa els dominis CDP de la pestanya i hi posa la instrumentació.
func (b *Browser) prepara() error {
	if _, err := b.call("Page.enable", nil); err != nil {
		return err
	}
	_, _ = b.call("Runtime.enable", nil)
	_, _ = b.call("DOM.enable", nil)
	// An inactive headless tab may report an activeElement but never
	// dispatch focus/blur, so validation and focus redirects don't run.
	// Scope this to the task's own tab in Gregal's headless Chrome.
	if b.mode == BrowserModeHeadless && b.oc != nil && b.oc.headless {
		_, _ = b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})
	}
	b.instrument()
	return nil
}

// call envia una ordre CDP i n'espera el resultat. El temps d'espera és el
// mínim entre BrowserTimeout i el deadline del context (cancel·lació amb
// /stop o topall del pas): una ordre que no arriba a resposta mai ha de
// deixar el pas viu més enllà del qui l'ha cridat.
func (b *Browser) callCtx(ctx context.Context, method string, params any) (json.RawMessage, error) {
	espera := BrowserTimeout
	b.mu.Lock()
	actx, t := b.actx, b.t
	b.mu.Unlock()
	if t == nil {
		return nil, fmt.Errorf("browser: connexió tancada")
	}
	if actx != nil {
		ctx = actx
	}
	if dl, ok := ctx.Deadline(); ok {
		if fins := time.Until(dl); fins < espera {
			espera = fins
		}
	}
	cctx, cancel := context.WithTimeout(ctx, espera)
	defer cancel()
	res, err := t.Call(cctx, method, params)
	if err != nil && cctx.Err() != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("browser: %s aturat: %v", method, ctx.Err())
		}
		return nil, fmt.Errorf("browser: %s sense resposta en %s", method, espera.Round(time.Second))
	}
	return res, err
}

// call és callCtx amb el context de fons (els usos interns del navegador).
func (b *Browser) call(method string, params any) (json.RawMessage, error) {
	return b.callCtx(context.Background(), method, params)
}

// eval avalua JavaScript a la pàgina i torna el valor (JSON).
func (b *Browser) eval(js string) (json.RawMessage, error) {
	res, err := b.call("Runtime.evaluate", map[string]any{
		"expression": js, "returnByValue": true, "awaitPromise": true,
	})
	if err != nil {
		return nil, err
	}
	var r struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text      string `json:"text"`
			Exception *struct {
				Description string `json:"description"`
			} `json:"exception"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(res, &r); err != nil {
		return nil, err
	}
	if r.ExceptionDetails != nil {
		msg := r.ExceptionDetails.Text
		if r.ExceptionDetails.Exception != nil && r.ExceptionDetails.Exception.Description != "" {
			msg = r.ExceptionDetails.Exception.Description
		}
		return nil, fmt.Errorf("browser: JavaScript: %s", truncateInline(msg, 200))
	}
	return r.Result.Value, nil
}

func (b *Browser) evalString(js string) (string, error) {
	v, err := b.eval(js)
	if err != nil {
		return "", err
	}
	var s string
	if json.Unmarshal(v, &s) == nil {
		return s, nil
	}
	return string(v), nil
}

// Close tanca la connexió i, si l'hem engegat nosaltres, el navegador.
func (b *Browser) Close() {
	if b == nil {
		return
	}
	b.closeIntern()
	browserMu.Lock()
	if browserInst == b {
		browserInst = nil
	}
	for scope, item := range browserSessions {
		if item == b {
			delete(browserSessions, scope)
		}
	}
	browserMu.Unlock()
}

// closeIntern tanca sense tocar browserMu. GetBrowser el crida en els seus
// camins d'error MENTRE encara té browserMu agafat: amb Close() hi havia un
// deadlock (Lock dues vegades al mateix mutex) i qualsevol fallada
// d'arrencada del navegador penjava el pas per sempre.
func (b *Browser) closeIntern() {
	if b.t != nil {
		b.t.Close()
	}
	if b.oc != nil {
		oc := b.oc
		b.oc = nil
		releaseOwnerChrome(oc, b.tabID)
		return
	}
	if b.attachTab {
		b.attachTab = false
		closeCDPTab(b.port, b.tabID)
		ownerChromeMu.Lock()
		if ordinadorAttachUsers[b.attachOwner]--; ordinadorAttachUsers[b.attachOwner] <= 0 {
			delete(ordinadorAttachUsers, b.attachOwner)
		}
		ownerChromeMu.Unlock()
	}
	if b.launched && b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
		_, _ = b.cmd.Process.Wait()
	}
}

// CloseBrowser tanca el navegador de l'agent si és obert.
func CloseBrowser() {
	browserMu.Lock()
	all := make([]*Browser, 0, len(browserSessions)+1)
	if browserInst != nil {
		all = append(all, browserInst)
	}
	for _, b := range browserSessions {
		all = append(all, b)
	}
	browserMu.Unlock()
	for _, b := range all {
		b.Close()
	}
}

// CloseBrowserFor releases only the owning session's browser.
func CloseBrowserFor(scope string) {
	ForgetBrowserSites(scope)
	browserMu.Lock()
	b := browserSessions[scope]
	if scope == "" {
		b = browserInst
	}
	browserMu.Unlock()
	if b != nil {
		b.Close()
	}
}

// ---- accions ----

type pageLoadError string

func (e pageLoadError) Error() string { return "browser: " + string(e) }

// Navigate obre una URL i espera que carregui.
func (b *Browser) Navigate(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("browser: cal una URL http(s) completa")
	}
	res, err := b.call("Page.navigate", map[string]any{"url": u.String()})
	if err != nil {
		return err
	}
	// CDP can successfully execute Page.navigate and show a network error
	// page. Do not treat its readyState or screenshot as the requested app.
	var nav struct {
		ErrorText  string
		IsDownload bool
	}
	if err := json.Unmarshal(res, &nav); err != nil {
		return err
	}
	if nav.ErrorText != "" && !nav.IsDownload {
		return pageLoadError(nav.ErrorText)
	}
	b.mu.Lock()
	b.lastURL = u.String()
	b.mu.Unlock()
	return b.esperaCarrega()
}

// esperaCarrega espera document.readyState == complete (amb topall) i un
// respir perquè les SPA pintin.
func (b *Browser) esperaCarrega() error {
	dl := time.Now().Add(BrowserTimeout)
	for time.Now().Before(dl) {
		st, err := b.evalString("document.readyState")
		if err == nil && st == "complete" {
			time.Sleep(300 * time.Millisecond)
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return nil // la pàgina va lenta: es llegeix el que hi hagi
}

// jsSnapshot marca els elements interactius amb data-gregal-ref i torna
// l'HTML de la pàgina més la llista d'elements. És l'única «vista» que té
// el model: text llegible + [n] per actuar.
const jsSnapshot = `(() => {
  const sel = 'a[href], button, input, textarea, select, [role=button], [role=link], [role=tab], [role=menuitem], [contenteditable=true], summary';
  const vis = e => { const r = e.getBoundingClientRect(); const s = getComputedStyle(e); return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none'; };
  const els = Array.from(document.querySelectorAll(sel)).filter(vis);
  const items = [];
  let n = 0;
  for (const e of els) {
    if (n >= 80) break;
    n++;
    e.setAttribute('data-gregal-ref', String(n));
    const tag = e.tagName.toLowerCase();
    let text = (e.innerText || e.value || e.getAttribute('aria-label') || e.getAttribute('placeholder') || e.getAttribute('title') || e.getAttribute('alt') || '').trim().replace(/\s+/g, ' ');
    if (text.length > 80) text = text.slice(0, 79) + '…';
    let kind = tag;
    if (tag === 'input') kind = 'input:' + (e.type || 'text');
    if (tag === 'a') { const h = e.getAttribute('href') || ''; if (h && !h.startsWith('#') && !h.startsWith('javascript')) { try { text += '  → ' + new URL(h, location.href).href; } catch (x) {} } }
    items.push('[' + n + '] ' + kind + (text ? ' ' + JSON.stringify(text) : ''));
  }
  return JSON.stringify({ title: document.title, url: location.href, html: document.documentElement.outerHTML, items });
})()`

// Snapshot llegeix la pàgina: capçalera, contingut principal en markdown
// i elements interactius numerats.
func (b *Browser) Snapshot(o WebFetchOpts) (string, error) {
	raw, err := b.evalString(jsSnapshot)
	if err != nil {
		return "", err
	}
	var snap struct {
		Title string   `json:"title"`
		URL   string   `json:"url"`
		HTML  string   `json:"html"`
		Items []string `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return "", fmt.Errorf("browser: lectura il·legible: %v", err)
	}
	b.mu.Lock()
	b.refs = map[int]string{}
	for i := range snap.Items {
		b.refs[i+1] = fmt.Sprintf("[data-gregal-ref=%q]", fmt.Sprint(i+1))
	}
	b.mu.Unlock()
	if o.MaxChars <= 0 || o.MaxChars > 30000 {
		o.MaxChars = MaxOutputChars
	}
	base, _ := url.Parse(snap.URL)
	var body string
	whole := false
	if o.Raw {
		body = htmlToText(snap.HTML)
		whole = true
	} else {
		doc := ReadableHTML(snap.HTML, base)
		body = doc.Markdown
		whole = doc.Whole
	}
	p := &pagina{URL: snap.URL, Title: snap.Title, Body: body, Words: comptaParaules(body), Whole: whole}
	out := p.render(WebFetchOpts{MaxChars: o.MaxChars, Find: o.Find})
	// Una comprovació anti-robots no és la pàgina: sense l'avís, l'agent la
	// llegia com a contingut i hi tornava.
	if nota := NotaAntiRobots(snap.Title, hostDe(snap.URL)); nota != "" {
		out = nota + "\n\n" + out
	}
	if len(snap.Items) > 0 {
		var it strings.Builder
		it.WriteString("\n\nElements interactius (usa el número amb click/type):\n")
		for _, s := range snap.Items {
			it.WriteString(s + "\n")
		}
		out += truncate(it.String(), 6000)
	}
	return out, nil
}

// resolTarget converteix [n], un selector CSS o un text visible en un
// selector que la pàgina entén (amb el text es marca l'element).
func (b *Browser) resolTarget(target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "", fmt.Errorf("browser: cal ref, selector o text")
	}
	var n int
	if _, err := fmt.Sscanf(strings.Trim(target, "[]"), "%d", &n); err == nil && fmt.Sprint(n) == strings.Trim(target, "[]") {
		b.mu.Lock()
		sel, ok := b.refs[n]
		b.mu.Unlock()
		if !ok {
			return "", fmt.Errorf("browser: no hi ha cap element [%d]: llegeix la pàgina primer (read)", n)
		}
		return sel, nil
	}
	// Selector CSS vàlid?
	okSel, _ := b.evalString(fmt.Sprintf(`(() => { try { return document.querySelector(%s) ? "1" : "0"; } catch (e) { return "x"; } })()`, jsonStr(target)))
	if okSel == "1" {
		return target, nil
	}
	// Text visible (botó, enllaç, etiqueta): es marca amb data-gregal-ref=text.
	found, _ := b.evalString(fmt.Sprintf(`(() => {
	  const t = %s.toLowerCase();
	  const sel = 'a, button, input, textarea, select, label, [role=button], [role=link], [role=tab], [role=menuitem], summary, li, span, div';
	  const vis = e => { const r = e.getBoundingClientRect(); return r.width > 0 && r.height > 0; };
	  let best = null;
	  for (const e of document.querySelectorAll(sel)) {
	    if (!vis(e)) continue;
	    const txt = ((e.innerText || e.value || e.getAttribute('aria-label') || e.getAttribute('placeholder') || '') + '').trim().toLowerCase();
	    if (!txt) continue;
	    if (txt === t) { best = e; break; }
	    if (!best && txt.includes(t) && txt.length < t.length + 40) best = e;
	  }
	  if (!best) return "";
	  if (best.tagName === 'LABEL' && best.control) best = best.control;
	  best.setAttribute('data-gregal-ref', 'text');
	  return "1";
	})()`, jsonStr(target)))
	if found == "1" {
		return `[data-gregal-ref="text"]`, nil
	}
	return "", fmt.Errorf("browser: no trobo %q (ni ref, ni selector, ni text visible). Fes read i usa un [n]", target)
}

func jsonStr(s string) string {
	raw, _ := json.Marshal(s)
	return string(raw)
}

// Click fa clic a un element (scroll + click per JS + esdeveniment real).
func (b *Browser) Click(target string) (string, error) {
	sel, err := b.resolTarget(target)
	if err != nil {
		return "", err
	}
	res, err := b.evalString(fmt.Sprintf(`(() => {
	  const e = document.querySelector(%s);
	  if (!e) return "no hi és";
	  e.scrollIntoView({block: 'center', behavior: 'instant'});
	  const r = e.getBoundingClientRect();
	  const control = e.closest('button,a,[role=button],input[type=submit],input[type=button]') || e;
	  const caption = control.matches('input[type=submit],input[type=button]') ? control.value : '';
	  return JSON.stringify({x: r.left + r.width / 2, y: r.top + r.height / 2, l: r.left, t: r.top, w: r.width, h: r.height, tag: e.tagName, text: (control.innerText || caption || control.getAttribute('aria-label') || '').trim().slice(0, 100)});
	})()`, jsonStr(sel)))
	if err != nil {
		return "", err
	}
	var pos struct {
		X, Y       float64
		L, T, W, H float64
		Tag        string
		Text       string
	}
	if json.Unmarshal([]byte(res), &pos) != nil {
		return "", fmt.Errorf("browser: %s", res)
	}
	if needsHandoff(target) || needsHandoff(pos.Text) {
		return "", errPersonalControl
	}
	b.emitComputer(ComputerClick, computerPoint{x: pos.X, y: pos.Y, box: []float64{pos.L, pos.T, pos.W, pos.H}, target: firstNonEmpty(pos.Text, strings.ToLower(pos.Tag))})
	abansURL, _ := b.evalString("location.href")
	for _, tipus := range []string{"mousePressed", "mouseReleased"} {
		if _, err := b.call("Input.dispatchMouseEvent", map[string]any{"type": tipus, "x": pos.X, "y": pos.Y, "button": "left", "clickCount": 1}); err != nil {
			// Recanvi: clic per JS.
			if _, e2 := b.eval(fmt.Sprintf(`document.querySelector(%s).click()`, jsonStr(sel))); e2 != nil {
				return "", err
			}
			break
		}
	}
	time.Sleep(400 * time.Millisecond)
	_ = b.esperaCarrega()
	despres, _ := b.evalString("location.href")
	titol, _ := b.evalString("document.title")
	msg := fmt.Sprintf("clic a %s %q", strings.ToLower(pos.Tag), pos.Text)
	if despres != abansURL {
		msg += " → ara a " + despres
	}
	if titol != "" {
		msg += " · " + titol
	}
	return msg + ". Fes read per veure la pàgina nova.", nil
}

// Type escriu text en un camp (el buida abans) i, si cal, prem Enter.
func (b *Browser) Type(target, text string, enter bool) (string, error) {
	return b.typeSelector(target, text, true, enter)
}

func (b *Browser) typeSelector(target, text string, clear, enter bool) (string, error) {
	sel, err := b.resolTarget(target)
	if err != nil {
		return "", err
	}
	focus, err := b.evalString(fmt.Sprintf(`(() => {
	  const e = document.querySelector(%s);
	  if (!e) throw new Error("no hi és");
	  return (%s).call(e, %t);
	})()`, jsonStr(sel), jsFocusClear, clear))
	if err != nil {
		return "", err
	}
	if err = b.enterField(focus, text, clear, func() {
		if f, ok := b.selectorField(sel); ok {
			b.emitComputer(ComputerType, computerPoint{x: f.X + f.W/2, y: f.Y + f.H/2, box: f.box(), target: f.Label, text: text, secret: f.Secret})
		}
	}, func() (string, error) {
		return b.evalString(fmt.Sprintf(`(%s).call(document.querySelector(%s), %s, %t)`, jsCalendarFill, jsonStr(sel), jsonStr(text), enter))
	}); err != nil {
		return "", err
	}
	if enter {
		if err := b.Press("Enter"); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("escrit %q", truncateInline(text, 60)) + map[bool]string{true: " + Enter", false: ""}[enter], nil
}

// Press prem una tecla o combinació (Enter, Tab, Control+a…).
func (b *Browser) Press(key string) error { return b.pressCombo(key) }

// Screenshot torna una captura PNG com a data URL (per adjuntar al model).
func (b *Browser) Screenshot() (string, error) {
	res, err := b.call("Page.captureScreenshot", map[string]any{"format": "jpeg", "quality": 70})
	if err != nil {
		return "", err
	}
	var r struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(res, &r); err != nil || r.Data == "" {
		return "", fmt.Errorf("browser: captura buida")
	}
	if raw, err := base64.StdEncoding.DecodeString(r.Data); err == nil && len(raw) > MaxImageBytes {
		return "", fmt.Errorf("browser: captura massa gran (%d bytes)", len(raw))
	}
	return "data:image/jpeg;base64," + r.Data, nil
}

// Back torna enrere a l'historial.
func (b *Browser) Back() error {
	if _, err := b.eval("history.back()"); err != nil {
		return err
	}
	time.Sleep(300 * time.Millisecond)
	return b.esperaCarrega()
}

// Eval executa JavaScript arbitrari i torna el resultat (retallat).
func (b *Browser) Eval(js string) (string, error) {
	v, err := b.eval(js)
	if err != nil {
		return "", err
	}
	var s string
	if json.Unmarshal(v, &s) != nil {
		s = string(v)
	}
	if s == "" || s == "null" {
		s = "(sense valor)"
	}
	return truncate(s, MaxOutputChars), nil
}

// On és on som ara (url · títol).
func (b *Browser) On() string {
	u, _ := b.evalString("location.href")
	t, _ := b.evalString("document.title")
	b.mu.Lock()
	b.lastURL = u
	b.mu.Unlock()
	return strings.TrimSpace(u + " · " + t)
}

// BrowserAction executa una acció de l'eina `browser` i torna text (i
// imatges per a screenshot). És l'entrada que fa servir l'agent.
//
// Cada acció té un topall dur (BrowserActionTimeout): el navegador és una
// eina viva (Chrome + CDP) i una acció que no torna bloqueja el pas sencer.
// Sense això, un «read» contra una pàgina que no carrega deixa el torn
// penjat fins que algú el mati (mesurat: 15 min d'espera silenciosa).
const BrowserActionTimeout = 60 * time.Second

func BrowserAction(ctx context.Context, action string, args map[string]any) (string, []string, error) {
	return BrowserActionFor(ctx, "", action, args)
}

// AgentBrowserAction is the model-facing entry point. Read-only callers
// without an interactive reviewer can only perform an already permitted read.
func AgentBrowserAction(ctx context.Context, scope, action string, args map[string]any) (string, []string, error) {
	r, ok := ctx.Value(browserReviewKey{}).(BrowserReview)
	if !ok {
		r = ReviewBrowser(scope, args, false)
		if r.Decision != "allow" || !BrowserCallSegura(args) {
			return "", nil, fmt.Errorf("browser: this action needs approval in a live conversation")
		}
		ctx = r.WithContext(ctx)
	}
	return BrowserActionFor(ctx, scope, action, args)
}

func BrowserActionFor(ctx context.Context, scope, action string, args map[string]any) (string, []string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	a := browserArgs(args)
	if a == nil {
		a = browserArgs{}
	}
	action = strings.ToLower(strings.TrimSpace(action))
	noteLiveScope(scope)
	// La persona té el control (B3): l'agent espera, no actua ni captura.
	if err := waitBrowserControl(ctx, scope); err != nil {
		return "", nil, err
	}
	if r, reviewed := ctx.Value(browserReviewKey{}).(BrowserReview); reviewed {
		if err := r.validate(ReviewBrowser(scope, a, r.autonomous)); err != nil {
			return "", nil, err
		}
	}
	if action == "close" {
		CloseBrowserFor(scope)
		return "navegador tancat", nil, nil
	}
	if a.str("action") == "" {
		a["action"] = action
	}
	args = a
	// Topall dur per acció: l'arrencada del navegador (fins a ~15 s) corre
	// fora; les accions sobre la pàgina queden limitades. El context del
	// torn (cancel·lat amb /stop) també talla aquí. Un lot té més marge.
	limit := BrowserActionTimeout
	switch action {
	case "batch":
		limit += time.Duration(len(batchSteps(args))) * 15 * time.Second
	case "handoff", "ask_user":
		// L'usuari treballa: el topall és el seu temps, no el d'una acció.
		limit += handoffWait(a)
	}
	actx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	ctx = actx
	b, grant, out, imgs, retry, err := browserRun(ctx, scope, action, a)
	// El panell de l'app d'escriptori ha desaparegut (la finestra s'ha
	// recarregat o ha passat de Codi a Vents: el webview és nou) i cap ordre
	// no ha arribat a la pàgina: es torna a obrir el panell i es repeteix un
	// cop. Abans l'acció fallava amb «the app browser pane was closed», el
	// panell nou es quedava en blanc i el model sovint ho deixava córrer.
	if retry && ctx.Err() == nil {
		b, grant, out, imgs, _, err = browserRun(ctx, scope, action, a)
	}
	if err == nil {
		if grant != "" {
			allowSite(browserSiteScope{session: scope, chrome: b.mode == BrowserModeChrome}, grant)
		}
		if n := b.takeNote(); n != "" {
			out = "Note: " + n + "\n\n" + out
		}
		// El torn ensenya al fil el que ha fet (browser_turnshots.go).
		noteTurnShot(ctx, b, action, imgs)
	}
	return out, imgs, err
}

// browserRun obre (o reprèn) el navegador de scope i hi fa l'acció. retry
// diu que ha fallat perquè el panell de l'app ja no hi era abans que cap
// ordre arribés a la pàgina: repetir-la és segur.
func browserRun(ctx context.Context, scope, action string, a browserArgs) (b *Browser, grant string, out string, imgs []string, retry bool, err error) {
	want := wantFromArgs(scope, a)
	approved, reviewed := ctx.Value(browserReviewKey{}).(BrowserReview)
	if reviewed && approved.site.chrome != (want == BrowserModeChrome) {
		return nil, "", "", nil, false, errBrowserDestinationChanged
	}
	b, err = GetBrowserWant(scope, want)
	if err != nil {
		return nil, "", "", nil, false, err
	}
	// El context del pas viu al browser: totes les crides CDP posteriors
	// (navigate, read, click…) queden limitades pel topall del pas.
	b.mu.Lock()
	if b.actx != nil {
		b.mu.Unlock()
		return b, "", "", nil, false, fmt.Errorf("browser: another action is still running in this session")
	}
	b.actx = ctx
	b.actScope = scope
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		b.actx = nil
		b.actScope = ""
		b.mu.Unlock()
	}()
	sent, app := appSent(b)
	site := browserSiteScope{session: scope, chrome: b.mode == BrowserModeChrome}
	if reviewed {
		grant, err = b.confirmBrowserReview(approved, site, a)
	} else {
		r := reviewBrowserAt(site, b, b.host(), a, false)
		grant, err = r.grant, r.validate(r)
	}
	if err != nil {
		return b, "", "", nil, false, err
	}
	out, imgs, err = browserDo(b, action, a, false)
	retry = err != nil && app && appPaneLostUntouched(b, sent)
	return b, grant, out, imgs, retry, err
}

// takeNote torna la nota pendent (un sol cop).
func (b *Browser) takeNote() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := b.note
	b.note = ""
	return n
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
