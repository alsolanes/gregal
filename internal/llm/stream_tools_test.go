package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// sseToolsServer emet cada payload com un event `data:` i tanca amb [DONE].
func sseToolsServer(t *testing.T, payloads ...any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		var req chatRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		if !req.Stream {
			t.Errorf("la petició ha d'anar amb stream:true")
		}
		if len(req.Tools) == 0 {
			t.Errorf("la petició ha de portar tools: és tot el sentit d'aquesta via")
		}
		for _, p := range payloads {
			b, _ := json.Marshal(p)
			_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		}
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func delta(d map[string]any, finish string) map[string]any {
	ch := map[string]any{"delta": d}
	if finish != "" {
		ch["finish_reason"] = finish
	}
	return map[string]any{"choices": []any{ch}}
}

func tcDelta(index int, id, name, args string) map[string]any {
	fn := map[string]any{}
	if name != "" {
		fn["name"] = name
	}
	if args != "" {
		fn["arguments"] = args
	}
	tc := map[string]any{"index": index, "function": fn}
	if id != "" {
		tc["id"] = id
		tc["type"] = "function"
	}
	return map[string]any{"tool_calls": []any{tc}}
}

var specsProva = []ToolSpec{{Name: "glob", Description: "x", Parameters: map[string]any{"type": "object"}}}

// El cas de debò: text en directe seguit d'una crida que arriba a trossos
// (id+nom primer, arguments en tres bocins), i una segona crida per l'índex 1
// intercalada. S'han de reconstruir senceres i en ordre.
func TestChatStreamWithToolsReconstrueixLesCrides(t *testing.T) {
	srv := sseToolsServer(t,
		delta(map[string]any{"content": "Deixa'm "}, ""),
		delta(map[string]any{"content": "mirar."}, ""),
		delta(tcDelta(0, "c1", "glob", ""), ""),
		delta(tcDelta(0, "", "", `{"pat`), ""),
		delta(tcDelta(1, "c2", "grep", `{"pattern":"TODO"}`), ""),
		delta(tcDelta(0, "", "", `tern":"*`), ""),
		delta(tcDelta(0, "", "", `.go"}`), ""),
		delta(map[string]any{}, "tool_calls"),
	)
	defer srv.Close()

	var tokens []string
	content, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "revisa"}}, 0.4, 4096, specsProva,
		func(s string) { tokens = append(tokens, s) }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if content != "Deixa'm mirar." || strings.Join(tokens, "") != content {
		t.Fatalf("content=%q tokens=%q", content, tokens)
	}
	if len(calls) != 2 {
		t.Fatalf("volia 2 crides, tinc %d: %+v", len(calls), calls)
	}
	if calls[0].ID != "c1" || calls[0].Function.Name != "glob" || calls[0].Function.Arguments != `{"pattern":"*.go"}` || calls[0].Type != "function" {
		t.Fatalf("crida 0 mal reconstruïda: %+v", calls[0])
	}
	if calls[1].ID != "c2" || calls[1].Function.Name != "grep" || calls[1].Function.Arguments != `{"pattern":"TODO"}` {
		t.Fatalf("crida 1 mal reconstruïda: %+v", calls[1])
	}
}

func TestChatStreamWithToolsNoExecutaCridaIncompleta(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, `data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"write","arguments":"{\"path\":"}}]}}]}`+"\n\n")
		// Simula una connexió tallada mentre arribaven els arguments de l'eina.
	}))
	defer srv.Close()

	_, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "fes-ho"}}, 0.5, 100, nil, nil, nil)
	var interrupted *StreamInterruptedError
	if !errors.As(err, &interrupted) || len(calls) != 0 {
		t.Fatalf("calls=%+v err=%v: no s'ha d'executar cap crida de tool parcial", calls, err)
	}
}

