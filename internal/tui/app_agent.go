package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
	"gregal/internal/verify"
)

// capText i shortArgs tallen per bytes però mai a mig caràcter: abans
// «àààà» quedava en «àà» seguit d'un byte trencat a la pantalla.
func capText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return cutBytes(s, n) + "\n" + T("app.truncat")
}

func shortArgs(args string, n int) string {
	one := strings.Join(strings.Fields(args), " ")
	if len(one) <= n {
		return one
	}
	return cutBytes(one, n) + "…"
}

// cutBytes retalla com a molt n bytes sense partir cap caràcter UTF-8.
func cutBytes(s string, n int) string {
	if n >= len(s) {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func (m Model) roleRef() config.Role { return m.cfg.Roles[m.role] }

// transcriptTail retorna els últims n missatges com a text pel revisor.
func (m Model) transcriptTail(n int) string {
	msgs := m.convo
	if len(msgs) > n {
		msgs = msgs[len(msgs)-n:]
	}
	var b strings.Builder
	for _, msg := range msgs {
		if msg.Role == "tool" {
			b.WriteString("tool(" + msg.Name + "): ")
		} else {
			b.WriteString(msg.Role + ": ")
		}
		b.WriteString(msg.Content)
		b.WriteString("\n")
	}
	return b.String()
}

// parallelRoleNames retorna els rols que es compararan, sense repetir el
// mateix provider/model. L'actiu sempre hi és; chat, think i reviewer s'hi
// afegeixen si existeixen. Això permet combinar models locals amb un revisor
// cloud sense haver d'editar cap YAML.
func parallelRoleNames(cfg *config.Config, active string) []string {
	order := []string{active, "chat", "think", "reviewer", "code"}
	seenTargets := map[string]bool{}
	seenRoles := map[string]bool{}
	var out []string
	for _, name := range order {
		if name == "" || seenRoles[name] {
			continue
		}
		r, ok := cfg.Roles[name]
		if !ok || name == "reviewer" && strings.TrimSpace(r.Model) == "" {
			continue
		}
		seenRoles[name] = true
		key := r.Provider + "\x00" + r.Model
		if seenTargets[key] {
			continue
		}
		seenTargets[key] = true
		out = append(out, name)
		if len(out) >= 4 {
			break
		}
	}
	return out
}

// startParallel consulta diversos models alhora. És deliberadament una
// operació explícita (/parallel), perquè un torn normal no dupliqui cost cloud
// sense que l'usuari ho demani.
func (m Model) startParallel(prompt string) (tea.Model, tea.Cmd) {
	if m.busy || m.agentActive {
		m.push(systemLine(T("app.feinaEnMarxa")))
		return m, nil
	}
	names := parallelRoleNames(m.cfg, m.role)
	if len(names) < 2 {
		m.push(systemLine(T("app.calenRols")))
		return m, nil
	}
	// Desa també la pregunta al transcript, com fan /chat i /agent. Això fa
	// que una sessió reprenguda conservi el context de la comparació.
	m.convo = append(m.convo, llm.Message{Role: "user", Content: prompt})
	hist := append([]llm.Message{{Role: "system", Content: m.sysPrompt()}}, m.convo...)
	m.push(userLine("⇄ " + prompt))
	m.push(dimStyle.Render(T("app.consultant") + strings.Join(names, " · ") + T("app.enParallel")))
	m.busy = true
	m.status = fmt.Sprintf(T("app.comparant"), len(names))
	m.promptEst = llm.EstimateTokens(hist)
	cfg, client := m.cfg, m.client
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	m.cancel = cancel
	m.cancelRequested = false
	return m, func() tea.Msg {
		defer cancel()
		results := make([]parallelResult, len(names))
		var wg sync.WaitGroup
		for i, name := range names {
			wg.Add(1)
			go func(i int, name string) {
				defer wg.Done()
				r := cfg.Roles[name]
				p, ok := cfg.Providers[r.Provider]
				results[i] = parallelResult{role: name, provider: r.Provider, model: r.Model}
				if !ok {
					results[i].err = errors.New(T("prov.desconegut") + r.Provider)
					return
				}
				answer, _, err := client.ChatFO(ctx, cfg.PrimTarget(p, r), cfg.FallbackTarget(r), hist,
					r.Temperature, r.MaxTokens, func(string) {})
				results[i].reply, results[i].err = strings.TrimSpace(answer), err
			}(i, name)
		}
		wg.Wait()
		return parallelDoneMsg{prompt: prompt, results: results}
	}
}

func (m Model) sendVerify() (tea.Cmd, context.CancelFunc) {
	r := m.cfg.Roles["reviewer"]
	p := m.cfg.Providers[r.Provider]
	// Si el reviewer apunta a un proveïdor remot i no té clau configurada,
	// o si el model actiu és local i no hi ha connexió remota configurada,
	// no bloquegem el TUI amb una crida condemnada a fallar.
	if p.APIKey == "" && !strings.Contains(p.BaseURL, "localhost") && !strings.Contains(p.BaseURL, "127.0.0.1") {
		return func() tea.Msg {
			return verifyDoneMsg{verdict: verify.Verdict{Approved: true, Summary: T("app.verifOmesa")}, raw: ""}
		}, func() {}
	}
	transcript := m.transcriptTail(6)
	diff := tools.GitDiff(m.cwd)
	lang := m.cfg.Lang()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	return func() tea.Msg {
		defer cancel()
		v, raw, err := verify.Run(ctx, m.client, p, r, transcript, diff, lang)
		return verifyDoneMsg{verdict: v, raw: raw, err: err}
	}, cancel
}

// autonomousCheckpointCmd executa les comprovacions declarades i, cada cert
// nombre de checkpoints, una revisió curta del diff. El missatge s'afegeix a
// l'historial perquè el mateix agent pugui corregir o replanificar.
func (m Model) autonomousCheckpointCmd() (tea.Cmd, context.CancelFunc) {
	hist := append([]llm.Message(nil), m.histAgent()...)
	cwd, num, torn := m.cwd, m.checkpointNum()+1, m.torn
	ctx, cancel := context.WithCancel(context.Background())
	return func() tea.Msg {
		defer cancel()
		checks, verdictText := agent.CheckpointAutonom(ctx, m.client, m.cfg, cwd, torn, hist, num)
		return autonomousCheckpointMsg{checks: checks, verdict: verdictText}
	}, cancel
}

// agentStepCmd demana el següent pas al model del rol ACTIU amb eines. El
// text arriba en directe a s (i el raonament també): la via amb eines ja
// fa streaming, així que cap mode ha de triar entre veure el text créixer i
// poder cridar eines.
func (m Model) agentStepCmd(hist []llm.Message, s *streamer) (tea.Cmd, context.CancelFunc) {
	r := m.roleRef()
	if m.agentActive && m.agentRole != "" {
		r = m.cfg.Roles[m.agentRole]
	}
	p := m.cfg.Providers[r.Provider]
	c := m.client
	// think del rol (sense això només el headless el respectava), pas a
	// pas amb think: auto: m.pasMecanic el posa avanca amb el Pas.
	pas := agent.Pas{Ordre: agent.OrdrePasModel, Mecanic: m.pasMecanic, Hist: hist}
	specs := agent.SpecsForHist(m.mode, m.cfg.CompactFor(r), hist)
	ctx, cancel := context.WithCancel(ambAvisReintent(context.Background(), s))
	if m.torn == nil {
		// Sense motor (un pas solt): la crida directa amb el sostre del mode.
		cancel()
		ctx, cancel = context.WithTimeout(ambAvisReintent(context.Background(), s), m.cfg.ModelTimeout(m.mode))
		ctx = llm.WithThink(ctx, agent.ThinkPerPas(r.Think, pas))
	}
	cond := m.conductor(p, r)
	return func() tea.Msg {
		defer cancel()
		var fb, content string
		var raonament *llm.ReasoningCapture
		var calls []llm.ToolCall
		var err error
		if cond.Torn != nil {
			// Pel conductor: límit d'inactivitat, raonament capturat i
			// espera si el proveïdor cau a mig torn.
			cond.OnFallback = func(model string) { fb = model }
			cond.OnEspera = func(espera time.Duration, cerr error) {
				s.setNote(fmt.Sprintf("%s · %s", llm.RetryNote(1, 1, espera, cerr), espera))
			}
			content, raonament, calls, err = cond.PasModel(ctx, pas, specs, s.add, s.addThink)
		} else {
			content, calls, _, err = c.ChatStreamWithToolsFO(ctx, m.cfg.PrimTarget(p, r), m.cfg.FallbackTarget(r), hist, r.Temperature, r.MaxTokens, specs,
				s.add, s.addThink, func(model string) { fb = model })
			err = agent.ModelError(ctx, err)
		}
		s.finish()
		prompt := 0
		cached := 0
		if u, ok := c.LastUsage(); ok {
			prompt = u.PromptTokens
			cached = u.PromptTokensDetails.CachedTokens
		}
		return agentStepMsg{content: content, calls: calls, err: err, fb: fb, raonament: raonament, promptTokens: prompt, cachedTokens: cached}
	}, cancel
}

// finestraAgent és la finestra de context (el límit del model) del rol de
// l'agent. Per decidir compactació cal agent.Budget, que en descompta la
// reserva de resposta.
func (m Model) finestraAgent() int {
	return agent.Window(m.cfg, m.rolAgent())
}

// windowsMsg arriba quan s'han detectat les finestres dels proveïdors.
type windowsMsg struct{}

// detectWindowsCmd demana a cada proveïdor la finestra dels seus models
// (fora del bucle d'esdeveniments; la barra i la compactació les fan
// servir al pas següent).
func (m Model) detectWindowsCmd() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		agent.DetectWindows(ctx, cfg)
		return windowsMsg{}
	}
}

