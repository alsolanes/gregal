package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// Cap línia de la vista pot fer més columnes que el terminal: si una en fa,
// el terminal l'embolcalla i tota la pantalla es desplaça una fila —el
// "salta tot" que es veu com un parpelleig i com a línies trencades. Es
// comprova a amplades i estats variats, que és on canvien els càlculs.
func TestVistaNoDesbordaMai(t *testing.T) {
	amplades := []int{60, 80, 96, 110, 140, 180}
	estats := map[string]func(m *Model){
		"repòs":      func(m *Model) {},
		"treballant": func(m *Model) { m.busy = true; m.status = "read internal/tui/app.go · pas 3/6" },
		"agent": func(m *Model) {
			m.busy = true
			m.agentActive = true
			m.torn = m.nouTorn("una tasca")
			m.status = "escrivint internal/web/serve.go"
		},
		"consulta":  func(m *Model) { m.mode = agent.ModeInspect },
		"objectiu":  func(m *Model) { m.mode = agent.ModeGoal },
		"xat":       func(m *Model) { m.mode = "chat" },
		"context80": func(m *Model) { m.usedTokens = 27000 },
		"context99": func(m *Model) { m.usedTokens = 32500; m.busy = true },
		"branca llarga": func(m *Model) {
			m.branch = "feature/una-branca-amb-un-nom-molt-llarg-que-no-hauria-de-trencar-res"
		},
		"projecte llarg": func(m *Model) {
			m.cwd = "C:/Users/algú/Documents/Projectes/un-directori-amb-un-nom-desproporcionadament-llarg"
		},
		"menú": func(m *Model) {
			items := []menuItem{}
			for _, s := range []string{"cloud/deepseek-v4.1-flash-amb-un-nom-molt-llarg-de-debò", "local/Nex-2.5-mini", "cloud/muse-spark-1.3-contributor", "local/qwen3.6-35b"} {
				items = append(items, menuItem{text: s, val: s})
			}
			m.menu = &menuState{title: "tria provider i model per al rol code (només sessió)", items: items, idx: 1}
		},
		"confirma": func(m *Model) {
			m.busy = true
			m.agentActive = true
			m.pending = &pendingOp{desc: "bash: go build ./... && go test ./... -count=1 -timeout 300s | tail -40 — una ordre llarga que no cap en una línia estreta"}
		},
		"suggeriments": func(m *Model) {
			m.input.SetValue("/mo")
			m.suggIdx = 0
		},
		"ajuda": func(m *Model) {
			for _, l := range strings.Split(helpBlock(), "\n") {
				m.push(l)
			}
		},
		"benvinguda": func(m *Model) {
			m.push(welcome(m.role, m.vp.Width))
		},
		"historial": func(m *Model) {
			m.push(userLine("hola, revisa els fitxers del projecte i digue'm què hi ha"))
			m.push(assistantMD("## Títol\n\nUna llista:\n\n- un\n- dos\n\n```go\nfmt.Println(\"codi molt llarg que no s'hauria de tallar malament perquè és un bloc de codi de veritat\")\n```", 80))
			m.convo = append(m.convo, llm.Message{Role: "user", Content: "hola"})
		},
	}
	for _, w := range amplades {
		for nom, prep := range estats {
			m := planTestModel(t)
			mod, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
			m = mod.(Model)
			prep(&m)
			m.refresh()
			for _, f := range []int{0, 3, 7} {
				m.spin = f
				for i, l := range strings.Split(m.View(), "\n") {
					if got := lipgloss.Width(l); got > w {
						t.Fatalf("amplada %d, estat %q, frame %d: la línia %d fa %d columnes:\n%s", w, nom, f, i, got, l)
					}
				}
			}
		}
	}
}