// Failover: si el primari ja ha emès tokens, no es reintenta (no es poden
// retirar); si falla abans d'emetre res, sí.
func TestChatStreamWithToolsFONoRepeteixTokens(t *testing.T) {
	fails := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", 503)
	}))
	defer fails.Close()
	ok := sseToolsServer(t, delta(map[string]any{"content": "del fallback"}, "stop"))
	defer ok.Close()

	notified := ""
	content, _, usedFb, err := New().ChatStreamWithToolsFO(context.Background(),
		Target{BaseURL: fails.URL, Model: "prim"}, &Target{BaseURL: ok.URL, Model: "fb"},
		[]Message{{Role: "user", Content: "x"}}, 0.4, 256, specsProva, nil, nil, func(m string) { notified = m })
	if err != nil || !usedFb || content != "del fallback" || notified != "fb" {
		t.Fatalf("content=%q usedFb=%v notified=%q err=%v", content, usedFb, notified, err)
	}
}

// Proxy que ignora stream:true i torna el JSON sencer (i els fakes dels
// tests de la web, que fan el mateix): s'ha de llegir igualment, amb el text
// arribant a onToken d'un sol cop i les tool_calls ja muntades.
func TestChatStreamWithToolsAcceptaJSONSenseSSE(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"miro","tool_calls":[{"id":"c1","function":{"name":"glob","arguments":"{\"pattern\":\"*.go\"}"}}]},"finish_reason":"tool_calls"}]}`)
	}))
	defer srv.Close()
	var tokens []string
	content, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "revisa"}}, 0.4, 4096, specsProva, func(s string) { tokens = append(tokens, s) }, nil)
	if err != nil {
		t.Fatal(err)
	}
	if content != "miro" || len(tokens) != 1 || tokens[0] != "miro" {
		t.Fatalf("content=%q tokens=%q", content, tokens)
	}
	if len(calls) != 1 || calls[0].Function.Name != "glob" || calls[0].Type != "function" {
		t.Fatalf("calls=%+v", calls)
	}
}

var specsDues = []ToolSpec{
	{Name: "read", Parameters: map[string]any{"type": "object", "properties": map[string]any{"path": map[string]any{"type": "string"}}}},
	{Name: "grep", Parameters: map[string]any{"type": "object", "properties": map[string]any{"pattern": map[string]any{"type": "string"}}}},
}

// sseCru emet cada línia tal qual com un event `data:`: per als deltes que
// tcDelta no sap fer (sense camp index, amb id buit).
func sseCru(t *testing.T, events ...string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, e := range events {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", e)
		}
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
}

func cridesStream(t *testing.T, srv *httptest.Server) []ToolCall {
	t.Helper()
	defer srv.Close()
	_, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "x"}}, 0, 0, specsDues, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return calls
}

// volDuesCrides comprova read(a.go) i grep(x) senceres, cadascuna amb un id
// propi que no és buit.
func volDuesCrides(t *testing.T, calls []ToolCall) {
	t.Helper()
	if len(calls) != 2 {
		t.Fatalf("volia 2 crides, tinc %d: %+v", len(calls), calls)
	}
	if calls[0].Function.Name != "read" || calls[0].Function.Arguments != `{"path":"a.go"}` {
		t.Fatalf("crida 0: %+v", calls[0])
	}
	if calls[1].Function.Name != "grep" || calls[1].Function.Arguments != `{"pattern":"x"}` {
		t.Fatalf("crida 1: %+v", calls[1])
	}
	if calls[0].ID == "" || calls[1].ID == "" || calls[0].ID == calls[1].ID {
		t.Fatalf("cada crida ha de tenir un id propi: %q i %q", calls[0].ID, calls[1].ID)
	}
}

// Servidors que posen index 0 a totes les crides: abans sortia una sola
// crida «readgrep» amb dos objectes JSON enganxats als arguments, i cap error.
func TestChatStreamWithToolsMateixIndexDuesCrides(t *testing.T) {
	calls := cridesStream(t, sseCru(t,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_a","type":"function","function":{"name":"read","arguments":"{\"path\":\"a.go\"}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_b","type":"function","function":{"name":"grep","arguments":"{\"pattern\":\"x\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
	))
	volDuesCrides(t, calls)
	if calls[0].ID != "call_a" || calls[1].ID != "call_b" {
		t.Fatalf("els ids del servidor es conserven: %q %q", calls[0].ID, calls[1].ID)
	}
}

// Sense camp index (es llegeix com a 0) i amb la segona crida a trossos: els
// bocins sense id ni nom van a la crida que s'està muntant, no a la primera.
func TestChatStreamWithToolsSenseIndex(t *testing.T) {
	calls := cridesStream(t, sseCru(t,
		`{"choices":[{"delta":{"tool_calls":[{"id":"call_a","type":"function","function":{"name":"read","arguments":"{\"path\":\"a.go\"}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"id":"call_b","type":"function","function":{"name":"grep","arguments":"{\"pat"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"function":{"arguments":"tern\":\"x\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
	))
	volDuesCrides(t, calls)
}

// Mateix índex i id buit a totes: només el nom diu que comença una crida
// nova, i cal donar-los un id perquè qui les executa les desa per id.
func TestChatStreamWithToolsMateixIndexSenseID(t *testing.T) {
	calls := cridesStream(t, sseCru(t,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"","type":"function","function":{"name":"read","arguments":"{\"path\":\"a.go\"}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"","type":"function","function":{"name":"grep","arguments":"{\"pattern\":\"x\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
	))
	volDuesCrides(t, calls)
}

// Índexs correctes però ids buits: dues crides amb id "" es trepitjaven a
// qualsevol mapa per id.
func TestChatStreamWithToolsIDsBuitsRebenID(t *testing.T) {
	calls := cridesStream(t, sseCru(t,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"","type":"function","function":{"name":"read","arguments":"{\"path\":\"a.go\"}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":1,"id":"","type":"function","function":{"name":"grep","arguments":"{\"pattern\":\"x\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
	))
	volDuesCrides(t, calls)
	// Entre respostes tampoc no es repeteixen (la neteja de l'historial va
	// per id).
	altres := cridesStream(t, sseCru(t,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"name":"read","arguments":"{\"path\":\"a.go\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
	))
	if len(altres) != 1 || altres[0].ID == "" || altres[0].ID == calls[0].ID || altres[0].ID == calls[1].ID {
		t.Fatalf("id repetit entre respostes: %+v i %+v", altres, calls)
	}
}

// El stream de sempre no canvia: id i nom només al primer delta de cada
// índex, arguments en molts bocins, tres crides intercalades (dues a la
// mateixa eina) i un bocí que deixa els arguments de la primera com a JSON
// sencer abans que arribin els de les altres.
func TestChatStreamWithToolsStreamNormalIntacte(t *testing.T) {
	srv := sseToolsServer(t,
		delta(tcDelta(0, "c1", "read", ""), ""),
		delta(tcDelta(1, "c2", "read", ""), ""),
		delta(tcDelta(0, "", "", `{"pa`), ""),
		delta(tcDelta(1, "", "", `{"path"`), ""),
		delta(tcDelta(0, "", "", `th":"a.go"}`), ""),
		delta(tcDelta(2, "c3", "grep", ""), ""),
		delta(tcDelta(1, "", "", `:"b.go"}`), ""),
		delta(tcDelta(2, "", "", `{"pattern":`), ""),
		delta(tcDelta(2, "", "", `"x"}`), ""),
		delta(map[string]any{}, "tool_calls"),
	)
	defer srv.Close()
	_, calls, err := New().ChatStreamWithTools(context.Background(), srv.URL, "", "m",
		[]Message{{Role: "user", Content: "x"}}, 0, 0, specsDues, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	vol := [][3]string{{"c1", "read", `{"path":"a.go"}`}, {"c2", "read", `{"path":"b.go"}`}, {"c3", "grep", `{"pattern":"x"}`}}
	if len(calls) != len(vol) {
		t.Fatalf("volia %d crides, tinc %d: %+v", len(vol), len(calls), calls)
	}
	for i, v := range vol {
		if calls[i].ID != v[0] || calls[i].Function.Name != v[1] || calls[i].Function.Arguments != v[2] || calls[i].Type != "function" {
			t.Fatalf("crida %d: %+v, volia %v", i, calls[i], v)
		}
	}
}

// Servidors que generen un id nou a cada bocí: un id diferent a mig argument
// i sense nom és la mateixa crida, no una de nova sense nom.
func TestChatStreamWithToolsIDQueCanviaACadaTros(t *testing.T) {
	calls := cridesStream(t, sseCru(t,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"x1","type":"function","function":{"name":"read","arguments":""}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"x2","function":{"arguments":"{\"path\":"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"x3","function":{"arguments":"\"a.go\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
	))
	if len(calls) != 1 || calls[0].Function.Name != "read" || calls[0].Function.Arguments != `{"path":"a.go"}` || calls[0].ID == "" {
		t.Fatalf("calls=%+v", calls)
	}
}

func TestNovaCrida(t *testing.T) {
	fes := func(id, name, args string) *ToolCall {
		tc := &ToolCall{ID: id, Type: "function"}
		tc.Function.Name, tc.Function.Arguments = name, args
		return tc
	}
	for _, c := range []struct {
		desc     string
		cur      *ToolCall
		id, name string
		vol      bool
	}{
		{"entrada buida: el delta l'omple", fes("", "", ""), "c1", "read", false},
		{"bocí d'arguments", fes("c1", "read", `{"pa`), "", "", false},
		{"nom a trossos, encara sense arguments", fes("c1", "re", ""), "", "ad", false},
		{"id diferent amb nom", fes("c1", "read", `{"pa`), "c2", "grep", true},
		{"id diferent sense nom, crida sencera", fes("c1", "read", `{}`), "c2", "", true},
		{"id diferent sense nom, a mig argument", fes("c1", "read", `{"pa`), "c2", "", false},
		{"sense ids, nom nou i crida sencera", fes("", "read", `{"path":"a"}`), "", "grep", true},
		{"sense ids, nom nou però arguments a mitges", fes("", "read", `{"pa`), "", "grep", false},
		{"mateix id repetit: no es parteix", fes("c1", "read", `{"path":"a"}`), "c1", "read", false},
		{"id que arriba tard amb el nom, crida sencera", fes("", "read", `{"path":"a"}`), "c2", "grep", true},
	} {
		if got := novaCrida(c.cur, c.id, c.name); got != c.vol {
			t.Errorf("%s: novaCrida=%v, volia %v", c.desc, got, c.vol)
		}
	}
}

// Les respostes sense stream passen per la mateixa reparació: ids buits o
// repetits reben un id propi i els bons es conserven.
func TestChatWithToolsIDsBuitsRebenID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"","tool_calls":[`+
			`{"id":"","function":{"name":"read","arguments":"{\"path\":\"a.go\"}"}},`+
			`{"function":{"name":"grep","arguments":"{\"pattern\":\"x\"}"}},`+
			`{"id":"bo","function":{"name":"read","arguments":"{\"path\":\"b.go\"}"}},`+
			`{"id":"bo","function":{"name":"read","arguments":"{\"path\":\"c.go\"}"}}`+
			`]},"finish_reason":"tool_calls"}]}`)
	}))
	defer srv.Close()
	comprova := func(calls []ToolCall, err error) {
		t.Helper()
		if err != nil || len(calls) != 4 {
			t.Fatalf("calls=%+v err=%v", calls, err)
		}
		vist := map[string]bool{}
		for _, c := range calls {
			if c.ID == "" || vist[c.ID] {
				t.Fatalf("id buit o repetit: %+v", calls)
			}
			vist[c.ID] = true
		}
		if calls[2].ID != "bo" {
			t.Fatalf("l'id del servidor es conserva a la primera crida que el porta: %+v", calls)
		}
	}
	msgs := []Message{{Role: "user", Content: "x"}}
	_, calls, err := New().ChatWithTools(context.Background(), srv.URL, "", "m", msgs, 0, 0, specsDues)
	comprova(calls, err)
	// I el proxy que respon JSON sencer a una petició amb stream.
	_, calls, err = New().ChatStreamWithTools(context.Background(), srv.URL, "", "m", msgs, 0, 0, specsDues, nil, nil)
	comprova(calls, err)
}
