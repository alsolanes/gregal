package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/session"
	"gregal/internal/tools"
)

// startAgent engega el loop d'agent per una tasca (eines amb permís).
func (m *Model) startAgent(task string) (tea.Model, tea.Cmd) {
	if m.agentActive {
		m.push(systemLine(T("app.agentEnMarxa")))
		return m, nil
	}
	m.treuBenvinguda()
	m.lastPrompt = task
	m.agentActive = true
	m.pendingQ = nil
	m.timeline = nil
	m.timelineSel = 0
	tools.TodoClear()
	m.showTodos = false
	if len(m.seedTodos) > 0 {
		// Pla aprovat: el checklist surt abans del primer pas del model.
		tools.TodoSet(m.seedTodos)
		m.seedTodos = nil
		m.showTodos = true
	}
	m.journalBase = tools.Active.Seq() // verificar només si el torn fa coses reals
	// El model rep el mapa del projecte amb la tasca; a la pantalla surt
	// només el que ha escrit la persona.
	// Historial on només s'afegeix: els mapes vells no es toquen (el nou és
	// un delta) i, si la memòria o les skills han canviat, la novetat va al
	// final del missatge nou en lloc de canviar el system prompt.
	base, ctxProj := m.sysPromptParts()
	nota := m.prefix.Novetats(base, ctxProj)
	// Foto git d'inici de torn (/rewind gN hi torna, bash inclòs), feta
	// mentre es construeix el mapa.
	tascaMapa := agent.CheckpointIMapa("", m.cwd, m.mode, len(m.convo), task, m.convo)
	m.convo = append(m.convo, llm.Message{Role: "user", Content: agent.AmbNovetats(tascaMapa, nota)})
	m.agentRole = ""
	if !m.rolePinned {
		hasImages := false
		for _, msg := range m.convo {
			if len(msg.Images) > 0 {
				hasImages = true
				break
			}
		}
		if routed, why := m.cfg.Route(task, hasImages, m.role); routed != m.role && why != "" {
			m.agentRole = routed
			m.push(systemLine("\u21c4 " + why))
		}
	}
	m.push(userLine(task))
	// Tot l'estat del torn (passos, reintents, pressupost, permisos
	// pendents) viu al motor: aquí ja no hi ha res a posar a zero.
	m.torn = m.nouTorn(task)
	mm, cmd := m.avanca()
	return mm, tea.Batch(cmd, tick(), m.detectWindowsCmd())
}

// writeLine acumula una línia al buffer de /write.
func (m Model) writeLine(text string) (tea.Model, tea.Cmd) {
	if text == "/end" {
		return m.finishWrite()
	}
	if text == "/cancel" {
		m.writing = false
		m.writeBuf = nil
		m.status = T("barra.llest")
		m.push(systemLine(T("app.escripturaCancel")))
		return m, nil
	}
	m.writeBuf = append(m.writeBuf, text)
	m.status = fmt.Sprintf(T("app.escrivintN"), m.writePath, len(m.writeBuf))
	return m, nil
}

