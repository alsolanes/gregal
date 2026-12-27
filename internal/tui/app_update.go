package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	serviceclient "gregal/internal/client"
	"gregal/internal/llm"
	"gregal/internal/session"
	"gregal/internal/tools"
)

// approvalGuard és el temps durant el qual un diàleg d'aprovació acabat
// d'obrir no accepta Enter ni les lletres d'aprovar: si l'usuari estava
// escrivint quan s'ha obert, la lletra següent («s», «a») aprovaria l'eina
// sense que l'hagués llegit. Esc i les fletxes funcionen sempre.
var approvalGuard = 600 * time.Millisecond

// Update gestiona missatges i tecles, i anota quan apareix un diàleg nou.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	if mm, ok := next.(Model); ok && mm.pending != nil && mm.pending != mm.pendingSeen {
		mm.pendingSeen, mm.pendingAt = mm.pending, time.Now()
		return mm, cmd
	}
	return next, cmd
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case asideMsg:
		return m.onAside(msg)
	case tea.MouseMsg:
		// Clic esquerre a una fila numerada de /sessions la reprèn.
		// La resta (roda, moviment) cau al tractament comú de sota.
		if msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress {
			if m.clicSessio(msg.X, msg.Y) {
				return m, nil
			}
		}
		// Clic i arrossegar sobre la conversa selecciona i copia.
		if m2, cmd, ok := m.ratoliSeleccio(msg); ok {
			return m2, cmd
		}
	case copiatSelMsg:
		if msg.err != nil {
			m.status = "! " + msg.err.Error()
		} else {
			m.status = fmt.Sprintf(T("app.copiat"), msg.n, msg.how)
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.ample, m.alt = msg.Width, msg.Height
		// L'embolcall canvia amb l'amplada: les files de la selecció ja
		// no apunten al mateix text.
		m.sel = seleccio{}
		vw, vh := m.midaViewport(msg.Width, msg.Height)
		if !m.ready {
			m.vp = transcriptView{Model: viewport.New(vw, vh)}
			// Sense el KeyMap de pager del viewport (u/d/k/j/b/f/espai…):
			// cada lletra que escriuries mouria la conversa. L'scroll va
			// per dreceres explícites (PgUp/PgDn, Ctrl+Inici/Fi, Ctrl+U/D
			// en buit, Shift+↑/↓) i la roda, que no passen pel KeyMap.
			m.vp.KeyMap = viewport.KeyMap{}
			m.vp.SetContent(strings.Join(m.lines, "\n"))
			// -4: vora del box (2) + padding (0,1) = 2 interior.
			// Sense el -4 el textarea feia línies de 2 columnes més
			// que l'interior i lipgloss les embolcallava: en escriure
			// text llarg, el composer saltava una fila fantasma.
			m.input.SetWidth(vw - 4)
			m.ready = true
			m.push(welcome(m.role, m.vp.Width))
			// Si hi ha feina desada (p. ex. d'abans d'actualitzar l'exe),
			// es diu a l'inici: si no, ningú troba /resume.
			if h := sessionsHint(session.DefaultDir()); h != "" {
				m.push(h)
			}
			m.benvingudaN = len(m.lines)
		} else {
			resize := m.vp.Width != vw
			m.vp.Width = vw
			m.vp.Height = vh
			m.input.SetWidth(vw - 4)
			// Les respostes es tornen a pintar a l'amplada nova: retallar
			// les files pintades a l'amplada vella deixava trossos
			// orfes («respondre preguntes. Què» / «fem?»).
			if resize {
				m.repintaMD()
			}
			// L'embolcall depèn de l'amplada: es torna a fer.
			m.refresh()
		}

	case tea.KeyMsg:
		// L'ajuda de tecles es tanca amb la primera tecla, sigui quina
		// sigui; la tecla no fa res més (si no, un Enter la tancaria i
		// enviaria el que hi hagués escrit).
		if m.ajuda {
			m.ajuda = false
			return m, nil
		}
		// La cerca a l'historial menja les tecles mentre és oberta: si no,
		// escriure-hi dispararia les dreceres de sota.
		if m.histCerca != nil && m.tecleaCercaHist(msg.String(), msg.Runes) {
			return m, nil
		}
		// Clau d'API en curs: les tecles no arriben al composer, que la
		// pintaria en clar. S'acumulen a keyBuf i la pantalla mostra
		// rodonetes.
		if m.pendingKeyFor != "" && msg.String() != "ctrl+c" {
			switch msg.String() {
			case "enter":
				nom, clau := m.pendingKeyFor, m.keyBuf
				m.pendingKeyFor, m.keyBuf = "", ""
				if strings.TrimSpace(clau) == "" {
					m.push(systemLine(T("app.clauCancel") + nom + T("app.senseClau")))
					return m, nil
				}
				m.push(m.applyProviderKey(nom, clau))
				return m, nil
			case "esc":
				m.push(systemLine(T("app.clauCancel") + m.pendingKeyFor + T("app.senseClau")))
				m.pendingKeyFor, m.keyBuf = "", ""
				return m, nil
			case "backspace":
				if r := []rune(m.keyBuf); len(r) > 0 {
					m.keyBuf = string(r[:len(r)-1])
				}
				return m, nil
			}
			if len(msg.Runes) > 0 {
				m.keyBuf += string(msg.Runes)
			}
			return m, nil
		}
		if m.pendingPlan != "" && m.pending == nil && m.menu == nil && !m.busy && strings.TrimSpace(m.input.Value()) == "" {
			switch msg.String() {
			case "e":
				return m.answerPlan("e")
			case "c":
				if m.planParcial {
					return m.continuePlan()
				}
			case "d", "esc":
				return m.answerPlan("d")
			}
		}
		if m.pending != nil && msg.String() != "ctrl+c" {
			settling := time.Since(m.pendingAt) < approvalGuard
			switch msg.String() {
			case "left", "up", "shift+tab":
				if m.confirmIdx > 0 {
					m.confirmIdx--
				}
				return m, nil
			case "right", "down", "tab":
				if m.confirmIdx < len(m.botonsConfirm())-1 {
					m.confirmIdx++
				}
				return m, nil
			case "esc":
				return m.answerPending("n")
			}
			if settling {
				return m, nil
			}
			switch msg.String() {
			case "enter":
				return m.answerPending(m.botonsConfirm()[m.confirmIdx].resposta)
			case "n":
				return m.answerPending("n")
			case "s", "y":
				return m.answerPending("s")
			case "r", "a":
				return m.answerPending("r")
			}
			return m, nil
		}
		if m.menu != nil && msg.String() != "ctrl+c" {
			m.menuKeys(msg.String())
			if cmd := m.takeDeferred(); cmd != nil {
				return m, cmd
			}
			return m, nil
		}
		if m.timelineOpen && msg.String() != "ctrl+c" {
			switch msg.String() {
			case "esc", "ctrl+l":
				m.timelineOpen = false
			case "up", "k", "ctrl+p":
				m.timelineMove(-1)
			case "down", "j", "ctrl+n":
				m.timelineMove(1)
			case "enter", " ":
				m.timelineToggle()
			case "home":
				m.timelineSel = 0
			case "end":
				if len(m.timeline) > 0 {
					m.timelineSel = len(m.timeline) - 1
				}
			}
			return m, nil
		}
		if cur := m.input.Value(); cur != m.lastInput {
			m.lastInput = cur
			m.suggIdx = 0
		}
		switch msg.String() {
		case "esc":
			// Esc atura la feina en curs (com la 1a pulsació de Ctrl+C).
			if m.pendingQ != nil {
				// A la pregunta: Esc = sense resposta, el model continua
				// sol amb el seu criteri (no cancel·la el torn).
				return m.answerQuestion(-1, "")
			}
			// Un graf pot durar minuts: Esc el talla allà on sigui. El pas
			// en marxa s'acaba (no es pot desfer a mitges) i no se n'engega
			// cap més.
			if m.flow != nil && m.flowCancel != nil {
				m.flowCancel()
				m.push(systemLine(T("app.grafAturant")))
				return m, nil
			}
			if m.busy && m.cancel != nil {
				m.cancelRequested = true
				m.cancel()
				m.status = T("est.cancellant")
				return m, nil
			}
		case "alt+enter", "shift+enter":
			// El textarea ignora l'enter amb modificador: insereix el
			// salt a la posició del cursor (entrada multilínia).
			m.input.InsertRune('\n')
			m.fitInput()
			return m, nil
		case "ctrl+c":
			return m.keyCtrlC(msg)
		case "ctrl+,":
			if !m.writing && !m.editing && m.pending == nil && !m.busy {
				m.menu = settingsMenu(&m)
			}
			return m, nil
		// Scroll de la conversa. PageUp/PageDown són les que la barra d'estat
		// anuncia des de sempre i no estaven implementades enlloc: llegir el
		// que havia passat amunt era, senzillament, impossible.
		case "pgup":
			m.vp.PageUp()
			return m, nil
		case "pgdown":
			m.vp.PageDown()
			return m, nil
		// home/end es queden per al cursor dins del text (són del composer).
		case "ctrl+home":
			m.vp.GotoTop()
			return m, nil
		case "ctrl+end":
			m.vp.GotoBottom()
			return m, nil
		case "shift+up", "ctrl+up":
			m.vp.ScrollUp(3)
			return m, nil
		case "shift+down", "ctrl+down":
			m.vp.ScrollDown(3)
			return m, nil
		case "ctrl+u", "ctrl+d":
			return m.keyCtrlU(msg)
		case "up", "down", "ctrl+p", "ctrl+n":
			// Amb pregunta oberta i composer buit, les fletxes trien
			// opció (estil Claude Code): mouen el ressaltat i l'Enter el
			// confirma. Si hi ha text escrit, manen el composer (cursor)
			// i l'Enter l'envia com a resposta lliure.
			if m.pendingQ != nil && strings.TrimSpace(m.input.Value()) == "" {
				d := 1
				if k := msg.String(); k == "up" || k == "ctrl+p" {
					d = -1
				}
				n := len(m.pendingQ.options)
				m.pendingQ.sel = (m.pendingQ.sel + d + n) % n
				return m, nil
			}
			// ↑/↓ és historial d'entrada (com la shell), també mentre
			// l'agent treballa: el que s'escrigui llavors s'encua. La
			// primera ↑ exigeix composer d'una línia (si no, mana el
			// cursor); un cop navegant (histIdx >= 0), les fletxes
			// continuen navegant encara que l'entrada mostrada en tingui:
			// si no, et quedaves encallat a la primera multilínia.
			if !m.writing && !m.editing && m.pending == nil && m.menu == nil && m.pendingQ == nil && m.histCerca == nil && (m.histIdx >= 0 || !strings.Contains(m.input.Value(), "\n")) {
				// Mentre es navega l'historial (histIdx >= 0), les fletxes
				// són SEMPRE de l'historial: si el missatge repescat
				// comença per "/" (una ordre antiga), el popup de
				// suggeriments se les quedava i la navegació quedava
				// clavada (la ↓ no avançava mai al missatge posterior).
				if m.histIdx < 0 {
					if sug := m.suggestions(); len(sug) > 0 {
						k := msg.String()
						if k == "up" || k == "ctrl+p" {
							m.suggIdx--
						} else {
							m.suggIdx++
						}
						if m.suggIdx < 0 {
							m.suggIdx = 0
						}
						if m.suggIdx >= len(sug) {
							m.suggIdx = len(sug) - 1
						}
						return m, nil
					}
				}
				k := msg.String()
				m.histNav(k == "up" || k == "ctrl+p")
				return m, nil
			}
		case "tab":
			return m.keyTab(msg)
		case "ctrl+r":
			if len(m.histEntries) == 0 {
				m.push(systemLine(T("cerca.buida")))
				return m, nil
			}
			m.obreCercaHist()
			return m, nil
		case "ctrl+f":
			m.input.SetValue("/find ")
			m.fitInput()
			return m, nil
		case "ctrl+t":
			return m.keyCtrlT(msg)
		case "ctrl+l":
			// Timeline del torn: ↑↓ navega i Enter desplega el resultat.
			m.timelineOpen = true
			if len(m.timeline) > 0 {
				m.timelineSel = len(m.timeline) - 1
			}
			return m, nil
		case "shift+tab":
			// Cicle explícit de mode (estil Claude: Shift+Tab).
			m.cycleMode()
			return m, nil
		case "alt+p":
			// Cicle de permisos (ask → edits → full), també a mig torn.
			next := m.cycleAccess()
			m.push(systemLine("◆ " + accessLabel(next)))
			if m.pending != nil && m.permissive {
				return m.answerPending("s")
			}
			return m, nil
		case "?":
			// Amb el composer buit, ? és l'ajuda; amb text, és un signe
			// d'interrogació com qualsevol altre. Les pistes de tecles han
			// sortit de la barra d'estat i viuen aquí.
			if strings.TrimSpace(m.input.Value()) == "" && !m.busy && m.menu == nil && m.pending == nil && m.pendingQ == nil {
				m.ajuda = true
				return m, nil
			}
		case "enter":
			return m.keyEnter(msg)
		}

	case flowTickMsg:
		return m.flowTick()
	case mcpAuthMsg:
		return m.onMCPAuth(msg)
	case googleDoneMsg:
		return m.onGoogleDone(msg)
	case mcpReadyMsg:
		return m.onMCPReady(msg)
	case mcpPromptMsg:
		return m.onMCPPrompt(msg)
	case serviceStatusMsg:
		return m.onServiceStatusMsg(msg)
	case serviceEventsMsg:
		return m.onServiceEventsMsg(msg)
	case serviceSubmitMsg:
		return m.onServiceSubmitMsg(msg)
	case serviceCancelMsg:
		if msg.err != nil {
			m.push(systemLine(T("app.servei") + ": " + msg.err.Error()))
		} else {
			m.push(systemLine(T("app.serveiAturat")))
		}
		return m, nil
	case streamTickMsg:
		return m.onStreamTickMsg(msg)

	case streamDoneMsg:
		return m.onStreamDoneMsg(msg)

	case parallelDoneMsg:
		return m.onParallelDoneMsg(msg)

	case compactDoneMsg:
		return m.handleCompactDone(msg)
	case bashDoneMsg:
		return m.onBashDoneMsg(msg)

	case opDoneMsg:
		return m.onOpDoneMsg(msg)

	case agentStepMsg:
		return m.onAgentStepMsg(msg)

	case windowsMsg:
		return m, nil

	case agentSintesiMsg:
		return m.onAgentSintesiMsg(msg)

	case agentCompactMsg:
		return m.onAgentCompactMsg(msg)

	case agentExtensioMsg:
		return m.onAgentExtensioMsg(msg)

	case reviewMsg:
		return m.aplicaRevisio(msg)

	case agentExecMsg:
		return m.onAgentExecMsg(msg)

	case verifyDoneMsg:
		return m.onVerifyDoneMsg(msg)

	case autonomousCheckpointMsg:
		return m.onAutonomousCheckpointMsg(msg)

	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	cmds = append(cmds, cmd)
	m.input, cmd = m.input.Update(msg)
	m.fitInput()
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m Model) keyCtrlC(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// El primer atura la feina; el segon surt. Abans, un cop
	// demanada la cancel·lació, m.cancel seguia sent no-nil i
	// cap Ctrl+C posterior no tancava mai el programa.
	if m.cancel != nil && !m.cancelRequested {
		m.cancelRequested = true
		m.cancel()
		m.status = T("est.cancellant")
		return m, nil
	}
	if m.cancel == nil && time.Since(m.quitArmedAt) > 2*time.Second {
		// Res en marxa: el primer Ctrl+C avisa i conserva l'esborrany.
		m.quitArmedAt = time.Now()
		m.status = T("est.ctrlcSortir")
		return m, nil
	}
	m.autoSave()
	return m, tea.Quit
}

