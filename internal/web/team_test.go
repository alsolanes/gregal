package web

import (
	"bytes"

	"encoding/json"

	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gregal/internal/config"
)

func TestTeamAPIRealHandoffs(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
			Tools []any `json:"tools"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid model request")
		}
		if len(body.Tools) != 0 {
			t.Error("team must not expose tools")
		}
		call := calls.Add(1)
		if call > 1 && !strings.Contains(body.Messages[len(body.Messages)-1].Content, "deliverable:\nresult") {
			t.Error("missing previous result")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"result"}}]}`))
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: provider.URL + "/v1"}}
	s.cfg.Roles = map[string]config.Role{s.role: {Provider: "local", Model: "test-model"}}
	w := httptest.NewRecorder()
	s.handleTeamRun(w, httptest.NewRequest("POST", "/api/v2/team/run", strings.NewReader(`{"task":"report","lang":"ca"}`)))
	if calls.Load() != 4 || !strings.Contains(w.Body.String(), `"type":"done"`) || strings.Count(w.Body.String(), `"type":"handoff"`) != 4 {
		t.Fatalf("calls=%d body=%s", calls.Load(), w.Body.String())
	}
	if s.flowRunning {
		t.Fatal("busy guard leaked")
	}
}

func TestTeamRequiresAuthentication(t *testing.T) {
	s := goalTestServer(t)
	s.SetToken("synthetic-team-auth")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("POST", "/api/v2/team/run", strings.NewReader(`{"task":"x"}`)))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status=%d", w.Code)
	}
}

// Reproducció de l'incident: el pla entra, les branques es pengen (servidor
// local saturat) i el timeout ha de reportar failed, mai cancelled/Stopped.
func TestTeamHungBranchesReportFailedNotStopped(t *testing.T) {
	oldTimeout := teamRunTimeout
	teamRunTimeout = 300 * time.Millisecond
	defer func() { teamRunTimeout = oldTimeout }()
	prevLog := log.Default().Writer()
	var logBuf lockedBuffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(prevLog)

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid model request")
			return
		}
		text := ""
		for _, m := range body.Messages {
			text += "\n" + m.Content
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(text, "concise plan") {
			w.Write([]byte(`{"choices":[{"message":{"content":"plan ok"}}]}`))
			return
		}
		<-r.Context().Done()
		w.WriteHeader(http.StatusGatewayTimeout)
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: provider.URL + "/v1"}}
	s.cfg.Roles = map[string]config.Role{s.role: {Provider: "local", Model: "test-model"}}
	w := httptest.NewRecorder()
	s.handleTeamRun(w, httptest.NewRequest("POST", "/api/v2/team/run", strings.NewReader(`{"task":"report","lang":"ca"}`)))
	body := w.Body.String()
	if !strings.Contains(body, `"type":"failed"`) {
		t.Fatalf("hung branches must report failed: %s", body)
	}
	if strings.Contains(body, `"type":"cancelled"`) {
		t.Fatalf("timeout must never look like a user stop: %s", body)
	}
	if !strings.Contains(body, `"agent":"coordinator"`) {
		t.Fatalf("plan stage never ran: %s", body)
	}
	if !strings.Contains(logBuf.String(), "team run failed after") {
		t.Fatalf("terminal line missing: %q", logBuf.String())
	}
	if s.flowRunning {
		t.Fatal("busy guard leaked")
	}
}

