package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/session"
)

// sysPrompt afegeix les regles del mode (xat: només lectura; objectiu: preguntes)
// més la memòria del projecte (AGENTS.md) si n'hi ha.
//
// El prompt queda congelat a la sessió (m.prefix): el resum de
// compactació viu a la conversa i els canvis de memòria o skills arriben
// com a nota amb la tasca següent, perquè el prefix que reaprofita la
// caché del model no canviï d'un torn a l'altre.
func (m Model) sysPrompt() string {
	base, ctxProj := m.sysPromptParts()
	// Memòria i skills van abans de la directiva d'idioma, que ha de
	// tancar el prompt (AmbContext).
	return m.prefix.Sys(base, ctxProj, func(c string) string { return agent.AmbContext(base, c) })
}

// sysPromptParts són la part del system que depèn del mode i l'idioma
// (base) i la que depèn dels fitxers del projecte (AGENTS.md, memòria,
// skills).
func (m Model) sysPromptParts() (base, ctxProj string) {
	return agent.AmbOwnership(agent.PromptForModel(m.cfg.SystemPrompt(), m.mode, m.cfg.CompactCode()), m.cfg, m.mode), agent.ContextProjecte(m.cwd)
}

// answerPending resol una confirmació [s/n].
func (m Model) answerPending(a string) (tea.Model, tea.Cmd) {
	switch a {
	case "r":
		// Recorda per la sessió i aplica: les pròximes crides iguals passen soles.
		if m.pending != nil && m.pending.agent && m.torn != nil {
			c := m.torn.Aprovacio()
			m.remembers.Allow("tui", agent.Sig(c.Function.Name, c.Function.Arguments))
			m.push(dimStyle.Render(T("app.sempreSessio") + c.Function.Name))
		}
		return m.answerPending("s")
	case "s", "si", "sí", "y", "yes":
		op := m.pending
		m.pending = nil
		if op.agent {
			// L'eina no la corre el diàleg: el motor la torna a treure
			// per OrdreExecuta, que és el camí amb cancel·lació i diff.
			if m.torn != nil {
				m.pinta(m.torn.RepAprovacio(true))
			}
			return m.avanca()
		}
		m.push(dimStyle.Render("s → " + op.desc))
		m.busy = true
		m.status = T("est.aplicant")
		ctx, cancel := context.WithCancel(context.Background())
		m.cancel = cancel
		m.cancelRequested = false
		return m, func() tea.Msg {
			defer cancel()
			out, err := op.run(ctx)
			return opDoneMsg{desc: op.desc, out: out, err: err, next: op.next}
		}
	case "n", "no", "q":
		op := m.pending
		m.pending = nil
		m.status = T("barra.llest")
		// Si era una eina de l'agent, el motor respon el tool_call i
		// continua: cap crida no pot quedar sense resposta.
		if op != nil && op.agent && m.torn != nil {
			m.pinta(m.torn.RepAprovacio(false))
			return m.avanca()
		}
		m.push(systemLine(T("est.cancellat")))
		return m, nil
	default:
		m.push(systemLine(T("app.responSNR")))
		return m, nil
	}
}

// autoSave desa historial + conversa (best-effort, silenciós). Es crida
// en acabar cada torn i en sortir: la conversa és a disc encara que el
// procés mori sense passar per /quit.
func (m *Model) autoSave() {
	_ = session.SaveHistory(m.histEntries)
	if len(m.convo) == 0 {
		return
	}
	cwd, _ := os.Getwd()
	if strings.TrimSpace(m.cwd) != "" {
		cwd = m.cwd
	}
	name := m.sessionFile
	if name == "" {
		name = session.NewName()
		m.sessionFile = name
	}
	_, _ = session.SaveSession(session.DefaultDir(), session.Session{
		Name:      name,
		Role:      m.role,
		Pinned:    m.pinned,
		Workspace: cwd,
		Compacted: m.compacted,
		Convo:     m.convo,
		Activity:  timelineToSession(m.timeline),
	})
}

// dedupConvo treu missatges idèntics seguits (mateix rol i contingut):
// el doble Enter d'abans els desava duplicats i en reprendre es veien
// dos cops. Només adjacents: repetir de debò amb resposta al mig queda.
func dedupConvo(convo []llm.Message) []llm.Message {
	out := convo[:0:0]
	var ant llm.Message
	teAnt := false
	for _, m := range convo {
		if teAnt && m.Role == ant.Role && m.Content == ant.Content && m.Name == ant.Name && m.ToolCallID == ant.ToolCallID {
			continue
		}
		out = append(out, m)
		ant, teAnt = m, true
	}
	return out
}

// resumeSession carrega una sessió i la pinta.
func (m *Model) resumeSession(name string) {
	m.resumeSessionDir(session.DefaultDir(), name)
}