func (m Model) keyCtrlU(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Mitja pàgina NOMÉS amb el composer buit: amb text escrit,
	// ctrl+u esborra la línia i ctrl+d el caràcter (composer),
	// no pas scroll. El viewport també els porta de sèrie, però
	// el seu KeyMap és buit (ho mou tot en escriure).
	if strings.TrimSpace(m.input.Value()) == "" {
		if msg.String() == "ctrl+u" {
			m.vp.HalfPageUp()
		} else {
			m.vp.HalfPageDown()
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.fitInput()
	return m, cmd
}

func (m Model) keyTab(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.tryComplete() {
		return m, nil
	}
	// Tab ja no canvia de mode sol: un Tab involuntari et podia
	// deixar a "goal" (sense eines) i semblava que l'agent "no
	// acaba les tasques". El mode es canvia amb /mode o Shift+Tab.
	// I només ensenya amb el composer buit: a mig escriure, el
	// Tab és gairebé segur involuntari i la línia mouria la conversa.
	if strings.TrimSpace(m.input.Value()) == "" {
		m.push(systemLine(T("app.pistaOrdres")))
	}
	return m, nil
}

func (m Model) keyCtrlT(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Ctrl+T mostra/amaga el cockpit. En un terminal ample és la
	// columna de la dreta, i l'elecció es desa al config; en un
	// d'estret és la caixa sobre el composer, i no es desa.
	if m.ample >= ampleAmbColumna && m.cockpitTeDades() {
		m.cockpit = !m.cockpit
		m.cfg.Cockpit = "off"
		if m.cockpit {
			m.cfg.Cockpit = "on"
		}
		if m.cfgPath != "" {
			if err := m.cfg.Save(m.cfgPath); err != nil {
				m.push(systemLine(err.Error()))
			}
		}
		m.redimensiona()
		return m, nil
	}
	m.showTodos = !m.showTodos
	return m, nil
}

func (m Model) keyEnter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.pendingQ != nil {
		text := strings.TrimSpace(m.input.Value())
		if text == "" {
			// Enter buit confirma l'opció ressaltada (↑↓).
			return m.answerQuestion(m.pendingQ.sel, "")
		}
		m.input.SetValue("")
		m.input.SetHeight(1)
		if n, err := strconv.Atoi(text); err == nil && n >= 1 && n <= len(m.pendingQ.options) {
			return m.answerQuestion(n-1, "")
		}
		return m.answerQuestion(-1, text)
	}
	if sug := m.suggestions(); len(sug) > 0 {
		// Ordre exacta (/mode) → executa; prefix (/mo) → completa.
		exact := false
		v := strings.TrimSpace(m.input.Value())
		for _, c := range sug {
			if "/"+c.name == v {
				exact = true
				break
			}
		}
		if !exact {
			i := m.suggIdx
			if i < 0 || i >= len(sug) {
				i = 0
			}
			m.input.SetValue("/" + sug[i].name + " ")
			m.suggIdx = 0
			return m, nil
		}
	}
	text := strings.TrimSpace(m.input.Value())
	m.input.SetValue("")
	m.input.SetHeight(1)
	if m.writing {
		return m.writeLine(text)
	}
	if m.editing {
		return m.editLine(text)
	}
	if m.pending != nil {
		return m.answerPending(strings.ToLower(text))
	}
	if m.busy || m.agentActive || m.planning || m.serviceTurn {
		// Com Claude Code: escriure mentre treballa encua el
		// missatge (s'envia en acabar) en comptes de perdre'l.
		// Amb el servei connectat la cua és la del servei: els
		// missatges queden visibles a totes les vistes.
		if text == "" {
			return m, nil
		}
		m.recordHist(text)
		// /btw no s'encua: es respon al marge mentre el torn segueix.
		if text == "/btw" || strings.HasPrefix(text, "/btw ") {
			return m.btwCmd(strings.TrimPrefix(text, "/btw"))
		}
		if m.serviceClient != nil {
			return m.submitServiceTurn(text)
		}
		m.enqueue(text)
		m.input.SetValue("")
		m.input.SetHeight(1)
		return m, nil
	}
	if text == "" {
		return m, nil
	}
	m.recordHist(text)
	if strings.HasPrefix(text, "!") && !strings.HasPrefix(text, "!=") {
		// Mode shell (estil Claude): !comanda corre i la sortida
		// queda a la sessió com a context.
		return m.runCommand("/bash " + strings.TrimSpace(strings.TrimPrefix(text, "!")))
	}
	if strings.HasPrefix(text, "/") {
		return m.runCommand(text)
	}
	return m.submitText(text)
}

func (m Model) onServiceStatusMsg(msg serviceStatusMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.serviceClient = nil
		m.serviceStatus = "desconnectat"
		m.serviceTurn = false
		m.serviceRunID = 0
		m.push(systemLine(T("app.servei") + ": " + msg.err.Error()))
		return m, nil
	}
	m.serviceClient = msg.client
	m.serviceStatus = "connectat " + msg.health.InstanceID
	m.serviceGeneration++
	m.serviceCursor = 0
	m.serviceSession = "default"
	m.serviceStream = msg.health.Capabilities["event_stream"]
	m.serviceTurn = false
	m.serviceRunID = 0
	m.push(systemLine(T("app.serveiConnectat") + msg.health.InstanceID))
	return m, m.serviceEventsCmd()
}

