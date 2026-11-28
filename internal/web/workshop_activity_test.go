package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
)

func workshopSnapshotForTest(s *Server) *workshopActivity {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.workshopSnapshotLocked()
}

type workshopProviderMessage struct {
	Role       string `json:"role"`
	Name       string `json:"name"`
	Content    string `json:"content"`
	ToolCallID string `json:"tool_call_id"`
}

type workshopProviderRequest struct {
	Model    string                    `json:"model"`
	Stream   bool                      `json:"stream"`
	Messages []workshopProviderMessage `json:"messages"`
}

func workshopFunctionCall(id, name, arguments string) map[string]any {
	return map[string]any{
		"id": id, "type": "function",
		"function": map[string]string{"name": name, "arguments": arguments},
	}
}

func workshopProviderResponse(w http.ResponseWriter, stream bool, content string, calls ...map[string]any) {
	message := map[string]any{"role": "assistant", "content": content}
	if len(calls) > 0 {
		message["tool_calls"] = calls
	}
	if !stream {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": message, "finish_reason": map[bool]string{true: "tool_calls", false: "stop"}[len(calls) > 0]}},
		})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	delta := map[string]any{}
	if content != "" {
		delta["content"] = content
	}
	if len(calls) > 0 {
		delta["tool_calls"] = calls
	}
	finish := "stop"
	if len(calls) > 0 {
		finish = "tool_calls"
	}
	for _, event := range []any{
		map[string]any{"choices": []any{map[string]any{"delta": delta, "finish_reason": finish}}},
	} {
		data, _ := json.Marshal(event)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
	}
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
}

