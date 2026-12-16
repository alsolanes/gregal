package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/gdocs"
	"gregal/internal/llm"
)

func TestDocAssistantModelLock(t *testing.T) {
	s := backlogServer(t)
	s.cfg.Providers["other"] = config.Provider{BaseURL: "https://other.invalid", APIKey: "private-token"}
	for name, role := range s.cfg.Roles {
		role.FallbackModel = "alternate"
		role.FallbackProvider = "other"
		s.cfg.Roles[name] = role
	}
	st, _ := gdocs.Open(s.cwd)
	doc, e := st.Create("Title", "Text", gdocs.AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	url := "/api/docs/" + doc.ID + "/ask"
	rec := docReq(s, (*Server).handleDocAsk, "GET", url, "", doc.ID)
	var status struct {
		Local  bool
		Target string
		Model  string
	}
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &status) != nil || !status.Local || status.Model != "m" || len(status.Target) != 64 || strings.Contains(rec.Body.String(), "private-token") || strings.Contains(rec.Body.String(), "127.0.") {
		t.Fatal(rec.Body.String())
	}
	prepare := func(key string) (docAskRun, int, error) {
		req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(fmt.Sprintf(`{"message":"Pregunta","target":%q,"read_only":true,"photos":true}`, key)))
		req.SetPathValue("id", doc.ID)
		return s.docAskPrepare(httptest.NewRecorder(), req)
	}
	for _, key := range []string{"", status.Target} {
		run, code, e := prepare(key)
		if e != nil || code != 0 || run.fb != nil || run.photos || !run.readOnly {
			t.Fatalf("fallback or wrong permissions: %d %v", code, e)
		}
	}
	s.cfg.Providers["p"] = config.Provider{BaseURL: "http://localhost:3001/v1"}
	if _, code, e := prepare(status.Target); e == nil || code != 409 {
		t.Fatalf("model changed: %d %v", code, e)
	}
}

func TestDocAssistantReadOnlyCannotBeBypassed(t *testing.T) {
	var n atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Tools []struct {
				Function struct {
					Name       string
					Parameters struct {
						Properties map[string]struct{ Enum []string }
					}
				}
			}
		}
		if e := json.NewDecoder(r.Body).Decode(&req); e != nil {
			t.Error(e)
		}
		if len(req.Tools) != 1 || req.Tools[0].Function.Name != "doc" || !slices.Equal(req.Tools[0].Function.Parameters.Properties["action"].Enum, []string{"read"}) {
			t.Error("wrong schema")
		}
		w.Header().Set("Content-Type", "application/json")
		if n.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"tool_calls":[{"id":"c1","type":"function","function":{"name":"doc","arguments":"{\"action\":\"insert\",\"md\":\"Should fail\"}"}}]}}]}`))
		} else {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Resposta."}}]}`))
		}
	}))
	defer server.Close()
	s := backlogServer(t)
	s.cfg.Providers["p"] = config.Provider{BaseURL: server.URL + "/v1"}
	st, _ := gdocs.Open(s.cwd)
	doc, _ := st.Create("Title", "Original", gdocs.AuthorUser)
	rec := docReq(s, (*Server).handleDocAsk, "POST", "/api/docs/x/ask", `{"message":"Llegeix","read_only":true}`, doc.ID)
	got, _ := st.Get(doc.ID)
	if got.Version != doc.Version || !strings.Contains(rec.Body.String(), `"ok":false`) || !strings.Contains(rec.Body.String(), `"changed":0`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDocAssistantBatchAndVersion(t *testing.T) {
	s := backlogServer(t)
	st, _ := gdocs.Open(s.cwd)
	d, e := st.CreateDeck("Deck")
	if e != nil {
		t.Fatal(e)
	}
	apply := func(raw string) (string, error) {
		q, e := parseDocCall(raw)
		if e != nil {
			return "", e
		}
		return applyDocCall(st, &d, q, false)
	}
	if _, e = apply(`{"action":"insert","slides":[{"layout":"title","title":"A"},{"layout":"invalid"}]}`); e == nil {
		t.Fatal("partial acceptance")
	}
	current, _ := st.Get(d.ID)
	if current.Version != d.Version {
		t.Fatal("invalid batch persisted")
	}
	if _, e = apply(`{"action":"insert","slides":[{"layout":"title","title":"A","notes":"Keep"},{"layout":"big_number","number":32}]}`); e != nil {
		t.Fatal(e)
	}
	if len(d.Blocks) != 2 || d.Blocks[1].Slide.Number != "32" || d.Version != current.Version+1 {
		t.Fatal(d)
	}
	first := d.Blocks[0]
	if _, e = apply(fmt.Sprintf(`{"action":"replace","block":%q,"slide":{"title":"B"}}`, first.ID)); e != nil {
		t.Fatal(e)
	}
	if d.Blocks[0].Slide.Notes != "Keep" || first.Slide.Title != "A" || d.Blocks[0].Slide.Title != "B" {
		t.Fatal(d.Blocks[0])
	}
	person := *d.Blocks[0].Slide
	person.Title = "Manual"
	other, e := st.ReplaceSlide(d.ID, first.ID, person, gdocs.AuthorUser, d.Version)
	if e != nil {
		t.Fatal(e)
	}
	if e = st.MarkSeen(s.id, d.ID, other.Version); e != nil {
		t.Fatal(e)
	}
	if _, e = apply(fmt.Sprintf(`{"action":"replace","block":%q,"slide":{"title":"Late"}}`, first.ID)); !errors.Is(e, gdocs.ErrNewerVersion) {
		t.Fatalf("stale edit %v", e)
	}
	read, _ := st.Get(d.ID)
	if read.Blocks[0].Slide.Title != "Manual" {
		t.Fatal("manual edit lost")
	}
}

func TestDocAssistantSheetAndBudget(t *testing.T) {
	s := backlogServer(t)
	st, _ := gdocs.Open(s.cwd)
	d, _ := st.CreateSheet("Budget", "Expenses", gdocs.AuthorUser)
	q, e := parseDocCall(`{"action":"set_cells","block":"Expenses","cells":{"A1":"Budget","A2":32.5,"A3":"=A2*2"},"frozen":true,"formats":{"A2":{"number":"currency"}}}`)
	if e != nil {
		t.Fatal(e)
	}
	receipt, e := applyDocCall(st, &d, q, false)
	if e != nil || d.Blocks[0].Values["A3"] != "65" || !strings.Contains(receipt, "65") || !d.Blocks[0].Frozen || d.Blocks[0].Formats["A2"].Number != "currency" {
		t.Fatalf("receipt %+v %v", receipt, e)
	}
	msgs := []llm.Message{{Role: "system", Content: "trusted\nOPEN FILE " + strings.Repeat("data", 10000)}, {Role: "user", Content: "old"}, {Role: "assistant", Content: "history"}, {Role: "user", Content: "latest"}}
	msgs = append(msgs, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "a"}}}, llm.Message{Role: "tool", ToolCallID: "a", Content: "result"})
	fit, n, e := fitDocs(8192, 4000, msgs)
	if e != nil || len(fit) != 4 || fit[1].Content != "latest" || fit[3].Content != "result" || len(fit[0].Content) >= len(msgs[0].Content) || llm.EstimateTokens(fit)+n > 8192 {
		t.Fatalf("budget %v, %d %d", e, len(fit), n)
	}
}