func (m Model) onServiceEventsMsg(msg serviceEventsMsg) (tea.Model, tea.Cmd) {
	if msg.generation != m.serviceGeneration {
		return m, nil
	}
	if msg.err != nil {
		if msg.stream && errors.Is(msg.err, serviceclient.ErrEventsStreamUnsupported) {
			// Servidors antics poden anunciar events durables però no tenir
			// encara la variant SSE; el cursor es conserva i passem a polling.
			m.serviceStream = false
			return m, m.pollServiceEvents()
		}
		// Una desconnexió temporal no desfà la negociació: el següent tick
		// torna a provar amb el mateix client, cursor i stream.
		if m.serviceClient != nil {
			return m, m.serviceEventsCmd()
		}
		return m, nil
	}
	for _, e := range msg.page.Events {
		if e.ID <= m.serviceCursor {
			continue
		}
		m.pushServiceEvent(e)
		if e.ID > m.serviceCursor {
			m.serviceCursor = e.ID
		}
	}
	if msg.page.Next > m.serviceCursor {
		m.serviceCursor = msg.page.Next
	}
	return m, m.serviceEventsCmd()
}

func (m Model) onServiceSubmitMsg(msg serviceSubmitMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		// El servei no ha acceptat el missatge: res silenciós. El torn
		// no corre enlloc i l'usuari pot reenviar o /connect.
		m.serviceTurn = false
		m.status = T("barra.llest")
		m.push(warnStyle.Render(T("app.servei") + ": " + msg.err.Error()))
		return m, nil
	}
	m.serviceRunID = msg.run.ID
	if msg.run.State == "running" {
		m.status = T("est.serveiExecutant")
	}
	return m, m.serviceEventsCmd()
}

