package telegram

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/goal"
	"gregal/internal/llm"
	"gregal/internal/runs"
	"gregal/internal/session"
	"gregal/internal/tools"
)

// roleRef retorna el provider i el rol demanats (o el de xat per defecte).
func (b *Bot) roleRef(name string) (config.Provider, config.Role) {
	if name == "" {
		name = "chat"
	}
	r, ok := b.cfg.Roles[name]
	if !ok {
		r = b.cfg.Roles["chat"]
	}
	return b.cfg.Providers[r.Provider], r
}

// toolLine resumeix una crida d'eina per l'activitat.
func toolLine(c llm.ToolCall) string {
	return toolLineNom(c.Function.Name, c.Function.Arguments)
}

// primeraLinia és la primera fila d'un text (per a l'activitat).
func primeraLinia(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// toolLineNom resumeix una crida d'eina (nom i arguments) per l'activitat.
func toolLineNom(name, args string) string {
	short := ""
	var v map[string]any
	if err := jsonUnmarshal(args, &v); err == nil {
		for _, k := range []string{"path", "command", "pattern"} {
			if s, ok := v[k].(string); ok && s != "" {
				short = s
				break
			}
		}
	}
	ico := map[string]string{"read": "📖", "write": "✍️", "edit": "🩹", "bash": "⚡️", "grep": "🔎", "glob": "🗂"}[name]
	if ico == "" {
		ico = "🔧"
	}
	return ico + " " + name + " " + truncate(short, 90)
}

func (b *Bot) routeReason(why string) string {
	if b.cfg != nil && b.cfg.Lang() == "ca" {
		return why
	}
	switch {
	case strings.HasPrefix(why, "router: amb imatges → rol "):
		return "router: image input → role " + strings.TrimPrefix(why, "router: amb imatges → rol ")
	case strings.HasPrefix(why, "router: sembla una pregunta → rol "):
		role := strings.TrimPrefix(why, "router: sembla una pregunta → rol ")
		lowCost := strings.HasSuffix(role, " (barat)")
		role = strings.TrimSuffix(role, " (barat)")
		if lowCost {
			role += " (low-cost)"
		}
		return "router: looks like a question → role " + role
	case strings.HasPrefix(why, "router: feina pesada → rol "):
		return "router: complex task → role " + strings.TrimPrefix(why, "router: feina pesada → rol ")
	default:
		return why
	}
}

func (b *Bot) eventMessage(e agent.Event) string {
	if e.Clau == "app.repetida" {
		return b.tr("eina repetida", "repeated tool call")
	}
	if b.cfg != nil && b.cfg.Lang() == "ca" {
		return e.Missatge()
	}
	if e.Clau != "" {
		switch e.Clau {
		case "app.ampliaSegueix":
			return fmt.Sprintf("continuing with %d more steps (now %d)", e.Args...)
		case "app.ampliaPerChecklist":
			return fmt.Sprintf("could not read whether to continue (%s), but the checklist is %d/%d: continuing with %d more steps (now %d)", e.Args...)
		case "app.checkpoint":
			return fmt.Sprintf("autonomous · checkpoint %d", e.Args...)
		case "app.passosEsgotats":
			return fmt.Sprintf("all %d available steps used: next is a summary, not completed work (say \"continue\" to carry on)", e.Args...)
		case "app.senseAccionsNoves":
			return "the model proposed no new actions (tools were repeated); closing the task…"
		case "app.ratxaVermella":
			return fmt.Sprintf("%d consecutive checks failed: asking the model to inspect the full error and check whether it predates this task", e.Args...)
		case "app.serverReintentCurt":
			return "server error; retrying this step…"
		case "app.todosPendents":
			return fmt.Sprintf("checklist %d/%d still pending; continuing automatically…", e.Args...)
		case "app.tornBuit":
			return fmt.Sprintf("the model ended the turn without a response (step %d/%d); try again or increase max_tokens", e.Args...)
		case "app.verifReintent":
			return "the last check failed; continuing…"
		case "app.anunciSenseFer":
			return "the model said what it would do and did not do it; asking it to do it…"
		case "app.visualPendent":
			return fmt.Sprintf("%d interface files changed without looking at them; asking for a capture…", e.Args...)
		case "compact.fallida":
			if len(e.Args) == 0 {
				return "compaction failed (will retry next turn)"
			}
			return fmt.Sprintf("compaction failed (will retry next turn): %v", e.Args[0])
		case "compact.fet":
			return fmt.Sprintf("conversation compacted: %d → %d messages + summary (%d characters)", e.Args...)
		case "est.agentCancel":
			return "agent cancelled"
		case "est.cancellat":
			return "cancelled"
		case "app.repetida":
			return "repeated tool call"
		}
	}
	switch e.Text {
	case agent.AvisEinaText:
		return "The model tried to call a tool by writing it as text instead of making a tool call, so it was not executed. Try again; if this keeps happening, this model may not handle tools well and should be switched to the code role."
	case agent.DoomGuide:
		return "REPEATED TOOL: this tool has already been called 3–4 times with the same or nearly the same arguments without progress. Change strategy (read another file, refine the pattern, or summarize what you have) instead of repeating it."
	case "ajornada: primer la pregunta":
		return "deferred: handle the question first"
	}
	if strings.HasPrefix(e.Text, "pregunta malformada: ") {
		return "malformed question: " + strings.TrimPrefix(e.Text, "pregunta malformada: ")
	}
	if strings.HasPrefix(e.Text, "bloquejada: ") {
		return "blocked: " + strings.TrimPrefix(e.Text, "bloquejada: ")
	}
	return e.Missatge()
}

// editInterval és el mínim entre dues edicions del mateix missatge.
// Telegram limita les edicions seguides (respon 429) i cada edició és una
// crida de xarxa; amb una cada 1,2 s el text continua semblant viu i no fem
// deu crides per resposta. El text NO es perd mai: tot queda al buffer, i
// tant la propera edició com l'última (la final, que sempre es fa) el posen
// sencer. Si es limités el text i no només el ritme, l'usuari veuria una
// resposta escapçada — i això seria pitjor que anar una mica més lent.
const editInterval = 1200 * time.Millisecond

// potEditar diu si toca editar ara; si és que sí, ho apunta.
func (b *Bot) potEditar(chatID int64) bool {
	b.editMu.Lock()
	t, vist := b.lastEdit[chatID]
	b.editMu.Unlock()
	if vist && time.Since(t) < editInterval {
		return false
	}
	b.marcaEditat(chatID)
	return true
}

// marcaEditat apunta que acabem de tocar el missatge del xat (enviar-lo o
// editar-lo). Compta l'enviament: Telegram també limita editar un missatge
// just després d'haver-lo enviat, i aquell instant és el que dona la
// resposta immediata a l'usuari.
func (b *Bot) marcaEditat(chatID int64) {
	b.editMu.Lock()
	defer b.editMu.Unlock()
	if b.lastEdit == nil {
		b.lastEdit = map[int64]time.Time{}
	}
	b.lastEdit[chatID] = time.Now()
}

// streamAnswer escriu o edita el missatge de resposta amb el text acumulat
// (markdown del model → HTML de Telegram).
func (b *Bot) streamAnswer(ctx context.Context, chatID int64, id *int, buf *strings.Builder, chunk string) {
	if buf.Len() > 0 {
		buf.WriteString("\n\n")
	}
	buf.WriteString(strings.TrimSpace(chunk))
	text := renderAnswer(buf.String())
	if *id == 0 {
		if m, err := b.api.SendMessage(ctx, chatID, text+" ▌", nil); err == nil {
			*id = m.MessageID
			b.marcaEditat(chatID)
		} else {
			b.logf("sendMessage (resposta): %v", err)
		}
		return
	}
	if !b.potEditar(chatID) {
		// Massa aviat per a una altra edició: el text ja és al buffer i el
		// posarà la propera (o la final, que no es limita mai).
		return
	}
	if err := b.api.EditMessageText(ctx, chatID, *id, text+" ▌", nil); err != nil {
		b.logf("editMessageText: %v", err)
	}
}

// finishAnswer treu el cursor final del missatge de resposta.
// Torna true si la resposta supera el límit i cal enviar-la sencera com a fitxer.
func (b *Bot) finishAnswer(ctx context.Context, chatID int64, id int, buf *strings.Builder) bool {
	if id == 0 || buf.Len() == 0 {
		return false
	}
	final := renderAnswer(buf.String())
	if err := b.api.EditMessageText(ctx, chatID, id, final, nil); err != nil {
		b.logf("editMessageText (final): %v", err)
	}
	return len([]rune(buf.String())) > 3900
}

// truncateFromStart retalla pel començament (els missatges llargs de Telegram).
func truncateFromStart(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return "…\n" + s[len(s)-max:]
}

// turn encua una tasca a la cua compartida. La clau de sessió és estable per
// xat de Telegram, independentment del nom visible de la conversa; així tots
// els missatges del mateix xat queden serialitzats i comparteixen cancel·lació.
func (b *Bot) turn(ctx context.Context, chatID int64, st *chatState, text string, images ...string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	st.mu.Lock()
	// Conservem el lock fins haver registrat l'ID pendent. L'executor pot
	// arrencar immediatament després de Submit; com que turnRun agafa el mateix
	// lock, /stop no pot observar una finestra on el torn existeix a la cua
	// però encara no figura ni com a actiu ni com a pendent.
	wasBusy := st.busy || st.runID != 0 || len(st.pendingRuns) > 0
	run, _, err := b.queue.Submit(func(runCtx context.Context, r runs.Run) error {
		return b.turnRun(runCtx, chatID, st, text, images, r)
	}, runs.Run{
		Session:   tgScope(chatID),
		Workspace: runs.WorkspaceKey(b.dirOf(st)),
		Priority:  runs.PriorityInteractive,
	})
	if err != nil {
		st.mu.Unlock()
		b.send(ctx, chatID, "⚠️ "+b.tr("No he pogut encuar el torn: ", "Could not queue the turn: ")+truncate(err.Error(), 250))
		return
	}
	st.pendingRuns = append(st.pendingRuns, run.ID)
	st.mu.Unlock()
	if wasBusy {
		b.sendKB(ctx, chatID, "⏳ "+b.tr("Torn encuat · treballaré en aquest xat per ordre d'arribada · /ara <code>&lt;tasca&gt;</code> si ha de passar abans", "Turn queued · I’ll work through this chat in order · use /ara <code>&lt;task&gt;</code> to move it ahead"), b.stopKB())
		return
	}
	// Mantén el contracte del handler anterior per al primer torn: qui crida
	// directament turn rep el resultat quan acaba, mentre que les peticions que
	// arriben amb el xat ocupat queden desacoblades a la cua.
	<-b.queue.Done(run.ID)
}

// turnRun executa una tasca amb l'agent i va publicant el progrés al xat.
// El context rebut és el de runs.Queue: cancel·lar des de la cua talla també
// la crida de model i les eines en curs.
func (b *Bot) turnRun(ctx context.Context, chatID int64, st *chatState, text string, images []string, run runs.Run) error {
	st.mu.Lock()
	st.busy = true
	st.runID = run.ID
	for i, id := range st.pendingRuns {
		if id == run.ID {
			st.pendingRuns = append(st.pendingRuns[:i], st.pendingRuns[i+1:]...)
			break
		}
	}
	// Un «ok» a mitja conversa és una resposta, no cortesia (SmallTalkFor).
	teConversa := agent.TeConversa(st.convo)
	// Mapa del projecte amb la tasca (fitxers, git, fitxers anomenats).
	// Historial on només s'afegeix: els mapes vells no es toquen (el nou és
	// un delta) i, si la memòria o les skills han canviat, la novetat va
	// amb la tasca en lloc de canviar el system prompt (PrefixEstable).
	sysBase := agent.AmbOwnership(agent.PromptForModel(b.cfg.SystemPrompt(), st.mode, b.cfg.CompactCode()), b.cfg, st.mode)
	sysCtx := agent.ContextProjecte(b.dirOf(st))
	nota := st.prefix.Novetats(sysBase, sysCtx)
	// Foto git d'inici de torn, feta mentre es construeix el mapa.
	tascaMapa := agent.CheckpointIMapa("", b.dirOf(st), st.mode, len(st.convo), text, st.convo)
	st.convo = append(st.convo, llm.Message{Role: "user", Content: agent.AmbNovetats(tascaMapa, nota), Images: images})
	mode, role := st.mode, st.role
	pinned := st.rolePinned
	// Sanejada a la font: una crida d'eina sense resposta (torn mort per
	// OOM o cancel·lat) fa que l'endpoint respongui 400 a CADA missatge
	// posterior — així es trenca el cicle.
	convo := llm.SanitizeHist(append([]llm.Message{}, st.convo...))
	st.mu.Unlock()
	// All exits release the queue identity, including the no-model greeting.
	defer func() {
		st.mu.Lock()
		st.busy = false
		st.cancel = nil
		if st.runID == run.ID {
			st.runID = 0
		}
		st.mu.Unlock()
	}()
	// Cortesia pura ("hola"): resposta directa sense model ni eines.
	if reply, ok := agent.SmallTalkFor(text, b.cfg.Lang(), teConversa, !b.cfg.SalutacioLocal()); ok && len(images) == 0 {
		b.send(ctx, chatID, reply)
		st.mu.Lock()
		st.convo = append(st.convo, llm.Message{Role: "assistant", Content: reply})
		st.mu.Unlock()
		b.saveSession(st)
		return nil
	}
	if !pinned {
		if routed, why := b.cfg.Route(text, len(images) > 0, role); routed != role && why != "" {
			role = routed
			b.send(ctx, chatID, "🔀 "+b.routeReason(why))
		}
	}

	tctx, cancel := context.WithCancel(ctx)
	st.mu.Lock()
	st.cancel = cancel
	st.mu.Unlock()
	defer cancel()

	// "escrivint…" mentre dura el torn. Rep el context com a paràmetre: més
	// avall el torn reconstrueix tctx (think, usage, hook scope) i llegir la
	// variable des d'aquesta goroutine era una cursa de dades.
	done := make(chan struct{})
	go func(ctx context.Context) {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				_ = b.api.SendChatAction(ctx, chatID, "typing")
			}
		}
	}(tctx)
	defer close(done)

	// La directiva d'idioma ha de quedar l'última (AmbContext).
	sys := st.prefix.Sys(sysBase, sysCtx, func(c string) string { return agent.AmbContext(sysBase, c) })

	var answerID int
	var answer strings.Builder
	var lastReply string
	var turnErr error
	var reportedError string
	toolCount, failCount := 0, 0
	// La traça d'eines s'acumula en silenci — amagada per defecte, es
	// consulta amb /eines — i el xat només veu el «typing», la resposta
	// i el resum final d'una línia. Cada torn comença amb la traça neta.
	st.mu.Lock()
	st.lastTrace = nil
	st.mu.Unlock()
	traca := func(line string) {
		st.mu.Lock()
		st.lastTrace = append(st.lastTrace, line)
		st.mu.Unlock()
	}

	// Els reintents del client queden a la traça (/eines): el xat no
	// s'omple de soroll però res no es perd.
	tctx = llm.WithRetryHook(tctx, func(attempt, total int, wait time.Duration, err error) {
		traca("↻ " + llm.RetryNote(attempt, total, wait, err))
	})

	// El motor decideix; aquí només es fa la feina (cridar el model,
	// executar eines, demanar permís) i es publica al xat. Abans el bot
	// portava una tercera màquina d'estats pròpia, sense compactació ni
	// síntesi, i cada arranjament del bucle s'havia de fer tres vegades.
	rolActual := func() (config.Provider, config.Role) { return b.roleRefFor(chatID, role) }
	// think: no del rol i comptador de tokens reals (topall de cost autònom).
	if _, r := rolActual(); r.Think != "" {
		tctx = llm.WithThink(tctx, r.Think)
	}
	tctx = agent.WithTurnMode(tctx, mode)
	uso := &llm.UsageMeter{}
	tctx = llm.WithUsage(tctx, uso)
	tctx = agent.WithHookScope(tctx, tgScope(chatID), b.dirOf(st))
	var checklist turnChecklist
	torn := agent.NouTorn(agent.OpcionsTorn{
		Todos: checklist.list,
		Usage: uso,
		Cfg:   b.cfg, Pol: b.polOf(st), Mode: mode, Tasca: text, MaxSteps: b.cfg.Agent.MaxSteps,
		Hist:      convo,
		SysPrompt: func() string { return sys },
		Finestra: func() (int, int) {
			_, r := rolActual()
			win := agent.Window(b.cfg, r)
			return win, agent.PromptBudget(win, r.MaxTokens)
		},
		Rol: func() (string, string) { _, r := rolActual(); return r.Provider, r.Model },
		Recordat: func(name, args string) bool {
			return b.remembers.Allowed(tgScope(chatID), agent.Sig(name, args))
		},
		Ctx: tctx, Sessio: tgScope(chatID), Workspace: b.dirOf(st),
		// permissions.mode: auto-review → el revisor decideix abans dels botons.
		Revisor: revisorBot(b.client, b.cfg),
		// En mode autònom el bot no demana permís: qui hi entra ja ha estat
		// filtrat per mayRunUnattended i els «deny» (sudo, rm -rf /, curl|sh)
		// es mantenen. En mode code el diàleg Permet/Sempre/Denega va igual.
		AutoAprova: func() bool { return mode == agent.ModeAutonomous },
	})
	pinta := func(evs []agent.Event) {
		for _, e := range evs {
			switch e.Tipus {
			case agent.EvCrida:
				toolCount++
				traca(toolLineNom(e.Eina, e.EinaArgs))
			case agent.EvResultat:
				if e.Fallada {
					failCount++
					traca("✗ " + e.Eina + " · " + truncate(primeraLinia(b.eventMessage(e)), 70))
				}
			case agent.EvResposta:
				lastReply = e.Text
				b.streamAnswer(tctx, chatID, &answerID, &answer, e.Text)
			case agent.EvError:
				reportedError = b.eventMessage(e)
				b.logf("turn error chat=%d: %s", chatID, reportedError)
				b.send(ctx, chatID, "⚠️ "+esc(truncate(reportedError, 1200)))
			case agent.EvAvis, agent.EvNota:
				if e.Clau == "app.tornBuit" {
					reportedError = b.eventMessage(e)
					turnErr = fmt.Errorf("agent: %s", reportedError)
					b.logf("turn error chat=%d: %s", chatID, reportedError)
					b.send(ctx, chatID, "⚠️ "+esc(reportedError))
				}
				if t := b.eventMessage(e); strings.TrimSpace(t) != "" {
					traca("· " + truncate(t, 120))
				}
			}
		}
	}
	avisaFallback := func(model string) {
		b.send(ctx, chatID, b.tr("↪ Primari caigut · respon el fallback ", "↪ Primary failed · using fallback ")+esc(model))
	}

	// Separate timer: a blocked model/tool must not block liveness notices.
	cond := &agent.Conductor{Client: b.client, Cfg: b.cfg, Torn: torn, Dir: b.dirOf(st), Rol: rolActual, OnFallback: avisaFallback,
		OnEspera: func(espera time.Duration, err error) {
			traca("↻ " + b.tr("proveïdor caigut, hi torno d'aquí a ", "provider down, retrying in ") + espera.String() + " · " + truncate(err.Error(), 80))
		}}

	var visibleSteps atomic.Int64
	stopHeartbeat := b.startTurnHeartbeat(tctx, chatID, &visibleSteps)
	defer stopHeartbeat()

