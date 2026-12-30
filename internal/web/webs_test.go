package web

import (
	"context"
	"encoding/json"

	"net"
	"net/http"
	"net/http/httptest"
	"net/url"

	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
)

// Un amfitrió de prova amb tres comptes genèrics: anna i bert poden
// publicar (publish.publishers), cesc no. Cap ordinador configurat: les webs
// s'han de servir igualment (l'ordinador aturat no hi intervé).
type websRig struct {
	t     *testing.T
	s     *Server
	h     http.Handler
	srv   *httptest.Server
	toks  map[string]string
	check int // comprovacions fetes (pel marcador)
}

func newWebsRig(t *testing.T, domain string) *websRig {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_PUBLIC_URL", "")
	t.Setenv("GREGAL_PUBLISH_DOMAIN", "")
	t.Setenv("GREGAL_ORDINADORS", "")
	s := hubTestServer(t)
	s.cfg.Publish = config.PublishCfg{Domain: domain, Scheme: "http", Publishers: []string{"anna", "bert"}}
	s.cfg.Users = map[string]config.UserCfg{
		"anna": {Password: HashPassword("clau-anna-01")},
		"bert": {Password: HashPassword("clau-bert-01")},
		"cesc": {Password: HashPassword("clau-cesc-01")},
	}
	s.users = NewUsers(s.cfg, "")
	s.users.path = filepath.Join(t.TempDir(), "tokens.json")
	rig := &websRig{t: t, s: s, h: s.Hub().Handler(), toks: map[string]string{}}
	rig.srv = httptest.NewServer(rig.h)
	t.Cleanup(rig.srv.Close)
	// La comprovació demana l'URL real; aquí qualsevol host va al servidor
	// de prova (com si el DNS comodí apuntés a l'amfitrió).
	addr := rig.srv.Listener.Addr().String()
	old := webCheckDial
	webCheckDial = func(ctx context.Context, network, _ string) (net.Conn, error) {
		rig.check++
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	t.Cleanup(func() { webCheckDial = old })
	for _, u := range []string{"anna", "bert", "cesc"} {
		rec := rig.do("", "POST", "http://gregal.test/api/login", `{"user":"`+u+`","password":"clau-`+u+`-01"}`, nil)
		var out struct{ Token string }
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		if out.Token == "" {
			t.Fatalf("login %s: %d %s", u, rec.Code, rec.Body)
		}
		rig.toks[u] = out.Token
	}
	return rig
}

// do fa una petició al handler complet. target pot portar host propi.
func (r *websRig) do(user, method, target, body string, mod func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:40000"
	if user != "" {
		req.Header.Set("Authorization", "Bearer "+r.toks[user])
	}
	if mod != nil {
		mod(req)
	}
	rec := httptest.NewRecorder()
	r.h.ServeHTTP(rec, req)
	return rec
}

func (r *websRig) api(user, method, path, body string, want int) map[string]any {
	r.t.Helper()
	rec := r.do(user, method, "http://gregal.test"+path, body, nil)
	if rec.Code != want {
		r.t.Fatalf("%s %s %s → %d (vull %d) %s", user, method, path, rec.Code, want, rec.Body)
	}
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out
}

func (r *websRig) publish(user, name, html, vis string, want int) map[string]any {
	r.t.Helper()
	b, _ := json.Marshal(map[string]any{"name": name, "kind": "html", "content": html, "title": name, "visibility": vis})
	return r.api(user, "POST", "/api/webs", string(b), want)
}

func from(ip string, hdr ...string) func(*http.Request) {
	return func(q *http.Request) {
		q.RemoteAddr = net.JoinHostPort(ip, "51000")
		for i := 0; i+1 < len(hdr); i += 2 {
			q.Header.Set(hdr[i], hdr[i+1])
		}
	}
}

func TestWebsPublishByHostAndSecondAccount(t *testing.T) {
	r := newWebsRig(t, "example.org")
	out := r.publish("anna", "aliments", "<h1>Aliments v1</h1>", "public", 200)
	if out["ok"] != true || !strings.Contains(out["receipt"].(string), "aliments.example.org") || !strings.Contains(out["receipt"].(string), "1") {
		t.Fatalf("publicar: %v", out)
	}
	// Per Host, sense token, des d'internet: és pública.
	page := r.do("", "GET", "http://aliments.example.org/", "", from("203.0.113.9"))
	if page.Code != 200 || !strings.Contains(page.Body.String(), "Aliments v1") || page.Header().Get(webVersionHeader) != "1" {
		t.Fatalf("pàgina: %d %s", page.Code, page.Body)
	}
	if csp := page.Header().Get("Content-Security-Policy"); strings.Contains(csp, "sandbox") {
		t.Fatalf("un host propi no necessita sandbox: %q", csp)
	}
	// Per camí, també (sense domini o a la LAN), amb origen opac.
	// La targeta del xat l'encasta: el mateix Gregal sí, una altra web no.
	if p := r.do("", "GET", "http://gregal.test/w/aliments/", "", nil); p.Code != 200 || !strings.Contains(p.Header().Get("Content-Security-Policy"), "sandbox") || !strings.Contains(p.Header().Get("Content-Security-Policy"), "frame-ancestors 'self'") {
		t.Fatalf("/w/: %d %q", p.Code, p.Header().Get("Content-Security-Policy"))
	}
	// Un segon compte no pot prendre ni sobreescriure el nom.
	r.publish("bert", "aliments", "<h1>Bert</h1>", "public", http.StatusConflict)
	r.api("bert", "POST", "/api/webs/aliments/visibility", `{"visibility":"private"}`, 404)
	r.api("bert", "POST", "/api/webs/aliments/undo", ``, 404)
	r.api("bert", "DELETE", "/api/webs/aliments", ``, 404)
	r.api("bert", "POST", "/api/webs/aliments/open", `{"preview":true}`, 404)
	if lst := r.api("bert", "GET", "/api/webs", "", 200); len(lst["sites"].([]any)) != 0 {
		t.Fatalf("bert veu webs de l'anna: %v", lst)
	}
	if p := r.do("", "GET", "http://aliments.example.org/", "", from("203.0.113.9")); !strings.Contains(p.Body.String(), "Aliments v1") {
		t.Fatalf("la web de l'anna ha canviat: %s", p.Body)
	}
	// Sense la capacitat «pot publicar», res.
	r.publish("cesc", "cesc", "<h1>c</h1>", "public", http.StatusForbidden)
	if lst := r.api("cesc", "GET", "/api/webs", "", 200); lst["canPublish"] != false {
		t.Fatalf("cesc: %v", lst)
	}
	// L'administrador la hi pot donar.
	if err := setWebPublisher("cesc", true); err != nil {
		t.Fatal(err)
	}
	r.publish("cesc", "cesc", "<h1>c</h1>", "lan", 200)
}

func TestWebsLANNeverThroughTunnel(t *testing.T) {
	r := newWebsRig(t, "example.org")
	r.publish("anna", "casa", "<p>només a casa</p>", "lan", 200)
	cases := []struct {
		name string
		mod  func(*http.Request)
		want int
	}{
		{"xarxa local", from("192.168.1.20"), 200},
		{"mateixa màquina", from("127.0.0.1"), 200},
		{"ipv6 local", from("fd00::5"), 200},
		{"internet", from("203.0.113.9"), 404},
		{"túnel (cloudflared a la mateixa màquina)", from("127.0.0.1", "Cf-Connecting-Ip", "192.168.1.20", "Cf-Ray", "abc-MAD"), 404},
		{"túnel amb Cdn-Loop", from("127.0.0.1", "Cdn-Loop", "cloudflare"), 404},
		{"proxy local amb client d'internet", from("127.0.0.1", "X-Forwarded-For", "203.0.113.9"), 404},
		{"proxy local amb client local", from("127.0.0.1", "X-Forwarded-For", "192.168.1.30"), 200},
	}
	for _, host := range []string{"casa.lan.example.org", "casa.example.org"} {
		for _, c := range cases {
			if rec := r.do("", "GET", "http://"+host+"/", "", c.mod); rec.Code != c.want {
				t.Errorf("%s %s: %d (vull %d)", host, c.name, rec.Code, c.want)
			}
		}
	}
	if rec := r.do("", "GET", "http://gregal.test/w/casa/", "", from("127.0.0.1", "Cf-Ray", "x")); rec.Code != 404 {
		t.Errorf("/w/ pel túnel: %d", rec.Code)
	}
}

func TestWebsPrivateNeedsOwnerSessionAndVisibilityWithoutRepublish(t *testing.T) {
	r := newWebsRig(t, "example.org")
	r.publish("anna", "diari", "<p>privat</p>", "private", 200)
	r.publish("bert", "bert", "<p>bert</p>", "private", 200)
	if rec := r.do("", "GET", "http://diari.example.org/", "", from("192.168.1.20")); rec.Code != 404 {
		t.Fatalf("privada sense sessió: %d", rec.Code)
	}
	// El bitllet d'un altre compte (o d'una altra web) no obre aquesta.
	bu := r.api("bert", "POST", "/api/webs/bert/open", `{}`, 200)["url"].(string)
	bt := mustQuery(t, bu, webTicketParam)
	if rec := r.do("", "GET", "http://diari.example.org/?"+webTicketParam+"="+bt, "", nil); len(rec.Result().Cookies()) != 0 {
		t.Fatalf("un bitllet d'una altra web ha donat galeta")
	}
	open := r.api("anna", "POST", "/api/webs/diari/open", `{}`, 200)["url"].(string)
	if !strings.HasPrefix(open, "http://diari.example.org/?"+webTicketParam+"=") {
		t.Fatalf("open: %s", open)
	}
	rec := r.do("", "GET", open, "", nil)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/" {
		t.Fatalf("bitllet: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly {
		t.Fatalf("galeta: %+v", cookies)
	}
	withCookie := func(q *http.Request) { q.AddCookie(cookies[0]) }
	if rec := r.do("", "GET", "http://diari.example.org/", "", withCookie); rec.Code != 200 {
		t.Fatalf("amb sessió: %d", rec.Code)
	}
	// Un sol ús.
	if rec := r.do("", "GET", open, "", nil); len(rec.Result().Cookies()) != 0 {
		t.Fatal("el bitllet s'ha pogut fer servir dos cops")
	}
	// La galeta d'aquesta web no obre la d'un altre.
	if rec := r.do("", "GET", "http://bert.example.org/", "", withCookie); rec.Code != 404 {
		t.Fatalf("galeta creuada: %d", rec.Code)
	}
	// Canviar a pública sense tornar a publicar: mateixa versió, ara oberta.
	v := r.api("anna", "POST", "/api/webs/diari/visibility", `{"visibility":"public"}`, 200)
	if v["version"].(float64) != 1 || v["visibility"] != "public" {
		t.Fatalf("visibilitat: %v", v)
	}
	if rec := r.do("", "GET", "http://diari.example.org/", "", from("203.0.113.9")); rec.Code != 200 {
		t.Fatalf("pública: %d", rec.Code)
	}
}

func TestWebsUndoAndFailedCheckKeepsVersion(t *testing.T) {
	r := newWebsRig(t, "example.org")
	r.publish("anna", "forn", `<h1>v1</h1>`, "public", 200)
	r.publish("anna", "forn", `<h1>v2</h1>`, "", 200)
	get := func() string {
		return r.do("", "GET", "http://forn.example.org/", "", from("203.0.113.9")).Body.String()
	}
	if !strings.Contains(get(), "v2") {
		t.Fatal("v2 no és l'activa")
	}
	// Comprovació fallida (enllaç intern trencat): la versió activa no canvia.
	out := r.publish("anna", "forn", `<h1>v3</h1><a href="falta.html">x</a><img src="img/no.png">`, "", 200)
	if out["ok"] != false || !strings.Contains(out["receipt"].(string), "2") {
		t.Fatalf("comprovació: %v", out)
	}
	chk := out["check"].(map[string]any)
	if len(chk["problems"].([]any)) != 2 {
		t.Fatalf("problemes: %v", chk)
	}
	if !strings.Contains(get(), "v2") {
		t.Fatalf("la comprovació fallida ha canviat la web: %s", get())
	}
	site := out["site"].(map[string]any)
	if site["version"].(float64) != 2 || site["state"] != "check_failed" {
		t.Fatalf("estat: %v", site)
	}
	// Desfés: a l'instant, sense comprovar de nou.
	before := r.check
	u := r.api("anna", "POST", "/api/webs/forn/undo", ``, 200)
	if u["version"].(float64) != 1 || !strings.Contains(get(), "v1") || r.check != before {
		t.Fatalf("desfés: %v", u)
	}
	r.api("anna", "POST", "/api/webs/forn/undo", ``, 400)
	// Una que sí passa, amb enllaços interns bons.
	ok := r.publish("anna", "forn", `<link href="estil.css" rel="stylesheet"><a href="#a">a</a><a href="https://example.com/">ext</a><h1>v4</h1>`, "", 200)
	if ok["ok"] != false { // estil.css no hi és (una sola pàgina)
		t.Fatalf("estil.css falta i ha passat: %v", ok)
	}
}

func mustQuery(t *testing.T, raw, key string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query().Get(key)
}

func TestMobileDraftActivation(t *testing.T) {
	r := newWebsRig(t, "example.org")
	r.publish("anna", "forn", "<h1>v1</h1>", "public", 200)
	out := r.api("anna", "POST", "/api/webs", `{"name":"forn","kind":"html","content":"<h1>v2</h1>","preview":true}`, 200)
	site := out["site"].(map[string]any)
	if site["version"] != float64(1) || site["latest"] != float64(2) {
		t.Fatal(site)
	}
	cover := "/api/project-cover/named/forn?version="
	r.api("bert", "GET", cover+"1", "", 404)
	r.api("anna", "GET", cover+"2", "", 404)
	r.api("anna", "GET", cover+"2&preview=true", "", 200)
	r.api("anna", "GET", cover+"1&preview=true", "", 404)
	r.api("bert", "GET", cover+"2&preview=true", "", 404)
	r.api("anna", "GET", cover+"1&history=true", "", 200)
	r.api("anna", "GET", cover+"99&history=true", "", 404)
	r.api("bert", "GET", cover+"1&history=true", "", 404)
	if r.api("anna", "GET", cover+"1", "", 200)["files"].(map[string]any)["index.html"] == nil {
		t.Fatal("missing cover")
	}
	r.api("anna", "POST", "/api/webs/forn/open", `{"preview":true,"version":1}`, 409)
	r.api("anna", "POST", "/api/webs/forn/open", `{"preview":true,"version":2}`, 200)
	r.api("bert", "POST", "/api/webs/forn/activate", `{"version":2}`, 404)
	live := r.api("anna", "POST", "/api/webs/forn/activate", `{"version":2,"visibility":"private"}`, 200)
	if live["ok"] != true || live["site"].(map[string]any)["version"] != float64(2) {
		t.Fatal(live)
	}
}

func TestProjectMemoryAccounts(t *testing.T) {
	r := newWebsRig(t, "example.org")
	const path = "/api/project-memory"
	const read = `{"project":"named:forn"}`
	const write = `{"project":"named:forn","notes":"Astro","revision":0}`
	r.api("anna", "POST", path, write, 200)
	r.api("anna", "POST", path, write, 409)
	if r.api("bert", "POST", path, read, 200)["notes"] != "" {
		t.Fatal("cross-account memory")
	}
	if r.api("anna", "POST", path, read, 200)["notes"] != "Astro" {
		t.Fatal("lost memory")
	}
	r.api("anna", "POST", path, `{"project":"named:forn","notes":"","revision":1}`, 200)
	r.api("anna", "POST", path, write, 409)
	r.api("anna", "POST", path, `{"project":"invalid"}`, 400)
}

func redeemChatTicket(t *testing.T, r *websRig, base, path, link string) *http.Cookie {
	t.Helper()
	redeem := r.do("", "GET", base+link, "", nil)
	cookies := redeem.Result().Cookies()
	if redeem.Code != 302 || len(cookies) != 1 || cookies[0].Path != path || redeem.Header().Get("Location") != path {
		t.Fatal("incorrect redirect or cookie")
	}
	if replay := r.do("", "GET", base+link, "", nil); len(replay.Result().Cookies()) != 0 {
		t.Fatal("ticket replayed")
	}
	return cookies[0]
}

func TestWebsChatOwnerOpensPrivatePreviewWithoutPublishing(t *testing.T) {
	r := newWebsRig(t, "example.org")
	r.publish("anna", "garden", "<h1>Live</h1>", "private", 200)
	r.api("anna", "POST", "/api/webs", `{"name":"garden","kind":"html","content":"<h1>Draft</h1>","preview":true,"visibility":"private"}`, 200)
	const endpoint = "/api/webs/garden/open"
	const base = "http://gregal.test"
	for _, path := range []string{"/w/garden/", "/share/garden/", "/wp/garden/"} {
		isDraft := strings.HasPrefix(path, "/wp/")
		raw, _ := json.Marshal(map[string]any{"chat_path": path, "preview": isDraft})
		r.api("bert", "POST", endpoint, string(raw), 404)
		if got := r.do("", "GET", base+path, "", nil); got.Code != 404 {
			t.Fatal(got.Code)
		}
		auth := r.do("anna", "POST", base+endpoint, string(raw), nil)
		var data struct{ URL string }
		if auth.Code != 200 || auth.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(auth.Body.Bytes(), &data) != nil || !strings.HasPrefix(data.URL, path+"?"+webTicketParam+"=") {
			t.Fatal("missing protected link")
		}
		cookie := redeemChatTicket(t, r, base, path, data.URL)
		page := r.do("", "GET", base+path, "", func(req *http.Request) { req.AddCookie(cookie) })
		want := "Live"
		if isDraft {
			want = "Draft"
		}
		if page.Code != 200 || !strings.Contains(page.Body.String(), want) {
			t.Fatalf("expected %s, got %d", want, page.Code)
		}
		if got := r.do("", "GET", base+path, "", nil); got.Code != 404 {
			t.Fatal("private site became public")
		}
	}
	for _, path := range []string{"//elsewhere.test/", "/wp/other/", "/share/garden/", "/wp/garden/?q=x", "/wp/garden/sub/", "/wp/garden/../"} {
		r.api("anna", "POST", endpoint, `{"preview":true,"chat_path":"`+path+`"}`, 400)
	}
}
