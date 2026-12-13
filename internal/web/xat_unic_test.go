package web

// Proves dels xats amb més d'un participant als Vents: què fan les
// rotllanes, els xats compartits, les colles de plantilla (squads) i el cap
// de gabinet, perquè quedi clar que tots fan el mateix sobre un sol model.
// Les colles (crew), Tempesta i els fluxos ja tenen les seves proves
// (winds_crew_*_test.go, winds_tempesta_test.go, flows_api_test.go).

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
)

// unicTwoWinds: un servidor amb dos vents, Mestral i Marinada.
func unicTwoWinds(t *testing.T) (*Server, []companion.Wind) {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Mestral","color":"#29ADFF","role":"muntanya"}`)
	postJSON(t, s.handleWinds, `{"name":"Marinada","color":"#A3E24E","role":"música"}`)
	var members []companion.Wind
	for _, id := range []string{"mestral", "marinada"} {
		w, ok := s.winds.ByID(id)
		if !ok {
			t.Fatalf("falta el vent %s", id)
		}
		members = append(members, w)
	}
	return s, members
}

func unicIDs(ws []companion.Wind) string {
	ids := make([]string, len(ws))
	for i, w := range ws {
		ids[i] = w.ID
	}
	return strings.Join(ids, ",")
}

// --- Rotllanes ---

