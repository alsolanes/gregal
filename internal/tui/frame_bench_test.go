package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Include both a changing tail and View, so moving work to View cannot
// masquerade as an improvement to streaming.
func BenchmarkStreamFrame(b *testing.B) {
	cfg := &config.Config{Language: "ca", Mode: "code",
		Roles:     map[string]config.Role{"chat": {Provider: "p", Model: "m", ContextWindow: 32768}},
		Providers: map[string]config.Provider{"p": {BaseURL: "http://127.0.0.1"}},
		Verify:    config.VerifyCfg{Mode: "off"}, Agent: config.AgentCfg{MaxSteps: 3}}
	m := New(cfg, "", llm.New(), "bench")
	mod, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 34})
	m = mod.(Model)
	for range 5000 {
		m.lines = append(m.lines, assistantLine(strings.Repeat("text ", 14)))
	}
	m.refresh()
	i := 0
	for b.Loop() {
		i++
		m.lines[len(m.lines)-1] = assistantLine(strings.Repeat("token ", 1+i%60))
		m.refresh()
		if m.View() == "" {
			b.Fatal("empty frame")
		}
	}
}