bucle:
	for {
		if tctx.Err() != nil {
			pinta(torn.Cancella())
			break
		}
		visibleSteps.Store(int64(torn.Passos()))
		p := torn.Seguent()
		pinta(p.Events)
		switch p.Ordre {
		case agent.OrdrePasModel:
			// Pel conductor, com el headless: en streaming i amb el límit
			// d'inactivitat del motor. Abans era una crida sense streaming amb
			// un sostre de durada (20 minuts en autònom): un proveïdor penjat
			// no es detectava fins al final, i un model lent que encara
			// escrivia es tallava igualment.
			_, r := rolActual()
			content, raonament, calls, err := cond.PasModel(tctx, p, agent.SpecsForHist(mode, b.cfg.CompactFor(r), p.Hist), nil, nil)
			// El text que acompanya crides d'eina també es publica: és el
			// model explicant què farà. La resposta final arriba per EvResposta.
			if err == nil && len(calls) > 0 && strings.TrimSpace(content) != "" {
				b.streamAnswer(tctx, chatID, &answerID, &answer, content)
			}
			pinta(torn.RepPasCapturat(content, raonament, calls, err))

		case agent.OrdreCompacta:
			_, evs := cond.Compacta(tctx, p, sys)
			pinta(evs)

		case agent.OrdreExecuta:
			outs := agent.RunExecutions(p.Calls, func(_ int, c llm.ToolCall) agent.Execucio {
				// Amb el context del torn: /stop atura també l'eina a mitges,
				// no només la següent crida al model.
				o, handled, err := checklist.exec(c.Function.Name, c.Function.Arguments)
				var imgs []string
				if !handled {
					o, imgs, err = agent.ExecCtx(tctx, "", b.dirOf(st), c.Function.Name, c.Function.Arguments)
				}
				if err != nil {
					o = agent.ErrorAmbSortida(err, o)
				}
				return agent.Execucio{Call: c, Sortida: o, Imatges: imgs}
			})
			// Torn aturat (/stop) mentre corrien les eines: els resultats
			// serien «context canceled» i quedarien desats a la conversa.
			if tctx.Err() == nil {
				pinta(torn.RepExecucions(outs))
			}

		case agent.OrdreAprova:
			c := p.Call
			ok := b.askApproval(tctx, chatID, c.Function.Name, c.Function.Arguments, agent.Sig(c.Function.Name, c.Function.Arguments))
			pinta(torn.RepAprovacio(ok, "TOOL DENIED by the user."))

		case agent.OrdrePregunta:
			// Sense selector al xat: el model la formula com a text.
			pinta(torn.RepPregunta(agent.PreguntaSenseUI))

		case agent.OrdreAmplia:
			pinta(cond.Amplia(tctx, p))

		case agent.OrdreSintesi:
			pinta(cond.Sintesi(tctx, p, nil))

		case agent.OrdreCheckpoint:
			// Les comprovacions i la revisió del config, com a les altres
			// superfícies (abans el bot marcava el checkpoint sense passar-lo).
			_, _, evs := cond.Checkpoint(tctx)
			pinta(evs)

		case agent.OrdreError:
			if reportedError != p.Text {
				b.logf("turn error chat=%d: %s", chatID, p.Text)
				b.send(ctx, chatID, "⚠️ "+esc(truncate(p.Text, 1200)))
			}
			turnErr = fmt.Errorf("agent: %s", p.Text)
			break bucle

		default: // OrdreAcaba, OrdreRes
			break bucle
		}
	}
	steps := torn.Passos()

	b.finishAnswer(ctx, chatID, answerID, &answer)
	// Resposta llarga: el missatge queda retallat i la versió sencera va en fitxer.
	if len([]rune(answer.String())) > 3900 && strings.TrimSpace(answer.String()) != "" {
		if err := b.api.SendDocument(ctx, chatID, "resposta.md", []byte(answer.String()),
			"📄 "+b.tr("Resposta sencera (", "Full response (")+itoa(len([]rune(answer.String())))+" "+b.tr("caràcters", "characters")+")"); err != nil {
			b.logf("sendDocument (resposta): %v", err)
		}
	}

	st.mu.Lock()
	st.convo = convoAfterTurn(torn.Hist, lastReply)
	tools.Active.MarkConvo(len(st.convo))
	name := st.name
	st.mu.Unlock()
	b.saveSession(st)

	// Mode objectiu: la tasca del bloc es desa al backlog i el número queda
	// sota la resposta (el model la pot revisar amb id:).
	if mode == agent.ModeGoal {
		if it, created, err := goal.Record(goal.TurnReply(torn.Hist, lastReply), b.dirOf(st)); err == nil {
			st.mu.Lock()
			goal.AnnotateLast(st.convo, goal.Note(it, created))
			st.mu.Unlock()
			b.saveSession(st)
			b.sendKB(ctx, chatID, fmt.Sprintf("◆ "+b.tr("Desada al backlog com a <code>#%d</code> (%s)", "Saved to the backlog as <code>#%d</code> (%s)"), it.ID, esc(it.Status)),
				Keyboard{{{Text: "▶ " + b.tr("Treballa-hi", "Work on it"), Data: "goal:run:" + strconv.Itoa(it.ID)}, {Text: "🗂 Backlog", Data: "goal:list"}}})
		}
	}
	if toolCount > 0 || answer.Len() > 0 {
		suma := fmt.Sprintf("— %s · "+b.tr("sessió", "session")+" <code>%s</code> · <code>%s</code> · %d "+b.tr("pas(sos)", "step(s)")+" · %d "+b.tr("eina(es)", "tool(s)"),
			esc(b.modeBadge(mode)), esc(name), esc(shortModel(b.currentRef(chatID, role))), steps, toolCount)
		if failCount > 0 {
			suma += fmt.Sprintf(" · ✗ %d", failCount)
		}
		if toolCount > 0 {
			suma += " · /eines"
		}
		b.send(ctx, chatID, suma)
	}
	if ctx.Err() != nil {
		return runs.ErrCancelled
	}
	return turnErr
}

