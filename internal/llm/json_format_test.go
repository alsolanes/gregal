package llm

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSONOutputPreservesEvidenceAndLiterals(t *testing.T) {
	doc := "{\n  \"id\": 9834673832444401834302, \"price\": 1.00, \"name\": \"a\\nb\"\n}"
	const minimal = `{"id":9834673832444401834302,"price":1.00,"name":"a\nb"}`
	fenced := "\x60\x60\x60json\r\n" + doc + "\r\n\x60\x60\x60"
	tool := []ToolCall{{ID: "read1"}}
	for _, tc := range []struct {
		mode  JSONFormat
		text  string
		calls []ToolCall
		err   error
		want  string
	}{
		{JSONPlain, fenced, nil, nil, doc}, {JSONCompact, fenced, nil, nil, minimal},
		{JSONCompact, doc, nil, nil, minimal}, {JSONDefault, fenced, nil, nil, fenced},
		{JSONCompact, fenced, tool, nil, fenced}, {JSONCompact, fenced, nil, errors.New("stopped"), fenced},
	} {
		if got := tc.mode.finish(tc.text, tc.calls, tc.err); got != tc.want {
			t.Errorf("%q, want %q", got, tc.want)
		}
	}
	for _, text := range []string{"Warning. " + fenced, fenced + "\nwarning", fenced + fenced, strings.Replace(fenced, "json", "sh", 1), doc + " null", fenced[:18]} {
		if JSONCompact.finish(text, nil, nil) != text {
			t.Errorf("discarded text from %q", text)
		}
	}
}

func TestJSONOutputStreamMatchesFinal(t *testing.T) {
	const fenced = "\x60\x60\x60json\n{\n\"answer\": 42}\n\x60\x60\x60"
	const want = `{"answer":42}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Stream bool `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, chunk := range []string{fenced[:5], fenced[5:19], fenced[19:]} {
				if _, err := fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", chunk); err != nil {
					t.Error(err)
				}
			}
			if _, err := fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"); err != nil {
				t.Error(err)
			}
		} else {
			w.Header().Set("Content-Type", "application/json")
			if _, err := fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":%q}}]}`, fenced); err != nil {
				t.Error(err)
			}
		}
	}))
	defer srv.Close()
	client := New()
	target := Target{BaseURL: srv.URL + "/v1", Model: "demo"}
	h := []Message{{Role: "user", Content: "Reply only in JSON", ExactOutput: true, JSONFormat: JSONCompact}}
	raw, _ := json.Marshal(h)
	if strings.Contains(string(raw), "JSONFormat") {
		t.Fatal("leaked request metadata")
	}
	var deltas []string
	got, _, _, err := client.ChatStreamWithToolsFO(t.Context(), target, nil, h, .5, 256, nil, func(s string) { deltas = append(deltas, s) }, nil, nil)
	if err != nil || len(deltas) != 1 || deltas[0] != want || got != want {
		t.Fatalf("stream %q answer %q err %v", deltas, got, err)
	}
	if got, _, _, err := client.ChatWithToolsFO(t.Context(), target, nil, h, .5, 256, nil, nil); err != nil || got != want {
		t.Fatalf("nonstream %q %v", got, err)
	}
	if got, _, err := client.ChatFO(t.Context(), target, nil, h, .5, 256, nil); err != nil || got != want {
		t.Fatalf("chat %q %v", got, err)
	}
	h[0].JSONFormat = JSONDefault
	deltas = nil
	got, _, _, err = client.ChatStreamWithToolsFO(t.Context(), target, nil, h, .5, 256, nil, func(s string) { deltas = append(deltas, s) }, nil, nil)
	if err != nil || got != fenced || strings.Join(deltas, "") != fenced {
		t.Fatalf("unconstrained stream changed %q %q %v", deltas, got, err)
	}
}