func (m Model) onStreamTickMsg(msg streamTickMsg) (tea.Model, tea.Cmd) {
	m.spin++
	if m.stream != nil {
		text, think, _ := m.stream.snapshot()
		// El text del model es pinta com a markdown a mesura que
		// arriba: títols, llistes i codi es llegeixen des del primer
		// moment. Abans era una cua de 160 caràcters retallada per
		// l'esquerra, que amb paràgrafs ballava i no es podia llegir.
		// El pensament i els avisos segueixen al rail, que és feina.
		shown := ""
		if text != "" {
			shown = m.textEnViu(text)
		} else if think != "" {
			// El pensament en directe va al rail de feina, com la resta:
			// així no es confon amb el principi d'una resposta.
			shown = workRail(pensamentEnViu(think, m.vp.Width))
		} else if n := m.stream.getNote(); n != "" {
			// El proveïdor no respon i el client reintenta: dir-ho.
			shown = workRail(warnStyle.Render("◌ " + n))
		} else if sil := m.stream.silenci(); sil >= esperaMuda {
			// Ni un byte en tota aquesta estona. Sense això, la pantalla
			// deia «escrivint…» durant minuts amb el motor d'inferència
			// caigut darrere d'un gateway, i semblava que el TUI s'havia
			// penjat. Ara diu què passa, quant fa i com sortir-ne.
			shown = workRail(warnStyle.Render(fmt.Sprintf("◌ "+T("est.proveidorMut"), int(sil.Seconds()))))
		}
		if shown != "" && shown != m.streamShown {
			m.streamShown = shown
			m.lines[m.streamLine] = shown
			m.refresh()
		}
	}
	// Batec permanent: ràpid amb feina, suau en repòs. Mai no es
	// deixa morir (abans moria i la pàgina inicial quedava morta).
	if m.busy || m.agentActive {
		if m.turnStart.IsZero() {
			m.turnStart = time.Now()
			m.intencio = ""
			m.syncColumna()
		}
		return m, tick()
	}
	if !m.turnStart.IsZero() {
		m.turnStart = time.Time{}
		m.intencio = ""
		m.syncColumna()
	}
	// Missatges encuats mentre hi havia feina: s'envien ara.
	if mm, cmd := m.drainQueue(); cmd != nil {
		return mm, tea.Batch(cmd, tickIdle())
	} else {
		m = mm.(Model)
	}
	return m, tickIdle()
}

