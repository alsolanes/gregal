package jupyter

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

// fakeServer imita el que el Gregal fa servir d'un Jupyter Server: status,
// sessions, interrupt i el websocket dels canals d'un kernel.
type fakeServer struct {
	t           *testing.T
	mu          sync.Mutex
	sessions    []Session
	interrupted chan struct{}
	gotToken    []string
	count       int
}

func newFake(t *testing.T) (*fakeServer, *Client) {
	f := &fakeServer{t: t, interrupted: make(chan struct{}, 1)}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		f.note(r)
		if r.Header.Get("Authorization") != "token secret" {
			http.Error(w, `{"message":"Forbidden"}`, http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("/api/sessions", func(w http.ResponseWriter, r *http.Request) {
		f.note(r)
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Method == http.MethodPost {
			var body struct {
				Path   string `json:"path"`
				Kernel struct {
					Name string `json:"name"`
				} `json:"kernel"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			s := Session{ID: "s1", Path: body.Path}
			s.Kernel.ID, s.Kernel.Name = "k1", body.Kernel.Name
			f.sessions = append(f.sessions, s)
			_ = json.NewEncoder(w).Encode(s)
			return
		}
		_ = json.NewEncoder(w).Encode(f.sessions)
	})
	mux.HandleFunc("/api/kernels/k1/interrupt", func(w http.ResponseWriter, r *http.Request) {
		f.note(r)
		w.WriteHeader(204)
		select {
		case f.interrupted <- struct{}{}:
		default:
		}
	})
	mux.Handle("/api/kernels/k1/channels", websocket.Server{Handler: f.kernel})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	c, err := NewClient(srv.URL, "secret")
	if err != nil {
		t.Fatal(err)
	}
	return f, c
}

func (f *fakeServer) note(r *http.Request) {
	f.mu.Lock()
	f.gotToken = append(f.gotToken, r.Header.Get("Authorization"))
	f.mu.Unlock()
}

func (f *fakeServer) kernel(ws *websocket.Conn) {
	f.note(ws.Request())
	if ws.Request().URL.Query().Get("token") != "" {
		f.t.Error("token must not travel in the URL")
	}
	for {
		var raw string
		if err := websocket.Message.Receive(ws, &raw); err != nil {
			return
		}
		var req wireMsg
		_ = json.Unmarshal([]byte(raw), &req)
		var content struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(req.Content, &content)
		f.mu.Lock()
		f.count++
		n := f.count
		f.mu.Unlock()
		send := func(typ string, parent string, c any) {
			body, _ := json.Marshal(c)
			m := wireMsg{Header: msgHeader{MsgID: randomHex(8), MsgType: typ}, ParentHeader: msgHeader{MsgID: parent}, Content: body, Channel: "iopub"}
			if typ == "execute_reply" {
				m.Channel = "shell"
			}
			out, _ := json.Marshal(m)
			_ = websocket.Message.Send(ws, string(out))
		}
		id := req.Header.MsgID
		send("status", id, map[string]any{"execution_state": "busy"})
		// Un missatge d'un altre client (VS Code) que no s'ha de barrejar.
		send("stream", "other-client", map[string]any{"name": "stdout", "text": "NOT MINE\n"})
		send("execute_input", id, map[string]any{"execution_count": n, "code": content.Code})
		switch content.Code {
		case "sleep":
			<-f.interrupted
			send("error", id, map[string]any{"ename": "KeyboardInterrupt", "evalue": "", "traceback": []string{"\x1b[31mKeyboardInterrupt\x1b[0m"}})
			send("execute_reply", id, map[string]any{"status": "error", "execution_count": n})
		case "progress":
			send("stream", id, map[string]any{"name": "stdout", "text": "10%"})
			send("clear_output", id, map[string]any{"wait": true})
			send("stream", id, map[string]any{"name": "stdout", "text": "100%\n"})
			send("display_data", id, map[string]any{"data": map[string]any{"text/plain": "bar 0"}, "metadata": map[string]any{}, "transient": map[string]any{"display_id": "d1"}})
			send("update_display_data", id, map[string]any{"data": map[string]any{"text/plain": "bar 9"}, "metadata": map[string]any{}, "transient": map[string]any{"display_id": "d1"}})
			send("execute_reply", id, map[string]any{"status": "ok", "execution_count": n})
		default:
			send("stream", id, map[string]any{"name": "stdout", "text": "ho"})
			send("stream", id, map[string]any{"name": "stdout", "text": "la\nadeu\n"})
			send("display_data", id, map[string]any{"data": map[string]any{"image/png": "iVBORw0K", "text/plain": "<Figure>"}, "metadata": map[string]any{}})
			send("execute_result", id, map[string]any{"execution_count": n, "data": map[string]any{"text/plain": "42"}, "metadata": map[string]any{}})
			send("execute_reply", id, map[string]any{"status": "ok", "execution_count": n})
		}
		send("status", id, map[string]any{"execution_state": "idle"})
	}
}

func TestPingNeedsTheToken(t *testing.T) {
	_, c := newFake(t)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	c.Token = "wrong"
	if err := c.Ping(context.Background()); err == nil || !strings.Contains(err.Error(), "Forbidden") {
		t.Fatalf("err = %v", err)
	}
}

func TestSessionIsReusedPerPath(t *testing.T) {
	f, c := newFake(t)
	ctx := context.Background()
	a, err := c.Session(ctx, "anàlisi/vendes.ipynb", "python3")
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.Session(ctx, "anàlisi/vendes.ipynb", "python3")
	if err != nil {
		t.Fatal(err)
	}
	if a.Kernel.ID != "k1" || b.Kernel.ID != a.Kernel.ID || len(f.sessions) != 1 {
		t.Fatalf("sessions = %+v", f.sessions)
	}
}

func connectFake(t *testing.T) (*fakeServer, *Kernel) {
	t.Helper()
	f, c := newFake(t)
	k, err := c.Connect(context.Background(), "k1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = k.Close() })
	return f, k
}

func TestExecuteCollectsOutputs(t *testing.T) {
	_, k := connectFake(t)
	r, err := k.Execute(context.Background(), "print('hola')", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != "ok" || r.ExecCount == nil || *r.ExecCount != 1 || len(r.Outputs) != 3 {
		t.Fatalf("result = %+v %s", r, r.Outputs)
	}
	var stream struct {
		Text []string `json:"text"`
	}
	_ = json.Unmarshal(r.Outputs[0], &stream)
	if strings.Join(stream.Text, "") != "hola\nadeu\n" || len(stream.Text) != 2 {
		t.Fatalf("stream merged into lines: %q", stream.Text)
	}
	text, imgs := OutputsSummary("c1", r.Outputs)
	if strings.Contains(text, "NOT MINE") || !strings.Contains(text, "42") || len(imgs) != 1 {
		t.Fatalf("summary:\n%s", text)
	}
}

func TestExecuteReusesTheSocketWithTheToken(t *testing.T) {
	f, k := connectFake(t)
	for want := 1; want <= 2; want++ {
		r, err := k.Execute(context.Background(), "x", 5*time.Second)
		if err != nil || *r.ExecCount != want {
			t.Fatalf("cell %d: %+v %v", want, r, err)
		}
	}
	for _, tok := range f.gotToken {
		if tok != "token secret" {
			t.Fatalf("request without the token header: %q", tok)
		}
	}
}

func TestExecuteClearAndUpdateDisplay(t *testing.T) {
	_, k := connectFake(t)
	r, err := k.Execute(context.Background(), "progress", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	text, _ := OutputsSummary("c1", r.Outputs)
	if strings.Contains(text, "10%") || !strings.Contains(text, "100%") || !strings.Contains(text, "bar 9") || strings.Contains(text, "bar 0") {
		t.Fatalf("summary:\n%s", text)
	}
}

func TestExecuteTimeoutInterrupts(t *testing.T) {
	_, k := connectFake(t)
	r, err := k.Execute(context.Background(), "sleep", 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	text, _ := OutputsSummary("c1", r.Outputs)
	if r.Status != "timeout" || !strings.Contains(text, "KeyboardInterrupt") || strings.Contains(text, "\x1b") {
		t.Fatalf("status %q:\n%s", r.Status, text)
	}
}

func TestExecuteStopsWithTheTurn(t *testing.T) {
	_, k := connectFake(t)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := k.Execute(ctx, "sleep", time.Minute); err == nil {
		t.Fatal("expected the context error")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("cancel did not return promptly")
	}
}
