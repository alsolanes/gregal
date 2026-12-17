package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/agent"
	"gregal/internal/brand"
	serviceclient "gregal/internal/client"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/session"
	"gregal/internal/tema"
	"gregal/internal/tools"
	"gregal/internal/usercmd"
)

func (m Model) runCommand(text string) (tea.Model, tea.Cmd) {
	m.treuBenvinguda()
	parts := strings.Fields(text)
	m.push(dimStyle.Render(text))
	switch parts[0] {
	case "/quit", "/q":
		m.autoSave()
		return m, tea.Quit
	case "/help":
		m.push(helpBlock())
		return m, nil
	case "/agent":
		task := strings.TrimSpace(strings.TrimPrefix(text, "/agent"))
		if task == "" {
			m.push(systemLine(T("app.usAgent")))
			return m, nil
		}
		return m.startAgent(task)
	case "/parallel":
		task := strings.TrimSpace(strings.TrimPrefix(text, "/parallel"))
		if task == "" {
			m.push(systemLine(T("app.usParallel")))
			return m, nil
		}
		return m.startParallel(task)
	case "/retry", "/reintenta":
		return m.retryLast()
	case "/cancel":
		return m.cmdCancel(text, parts)
	case "/review":
		return m.cmdReview(text, parts)
	case "/stats":
		m.push(m.statsBlock())
		return m, nil
	case "/find":
		return m.cmdFind(text, parts)
	case "/queue":
		if len(parts) == 1 {
			if len(m.queued) == 0 {
				m.push(systemLine(T("cua.buida")))
				return m, nil
			}
			for i, item := range m.queued {
				m.push(systemLine(fmt.Sprintf("%d · %s", i+1, item)))
			}
			m.push(systemLine(T("cua.pista")))
			return m, nil
		}
		switch parts[1] {
		case "clear":
			m.queued = nil
			m.push(systemLine(T("cua.neta")))
			return m, nil
		case "rm":
			if len(parts) != 3 {
				m.push(systemLine(T("cua.us")))
				return m, nil
			}
			n, err := strconv.Atoi(parts[2])
			if err != nil || n < 1 || n > len(m.queued) {
				m.push(systemLine(T("cua.index")))
				return m, nil
			}
			m.queued = append(m.queued[:n-1], m.queued[n:]...)
			m.push(systemLine(T("cua.treta")))
			return m, nil
		default:
			m.push(systemLine(T("cua.us")))
			return m, nil
		}
	case "/roles":
		var names []string
		for n, r := range m.cfg.Roles {
			names = append(names, fmt.Sprintf("%s→%s/%s", n, r.Provider, r.Model))
		}
		m.push(systemLine(T("app.rols") + strings.Join(names, " · ")))
		return m, nil
	case "/role":
		return m.cmdRole(text, parts)
	case "/model":
		return m.cmdModel(text, parts)
	case "/mode":
		return m.cmdMode(text, parts)
	case "/goal":
		return m.goalCommand(strings.TrimSpace(strings.TrimPrefix(text, "/goal")))
	case "/plan":
		return m.startPlan(strings.TrimSpace(strings.TrimPrefix(text, "/plan")))
	case "/graf", "/grafs":
		return m.flowCommand(strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(text, "/grafs"), "/graf")))
	case "/rewind":
		return m.cmdRewind(text, parts)
	case "/diff":
		return m.cmdDiff(text, parts)
	case "/export":
		return m.exportCmd(parts[1:])
	case "/compact":
		if len(m.convo) == 0 {
			m.push(systemLine(T("app.resACompactar")))
			return m, nil
		}
		return m.maybeCompactCmd(true)
	case "/agents":
		m.push(systemLine(m.agentsList()))
		return m, nil
	case "/btw":
		return m.btwCmd(strings.TrimPrefix(text, "/btw"))
	case "/recap":
		return m.recapCmd(strings.TrimPrefix(text, "/recap"))
	case "/perque":
		return m.perqueCmd(strings.TrimPrefix(text, "/perque"))
	case "/mapa":
		return m.mapaCmd()
	case "/remember":
		if err := config.Remember(strings.TrimSpace(strings.TrimPrefix(text, "/remember"))); err != nil {
			m.push(systemLine("⚠ " + err.Error()))
			return m, nil
		}
		m.push(systemLine(T("app.apuntat")))
		return m, nil
	case "/knowledge":
		return m.knowledgeCmd(strings.TrimPrefix(text, "/knowledge"))
	case "/recall":
		lines := config.Recall(strings.TrimSpace(strings.TrimPrefix(text, "/recall")))
		if len(lines) == 0 {
			m.push(systemLine(T("app.memBuida")))
			return m, nil
		}
		m.push(systemLine(T("app.memoria") + strings.Join(lines, "\n")))
		return m, nil
	case "/forget":
		return m.cmdForget(text, parts)
	case "/nota":
		if err := config.Note(m.cwd, strings.TrimSpace(strings.TrimPrefix(text, "/nota"))); err != nil {
			m.push(systemLine("⚠ " + err.Error()))
			return m, nil
		}
		m.push(systemLine(T("app.notaDesada")))
		return m, nil
	case "/notes":
		lines := config.Notes(m.cwd, strings.TrimSpace(strings.TrimPrefix(text, "/notes")))
		if len(lines) == 0 {
			m.push(systemLine(T("app.senseNotes")))
			return m, nil
		}
		m.push(systemLine(T("app.notesTitol") + strings.Join(lines, "\n")))
		return m, nil
	case "/oblida-nota":
		return m.cmdOblidaNota(text, parts)
	case "/theme":
		return m.cmdTheme(text, parts)
	case "/mouse":
		return m.cmdMouse(text, parts)
	case "/copy":
		return m.cmdCopy(text, parts)
	case "/attach":
		return m.cmdAttach(text, parts)
	case "/worktree", "/worktrees":
		return m.worktreeCommand(strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(text, "/worktrees"), "/worktree")))
	case "/checkpoints":
		return m.cmdCheckpoints(text, parts)
	case "/mcp":
		// Estat, prompts i «/mcp connect <servidor>» (OAuth): mcp_tui.go.
		return m.mcpCommand(parts[1:])
	case "/google":
		// Comptes de Google: connectar (loopback), accions i desconnectar: google_tui.go.
		return m.googleCommand(parts[1:])
	case "/connect":
		m.push(systemLine(T("app.connectant")))
		return m, func() tea.Msg {
			c, health, err := serviceclient.Discover(context.Background())
			return serviceStatusMsg{client: c, health: health, err: err}
		}
	case "/pin":
		return m.cmdPin(text, parts)
	case "/permissions", "/permisos":
		return m.cmdPermissions(text, parts)
	case "/reviewer":
		m.menu = reviewerMenu(&m)
		return m, nil
	case "/settings", "/config":
		m.menu = settingsMenu(&m)
		return m, nil
	case "/key", "/apikey":
		arg := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(text, "/apikey"), "/key"))
		return m.handleKeyCommand(arg)
	case "/provider":
		m.push(m.providerCmd(strings.TrimSpace(strings.TrimPrefix(text, "/provider"))))
		return m, nil
	case "/autoreview":
		return m.cmdAutoreview(text, parts)
	case "/permissiu":
		return m.cmdPermissiu(text, parts)
	case "/read":
		return m.cmdRead(text, parts)
	case "/bash":
		cmd := strings.TrimSpace(strings.TrimPrefix(text, "/bash"))
		if cmd == "" {
			m.push(systemLine(T("app.usBash")))
			return m, nil
		}
		if m.mode == "chat" {
			if class, reason := tools.Classify(cmd); class != "allow" {
				m.push(badStyle.Render(T("app.xatLecturaCurt") + reason + ")"))
				return m, nil
			}
		}
		switch class, reason := tools.Classify(cmd); class {
		case "deny":
			m.push(badStyle.Render("✗ " + T("app.bloquejat") + reason))
			return m, nil
		case "allow":
			m.push(dimStyle.Render("$ " + cmd))
			m.busy = true
			m.status = T("est.executant")
			return m, func() tea.Msg {
				out, err := tools.BashIn(m.cwd, cmd, tools.DefaultTimeout)
				return bashDoneMsg{cmd: cmd, out: out, err: err}
			}
		default:
			m.confirmIdx = 0
			m.pending = &pendingOp{
				desc: "bash: " + cmd,
				run: func(ctx context.Context) (string, error) {
					return tools.BashCtx(ctx, m.cwd, cmd, tools.DefaultTimeout)
				},
			}
			m.status = T("est.confirmaCurt")
			m.push(warnStyle.Render("$ " + cmd + T("app.foraLlista")))
			return m, nil
		}
	case "/edit":
		return m.cmdEdit(text, parts)
	case "/write":
		return m.cmdWrite(text, parts)
	case "/verify":
		return m.cmdVerify(text, parts)
	case "/save":
		return m.cmdSave(text, parts)
	case "/sessions":
		return m.cmdSessions(text, parts)
	case "/resume":
		return m.cmdResume(text, parts)
	case "/clear":
		return m.cmdClear(text, parts)
	default:
		// Ordres personalitzades (~/.config/gregal/commands/*.md,
		// <projecte>/.gregal/commands/*.md): s'expandeixen i entren com
		// a text d'usuari normal (l'historial ja duu la línia /nom).
		// Prompts dels servidors MCP: /mcp__servidor__prompt args.
		if m.isMCPPrompt(text) {
			m.push(dimStyle.Render("⟳ " + parts[0] + " (mcp)"))
			return m, expandMCPPromptCmd(m.mcp, text)
		}
		if c, args, ok := usercmd.Resolve(m.cwd, text); ok {
			m.push(dimStyle.Render("⟳ /" + c.Name + " (" + c.Source + ")"))
			return m.submitText(usercmd.Expand(c, args))
		}
		m.push(warnStyle.Render(T("app.ordreDesconeguda") + parts[0]))
		return m, nil
	}
}

