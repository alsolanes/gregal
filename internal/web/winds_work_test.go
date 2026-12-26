package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// El bucle del vent apunta cada eina a la feina del torn, encara que ningú no
// en miri el rastre en directe; un bucle de dins no hi escriu.
func TestWindLoopRecordsWorkWithoutTrace(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if calls.Add(1) == 1 {
			fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"r1","function":{"name":"glob","arguments":"{\"pattern\":\"*.md\"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n")
		} else {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Fet\"},\"finish_reason\":\"stop\"}]}\n\n")
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	p := config.Provider{BaseURL: provider.URL + "/v1"}
	s.cfg.Providers["p"] = p
	work := newWindWork()
	res, err := s.runReadOnlyLoopForRoleStream(withWindWork(context.Background(), work), "mira", 3, p, s.cfg.Roles["chat"], func(string, string) {})
	if err != nil || res.text != "Fet" {
		t.Fatalf("loop err=%v reply=%q", err, res.text)
	}
	m := work.message()
	if m == nil || m.Total != 1 || len(m.Steps) != 1 || m.Steps[0].Tool != "glob" || !strings.Contains(m.Steps[0].Args, `*.md`) || m.Steps[0].Failed {
		t.Fatalf("feina = %+v", m)
	}
	if _, inner := takeWindWork(withWindWork(context.Background(), work)); inner != work {
		t.Fatal("el bucle no troba la seva feina")
	}
	ctx, _ := takeWindWork(withWindWork(context.Background(), work))
	if _, inner := takeWindWork(ctx); inner != nil {
		t.Fatal("un bucle de dins escriu a la feina del torn")
	}
}

func TestWindWorkKeepsTheLastStepsTrimsAndHidesSecrets(t *testing.T) {
	if newWindWork().message() != nil {
		t.Fatal("un torn sense eines no porta feina")
	}
	w := newWindWork()
	w.add("secret", `{"name":"clau"}`, "s3cr3t", nil)
	w.add("bash", `{"command":"`+strings.Repeat("x", 2000)+`"}`, strings.Repeat("y", 5000), errors.New("exit 1"))
	for i := 0; i < windWorkStepsMax; i++ {
		w.add("read", fmt.Sprintf(`{"path":"f%d"}`, i), "ok", nil)
	}
	m := w.message()
	if m.Total != windWorkStepsMax+2 || len(m.Steps) != windWorkStepsMax {
		t.Fatalf("total=%d desats=%d", m.Total, len(m.Steps))
	}
	if !strings.Contains(m.Steps[len(m.Steps)-1].Args, fmt.Sprintf("f%d", windWorkStepsMax-1)) {
		t.Fatalf("no s'han desat les últimes: %+v", m.Steps[len(m.Steps)-1])
	}
	w2 := newWindWork()
	w2.add("secret", `{"name":"clau"}`, "s3cr3t", nil)
	w2.add("bash", `{"command":"`+strings.Repeat("x", 2000)+`"}`, strings.Repeat("y", 5000), errors.New("exit 1"))
	m2 := w2.message()
	if m2.Steps[0].Args != "" || m2.Steps[0].Result != "" {
		t.Fatalf("una eina de secrets ensenya què fa: %+v", m2.Steps[0])
	}
	b := m2.Steps[1]
	if !b.Failed || len(b.Args) > windWorkArgsMax+4 || len(b.Result) > windWorkResultMax+4 || !strings.HasPrefix(b.Result, "ERROR: exit 1") {
		t.Fatalf("pas que falla = failed:%v args:%d result:%d %q", b.Failed, len(b.Args), len(b.Result), b.Result[:20])
	}
}

// Un torn amb eines deixa la feina plegada a la resposta: /api/winds/chat la
// serveix, i els clients la pinten damunt del text («Ha treballat … · N passos»).
func TestWindTurnSavesItsWorkWithTheReply(t *testing.T) {
	shortEncarrec(t)
	recordTools(t)
	s := decisionServer(t, encarrecModel(t))
	if raw := windChat(t, s, "Ara posa-hi una secció de menús setmanals PASSOS=2"); !strings.Contains(raw, "He llegit els fitxers.") {
		t.Fatalf("el torn no acaba:\n%s", raw)
	}
	rec := httptest.NewRecorder()
	s.handleWindChat(rec, httptest.NewRequest("GET", "/api/winds/chat?wind=xaloc", nil))
	var got struct {
		History []struct {
			From string `json:"from"`
			Text string `json:"text"`
			Work *struct {
				Ms    int64 `json:"ms"`
				Total int   `json:"total"`
				Steps []struct {
					Tool string `json:"tool"`
					Args string `json:"args"`
				} `json:"steps"`
			} `json:"work"`
		} `json:"history"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.History) == 0 {
		t.Fatalf("historial il·legible: %v %s", err, rec.Body.String())
	}
	last := got.History[len(got.History)-1]
	if last.Work == nil || last.Work.Total < 2 || len(last.Work.Steps) != last.Work.Total || last.Work.Steps[0].Tool == "" || last.Work.Steps[0].Args == "" {
		t.Fatalf("la resposta no porta la feina: %+v", last)
	}
	for _, m := range got.History[:len(got.History)-1] {
		if m.Work != nil {
			t.Fatalf("la feina va a un altre missatge: %+v", m)
		}
	}
}

// «Leave it as it was» only works if the next turn sees what the edit replaced.
func TestNextTurnSeesEarlierWork(t *testing.T) {
	work := newWindWork()
	work.add("web_fetch", `{"url":"https://example.com"}`, "OUTSIDE TEXT", nil)
	work.add("edit", `{"path":"index.html","old_string":"8 a 13 h","new_string":"9 a 14 h `+strings.Repeat("x", 600)+`"}`, "OK", nil)
	for range 60 {
		work.add("bash", `{"command":"`+strings.Repeat("ls ", 100)+`"}`, "OK", nil)
	}
	at := time.Unix(1_700_000_000, 0)
	turn := []llm.Message{
		{Role: "user", Content: "Canvia l'horari", Ts: at.Unix()},
		{Role: "assistant", Content: "Fet.", Work: work.message()},
	}
	got := windTurnMessagesAt("s", turn, "Torna'l a deixar com estava", at, 0)
	last := got[len(got)-1]
	if len(got) != 4 || last.Role != "user" || !strings.Contains(last.Content, "8 a 13 h") || !strings.HasPrefix(last.Content, "<earlier_work>") {
		t.Fatalf("the edit is missing: %+v", got)
	}
	if strings.Contains(last.Content, "OUTSIDE TEXT") {
		t.Error("tool results entered the user's message")
	}
	if len(last.Content) > windWorkNoteMax+600 {
		t.Errorf("note too long: %d", len(last.Content))
	}
	// Once saved, the same message reads back the same: the prefix stays cached.
	turn = append(turn, llm.Message{Role: "user", Content: "Torna'l a deixar com estava", Ts: at.Unix()}, llm.Message{Role: "assistant", Content: "Ja està."})
	if again := windTurnMessagesAt("s", turn, "Gràcies", at, 0); again[3].Content != last.Content {
		t.Errorf("prefix changed:\n%q\n%q", again[3].Content, last.Content)
	}
}
