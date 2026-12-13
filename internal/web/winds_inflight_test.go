package web

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// A mig torn, el fil que es llegeix (recarregar, tornar-hi des d'un altre
// fil) porta el teu missatge i el que hi has afegit mentre treballa; quan el
// torn s'ha desat, cap dels dos surt repetit.
func TestWindChatGetShowsInflightMessage(t *testing.T) {
	s := remindTestServer(t)
	old := windLoopStream
	defer func() { waitBackground(); windLoopStream = old }()
	hist0 := windHistory(s, "xaloc")
	hist0.mu.Lock()
	hist0.messages = nil
	hist0.mu.Unlock()

	getTexts := func() ([]string, bool) {
		rec := httptest.NewRecorder()
		s.handleWindChat(rec, httptest.NewRequest("GET", "/api/winds/chat?wind=xaloc", nil))
		var out struct {
			Inflight bool `json:"inflight"`
			History  []struct {
				From string `json:"from"`
				Text string `json:"text"`
			} `json:"history"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("GET: %v\n%s", err, rec.Body.String())
		}
		var texts []string
		for _, m := range out.History {
			texts = append(texts, m.From+":"+m.Text)
		}
		return texts, out.Inflight
	}
	type snap struct {
		texts    []string
		inflight bool
	}

	midTurn := make(chan snap, 1)
	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		emit("phase", "web_search")
		windSteerQueue(turnKey{scope: s.sessDir(), kind: "wind", id: "xaloc"}, "i també el preu", false)
		texts, inflight := getTexts()
		midTurn <- snap{texts, inflight}
		return exploracio{text: "Fet."}, nil
	}
	rec := httptest.NewRecorder()
	s.handleWindChatStream(rec, httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"compara-ho de nou"}`)))
	if !strings.Contains(rec.Body.String(), "event: done") {
		t.Fatalf("el torn no ha acabat:\n%s", rec.Body.String())
	}
	got := <-midTurn
	mid := strings.Join(got.texts, "|")
	if !got.inflight {
		t.Fatalf("a mig torn el GET ha de dir inflight")
	}
	if !strings.Contains(mid, "user:compara-ho de nou") || !strings.Contains(mid, "user:i també el preu") {
		t.Fatalf("a mig torn el fil no porta els teus missatges: %s", mid)
	}
	afterTexts, afterInflight := getTexts()
	after := strings.Join(afterTexts, "|")
	if afterInflight {
		t.Fatalf("acabat el torn, inflight ha de ser fals")
	}
	if strings.Count(after, "user:compara-ho de nou") != 1 {
		t.Fatalf("després del torn el missatge ha de sortir un sol cop: %s", after)
	}
}

// El que escrius quan el model ja ha acabat es torna al client perquè el
// reenviï; si el client ja no hi és (ha recarregat), es desa al fil.
func TestWindSteerLeftSavedWhenClientGone(t *testing.T) {
	s := remindTestServer(t)
	old := windLoopStream
	defer func() { waitBackground(); windLoopStream = old }()
	hist0 := windHistory(s, "xaloc")
	hist0.mu.Lock()
	hist0.messages = nil
	hist0.mu.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	windLoopStream = func(s *Server, _ context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		windSteerQueue(turnKey{scope: s.sessDir(), kind: "wind", id: "xaloc"}, "afegeix-hi el preu", false)
		cancel() // el client recarrega
		return exploracio{text: "Fet."}, nil
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"compara"}`)).WithContext(ctx)
	s.handleWindChatStream(rec, req)
	if strings.Contains(rec.Body.String(), "steer_unread") {
		t.Fatalf("ningú no escolta: no s'ha de tornar al client")
	}
	hist := windHistory(s, "xaloc")
	hist.mu.RLock()
	defer hist.mu.RUnlock()
	last := hist.messages[len(hist.messages)-1]
	if last.Role != "user" || last.Content != "afegeix-hi el preu" {
		t.Fatalf("el missatge tardà s'havia de desar al fil: %+v", hist.messages)
	}
}

func TestWindInflightProgress(t *testing.T) {
	k := conversationHistoryKey{dir: t.TempDir(), kind: "wind", id: "a"}
	in, end := trackWindTurn(k, llm.Message{Content: "private"}, turnKey{})
	defer end()
	in.observe("activity", `{"phase":"tool","step":3,"tool":"bash","args":"private"}`)
	v := windProgressOf(k)
	if v == nil || v.Phase != "tool" || v.Step != 3 || v.Tool != "bash" {
		t.Fatal(v)
	}
	in.observe("ping", "")
	if !windProgressOf(k).updated.Equal(v.updated) {
		t.Fatal("ping masks stall")
	}
	in.observe("token", "private")
	v = windProgressOf(k)
	b, _ := json.Marshal(v)
	if v.Phase != "responding" || v.Tool != "" || v.Step != 3 || strings.Contains(string(b), "private") {
		t.Fatal(string(b))
	}
	end()
	if windProgressOf(k) != nil {
		t.Fatal("stale progress")
	}
}
