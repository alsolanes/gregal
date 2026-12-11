package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"sync"

	"testing"
	"time"

	"gregal/internal/llm"
)

// emissor recull els events del conductor (segur per a concurrència).
type emissor struct {
	mu  sync.Mutex
	evs []emes
}

type emes struct {
	kind string
	data map[string]string
}

func (e *emissor) emit(kind string, value any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	m, _ := value.(map[string]string)
	cp := make(map[string]string, len(m))
	for k, v := range m {
		cp[k] = v
	}
	e.evs = append(e.evs, emes{kind, cp})
}

func (e *emissor) tots() []emes {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]emes(nil), e.evs...)
}

func (e *emissor) progres() []map[string]string {
	var out []map[string]string
	for _, ev := range e.tots() {
		if ev.kind == "progress" {
			out = append(out, ev.data)
		}
	}
	return out
}

// Amb un rellotge fals: canvis d'estat de seguida, comptadors com a molt
// cada intervalProgres, i un últim total en tancar la crida només si ha
// canviat res.
func TestProgresTornThrottleIEstats(t *testing.T) {
	em := &emissor{}
	p := nouProgresTorn(em.emit)
	ara := time.Date(2026, 10, 13, 10, 0, 0, 0, time.UTC)
	p.ara = func() time.Time { return ara }
	avança := func(d time.Duration) { ara = ara.Add(d) }

	p.iniciModel()
	avança(2 * time.Minute) // a la cua del proveïdor: cap byte
	p.delta(llm.ProgressFirst, 0)
	p.delta(llm.ProgressReasoning, 10)
	avança(900 * time.Millisecond)
	p.delta(llm.ProgressReasoning, 10) // dins l'interval: res
	avança(100 * time.Millisecond)
	p.delta(llm.ProgressReasoning, 5) // 1 s des de l'última: surt
	avança(900 * time.Millisecond)
	p.delta(llm.ProgressText, 4)
	p.delta(llm.ProgressTool, 7)
	p.fiModel() // ha canviat: surt el total
	p.fiModel() // res de nou: no surt

	got := em.progres()
	if len(got) != 4 {
		t.Fatalf("emissions=%d, volia 4: %+v", len(got), got)
	}
	since := "2026-10-13T10:00:00Z"
	for i, want := range []map[string]string{
		{"phase": "model", "state": "waiting", "reasoning": "0", "text": "0", "tool": "0", "since": since},
		{"phase": "model", "state": "receiving", "reasoning": "0", "text": "0", "tool": "0", "since": since},
		{"phase": "model", "state": "receiving", "reasoning": "25", "text": "0", "tool": "0", "since": since},
		{"phase": "model", "state": "receiving", "reasoning": "25", "text": "4", "tool": "7", "since": since},
	} {
		if fmt.Sprint(got[i]) != fmt.Sprint(want) {
			t.Fatalf("emissió %d = %v\nvolia        %v", i, got[i], want)
		}
	}

	// Un reintent torna a "waiting" i el primer tros següent, a "receiving".
	p.esperaModel()
	p.esperaModel() // ja espera: no es repeteix
	p.delta(llm.ProgressFirst, 0)
	got = em.progres()
	if len(got) != 6 || got[4]["state"] != "waiting" || got[5]["state"] != "receiving" || got[5]["reasoning"] != "25" {
		t.Fatalf("reintent mal reflectit: %+v", got[4:])
	}

	// Fase d'eines: noms, sense comptadors; els deltes tardans no hi diuen res.
	avança(time.Minute)
	p.faseNova(faseEines, []string{"web_fetch", "read"})
	p.delta(llm.ProgressReasoning, 99)
	p.fiModel()
	got = em.progres()
	last := got[len(got)-1]
	if len(got) != 7 || last["phase"] != "tools" || last["state"] != "running" || last["tools"] != "web_fetch,read" ||
		last["since"] != "2026-10-13T10:03:01.9Z" || last["reasoning"] != "" {
		t.Fatalf("fase d'eines: %+v", got[6:])
	}
	if txt := textProgres(last); txt != "tools · web_fetch,read" {
		t.Fatalf("text durable=%q", txt)
	}
	if txt := textProgres(got[1]); txt != "model · receiving" {
		t.Fatalf("text durable=%q", txt)
	}
}

// El registre durable lliura progress amb payload estructurat (només els
// camps del contracte) i un text curt; /api/active no l'afegeix a la seva
// llista d'activitat, només en guarda l'últim a progress.
func TestProgressDurableIForaDeLActivitat(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := hubTestServer(t)
	s.Hub()
	s.mu.Lock()
	s.active = &activeAgent{ID: 7}
	s.mu.Unlock()

	s.recordActive("progress", map[string]string{
		"phase": "model", "state": "receiving", "reasoning": "120", "text": "0", "tool": "0",
		"since": "2026-10-13T10:00:00Z", "secret": "no-desar",
	})
	s.recordActive("tool_call", map[string]string{"id": "c1", "name": "read", "args": "{}"})

	w := httptest.NewRecorder()
	s.handleEvents(w, httptest.NewRequest(http.MethodGet, "/api/v2/events?after=0&limit=10", nil))
	var got struct {
		Events []struct {
			Kind    string          `json:"kind"`
			Text    string          `json:"text"`
			RunID   int             `json:"run_id"`
			Payload json.RawMessage `json:"payload"`
		} `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Events) != 2 || got.Events[0].Kind != "progress" || got.Events[0].Text != "model · receiving" || got.Events[0].RunID != 7 {
		t.Fatalf("progress absent o mal format al registre: %+v", got.Events)
	}
	want := `{"phase":"model","reasoning":"120","since":"2026-10-13T10:00:00Z","state":"receiving","text":"0","tool":"0"}`
	if string(got.Events[0].Payload) != want {
		t.Fatalf("payload:\n got %s\nwant %s", got.Events[0].Payload, want)
	}

	w = httptest.NewRecorder()
	s.handleActive(w, httptest.NewRequest(http.MethodGet, "/api/active", nil))
	var act struct {
		Active struct {
			Events   []liveEvent       `json:"events"`
			Progress map[string]string `json:"progress"`
		} `json:"active"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &act); err != nil {
		t.Fatal(err)
	}
	for _, ev := range act.Active.Events {
		if ev.Kind == "progress" {
			t.Fatalf("progress no ha d'omplir la llista d'activitat: %+v", act.Active.Events)
		}
	}
	if len(act.Active.Events) != 1 || act.Active.Progress["state"] != "receiving" || act.Active.Progress["secret"] != "" {
		t.Fatalf("/api/active: %+v", act.Active)
	}
}

// El contracte diu que el payload porta tots els camps de progress: la cua
// del raonament i l'eina que s'escriu també (abans la llista blanca els
// treia i la UI no podia ensenyar mai què pensava el model).
func TestProgressPortaLaCuaILEina(t *testing.T) {
	raw := interactiveEventPayload("progress", map[string]string{
		"phase": "model", "state": "receiving", "reasoning": "120", "text": "0", "tool": "0",
		"since": "2026-10-13T10:00:00Z", "tail": "llegeixo client.go", "tool_name": "write", "tool_target": "index.html", "secret": "no",
	})
	var got map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["tail"] != "llegeixo client.go" || got["tool_name"] != "write" || got["tool_target"] != "index.html" {
		t.Fatalf("falten camps de progress: %v", got)
	}
	if _, ok := got["secret"]; ok {
		t.Fatalf("un camp fora del contracte ha passat: %v", got)
	}
}