func (m Model) cmdCancel(text string, parts []string) (tea.Model, tea.Cmd) {
	if m.serviceClient == nil {
		m.push(systemLine(T("app.capServei")))
		return m, nil
	}
	c := m.serviceClient
	sessionID := m.serviceSession
	runID := m.serviceRunID
	m.push(systemLine(T("app.serveiAturant")))
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// Amb run conegut, la cancel·lació identifica EL torn; si el
		// desconeixem (TUI acabat de connectar), cau al cancel de sessió.
		if runID > 0 {
			if err := c.CancelRun(ctx, runID); err != nil {
				return serviceCancelMsg{err: err}
			}
			return serviceCancelMsg{}
		}
		if err := c.Cancel(ctx, sessionID); err != nil {
			return serviceCancelMsg{err: err}
		}
		return serviceCancelMsg{}
	}
}

func (m Model) cmdReview(text string, parts []string) (tea.Model, tea.Cmd) {
	files, err := tools.GitDiffStructured(m.cwd)
	if err != nil {
		m.push(systemLine("review: " + err.Error()))
		return m, nil
	}
	m.menu = reviewMenu(files)
	if m.menu == nil {
		m.push(systemLine(T("review.net")))
	}
	return m, nil
}

func (m Model) cmdFind(text string, parts []string) (tea.Model, tea.Cmd) {
	query := strings.TrimSpace(strings.TrimPrefix(text, "/find"))
	if query == "" {
		query = m.lastFind
	}
	if query == "" {
		m.push(systemLine(T("find.us")))
		return m, nil
	}
	if !m.findNext(query) {
		m.push(systemLine(fmt.Sprintf(T("find.cap"), query)))
	}
	return m, nil
}