// L'error real d'un rol ha de sortir al terminal sanejat: és l'únic lloc
// on es pot diagnosticar una fallada que la UI amaga per seguretat.
func TestTeamRoleErrorLoggedSanitized(t *testing.T) {
	prevLog := log.Default().Writer()
	var logBuf lockedBuffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(prevLog)

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"error":"upstream https://models.example.net/v1?key=S3CR3T boom"}`))
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: provider.URL + "/v1"}}
	s.cfg.Roles = map[string]config.Role{s.role: {Provider: "local", Model: "test-model"}}
	w := httptest.NewRecorder()
	s.handleTeamRun(w, httptest.NewRequest("POST", "/api/v2/team/run", strings.NewReader(`{"task":"report"}`)))
	body := w.Body.String()
	if !strings.Contains(body, `"type":"failed"`) {
		t.Fatalf("provider error must report failed: %s", body)
	}
	logged := logBuf.String()
	if !strings.Contains(logged, "team role coordinator error:") {
		t.Fatalf("role error missing from terminal log: %q", logged)
	}
	for _, secret := range []string{"S3CR3T", "models.example.net"} {
		if strings.Contains(logged, secret) {
			t.Fatalf("log leaks provider details: %q", logged)
		}
	}
}

// Réplica de l'incident: el reviewer treballa una estona i el proveïdor
// falla tard (502 amb cos sensible). Ha de dir failed, mai cancelled, i
// el terminal ho ha de dir sanejat.
func TestTeamReviewerLateErrorReportsFailed(t *testing.T) {
	prevLog := log.Default().Writer()
	var logBuf lockedBuffer
	log.SetOutput(&logBuf)
	defer log.SetOutput(prevLog)

	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid model request")
			return
		}
		text := ""
		for _, m := range body.Messages {
			text += "\n" + m.Content
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(text, "Return exactly one JSON object"):
			time.Sleep(2 * time.Second)
			w.WriteHeader(http.StatusBadGateway)
			w.Write([]byte(`{"error":"upstream https://models.example.net/v1?key=S3CR3T"}`))
		case strings.Contains(text, "concise plan"):
			w.Write([]byte(`{"choices":[{"message":{"content":"plan ok"}}]}`))
		default:
			w.Write([]byte(`{"choices":[{"message":{"content":"branch ok"}}]}`))
		}
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: provider.URL + "/v1"}}
	s.cfg.Roles = map[string]config.Role{s.role: {Provider: "local", Model: "test-model"}}
	w := httptest.NewRecorder()
	s.handleTeamRun(w, httptest.NewRequest("POST", "/api/v2/team/run", strings.NewReader(`{"task":"report"}`)))
	body := w.Body.String()
	if !strings.Contains(body, `"type":"failed"`) {
		t.Fatalf("late reviewer error must report failed: %s", body)
	}
	if strings.Contains(body, `"type":"cancelled"`) {
		t.Fatalf("reviewer error must never look like a stop: %s", body)
	}
	logged := logBuf.String()
	if !strings.Contains(logged, "team role reviewer error:") {
		t.Fatalf("reviewer error missing from terminal log: %q", logged)
	}
	for _, secret := range []string{"S3CR3T", "models.example.net"} {
		if strings.Contains(logged, secret) {
			t.Fatalf("log leaks provider details: %q", logged)
		}
	}
	if s.flowRunning {
		t.Fatal("busy guard leaked")
	}
}

// Un flow vàlid i propi s'executa de cap a cap pel mateix SSE.
func TestTeamCustomFlowRunsEndToEnd(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid model request")
			return
		}
		text := ""
		for _, m := range body.Messages {
			text += "\n" + m.Content
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(text, "Return exactly one JSON object") {
			w.Write([]byte(`{"choices":[{"message":{"content":"{\"approved\": true, \"feedback\": \"\", \"deliverable\": \"custom done\"}"}}]}`))
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"custom draft"}}]}`))
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: provider.URL + "/v1"}}
	s.cfg.Roles = map[string]config.Role{s.role: {Provider: "local", Model: "test-model"}}
	flow := `{"nodes":[
		{"id":"boss","role":"coordinator","mode":"task","instruction":"Plan briefly."},
		{"id":"maker","role":"builder","mode":"task","instruction":"Build it."},
		{"id":"judge","role":"reviewer","mode":"review"}],
		"edges":[
		{"from":"boss","to":"maker","kind":"data"},
		{"from":"maker","to":"judge","kind":"data"}],
		"output":"judge","max_rounds":0}`
	w := httptest.NewRecorder()
	s.handleTeamRun(w, httptest.NewRequest("POST", "/api/v2/team/run", strings.NewReader(`{"task":"x","flow":`+flow+`}`)))
	body := w.Body.String()
	if !strings.Contains(body, `"type":"done"`) || !strings.Contains(body, "custom done") {
		t.Fatalf("custom flow did not finish: %s", body)
	}
	if strings.Contains(body, `"type":"failed"`) || strings.Contains(body, `"type":"cancelled"`) {
		t.Fatalf("custom flow reported failure: %s", body)
	}
	if s.flowRunning {
		t.Fatal("busy guard leaked")
	}
}

// lockedBuffer recull el log dels tests de l'equip. Les branques que han
// fet timeout encara poden escriure-hi un instant després que el handler
// torni; bytes.Buffer sol no és segur entre goroutines (go test -race).
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
