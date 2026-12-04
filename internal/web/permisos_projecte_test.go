package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/agent"
)

// «Sempre» des del mòbil contra un servidor: sobreviu a una conversa nova, a
// una altra sessió del mateix compte i a un reinici (un Server nou que llegeix
// el mateix disc), i només val per al seu projecte.
func TestPermisSempreDelProjecteSobreviu(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	proj := t.TempDir()
	altre := t.TempDir()
	s := remindTestServer(t)
	s.lligaPermisosRecordats()
	s.projecteTorn.Store(&proj)

	sig := agent.Sig("bash", `{"command":"cd app && ./gradlew assembleDebug 2>&1 | tail -20"}`)
	s.remembers.Allow(webRememberScope, sig)
	s.remembers.Clear(webRememberScope) // /api/new, /api/resume

	if !s.remembers.Allowed(webRememberScope, agent.Sig("bash", `{"command":"cd app && ./gradlew assembleDebug --console=plain"}`)) {
		t.Fatal("the project permission must survive a new conversation and match the same command with other arguments")
	}
	if s.remembers.Allowed(webRememberScope, agent.Sig("bash", `{"command":"cd /tmp/altre && ./gradlew assembleDebug"}`)) {
		t.Fatal("a permission given in one folder must not cover another")
	}
	// Reinici: un altre Server amb el mateix directori de dades.
	r := remindTestServer(t)
	r.lligaPermisosRecordats()
	r.projecteTorn.Store(&proj)
	if !r.remembers.Allowed(webRememberScope, sig) {
		t.Fatal("the permission must survive a restart")
	}
	// Un altre projecte no l'hereta.
	r.projecteTorn.Store(&altre)
	if r.remembers.Allowed(webRememberScope, sig) {
		t.Fatal("a permission is only for its own project")
	}
	// Els vents del mateix projecte el veuen (mateix magatzem).
	if !r.permisRecordat(filepath.Join(proj, "."), sig) {
		t.Fatal("winds must see the permission given in Codi for the same folder")
	}
}