func (m Model) cmdRole(text string, parts []string) (tea.Model, tea.Cmd) {
	if len(parts) < 2 {
		m.menu = roleMenu(&m)
		return m, nil
	}
	name := parts[1]
	r, ok := m.cfg.Roles[name]
	if !ok || name == "reviewer" {
		m.push(systemLine(T("app.rolDesconegut")))
		return m, nil
	}
	m.role = name
	m.rolePinned = true
	m.status = T("barra.llest")
	m.push(systemLine(fmt.Sprintf(T("pick.rolActiu"), name, r.Provider, r.Model)))
	// La finestra és del model del rol: refresca-la (throttled) perquè la
	// barra i la compactació no quedin amb la del rol anterior.
	return m, m.detectWindowsCmd()
}

func (m Model) cmdModel(text string, parts []string) (tea.Model, tea.Cmd) {
	arg := strings.TrimSpace(strings.TrimPrefix(text, "/model"))
	if arg == "" {
		m.menu = modelMenu(&m)
		return m, nil
	}
	prov, model := m.roleRef().Provider, arg
	if i := strings.Index(arg, "/"); i >= 0 {
		prov, model = arg[:i], arg[i+1:]
	} else if f := strings.Fields(arg); len(f) == 2 {
		if _, ok := m.cfg.Providers[f[0]]; ok {
			// Dues paraules amb provider primer: /model strix Nex-2.5-mini.
			prov, model = f[0], f[1]
		}
	} else if _, ok := m.cfg.Providers[arg]; ok {
		// Només un nom de provider: conserva el model del rol.
		prov, model = arg, m.roleRef().Model
	}
	if _, ok := m.cfg.Providers[prov]; !ok {
		m.push(systemLine(T("prov.desconegut") + prov))
		return m, nil
	}
	if strings.TrimSpace(model) == "" {
		m.push(systemLine(T("app.usModel")))
		return m, nil
	}
	r := m.roleRef()
	r.Provider, r.Model = prov, model
	m.cfg.Roles[m.role] = r
	m.status = T("barra.llest")
	msg := systemLine(fmt.Sprintf(T("rol.assignat"), m.role, prov, model))
	if kp := m.keyPromptIfMissing(prov); kp != "" {
		msg += "\n" + kp
	}
	m.push(msg)
	if ids, err := fetchModelIDs(m.cfg.Providers[prov].BaseURL, m.cfg.Providers[prov].APIKey); err == nil && len(ids) > 0 {
		if real, ok := matchModelFold(ids, model); ok && real != model {
			// El backend distingeix majúscules: corregeix sol.
			r.Model = real
			m.cfg.Roles[m.role] = r
			m.push(systemLine(fmt.Sprintf(T("app.majuscules"), model, real)))
		} else if !ok {
			m.push(warnStyle.Render("⚠ "+fmt.Sprintf(T("app.noLlista"), prov, model)) + dimStyle.Render(T("prov.disponibles")+shortIDs(ids)))
		}
	}
	// El model nou pot tenir una finestra diferent: refresca-la.
	return m, m.detectWindowsCmd()
}