// resumeSessionDir és el mateix amb directori explícit (tests).
func (m *Model) resumeSessionDir(dir, name string) {
	s, err := session.Load(dir, name)
	if err != nil {
		m.push(systemLine("resume: " + err.Error()))
		return
	}
	// Una conversa represa conserva el seu projecte. Si la carpeta ja no hi
	// és, no substituïm la conversa activa ni reassignem el fitxer original al
	// directori actual: això podria fer actuar eines sobre el projecte erroni.
	restoredWorkspace := m.cwd
	workspaceNotice := ""
	if strings.TrimSpace(s.Workspace) != "" {
		restoredWorkspace, err = filepath.Abs(s.Workspace)
		if err == nil {
			var info os.FileInfo
			info, err = os.Stat(restoredWorkspace)
			if err == nil && !info.IsDir() {
				err = errors.New(T("app.noCarpeta"))
			}
		}
		if err != nil {
			m.push(systemLine(T("app.workspaceNoDisp") + s.Workspace))
			return
		}
	}
	// Les sessions d'abans duien el resum a part (anava al system): ara
	// és el primer missatge de la conversa. AmbResum és idempotent.
	m.convo = agent.AmbResum(dedupConvo(s.Convo), s.Compacted)
	m.sessionFile = s.Name
	m.pinned = s.Pinned
	m.compacted = s.Compacted
	m.prefix.Reset()
	if restoredWorkspace != "" && filepath.Clean(restoredWorkspace) != filepath.Clean(m.cwd) {
		antic := m.cwd
		m.cwd = restoredWorkspace
		if m.policy != nil {
			m.policy.ProjectDir = restoredWorkspace
		}
		m.refreshGitBranch()
		workspaceNotice = fmt.Sprintf(T("app.resumeAltreDir"), restoredWorkspace, antic)
	}
	// Sense això la barra arrencava a "ctx 0" fins al primer torn, tot i
	// que la conversa represa ja ocupa context.
	m.recalcCtx()
	m.timeline = timelineFromSession(s.Activity)
	m.timelineSel = max(0, len(m.timeline)-1)
	m.lines = nil
	m.vp.SetContent("")
	m.push(systemLine(fmt.Sprintf(T("app.reprenent"), s.Name, len(m.convo), m.role)))
	if workspaceNotice != "" {
		m.push(systemLine(workspaceNotice))
	}
	// El rol desat mana si encara existeix: si no, seguir amb un altre
	// model sense dir-ho és com canviar de cotxe a mitja autopista.
	// (Després de netejar lines: si no, l'avís s'esborra.)
	if s.Role != "" {
		if _, ok := m.cfg.Roles[s.Role]; ok {
			if s.Role != m.role {
				m.role = s.Role
				m.push(systemLine(fmt.Sprintf(T("app.resumeRol"), s.Role)))
			}
		} else {
			m.push(systemLine(fmt.Sprintf(T("app.resumeRolPerdut"), s.Role, m.role)))
		}
	}
	for _, msg := range m.convo {
		if agent.EsResum(msg) {
			m.push(headStyle.Render("≋ " + T("compact.context")))
			m.push(m.md(m.compacted))
			continue
		}
		switch msg.Role {
		case "user":
			m.push(userLine(agent.SenseMapa(msg.Content)))
		case "assistant":
			if strings.TrimSpace(msg.Content) == "" && len(msg.ToolCalls) > 0 {
				m.push(dimStyle.Render(fmt.Sprintf(T("app.cridesEina"), len(msg.ToolCalls))))
			} else {
				m.push(m.md(msg.Content))
			}
		case "tool":
			// els resultats ja es van veure en el seu moment
		}
	}
}

// sessioText resumeix una sessió en una línia llegible (títol si n'hi ha,
// si no el nom): menú, /sessions i pista inicial el comparteixen.
func sessioText(in session.Info) string {
	titol := in.Title
	if titol == "" {
		titol = in.Name
	}
	if r := []rune(titol); len(r) > 40 {
		titol = strings.TrimSpace(string(r[:39])) + "…"
	}
	// Títol · projecte · data · missatges: el nom tècnic (sessio-2026…) no
	// diu res i empenyia la data fora de la fila.
	projecte := filepath.Base(strings.TrimRight(strings.TrimSpace(in.Workspace), `\/`))
	if projecte == "." || projecte == string(filepath.Separator) {
		projecte = ""
	}
	parts := []string{titol}
	if projecte != "" {
		parts = append(parts, projecte)
	}
	parts = append(parts, in.SavedAt.Format("02-01 15:04"), fmt.Sprintf(T("app.sessioText"), in.Msgs))
	return strings.Join(parts, " · ")
}

