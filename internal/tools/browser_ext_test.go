package tools

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

// fakeExtension fa d'extensió de Chrome: es connecta al backend, saluda i
// respon les ordres amb la pàgina falsa de browser_test.go.
type fakeExtension struct {
	mu   sync.Mutex
	ops  []string
	conn *websocket.Conn
}

func (fe *fakeExtension) send(v any) {
	fe.mu.Lock()
	defer fe.mu.Unlock()
	_ = websocket.JSON.Send(fe.conn, v)
}

func connectFakeExtension(t *testing.T, f *fakeCDP, origin string) (*fakeExtension, func()) {
	t.Helper()
	srv := httptest.NewServer(websocket.Server{Handler: func(ws *websocket.Conn) { ServeBrowserExtension(ws, nil) }})
	cfg, _ := websocket.NewConfig(strings.Replace(srv.URL, "http", "ws", 1)+"/", origin)
	conn, err := websocket.DialConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	fe := &fakeExtension{conn: conn}
	fe.send(map[string]string{"type": "hello", "version": "test"})
	var ready map[string]string
	if err := websocket.JSON.Receive(conn, &ready); err != nil || ready["type"] != "ready" {
		t.Fatalf("hello: %v %v", err, ready)
	}
	go func() {
		for {
			var m struct {
				ID     int            `json:"id"`
				Op     string         `json:"op"`
				Tab    int            `json:"tab"`
				Method string         `json:"method"`
				Params map[string]any `json:"params"`
			}
			if err := websocket.JSON.Receive(conn, &m); err != nil {
				return
			}
			fe.mu.Lock()
			fe.ops = append(fe.ops, m.Op)
			fe.mu.Unlock()
			var res any = map[string]any{}
			switch m.Op {
			case "open":
				res = map[string]any{"tab": 7}
			case "tabs":
				res = []map[string]any{{"id": 7, "title": "Prova", "url": "http://exemple.cat/"}}
			case "cdp":
				res = f.respon(m.Method, m.Params)
			}
			raw, _ := json.Marshal(res)
			fe.send(map[string]any{"id": m.ID, "result": json.RawMessage(raw)})
		}
	}()
	waitFor(t, func() bool { return BrowserExtensionStatus()["connected"] == true })
	return fe, func() {
		_ = conn.Close()
		srv.Close()
		waitFor(t, func() bool { return BrowserExtensionStatus()["connected"] == false })
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for i := 0; i < 100; i++ {
		if ok() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timeout")
}

func TestBrowserUsesTheUsersChromeThroughTheExtension(t *testing.T) {
	CloseBrowser()
	f := newFakeCDP(t)
	defer f.srv.Close()
	const scope = "ext-session"
	defer ForgetBrowserSites(scope)

	// Sense extensió, chrome:true explica què ha de fer l'usuari.
	if _, _, err := BrowserActionFor(context.Background(), scope, "open", map[string]any{"url": "http://exemple.cat/", "chrome": true}); err == nil || !strings.Contains(err.Error(), "not connected") {
		t.Fatalf("sense extensió: %v", err)
	}

	fe, stop := connectFakeExtension(t, f, "chrome-extension://abc")
	defer stop()
	defer CloseBrowser()

	// Al Chrome de l'usuari, fins i tot llegir un lloc nou demana permís (forçat).
	d, reason, force := BrowserGate(scope, map[string]any{"action": "open", "url": "http://exemple.cat/", "chrome": true}, true)
	if d != "ask" || !force || !strings.Contains(reason, "exemple.cat") {
		t.Fatalf("gate: %s %q %v", d, reason, force)
	}
	if _, _, err := BrowserActionFor(context.Background(), scope, "open", map[string]any{"url": "http://exemple.cat/", "chrome": true}); err != nil {
		t.Fatal(err)
	}
	b := sessionBrowser(scope)
	if b == nil || b.Mode() != BrowserModeChrome {
		t.Fatalf("mode: %+v", b)
	}
	// Executat = aprovat: el lloc queda permès, i la sessió es queda al Chrome.
	if d, why, _ := BrowserGate(scope, map[string]any{"action": "click", "target": "Documentació"}, false); d != "allow" {
		t.Log(why)
		t.Fatalf("lloc ja permès: %s", d)
	}
	// Però enviar torna a preguntar sempre.
	if d, _, force := BrowserGate(scope, map[string]any{"action": "click", "target": "Envia"}, true); d != "ask" || !force {
		t.Fatalf("irreversible: %s %v", d, force)
	}
	if out, _, err := BrowserActionFor(context.Background(), scope, "tabs", map[string]any{}); err != nil || !strings.Contains(out, "exemple.cat") {
		t.Fatalf("tabs: %v %q", err, out)
	}
	fe.mu.Lock()
	ops := strings.Join(fe.ops, ",")
	fe.mu.Unlock()
	if !strings.HasPrefix(ops, "open,cdp") || !strings.Contains(ops, "tabs") {
		t.Fatalf("ops: %s", ops)
	}

	// L'usuari prem Atura: l'agent no s'hi torna a enganxar sol.
	fe.send(map[string]any{"event": "stop"})
	waitFor(t, func() bool { return BrowserExtensionStatus()["stopped"] == true })
	if _, _, err := BrowserActionFor(context.Background(), scope, "read", map[string]any{}); err == nil || !strings.Contains(err.Error(), "stopped") {
		t.Fatalf("després d'aturar: %v", err)
	}
}

func TestBrowserGateSeparatesProfilesAndConfirmsEffects(t *testing.T) {
	const scope = "browser-profile-test"
	defer ForgetBrowserSites(scope)
	local := browserSiteScope{session: scope}
	signed := browserSiteScope{session: scope, chrome: true}
	allowSite(local, "example.org")
	if siteAllowed(signed, "example.org") {
		t.Fatal("Gregal granted Chrome access")
	}
	for _, args := range []map[string]any{
		{"action": "open", "url": "https://example.org/", "chrome": true},
		{"action": "read", "chrome": true},
		{"action": "read", "chrome": "true"},
	} {
		if d, _, force := BrowserGate(scope, args, true); d != "ask" || !force {
			t.Fatalf("Chrome: %v", args)
		}
	}
	allowSite(signed, "example.org")
	for _, act := range []map[string]any{
		{"action": "click", "x": 40, "y": 60},
		{"action": "press", "key": "Ctrl+Enter"},
		{"action": "key", "text": "Return"},
		{"action": "type", "submit": true, "text": "send"},
		{"action": "fill", "enter": true, "text": "send"},
		{"action": "upload", "path": "/tmp/doc"},
		{"action": "js", "js": "document.title"},
		{"action": "eval", "js": "document.title"},
	} {
		lot := func(url string) map[string]any {
			return map[string]any{"action": "batch", "chrome": false, "steps": []any{
				map[string]any{"action": "open", "url": url}, act,
			}}
		}
		if d, why, force := BrowserGate(scope, lot("https://example.org"), true); d != "ask" || !force || !strings.Contains(why, "example.org") {
			t.Fatalf("unconfirmed %v: %s %s", act, d, why)
		}
		if d, why, _ := BrowserGate(scope, lot("http://127.0.0.1:8080"), false); d != "allow" {
			t.Fatalf("local %v: %s %s", act, d, why)
		}
	}
	CloseBrowserFor(scope)
	if siteAllowed(signed, "example.org") || siteAllowed(local, "example.org") {
		t.Fatal("permission survived browser close")
	}
}

func TestBrowserReviewRejectsStaleAndUnboundActions(t *testing.T) {
	const scope = "review-destination"
	defer ForgetBrowserSites(scope)
	site := browserSiteScope{session: scope, chrome: true}
	args := browserArgs{"action": "upload", "target": "e3", "path": "local.txt"}
	r := reviewBrowserAt(site, nil, "store.example.org", args, false)
	if r.Decision != "ask" || !r.Force || r.validate(r) != nil {
		t.Fatal("expected a single reviewed upload")
	}
	for _, moved := range []BrowserReview{
		reviewBrowserAt(site, nil, "other.example.org", args, false),
		reviewBrowserAt(browserSiteScope{session: scope}, nil, "store.example.org", args, false),
		reviewBrowserAt(browserSiteScope{session: "second", chrome: true}, nil, "store.example.org", args, false),
		reviewBrowserAt(site, nil, "store.example.org", browserArgs{"action": "click", "target": "Send"}, false),
	} {
		if r.validate(moved) != errBrowserDestinationChanged {
			t.Errorf("stale approval allowed for %+v", moved)
		}
	}
	if _, _, err := AgentBrowserAction(t.Context(), scope, "upload", args); err == nil || !strings.Contains(err.Error(), "approval") {
		t.Fatalf("unreviewed upload reached the browser: %v", err)
	}
	standalone := reviewBrowserAt(site, nil, "store.example.org", browserArgs{"action": "read"}, false)
	if standalone.grant == "" || standalone.ThisAction().grant != "" {
		t.Fatal("a rule confirmation would grant permission for the entire site")
	}
}

func TestBrowserSingleApprovalGrantsNoSite(t *testing.T) {
	const scope = "one-time-browser"
	defer ForgetBrowserSites(scope)
	site := browserSiteScope{session: scope, chrome: true}
	for _, args := range []browserArgs{
		{"action": "click", "target": "Send"},
		{"action": "dialog", "accept": true},
		{"action": "upload", "path": "receipt.pdf"},
		{"action": "press", "key": "Enter"},
		{"action": "eval", "js": "document.title"},
		{"action": "batch", "steps": []any{
			map[string]any{"action": "open", "url": "https://one.example.org"},
			map[string]any{"action": "open", "url": "https://two.example.org"},
		}},
	} {
		if d, why, forced, grant := checkBrowserAction(site, nil, "example.org", args, false); d != "ask" || !forced || grant != "" {
			t.Errorf("%s would grant site access (%s, %q, %q)", args.str("action"), d, why, grant)
		}
	}
	if d, _, forced, grant := checkBrowserAction(site, nil, "example.org", browserArgs{"action": "read"}, false); d != "ask" || !forced || grant != "example.org" {
		t.Fatal("ordinary single-site permission missing")
	}
}

func TestBrowserPersonalActionsRequireHandoff(t *testing.T) {
	const scope = "browser-personal-action-test"
	defer ForgetBrowserSites(scope)
	allowSite(browserSiteScope{session: scope}, "example.org")
	for _, name := range []string{"Send money", "Change account password", "Confirm bank transfer",
		"Canviar la contrasenya", "Confirma la transferència", "Enviar dinero", "Guardar nueva contraseña"} {
		click := map[string]any{"action": "click", "target": name}
		batch := map[string]any{"action": "batch", "steps": []any{
			map[string]any{"action": "open", "url": "https://example.org"},
			map[string]any{"action": "click", "target": "Pay now"}, click,
		}}
		for _, args := range []map[string]any{click, batch} {
			if d, why, _ := BrowserGate(scope, args, true); d != "deny" || !strings.Contains(why, "handoff") {
				t.Fatalf("manual action %q: %s (%s)", name, d, why)
			}
		}
	}
	for _, name := range []string{"Transfer files", "Send message", "Password help", "Read how to change password", "Inici", "Transferències"} {
		if needsHandoff(name) {
			t.Errorf("ordinary action mistaken for handoff: %q", name)
		}
	}
	if d, _, force := BrowserGate(scope, map[string]any{"action": "click", "target": "Grant access"}, true); d != "ask" || !force {
		t.Fatal("grant of access did not ask for confirmation")
	}
}

func TestBrowserGateGregalProfile(t *testing.T) {
	ambNavegadorFals(t)
	const scope = ""
	defer ForgetBrowserSites(scope)
	// Llegir amb el perfil propi no demana res.
	if d, _, _ := BrowserGate(scope, map[string]any{"action": "open", "url": "https://botiga.cat/"}, false); d != "allow" {
		t.Fatalf("open: %s", d)
	}
	// Actuar en un lloc nou sí, però no forçat; en autònom passa.
	lot := map[string]any{"action": "batch", "steps": []any{
		map[string]any{"action": "open", "url": "https://botiga.cat/"},
		map[string]any{"action": "type", "target": "e3", "text": "x"},
	}}
	if d, reason, force := BrowserGate(scope, lot, false); d != "ask" || force || !strings.Contains(reason, "botiga.cat") {
		t.Fatalf("lot: %s %q %v", d, reason, force)
	}
	if d, _, _ := BrowserGate(scope, lot, true); d != "allow" {
		t.Fatalf("autònom: %s", d)
	}
	// localhost no demana permís de lloc.
	if d, _, _ := BrowserGate(scope, map[string]any{"action": "batch", "steps": []any{
		map[string]any{"action": "open", "url": "http://localhost:3000/"},
		map[string]any{"action": "click", "target": "e1"},
	}}, false); d != "allow" {
		t.Fatalf("localhost: %s", d)
	}
	for _, name := range []string{"Envia la comanda", "Pay now", "Esborra el compte", "Confirmar compra", "Delete"} {
		if !IrreversibleName(name) {
			t.Errorf("%q és irreversible", name)
		}
	}
	for _, name := range []string{"Inici", "Orders", "Postres", "Sign in", "Cerca", "Següent"} {
		if IrreversibleName(name) {
			t.Errorf("%q no és irreversible", name)
		}
	}
}

func TestVisualProjectBrowserViewRequiresReviewedLocalSession(t *testing.T) {
	id := t.Name()
	b := &Browser{lastURL: "http://localhost:3000/page"}
	browserMu.Lock()
	browserSessions[id] = b
	browserMu.Unlock()
	t.Cleanup(func() { browserMu.Lock(); delete(browserSessions, id); browserMu.Unlock() })
	ctx := t.Context()
	r := BrowserReview{site: browserSiteScope{session: id}, hosts: "127.0.0.1\x00localhost", Decision: "allow"}
	if ProjectBrowserView(ctx) || !ProjectBrowserView(r.WithContext(ctx)) {
		t.Fatal("missing destination binding")
	}
	for _, bad := range []BrowserReview{
		{site: browserSiteScope{session: id, chrome: true}, hosts: "localhost", Decision: "allow"},
		{site: r.site, hosts: "localhost\x00external.test", Decision: "allow"},
		{site: r.site, hosts: "localhost", Decision: "deny"},
		{site: r.site},
		{site: browserSiteScope{session: "other"}, hosts: "localhost", Decision: "allow"},
	} {
		if ProjectBrowserView(bad.WithContext(ctx)) {
			t.Fatal("accepted unscoped profile")
		}
	}
	b.ax = &axState{url: b.lastURL}
	b.lastURL = "https://external.test"
	if ProjectBrowserView(r.WithContext(ctx)) {
		t.Fatal("retained redirected page")
	}
}
