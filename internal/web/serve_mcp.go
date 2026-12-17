package web

import (
	"gregal/internal/config"
	"gregal/internal/mcp"
	"net/http"
	"sort"
	"strconv"
	"sync"
)

func SetupMCP(cfg *config.Config) {
	manager := mcp.NewManager(mcp.FromConfig(cfg.MCP), mcp.Options{})
	mcpMu.Lock()
	activeMCP = manager
	mcpMu.Unlock()
	// Connecta cada servidor MCP en segon pla perquè el servidor HTTP arrenqui
	// a l'instant sense esperar els timeouts d'MCP.
	for _, name := range manager.Connecting() {
		go func(name string) { _ = manager.ConnectServer(name) }(name)
	}
}

var (
	mcpMu     sync.RWMutex
	activeMCP *mcp.Manager
)

func currentMCP() *mcp.Manager {
	mcpMu.RLock()
	defer mcpMu.RUnlock()
	return activeMCP
}

// handleMCP exposes safe connector diagnostics for the desktop. Commands,
// arguments and environment variables stay server-side.
func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	m := s.mcp
	if m == nil {
		m = currentMCP()
	}
	if m == nil {
		writeJSON(w, map[string]any{"summary": s.tr("inactiu", "inactive"), "servers": []any{}, "tools": []any{}})
		return
	}
	snapshot := m.ToolsSnapshot()
	tools := make([]string, 0, len(snapshot))
	for _, tool := range snapshot {
		tools = append(tools, tool.Spec.Name)
	}

	sort.Strings(tools)
	status := m.Status()
	writeJSON(w, map[string]any{"summary": s.mcpSummary(m, status, len(tools)), "servers": status, "tools": tools, "prompts": mcpPromptRows(m)})
}

// mcpSummary és el Summary del gestor (en català, el que mostra el TUI)
// en l'idioma de la UI, comptat a partir del mateix estat que s'envia.
func (s *Server) mcpSummary(m *mcp.Manager, status []map[string]any, tools int) string {
	if s.tr("ca", "en") == "ca" {
		return m.Summary()
	}
	connected, failed := 0, 0
	for _, row := range status {
		switch row["status"] {
		case "connected":
			connected++
		case "error":
			failed++
		}
	}
	if connected == 0 && failed == 0 {
		return "inactive"
	}
	count := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return strconv.Itoa(n) + " " + many
	}
	out := count(connected, "server", "servers") + ", " + count(tools, "tool", "tools")
	if failed > 0 {
		out += " (" + count(failed, "error", "errors") + ")"
	}
	return out
}

// Open obre l'URL al navegador (Linux: xdg-open).
