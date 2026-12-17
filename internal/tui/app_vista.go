package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"

	"gregal/internal/agent"
)

// inputBox pinta un composer amb intenció explícita: actuar o conversar.
func (m Model) inputBox() string {
	// Dues files: l'entrada a dalt i un peu a baix amb el mode, el model i
	// les tecles. Abans l'etiqueta anava a dalt i repetia la insígnia de
	// mode de la barra amb una descripció («crea · edita · executa») que,
	// a la vint-i-cinquena vegada, ja no diu res a ningú.
	c := boxIdle
	badge := composerChat
	nom := T("composer.xat")
	switch m.mode {
	case "code":
		c, badge, nom = amber, composerCode, T("composer.actua")
	case agent.ModeInspect:
		c, badge, nom = blue, modeInspectStyle, T("composer.consulta")
	case agent.ModeGoal:
		c, badge, nom = lilaFons, composerGoal, T("composer.objectiu")
	case agent.ModePlan:
		c, badge, nom = lilaFons, composerGoal, T("composer.plan")
	case agent.ModeAutonomous:
		c, badge, nom = teal, composerAuto, T("composer.autonomous")
	case agent.ModeDebug:
		c, badge, nom = amber, composerCode, T("composer.debug")
	}
	r := m.rolAgent()
	esquerra := badge.Render("● "+nom) + dimStyle.Render(" · "+r.Provider+"/"+r.Model)
	if m.permissive {
		esquerra += "  " + warnStyle.Render(T("barra.abastTot"))
	}
	if w := m.finestraAgent(); w > 0 {
		pct := m.promptEst * 100 / w
		ctxSt := dimStyle
		if pct >= 80 {
			ctxSt = badStyle
		} else if pct >= 50 {
			ctxSt = warnStyle
		}
		esquerra += "  " + ctxSt.Render(fmt.Sprintf("ctx %d%%", pct))
	}
	permisos := dimStyle.Render("■")
	if m.permissive {
		permisos = warnStyle.Render("□")
	}
	mascota := mascotFrames[0]
	if m.animacions {
		mascota = mascotFrames[m.visualFrame()%len(mascotFrames)]
	}
	dreta := faintStyle.Render(T("composer.ajuda")) + "  " + roleStyle.Render(mascota) + "  " + permisos
	if !m.vp.AtBottom() {
		dreta = projectStyle.Render(fmt.Sprintf("↕ %d%%", int(m.vp.ScrollPercent()*100))) + "  " + dreta
	}
	if n := len(m.mcp.Connecting()); n > 0 {
		dreta = dimStyle.Render(fmt.Sprintf(T("mcp.connectant"), n)) + "  " + dreta
	}

	switch {
	case m.histCerca != nil:
		c = escuma
		esquerra, dreta = m.etiquetaCercaHist(), ""
	case m.ajuda:
		esquerra, dreta = faintStyle.Render(T("ajuda.pistes")), ""
	case m.menu != nil:
		c = voraApagada
		esquerra, dreta = faintStyle.Render(T("composer.selector")), ""
	case m.pending != nil:
		c = amber
		esquerra, dreta = warnStyle.Render(T("composer.confirma")), permisos
	case m.busy:
		// Amb feina, el peu és l'únic lloc on hi ha moviment: el spinner,
		// què fa, quant fa que hi és i com aturar-ho.
		c = amber
		what := strings.TrimSpace(m.status)
		if what == "" || what == T("barra.llest") {
			what = T("app.treballant")
		}
		// Sense columna lateral, el peu és l'únic lloc per dir què pretén.
		if !m.columnaActiva() && m.intencio != "" {
			what = m.intencio
		}
		glyph := windSpinnerFrames[m.visualFrame()%len(windSpinnerFrames)]
		esquerra = roleStyle.Render(glyph) + " " + spinnerStyle.Render(what)
		dreta = ""
		if !m.turnStart.IsZero() {
			dreta = faintStyle.Render(elapsedShort(time.Since(m.turnStart)))
		}
		if m.cancel != nil {
			if dreta != "" {
				dreta += "  "
			}
			dreta += faintStyle.Render(T("est.escAtura"))
		}
		dreta += "  " + logoStyle.Render(mascota) + "  " + permisos
	}

	cos := m.input.View()
	if m.pendingKeyFor != "" {
		c = amber
		esquerra = warnStyle.Render("◆ "+T("clau.titol")+" "+m.pendingKeyFor) +
			faintStyle.Render("  "+T("clau.pista"))
		dreta = ""
		cos = lipgloss.NewStyle().Foreground(escuma).Bold(true).Render("❯ ") +
			dimStyle.Render(strings.Repeat("•", len([]rune(m.keyBuf))))
	}

	w := max(m.vp.Width, 10)
	innerW := max(w-2, 8)
	peu := esquerra
	if dreta != "" {
		if gap := innerW - lipgloss.Width(esquerra) - lipgloss.Width(dreta); gap > 1 {
			peu = esquerra + strings.Repeat(" ", gap) + dreta
		} else {
			maxE := max(innerW-lipgloss.Width(dreta)-1, 0)
			if maxE > 0 {
				peu = lipgloss.NewStyle().MaxWidth(maxE).Render(esquerra) + " " + dreta
			} else {
				peu = lipgloss.NewStyle().MaxWidth(innerW).Render(dreta)
			}
		}
	} else {
		peu = lipgloss.NewStyle().MaxWidth(innerW).Render(esquerra)
	}
	hairline := lipgloss.NewStyle().Foreground(c).Render(strings.Repeat("▔", w))
	surface := lipgloss.NewStyle().
		Background(night).
		Width(w).
		Padding(0, 1).
		Render(cos + "\n" + peu)
	return hairline + "\n" + surface
}