func (m Model) cmdMode(text string, parts []string) (tea.Model, tea.Cmd) {
	arg := strings.TrimSpace(strings.TrimPrefix(text, "/mode"))
	if arg == "" {
		m.menu = modeMenu()
		return m, nil
	}
	mode := modeFromWord(arg)
	if mode == "" {
		m.push(systemLine(T("app.usMode")))
		return m, nil
	}
	m.setMode(mode)
	return m, nil
}

func (m Model) cmdRewind(text string, parts []string) (tea.Model, tea.Cmd) {
	arg := strings.TrimSpace(strings.TrimPrefix(text, "/rewind"))
	if arg == "" {
		files := tools.Active.Files()
		_, teFoto := tools.GitCPs.Baseline("", m.cwd)
		if len(files) == 0 && !teFoto {
			m.push(systemLine(T("app.resADesfer")))
			return m, nil
		}
		m.confirmIdx = 0
		m.pending = &pendingOp{
			desc: fmt.Sprintf(T("app.desferAvis"), len(files)),
			run: func(ctx context.Context) (string, error) {
				// Als repos git torna també a la foto d'abans de la sessió.
				out, err := tools.GitCPs.RewindAll("", m.cwd, nil)
				if err == nil {
					m.convo = truncConvo(m.convo, tools.Active.ConvoLenAt(0))
				}
				return out, err
			},
		}
		m.push(systemLine(T("app.desfaras") + strings.Join(files, ", ")))
		return m, nil
	}
	// /rewind gN → torna a la foto git N (bash inclòs).
	if strings.HasPrefix(arg, "g") {
		var n int
		if _, err := fmt.Sscanf(arg[1:], "%d", &n); err != nil {
			m.push(systemLine(T("app.usRewind")))
			return m, nil
		}
		m.confirmIdx = 0
		m.pending = &pendingOp{
			desc: fmt.Sprintf(T("app.tornarCheckpoint"), n),
			run: func(ctx context.Context) (string, error) {
				out, convoLen, err := tools.GitCPs.RewindTo("", n, nil)
				if err == nil && convoLen >= 0 {
					m.convo = truncConvo(m.convo, convoLen)
				}
				return out, err
			},
		}
		m.push(systemLine(fmt.Sprintf(T("app.tornarasCheckpoint"), n)))
		return m, nil
	}
	// /rewind N → torna al checkpoint N (vegeu /checkpoints).
	var seq int
	if _, err := fmt.Sscanf(arg, "%d", &seq); err != nil {
		m.push(systemLine(T("app.usRewind")))
		return m, nil
	}
	m.confirmIdx = 0
	m.pending = &pendingOp{
		desc: fmt.Sprintf(T("app.tornarCheckpoint"), seq),
		run: func(ctx context.Context) (string, error) {
			out, err := tools.Active.RewindTo(seq)
			if err == nil {
				m.convo = truncConvo(m.convo, tools.Active.ConvoLenAt(seq))
			}
			return out, err
		},
	}
	m.push(systemLine(fmt.Sprintf(T("app.tornarasCheckpoint"), seq)))
	return m, nil
}

func (m Model) cmdDiff(text string, parts []string) (tea.Model, tea.Cmd) {
	cps := tools.Active.Checkpoints()
	if len(cps) == 0 {
		m.push(systemLine(T("app.capCanviFitxers")))
	} else {
		var rows []string
		for _, c := range cps {
			rows = append(rows, fmt.Sprintf("#%d %s %s", c.Seq, c.Op, c.Path))
		}
		m.push(hunkStyle.Render(T("app.canvisSessio")) + "\n" + indentTool(strings.Join(rows, "\n")))
	}
	if gd := strings.TrimSpace(tools.GitDiff(m.cwd)); gd != "" {
		m.push(indentTool(capText(gd, 2000)))
	}
	return m, nil
}

func (m Model) cmdForget(text string, parts []string) (tea.Model, tea.Cmd) {
	n, err := config.Forget(strings.TrimSpace(strings.TrimPrefix(text, "/forget")))
	if err != nil {
		m.push(systemLine("⚠ " + err.Error()))
		return m, nil
	}
	if n == 0 {
		m.push(systemLine(T("app.capResultat")))
		return m, nil
	}
	m.push(systemLine(fmt.Sprintf(T("app.oblidadesEntrades"), n)))
	return m, nil
}