// llistaSessions pinta les desades numerades (1 = la més recent): una
// per línia, amb títol llegible i nom tècnic apagat (els slugs són
// llargs i ningú els hauria de teclejar). /resume N continua la N.
func llistaSessions(dir string) string {
	infos, err := session.List(dir)
	if err != nil || len(infos) == 0 {
		return systemLine(T("app.capSessio"))
	}
	var b strings.Builder
	b.WriteString(systemLine(T("app.sessionsTitol")))
	for i, in := range infos {
		titol := in.Title
		if titol == "" {
			titol = in.Name
		}
		if r := []rune(titol); len(r) > 40 {
			titol = strings.TrimSpace(string(r[:39])) + "…"
		}
		fmt.Fprintf(&b, "\n  %d · %s  %s", i+1, titol,
			dimStyle.Render(fmt.Sprintf(T("app.sessioFila"), in.Name, in.Msgs, in.SavedAt.Format("02-01 15:04"))))
	}
	return b.String()
}

// sessioPerNumero resol el número de /resume N (1 = recent primer).
func sessioPerNumero(dir string, n int) (session.Info, bool) {
	infos, err := session.List(dir)
	if err != nil || n < 1 || n > len(infos) {
		return session.Info{}, false
	}
	return infos[n-1], true
}

// reFilaSessio detecta les files numerades de /sessions ("  N · ...").
var reFilaSessio = regexp.MustCompile(`^\s*(\d+)\s*·`)

// clicSessio reprèn la sessió clicada (botó esquerre sobre una fila
// "N · ..." del viewport). Torna fals si no era cap fila (el clic cau
// al tractament comú). Mai en feina ni amb popups: ni roba torns ni
// encerta files mogudes.
func (m *Model) clicSessio(x, y int) bool {
	if x < m.margeEsquerre() || y < 0 {
		return false
	}
	if m.busy || m.agentActive || m.planning || m.flow != nil {
		return false
	}
	if m.menu != nil || m.pending != nil || m.pendingQ != nil || m.histCerca != nil || m.showTodos {
		return false
	}
	if m.writing || m.editing || m.pendingPlan != "" {
		return false
	}
	if len(m.suggestions()) > 0 {
		return false
	}
	// Files 0-1 capçalera i onada, 2 en blanc, 3.. viewport.
	rel := y - 3
	if rel < 0 || rel >= m.vp.Height {
		return false
	}
	// Files VISUALS (partides pels \n interns): l'índex del viewport no
	// és l'índex de m.lines (un missatge en té moltes).
	visuals := strings.Split(m.visual(), "\n")
	idx := m.vp.YOffset + rel
	if idx < 0 || idx >= len(visuals) {
		return false
	}
	sub := reFilaSessio.FindStringSubmatch(visuals[idx])
	if sub == nil {
		return false
	}
	n, err := strconv.Atoi(sub[1])
	if err != nil {
		return false
	}
	dir := m.sessDir
	if dir == "" {
		dir = session.DefaultDir()
	}
	if in, ok := sessioPerNumero(dir, n); ok {
		m.resumeSessionDir(dir, in.Name)
		return true
	}
	return false
}

// resumeTriada resol número (1-based, recent primer) o nom de sessió.
func (m *Model) resumeTriada(dir, arg string) {
	if n, err := strconv.Atoi(strings.TrimSpace(arg)); err == nil {
		if in, ok := sessioPerNumero(dir, n); ok {
			m.resumeSessionDir(dir, in.Name)
			return
		}
		m.push(systemLine(fmt.Sprintf(T("app.resumeMalNumero"), arg)))
		return
	}
	m.resumeSessionDir(dir, arg)
}

// sessionsHint diu a l'inici que hi ha feina per reprendre (directori
// explícit pels tests; buit si no hi ha res).
func sessionsHint(dir string) string {
	all, err := session.List(dir)
	if err != nil {
		return ""
	}
	// Només les que es poden reprendre des d'aquí: ni les dels Vents ni les
	// d'una carpeta que ja no existeix.
	var infos []session.Info
	for _, in := range all {
		if !sessioDeVents(in.Name) && !carpetaNoHiEs(in.Workspace) {
			infos = append(infos, in)
		}
	}
	if len(infos) == 0 {
		return ""
	}
	darrera := nomSessioCurt(infos[0].Name)
	if darrera == infos[0].Name && strings.TrimSpace(infos[0].Title) != "" {
		darrera = infos[0].Title
	}
	txt := fmt.Sprintf(T("benvinguda.sessions"), len(infos), darrera)
	return "  " + faintStyle.Render("↺ ") + dimStyle.Render(strings.TrimPrefix(txt, "  ↺ "))
}

