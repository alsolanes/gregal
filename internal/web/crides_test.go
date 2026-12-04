package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
)

func cridesServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	s.cfg.Team.People = []config.PersonCfg{{Name: "aleix", GitHub: "asolanes"}}
	return s
}

func callsDo(t *testing.T, h http.HandlerFunc, method, url, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(method, url, strings.NewReader(body)))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestCallsAPIRaiseAnswer(t *testing.T) {
	s := cridesServer(t)
	code, out := callsDo(t, s.handleCalls, "POST", "/api/v2/calls",
		`{"from":"seguretat","to":"aleix","kind":"decision","why":"JWT o sessions?","options":[{"label":"JWT"},{"label":"Sessions"}]}`)
	if code != 200 {
		t.Fatalf("raise %d %v", code, out)
	}
	id := out["call"].(map[string]any)["id"].(string)
	if code, _ := callsDo(t, s.handleCallAnswer, "POST", "/x", `{"id":"`+id+`","answer":"Sessions"}`); code != 400 {
		t.Fatalf("a decision without a reason must be refused, got %d", code)
	}
	if code, out := callsDo(t, s.handleCallAnswer, "POST", "/x", `{"id":"`+id+`","answer":"Sessions","reason":"revocables"}`); code != 200 {
		t.Fatalf("answer %d %v", code, out)
	}
	if code, _ := callsDo(t, s.handleCallAnswer, "POST", "/x", `{"id":"`+id+`","answer":"JWT","reason":"x"}`); code != 409 {
		t.Fatalf("a closed call answers 409, got %d", code)
	}
	_, out = callsDo(t, s.handleCalls, "GET", "/api/v2/calls?state=all", "")
	calls := out["calls"].([]any)
	if len(calls) != 1 || calls[0].(map[string]any)["reason"] != "revocables" {
		t.Fatalf("calls = %v", calls)
	}
}

func TestMentionCallsAndCodeScan(t *testing.T) {
	s := cridesServer(t)
	s.mentionCalls("Brisa", "Això ho ha de decidir @asolanes, no nosaltres.", "rotllana:r1", "rot:m1", "chat")
	s.mentionCalls("Brisa", "Això ho ha de decidir @asolanes, no nosaltres.", "rotllana:r1", "rot:m1", "chat")
	s.mentionCalls("Brisa", "escriu a aleix@exemple.cat", "rotllana:r1", "rot:m2", "chat")
	open, _ := cridaStore().List("open", "aleix")
	if len(open) != 1 || open[0].Kind != "mention" || open[0].From != "Brisa" {
		t.Fatalf("open = %+v", open)
	}
	if err := os.WriteFile(filepath.Join(s.cwd, "main.go"), []byte("package main\n// TODO(@aleix): quina cua?\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out := callsDo(t, s.handleCallScan, "POST", "/api/v2/calls/scan", "")
	if code != 200 || out["found"].(float64) != 1 {
		t.Fatalf("scan %d %v", code, out)
	}
	open, _ = cridaStore().List("open", "aleix")
	if len(open) != 2 || open[1].Link != "main.go:2" {
		t.Fatalf("open = %+v", open)
	}
}

func TestTeamStopSwitch(t *testing.T) {
	s := cridesServer(t)
	if code, out := callsDo(t, s.handleTeamStop, "POST", "/api/v2/team/stop", `{"on":true,"why":"vacances"}`); code != 200 || out["stopped"] != true {
		t.Fatalf("stop %d %v", code, out)
	}
	if err := teamLedger().Check(s.cfg.Team.Budget, "g", "r"); err == nil {
		t.Fatal("the switch must stop the team")
	}
}
