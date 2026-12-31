package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func histDeProva(passos int) []llm.Message {
	h := []llm.Message{{Role: "system", Content: "sys"}, {Role: "user", Content: "Tasca: arregla el bug"}}
	for i := 0; i < passos; i++ {
		c := crida("read", `{"path":"f.go"}`)
		h = append(h, llm.Message{Role: "assistant", Content: "", ToolCalls: []llm.ToolCall{c}})
		h = append(h, llm.Message{Role: "tool", ToolCallID: c.ID, Name: "read", Content: strings.Repeat("línia de codi\n", 200)})
	}
	return h
}

func TestPruneToolOutputsNomesLesVelles(t *testing.T) {
	h := histDeProva(15)
	out, n := PruneToolOutputs(h)
	if n != 15-KeepRecentToolOutputs {
		t.Fatalf("emmascarades %d", n)
	}
	// Les últimes sencers; les altres, una nota recuperable que diu què
	// es va demanar; l'original intacte.
	tools := 0
	for i := len(out) - 1; i >= 0; i-- {
		if out[i].Role != "tool" {
			continue
		}
		tools++
		llarg := len(out[i].Content) > 2000
		if tools <= KeepRecentToolOutputs && !llarg {
			t.Fatalf("resultat recent %d retallat", tools)
		}
		if tools > KeepRecentToolOutputs && (llarg || !strings.Contains(out[i].Content, "[output of `read f.go` cleared")) {
			t.Fatalf("resultat vell %d no emmascarat: %q", tools, out[i].Content)
		}
		if out[i].ToolCallID == "" || out[i-1].Role != "assistant" {
			t.Fatal("emmascarar no pot separar una crida del seu resultat")
		}
	}
	if len(h[2+1].Content) < 2000 {
		t.Fatal("l'historial original s'ha modificat")
	}
	// Idempotent: una segona passada no torna a comptar.
	if _, n2 := PruneToolOutputs(out); n2 != 0 {
		t.Fatalf("segona passada retalla %d", n2)
	}
}

func TestSafeCutNoComencaPerTool(t *testing.T) {
	h := histDeProva(5)  // system, user, (assistant, tool) x5 = 12
	cut := SafeCut(h, 3) // 12-3 = 9 → tool; ha de recular a l'assistant (8)
	if h[cut].Role == "tool" || cut != 8 {
		t.Fatalf("cut=%d role=%s", cut, h[cut].Role)
	}
	// El tall es menja la consigna: torna davant de la cua com a user.
	tk := TrimKeepSafe(h, 3)
	if tk[0].Role != "system" || tk[1].Role != "user" || !strings.Contains(tk[1].Content, "arregla el bug") || tk[2].Role != "assistant" || len(tk) != 6 {
		t.Fatalf("trim: %d msgs, %s %s", len(tk), tk[0].Role, tk[1].Role)
	}
	if SafeCut([]llm.Message{{Role: "user", Content: "x"}}, 4) != 0 {
		t.Fatal("historial curt: tall a 0")
	}
}

func servidorResum(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "RESUM: s'ha llegit f.go deu vegades."}}}})
	}))
}

func TestMakeRoomEnEtapes(t *testing.T) {
	srv := servidorResum(t)
	defer srv.Close()
	client := llm.New()
	prim := llm.Target{BaseURL: srv.URL, Model: "m"}
	h := histDeProva(12)
	// Finestra gran: no fa res.
	if r := MakeRoom(context.Background(), client, prim, nil, "", h, 1_000_000); r.Changed() {
		t.Fatal("amb finestra gran no s'ha de tocar res")
	}
	// Finestra mitjana: el retall de sortides velles ja basta.
	tok := llm.EstimateTokens(h)
	r := MakeRoom(context.Background(), client, prim, nil, "", h, int(float64(tok)*0.9))
	if r.Pruned == 0 || r.Summarized || r.Trimmed || len(r.Hist) != len(h) {
		t.Fatalf("etapa 1: %+v", r.Note())
	}
	// Finestra petita: cal resum; queda system + resum + cua, cap tool orfe.
	r = MakeRoom(context.Background(), client, prim, nil, "", h, 800)
	if !r.Summarized || r.Trimmed {
		t.Fatalf("etapa 2: %s (err %v)", r.Note(), r.Err)
	}
	if r.Hist[0].Role != "system" || !strings.Contains(r.Hist[1].Content, "RESUM: s'ha llegit") || !strings.Contains(r.Hist[1].Content, "Tasca: arregla el bug") {
		t.Fatalf("capçalera: %q / %q", r.Hist[0].Role, r.Hist[1].Content)
	}
	if r.Hist[2].Role == "tool" {
		t.Fatal("la cua comença per un tool orfe")
	}
	if r.After >= r.Before || !strings.Contains(r.Note(), "resumits") {
		t.Fatalf("no ha reduït: %s", r.Note())
	}
	// Sense client (o resum fallit): retall segur, amb la tasca al davant.
	r = MakeRoom(context.Background(), nil, prim, nil, "", h, 800)
	if !r.Trimmed || r.Summarized || r.Hist[0].Role != "system" || r.Hist[1].Role != "user" || !strings.Contains(r.Hist[1].Content, "arregla el bug") {
		t.Fatalf("etapa 3: %s / %s %s", r.Note(), r.Hist[1].Role, r.Hist[1].Content)
	}
}

