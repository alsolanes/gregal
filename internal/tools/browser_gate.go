package tools

// Permís del navegador per lloc, com Claude in Chrome i l'agent de ChatGPT:
//
//   - la primera acció sobre un lloc nou (clicar, escriure, triar…) demana
//     permís; un cop aprovada, la resta d'accions d'aquell lloc passen soles
//     durant la sessió. Llegir amb el perfil propi del gregal no en demana;
//     amb el Chrome de l'usuari (les seves sessions), fins i tot llegir un
//     lloc nou en demana.
//   - una acció irreversible (enviar, pagar, comprar, esborrar, publicar,
//     confirmar…) pregunta SEMPRE, també amb aprovació automàtica.
//   - les contrasenyes, targetes i codis d'un sol ús no s'escriuen mai
//     (browser_ax.go, jsCredential): ho fa la persona.
//
// localhost i 127.0.0.1 (les apps que l'usuari desenvolupa) no demanen
// permís de lloc.
//
// Amb el perfil propi del gregal, el permís de lloc és una aprovació normal
// (l'aprovació automàtica i el mode autònom la passen: les tasques de fons no
// es queden penjades). Amb el Chrome de l'usuari i en les irreversibles és
// forçada.

import (
	"context"
	"errors"
	"net"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// A site allowed in Gregal's isolated browser does not grant access
// to the same site in the user's signed-in Chrome profile.
type browserSiteScope struct {
	session string
	chrome  bool
}

var (
	sitesMu sync.Mutex
	sites   = map[browserSiteScope]map[string]bool{}
)

// allowSite deixa actuar a host durant la sessió.
func allowSite(scope browserSiteScope, host string) {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return
	}
	sitesMu.Lock()
	defer sitesMu.Unlock()
	if sites[scope] == nil {
		sites[scope] = map[string]bool{}
	}
	sites[scope][host] = true
}

func siteAllowed(scope browserSiteScope, host string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if !scope.chrome && (host == "" || loopbackHost(host)) {
		return true
	}
	sitesMu.Lock()
	defer sitesMu.Unlock()
	return sites[scope][host]
}

// ForgetBrowserSites oblida els llocs permesos (sessió nova o tancada).
func ForgetBrowserSites(scope string) {
	sitesMu.Lock()
	delete(sites, browserSiteScope{session: scope})
	delete(sites, browserSiteScope{session: scope, chrome: true})
	sitesMu.Unlock()
}

func loopbackHost(h string) bool {
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(h, "[]"))
	return ip != nil && ip.IsLoopback()
}