func (m Model) cmdOblidaNota(text string, parts []string) (tea.Model, tea.Cmd) {
	n, err := config.ForgetNote(m.cwd, strings.TrimSpace(strings.TrimPrefix(text, "/oblida-nota")))
	if err != nil {
		m.push(systemLine("⚠ " + err.Error()))
		return m, nil
	}
	if n == 0 {
		m.push(systemLine(T("app.capNota")))
		return m, nil
	}
	m.push(systemLine(fmt.Sprintf(T("app.oblidadesNotes"), n)))
	return m, nil
}

func (m Model) cmdTheme(text string, parts []string) (tea.Model, tea.Cmd) {
	arg := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(text, "/theme")))
	if arg == "menu" || arg == "" {
		m.menu = themeMenu(&m)
		return m, nil
	}
	nou := ""
	if arg == "dark" {
		arg = "fosc"
	} else if arg == "light" {
		arg = "clar"
	}
	for _, t := range config.TemesSuportats {
		if arg == t {
			nou = t
			break
		}
	}
	if nou == "" {
		// Un branding instal·lat, pel nom o per l'id («/theme acme»).
		id := brand.Slug(strings.TrimPrefix(arg, tema.PrefixBrand))
		if _, err := brand.Get(id); id != "" && err == nil {
			nou = brand.ThemeName(id)
		}
	}
	if nou == "" {
		noms := append([]string(nil), config.TemesSuportats...)
		for _, p := range brand.List() {
			noms = append(noms, p.ID)
		}
		m.push(systemLine(T("app.temaNo") + arg + T("app.temaNoms") + strings.Join(noms, ", ") + ")"))
		return m, nil
	}
	missatge := T("app.tema") + m.applyTheme(nou)
	if err := m.cfg.Save(m.cfgPath); err != nil {
		missatge += T("app.noDesat") + err.Error() + ")"
	}
	m.push(systemLine(missatge))
	m.refresh()
	return m, nil
}

func (m Model) cmdMouse(text string, parts []string) (tea.Model, tea.Cmd) {
	arg := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(text, "/mouse")))
	switch arg {
	case "on":
		m.mouseOn = true
	case "off":
		m.mouseOn = false
	case "":
		m.mouseOn = !m.mouseOn
	default:
		m.push(systemLine(T("app.usMouse")))
		return m, nil
	}
	if m.mouseOn {
		m.cfg.Mouse = "on"
	} else {
		m.cfg.Mouse = "off"
	}
	estat := T("app.ratoliOn")
	if !m.mouseOn {
		estat = T("app.ratoliOff")
	}
	if err := m.cfg.Save(m.cfgPath); err != nil {
		m.push(systemLine(estat + T("app.noDesat") + err.Error() + ")"))
	} else {
		m.push(systemLine(estat + T("set.desat")))
	}
	if m.mouseOn {
		return m, tea.EnableMouseCellMotion
	}
	return m, tea.DisableMouse
}

func (m Model) cmdCopy(text string, parts []string) (tea.Model, tea.Cmd) {
	arg := strings.TrimSpace(strings.TrimPrefix(text, "/copy"))
	n := 1
	if arg != "" {
		fmt.Sscanf(arg, "%d", &n)
		if n < 1 {
			n = 1
		}
	}
	found := 0
	body := ""
	for i := len(m.convo) - 1; i >= 0; i-- {
		if m.convo[i].Role == "assistant" && strings.TrimSpace(m.convo[i].Content) != "" {
			found++
			if found == n {
				body = m.convo[i].Content
				break
			}
		}
	}
	if body == "" {
		m.push(systemLine(T("app.resACopiar")))
		return m, nil
	}
	how, err := copyToClipboard(body)
	if err != nil {
		m.push(systemLine("⚠ " + err.Error()))
		return m, nil
	}
	m.push(systemLine(fmt.Sprintf(T("app.copiat"), len([]rune(body)), how)))
	return m, nil
}

func (m Model) cmdAttach(text string, parts []string) (tea.Model, tea.Cmd) {
	// /attach <ruta> [text]: afegeix la imatge a la conversa (val per
	// al xat i per al pròxim torn d'agent, que se sembra de m.convo).
	rest := strings.TrimSpace(strings.TrimPrefix(text, "/attach"))
	if rest == "" {
		m.push(systemLine(T("app.usAttach")))
		return m, nil
	}
	fields := strings.Fields(rest)
	caption := "imatge adjunta: " + fields[0]
	if len(fields) > 1 {
		caption = strings.TrimSpace(strings.TrimPrefix(rest, fields[0]))
	}
	u, err := tools.ReadImageDataURL(fields[0])
	if err != nil {
		m.push(systemLine("⚠ " + err.Error()))
		return m, nil
	}
	m.convo = append(m.convo, llm.Message{Role: "user", Content: caption, Images: []string{u}})
	m.push(systemLine("▣ " + fmt.Sprintf(T("app.imatgeAdjunta"), fields[0])))
	return m, nil
}