func workshopLiveActivity(t *testing.T, handler http.Handler, sessionID string) *workshopActivity {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/sessions/live?session="+sessionID, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("live sessions returned %d: %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Sessions []struct {
			ID       string            `json:"id"`
			Activity *workshopActivity `json:"activity"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode live sessions: %v", err)
	}
	for _, session := range got.Sessions {
		if session.ID == sessionID {
			return session.Activity
		}
	}
	t.Fatalf("session %q missing from live sessions: %s", sessionID, rec.Body.String())
	return nil
}

func TestWorkshopActivityTracksDelegatesThroughLiveSessionsHTTP(t *testing.T) {
	childReady := make(chan struct{}, 2)
	providerCalls := make(chan string, 10000)
	releaseChildren := make(chan struct{})
	var childrenReleased bool
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request workshopProviderRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		providerCalls <- fmt.Sprintf("model=%s stream=%t path=%s", request.Model, request.Stream, r.URL.Path)
		lastRole, lastToolCall := "", ""
		for _, message := range request.Messages {
			lastRole, lastToolCall = message.Role, message.ToolCallID
		}
		switch request.Model {
		case "parent-model":
			plain := false
			for _, message := range request.Messages {
				if message.Role == "user" && strings.Contains(message.Content, "plain turn") {
					plain = true
				}
			}
			if plain {
				workshopProviderResponse(w, request.Stream, "plain turn finished without delegating")
				return
			}
			delegated := false
			for _, message := range request.Messages {
				// tool results never carry "name" on the wire (strict
				// providers reject it), so match the echoed tool_call_id.
				if message.Role == "tool" && message.ToolCallID == "parent-delegate" {
					delegated = true
				}
			}
			if delegated {
				workshopProviderResponse(w, request.Stream, "parent finished")
				return
			}
			args, _ := json.Marshal(map[string]any{"tasks": []any{
				map[string]string{"prompt": "inspect first child"},
				map[string]string{"prompt": "inspect second child"},
			}})
			workshopProviderResponse(w, request.Stream, "", workshopFunctionCall("parent-delegate", "delegate", string(args)))
		case "child-model":
			if lastRole == "tool" && lastToolCall == "child-read" {
				// Non-blocking: a duplicate barrier hit must not wedge the
				// fixture handler; later assertions catch real loops.
				select {
				case childReady <- struct{}{}:
				default:
				}
				select {
				case <-releaseChildren:
				case <-time.After(8 * time.Second):
					http.Error(w, "test child wait timed out", http.StatusGatewayTimeout)
					return
				}
				workshopProviderResponse(w, request.Stream, "child finished after reading")
				return
			}
			args, _ := json.Marshal(map[string]string{"path": "workshop-fixture.txt"})
			workshopProviderResponse(w, request.Stream, "", workshopFunctionCall("child-read", "read", string(args)))
		default:
			http.Error(w, "unexpected model: "+request.Model, http.StatusBadRequest)
		}
	}))
	defer provider.Close()

	server := hubTestServer(t)
	server.cfg.Providers["p"] = config.Provider{BaseURL: provider.URL}
	server.cfg.Roles["code"] = config.Role{Provider: "p", Model: "parent-model", ContextWindow: 32768, MaxTokens: 1024}
	server.cfg.Roles["delegate"] = config.Role{Provider: "p", Model: "child-model", ContextWindow: 32768, MaxTokens: 1024}
	server.cfg.Permissions.Tools = map[string]string{"delegate": "allow", "read": "allow"}
	// The fixture listens on 127.0.0.1, which counts as a one-slot local
	// server; this test needs both children alive at once.
	server.cfg.Agent.ParallelSubagents = 2
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "workshop-fixture.txt"), []byte("child-read-marker\n"), 0600); err != nil {
		t.Fatal(err)
	}
	server.mu.Lock()
	server.cwd = workspace
	server.policy.ProjectDir = workspace
	server.policy.Tools = server.cfg.Permissions.Tools
	server.mode = agent.ModeCode
	server.mu.Unlock()

	hub := server.Hub()
	const sessionID = "workshop-integration"
	_ = hub.Session(sessionID)
	handler := hub.Handler()
	turnDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		req := httptest.NewRequest(http.MethodPost, "/api/agent", strings.NewReader(`{"task":"delegate twice and inspect the fixture"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Gregal-Session", sessionID)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		turnDone <- rec
	}()
	defer func() {
		if !childrenReleased {
			close(releaseChildren)
		}
		select {
		case <-turnDone:
		case <-time.After(2 * time.Second):
		}
	}()

	for i := 0; i < 2; i++ {
		select {
		case <-childReady:
		case <-time.After(6 * time.Second):
			var calls []string
			for len(providerCalls) > 0 {
				calls = append(calls, <-providerCalls)
			}
			select {
			case result := <-turnDone:
				t.Fatalf("only %d children reached the post-read barrier; provider calls=%v; agent=%d %s", i, calls, result.Code, result.Body.String())
			default:
				t.Fatalf("only %d children reached the post-read barrier; provider calls=%v", i, calls)
			}
		}
	}

	var active *workshopActivity
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		active = workshopLiveActivity(t, handler, sessionID)
		if active != nil && len(active.Agents) == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if active == nil || active.State == "completed" || len(active.Agents) != 2 {
		t.Fatalf("live activity did not expose both active children: %+v", active)
	}
	seen := map[string]bool{}
	for _, child := range active.Agents {
		if child.ID == "" || seen[child.ID] {
			t.Fatalf("child ids must be distinct: %+v", active.Agents)
		}
		seen[child.ID] = true
		if child.Status != agent.DelegateWorking || child.Model != "child-model" ||
			child.Step < 1 || child.MaxSteps != 12 || child.Tool != "read" ||
			!strings.Contains(child.Output, "child-read-marker") {
			t.Errorf("child progress did not show the read before completion: %+v", child)
		}
	}

	close(releaseChildren)
	childrenReleased = true
	var turn *httptest.ResponseRecorder
	select {
	case turn = <-turnDone:
	case <-time.After(6 * time.Second):
		t.Fatal("parent turn did not finish after releasing the children")
	}
	if turn.Code != http.StatusOK {
		t.Fatalf("agent endpoint returned %d: %s", turn.Code, turn.Body.String())
	}
	completed := workshopLiveActivity(t, handler, sessionID)
	if completed == nil || completed.State != "completed" || len(completed.Agents) != 2 {
		t.Fatalf("completed workshop snapshot was not retained: %+v", completed)
	}
	for _, child := range completed.Agents {
		if child.Status != agent.DelegateCompleted || !strings.Contains(child.Output, "child finished after reading") {
			t.Errorf("completed child missing final output: %+v", child)
		}
	}

	secondReq := httptest.NewRequest(http.MethodPost, "/api/agent", strings.NewReader(`{"task":"start a second plain turn"}`))
	secondReq.Header.Set("Content-Type", "application/json")
	secondReq.Header.Set("X-Gregal-Session", sessionID)
	secondRec := httptest.NewRecorder()
	handler.ServeHTTP(secondRec, secondReq)
	if secondRec.Code != http.StatusOK {
		t.Fatalf("second agent endpoint returned %d: %s", secondRec.Code, secondRec.Body.String())
	}
	reset := workshopLiveActivity(t, handler, sessionID)
	if reset == nil || reset.State != "completed" || reset.Task != "start a second plain turn" || len(reset.Agents) != 0 {
		t.Fatalf("new turn did not reset the retained child activity: %+v", reset)
	}
}

func TestFinishTeamErrorNeverStoresProviderURLs(t *testing.T) {
	s := hubTestServer(t)
	generation := s.beginWorkshop("team task", "team-model", 0)
	s.finishWorkshop(generation, fmt.Errorf("provider https://models.example.net/v1?key=S3CR3T: HTTP 502"))
	snap := workshopSnapshotForTest(s)
	if snap.State != "failed" {
		t.Fatalf("provider error must read failed: %+v", snap)
	}
	for _, secret := range []string{"S3CR3T", "models.example.net"} {
		if strings.Contains(snap.Message, secret) {
			t.Fatalf("room message leaks provider details: %q", snap.Message)
		}
	}
}

func TestStopRunFiresTeamCancel(t *testing.T) {
	s := hubTestServer(t)
	fired := false
	s.mu.Lock()
	s.teamCancel = func() { fired = true }
	s.mu.Unlock()
	w := httptest.NewRecorder()
	s.handleCancel(w, httptest.NewRequest("POST", "/api/agent/cancel", nil))
	if !fired {
		t.Fatal("stopRun must fire the team cancel slot")
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out["cancelled"] != true {
		t.Fatalf("cancel must report stopped: %s", w.Body.String())
	}
}