func (m Model) headerLine() string {
	project := filepath.Base(filepath.Clean(m.cwd))
	if project == "." || project == string(filepath.Separator) || project == "" {
		project = m.cwd
	}
	// Sense el [45° NE]: la rosa dels vents és de la benvinguda. La
	// capçalera diu on ets i prou.
	logo := Logo()
	right := faintStyle.Render(m.version)
	branch := m.branch
	// El mode no hi és: ja mana al composer (color de la vora i etiqueta)
	// i surt a la barra d'estat; tres vegades a la mateixa pantalla era
	// soroll. La capçalera diu on ets: projecte i branca.
	build := func() string {
		left := logo + dimStyle.Render(" │ ") + projectStyle.Render(project)
		if branch != "" {
			left += dimStyle.Render(" │ ") + branchStyle.Render(branch)
		}
		return left
	}
	left := build()
	// Un projecte o una branca llargs no poden fer que la capçalera desbordi:
	// el terminal l'embolcallaria i tota la pantalla saltaria una fila. Es
	// retallen amb "…" (primer la branca, després el projecte) fins que hi
	// càpiguen amb la versió; si ni així, es talla en dur.
	for lipgloss.Width(left)+lipgloss.Width(right)+1 > m.vp.Width {
		switch {
		case len([]rune(branch)) > 8:
			branch = shorten(branch, len([]rune(branch))-4)
		case len([]rune(project)) > 6:
			project = shorten(project, len([]rune(project))-3)
		default:
			return lipgloss.NewStyle().MaxWidth(m.vp.Width).Render(left)
		}
		left = build()
	}
	gap := m.vp.Width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		return left
	}
	return left + strings.Repeat(" ", gap) + right
}

// md pinta una resposta en markdown a l'amplada de la conversa i en recorda
// la font (repintaMD).
func (m Model) md(text string) string {
	out := assistantMD(text, m.vp.Width)
	if m.mdFont != nil {
		// Mentre es rep una resposta es pinta a cada tros: quan el mapa
		// creix massa, només es queden les que encara són a la pantalla.
		if len(m.mdFont) > 2*len(m.lines)+64 {
			viu := make(map[string]bool, len(m.lines))
			for _, l := range m.lines {
				viu[l] = true
			}
			for k := range m.mdFont {
				if !viu[k] {
					delete(m.mdFont, k)
				}
			}
		}
		m.mdFont[out] = text
	}
	return out
}

// repintaMD torna a pintar les respostes a l'amplada actual.
func (m *Model) repintaMD() {
	if len(m.mdFont) == 0 {
		return
	}
	nou := make(map[string]string, len(m.mdFont))
	for i, l := range m.lines {
		if src, ok := m.mdFont[l]; ok {
			r := assistantMD(src, m.vp.Width)
			m.lines[i] = r
			nou[r] = src
		}
	}
	m.mdFont = nou
	if m.wrapMemo != nil {
		*m.wrapMemo = wrapMemo{}
	}
}

// View pinta capçalera, historial, entrada i barra d'estat.
func (m Model) View() string {
	if !m.ready {
		return T("app.carregant")
	}
	suggHL := dimStyle
	if w := m.finestraAgent(); w > 0 && m.promptEst*100/w >= 80 {
		suggHL = warnStyle
	}
	vp, sugg, todos, timeline, queue, ib := m.composicio(suggHL)
	conversa := m.pintaSeleccio(vp.View(), vp.YOffset, vp.Width)
	if caixa := m.dialegObert(); caixa != "" {
		conversa = superposa(conversa, caixa, m.vp.Width)
	}
	horiz := waveLine(m.vp.Width)
	if m.animacions && (m.busy || m.agentActive) {
		horiz = windWaveLine(m.vp.Width, m.visualFrame())
	}
	out := fmt.Sprintf("%s\n%s\n\n%s\n%s%s%s%s%s",
		m.headerLine(),
		horiz,
		conversa,
		sugg,
		todos,
		timeline,
		queue,
		ib,
	)
	// Centrat dins l'espai disponible (mínim 2 columnes a l'esquerra).
	out = lipgloss.NewStyle().PaddingLeft(m.margeEsquerre()).Render(out)
	// La columna del cockpit va a la dreta de tot, de dalt a baix: la
	// vista de l'esquerra ja fa `ample − 34` i això hi afegeix les 34.
	if m.columnaActiva() {
		out = lipgloss.JoinHorizontal(lipgloss.Top, out, m.cockpitColumna(ampleColumna, lipgloss.Height(out)))
	}
	if m.asciiMode {
		return asciiView(out)
	}
	return out
}