func TestUnicRotllanaWithoutWindsIsRejectedToday(t *testing.T) {
	s, _ := unicTwoWinds(t)
	if rec := postJSON(t, s.handleRotllanes, `{"name":"Buida","members":[]}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("avui una rotllana sense vents no es pot crear: %d %s", rec.Code, rec.Body.String())
	}
}

// Qui respon en una rotllana: el que nomenes (fins a dos), tots si parles
// a tothom, el sol membre, i si no, el que menys ha parlat.
func TestUnicRotllanaRouting(t *testing.T) {
	s, members := unicTwoWinds(t)
	rot := Rotllana{ID: "r", Members: []string{"mestral", "marinada"}}
	ctx := context.Background()
	cases := []struct{ wanted, msg, want string }{
		{"marinada", "hola", "marinada"},
		{"", "Marinada, què en penses?", "marinada"},
		{"", "@Mestral i @Marinada, digueu-hi la vostra", "mestral,marinada"},
		{"", "Què en penseu vosaltres?", "mestral,marinada"},
	}
	for _, c := range cases {
		if got := unicIDs(s.routeRotllanaSpeakers(ctx, rot, c.wanted, c.msg, nil)); got != c.want {
			t.Errorf("%q (wind=%q): %s, volia %s", c.msg, c.wanted, got, c.want)
		}
	}
	solo := Rotllana{ID: "s", Members: []string{"mestral"}}
	if got := unicIDs(s.routeRotllanaSpeakers(ctx, solo, "", "bon dia", nil)); got != "mestral" {
		t.Errorf("amb un sol vent respon ell: %s", got)
	}
	tail := []llm.Message{{Role: "user", Content: "a"}, {Role: "assistant", SpeakerID: "mestral", Content: "b"}}
	if got := unicIDs(classicRotllanaSpeaker(members, tail)); got != "marinada" {
		t.Errorf("toca a qui menys ha parlat: %s", got)
	}
}

// --- Xats compartits entre persones ---

// Sense vents, un xat compartit és un xat normal entre persones; el
// propietari hi afegeix un vent quan vol i llavors respon.
func TestUnicSharedWithoutWindsIsAPlainChat(t *testing.T) {
	rig := sharedTestRig(t)
	code, out := sharedCall(t, rig.aleix, (*Server).handleSharedChats, "POST", "/", `{"name":"Només persones","winds":[],"people":["carla"]}`)
	if code != 200 {
		t.Fatalf("un xat sense vents: %d %v", code, out)
	}
	id := out["chat"].(map[string]any)["id"].(string)
	sharedCall(t, rig.carla, (*Server).handleSharedAnswer, "POST", "/", `{"id":"`+id+`","accept":true}`)
	for _, m := range []struct {
		s    *Server
		text string
	}{{rig.aleix, "Quin temps farà dissabte?"}, {rig.carla, "Ni idea, ho mirem?"}} {
		if code, out := sharedCall(t, m.s, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"`+m.text+`"}`); code != 200 || out["silenci"] != true {
			t.Fatalf("sense vents ningú més respon: %d %v", code, out)
		}
	}
	if len(rig.briefs) != 0 {
		t.Fatalf("cap vent no ha d'haver parlat: %d", len(rig.briefs))
	}
	body := `{"id":"` + id + `","name":"Només persones","winds":["` + rig.mestral.ID + `"],"people":["carla"]}`
	if code, _ := sharedCall(t, rig.aleix, (*Server).handleSharedChats, "POST", "/", body); code != 200 {
		t.Fatalf("afegir un vent: %d", code)
	}
	_, out = sharedCall(t, rig.carla, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"Mestral, quin temps farà dissabte al Montseny?"}`)
	if out["silenci"] == true || len(rig.briefs) != 1 {
		t.Fatalf("el vent afegit respon quan el nomenen: %v", out)
	}
}

// Les persones parlen entre elles: «@carla …» o respondre una altra persona
// no fa parlar cap vent, i els dos veuen el mateix fil amb l'autor de cada
// missatge.
func TestUnicSharedPeopleTalkToEachOther(t *testing.T) {
	rig := sharedTestRig(t)
	id := rig.create(t, "carla")
	if code, _ := sharedCall(t, rig.carla, (*Server).handleSharedAnswer, "POST", "/", `{"id":"`+id+`","accept":true}`); code != 200 {
		t.Fatal("accept")
	}
	code, out := sharedCall(t, rig.aleix, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"@carla quedem dissabte?"}`)
	if code != 200 || out["silenci"] != true || len(rig.briefs) != 0 {
		t.Fatalf("un missatge per a una persona no fa parlar els vents: %d %v %d", code, out, len(rig.briefs))
	}
	if _, out := sharedCall(t, rig.carla, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"Sí, a les nou"}`); out["silenci"] != true || len(rig.briefs) != 0 {
		t.Fatalf("la Carla respon l'Aleix: els vents callen: %v", out)
	}
	_, out = sharedCall(t, rig.carla, (*Server).handleSharedChat, "GET", "/?id="+id, "")
	hist := out["history"].([]any)
	if len(hist) != 2 || hist[0].(map[string]any)["author"] != "aleix" || hist[0].(map[string]any)["mine"] != false {
		t.Fatalf("la Carla veu el missatge de l'Aleix: %v", hist)
	}
}

func TestUnicSharedSpeakers(t *testing.T) {
	mestral, marinada := companion.Wind{ID: "mestral", Name: "Mestral"}, companion.Wind{ID: "marinada", Name: "Marinada"}
	members := []companion.Wind{mestral, marinada}
	c := SharedChat{Owner: "aleix", People: []SharedPerson{{Name: "carla", Status: sharedAccepted}}}
	if got := unicIDs(sharedSpeakers(c, members, "Marinada, posa-hi música", nil)); got != "marinada" {
		t.Errorf("el vent nomenat: %s", got)
	}
	hist := []sharedMsg{{Kind: "human", Author: "aleix"}, {Kind: "wind", Author: "mestral"}}
	if got := unicIDs(sharedSpeakers(c, members, "i ara?", hist)); got != "marinada" {
		t.Errorf("el que menys ha parlat: %s", got)
	}
	for _, msg := range []string{"@carla i tu?", "Carla, què et sembla?", "doncs sí, @Carla"} {
		if got := sharedSpeakers(c, members, msg, nil); len(got) != 0 {
			t.Errorf("%q és per a una persona: %v", msg, got)
		}
	}
	answer := []sharedMsg{{Kind: "human", Author: "carla"}, {Kind: "human", Author: "aleix"}}
	if got := sharedSpeakers(c, members, "d'acord", answer); len(got) != 0 {
		t.Errorf("qui respon una altra persona no fa parlar els vents: %v", got)
	}
	if got := unicIDs(sharedSpeakers(c, members, "d'acord, Mestral?", answer)); got != "mestral" {
		t.Errorf("nomenar un vent el fa parlar igualment: %s", got)
	}
}

// El propietari pot canviar els vents d'un xat ja fet; un convidat no.
func TestUnicSharedOwnerChangesWindsLater(t *testing.T) {
	rig := sharedTestRig(t)
	id := rig.create(t, "carla")
	body := `{"id":"` + id + `","name":"Excursió","winds":["` + rig.secret.ID + `"],"people":["carla"]}`
	code, out := sharedCall(t, rig.aleix, (*Server).handleSharedChats, "POST", "/", body)
	if code != 200 {
		t.Fatalf("update: %d %v", code, out)
	}
	winds := out["chat"].(map[string]any)["winds"].([]any)
	if len(winds) != 1 || winds[0].(map[string]any)["id"] != rig.secret.ID {
		t.Fatalf("els vents nous: %v", winds)
	}
	if code, _ := sharedCall(t, rig.carla, (*Server).handleSharedChats, "POST", "/", body); code == 200 {
		t.Fatal("un convidat no canvia el xat")
	}
}

// --- Colles de plantilla (squads) ---

func TestUnicSquadsCreateWindsWithoutRepeatingNames(t *testing.T) {
	s, _ := unicTwoWinds(t)
	rec := httptest.NewRecorder()
	s.handleWindSquads(rec, httptest.NewRequest(http.MethodGet, "/api/winds/squads", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"software"`) {
		t.Fatalf("plantilles: %d", rec.Code)
	}
	if rec := postJSON(t, s.handleWindSquads, `{"id":"no-existeix"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("plantilla desconeguda: %d", rec.Code)
	}
	// Dues vegades la mateixa no duplica res; la de software porta un
	// «Mestral» que ja hi és, i el nou en pren un altre de lliure.
	for _, id := range []string{"data", "data", "software"} {
		if rec := postJSON(t, s.handleWindSquads, `{"id":"`+id+`","lang":"ca"}`); rec.Code != 200 {
			t.Fatalf("instal·la %s: %d %s", id, rec.Code, rec.Body.String())
		}
	}
	list, _ := s.winds.List()
	seen := map[string]bool{}
	for _, w := range list {
		if seen[strings.ToLower(w.Name)] {
			t.Errorf("nom repetit: %s", w.Name)
		}
		seen[strings.ToLower(w.Name)] = true
	}
	if len(list) != 2+5+6 {
		t.Errorf("els 2 d'abans, 5 de dades i 6 de software: %d", len(list))
	}
}

// --- El cap de gabinet viu sobre una rotllana ---

func TestUnicGabinetIsARotllana(t *testing.T) {
	s := gabinetTestServer(t)
	rec := postJSON(t, s.handleGabinet, `{"name":"Informe"}`)
	if rec.Code != 200 {
		t.Fatalf("crea: %d %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Rotllana Rotllana `json:"rotllana"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.rotllanaByID(out.Rotllana.ID); !ok {
		t.Fatalf("el fil del cap és una rotllana: %+v", out.Rotllana)
	}
	get := httptest.NewRecorder()
	s.handleRotllanaChat(get, httptest.NewRequest(http.MethodGet, "/api/winds/rotllana?rotlla="+out.Rotllana.ID, nil))
	if get.Code != 200 {
		t.Fatalf("es llegeix com una rotllana: %d", get.Code)
	}
}