// docSequence exercises the public SSE route and OpenAI-compatible wire client
// together. It never uses configured credentials or an external endpoint.
func docSequence(t *testing.T, fn func(int, []llm.Message) llm.Message) (*Server, *gdocs.Store, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []llm.Message }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			http.Error(w, "bad request", 400)
			return
		}
		answer := fn(int(calls.Add(1)), req.Messages)
		w.Header().Set("Content-Type", "application/json")
		if e := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": answer}}}); e != nil {
			t.Error(e)
		}
	}))
	t.Cleanup(mock.Close)
	s := backlogServer(t)
	s.cfg.Providers["p"] = config.Provider{BaseURL: mock.URL + "/v1"}
	st, e := gdocs.Open(s.cwd)
	if e != nil {
		t.Fatal(e)
	}
	return s, st, &calls
}

func docInstruction(name, raw string) llm.ToolCall {
	c := llm.ToolCall{ID: "c1", Type: "function"}
	c.Function.Name, c.Function.Arguments = name, raw
	return c
}

func TestDocAskCalafPhotoFailure(t *testing.T) {
	s, st, _ := docSequence(t, func(step int, msgs []llm.Message) llm.Message {
		m := llm.Message{Role: "assistant"}
		switch step {
		case 1:
			for i := 0; i < 3; i++ {
				c := docInstruction("doc_photo", `{"query":""}`)
				c.ID = fmt.Sprintf("p%d", i)
				m.ToolCalls = append(m.ToolCalls, c)
			}
		case 2:
			m.ToolCalls = []llm.ToolCall{docInstruction("doc_theme", `{"accent":"112233"}`)}
		case 4:
			m.ToolCalls = []llm.ToolCall{docInstruction("doc", `{"action":"insert","slides":[{"layout":"title","title":"Calaf"}]}`)}
		case 5:
			m.ToolCalls = []llm.ToolCall{docInstruction("doc", `{"action":"insert","slides":[{"layout":"title","title":"Calaf"},{"layout":"title","title":"Mercat"},{"layout":"title","title":"Patrimoni"},{"layout":"title","title":"Entorn"}]}`)}
		default:
			m.Content = "Fet."
		}
		return m
	})
	d, err := st.CreateDeck("Demo")
	if err != nil {
		t.Fatal(err)
	}
	body := docReq(s, (*Server).handleDocAsk, "POST", "/api/docs/x/ask", `{"message":"fes el document amb 4 slides sobre Calaf","photos":true}`, d.ID).Body.String()
	last, err := st.Get(d.ID)
	if err != nil || len(last.Blocks) != 4 || strings.Count(body, "photo_unavailable") != 1 || !strings.Contains(body, "event: reset") || !strings.Contains(body, "event: done") {
		t.Fatalf("%v %s", err, body)
	}
}