func hostOf(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// host és el lloc on és ara la pàgina (de la memòria; sense CDP si pot).
func (b *Browser) host() string {
	b.mu.Lock()
	u := ""
	if b.ax != nil {
		u = b.ax.url
	}
	if u == "" {
		u = b.lastURL
	}
	b.mu.Unlock()
	if u == "" && b.t != nil {
		u, _ = b.evalString("location.href")
	}
	return hostOf(u)
}

// callHosts són els llocs que toca una crida: on és ara i on va (open).
func callHosts(current string, args map[string]any) []string {
	steps := []map[string]any{args}
	if strings.EqualFold(browserArgs(args).str("action"), "batch") {
		steps = batchSteps(args)
	}
	var out []string
	add := func(h string) {
		if h == "" {
			return
		}
		for _, x := range out {
			if x == h {
				return
			}
		}
		out = append(out, h)
	}
	cur := current
	for _, s := range steps {
		a := browserArgs(s)
		switch strings.ToLower(a.str("action")) {
		case "open", "goto", "navigate", "tab_new":
			cur = browserDestination(a)
		}
		add(cur)
	}
	return out
}

func browserDestination(a browserArgs) string {
	raw := a.str("url")
	if strings.HasPrefix(raw, "project:") {
		// windSiteChecks.prepare resolves these to a local, temporary server.
		return "127.0.0.1"
	}
	return hostOf(raw)
}

// irreversibleRe: noms de botons i enllaços que fan alguna cosa que no es
// desfà. Millor preguntar de més que pagar sense voler.
var irreversibleRe = regexp.MustCompile(`(?i)(^|[^\pL])(send|submit|pay|pay now|buy|purchase|order now|place order|complete order|complete purchase|confirm|delete|remove|erase|publish|post|tweet|reply|transfer|withdraw|unsubscribe|book now|reserve|sign and|accept and|enviar|envia|envieu|pagar|paga|comprar|compra|confirmar|confirma|eliminar|elimina|esborrar|esborra|suprimir|suprimeix|publicar|publica|transferir|transfereix|reservar|reserva|tramitar|tramita|finalitzar|finalizar|borrar|darse de baja|donar-se de baixa)($|[^\pL])`)

// A human needs to operate these controls personally. Recognize explicit
// action labels, not arbitrary page text, search terms or documentation.
var personalControl = regexp.MustCompile(`(?i)^(?:` +
	`(?:change|set|save|reset|update) (?:(?:my|your|the|new|account) )*password|` +
	`(?:canvia|canviar|desa|restableix|restablir|actualitza|cambia|cambiar|guardar|restablecer|actualizar) (?:(?:la|una|teva|meva|nueva|nova|mi|tu) )*(?:contrasenya|contraseña)|` +
	`(?:send|transfer|wire) (?:money|funds)|(?:confirm|submit|authorize) (?:a |the )?(?:bank |wire )?transfer|` +
	`(?:transfereix|transferir|envia|enviar|envía) (?:diners|dinero|fons|fondos)|(?:confirma|confirmar|autoritza|autorizar) (?:la )?transfer[eè]ncia` +
	`)(?:$|[^\pL])`)

var errPersonalControl = errors.New("browser: the user must complete a password change or money transfer personally. Use action handoff and wait for them. Do not retry with another input method")

func needsHandoff(label string) bool {
	return personalControl.MatchString(strings.Join(strings.Fields(label), " "))
}

func hasPersonalClick(b *Browser, steps []map[string]any) bool {
	for _, step := range steps {
		a := browserArgs(step)
		switch strings.ToLower(a.str("action")) {
		case "open", "goto", "navigate", "tab_new", "back", "forward", "tab_select", "tab_close":
			b = nil // refs are local to the old document
		case "click":
			if needsHandoff(a.target()) {
				return true
			}
			if b != nil {
				if _, label, ok := b.RefInfo(a.target()); ok && needsHandoff(label) {
					return true
				}
			}
		}
	}
	return false
}

var grantsAccess = regexp.MustCompile(`(?i)^(?:grant access|allow access|give access|authorize app|accept permissions|concedeix accés|dona accés|permet l.accés|autoritza l.aplicació|conceder acceso|permitir acceso|autorizar aplicación)(?:$|[^\pL])`)

// IrreversibleName diu si el nom d'un botó o enllaç sembla irreversible.
func IrreversibleName(name string) bool {
	name = strings.TrimSpace(name)
	return irreversibleRe.MatchString(name) || grantsAccess.MatchString(name)
}

// sessionBrowser és el navegador obert d'una sessió (nil si no n'hi ha).
func sessionBrowser(scope string) *Browser {
	browserMu.Lock()
	defer browserMu.Unlock()
	if scope == "" {
		return browserInst
	}
	return browserSessions[scope]
}

// wantFromArgs tria on va la crida: chrome:true/false mana; si no, el
// Chrome de l'usuari es manté mentre la sessió hi treballi; si no, el config.
func wantFromArgs(scope string, a browserArgs) string {
	eff := EffectiveBrowserMode()
	if a.has("chrome") {
		if a.boolean("chrome") {
			return BrowserModeChrome
		}
		if eff == BrowserModeChrome {
			return chooseBrowserMode(BrowserModeAuto, false, browserAppBridge() != "")
		}
		return eff
	}
	// També si ha mort (l'usuari ha aturat): no es canvia en silenci al
	// navegador propi; la crida falla i l'agent ho ha de preguntar.
	if b := sessionBrowser(scope); b != nil && b.want == BrowserModeChrome {
		return BrowserModeChrome
	}
	return eff
}

// BrowserGate decideix el permís d'una crida browser abans d'executar-la.
// decision: "allow", "ask" o "deny"; force: preguntar encara que hi hagi
// aprovació automàtica o un «recorda-ho» (accions irreversibles).
// autonomous relaxa el permís de lloc al perfil propi del gregal (mai al
// Chrome de l'usuari ni les accions irreversibles).
func BrowserGate(scope string, args map[string]any, autonomous bool) (decision, reason string, force bool) {
	r := ReviewBrowser(scope, args, autonomous)
	return r.Decision, r.Reason, r.Force
}

// BrowserReview travels with a single proposed tool call. Neither a model
// argument nor a site grant can replace it after the decision has been made.
type BrowserReview struct {
	Decision, Reason string
	Force            bool
	site             browserSiteScope
	hosts, grant     string
	autonomous       bool
}

type browserReviewKey struct{}

func (r BrowserReview) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, browserReviewKey{}, r)
}

