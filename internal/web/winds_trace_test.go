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

	"gregal/internal/config"
)

func TestWindTraceFilePreviewKeepsPathsAndCountsInsteadOfBrokenJSON(t *testing.T) {
	assert := func(name string, args map[string]any, numbers map[string]int) {
		t.Helper()
		args["path"] = "projectes/port/index.html"
		b, _ := json.Marshal(args)
		w := newWindWork()
		w.add(name, string(b), "", nil)
		for i, raw := range []string{windTraceTool(name, string(b)).Args, w.message().Steps[0].Args} {
			var obj map[string]any
			if json.Unmarshal([]byte(raw), &obj) != nil || obj["path"] != args["path"] || obj["summarized"] != true ||
				len(raw) > windWorkEditMax {
				t.Fatalf("bad preview: %.120s", raw)
			}
			// The live view never shows file content; what the wind keeps for its
			// next turn has the start of each edit, not of a whole new file.
			if kept := i == 1 && name != "write"; strings.Contains(raw, "PRIVATE") != kept {
				t.Errorf("%s content kept=%v expected %v: %.200s", name, !kept, kept, raw)
			}
			for key, n := range numbers {
				if obj[key] != float64(n) {
					t.Errorf("%s count in %s, expected %d", key, raw, n)
				}
			}
		}
	}
	body := strings.Repeat("<a>PRIVATE</a>\n", 500)
	assert("write", map[string]any{"content": body}, map[string]int{"lines": 500})
	assert("edit", map[string]any{"old_string": body, "new_string": "sol\nmar"}, map[string]int{"removed": 500, "added": 2})
	assert("patch", map[string]any{"edits": []any{map[string]string{"new_string": body}}}, map[string]int{"edit_count": 1})
}

// El rastre surt del bucle de debò quan el torn el demana: raonament,
// crida amb arguments i resultat, en ordre; sense demanar-lo, res.
func TestWindLoopTraceCarriesThinkingArgsAndResult(t *testing.T) {
	run := func(ctx context.Context) []windTrace {
		var calls atomic.Int32
		provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			if calls.Add(1) == 1 {
				fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"Primer miro els fitxers.\"}}]}\n\n")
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
		var got []windTrace
		res, err := s.runReadOnlyLoopForRoleStream(ctx, "mira", 3, p, s.cfg.Roles["chat"], func(kind, text string) {
			if kind == "trace" {
				var tr windTrace
				if err := json.Unmarshal([]byte(text), &tr); err != nil {
					t.Fatalf("trace il·legible: %s", text)
				}
				got = append(got, tr)
			}
		})
		if err != nil || res.text != "Fet" {
			t.Fatalf("loop err=%v reply=%q", err, res.text)
		}
		return got
	}

	if got := run(context.Background()); len(got) != 0 {
		t.Fatalf("sense withWindTrace no hi ha d'haver rastre: %+v", got)
	}
	got := run(withWindTrace(context.Background()))
	var kinds []string
	for _, tr := range got {
		kinds = append(kinds, tr.Kind)
	}
	if strings.Join(kinds, ",") != "thinking,tool,tool_result" {
		t.Fatalf("ordre del rastre = %v", kinds)
	}
	if got[0].Text != "Primer miro els fitxers." || got[0].Step != 1 {
		t.Fatalf("raonament = %+v", got[0])
	}
	if got[1].Tool != "glob" || got[1].ID == "" || !strings.Contains(got[1].Args, `"*.md"`) {
		t.Fatalf("crida = %+v", got[1])
	}
	if got[2].ID != got[1].ID || got[2].OK == nil || !*got[2].OK {
		t.Fatalf("resultat = %+v", got[2])
	}
}

