package tui

import (
	"regexp"
	"strings"

	"gregal/internal/mcp"
	"gregal/internal/usercmd"
)

// ordres és la llista completa d'ordres (popup amb Tab).
//
// Funció i no variable: com a var, els T() s'avaluaven a la
// inicialització del paquet, abans que New() fixés l'idioma, i el
// desplegable es quedava en català per sempre.
func ordres() []cmdHint {
	return []cmdHint{
		{"agent", T("cmd.agent")},
		{"agents", T("cmd.agents")},
		{"btw", T("cmd.btw")},
		{"recap", T("cmd.recap")},
		{"perque", T("cmd.perque")},
		{"mapa", T("cmd.mapa")},
		{"bash", T("cmd.bash")},
		{"cancel", T("cmd.cancel")},
		{"clear", T("cmd.clear")},
		{"edit", T("cmd.edit")},
		{"end", T("cmd.end")},
		{"find", T("cmd.find")},
		{"graf", T("cmd.graf")},
		{"grafs", T("cmd.grafs")},
		{"help", T("cmd.help")},
		{"key", T("cmd.key")},
		{"mode", T("cmd.mode")},
		{"model", T("cmd.model")},
		{"permissions", T("cmd.permissions")},
		{"autoreview", T("cmd.autoreview")},
		{"plan", T("cmd.plan")},
		{"provider", T("cmd.provider")},
		{"queue", T("cmd.queue")},
		{"reviewer", T("cmd.reviewer")},
		{"review", T("cmd.review")},
		{"settings", T("cmd.settings")},
		{"stats", T("cmd.stats")},
		{"quit", T("cmd.quit")},
		{"read", T("cmd.read")},
		{"checkpoints", T("cmd.checkpoints")},
		{"worktree", T("cmd.worktree")},
		{"diff", T("cmd.diff")},
		{"compact", T("cmd.compact")},
		{"export", T("cmd.export")},
		{"connect", T("cmd.connect")},
		{"parallel", T("cmd.parallel")},
		{"attach", T("cmd.attach")},
		{"permissiu", T("cmd.permissiu")},
		{"remember", T("cmd.remember")},
		{"recall", T("cmd.recall")},
		{"knowledge", T("cmd.knowledge")},
		{"retry", T("cmd.retry")},
		{"forget", T("cmd.forget")},
		{"nota", T("cmd.nota")},
		{"notes", T("cmd.notes")},
		{"oblida-nota", T("cmd.oblida-nota")},
		{"mouse", T("cmd.mouse")},
		{"theme", T("cmd.theme")},
		{"copy", T("cmd.copy")},
		{"mcp", T("cmd.mcp")},
		{"pin", T("cmd.pin")},
		{"resume", T("cmd.resume")},
		{"rewind", T("cmd.rewind")},
		{"role", T("cmd.role")},
		{"roles", T("cmd.roles")},
		{"save", T("cmd.save")},
		{"sessions", T("cmd.sessions")},
		{"verify", T("cmd.verify")},
		{"write", T("cmd.write")},
	}
}

// filterCommands retorna les ordres que comencen per prefix (amb / o sense).
// maxSugg és l'alçada FIXA del popup de suggeriments: sempre pinta aquestes
// files quan és actiu (farcit amb buides) perquè el text de dalt no balli
// mentre filtres lletra a lletra.
const maxSugg = 5

func filterCommands(prefix string) []cmdHint {
	prefix = strings.TrimPrefix(prefix, "/")
	var out []cmdHint
	for _, c := range ordres() {
		if strings.HasPrefix(c.name, prefix) {
			out = append(out, c)
			if len(out) >= maxSugg {
				break
			}
		}
	}
	return out
}

// filterUserCommands hi afegeix les personalitzades que encaixen.
func filterUserCommands(prefix, cwd string, out []cmdHint) []cmdHint {
	prefix = strings.TrimPrefix(prefix, "/")
	for _, c := range usercmd.List(cwd) {
		if len(out) >= maxSugg {
			break
		}
		if strings.HasPrefix(c.Name, prefix) {
			dup := false
			for _, o := range out {
				if o.name == c.Name {
					dup = true
					break
				}
			}
			if !dup {
				out = append(out, cmdHint{name: c.Name, desc: c.Desc + " (" + c.Source + ")"})
			}
		}
	}
	// Prompts dels servidors MCP connectats (/mcp__servidor__prompt).
	for _, p := range mcp.Current().Prompts() {
		if len(out) >= maxSugg {
			break
		}
		if strings.HasPrefix(p.Command(), prefix) {
			out = append(out, cmdHint{name: p.Command(), desc: p.Description + " (mcp)"})
		}
	}
	return out
}

// suggestions retorna el popup si l'input és una ordre a mitges.
func (m Model) suggestions() []cmdHint {
	if strings.Contains(m.input.Value(), "\n") {
		return nil
	}
	if m.writing || m.editing || m.pending != nil || m.busy {
		return nil
	}
	v := m.input.Value()
	if !strings.HasPrefix(v, "/") || strings.Contains(v, " ") {
		return nil
	}
	return filterUserCommands(v, m.cwd, filterCommands(v))
}

// tryComplete completa la seleccionada (↑↓) + espai (Tab). Torna fals si no hi ha.
func (m *Model) tryComplete() bool {
	sug := m.suggestions()
	if len(sug) == 0 {
		return false
	}
	i := m.suggIdx
	if i < 0 || i >= len(sug) {
		i = 0
	}
	m.input.SetValue("/" + sug[i].name + " ")
	m.suggIdx = 0
	return true
}

// mentionRe detecta @fitxer al xat (estil Claude Code).
var mentionRe = regexp.MustCompile(`@([A-Za-z0-9_./~-][^\s]*)`)

// extractMentions retorna els paths únics mencionats, en ordre
// (sense puntuació final: "@x.go," → "x.go").
func extractMentions(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		ref := strings.TrimRight(m[1], ".,;:!?)}")
		if ref == "" || seen[ref] {
			continue
		}
		seen[ref] = true
		out = append(out, ref)
	}
	return out
}