func (m Model) onStreamDoneMsg(msg streamDoneMsg) (tea.Model, tea.Cmd) {
	m.busy = false
	m.cancel = nil
	m.stream = nil
	m.streamShown = ""
	if m.cancelRequested {
		m.cancelRequested = false
		m.lines[m.streamLine] = systemLine(T("est.respostaCancel"))
		m.refresh()
		m.status = T("barra.llest")
		return m, nil
	}
	if msg.err != nil {
		// Error de finestra en una crida sense eines (síntesi/extensió):
		// el camí d'agent ja el gestiona, però aquest no. Aprenem la
		// mida real i fem lloc perquè el proper torn no torni a petar.
		if ok, actualCtx := agent.ParseContextExceeded(msg.err); ok {
			if actualCtx > 0 {
				if rcfg, ok := m.cfg.Roles[m.role]; ok {
					agent.LearnWindow(m.cfg.Providers[rcfg.Provider].BaseURL, rcfg.Model, actualCtx)
					rcfg.ContextWindow = actualCtx
					m.cfg.Roles[m.role] = rcfg
				}
			}
			if m.torn != nil && len(m.torn.Hist) > agent.KeepRecentOnCompact+1 {
				abans, ara := m.torn.Retalla()
				m.lines[m.streamLine] = systemLine(fmt.Sprintf(
					T("app.contextExcedit"),
					abans, ara))
				m.refresh()
				m.status = T("barra.llest")
				return m, nil
			}
		}
		m.lines[m.streamLine] = systemLine("error: " + msg.err.Error())
		m.refresh()
		m.status = "error"
		return m, nil
	}
	if msg.promptTokens > 0 {
		m.promptEst = msg.promptTokens
	}
	m.tokCached += msg.cachedTokens
	if strings.TrimSpace(msg.reply) == "" {
		// Cap client ha de pintar mai un torn en blanc: si no hi ha
		// resposta, s'ha de dir. (El cas normal ja arriba com a error
		// des del client; això és la xarxa de seguretat.)
		m.lines[m.streamLine] = systemLine(T("app.senseResposta"))
	} else {
		m.lines[m.streamLine] = m.md(msg.reply)
	}
	if msg.think > 0 {
		m.push(thinkLine(fmt.Sprintf(T("app.haPensat"), llm.FmtCount(msg.think))))
	}
	m.refresh()
	if strings.TrimSpace(msg.reply) != "" {
		m.convo = append(m.convo, llm.Message{Role: "assistant", Content: msg.reply})
	}
	tools.Active.MarkConvo(len(m.convo))
	if m.mode == agent.ModeGoal {
		// En mode objectiu, la resposta pot portar el bloc ```goal.
		m.recordGoal(msg.reply)
	}
	m.usedTokens += m.promptEst + llm.EstimateTokens([]llm.Message{{Role: "assistant", Content: msg.reply}})
	m.tokUp += m.promptEst
	m.tokDown += llm.EstimateTokens([]llm.Message{{Role: "assistant", Content: msg.reply}})
	if m.autoVerify() && m.turnDidRealWork() {
		m.busy = true
		m.status = T("est.verificant")
		cmd, cancel := m.sendVerify()
		m.cancel = cancel
		m.cancelRequested = false
		return m, cmd
	}
	m.status = T("barra.llest")
	return m.maybeCompactCmd(false)
}

