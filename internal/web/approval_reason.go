package web

import (
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// approvalExtra és el que la targeta d'aprovació rep a més de la crida: per
// què es pregunta i si és una pregunta que només pot respondre la persona
// (sense «Sempre» ni aprovació automàtica). El navegador sempre en porta; la
// resta d'eines, només quan la confirmació és forçada (una credencial, una
// porta dura).
func (s *Server) approvalExtra(c llm.ToolCall, motiu string, forced bool) map[string]any {
	switch {
	case c.Function.Name == "browser":
		return map[string]any{"reason": agent.BrowserAskReason(s.id, c.Function.Arguments, s.browserReason(motiu), s.tr("ca", "en") == "en"), "forced": forced}
	case forced:
		return map[string]any{"reason": s.secretReason(motiu), "forced": true}
	}
	return nil
}

// secretReason posa en la llengua de la sessió el motiu d'una credencial
// (tools.MotiuSecret el dona en anglès, per al model).
func (s *Server) secretReason(r string) string {
	const abans, despres = "credential file (", "): needs the user's explicit approval"
	if s.tr("ca", "en") != "ca" || !strings.HasPrefix(r, abans) || !strings.HasSuffix(r, despres) {
		return r
	}
	on := strings.TrimSuffix(strings.TrimPrefix(r, abans), despres)
	return "Fitxer de credencials (" + on + "): només passa si ho aproves tu, cada vegada."
}