// ProjectBrowserView only admits a reviewed local page in Gregal's
// own browser to the durable coding gallery. Check the actual destination
// as well as the approved hosts, so a redirect cannot opt itself in.
func ProjectBrowserView(ctx context.Context) bool {
	r, ok := ctx.Value(browserReviewKey{}).(BrowserReview)
	if !ok || r.site.chrome || r.hosts == "" || (r.Decision != "allow" && r.Decision != "ask") {
		return false
	}
	b := sessionBrowser(r.site.session)
	if b == nil || b.mode == BrowserModeChrome {
		return false
	}
	if !b.localProjectView() {
		return false
	}
	for _, h := range strings.Split(r.hosts, "\x00") {
		if !loopbackHost(h) {
			return false
		}
	}
	return true
}

func (b *Browser) localProjectView() bool {
	// A screenshot refreshes lastURL, while the accessibility snapshot
	// can still name the previous document. Fail closed on disagreement
	// about locality, including a stale snapshot after a redirect.
	b.mu.Lock()
	last, snapshot := b.lastURL, ""
	if b.ax != nil {
		snapshot = b.ax.url
	}
	b.mu.Unlock()
	if last == "" && snapshot == "" || last != "" && !loopbackHost(hostOf(last)) || snapshot != "" && !loopbackHost(hostOf(snapshot)) {
		return false
	}
	return true
}

// ThisAction removes any reusable grant when the prompt was about a rule
// or a specific effect, even if a site prompt would also have been needed.
func (r BrowserReview) ThisAction() BrowserReview {
	r.grant = ""
	return r
}

func ReviewBrowser(scope string, args map[string]any, autonomous bool) BrowserReview {
	a := browserArgs(args)
	chrome := wantFromArgs(scope, a) == BrowserModeChrome
	// An approval cannot grant access to another account's supervised browser.
	// Keep the check at attach time too. Closing our own tab remains possible.
	if scope != "" && !strings.EqualFold(a.str("action"), "close") && ordinadorAttachAddr() != "" && attachAllowed(scope) != nil {
		return BrowserReview{
			Decision: "deny", site: browserSiteScope{session: scope, chrome: chrome},
			Reason: "browser: the supervised browser is unavailable to this account. Do not retry or request a login. For a local project page, use screenshot with target page if allowed.",
		}
	}
	b := sessionBrowser(scope)
	current := ""
	if b != nil && b.alive() && (b.want == BrowserModeChrome) == chrome {
		current = b.host()
	} else {
		b = nil
	}
	return reviewBrowserAt(browserSiteScope{session: scope, chrome: chrome}, b, current, a, autonomous)
}

// LocalBrowserOnly says why a run nobody watches may not make this call (""
// = it may): it only gets the pages of this computer, in Gregal's own browser.
func LocalBrowserOnly(scope string, args map[string]any) string {
	r := ReviewBrowser(scope, args, true)
	if r.site.chrome {
		return "browser: nobody is watching this run, so the user's own Chrome is off limits"
	}
	steps := []map[string]any{args}
	if strings.EqualFold(browserArgs(args).str("action"), "batch") {
		steps = batchSteps(args)
	}
	hosts := strings.Split(r.hosts, "\x00")
	for _, s := range steps {
		a := browserArgs(s)
		switch strings.ToLower(a.str("action")) {
		case "handoff":
			return "browser: nobody is here to take over; say in your answer what the user has to do"
		case "open", "goto", "navigate", "tab_new":
			hosts = append(hosts, firstNonEmpty(browserDestination(a), "?"))
		}
	}
	for _, h := range hosts {
		if h != "" && !loopbackHost(h) {
			return "browser: in this run it only opens local pages (http://localhost:PORT); for other sites use web_fetch or web_search"
		}
	}
	return ""
}

func reviewBrowserAt(site browserSiteScope, b *Browser, current string, args browserArgs, autonomous bool) BrowserReview {
	r := BrowserReview{site: site, hosts: strings.Join(callHosts(current, args), "\x00"), autonomous: autonomous}
	r.Decision, r.Reason, r.Force, r.grant = checkBrowserAction(site, b, current, args, autonomous)
	return r
}

var errBrowserDestinationChanged = errors.New("browser: page, profile or required permission changed since review. No action taken. Check the current page and request a new decision")

func (r BrowserReview) validate(now BrowserReview) error {
	if now.Decision == "deny" {
		return errPersonalControl
	}
	if r.site != now.site || r.hosts != now.hosts || (r.Decision != "allow" && r.Decision != "ask") {
		return errBrowserDestinationChanged
	}
	if now.Decision == "ask" && (r.Decision != "ask" || r.Reason != now.Reason || r.Force != now.Force) {
		return errBrowserDestinationChanged
	}
	return nil
}

// A tab may have navigated since the last accessibility snapshot or while
// the approval card was open. Drop stale refs before the next decision.
func (b *Browser) liveHost() (string, error) {
	raw, err := b.evalString("location.href")
	if err != nil {
		return "", err
	}
	host := hostOf(raw)
	b.mu.Lock()
	if b.ax != nil && hostOf(b.ax.url) != host {
		b.ax = nil
	}
	b.lastURL = raw
	b.mu.Unlock()
	return host, nil
}