func TestMakeRoomDeixaMargeSiLaCuaRecentEsGrossa(t *testing.T) {
	srv := servidorResum(t)
	defer srv.Close()
	client := llm.New()
	prim := llm.Target{BaseURL: srv.URL, Model: "m"}
	h := histDeProva(6)
	gros := strings.Repeat("sortida d'eina molt llarga\n", 300)
	for i := 0; i < 3; i++ {
		c := crida("read", `{"path":"gran.go"}`)
		h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}})
		h = append(h, llm.Message{Role: "tool", ToolCallID: c.ID, Name: "read", Content: gros})
	}
	window := 4000
	if !NeedsCompact(EstimaCalibrat(prim.Model, h), window) {
		t.Fatal("la prova necessita una conversa que passi del llindar")
	}
	r := MakeRoom(context.Background(), client, prim, nil, "", h, window)
	if !r.Summarized || r.Trimmed {
		t.Fatalf("havia de resumir sense retallar: %s (err %v)", r.Note(), r.Err)
	}
	if NeedsCompact(r.After, window) {
		t.Fatalf("després de compactar encara supera el llindar: %d de %d", r.After, window)
	}
	low := int(float64(window) * CompactThreshold * MaskLowWater)
	if r.After > low {
		t.Fatalf("no deixa marge per sota: %d > %d", r.After, low)
	}
}

func TestPlanInspectionOnlyRunsConfirmedReadsWithinBudget(t *testing.T) {
	calls := []llm.ToolCall{
		crida("write", `{"path":"file","content":"test"}`),
		crida("read", `{"path":"one","path":"two"}`),
		crida("bash", `{"command":"go test ./..."}`),
		crida("read", `{"path":"src/main.go"}`),
	}
	for i := 0; i < MaxCridesPerPas; i++ {
		calls = append(calls, crida("glob", `{"pattern":"a*"}`))
	}
	plans := PlanInspection(DefaultPolicy(), calls)
	for i, p := range plans {
		if (p.Fixed == "") != (i >= 3 && i < 3+MaxCridesPerPas) {
			t.Fatalf("unexpected inspection decision %d: %+v", i, p)
		}
	}
	ask := PlanInspection(&Policy{Tools: map[string]string{"read": "ask"}}, calls[3:4])
	if ask[0].Fixed == "" {
		t.Fatal("unresolved permission treated as an executable read")
	}
}

func TestPlanCallsOrdreIDoom(t *testing.T) {
	pol := &Policy{}
	doom := &DoomTracker{}
	calls := []llm.ToolCall{crida("read", `{"path":"a"}`), crida("write", `{"path":"b","content":"x"}`), crida("bash", `{"command":"rm -rf /"}`)}
	plans := PlanCalls(pol, ModeCode, doom, calls)
	if plans[0].Fixed != "" || plans[0].Ask {
		t.Fatalf("read: %+v", plans[0])
	}
	if !plans[1].Ask {
		t.Fatalf("write fora de projecte ha de demanar: %+v", plans[1])
	}
	if plans[2].Fixed == "" && !plans[2].Ask {
		t.Fatalf("bash perillós: %+v", plans[2])
	}
	// La mateixa lectura tres cops seguits: la tercera és repetida.
	rep := []llm.ToolCall{crida("read", `{"path":"a"}`), crida("read", `{"path":"a"}`), crida("read", `{"path":"a"}`)}
	p2 := PlanCalls(pol, ModeInspect, &DoomTracker{}, rep)
	if p2[1].Fixed != "" || p2[2].Fixed != DoomGuide {
		t.Fatalf("doom: %+v", p2)
	}
	// En mode consulta, write es bloqueja i no compta per al doom.
	p3 := PlanCalls(pol, ModeInspect, nil, calls[1:2])
	if !strings.HasPrefix(p3[0].Fixed, "TOOL BLOCKED") {
		t.Fatalf("inspect: %+v", p3)
	}
}

func TestPruneDelegateNoteIsNotRecallable(t *testing.T) {
	hist := []llm.Message{
		{Role: "tool", Name: "delegate", Content: strings.Repeat("resum ", 2000)},
		{Role: "tool", Name: "read", Content: strings.Repeat("codi ", 2000)},
	}
	pruned, n := pruneToolOutputs(hist, 0)
	if n != 2 {
		t.Fatalf("pruned=%d, want both old outputs", n)
	}
	if !strings.HasSuffix(pruned[0].Content, notaRetallFill) || strings.Contains(pruned[0].Content, "torna a cridar") {
		t.Fatalf("delegate prune must not promise recall: %q", pruned[0].Content[len(pruned[0].Content)-120:])
	}
	if !strings.HasPrefix(pruned[1].Content, prefixEmmascarada) || !strings.HasSuffix(pruned[1].Content, sufixEmmascarada) {
		t.Fatalf("ordinary tools are masked with a recall note: %q", pruned[1].Content)
	}
}