// agentCompactCmd fa lloc a l'historial de l'agent amb resum (MakeRoom)
// fora del bucle d'esdeveniments. budget és la finestra efectiva per al
// prompt (agent.Budget), no la finestra del model.
func (m Model) agentCompactCmd(budget int) (tea.Cmd, context.CancelFunc) {
	r := m.rolAgent()
	p := m.cfg.Providers[r.Provider]
	sys := m.sysPrompt()
	hist := append([]llm.Message(nil), m.histAgent()...)
	cond := m.conductor(p, r)
	ctx, cancel := context.WithCancel(context.Background())
	return func() tea.Msg {
		defer cancel()
		return agentCompactMsg{room: cond.FesLloc(ctx, agent.Pas{Budget: budget}, sys, hist)}
	}, cancel
}

// turnDidRealWork diu si el torn ha tocat fitxers (journal o git diff).
// La verificació automàtica només corre en aquest cas: en xat pur,
// sense eines ni canvis, no hi ha res a revisar i el veredicte només
// fa soroll.
func (m Model) turnDidRealWork() bool {
	return verify.DidRealWork(m.journalBase, tools.Active.Seq(), tools.GitDiff(m.cwd))
}

func (m Model) autoVerify() bool {
	return m.cfg.Verify.Mode == "auto" || m.cfg.Verify.Mode == "both" || m.cfg.Verify.Mode == "strict"
}

func (m Model) visualFrame() int {
	if m.reducedMotion {
		return 0
	}
	if m.busy || m.agentActive {
		// El tick de streaming corre a 60 ms: dividir per 4 deixa les
		// animacions a ~4 fps (calmat, sense nerviosisme).
		return m.spin / 4
	}
	return m.spin
}

func (m Model) manualVerify() bool {
	return m.cfg.Verify.Mode == "manual" || m.cfg.Verify.Mode == "both"
}