func (m Model) onParallelDoneMsg(msg parallelDoneMsg) (tea.Model, tea.Cmd) {
	m.busy = false
	m.cancel = nil
	m.status = T("barra.llest")
	if m.cancelRequested {
		m.cancelRequested = false
		m.push(systemLine(T("app.compCancel")))
		return m, nil
	}
	m.usedTokens += m.promptEst * len(msg.results)
	m.tokUp += m.promptEst * len(msg.results)
	var combined strings.Builder
	for _, result := range msg.results {
		label := fmt.Sprintf("◆ %s · %s/%s", result.role, result.provider, result.model)
		m.push(headStyle.Render(label))
		if result.err != nil {
			m.push(badStyle.Render("error: " + result.err.Error()))
			fmt.Fprintf(&combined, "%s: ERROR: %s\n\n", result.role, result.err)
			continue
		}
		if strings.TrimSpace(result.reply) == "" {
			m.push(dimStyle.Render(T("app.buida")))
			fmt.Fprintf(&combined, T("app.rolBuit"), result.role)
			continue
		}
		m.push(m.md(result.reply))
		fmt.Fprintf(&combined, "%s (%s/%s):\n%s\n\n", result.role, result.provider, result.model, result.reply)
		m.tokDown += llm.EstimateTokens([]llm.Message{{Role: "assistant", Content: result.reply}})
	}
	if combined.Len() > 0 {
		m.convo = append(m.convo, llm.Message{Role: "assistant", Content: strings.TrimSpace(combined.String())})
		tools.Active.MarkConvo(len(m.convo))
	}
	m.push(dimStyle.Render(T("app.compFeta")))
	return m.maybeCompactCmd(false)
}