// nomSessioCurt deixa «sessio-20260918-112808-312» en «18/09 11:28»: a la
// pantalla d'entrada l'identificador sencer era la línia més llarga i la
// menys llegible.
func nomSessioCurt(name string) string {
	n, ok := strings.CutPrefix(name, "sessio-")
	// Només els noms «sessio-AAAAMMDD-HHMMSS…»: «rotllana-em-recomaneu…» no és una data.
	if ok && len(n) >= 15 && n[8] == '-' && strings.Trim(n[:8]+n[9:15], "0123456789") == "" {
		d, h := n[:8], n[9:15]
		return d[6:8] + "/" + d[4:6] + " " + h[0:2] + ":" + h[2:4]
	}
	return name
}

// submitText processa text d'usuari (l'historial ja l'ha enregistrat
// l'enter): mode code → agent, altrament xat amb @adjunts.
func (m Model) submitText(text string) (tea.Model, tea.Cmd) {
	m.treuBenvinguda()
	m.lastPrompt = text
	// Cortesia pura ("hola") es respon en local, sense model ni eines:
	// abans cremava un torn d'agent sencer explorant el repo.
	// Un «ok» a mitja conversa és una resposta, no cortesia: va al model.
	if reply, ok := agent.SmallTalkFor(text, m.cfg.Lang(), agent.TeConversa(m.convo), !m.cfg.SalutacioLocal()); ok {
		m.push(userLine(text))
		m.convo = append(m.convo, llm.Message{Role: "user", Content: text})
		m.convo = append(m.convo, llm.Message{Role: "assistant", Content: reply})
		m.push(m.md(reply))
		m.status = T("barra.llest")
		return m, nil
	}
	// Tots els modes passen per l'agent: code (amb permís), chat i
	// consulta (la política ja hi denega escriure) i goal (només lectura,
	// com chat: el prompt li promet read/grep/glob). Abans chat, consulta
	// i goal anaven per ChatStream, que no porta `tools`, i els models
	// intentaven llegir escrivint la crida en text (`<tool_call>…`, DSML),
	// que no s'executa i matava el torn aquí mateix.
	// Amb el servei compartit connectat, el torn corre al servei: el TUI
	// encua i pinta els events durables, no executa res localment.
	if m.serviceClient != nil {
		return m.submitServiceTurn(text)
	}
	// Planifica: investiga i proposa un pla; [e] l'executa a Actua.
	if m.mode == agent.ModePlan {
		return m.startPlan(text)
	}
	return m.startAgent(text)
}

// submitServiceTurn delega el torn al servei compartit: POST a la cua v2 i
// la resposta arribarà pels events (pollServiceEvents). S'hi envia el
// directori del TUI perquè el torn treballi on l'usuari és, no al cwd de
// la sessió del servei (validat pel guard del servei).
func (m Model) submitServiceTurn(text string) (tea.Model, tea.Cmd) {
	m.lastPrompt = text
	m.push(userLine(text))
	m.serviceTurn = true
	m.serviceRunID = 0
	m.status = T("est.serveiEncua")
	c := m.serviceClient
	sess := m.serviceSession
	ws := m.cwd
	// Només els modes que restringeixen el torn viatgen (mateixa semàntica
	// que el complement d'Office): la delegació mai no ha d'executar amb
	// més permisos dels que mostra el TUI. Els altres modes els governa la
	// sessió compartida del servei; sincronitzar-los és un lliurament posterior.
	mode := m.mode
	if mode != "chat" && mode != "inspect" && mode != agent.ModeAutonomous && mode != agent.ModePlan {
		mode = ""
	}
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		run, err := c.SubmitRun(ctx, sess, text, mode, "", ws)
		return serviceSubmitMsg{run: run, err: err}
	}
}

// retryLast torna a enviar l'últim text (el "try again" del chat): quan
// el model torna buit o la xarxa falla, reescriure el mateix missatge a
// mà és el que tothom prova primer. No duplica l'usuari al transcript:
// si encara és l'últim missatge, es treu i submitText el torna a afegir.
func (m Model) retryLast() (tea.Model, tea.Cmd) {
	if m.busy || m.agentActive || m.planning {
		m.push(systemLine(T("app.feinaEnMarxa")))
		return m, nil
	}
	text := strings.TrimSpace(m.lastPrompt)
	if text == "" {
		m.push(systemLine(T("app.resRetry")))
		return m, nil
	}
	if n := len(m.convo); n > 0 && m.convo[n-1].Role == "user" && m.convo[n-1].Content == text {
		m.convo = m.convo[:n-1]
	}
	// El torn que ha anat malament no es reaprofita: submitText en
	// construeix un de nou a partir de la conversa, que ja s'ha netejat.
	m.torn = nil
	m.push(dimStyle.Render("↻ " + T("app.retryFet")))
	return m.submitText(text)
}

// runCommand executa ordres locals.
// truncConvo retalla l'historial a n (E2b). n<0 = sense informació (no
// es toca); n>len = no es toca.
func truncConvo[T any](convo []T, n int) []T {
	if n < 0 || n > len(convo) {
		return convo
	}
	return convo[:n]
}