// El flux del xat d'un vent demana el rastre i el passa tal qual com a
// event «trace» (additiu: els clients antics no el coneixen i l'ignoren).
func TestWindChatStreamForwardsTrace(t *testing.T) {
	s := remindTestServer(t)
	old := windLoopStream
	defer func() { waitBackground(); windLoopStream = old }()
	windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), _ ...*routedRole) (exploracio, error) {
		if _, on := takeWindTrace(ctx); !on {
			t.Errorf("el torn en directe no demana el rastre")
		}
		emit("trace", `{"kind":"tool","step":1,"id":"t1","tool":"read","args":"{\"path\":\"index.html\"}"}`)
		emit("token", "Llest")
		return exploracio{text: "Llest"}, nil
	}
	req := httptest.NewRequest("POST", "/api/winds/chat/stream", strings.NewReader(`{"wind":"xaloc","message":"mira-ho"}`))
	rec := httptest.NewRecorder()
	s.handleWindChatStream(rec, req)
	raw := rec.Body.String()
	tr := strings.Index(raw, "event: trace")
	dn := strings.Index(raw, "event: done")
	if tr < 0 || dn < 0 || tr > dn {
		t.Fatalf("falta el trace abans del done:\n%s", raw)
	}
	if !strings.Contains(raw, `"args":"{\"path\":\"index.html\"}"`) {
		t.Fatalf("el trace no porta els arguments:\n%s", raw)
	}
}

func TestWindTraceTrimsAndHidesSecrets(t *testing.T) {
	long := strings.Repeat("é", 3000) // 6000 bytes
	start := windTraceTool("bash", `{"command":"`+long+`"}`)
	if len(start.Args) > windTraceArgsMax+len("…") || !strings.HasSuffix(start.Args, "…") {
		t.Fatalf("arguments sense retallar: %d bytes", len(start.Args))
	}
	res := windTraceResult("t1", "bash", long, nil)
	if len(res.Result) > windTraceResultMax+len("…") || !strings.HasSuffix(res.Result, "…") || res.OK == nil || !*res.OK {
		t.Fatalf("resultat = %d bytes ok=%v", len(res.Result), res.OK)
	}
	if !strings.HasPrefix(trimTrace(long, 5), "éé") || strings.ContainsRune(trimTrace(long, 5), '�') {
		t.Fatalf("talla un caràcter per la meitat: %q", trimTrace(long, 5))
	}
	fail := windTraceResult("t2", "bash", "", errors.New("exit status 2"))
	if fail.OK == nil || *fail.OK || !strings.Contains(fail.Result, "exit status 2") {
		t.Fatalf("error = %+v", fail)
	}
	if s := windTraceTool("secret", `{"name":"github"}`); s.Args != "" {
		t.Fatalf("secret amb arguments: %+v", s)
	}
	if s := windTraceResult("t3", "secret", "valor", nil); s.Result != "" {
		t.Fatalf("secret amb resultat: %+v", s)
	}
}

func TestWindTraceThinkingIsBatchedAndCapped(t *testing.T) {
	var out []string
	b := &windThinkBuf{out: func(s string) { out = append(out, s) }}
	b.add("hola ")
	if len(out) != 0 {
		t.Fatalf("un fragment curt no surt sol: %v", out)
	}
	b.flush()
	if len(out) != 1 || out[0] != "hola " {
		t.Fatalf("flush = %v", out)
	}
	for i := 0; i < 200; i++ {
		b.add(strings.Repeat("x", 100))
	}
	b.flush()
	total := 0
	for _, s := range out {
		total += len(s)
	}
	if total > windTraceThinkMax+len("…") {
		t.Fatalf("raonament sense sostre: %d bytes", total)
	}
	if len(out) > 60 {
		t.Fatalf("massa events: %d", len(out))
	}
}

func TestWindTraceNotInherited(t *testing.T) {
	ctx, on := takeWindTrace(withWindTrace(context.Background()))
	if !on {
		t.Fatal("el bucle no veu el rastre")
	}
	if _, inner := takeWindTrace(ctx); inner {
		t.Fatal("un bucle de dins (consulta) hereta el rastre")
	}
}