func (m Model) onBashDoneMsg(msg bashDoneMsg) (tea.Model, tea.Cmd) {
	m.busy = false
	m.status = T("barra.llest")
	m.refreshGitBranch()
	if msg.err != nil {
		m.push(systemLine("$ " + msg.cmd + " → error: " + msg.err.Error()))
		return m, nil
	}
	m.push(systemLine("$ " + msg.cmd))
	m.push(capText(msg.out, 4000))
	return m, nil
}

func (m Model) onOpDoneMsg(msg opDoneMsg) (tea.Model, tea.Cmd) {
	m.busy = false
	m.cancel = nil
	m.status = T("barra.llest")
	m.refreshGitBranch()
	if msg.err != nil {
		m.push(systemLine(msg.desc + " → error: " + msg.err.Error()))
	} else {
		m.push(okStyle.Render("✓ " + msg.desc))
		if strings.TrimSpace(msg.out) != "" {
			m.push(capText(msg.out, 4000))
		}
	}
	if msg.next != nil {
		return m.Update(msg.next(msg.out, msg.err))
	}
	return m, nil
}

func (m Model) onAgentStepMsg(msg agentStepMsg) (tea.Model, tea.Cmd) {
	m.cancel = nil
	m.stream = nil
	m.streamShown = ""
	if m.cancelRequested {
		return m.cancellaTorn()
	}
	if m.planning {
		return m.passPla(msg)
	}
	if m.torn == nil || m.torn.Acabat() {
		// Un missatge endarrerit d'un torn ja tancat no el pot
		// reobrir ni repetir-ne el resum.
		return m, nil
	}
	m.comptaTokens(msg.promptTokens, msg.cachedTokens, msg.content, msg.calls)
	if len(msg.calls) > 0 {
		if f := primeraFrase(msg.content); f != "" {
			m.intencio = f
		}
	}
	if msg.fb == "" && msg.err == nil {
		// P14: els tokens reals del prompt calibren l'estimació.
		m.torn.CalibraPrompt(msg.promptTokens)
	}
	if msg.fb != "" {
		// Aquest avís és dels que no es poden perdre: si respon el model
		// de reserva vol dir que el que havies triat no ha funcionat, i
		// la resposta pot ser més lenta o pitjor. Abans anava en gris
		// apagat i es perdia al rotlle: exactament el cas en què més
		// importa saber-ho.
		m.push(warnStyle.Render("⚠ " + T("app.fallback") + msg.fb))
	}
	// El text que el model ha escrit abans de cridar eines es queda
	// pintat tal com s'ha llegit. Si no n'hi ha cap, la fila del bloc
	// de feina no diu res i es treu: abans hi quedava un «◌
	// escrivint…» per sempre. Si el pas porta la resposta final,
	// pinta() hi escriurà a sobre.
	if m.streamLine >= 0 && m.streamLine < len(m.lines) {
		if strings.TrimSpace(msg.content) == "" {
			m.esborraLinia(m.streamLine)
		} else {
			m.lines[m.streamLine] = m.md(msg.content)
		}
	}
	m.pinta(m.torn.RepPasCapturat(msg.content, msg.raonament, msg.calls, msg.err))
	return m.avanca()
}

