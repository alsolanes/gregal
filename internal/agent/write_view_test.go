package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/llm"
)

func writeViewHistory(t *testing.T, status string, local bool, tail int, budget int) *Torn {
	t.Helper()
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "app.js"), []byte("latest"), 0600); err != nil {
		t.Fatal(err)
	}
	h := []llm.Message{{Role: "user", Content: "Create a web page", Images: []string{"user-image"}}}
	add := func(c llm.ToolCall, out string) {
		h = append(h, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, ToolMsg(c, out))
	}
	args := fmt.Sprintf(`{"append":true,"path":"app.js","content":%q}`, strings.Repeat("data", 5200))
	add(cridaProva("one", "write", args), status)
	for i := range tail {
		add(cridaProva(fmt.Sprint(i), "read", `{"path":"app.js"}`), "ok")
	}
	return NouTorn(OpcionsTorn{Mode: ModeCode, Workspace: workspace, Pol: &Policy{ProjectDir: workspace}, LocalVisual: local, Hist: h, SysPrompt: func() string { return "system" }, Finestra: func() (int, int) { return budget + 1024, budget }})
}

func TestWriteViewAvoidsLocalSummaryAndPreservesOriginal(t *testing.T) {
	tn := writeViewHistory(t, "wrote app.js", true, KeepRecentToolOutputs, 5500)
	original := tn.Hist[1].ToolCalls[0]
	before := llm.EstimateTokens(tn.histAmbSys())
	p := tn.Seguent()
	if p.Ordre != OrdrePasModel || len(p.Hist) != len(tn.Hist)+1 {
		t.Fatal("did not make room", p.Ordre, before)
	}
	args := p.Hist[2].ToolCalls[0].Function.Arguments
	if !strings.Contains(args, "body omitted") || !strings.Contains(args, `"append":true`) || !strings.Contains(args, "app.js") || p.Hist[1].Images[0] != "user-image" || p.Hist[3].Content != "wrote app.js" {
		t.Fatal("lost file or evidence")
	}
	if p.Hist[2].ToolCalls[0].ID != original.ID || tn.Hist[1].ToolCalls[0] != original || tn.histAmbSys()[2].ToolCalls[0].Function.Arguments != args {
		t.Fatal("mutated transcript or unstable prefix")
	}
	t.Log("before/after", before, llm.EstimateTokens(p.Hist))
	// A later tool may reuse both the ID and arguments. Only the original success is shortened.
	i := len(tn.Hist)
	tn.Hist = append(tn.Hist, tn.Hist[1], ToolMsg(original, "ERROR: failed"))
	tn.Hist = append(tn.Hist, tn.Hist[3:i]...)
	if tn.histAmbSys()[i+1].ToolCalls[0] != original {
		t.Fatal("masked a different call")
	}
	tn.RepCompactacio(RoomResult{Summarized: true})
	if len(tn.oldWrites) != 0 {
		t.Fatal("kept old archive")
	}
}
func TestWriteViewOnlyShortensEligibleOldSuccessesUnderPressure(t *testing.T) {
	for _, test := range []struct {
		out          string
		local        bool
		tail, budget int
	}{
		{"ERROR: failed", true, 12, 5500}, {"TOOL BLOCKED: refused", true, 12, 5500}, {"ok", false, 12, 5500}, {"ok", true, 9, 5500}, {"ok", true, 12, 12000}, {"ok", true, 12, 1024},
	} {
		tn := writeViewHistory(t, test.out, test.local, test.tail, test.budget)
		p := tn.Seguent()
		if len(tn.oldWrites) > 0 || len(tn.histAmbSys()[2].ToolCalls[0].Function.Arguments) < 20000 {
			t.Error(test)
		}
		if (p.Ordre == OrdrePasModel) != (test.budget == 12000) {
			t.Error("wrong compaction", p.Ordre, test)
		}
	}
}