func (m Model) cmdCheckpoints(text string, parts []string) (tea.Model, tea.Cmd) {
	cps := tools.Active.Checkpoints()
	gits := tools.GitCPs.List("")
	if len(cps) == 0 && len(gits) == 0 {
		m.push(systemLine(T("app.capCheckpoint")))
		return m, nil
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("checkpoints (%d):\n", len(cps)+len(gits)))
	for _, e := range cps {
		fmt.Fprintf(&b, "  %d · %s %s\n", e.Seq, e.Op, e.Path)
	}
	for _, g := range gits {
		fmt.Fprintf(&b, "  g%d · git %s · %s\n", g.N, g.Label, g.At.Format("15:04:05"))
	}
	b.WriteString(T("app.rewindPista"))
	m.push(systemLine(b.String()))
	return m, nil
}

func (m Model) cmdPin(text string, parts []string) (tea.Model, tea.Cmd) {
	if len(m.convo) == 0 {
		m.push(systemLine(T("app.resAFixar")))
		return m, nil
	}
	cwd := m.cwd
	if strings.TrimSpace(cwd) == "" {
		cwd, _ = os.Getwd()
	}
	name := m.sessionFile
	if name == "" {
		name = session.NewName()
	}
	m.pinned = !m.pinned
	path, err := session.SaveSession(session.DefaultDir(), session.Session{
		Name: name, Role: m.role, Pinned: m.pinned, Workspace: cwd,
		Compacted: m.compacted, Convo: m.convo, Activity: timelineToSession(m.timeline),
	})
	if err != nil {
		m.pinned = !m.pinned
		m.push(systemLine("pin: " + err.Error()))
		return m, nil
	}
	m.sessionFile = strings.TrimSuffix(filepath.Base(path), ".json")
	estat := T("app.convDesfixada")
	if m.pinned {
		estat = T("app.convFixada")
	}
	m.push(systemLine(estat))
	return m, nil
}

func (m Model) cmdPermissions(text string, parts []string) (tea.Model, tea.Cmd) {
	if len(parts) == 1 {
		m.menu = accessMenu(&m)
		return m, nil
	}
	if len(parts) == 2 && parts[1] == "tools" {
		m.menu = permissionsMenu(&m)
		return m, nil
	}
	if len(parts) == 2 && parts[1] != "show" {
		if a := agent.AccessFromWord(parts[1]); a != "" {
			m.setAccess(a)
			m.push(okStyle.Render("◆ "+accessLabel(a)) + dimStyle.Render(" — "+accessHelp(a)))
			return m, nil
		}
	}
	if len(parts) != 2 || parts[1] != "show" {
		m.push(systemLine(T("app.usPerms")))
		return m, nil
	}
	var rows []string
	for _, n := range []string{"read", "bash", "write", "edit", "patch", "grep", "glob", "web_search", "web_fetch", "delegate", "read_image", "gh_issue", "gh_pr", "office_read", "office_edit"} {
		d, why := m.policy.Decide(m.mode, n, "{}")
		rows = append(rows, fmt.Sprintf("%s→%s (%s)", n, d, why))
	}
	m.push(systemLine(fmt.Sprintf(T("app.modePermisos"), m.mode, strings.Join(rows, " · "))))
	if len(m.policy.BashAllow) > 0 {
		m.push(systemLine("bash_allow: " + strings.Join(m.policy.BashAllow, ", ")))
	}
	if len(m.policy.BashDeny) > 0 {
		m.push(systemLine("bash_deny: " + strings.Join(m.policy.BashDeny, ", ")))
	}
	return m, nil
}

func (m Model) cmdAutoreview(text string, parts []string) (tea.Model, tea.Cmd) {
	arg := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(text, "/autoreview")))
	switch arg {
	case "on", "sí", "si", "s":
		m.autoReview = true
	case "off", "no", "n":
		m.autoReview = false
	case "":
		m.autoReview = !m.autoReview
	default:
		m.push(systemLine(T("app.usAutoreview")))
		return m, nil
	}
	if m.autoReview {
		m.permissive = false
		m.push(warnStyle.Render(T("app.autoreviewOn")))
	} else {
		m.push(systemLine(T("app.autoreviewOff")))
	}
	return m, nil
}