func (m Model) onAgentSintesiMsg(msg agentSintesiMsg) (tea.Model, tea.Cmd) {
	m.cancel = nil
	m.stream = nil
	m.streamShown = ""
	if m.cancelRequested {
		return m.cancellaTorn()
	}
	if m.planning {
		return m.passPlaFinal(msg), nil
	}
	if m.torn == nil || m.torn.Acabat() {
		// Un missatge endarrerit d'un torn ja tancat no el pot
		// reobrir ni repetir-ne el resum.
		return m, nil
	}
	m.comptaTokens(0, 0, msg.text, nil)
	m.pinta(m.torn.RepSintesi(msg.text, msg.err))
	return m.avanca()
}

func (m Model) onAgentCompactMsg(msg agentCompactMsg) (tea.Model, tea.Cmd) {
	m.cancel = nil
	if m.cancelRequested {
		return m.cancellaTorn()
	}
	if m.torn == nil || m.torn.Acabat() {
		// Un missatge endarrerit d'un torn ja tancat no el pot
		// reobrir ni repetir-ne el resum.
		return m, nil
	}
	m.pinta(m.torn.RepCompactacio(msg.room))
	return m.avanca()
}

func (m Model) onAgentExtensioMsg(msg agentExtensioMsg) (tea.Model, tea.Cmd) {
	m.cancel = nil
	if m.cancelRequested {
		return m.cancellaTorn()
	}
	if m.torn == nil || m.torn.Acabat() {
		// Un missatge endarrerit d'un torn ja tancat no el pot
		// reobrir ni repetir-ne el resum.
		return m, nil
	}
	m.pinta(m.torn.RepAmpliacio(msg.resp, msg.err))
	return m.avanca()
}

func (m Model) onAgentExecMsg(msg agentExecMsg) (tea.Model, tea.Cmd) {
	m.cancel = nil
	if m.cancelRequested {
		return m.cancellaTorn()
	}
	m.refreshGitBranch()
	if m.planning {
		for _, r := range msg.results {
			m.planHist = append(m.planHist, agent.ToolMsg(r.call, r.out, r.imgs...))
			m.pushToolResult(r.call.Function.Name, r.out, strings.HasPrefix(r.out, "ERROR:"))
		}
		return m.dispatchPlanStep()
	}
	if m.torn == nil || m.torn.Acabat() {
		// Un missatge endarrerit d'un torn ja tancat no el pot
		// reobrir ni repetir-ne el resum.
		return m, nil
	}
	execs := make([]agent.Execucio, 0, len(msg.results))
	for _, r := range msg.results {
		execs = append(execs, agent.Execucio{Call: r.call, Sortida: r.out, Imatges: r.imgs, Diff: r.diff})
	}
	m.pinta(m.torn.RepExecucions(execs))
	return m.avanca()
}

func (m Model) onVerifyDoneMsg(msg verifyDoneMsg) (tea.Model, tea.Cmd) {
	m.busy = false
	m.cancel = nil
	m.status = T("barra.llest")
	if m.cancelRequested {
		m.cancelRequested = false
		m.push(systemLine(T("app.revisioCancel")))
		return m, nil
	}
	m.usedTokens += llm.EstimateTokens([]llm.Message{{Role: "user", Content: m.transcriptTail(6) + tools.GitDiff(m.cwd)}}) + llm.EstimateTokens([]llm.Message{{Role: "assistant", Content: msg.raw}})
	m.tokUp += llm.EstimateTokens([]llm.Message{{Role: "user", Content: m.transcriptTail(6) + tools.GitDiff(m.cwd)}})
	m.tokDown += llm.EstimateTokens([]llm.Message{{Role: "assistant", Content: msg.raw}})
	if msg.err != nil {
		m.push(systemLine(T("timeline.revisor") + ": error: " + msg.err.Error()))
		return m, nil
	}
	if msg.verdict.Approved {
		m.push(okStyle.Render("✓ " + T("app.veredicteOk")))
	} else {
		m.push(badStyle.Render("✗ " + T("app.veredicteKo")))
	}
	m.push(systemStyle.Render(msg.verdict.Summary))
	return m, nil
}

func (m Model) onAutonomousCheckpointMsg(msg autonomousCheckpointMsg) (tea.Model, tea.Cmd) {
	m.cancel = nil
	if m.torn == nil || m.torn.Acabat() {
		// Un missatge endarrerit d'un torn ja tancat no el pot
		// reobrir ni repetir-ne el resum.
		return m, nil
	}
	m.busy = false
	resum := agent.RenderCheckpoint(msg.checks, msg.verdict)
	m.pinta(m.torn.RepCheckpoint(resum, msg.verdict))
	return m.avanca()
}