// finishWrite mostra vista prèvia i demana confirmació.
func (m Model) finishWrite() (tea.Model, tea.Cmd) {
	m.writing = false
	if len(m.writeBuf) == 0 {
		m.status = T("barra.llest")
		m.push(systemLine(T("app.resAEscriure")))
		return m, nil
	}
	content := strings.Join(m.writeBuf, "\n") + "\n"
	m.writeBuf = nil
	path := m.writePath
	split := strings.Split(content, "\n")
	preview := strings.Join(split[:min(15, len(split))], "\n")
	m.push(systemLine(fmt.Sprintf(T("app.escriuras"), path, len(content))))
	m.push(dimStyle.Render(capText(preview, 1500)))
	m.confirmIdx = 0
	m.pending = &pendingOp{
		desc: fmt.Sprintf(T("app.escrit"), path),
		run: func(ctx context.Context) (string, error) {
			n, err := tools.Write(path, []byte(content))
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%s (%d bytes)", path, n), nil
		},
	}
	m.status = T("est.confirmaCurt")
	m.push(warnStyle.Render(T("app.confirmaSN")))
	if m.permissive {
		return m.answerPending("s")
	}
	return m, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func workspacePath(dir, name string) string {
	if strings.TrimSpace(name) == "" || filepath.IsAbs(name) || strings.TrimSpace(dir) == "" {
		return name
	}
	return filepath.Join(dir, name)
}

// recordHist desa una entrada (sense duplicats consecutius).
func (m *Model) recordHist(text string) {
	if text == "" {
		return
	}
	if n := len(m.histEntries); n > 0 && m.histEntries[n-1] == text {
		m.histIdx = -1
		m.histDraft = ""
		return
	}
	m.histEntries = append(m.histEntries, text)
	if len(m.histEntries) > session.MaxHistory {
		m.histEntries = m.histEntries[len(m.histEntries)-session.MaxHistory:]
	}
	m.histIdx = -1
	m.histDraft = ""
	// Persistència immediata: si el procés mor sense /quit, la ↑ del
	// proper arrenc encara troba el que s'havia escrit.
	_ = session.SaveHistory(m.histEntries)
}

// histNav navega l'historial amb ↑/↓.
func (m *Model) histNav(up bool) {
	if len(m.histEntries) == 0 {
		return
	}
	if m.histIdx < 0 {
		if !up {
			return
		}
		m.histDraft = m.input.Value()
		m.histIdx = len(m.histEntries) - 1
	} else if up {
		if m.histIdx > 0 {
			m.histIdx--
		}
	} else {
		m.histIdx++
		if m.histIdx >= len(m.histEntries) {
			m.histIdx = -1
			m.input.SetValue(m.histDraft)
			m.fitInput()
			return
		}
	}
	m.input.SetValue(m.histEntries[m.histIdx])
	m.fitInput()
}

// editLine acumula una línia al buffer de /edit.
func (m Model) editLine(text string) (tea.Model, tea.Cmd) {
	if text == "/end" {
		return m.finishEdit()
	}
	if text == "/cancel" {
		m.editing = false
		m.editBuf = nil
		m.status = T("barra.llest")
		m.push(systemLine(T("app.edicioCancel")))
		return m, nil
	}
	m.editBuf = append(m.editBuf, text)
	m.status = fmt.Sprintf(T("app.editant"), m.editPath, m.editStart, m.editEnd, len(m.editBuf))
	return m, nil
}

// finishEdit mostra vista prèvia i demana confirmació.
func (m Model) finishEdit() (tea.Model, tea.Cmd) {
	m.editing = false
	raw, err := os.ReadFile(m.editPath)
	if err != nil {
		m.status = T("barra.llest")
		m.push(systemLine("edit: " + err.Error()))
		return m, nil
	}
	path, start, end := m.editPath, m.editStart, m.editEnd
	buf := append([]string{}, m.editBuf...)
	m.editBuf = nil
	newContent, err := tools.ReplaceLines(string(raw), start, end, buf)
	if err != nil {
		m.status = T("barra.llest")
		m.push(systemLine("edit: " + err.Error()))
		return m, nil
	}
	m.push(systemLine(fmt.Sprintf(T("app.editaras"), path, start, end)))
	m.push(dimStyle.Render(capText(tools.PreviewEdit(blockLines(string(raw), start, end), strings.Join(buf, "\n")), 1500)))
	m.confirmIdx = 0
	m.pending = &pendingOp{
		desc: fmt.Sprintf("edit %s %d-%d", path, start, end),
		run: func(ctx context.Context) (string, error) {
			n, werr := tools.Write(path, []byte(newContent))
			if werr != nil {
				return "", werr
			}
			return fmt.Sprintf("%s (%d bytes)", path, n), nil
		},
	}
	m.status = T("est.confirmaCurt")
	m.push(warnStyle.Render(T("app.confirmaSN")))
	if m.permissive {
		return m.answerPending("s")
	}
	return m, nil
}

// blockLines retorna les línies start..end per la preview.
func blockLines(content string, start, end int) string {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	if start < 1 {
		start = 1
	}
	if end > len(lines) {
		end = len(lines)
	}
	if start > end {
		return ""
	}
	return strings.Join(lines[start-1:end], "\n")
}

// parseRange accepta "12" o "12-15".
func parseRange(s string) (int, int, bool) {
	if i := strings.Index(s, "-"); i >= 0 {
		a, err1 := strconv.Atoi(s[:i])
		b, err2 := strconv.Atoi(s[i+1:])
		if err1 != nil || err2 != nil {
			return 0, 0, false
		}
		return a, b, true
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, 0, false
	}
	return n, n, true
}