// --- El cap de gabinet en un xat compartit entre persones ---

// unicSharedChief: el xat de l'Aleix amb la Carla (que ha acceptat) i el
// Mestral, amb el cap posat pel propietari. Els treballadors del xat
// compartit passen per gabinetSharedLoop (només web); el de les rotllanes no
// s'ha de fer servir mai. plans torna el que ha llegit el cap en planificar.
func unicSharedChief(t *testing.T, rig *sharedRig, f *gabinetFake) (id string, plans func() []string) {
	t.Helper()
	f.install(t)
	var mu sync.Mutex
	var seen []string
	inner := petChatter
	petChatter = func(ctx context.Context, c *llm.Client, cfg *config.Config, p config.Provider, r config.Role, msgs []llm.Message) (string, error) {
		if strings.Contains(msgs[0].Content, "chief of staff in a chat") {
			mu.Lock()
			seen = append(seen, msgs[1].Content)
			mu.Unlock()
		}
		return inner(ctx, c, cfg, p, r, msgs)
	}
	fake, saved := gabinetWorkerLoop, gabinetSharedLoop
	gabinetWorkerLoop = func(*Server, context.Context, string, func(string, string)) (exploracio, error) {
		t.Error("un treballador del xat compartit ha fet servir les eines d'una rotllana")
		return exploracio{}, nil
	}
	gabinetSharedLoop = fake
	t.Cleanup(func() { gabinetSharedLoop = saved })
	id = rig.create(t, "carla")
	if code, _ := sharedCall(t, rig.carla, (*Server).handleSharedAnswer, "POST", "/", `{"id":"`+id+`","accept":true}`); code != 200 {
		t.Fatal("accept")
	}
	if code, out := sharedCall(t, rig.aleix, (*Server).handleGabinet, "POST", "/", `{"shared":"`+id+`","chief":true}`); code != 200 || out["gabinet"] == nil {
		t.Fatalf("el propietari hi posa el cap: %d %v", code, out)
	}
	return id, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), seen...) }
}