// treuBenvinguda esborra la targeta d'inici i la pista de sessions quan
// arriba el primer missatge. Ocupaven tretze de les trenta-quatre files
// d'una pantalla normal i no marxaven mai: la conversa començava a la
// meitat de baix i s'hi quedava tota la sessió.
func (m *Model) treuBenvinguda() {
	if m.benvingudaN <= 0 || len(m.lines) < m.benvingudaN {
		m.benvingudaN = 0
		return
	}
	m.lines = append([]string{}, m.lines[m.benvingudaN:]...)
	if m.streamLine -= m.benvingudaN; m.streamLine < 0 {
		m.streamLine = 0
	}
	m.benvingudaN = 0
	m.refresh()
}

// composicio calcula els blocs que van entre la conversa i la barra i el
// viewport tal com es pinta (alçada encongida pels blocs, seguint el final
// si l'usuari hi era). La selecció amb el ratolí la fa servir per saber
// quina fila de la conversa hi ha sota el cursor: ha de ser la mateixa
// que veu l'usuari, no la de m.vp sense encongir.
func (m Model) composicio(suggHL lipgloss.Style) (vp viewport.Model, sugg, todos, timeline, queue, ib string) {
	sugg = ""
	if list := m.suggestions(); len(list) > 0 {
		sel := m.suggIdx
		if sel < 0 {
			sel = 0
		}
		if sel >= len(list) {
			sel = len(list) - 1
		}
		rows := make([]string, 0, maxSugg)
		for i, c := range list {
			row := "  /" + c.name + " — " + c.desc
			if i == sel {
				row = suggHL.MaxWidth(m.vp.Width).Render("▸ /" + c.name + " — " + c.desc)
			} else {
				row = dimStyle.MaxWidth(m.vp.Width).Render(row)
			}
			rows = append(rows, row)
		}
		sugg = strings.Join(rows, "\n") + "\n"
	}
	// El selector, l'aprovació, la pregunta, la cerca i l'ajuda ja no
	// s'encabeixen entre la conversa i el composer: se superposen a la
	// conversa (vegeu overlay.go). El viewport no cedeix cap fila i el text
	// no salta en obrir-los ni en tancar-los.
	vp = m.vp
	todos = ""
	if m.showTodos && !m.columnaActiva() {
		todos = m.cockpitBox(m.vp.Width) + "\n"
	}
	timeline = ""
	if m.timelineOpen {
		timeline = m.timelineBox(m.vp.Width) + "\n"
	}
	queue = ""
	if len(m.queued) > 0 && !m.showTodos {
		queue = m.queueBox(m.vp.Width) + "\n"
	}
	// filesVisuals: files reals que ocupa un bloc ja renderitzat.
	// Comptar "\n" no n'hi ha prou: els blocs amb Width (confirmació,
	// pregunta, todos, suggeriments llargs) i el composer s'embolcalla i
	// ocupen més files visuals de les que diuen els salts. Si el viewport
	// no cedeix exactament aquestes, el total supera l'alçada del terminal
	// i el terminal fa scroll: tot el text anterior balla (amaga i mostra
	// blocs com el veredicte) amb cada tecla.
	filesVisuals := func(block string) int {
		if block == "" {
			return 0
		}
		return lipgloss.Height(strings.TrimSuffix(block, "\n"))
	}
	ib = m.inputBox()
	vp.Height -= filesVisuals(sugg) + filesVisuals(todos) + filesVisuals(timeline) + filesVisuals(queue)
	// El composer creix en escriure (multilínia o línies llargues que
	// s'embolcalla): el viewport ha de cedir l'excés sobre la base 3 que
	// ja descompta vpSize, o el total desborda i tot salta.
	if exc := lipgloss.Height(ib) - 3; exc > 0 {
		vp.Height -= exc
	}
	if vp.Height < 3 {
		vp.Height = 3
	}
	// Encongir el viewport (obrir un popup) no pot moure la lectura. Abans
	// qualsevol canvi d'alçada forçava GotoBottom, o sigui que amb
	// l'autocomplete obert era impossible quedar-se amunt: cada tecla et
	// tornava al final. Només seguim el final si l'usuari ja hi era.
	if m.vp.AtBottom() {
		vp.GotoBottom()
	}
	return vp, sugg, todos, timeline, queue, ib
}