func TestDocCreateRequiresContent(t *testing.T) {
	for _, correct := range []bool{false, true} {
		t.Run(fmt.Sprintf("correct_%t", correct), func(t *testing.T) {
			s, st, n := docSequence(t, func(step int, msgs []llm.Message) llm.Message {
				msg := llm.Message{Role: "assistant"}
				switch step {
				case 1:
					msg.ToolCalls = []llm.ToolCall{docInstruction("doc_theme", `{"accent":"112233"}`)}
				case 3:
					users := 0
					for _, m := range msgs {
						if m.Role == "user" {
							users++
							if !strings.Contains(m.Content, "Crea una diapositiva") || !strings.Contains(m.Content, "missing") {
								t.Errorf("missing brief + reminder: %q", m.Content)
							}
						}
					}
					if users != 1 {
						t.Errorf("%d user messages", users)
					}
					if correct {
						msg.ToolCalls = []llm.ToolCall{docInstruction("doc", `{"action":"insert","slides":[{"layout":"title","title":"Llevant"}]}`)}
					} else {
						msg.Content = "Ja està."
					}
				default:
					msg.Content = "Ja està."
				}
				return msg
			})
			d, err := st.CreateDeck("Demo")
			if err != nil {
				t.Fatal(err)
			}
			rec := docReq(s, (*Server).handleDocAsk, "POST", "/api/docs/x/ask", `{"message":"Crea una diapositiva","create":true}`, d.ID)
			body := rec.Body.String()
			last, err := st.Get(d.ID)
			if err != nil || rec.Code != 200 || s.docUndo == nil || s.docUndo.expected != last.Version || !strings.Contains(body, "event: undo") || strings.Count(body, "event: reset") != 1 {
				t.Fatalf("no checkpoint: %s (%v)", body, err)
			}
			if correct {
				if n.Load() != 4 || len(last.Blocks) != 1 || last.Blocks[0].Slide.Title != "Llevant" || last.Version != d.Version+2 || !strings.Contains(body, "event: done") || !strings.Contains(body, `"changed":2`) {
					t.Fatalf("recovery failed\n%s\n%+v", body, last)
				}
			} else if n.Load() != 3 || len(last.Blocks) != 0 || !strings.Contains(body, "event: error") || strings.Contains(body, "event: done") {
				t.Fatalf("false completion\n%s\n%+v", body, last)
			}
		})
	}
}

func TestDocAskReplayStopsDuplicates(t *testing.T) {
	s, st, _ := docSequence(t, func(step int, _ []llm.Message) llm.Message {
		msg := llm.Message{Role: "assistant", Content: "Fet."}
		if step <= 3 {
			raw := []string{`{"action":"insert","md":"Segon"}`, `{"action":"read"}`, `{"md": "Segon", "action": "insert"}`}[step-1]
			msg.ToolCalls = []llm.ToolCall{docInstruction("doc", raw)}
			msg.Content = ""
		}
		return msg
	})
	d, _ := st.Create("Prova", "Primer", gdocs.AuthorUser)
	rec := docReq(s, (*Server).handleDocAsk, "POST", "/api/docs/x/ask", fmt.Sprintf(`{"base_version":%d,"message":"Afegeix Segon"}`, d.Version), d.ID)
	got, err := st.Get(d.ID)
	body := rec.Body.String()
	if err != nil || len(got.Blocks) != 2 || got.Version != d.Version+1 || !strings.Contains(body, `"action":"duplicate"`) || !strings.Contains(body, "event: error") || !strings.Contains(body, "event: undo") || strings.Contains(body, "event: done") {
		t.Fatalf("replay or false claim: %v %+v\n%s", err, got, body)
	}
}

func TestDocAskRejectsStaleAndOversizedBatches(t *testing.T) {
	s, st, n := docSequence(t, func(_ int, _ []llm.Message) llm.Message {
		var calls []llm.ToolCall
		for i := range docAskMaxCalls + 1 {
			c := docInstruction("doc", fmt.Sprintf(`{"action":"insert","md":"Fila %d"}`, i))
			c.ID = fmt.Sprintf("call-%d", i)
			calls = append(calls, c)
		}
		return llm.Message{Role: "assistant", ToolCalls: calls}
	})
	d, _ := st.Create("Prova", "Inicial", gdocs.AuthorUser)
	url := "/api/docs/x/ask"
	bad := docReq(s, (*Server).handleDocAsk, "POST", url, `{"message":"Fes","base_version":997}`, d.ID)
	if bad.Code != 409 || n.Load() != 0 {
		t.Fatal(bad.Body.String())
	}
	rec := docReq(s, (*Server).handleDocAsk, "POST", url, `{"message":"Fes"}`, d.ID)
	got, _ := st.Get(d.ID)
	if got.Version != d.Version || n.Load() != 1 || !strings.Contains(rec.Body.String(), "event: error") || strings.Contains(rec.Body.String(), "event: tool") || s.docUndo != nil {
		t.Fatalf("executed part of invalid batch:\n%s", rec.Body.String())
	}
}