// startTurnHeartbeat owns its context and joins its goroutine on shutdown.
// The step snapshot is atomic: reading Torn from the timer would race with it.
func (b *Bot) startTurnHeartbeat(ctx context.Context, chatID int64, steps *atomic.Int64) func() {
	period := b.heartbeatInterval
	if period <= 0 {
		period = 90 * time.Second
	}
	hctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	start := time.Now()
	go func() {
		defer close(done)
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		for {
			select {
			case <-hctx.Done():
				return
			case <-ticker.C:
				sendCtx, stop := context.WithTimeout(hctx, 10*time.Second)
				b.send(sendCtx, chatID, fmt.Sprintf("⏱️ "+b.tr("encara treballant: %d passos · %s · /stop per aturar", "still working: %d steps · %s · /stop to cancel"), steps.Load(), time.Since(start).Round(time.Second)))
				stop()
			}
		}
	}()
	return func() { cancel(); <-done }
}

// convoAfterTurn keeps the engine's compacted history and tool evidence.
// A sanitized final answer replaces its existing message, never duplicates it.
func convoAfterTurn(hist []llm.Message, final string) []llm.Message {
	out := append([]llm.Message(nil), hist...)
	if strings.TrimSpace(final) == "" {
		return llm.SanitizeHist(out)
	}
	if n := len(out); n > 0 && out[n-1].Role == "assistant" && len(out[n-1].ToolCalls) == 0 {
		out[n-1].Content = final
	} else {
		out = append(out, llm.Message{Role: "assistant", Content: final})
	}
	return llm.SanitizeHist(out)
}