func (m Model) cmdPermissiu(text string, parts []string) (tea.Model, tea.Cmd) {
	// Nom antic del mode que aprovava-ho-tot: ara és l'Autonomia total
	// (on) o tornar a Aprova les edicions (off).
	arg := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(text, "/permissiu")))
	full := false
	switch arg {
	case "on", "sí", "si", "s":
		full = true
	case "off", "no", "n":
	case "":
		full = !m.permissive
	default:
		m.push(systemLine(T("app.usPermissiu")))
		return m, nil
	}
	if full {
		m.setAccess(agent.AccessFull)
		m.push(warnStyle.Render(T("app.permissiuActiu")) + dimStyle.Render(T("app.denyBloqueja")))
	} else {
		m.setAccess(agent.AccessEdits)
		m.push(systemLine(T("app.permissiuOff")))
	}
	return m, nil
}

func (m Model) cmdRead(text string, parts []string) (tea.Model, tea.Cmd) {
	if len(parts) < 2 {
		m.push(systemLine(T("app.usRead")))
		return m, nil
	}
	off, lim := 1, 0
	if len(parts) > 2 {
		off, _ = strconv.Atoi(parts[2])
	}
	if len(parts) > 3 {
		lim, _ = strconv.Atoi(parts[3])
	}
	// Word/Excel/PowerPoint: lector propi (el Read pla
	// tornaria brossa binària del zip).
	var out string
	var err error
	if tools.OfficeKind(parts[1]) != "" {
		out, err = tools.OfficeRead(workspacePath(m.cwd, parts[1]))
	} else if tools.IsPDF(parts[1]) {
		out, err = tools.PdfText(workspacePath(m.cwd, parts[1]))
	} else {
		out, err = tools.Read(workspacePath(m.cwd, parts[1]), off, lim)
	}
	if err != nil {
		m.push(systemLine("read: " + err.Error()))
		return m, nil
	}
	m.push(systemLine(T("app.llegit") + parts[1]))
	m.push(capText(out, 4000))
	return m, nil
}

