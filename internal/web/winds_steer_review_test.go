package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// Intervene precisely when the server makes the live approval visible.
type windChangeDuringReview struct {
	*httptest.ResponseRecorder
	intervene func()
}

func (w *windChangeDuringReview) Write(b []byte) (int, error) {
	n, err := w.ResponseRecorder.Write(b)
	if w.intervene != nil && strings.Contains(string(b), "event: approve_request") {
		fn := w.intervene
		w.intervene = nil
		fn()
	}
	return n, err
}

func TestWindCorrectionDuringSkillReview(t *testing.T) {
	for _, approve := range []bool{false, true} {
		t.Run(fmt.Sprintf("approvalRacesCorrection=%t", approve), func(t *testing.T) {
			shortLive(t)
			const correction = "Para i explica el procediment sense desar res."
			var calls atomic.Int32
			model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				messages := windTestToolRequest(t, w, r)
				if messages == nil {
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				if calls.Add(1) == 1 {
					_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"propose\",\"function\":{\"name\":\"skill\",\"arguments\":%q}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", proposalArgs)
					return
				}
				raw, _ := json.Marshal(messages)
				if strings.Count(string(raw), correction) != 1 || !strings.Contains(string(raw), "NOT EXECUTED") {
					t.Errorf("wrong correction or outcome, instruction count %d, skipped %t", strings.Count(string(raw), correction), strings.Contains(string(raw), "NOT EXECUTED"))
				}
				_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Compara els imports nets i bruts.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
			}))
			t.Cleanup(model.Close)
			s := decisionServer(t, model)
			var id string
			stream := &windChangeDuringReview{ResponseRecorder: httptest.NewRecorder(), intervene: func() {
				asks := pendingWindAsks(s)
				if len(asks) != 1 {
					t.Errorf("requests: %d", len(asks))
					return
				}
				id = asks[0].ID
				if approve {
					resp := answerWindAsk(t, s, fmt.Sprintf(`{"key":%q,"approve":true}`, id))
					if resp.Code != http.StatusOK {
						t.Error(resp.Code)
					}
				}
				rec := httptest.NewRecorder()
				body, _ := json.Marshal(map[string]any{"wind": "xaloc", "text": correction, "interrupt": true})
				s.handleWindSteer(rec, httptest.NewRequest("POST", "/api/winds/steer", strings.NewReader(string(body))))
				if rec.Code != http.StatusOK {
					t.Error(rec.Code)
				}
			}}
			body := strings.NewReader(`{"wind":"xaloc","message":"Aprèn aquest procediment"}`)
			s.handleWindChatStream(stream, httptest.NewRequest("POST", "/api/winds/chat/stream", body))
			assertSupersededReview(t, s, id, correction, approve, calls.Load())
		})
	}
}

func assertSupersededReview(t *testing.T, s *Server, id, correction string, approve bool, count int32) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(s.windSkillsDir("xaloc"), "quarterly-proof.md")); !os.IsNotExist(err) {
		t.Error("the unstarted skill save ran after interruption")
	}
	if id == "" || len(pendingWindAsks(s)) != 0 || count != 2 || !strings.Contains(threadText(s), "Compara els imports nets") || strings.Count(threadText(s), correction) != 1 {
		t.Fatalf("id=%q, pending=%d, calls=%d, thread=%s", id, len(pendingWindAsks(s)), count, threadText(s))
	}
	late := answerWindAsk(t, s, fmt.Sprintf(`{"key":%q,"approve":true}`, id))
	if late.Code == http.StatusOK && (!approve || !strings.Contains(late.Body.String(), `"duplicate":true`)) {
		t.Fatal("the obsolete decision was still executable")
	}
}