// saveSession desa la conversa al magatzem compartit amb el TUI.
func (b *Bot) saveSession(st *chatState) {
	st.mu.Lock()
	name, role, convo := st.name, st.role, st.convo
	st.mu.Unlock()
	if strings.TrimSpace(name) == "" {
		return
	}
	if _, err := session.Save(b.sessionsDir, name, role, convo); err != nil {
		b.logf("saveSession: %v", err)
	}
}

// modeBadge retorna l'etiqueta del mode.
func (b *Bot) modeBadge(mode string) string {
	switch mode {
	case agent.ModeGoal:
		return "◆ " + b.tr("objectiu", "goal")
	case agent.ModeInspect:
		return "◇ " + b.tr("pregunta · eines", "ask · tools")
	case agent.ModeChat:
		return "◇ " + b.tr("pregunta", "ask")
	case agent.ModeAutonomous:
		return "◆ " + b.tr("autònom", "autonomous")
	case agent.ModeDebug:
		return "◆ " + b.tr("depuració", "debug")
	default:
		return "◆ " + b.tr("actua", "act")
	}
}

// truncConvoTG retalla l'historial a n (E2b; -1 = sense info).
func truncConvoTG(convo []llm.Message, n int) []llm.Message {
	if n < 0 || n > len(convo) {
		return convo
	}
	return convo[:n]
}

// revisorBot és el revisor automàtic del bot (nil si el config no el demana).
func revisorBot(client *llm.Client, cfg *config.Config) agent.ReviewFunc {
	if cfg == nil || !cfg.Permissions.AutoReview() {
		return nil
	}
	return agent.NewReviewer(client, cfg, nil)
}