// Un «sempre» donat per error s'ha de poder desfer.
func TestPermisosRecordatsLlistaIOblida(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	proj := t.TempDir()
	s := remindTestServer(t)
	s.lligaPermisosRecordats()
	s.projecteTorn.Store(&proj)
	s.remembers.Allow(webRememberScope, agent.Sig("bash", `{"command":"go test ./..."}`))

	q := "/api/permissions/remembered?project=" + url.QueryEscape(proj)
	w := httptest.NewRecorder()
	s.handlePermisosRecordats(w, httptest.NewRequest(http.MethodGet, q, nil))
	var got struct {
		Remembered []map[string]string `json:"remembered"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got.Remembered) != 1 ||
		got.Remembered[0]["tool"] != "bash" || got.Remembered[0]["what"] != "go test" {
		t.Fatalf("GET = %s", w.Body.String())
	}

	w = httptest.NewRecorder()
	s.handlePermisosRecordats(w, httptest.NewRequest(http.MethodDelete, q, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("DELETE = %d %s", w.Code, w.Body.String())
	}
	if s.remembers.Allowed(webRememberScope, agent.Sig("bash", `{"command":"go test ./..."}`)) {
		t.Fatal("forgetting must clear both the project store and the live session")
	}
}

// A Codi, una porta dura no passa mai per un «sempre» recordat, tampoc quan
// la seva signatura és la d'una ordre innocent que sí que s'ha recordat
// («pip install» i «dotnet tool» es recorden pel subcomandament), ni després
// d'un reinici.
func TestPortaDuraNoPassaPerUnSempreRecordat(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	proj := t.TempDir()
	s := remindTestServer(t)
	s.lligaPermisosRecordats()
	s.projecteTorn.Store(&proj)
	bash := func(c string) string {
		raw, _ := json.Marshal(map[string]string{"command": c})
		return string(raw)
	}
	parelles := [][2]string{
		{"pip install requests", "pip install --break-system-packages x"},
		{"dotnet tool list", "dotnet tool install -g dotnet-ef"},
	}
	for _, p := range parelles {
		bona, dura := bash(p[0]), bash(p[1])
		if agent.Sig("bash", bona) != agent.Sig("bash", dura) || s.portaDuraCodi("bash", bona) || !s.portaDuraCodi("bash", dura) {
			t.Fatalf("la prova vol dues ordres amb la mateixa signatura i només la segona porta dura: %q, %q", p[0], p[1])
		}
		s.remembers.Allow(webRememberScope, agent.Sig("bash", bona))
	}
	r := remindTestServer(t) // reinici: només queda el que hi ha al disc
	r.lligaPermisosRecordats()
	r.projecteTorn.Store(&proj)
	for _, srv := range []*Server{s, r} {
		for _, p := range parelles {
			if !srv.recordat(proj, "bash", bash(p[0])) {
				t.Errorf("%q s'ha recordat i ha de passar sola", p[0])
			}
			if srv.recordat(proj, "bash", bash(p[1])) {
				t.Errorf("%q és una porta dura: ha de preguntar encara que %q estigui recordada", p[1], p[0])
			}
		}
	}
}

// Les signatures de bash desades amb el format antic eren més amples (el
// programa pel nom de base, sense la carpeta del cd): un fitxer d'una altra
// versió no es fa servir, es torna a preguntar.
func TestPermisosDUnaAltraVersioNoCompten(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	proj := t.TempDir()
	s := remindTestServer(t)
	s.lligaPermisosRecordats()
	s.projecteTorn.Store(&proj)
	vell := agent.Sig("bash", `{"command":"npm run build"}`)
	nou := agent.Sig("bash", `{"command":"go test ./..."}`)
	for _, cos := range []map[string]any{
		{"projects": map[string][]string{projecteKey(proj): {vell}}},
		{"version": 1, "projects": map[string][]string{projecteKey(proj): {vell}}},
		{"version": permisosVersio + 1, "projects": map[string][]string{projecteKey(proj): {vell}}},
	} {
		raw, _ := json.Marshal(cos)
		if err := os.MkdirAll(s.sessDir(), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(permisosPath(s.sessDir()), raw, 0o600); err != nil {
			t.Fatal(err)
		}
		if s.remembers.Allowed(webRememberScope, vell) {
			t.Fatalf("un permís desat amb un altre format no s'ha de respectar: %s", raw)
		}
	}
	// El primer «sempre» nou reescriu el fitxer amb la versió d'ara.
	s.remembers.Allow(webRememberScope, nou)
	s.remembers.Clear(webRememberScope)
	if !s.remembers.Allowed(webRememberScope, nou) || s.remembers.Allowed(webRememberScope, vell) {
		t.Fatal("només ha de quedar el permís nou")
	}
	permisosMu.Lock()
	all := loadPermisosLocked(s.sessDir())
	permisosMu.Unlock()
	if all.Version != permisosVersio || len(all.Projects[projecteKey(proj)]) != 1 {
		t.Fatalf("el fitxer reescrit: %+v", all)
	}
}

// El «sempre» durable és del projecte on es treballa ara: acabat un torn de
// Codi, un equip que corre després de canviar de carpeta no llegeix ni
// escriu el magatzem del projecte del torn anterior.
func TestPermisosDelProjecteActualINoDelTornAnterior(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	a, b := t.TempDir(), t.TempDir()
	s := remindTestServer(t)
	s.lligaPermisosRecordats()
	sigA := agent.Sig("bash", `{"command":"go test ./..."}`)
	sigB := agent.Sig("bash", `{"command":"npm run build"}`)

	tanca := s.obreProjecteTorn(a) // un torn de Codi a A…
	s.remembers.Allow(webRememberScope, sigA)
	tanca() // …que acaba
	s.remembers.Clear(webRememberScope)
	s.mu.Lock()
	s.cwd = b // la sessió passa a B
	s.mu.Unlock()

	if s.remembers.Allowed(webRememberScope, sigA) {
		t.Fatal("B no ha de llegir el magatzem del projecte del torn anterior")
	}
	s.remembers.Allow(webRememberScope, sigB) // «sempre» d'un equip a B
	if !s.permisRecordat(b, sigB) || s.permisRecordat(a, sigB) {
		t.Fatal("un «sempre» donat a B s'ha de desar a B, no al projecte del torn anterior")
	}
	if !s.permisRecordat(a, sigA) {
		t.Fatal("el permís d'A continua sent d'A")
	}
	// El tancament d'un torn vell no tanca el torn que ha començat després.
	tancaVell := s.obreProjecteTorn(b)
	s.obreProjecteTorn(a)
	tancaVell()
	s.remembers.Clear(webRememberScope)
	if !s.remembers.Allowed(webRememberScope, sigA) {
		t.Fatal("tancar un torn vell no ha d'esborrar el projecte del torn en curs")
	}
}

func TestProjecteKeyNormalitza(t *testing.T) {
	if projecteKey("") != "" || projecteKey("  ") != "" {
		t.Fatal("no project, no key")
	}
	d := t.TempDir()
	if projecteKey(d) != projecteKey(d+string(filepath.Separator)) || projecteKey(d) != projecteKey(filepath.Join(d, "x", "..")) {
		t.Fatal("the same folder written differently must be one project")
	}
}

// Un vent que demana permís dins d'un projecte ofereix «sempre en aquest
// projecte»; respondre-ho el desa i la propera vegada ja no es pregunta.
func TestWindApprovalRememberForProject(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	args := `{"command":"cd app && ./gradlew assembleDebug 2>&1 | tail -20"}`
	wait := runAskStream(t, s, func(ctx context.Context, emit func(kind, text string)) string {
		ok, _ := s.windApproveCall(ctx, emit, "bash", args, "other", "./gradlew assembleDebug", "")
		if ok {
			return "Fet."
		}
		return "No."
	})
	ask := waitForWindAsk(t, s)
	if !ask.CanRemember {
		t.Fatalf("a tool approval inside a project must offer remember: %+v", ask)
	}
	if rec := answerWindAsk(t, s, `{"key":"`+ask.Key+`","approve":true,"remember":true}`); rec.Code != 200 {
		t.Fatalf("answer: %d %s", rec.Code, rec.Body)
	}
	wait()
	permisosMu.Lock()
	all := loadPermisosLocked(s.sessDir())
	permisosMu.Unlock()
	want := agent.Sig("bash", `{"command":"cd app && ./gradlew assembleDebug"}`)
	found := ""
	for proj, sigs := range all.Projects {
		for _, sg := range sigs {
			if sg == want {
				found = proj
			}
		}
	}
	if found == "" {
		t.Fatalf("remember was not stored: %+v", all)
	}
	if !s.permisRecordat(found, want) {
		t.Fatal("the next identical approval must pass on its own")
	}
}

// Una pregunta forçada (el navegador en una acció irreversible) no es pot
// recordar ni que el client enviï remember: ara el «sempre» queda al disc.
func TestPermisForcatNoEsRecorda(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	proj := t.TempDir()
	s := remindTestServer(t)
	s.lligaPermisosRecordats()
	s.projecteTorn.Store(&proj)
	sig := agent.Sig("browser", `{"action":"click","ref":"buy"}`)
	for _, c := range []struct {
		key        string
		noRemember bool
		want       bool
	}{{"forced", true, false}, {"normal", false, true}} {
		ch := make(chan bool, 1)
		s.mu.Lock()
		s.approvals[c.key] = approvalReq{ch: ch, sig: sig, noRemember: c.noRemember}
		s.mu.Unlock()
		body := strings.NewReader(`{"key":"` + c.key + `","approve":true,"remember":true}`)
		w := httptest.NewRecorder()
		s.handleApprove(w, httptest.NewRequest(http.MethodPost, "/api/approve", body))
		if w.Code != 200 || !<-ch {
			t.Fatalf("%s: approve = %d %s", c.key, w.Code, w.Body.String())
		}
		if got := s.remembers.Allowed(webRememberScope, sig); got != c.want {
			t.Fatalf("%s: remembered = %v, want %v", c.key, got, c.want)
		}
	}
}

// Les portes dures (instal·lar, baixar…) pregunten cada cop: ni la targeta
// del vent ofereix «sempre» ni un «sempre» desat abans les deixa passar.
func TestPortaDuraNoEsRecorda(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	s.lligaPermisosRecordats()
	install := `{"command":"npm install -g cowsay"}`
	wait := runAskStream(t, s, func(ctx context.Context, emit func(kind, text string)) string {
		ok, _ := s.windApproveCall(ctx, emit, "bash", install, "install", "npm install -g cowsay", "")
		if ok {
			return "Fet."
		}
		return "No."
	})
	ask := waitForWindAsk(t, s)
	if ask.CanRemember {
		t.Fatalf("an install must not offer «always in this project»: %+v", ask)
	}
	if rec := answerWindAsk(t, s, `{"key":"`+ask.Key+`","approve":true,"remember":true}`); rec.Code != 200 {
		t.Fatalf("answer: %d %s", rec.Code, rec.Body)
	}
	wait()
	permisosMu.Lock()
	all := loadPermisosLocked(s.sessDir())
	permisosMu.Unlock()
	if len(all.Projects) != 0 {
		t.Fatalf("an install was remembered: %+v", all)
	}
	// Codi: la porta dura no es pot recordar ni s'aprova sola al client.
	proj := t.TempDir()
	s.projecteTorn.Store(&proj)
	if !s.portaDuraCodi("bash", install) || s.portaDuraCodi("bash", `{"command":"go test ./..."}`) {
		t.Fatal("portaDuraCodi must flag the install and only the install")
	}
}
