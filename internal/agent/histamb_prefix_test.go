package agent

import (
	"fmt"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// Entre dos passos seguits, el que ja s'havia enviat ha de tornar a sortir
// idèntic: el proveïdor només reaprofita la caché de prefix fins al primer
// byte que canvia. Un retall de sortides velles a cada pas (la frontera es
// movia a cada crida) la trencava a cada pas, i el model tornava a cridar
// eines per recuperar el que s'havia arxivat (docs/performance.md, «DeepSeek
// V4.1 Flash through OpenCode Zen»).
func TestHistAmbSysPrefixEstableEntrePassos(t *testing.T) {
	gran := strings.Repeat("una línia llarga de sortida d'eina\n", 200) // ~7 KB
	hist := []llm.Message{{Role: "user", Content: "feina"}}
	for i := 0; i < 8; i++ {
		id := fmt.Sprintf("c%d", i)
		hist = append(hist,
			llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{cridaProva(id, "read", `{"path":"f.go"}`)}},
			llm.Message{Role: "tool", ToolCallID: id, Content: gran})
	}
	tn := NouTorn(OpcionsTorn{Pol: &Policy{ProjectDir: t.TempDir()}, Mode: ModeCode, Hist: hist})
	abans := tn.histAmbSys()

	tn.Hist = append(tn.Hist,
		llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{cridaProva("c8", "read", `{"path":"g.go"}`)}},
		llm.Message{Role: "tool", ToolCallID: "c8", Content: gran})
	despres := tn.histAmbSys()

	if len(despres) < len(abans) {
		t.Fatalf("el pas nou ha escurçat l'historial: %d → %d missatges", len(abans), len(despres))
	}
	for i := range abans {
		if abans[i].Role != despres[i].Role || abans[i].Content != despres[i].Content {
			t.Fatalf("el missatge %d (%s) ha canviat entre passos: el prefix en caché es perd", i, abans[i].Role)
		}
	}
	for i, m := range despres {
		if m.Role == "tool" && m.Content != gran {
			t.Fatalf("la sortida d'eina %d s'ha retallat abans del llindar de compactació", i)
		}
	}
}