func (m Model) cmdEdit(text string, parts []string) (tea.Model, tea.Cmd) {
	if m.mode == "chat" {
		m.push(systemLine(T("app.xatNomesLectura")))
		return m, nil
	}
	if len(parts) < 3 {
		m.push(systemLine(T("app.usEdit")))
		return m, nil
	}
	start, end, ok := parseRange(parts[2])
	if !ok {
		m.push(systemLine(T("app.rangInvalid")))
		return m, nil
	}
	path := workspacePath(m.cwd, parts[1])
	raw, err := os.ReadFile(path)
	if err != nil {
		m.push(systemLine("edit: " + err.Error()))
		return m, nil
	}
	total := len(strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n"))
	if start < 1 || end < start || end > total {
		m.push(systemLine(fmt.Sprintf(T("app.rangFora"), total)))
		return m, nil
	}
	m.editing = true
	m.editPath = path
	m.editStart, m.editEnd = start, end
	m.editBuf = nil
	m.status = fmt.Sprintf(T("app.editantEstat"), parts[1], start, end)
	m.push(systemLine(fmt.Sprintf(T("app.editantActual"), parts[1], start, end)))
	m.push(dimStyle.Render(capText(blockLines(string(raw), start, end), 1500)))
	m.push(systemLine(T("app.escriuReempl")))
	return m, nil
}

func (m Model) cmdWrite(text string, parts []string) (tea.Model, tea.Cmd) {
	if m.mode == "chat" {
		m.push(systemLine(T("app.xatNomesLectura")))
		return m, nil
	}
	if len(parts) < 2 {
		m.push(systemLine(T("app.usWrite")))
		return m, nil
	}
	m.writing = true
	m.writePath = workspacePath(m.cwd, parts[1])
	m.writeBuf = nil
	m.status = fmt.Sprintf(T("app.escrivintEstat"), parts[1])
	m.push(systemLine(T("app.escrivint") + parts[1] + T("app.finsEnd")))
	return m, nil
}

func (m Model) cmdVerify(text string, parts []string) (tea.Model, tea.Cmd) {
	if len(parts) >= 3 && parts[1] == "mode" {
		switch parts[2] {
		case "off", "manual", "auto", "both", "strict":
			m.cfg.Verify.Mode = parts[2]
			if err := m.cfg.Save(m.cfgPath); err != nil {
				m.push(systemLine("verify.mode: " + parts[2] + T("app.noDesat") + err.Error() + ")"))
			} else {
				m.push(systemLine("verify.mode: " + parts[2] + T("set.desat")))
			}
		default:
			m.push(systemLine(T("app.usVerify")))
		}
		return m, nil
	}
	// Interruptor ràpid: on = verifica sol després de feina real,
	// off = res de verificació. Es desa al config com el mode.
	if len(parts) >= 2 && (parts[1] == "on" || parts[1] == "off" || parts[1] == "toggle") {
		mode := parts[1]
		if mode == "toggle" {
			if m.autoVerify() {
				mode = "off"
			} else {
				mode = "on"
			}
		}
		if mode == "on" {
			m.cfg.Verify.Mode = "auto"
		} else {
			m.cfg.Verify.Mode = "off"
		}
		if err := m.cfg.Save(m.cfgPath); err != nil {
			m.push(systemLine("verify: " + mode + T("app.noDesat") + err.Error() + ")"))
		} else {
			clau := "app.verifyDesactivada"
			if mode == "on" {
				clau = "app.verifyActivada"
			}
			m.push(systemLine(T(clau) + fmt.Sprintf(T("app.verifyModeDesat"), m.cfg.Verify.Mode)))
		}
		return m, nil
	}
	if !m.manualVerify() {
		m.push(systemLine(T("app.verifyOff") + m.cfg.Verify.Mode + ")"))
		return m, nil
	}
	if len(m.convo) == 0 {
		m.push(systemLine(T("app.resAVerificar")))
		return m, nil
	}
	m.busy = true
	m.status = T("est.verificant")
	cmd, cancel := m.sendVerify()
	m.cancel = cancel
	m.cancelRequested = false
	return m, cmd
}

func (m Model) cmdSave(text string, parts []string) (tea.Model, tea.Cmd) {
	name := strings.TrimSpace(strings.TrimPrefix(text, "/save"))
	if len(m.convo) == 0 {
		m.push(systemLine(T("app.resADesar")))
		return m, nil
	}
	cwd, _ := os.Getwd()
	path, err := session.SaveSession(session.DefaultDir(), session.Session{
		Name:   name,
		Role:   m.role,
		Pinned: m.pinned,
		Workspace: func() string {
			if strings.TrimSpace(m.cwd) != "" {
				return m.cwd
			}
			return cwd
		}(),
		Compacted: m.compacted,
		Convo:     m.convo,
		Activity:  timelineToSession(m.timeline),
	})
	if err != nil {
		m.push(systemLine("save: " + err.Error()))
		return m, nil
	}
	m.sessionFile = strings.TrimSuffix(filepath.Base(path), ".json")
	m.push(okStyle.Render("✓ " + T("app.desatA") + path))
	return m, nil
}

func (m Model) cmdSessions(text string, parts []string) (tea.Model, tea.Cmd) {
	// Un selector amb fletxes, amb l'última sessió ja triada: nou de
	// cada deu cops el que es vol és reprendre l'última. Sense cap
	// sessió desada, es diu i prou.
	m.sessDir = session.DefaultDir()
	if mn := resumeMenu(); mn != nil {
		mn.title = T("menu.sessions.llista")
		m.menu = mn
		return m, nil
	}
	m.push(llistaSessions(m.sessDir))
	return m, nil
}

func (m Model) cmdResume(text string, parts []string) (tea.Model, tea.Cmd) {
	if len(parts) < 2 {
		if mn := resumeMenu(); mn != nil {
			m.menu = mn
		} else {
			m.push(systemLine(T("app.capSessio")))
		}
		return m, nil
	}
	m.resumeTriada(session.DefaultDir(), parts[1])
	return m, nil
}

func (m Model) cmdClear(text string, parts []string) (tea.Model, tea.Cmd) {
	m.lines = nil
	m.convo = nil
	m.compacted = ""
	m.prefix.Reset()
	tools.OblidaTotsSeguiments() // el que el model havia llegit ja no és a la conversa
	m.sessionFile = ""
	m.pinned = false
	m.vp.SetContent("")
	m.push(systemLine(T("app.convNeta")))
	return m, nil
}

func (m Model) handleKeyCommand(arg string) (tea.Model, tea.Cmd) {
	fields := strings.Fields(arg)
	if len(fields) == 0 {
		if len(m.cfg.Providers) == 0 {
			m.push(systemLine(T("prov.capConfigurat")))
			return m, nil
		}
		m.menu = providerKeyMenu(&m)
		return m, nil
	}
	nom := fields[0]
	if len(fields) == 1 {
		// Si és un provider conegut, demana la clau de forma segura
		if _, ok := m.cfg.Providers[nom]; ok {
			m.pendingKeyFor = nom
			m.push(systemLine(fmt.Sprintf(T("alta.escriuClau"), nom) + T("prov.senseHistorial")))
			return m, nil
		}
		// Si no és un provider conegut, pot ser directament una clau per al provider actiu
		curProv := m.roleRef().Provider
		if _, ok := m.cfg.Providers[curProv]; ok {
			m.push(m.applyProviderKey(curProv, nom))
			return m, nil
		}
		m.push(systemLine(T("prov.desconegut") + nom))
		return m, nil
	}
	// /key <provider> <clau>
	if _, ok := m.cfg.Providers[nom]; !ok {
		m.push(systemLine(T("prov.desconegut") + nom))
		return m, nil
	}
	m.push(m.applyProviderKey(nom, fields[1]))
	return m, nil
}
