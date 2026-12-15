package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestLocalProfile(t *testing.T) {
	p := LocalSetup{Service: "halogen", URL: "http://127.0.0.1:8731/v1", Models: []LocalChoice{{ID: "chat/1", Kind: "chat"}, {ID: "art", Kind: "image"}, {ID: "private", Kind: "chat"}}}
	file := filepath.Join(t.TempDir(), "A", "conn.gregal-local.json")
	if err := p.WriteProfile(file, "art", ""); err == nil {
		t.Fatal("image model accepted for chat")
	}
	if err := p.WriteProfile(file, "chat/1", "unknown"); err == nil {
		t.Fatal("unknown image accepted")
	}
	if err := p.WriteProfile(file, "chat/1", "art"); err != nil {
		t.Fatal(err)
	}
	if err := p.WriteProfile(file, "private", ""); !os.IsExist(err) {
		t.Fatal("overwritten", err)
	}
	raw, err := os.ReadFile(file)
	if err != nil || bytes.Contains(raw, []byte("private")) {
		t.Fatal("unexpected data")
	}
	q, err := ReadLocalProfile(file)
	if err != nil || q.Service != p.Service || q.Model != "chat/1" || q.ImageModel != "art" || q.URL != p.URL {
		t.Fatal(q, err)
	}
	for _, change := range [][2]string{
		{"gregal-local-v1", "gregal-local-v2"}, {"halogen", "remote"},
		{"{", `{"key":"sk-test",`}, {"{", `{"model":"chat/2",`}, {"{", `{"id":null,`},
		{"chat/1", " "}, {"chat/1", strings.Repeat("x", 257)}, {"chat/1", strings.Repeat("è", 129)},
		{"chat/1", `a\u2069x`}, {"chat/1", `a\u001B[1m`}, {"chat/1", "a\xff"}, {"chat/1", `\uD800`},
		{p.URL, "http://remote.invalid"}, {p.URL, "http://localhost:0"}, {p.URL, "http://localhost:999999"},
		{p.URL, "http://127.0.0.1/secret"}, {p.URL, "http://localhost/v1?key=x"}, {p.URL, "http://127.1:1234/v1"},
		{"}", "}{}"}, {"}", strings.Repeat(" ", 4096) + "}"}, {`"art"`, "null"},
	} {
		next := strings.Replace(string(raw), change[0], change[1], 1)
		if err := os.WriteFile(file, []byte(next), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadLocalProfile(file); err == nil {
			t.Errorf("accepted %q", change[0])
		}
	}
}

func TestLocalProbeTools(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("OPENAI_API_KEY", "never-ship-this")
	for _, tc := range []struct {
		mode, reason string
		calls        int
	}{
		{"ok", "", 2}, {"text", "", 2}, {"wrong", "followup", 2}, {"loop", "followup", 2},
		{"no-call", "tools", 1}, {"wrong-name", "tools", 1}, {"multi", "tools", 1},
		{"bad-arg", "arguments", 1}, {"duplicate", "arguments", 1}, {"redirect", "http", 1},
		{"limit", "invalid", 1}, {"truncated", "invalid", 1}, {"empty", "invalid", 1}, {"http", "http", 1},
		{"unadvertised", "", 0},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization")+r.Header.Get("X-Api-Key") != "" {
					t.Error("wrong endpoint or credentials")
				}
				raw, _ := io.ReadAll(r.Body)
				if bytes.Contains(raw, []byte("never-ship-this")) {
					t.Error("credential leak")
				}
				var req struct {
					Model     string
					Messages  []map[string]any
					Tools     []map[string]any
					MaxTokens int `json:"max_tokens"`
					Stream    bool
				}
				if json.Unmarshal(raw, &req) != nil || req.Stream || req.MaxTokens != 384 || len(req.Tools) != 1 || req.Model != "chat/1" {
					t.Error("unexpected request")
					return
				}
				call := `{"id":"id1","type":"function","function":{"name":"gregal_probe","arguments":"{\"value\":37}"}}`
				if n == 1 {
					if len(req.Messages) != 1 || req.Messages[0]["role"] != "user" {
						t.Error("sent history")
					}
					switch tc.mode {
					case "redirect":
						http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
						return
					case "http":
						http.Error(w, "private error text", 400)
						return
					case "limit":
						if _, err := fmt.Fprint(w, strings.Repeat(" ", 1<<20)); err != nil {
							t.Error(err)
						}
						return
					case "empty":
						if _, err := fmt.Fprint(w, "{}"); err != nil {
							t.Error(err)
						}
						return
					case "no-call":
						if _, err := fmt.Fprint(w, `{"choices":[{"message":{"content":"private error text"}}]}`); err != nil {
							t.Error(err)
						}
						return
					case "text":
						if _, err := fmt.Fprint(w, `{"choices":[{"message":{"content":"<tool_call>{\"name\":\"gregal_probe\",\"arguments\":{\"value\":37}}</tool_call>"}}]}`); err != nil {
							t.Error(err)
						}
						return
					case "bad-arg":
						call = strings.Replace(call, "37", "38", 1)
					case "duplicate":
						call = strings.Replace(call, "37", `11,\"value\":37`, 1)
					case "wrong-name":
						call = strings.Replace(call, "gregal_probe", "write", 1)
					case "multi":
						call += "," + call
					case "truncated":
						if _, err := fmt.Fprintf(w, `{"choices":[{"finish_reason":"length","message":{"tool_calls":[%s]}}]}`, call); err != nil {
							t.Error(err)
						}
						return
					}
					if _, err := fmt.Fprintf(w, `{"choices":[{"message":{"reasoning_content":"private reasoning","tool_calls":[%s]}}]}`, call); err != nil {
						t.Error(err)
					}
					return
				}
				if n != 2 || len(req.Messages) != 3 {
					t.Error("bad followup")
					return
				}
				m, reply := req.Messages[1], req.Messages[2]
				if tc.mode != "text" && (m["reasoning_content"] != "private reasoning" || reply["tool_call_id"] != "id1") {
					t.Error("lost provider context")
				}
				if reply["role"] != "tool" || m["role"] != "assistant" {
					t.Error("wrong roles")
				}
				var answer struct{ Code string }
				data, _ := reply["content"].(string)
				if json.Unmarshal([]byte(data), &answer) != nil || !strings.HasPrefix(answer.Code, "MAR-") {
					t.Error("missing synthetic challenge")
				}
				if tc.mode == "wrong" {
					answer.Code = "private error text"
				}
				if tc.mode == "loop" {
					if _, err := fmt.Fprintf(w, `{"choices":[{"message":{"content":%q,"tool_calls":[%s]}}]}`, answer.Code, call); err != nil {
						t.Error(err)
					}
					return
				}
				if _, err := fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, answer.Code); err != nil {
					t.Error(err)
				}
			}))
			defer s.Close()
			p := LocalSetup{Service: "halogen", URL: s.URL + "/v1", Models: []LocalChoice{{ID: "chat/1", Kind: "chat"}}}
			if tc.mode == "unadvertised" {
				p.Models = nil
			}
			report, err := p.ProbeTools(t.Context(), "chat/1")
			if int(calls.Load()) != tc.calls || report.Requests != tc.calls {
				t.Fatal("wrong number of attempts", report)
			}
			if tc.calls == 0 {
				if err == nil {
					t.Error("model outside catalogue")
				}
				return
			}
			raw, _ := json.Marshal(report)
			if err != nil || report.Recovered != (tc.mode == "text") || report.Tool != (tc.calls == 2) || report.Followup != (tc.reason == "") || report.Problem != tc.reason || strings.Contains(string(raw), "private") {
				t.Fatal(string(raw), err)
			}
		})
	}
}