func unicSharedChiefWait(t *testing.T, s *Server, id string) gabinetState {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st, _ := gabinetLoadAt(s.sharedGabinetPath(id))
		if _, busy := sharedBusy.Load(id); !busy && !gabinetRunning(st.Run) {
			return st
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("el cap no ha acabat")
	return gabinetState{}
}

// Només el propietari posa o treu el cap; tothom el veu.
func TestUnicSharedChiefOnlyTheOwnerTogglesIt(t *testing.T) {
	rig := sharedTestRig(t)
	id := rig.create(t, "carla")
	sharedCall(t, rig.carla, (*Server).handleSharedAnswer, "POST", "/", `{"id":"`+id+`","accept":true}`)
	if code, _ := sharedCall(t, rig.carla, (*Server).handleGabinet, "POST", "/", `{"shared":"`+id+`","chief":true}`); code != http.StatusForbidden {
		t.Fatalf("una convidada no hi posa el cap: %d", code)
	}
	if code, _ := sharedCall(t, rig.pere, (*Server).handleGabinet, "POST", "/", `{"shared":"`+id+`","chief":true}`); code != http.StatusNotFound {
		t.Fatalf("qui no hi és no el veu: %d", code)
	}
	if code, out := sharedCall(t, rig.aleix, (*Server).handleGabinet, "POST", "/", `{"shared":"`+id+`","chief":true}`); code != 200 || out["chat"].(map[string]any)["chief"] == nil {
		t.Fatalf("el propietari hi posa el cap: %d %v", code, out)
	}
	if _, out := sharedCall(t, rig.carla, (*Server).handleSharedChat, "GET", "/?id="+id, ""); out["gabinet"] == nil || out["chat"].(map[string]any)["chief"] == nil {
		t.Fatalf("la Carla veu el cap i el seu equip: %v", out)
	}
	if code, out := sharedCall(t, rig.aleix, (*Server).handleGabinet, "POST", "/", `{"shared":"`+id+`","chief":false}`); code != 200 || out["gabinet"] != nil {
		t.Fatalf("el propietari treu el cap: %d %v", code, out)
	}
	if _, out := sharedCall(t, rig.carla, (*Server).handleSharedChat, "GET", "/?id="+id, ""); out["gabinet"] != nil {
		t.Fatalf("sense cap: %v", out)
	}
}

// Un encàrrec gran al grup: el cap el reparteix, tothom veu els treballadors
// i els seus resultats, i cap treballador no té la memòria de ningú ni més
// eines que les del web.
func TestUnicSharedChiefSplitsWorkVisibleToEveryone(t *testing.T) {
	rig := sharedTestRig(t)
	f := &gabinetFake{plans: []string{gabinetTwoWorkers}, merges: []string{"Aquí teniu l'informe."}}
	id, plans := unicSharedChief(t, rig, f)
	code, out := sharedCall(t, rig.carla, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"Prepareu un informe de rutes pel Montseny"}`)
	if code != 200 || out["gabinet"] == nil {
		t.Fatalf("el cap rep l'encàrrec: %d %v", code, out)
	}
	st := unicSharedChiefWait(t, rig.carla, id)
	if st.Run != "done" || len(st.Workers) != 2 {
		t.Fatalf("estat final: %+v", st)
	}
	for _, viewer := range []*Server{rig.aleix, rig.carla} {
		unicSharedChiefSeen(t, viewer, id)
	}
	if len(f.briefs) != 2 || len(rig.briefs) != 0 {
		t.Fatalf("dos treballadors i cap vent: %d %d", len(f.briefs), len(rig.briefs))
	}
	for _, brief := range f.briefs {
		unicSharedWorkerBrief(t, brief)
	}
	p := plans()
	if len(p) != 1 || !strings.Contains(p[0], "SHARED GROUP CHAT") || !strings.Contains(p[0], rig.mestral.ID) || strings.Contains(p[0], rig.secret.ID) {
		t.Errorf("el cap només coneix els vents del xat i sap que hi ha diverses persones: %q", p)
	}
}

// unicSharedChiefSeen: qualsevol participant veu el fil sencer (el cap, cada
// treballador amb el seu kind) i l'equip.
func unicSharedChiefSeen(t *testing.T, viewer *Server, id string) {
	t.Helper()
	_, out := sharedCall(t, viewer, (*Server).handleSharedChat, "GET", "/?id="+id, "")
	var got []string
	for _, row := range out["history"].([]any) {
		m := row.(map[string]any)
		kind, _ := m["kind"].(string)
		got = append(got, m["speaker_id"].(string)+"/"+kind)
	}
	if want := "user:carla/ gregal/gabinet-plan gab-1/worker gab-2/worker gregal/"; strings.Join(got, " ") != want {
		t.Errorf("fil = %v, want %s", got, want)
	}
	if g := out["gabinet"].(map[string]any); len(g["workers"].([]any)) != 2 {
		t.Errorf("l'equip es veu: %v", g)
	}
}

// unicSharedWorkerBrief: cap secret de ningú, i el treballador sap que és un
// xat compartit amb només web.
func unicSharedWorkerBrief(t *testing.T, brief string) {
	t.Helper()
	for _, private := range []string{"SECRET-ALEIX", "PERSONA-PRIVADA-GARBI"} {
		if strings.Contains(brief, private) {
			t.Errorf("un treballador veu %s", private)
		}
	}
	if !strings.Contains(brief, "only search and read the web") || !strings.Contains(brief, "carla") {
		t.Errorf("el treballador sap que és un xat compartit amb només web: %q", brief)
	}
}

// Amb cap, @persona encara no desperta ningú; nomenar el cap sí. Mentre
// treballa, un altre encàrrec espera i no es desa, i les persones poden
// seguir parlant entre elles.
func TestUnicSharedChiefPersonMentionWakesNobody(t *testing.T) {
	rig := sharedTestRig(t)
	f := &gabinetFake{plans: []string{`{"mode":"answer","answer":"Ho miro."}`}}
	id, plans := unicSharedChief(t, rig, f)
	for _, m := range []struct {
		s    *Server
		text string
	}{{rig.aleix, "@carla quedem dissabte?"}, {rig.carla, "Sí, a les nou"}, {rig.aleix, "Carla, porta l'entrepà"}} {
		if code, out := sharedCall(t, m.s, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"`+m.text+`"}`); code != 200 || out["silenci"] != true || out["gabinet"] != nil {
			t.Fatalf("%q no desperta el cap: %d %v", m.text, code, out)
		}
	}
	if len(plans()) != 0 || len(rig.briefs) != 0 {
		t.Fatalf("ningú no ha parlat: %d plans, %d vents", len(plans()), len(rig.briefs))
	}
	release := make(chan struct{})
	f.mu.Lock()
	f.plans = []string{`{"workers":[{"role":"Recerca","task":"Busca restaurants"}]}`, `{"mode":"answer","answer":"Demà fa sol."}`}
	f.merges = []string{"Tres opcions."}
	f.work = func(context.Context, string) (string, error) { <-release; return "Restaurants", nil }
	f.mu.Unlock()
	if code, out := sharedCall(t, rig.carla, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"Gregal, busca on dinar"}`); code != 200 || out["gabinet"] == nil {
		t.Fatalf("nomenar el cap el desperta encara que respongui una persona: %d %v", code, out)
	}
	// A worker can post a progress event concurrently. Count the requested
	// human message itself, not unrelated additions to the shared history.
	queued := func() int {
		count := 0
		for _, m := range rig.aleix.sharedHistory(id) {
			if m.Kind == "human" && m.Text == "Gregal, mira també el temps" {
				count++
			}
		}
		return count
	}
	before := queued()
	// Mentre treballa, un altre encàrrec es desa i va a la cua: el cap el respon en acabar (abans era 409).
	if code, _ := sharedCall(t, rig.aleix, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"Gregal, mira també el temps"}`); code != 200 || queued() != before+1 {
		t.Fatalf("mentre treballa, un altre encàrrec es desa i espera: %d", code)
	}
	if code, out := sharedCall(t, rig.aleix, (*Server).handleSharedChat, "POST", "/", `{"id":"`+id+`","message":"@carla vens?"}`); code != 200 || out["silenci"] != true {
		t.Fatalf("les persones parlen mentre el cap treballa: %d %v", code, out)
	}
	if _, busy := sharedBusy.Load(id); !busy {
		t.Fatal("una conversa entre persones no esborra que el cap treballa")
	}
	close(release)
	if st := unicSharedChiefWait(t, rig.aleix, id); st.Run != "done" {
		t.Fatalf("estat final: %+v", st)
	}
}
