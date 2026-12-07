package tui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func modelDeBarra(t *testing.T, ample int) Model {
	t.Helper()
	old := gitBranchFn
	t.Cleanup(func() { gitBranchFn = old })
	gitBranchFn = func(string) string { return "main" }
	cfg := &config.Config{Language: "ca",
		Mode: "code",
		Roles: map[string]config.Role{
			"chat": {Provider: "local", Model: "un-model", ContextWindow: 32768},
			"code": {Provider: "local", Model: "un-model", ContextWindow: 32768},
		},
		Providers:   map[string]config.Provider{"local": {BaseURL: "http://127.0.0.1"}},
		Permissions: config.PermissionsCfg{Tools: map[string]string{}},
		Verify:      config.VerifyCfg{Mode: "manual"},
		Agent:       config.AgentCfg{MaxSteps: 40},
	}
	m := New(cfg, "", llm.New(), "vprova")
	m.cwd = filepath.Join("C", "projecte")
	mod, _ := m.Update(tea.WindowSizeMsg{Width: ample, Height: 30})
	mm := mod.(Model)
	mm.usedTokens, mm.tokUp, mm.tokDown = 9200, 7100, 2100
	// El numerador de la barra surt de promptEst (context actual), no de
	// l'acumulat de sessió: per defecte, el posem igual perquè la barra diu
	// el que mostrava abans.
	mm.promptEst = 9200
	return mm
}

// ultimaLinia és la barra d'estat: l'última línia pintada.
func ultimaLinia(vista string) string {
	l := strings.Split(strings.TrimRight(vista, "\n"), "\n")
	return l[len(l)-1]
}

// El cadenat diu la postura de permisos d'un cop d'ull: tancat per
// defecte (cada cosa delicada demana permís), obert en permissiu (fa sol).
func TestCadenatPermissosALaBarra(t *testing.T) {
	m := modelDeBarra(t, 100)
	if linia := ultimaLinia(m.View()); !strings.Contains(linia, "■") || strings.Contains(linia, "□") {
		t.Fatalf("per defecte cadenat tancat:\n%s", linia)
	}
	m.permissive = true
	if linia := ultimaLinia(m.View()); !strings.Contains(linia, "□") || strings.Contains(linia, "■") {
		t.Fatalf("en permissiu cadenat obert:\n%s", linia)
	}
}

// Permissiu vol dir que l'agent pot escriure fora del projecte: la barra
// ho ha de cridar, no pas amagar-ho.
func TestLaBarraAdverteixDeLAbastTotal(t *testing.T) {
	m := modelDeBarra(t, 140)
	m.cwd = "/c/Users/usera/gregal-agent"
	m.permissive = true
	linia := stripANSI(ultimaLinia(m.View()))
	if !strings.Contains(linia, "abast: tot el disc") {
		t.Fatalf("cal l'avís d'abast total:\n%s", linia)
	}
}

func TestAltPCanviaPermisosAMigTorn(t *testing.T) {
	m := modelDeBarra(t, 120)
	m.busy = true
	m.agentActive = true
	pol := m.policy
	// Per defecte: edits -> Alt+P -> full -> Alt+P -> ask -> Alt+P -> edits.
	mod, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}, Alt: true})
	m1 := mod.(Model)
	if !m1.permissive || m1.mode != "autonomous" {
		t.Fatalf("esperat full/autonomous, got permissive=%v mode=%s", m1.permissive, m1.mode)
	}
	mod, _ = m1.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}, Alt: true})
	m2 := mod.(Model)
	if m2.permissive || !m2.policy.AskEdits || pol != m2.policy {
		t.Fatalf("esperat ask al mateix punter policy: permissive=%v askEdits=%v samePtr=%v", m2.permissive, m2.policy.AskEdits, pol == m2.policy)
	}
	mod, _ = m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}, Alt: true})
	m3 := mod.(Model)
	if m3.permissive || m3.policy.AskEdits {
		t.Fatalf("esperat edits: permissive=%v askEdits=%v", m3.permissive, m3.policy.AskEdits)
	}
}