func navigationTarget(action string) bool {
	switch action {
	case "open", "goto", "navigate", "tab_new":
		return true
	}
	return false
}

func (b *Browser) confirmBrowserReview(approved BrowserReview, site browserSiteScope, args browserArgs) (string, error) {
	host := b.host()
	if !navigationTarget(strings.ToLower(args.str("action"))) && (site.chrome || !BrowserCallSegura(args)) {
		var err error
		if host, err = b.liveHost(); err != nil {
			return "", err
		}
	}
	now := reviewBrowserAt(site, b, host, args, approved.autonomous)
	if err := approved.validate(now); err != nil {
		return "", err
	}
	if approved.grant != now.grant {
		return "", nil
	}
	return now.grant, nil
}

// The only reusable grant is the single host named in a site prompt.
// Confirming a specific effect, or a batch across hosts, grants no site.
func checkBrowserAction(site browserSiteScope, b *Browser, current string, args browserArgs, autonomous bool) (decision, reason string, force bool, grant string) {
	chrome := site.chrome
	steps := []map[string]any{args}
	if strings.EqualFold(args.str("action"), "batch") {
		steps = batchSteps(args)
	}
	// Review the whole batch before returning the first ordinary prompt.
	if hasPersonalClick(b, steps) {
		return "deny", errPersonalControl.Error(), false, ""
	}
	if why := browserStepApprovals(b, current, chrome, steps); why != "" {
		return "ask", why, true, ""
	}
	needSite := chrome || !BrowserCallSegura(args)
	if !needSite || (autonomous && !chrome) {
		return "allow", "", false, ""
	}
	hosts := callHosts(current, args)
	for _, h := range hosts {
		if !siteAllowed(site, h) {
			if len(hosts) > 1 {
				return "ask", "browser: review this action across sites (" + strings.Join(hosts, ", ") + ")", true, ""
			}
			if chrome {
				// Les sessions de l'usuari: es pregunta encara que hi hagi
				// aprovació automàtica.
				return "ask", "browser: use your Chrome on " + h + " (once allowed, Gregal can read and act there for this session)", true, h
			}
			return "ask", "browser: act on " + h + " (once allowed, Gregal can click and type there for this session)", false, h
		}
	}
	return "allow", "", false, ""
}

func browserStepApprovals(b *Browser, cur string, chrome bool, steps []map[string]any) string {
	own := !chrome && b.onOwnPreview()
	for _, step := range steps {
		a := browserArgs(step)
		action := strings.ToLower(a.str("action"))
		switch action {
		case "open", "goto", "navigate", "tab_new":
			cur, b, own = browserDestination(a), nil, false
		case "back", "forward", "tab_select", "tab_close":
			cur, b, own = "", nil, false
		}
		if why := lastingEffect(b, action, a); why != "" && !own {
			return why
		}
		if why := browserDestinationApproval(cur, chrome, action, a); why != "" {
			return why
		}
	}
	return ""
}

func browserDestinationApproval(host string, chrome bool, action string, a browserArgs) string {
	if chrome && host == "" && action != "close" {
		return "browser: use your signed-in Chrome without a known destination"
	}
	if !chrome && loopbackHost(host) {
		return ""
	}
	why := browserRemoteEffect(action, a)
	if why == "" {
		return ""
	}
	if host != "" {
		why += " on " + host
	}
	return "browser: " + why + " — confirm it"
}

func irreversibleClick(b *Browser, target string) string {
	if IrreversibleName(target) {
		return target
	}
	if b != nil {
		if _, name, ok := b.RefInfo(target); ok && IrreversibleName(name) {
			return name
		}
	}
	return ""
}

// A site grant covers routine clicks and editing. Submitting, uploading
// and running arbitrary JavaScript need a decision on the actual effect.
func browserRemoteEffect(action string, a browserArgs) string {
	switch action {
	case "click":
		if a.target() == "" && (a.has("x") || a.has("y")) {
			return "click at a screen position without a named control"
		}
	case "type", "fill":
		if a.boolean("enter") || a.boolean("submit") {
			return "submit text"
		}
	case "press", "key":
		combo := strings.ToLower(firstNonEmpty(a.str("key"), a.str("text")))
		for _, key := range strings.Split(combo, "+") {
			switch strings.TrimSpace(key) {
			case "enter", "return", "numpadenter":
				return "press Enter, which may submit a form"
			}
		}
	case "eval", "js":
		return "run JavaScript on the page"
	case "upload":
		return "upload files"
	}
	return ""
}
