package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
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
