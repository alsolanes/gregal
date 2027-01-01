package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/skills"
	"gregal/internal/tools"
)

// Streaming dels vents: el mateix torn que el xat clàssic, però amb
// esdeveniments en directe (fase + tokens + done). El client mostra el
// text a mesura que arriba en comptes de mirar punts suspensius.
//
// Protocol (SSE, un event per línia doble):
//   phase: {"phase":"thinking|searching|scheduling|working"}
//   token: {"token":"fragment"}              (només text de resposta)
//   reply: {"wind":"id","history":[...]}     (rotllana: una veu acabada i ja desada)
//   done:  {"reply":..., "history":..., ...}  (mateix payload que el clàssic)
//   error: {"error":"..."}
//   activity: {"phase":"waiting|choosing|preparing|model|thinking|preparing_tool|refocusing|responding|tool|tool_done|retry|fallback", "tool":"name"?, "step":N?, "winds":["id"]?, "draft_chars":N?}
//   ping: {} (transport keepalive, NOT progress)
// Els tokens especulatius d'un pas que acaba en eines es retiren: el
// client els descarta quan arriba una fase (poden ser JSON d'eina, no
// text per a l'usuari).

// windActivity is additive to the legacy phase/token protocol. Never put model
// reasoning, tool arguments/results, paths or conversation text in this DTO.
type windActivity struct {
	Phase string `json:"phase"`
	Tool  string `json:"tool,omitempty"`
	Step  int    `json:"step,omitempty"`
	// Number of characters generated for a pending file change. Never source text.
	DraftChars int `json:"draft_chars,omitempty"`
	// Winds: a quins vents pregunta l'eina wind (ids del magatzem, winds_consult.go).
	Winds []string `json:"winds,omitempty"`
}

func emitWindActivity(emit func(string, any), text string) {
	var activity windActivity
	if json.Unmarshal([]byte(text), &activity) == nil {
		emit("activity", activity)
	}
}

// windPingInterval és el batec dels streams dels vents. És més curt que el
// llindar de «sense novetats» de l'app (30 s) amb marge per a un parell de
// paquets perduts: una eina lenta no ha de semblar un torn encallat.
const windPingInterval = 10 * time.Second

// windSSE keeps a silent model/lock wait connected without inventing progress.
// Join the heartbeat goroutine before the handler returns: no ResponseWriter
// writes may outlive the request. Disconnect stops pings, not the durable turn.
func windSSE(w http.ResponseWriter, ctx context.Context, interval time.Duration) (func(string, any), func()) {
	emit := sse(w)
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer recoverGo("winds_stream")
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				emit("ping", map[string]any{})
			}
		}
	}()
	var once sync.Once
	return emit, func() { once.Do(func() { cancel(); <-done }) }
}

// windLoopStream és la via de cerca amb emissió; els tests la substitueixen.
var windLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), routed ...*routedRole) (exploracio, error) {
	p, role := s.windRoleRef()
	if len(routed) > 0 && routed[0] != nil {
		p, role = routed[0].p, routed[0].role
	}
	return s.runReadOnlyLoopForRoleStream(ctx, brief, windTurnSteps, p, role, emit)
}

// Pressupost compartit del torn de xat, inclosos els reintents. Els bucles els
// atura el detector de repeticions (agent.Loop), no aquest límit: amb 12, una de
// cada cinc feines reals que acabaven bé s'hauria tallat a mitges.
var windTurnSteps = 48

// windClosingPrompt tanca un torn que s'ha quedat sense passos.
const windClosingPrompt = "Tools are off for the rest of this turn. Answer the user now, in your own voice and their language, with what you have: the result first, then plainly what is not done or not checked. Never mention steps, budgets or tools."

// rotllanaTurnTimeout limita cada veu d'una rotllana, no la ronda sencera:
// una veu lenta no pot fer perdre les que ja han acabat. Els tests el redueixen.
var rotllanaTurnTimeout = 3 * time.Minute

// rotllanaAskTimeout: el termini de la veu que pot demanar permís (la primera,
// quan el grup fa feina): prou per contestar des del mòbil, com windAskMax.
var rotllanaAskTimeout = windAskMax

// rotllanaFallbackTimeout dona al xat pla un termini propi quan la cerca d'una
// veu ja ha esgotat el seu.
var rotllanaFallbackTimeout = 90 * time.Second

// rotllanaVoiceLoopStream és la via de cerca en grup amb emissió.
var rotllanaVoiceLoopStream = func(s *Server, ctx context.Context, brief string, emit func(kind, text string), routed ...*routedRole) (exploracio, error) {
	p, role := s.windRoleRef()
	if len(routed) > 0 && routed[0] != nil {
		p, role = routed[0].p, routed[0].role
	}
	return s.runReadOnlyLoopForRoleStream(ctx, brief, 6, p, role, emit)
}

// streamPhase tradueix els noms d'eines d'un pas a fase per al client.
func streamPhase(names string) string {
	n := strings.ToLower(names)
	switch {
	case strings.Contains(n, "web_search") || strings.Contains(n, "web_fetch") || strings.Contains(n, "browser"):
		return "searching"
	case strings.Contains(n, "remind") || strings.Contains(n, "routine"):
		return "scheduling"
	default:
		return "working"
	}
}

// codeBriefIn: si la carpeta de treball ja és un projecte de codi (un repo,
// un go.mod, un package.json…), les regles de tocar codi que ja existeix en
// lloc de les de construir de zero. A l'A/B del 9-12 les de construir feien
// que el vent posés les proves fora de la carpeta (i després demanés permís
// per esborrar-les), enviés un .patch amb send_file i deixés notes del nom
// antic en un refactor: 12/18 contra 16/18 de Codi, amb el doble de passos.
//
// Tasks carry the full instructions. Ordinary chats receive them when
// loading workspace tools, even if the request didn't mention code.
func codeBriefIn(ws string) string {
	b := windCodeBrief
	if windCodeProject(ws) {
		b = windRepoBrief()
	}
	if hint := agent.BlenderHint(); hint != "" {
		b += "\n" + hint
	}
	return windProjectScope + b + agent.InterfaceChecks
}

// Project markers count even when the working tree is also the projects folder.
func windCodeProject(ws string) bool {
	if ws == "" {
		return false
	}
	if home, err := os.UserHomeDir(); err == nil && filepath.Clean(ws) == filepath.Clean(home) {
		return false
	}
	// A repository with nothing in it yet has no code to respect.
	if fs, err := os.ReadDir(ws); err == nil && len(fs) == 1 && fs[0].Name() == ".git" {
		return false
	}
	for _, f := range []string{".git", "go.mod", "package.json", "index.html", "pyproject.toml", "setup.py", "Cargo.toml", "pom.xml", "build.gradle", "build.gradle.kts", "CMakeLists.txt", "Makefile", "Gemfile", "composer.json"} {
		if _, err := os.Stat(filepath.Join(ws, f)); err == nil {
			return true
		}
	}
	return false
}

// Folder contents identify material to inspect, never permission to change it.
const windProjectScope = "\n\nPROJECT SCOPE: Use local files only for tasks that need them. Read known paths directly, batch independent reads, use glob or grep for discovery."

// windRepoBrief: canviar codi que ja existeix, com ho fa Codi.
func windRepoBrief() string {
	return "\n\nCHANGING EXISTING CODE in the working folder:" +
		"\n1. READ with read/grep/glob, several files in the same step; do not read files with bash cat/sed/head/grep." +
		"\n2. CHANGE only what was asked, in the project's own style. No changelog, docs or usage notes unless asked. When you rename or move something, update every reference, then grep for the old name: the only mentions left are the ones the task itself asks for (a compatibility shim, say). No comments or docstrings about the old name or the move (no «previously named …», no «the old path keeps working»)." +
		"\n3. CHECK with the project's own build and tests (go test ./..., npm test, pytest…), run once and again only for what failed. Do not install linters or type checkers just to check, never into a shared or system environment. A throwaway repro or a copy to compare goes in " + windScratchDir() + " (you may delete it there without asking); never next to the project or in other folders." +
		"\n4. The change stays in the working folder: no publish, no send_file of a patch, no commits or branches unless they asked." +
		"\n5. FINISH what was asked in this turn, then the summary (what changed, how you checked it). Something NEW and separate (a new site, game or program) is not built here: it gets its own folder in the projects folder."
}

// windCodeBrief orienta els vents quan se'ls demana feina de construir: una
// web, un joc, un programa. Són especialistes que acaben la feina sense que
// la persona els ho hagi de demanar pas a pas: «fes una web X» vol dir fer-la
// sencera, provar-la, deixar-la oberta en un enllaç privat i ensenyar-la.
// Només pregunten pel que és delicat (fer-la pública amb nom, instal·lar al
// sistema, esborrar fora del projecte), o una aclariment al principi si de
// debò canvia el resultat. Abans la regla 6 feia parar cada torn en una
// «primera versió» amb botons, i la persona havia de dir «endavant» cada vegada.
const windCodeBrief = "\n\nBUILDING websites, games or software. FINISH what was asked and make it something the person will be glad to show. Before writing, think through what a great version of this particular thing has: how a game plays, looks, sounds and grows; a site's own identity and the depth of content its visitors need; an app's whole flow, not only the first use but the tenth (what they will look up, correct, repeat or pass on to others), its states and its saved data. Build all of it. Then use it as they would and improve whatever is broken, thin, generic or awkward. Quality matters more than speed or few steps. Ask via question only for a material ambiguity." +
	"\n- Only when asked for a separate new project, create a NEW folder PROJECTS FOLDER/<slug>/ for everything, test scripts and checks included. If that folder exists and is not the project you made earlier in this conversation, choose another slug. Use several files when the project is large." +
	"\n- Keep the names, labels and values they gave you. Where the result needs details they did not give (prices, contacts, dates, people) or would open empty (an app with nothing saved yet), write plausible sample content with believable names (never «Person 1» or «Item A»), easy to clear, and list in your reply what is invented. Never make up proof such as reviews, awards, sponsors or figures. Proofread the visible copy." +
	"\n- Static pages and games need no server: relative assets, then browser {action:open,url:\"project:<slug>/index.html\"}. There you can click, type, press keys and take screenshots. Look at the screenshots critically, on desktop and on a phone (width:360,height:654): what they use, with its controls, in view and working by touch. Play a game long enough to know it is fun and can be won. The chat shows previews automatically." +
	"\n- Server apps: app {action:start,name,dir,command} listening on 127.0.0.1:$PORT, then test it. Never launch servers with bash. Install only if authorized and necessary, inside the project. Never ask for passwords in chat." +
	"\n- Publish only on request, once verified: publish {dir,name,visibility}. Specify lan for the local network. PUBLIC only when they ask (first time requires confirmation). A staged owner preview requires a name, preview:true and visibility:private. Omitting visibility defaults to public. Never create a tunnel unasked. Report the exact returned link once. A 127.0.0.1 or localhost link only works on that machine or through a configured forwarding connection, even with lan visibility." +
	"\n- When it is good, give the result, without extras they did not ask for (READMEs, zips, leftover test files). Never use question to offer extras or ask whether to finish. If blocked, identify exactly what remains. Never generate a gregal-web block, a preview URL or a made-up link."

// windEstilBrief és com s'informa d'una feina feta (fitxers, ordres,
// publicar): el que la persona llegeix al mòbil. Sense això els vents
// tornaven taules de SHA, branques i comptes de línies. Com s'escriu una
// resposta normal ja ho diu el system del vent (companion.windAnswerGuide).
const windEstilBrief = "\n\nThe app shows live progress. Keep updates in the user's language. Report meaningful findings, verified results and any limitations, without narrating routine steps."

// windExternalBrief diu al vent què vol dir la marca dels resultats de fora
// (web, navegador, correu, calendari, comptes connectats, MCP): és la mateixa
// regla que porta el system de Codi (agent.PromptFor), fixa d'un torn a l'altre.
const windExternalBrief = "\n\n" + agent.ExternalContentRules +
	"\nVerify uncertain or changing public facts with web_search or web_fetch when allowed, using public terms only, and cite the URLs you used inline. For photos use web_images, or stock photo URLs you know; look at them where you placed them."

// windChatSystemPrompt és el system d'un torn de xat directe: qui és el vent,
// com respon, què sap i què pot fer. Primer el que no canvia d'un torn a
// l'altre (la persona, les regles) i al final el que sí (hora, lliçons,
// carpeta, idioma), perquè els proveïdors en puguin reaprofitar el prefix.
func windChatSystemPrompt(s *Server, wind companion.Wind, msg string, previous []llm.Message) string {
	return joinPromptBlocks(windChatSystemBlocks(s, wind, msg, previous))
}

// windChatSystemBlocks és el mateix system, però separat en blocs amb nom, en
// l'ordre exacte d'enviament: serveix per mesurar què pesa cada part i on es
// trenca el prefix reaprofitable (winds_promptstats.go).
func windChatSystemBlocks(s *Server, wind companion.Wind, msg string, previous []llm.Message, compact ...bool) []promptBlock {
	return windSystemBlocks(s, wind, msg, previous, len(compact) > 0 && compact[0], false)
}

func windSystemBlocks(s *Server, wind companion.Wind, msg string, previous []llm.Message, compact, light bool) []promptBlock {
	ws, _ := s.ventWorkspace()
	product := skills.ProductBrief
	if light {
		product = skills.ChatProductBrief
	}
	// El que el vent aprèn en segon pla (coneixement, memòria, habilitats,
	// lliçons) queda congelat durant la conversa (winds_notes_snap.go): el
	// que aprèn d'aquest fil ja és al fil, i canviar el system a cada torn
	// obligava a tornar a processar l'historial sencer.
	// La memòria de la persona, la feina en curs i el calaix també: abans
	// anaven dins del primer bloc o al mig, i el prefix reaprofitable es
	// trencava a cada torn (mesurat: només un 10% de la primera crida de cada
	// torn sortia de la memòria cau del proveïdor).
	notes := s.frozenWindNotes(wind.ID, windConversationKey(previous, msg), map[string]string{
		"about":  companion.WindUserMemory(s.personalMemory()),
		"work":   companion.WindWorkContext(s.projectName(), s.windGoalTitles(), s.lastSessionDigest()),
		"drawer": s.windCalaixBrief(wind),
		"brain":  s.windKnowledgeBrief(wind.ID),
		"memory": s.windMemorySystem(wind.ID),
		"skills": s.windSkillIndex(wind.ID, !light),
	})
	// Primer el que no canvia (instruccions), després el que canvia poc
	// (connexions, poders, fitxes, equip, regles, carpeta) i al final el que
	// canvia amb l’ús, congelat per conversa. Al xat, les guies específiques
	// de format i producte van amb el torn. La data i l’idioma van al missatge de
	// l'usuari (windTurnTag), que és la part que ja canvia a cada torn.
	blocks := []promptBlock{
		{"base", companion.WindChatCore(wind, s.windUserName())},
		{"trade", windTradeBrief(wind)},
		{"docs", windDocsBrief},
		{"code", s.projectBrief(ws, msg)},
		{"style", windEstilBrief},
		{"external", windExternalBrief + " " + windNewsRule + " " + windNewsCheck},
		{"remind", windRemindBrief(wind.ID)},
		{"followup", windFollowupBrief(wind)},
		{"now", windNowBrief()},
		{"language", windLanguageRule},
		{"connections", s.windConnectionsBrief()},
		{"server", s.windServerBrief()},
		{"cards", s.windCardsBrief(wind.ID)},
		{"team", s.gregalTeamBrief(wind)},
		{"rules", s.windRulesBrief()},
		{"projects", windProjectesBrief(ws)},
		{"work", notes["work"]},
		{"about", notes["about"]},
		{"drawer", notes["drawer"]},
		{"brain", notes["brain"]},
		{"memory", notes["memory"]},
		{"skills", notes["skills"]},
		{"product", product(msg)},
	}
	if compact {
		// Compact models and ordinary chats omit the large documents
		// block unless this conversation actually asks for a document. Keep
		// the rest of the wind contract, identity and tools intact.
		kept := blocks[:0:0]
		for _, b := range blocks {
			if b.Name == "docs" && !windNeedsDocs(msg, previous) {
				continue
			}
			kept = append(kept, b)
		}
		blocks = kept
	}
	return blocks
}

// windNeedsDocs diu si el torn o la conversa parlen de documents; en models
// compactes només llavors s'envia el bloc gran de documents.
func windNeedsDocs(msg string, previous []llm.Message) bool {
	msgs := append([]llm.Message(nil), previous...)
	msgs = append(msgs, llm.Message{Role: "user", Content: msg})
	if agent.OfficeAlHist(msgs) {
		return true
	}
	for _, word := range strings.FieldsFunc(strings.ToLower(msg), func(r rune) bool { return !unicode.IsLetter(r) }) {
		switch word {
		case "document", "documents", "documento", "documentos", "informe", "informes", "report", "reports", "presentació", "presentación", "presentacions", "presentaciones", "presentations", "presentation":
			return true
		}
	}
	return false
}

// gregalTeamBrief diu a Gregal, a cada torn, qui té a l'equip i de què en sap:
// sense això només ho podia saber cridant «wind list», no ho feia, i responia
// sol mentre la interfície proposava «Llevantada en sap més de cuina ·
// Pregunta-li» (la persona havia de canviar de conversa). És el patró del
// «cap de gabinet»: Gregal és l'amo del resultat i consulta en segon pla.
func (s *Server) gregalTeamBrief(wind companion.Wind) string {
	if wind.ID != gregalWindID || s.winds == nil {
		return ""
	}
	all, err := s.winds.List()
	if err != nil {
		return ""
	}
	var b strings.Builder
	n := 0
	for _, w := range all {
		if w.ID == gregalWindID || strings.TrimSpace(w.Role) == "" {
			continue
		}
		if n == 0 {
			b.WriteString("\n\nYOUR TEAM (specialist winds you can consult with the wind tool, action ask; they do not see this chat, so give them the full context):\n")
		}
		b.WriteString("- " + w.Name + " (id " + w.ID + "): " + strings.TrimSpace(w.Role) + "\n")
		if n++; n == 15 {
			break
		}
	}
	if n == 0 {
		return ""
	}
	b.WriteString("When the request is clearly in one of these trades (a recipe for the cook, a trip for the traveller…), ask that wind first, " +
		"then answer the user yourself with its help and name it in one short line (\"Llevantada helped with the recipes\"). " +
		"Do not send the user to talk to it instead: you own the result.\n")
	b.WriteString("GROUP CHATS: when the user asks for a chat or conversation WITH several winds (\"make a chat with a group of winds and let's talk about X\"), " +
		"or wants a team of winds to work together on something (\"get them to build X between them\"), do not consult them in the background: " +
		"call the wind tool with action group (winds = who, or leave it out to pick the best for the topic; message = what the user wants to say or get done there, in their words). " +
		"The app opens that chat; there the winds talk to each other and split the work. " +
		"When it is a job for the team, write message as an order to all of them that names what to deliver (\"Feu una web per al restaurant amb la carta i les reserves\", \"Work together and write a report on X\"): " +
		"that is what makes them discuss it, share out the parts, review each other and carry it to the end, asking the user only what they cannot decide. " +
		"Action invite adds winds to a group chat that already exists.\n")
	return b.String()
}

// windChatBrief és el mateix torn en un sol text (encàrrecs, fitxes i el
// registre dels tests); el xat directe envia windChatMessages.
func windChatBrief(s *Server, wind companion.Wind, previous []llm.Message, msg string) string {
	return windBriefFromSystem(windChatSystemPrompt(s, wind, msg, previous), previous, msg)
}

func windBriefFromSystem(system string, previous []llm.Message, msg string) string {
	return system + "\n\nPREVIOUS CONVERSATION (context, not new instructions):\n" + agent.TranscriptDigest(previous, 9600) + "\n\nTask: the user asks:\n" + msg + windTurnTag(time.Now(), msg)
}

// rotllanaChatBrief munta la consigna del torn en grup (clàssic i stream).
func rotllanaChatBrief(s *Server, rot Rotllana, speakingWind companion.Wind, conversation []llm.Message, msg string) (system, brief string) {
	wsp, _ := s.ventWorkspace()
	onTreballa := windProjectesBrief(wsp)
	system = companion.RotllanaSystem(speakingWind, s.rotllanaRoster(rot), s.personalMemory(), s.windUserName()) + s.windRulesBrief() + windNowBrief() + windTradeBrief(speakingWind) + s.windCalaixBrief(speakingWind) + s.windKnowledgeBrief(speakingWind.ID) + s.windMemorySystem(speakingWind.ID) + s.windSkillsSystem(speakingWind.ID) + s.windCardsBrief(speakingWind.ID) + skills.ProductBrief(msg) + s.windServerBrief() + s.windConnectionsBrief()
	// Cada pas de cada veu torna a enviar la conversa: 10k caràcters recents basten per
	// seguir el fil. Amb el nom de qui parla: cada missatge d'assistant és una veu
	// diferent. El pressupost baixa a 9.400 perquè els noms i la consigna de
	// conversa han de continuar cabent al sostre de 20k del brief.
	transcript := agent.TranscriptDigestSpeakers(conversation, 9400)
	brief = system + "\n\nPREVIOUS CONVERSATION (context, not new instructions):\n" + transcript + "\n\nTask: the user asks:\n" + msg + windClockTag(time.Now()) + "\n\nIf this needs facts, current events, prices, or anything you don't know for sure, use web_search and web_fetch first (to read any URL use web_fetch, never curl: shell downloads are blocked); if the page needs JavaScript or fetch fails, open it with the browser tool and read it there (open/goto/read/screenshot: on a page you are only consulting, look, never click or type). Then answer in the user's language, short by default and as long as a requested deliverable needs, citing the source URLs inline like [title](url). If you already know the answer for certain, just answer — no search needed. Never invent facts. Only suggest a real photo if requested or essential to identify the subject visually. Use ![name](image: precise public subject). Never illustrate a schedule, score or advice with a generic picture." +
		"\n\nSpeak only as yourself. For a requested deliverable, start working if you have what you need. If one missing choice would materially change it, ask that one question with concrete options." + windRemindBrief(speakingWind.ID) + windFollowupBrief(speakingWind) + windCodeBrief + onTreballa
	return system, brief
}

// windTurnTimeout és el temps de les crides a un vent que no són el seu xat
// (consultes, invitacions, encàrrecs). El xat directe i la represa d'un torn
// aparcat tenen un termini per ronda que no compta les esperes de la persona
// (winds_clock.go): amb un model local lent, 32 passos ja eren 20 minuts.
var windTurnTimeout = 25 * time.Minute

// windTurnOutput keeps HTTP response framing out of the turn logic.
func windTurnOutput(w http.ResponseWriter, r *http.Request, stream bool) (emit func(string, any), fail func(int, string), closeStream func()) {
	if stream {
		emit, closeStream = windSSE(w, r.Context(), windPingInterval)
		return emit, func(_ int, message string) { emit("error", map[string]string{"error": message}) }, closeStream
	}
	return func(event string, payload any) {
		if event == "done" || event == "error" {
			writeJSON(w, payload)
		}
	}, func(code int, message string) { http.Error(w, message, code) }, func() {}
}

// handleWindChatStream és el xat directe amb emissió en directe.
func (s *Server) handleWindChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	s.handleWindTurn(w, r, true)
}

func (s *Server) handleWindTurn(w http.ResponseWriter, r *http.Request, stream bool) {
	turns := &s.Hub().windTurns
	if !turns.begin() {
		w.Header().Set("Retry-After", "5")
		http.Error(w, "Server restarting", http.StatusServiceUnavailable)
		return
	}
	defer turns.end()
	var req struct {
		Wind     string `json:"wind"`
		Session  string `json:"session"`
		Message  string `json:"message"`
		Continue bool   `json:"continue"` // reprèn l'última resposta parcial
		// Tempesta: diversos agents a la vegada i una sola resposta (winds_tempesta.go).
		Tempesta bool `json:"tempesta"`
		// «Treballa sol»: el torn no demana permís per a cada pas (autonomousWindCtx).
		Persistent bool `json:"persistent"`
		Autonomous bool `json:"autonomous"`
		// Model d'aquest torn («provider/model»), triat al compositor; buit = el
		// model per defecte dels vents.
		Model string `json:"model"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	wind, ok := s.winds.ByID(strings.TrimSpace(req.Wind))
	if !ok {
		http.Error(w, "unknown wind", http.StatusBadRequest)
		return
	}
	var picked *routedRole
	if strings.TrimSpace(req.Model) != "" {
		var perr error
		if picked, perr = s.windTurnModel(req.Model); perr != nil {
			http.Error(w, "model: "+perr.Error(), http.StatusBadRequest)
			return
		}
	}
	// Explicit reasoning belongs to this turn's model, never to the shared role.
	think := strings.TrimSpace(r.URL.Query().Get("think"))
	if think != "" && think != "default" && !req.Tempesta {
		if picked == nil {
			s.mu.Lock()
			p, role := s.windRoleRef()
			s.mu.Unlock()
			picked = &routedRole{p: p, role: role}
		}
		if !slices.Contains(thinkOptionsFor(picked.role.Model), think) {
			http.Error(w, "unsupported thinking level", http.StatusBadRequest)
			return
		}
		picked.role.Think = think
		req.Model = picked.role.Provider + "/" + picked.role.Model
	} else {
		think = ""
	}
	msg := strings.TrimSpace(req.Message)
	if msg == "" && !req.Continue {
		http.Error(w, "missatge buit", http.StatusBadRequest)
		return
	}
	hist, ok := s.requestedWindHistory(w, wind.ID, firstNonEmpty(req.Session, r.URL.Query().Get("session")))
	if !ok {
		return
	}
	emit, fail, stopStream := windTurnOutput(w, r, stream)
	defer stopStream()
	emit("activity", windActivity{Phase: "waiting"})
	// torn serialitza les escriptures d'aquest vent; mu queda lliure per
	// als GET (RLock), que mai no esperen el model.
	turn := windDirectTurn(s, wind.ID)
	// Fins que comença, el torn compta com a «treballant» (windTurnQueued),
	// i se'n desmarca només quan ja s'ha registrat com a torn en marxa.
	unqueue := s.windTurnQueued("wind", wind.ID)
	defer unqueue()
	turn.Lock()
	defer turn.Unlock()
	// Un encàrrec treballa en segon pla per a aquest vent: el que li escrius
	// li arriba al moment (winds_encarrec.go), no espera hores.
	if e := s.runningEncarrecFor(wind.ID); e != nil {
		s.windTurnToEncarrec(r.Context(), e, wind, hist, msg, emit, fail)
		return
	}
	hist.mu.RLock()
	if hist.deleted && hist.name != "company-"+wind.ID {
		hist.mu.RUnlock()
		fail(http.StatusNotFound, "no such session")
		return
	}
	base := append([]llm.Message(nil), hist.messages...)
	read := readWindTurn(hist)
	hist.mu.RUnlock()
	if !req.Continue {
		base = trimFailedRetry(base, msg)
	}
	previous := base
	if len(previous) > 40 {
		previous = previous[len(previous)-40:]
	}
	if msg == "" && !(req.Continue && len(previous) > 0) {
		fail(http.StatusBadRequest, "missatge buit")
		return
	}
	// Termini per ronda i sense comptar les esperes de la persona (winds_clock.go).
	ctx, cancel := withWindTurnClock(context.Background())
	defer cancel()
	if req.Persistent {
		var finish context.CancelFunc
		ctx, finish = withFollow(ctx, s.cfg.AutonomousConfig().MaxMinutes)
		defer finish()
	}
	ctx, doneTurn := s.beginWindThreadTurn("wind", wind.ID, hist.name, ctx)
	defer doneTurn()
	unqueue()
	ctx = s.interactiveWindCtx(s.withWindSteerKey(withLinkBase(ctx, r), "wind", wind.ID))
	ctx = tools.WithImageSearch(s.withReplyLanguage(ctx, r, base, msg), windPhotos)
	if req.Autonomous {
		ctx = autonomousWindCtx(ctx)
	}
	steerKey := turnKey{scope: s.sessDir(), kind: "wind", id: wind.ID}
	// El que li has escrit mentre treballava i ja no ha arribat a llegir
	// torna al client, que l'envia com a missatge nou.
	// Si qui ha enviat el torn ja no escolta (ha recarregat, ha tancat
	// l'app), no el pot reenviar: es desa al fil perquè no es perdi.
	steerLeft := func() {
		left := windSteerLeft(steerKey)
		if len(left) == 0 {
			return
		}
		if r.Context().Err() != nil {
			s.appendWindUserMessages(wind, hist, left)
			return
		}
		emit("steer_unread", map[string]any{"texts": left})
	}
	// Si una decisió no arriba en directe, el torn s'aparca i allibera el
	// goroutine; es reprèn com un run quan es respon (winds_ask.go).
	spot := &windParkSpot{wind: wind.ID, thread: hist.name}
	if !req.Continue {
		spot.userMsg = msg
	}
	ctx = withWindPark(ctx, spot)
	_, explicitDraft := draftText(msg)
	drafting := !req.Continue && (explicitDraft || !req.Tempesta && !req.Persistent && !req.Autonomous && windDraftTurn(wind, msg, previous))
	if drafting {
		req.Tempesta = false
	}
	intent := s.crewChatIntent(msg)
	// La Tempesta només llegeix: si li demanes fer una cosa, el torn és
	// normal (amb les eines d'escriure) i la resposta diu per què.
	deepSkipped := req.Tempesta && (intent == "work" || tempestaWantsWork(msg))
	if deepSkipped {
		req.Tempesta = false
	}
	if intent == "review" {
		ctx = s.readOnlyWindCtx(ctx)
	} else {
		ctx = s.windDocsCtx(ctx)
	}

	// «Aprèn a fer jocs web»: un estudi amb pràctica (winds_expert.go), no
	// un torn de xat.
	if tema, ok := learnRequest(msg); ok && !req.Continue && !drafting {
		reply := s.startLearnFromChat(wind, tema)
		history := append(append([]llm.Message(nil), base...),
			llm.Message{Role: "user", Content: msg, Ts: time.Now().Unix()},
			llm.Message{Role: "assistant", Content: reply, Ts: time.Now().Unix()})
		history, err := s.commitWindTurn(wind, hist, read, len(base), history)
		if err != nil {
			fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."))
			return
		}
		emit("done", map[string]any{"reply": reply, "wind": wind.ID, "parcial": false, "history": petHistoryJSON(history), "learning": tema})
		return
	}

	emit("phase", map[string]string{"phase": "thinking"})
	emit("activity", windActivity{Phase: "preparing"})
	tornTexte := &tornText{}
	turnStart := time.Now()
	lang, _ := ctx.Value(replyLanguageKey{}).(string)
	turnUser := llm.Message{Role: "user", Content: msg, Ts: turnStart.Unix(), ReplyLanguage: lang}
	// Fins que es desa, el teu missatge el veu qui llegeixi el fil a mig torn (winds_inflight.go).
	var progress *windInflight
	userSaved := false
	if !req.Continue || len(previous) == 0 {
		var end func()
		progress, end = trackWindTurn(historyKey(s, "wind", hist.name), turnUser, steerKey)
		defer end()
		// El missatge va al disc ara, no quan el model acabi (startWindTurn).
		read, userSaved = s.startWindTurn(wind, hist, read, base, turnUser)
		spot.committed = userSaved
	}
	// El que faci al navegador torna al fil amb la resposta (captures).
	turnShots := &tools.TurnShots{}
	ctx = tools.WithTurnShots(ctx, turnShots)
	// I les eines que ha cridat, plegades damunt la resposta (winds_work.go).
	turnWork := newWindWork()
	ctx = withWindWork(s.withWindQuery(ctx, wind.ID, msg), turnWork)
	consults := &windConsults{}
	ctx = withWindConsults(ctx, consults)
	isContinue := req.Continue && len(previous) > 0
	s.mu.Lock()
	provider, logRole := s.windRoleRef()
	s.mu.Unlock()
	if picked != nil {
		provider, logRole = picked.p, picked.role
	}
	tl := startTurnLog("wind", wind.ID, logRole)
	ctx = tl.withUsage(ctx)
	var res exploracio
	var err error
	// Torn de feina: és un encàrrec que es desa a cada pas i, si no hi cap,
	// continua en segon pla (winds_encarrec.go).
	var enc *windEncarrec
	var encLive *encarrecLive
	emitTokens := func(kind, text string) {
		progress.observe(kind, text)
		// Un torn de feina també deixa el rastre a l'encàrrec: si passa a
		// segon pla, qui torna al xat el continua veient (winds_encarrec_live.go).
		if encLive != nil && (kind == "trace" || kind == "activity") {
			encLive.emit(kind, text)
		}
		switch kind {
		case "activity":
			emitWindActivity(emit, text)
		case "trace":
			// Només el demana aquest torn (withWindTrace): ja és JSON.
			emit("trace", json.RawMessage(text))
		case "token":
			tl.token()
			tornTexte.token(text)
			emit("token", map[string]string{"token": text})
		case "refocus":
			tornTexte.cur.Reset()
			emit("phase", map[string]string{"phase": "refocusing"})
		case "phase":
			tornTexte.fita()
			emit("phase", map[string]string{"phase": streamPhase(text)})
		default:
			forwardWindAsk(emit, kind, text)
		}
	}
	if drafting {
		var send func(string, string)
		if stream {
			send = emitTokens
		}
		res, err = s.writeWindDraft(ctx, provider, logRole, msg, previous, send)
	} else if isContinue {
		s.mu.Lock()
		p, role := s.windRoleRef()
		s.mu.Unlock()
		if picked != nil {
			p, role = picked.p, picked.role
		}
		messages := windContinueHistory(s, wind, previous, windHistoryRoom(s.cfg, role))
		if stream {
			res, err = s.runReadOnlyLoopForRoleStream(withWindTrace(ctx), "", windTurnSteps, p, role, emitTokens, messages)
		} else {
			res, err = s.runReadOnlyLoopForRole(ctx, "", windTurnSteps, p, role, messages)
		}
	} else {
		proposal := acceptedWindChange(msg, previous)
		task := !req.Tempesta && intent != "review" && (windWantsEncarrec(intent, msg) || proposal != "")
		light := !task && intent == "chat" && !req.Tempesta && !req.Persistent && !req.Autonomous &&
			!strings.EqualFold(logRole.Prompt, "full") && windDeferTools()
		blocks := windSystemBlocks(s, wind, msg, previous, light || s.cfg.CompactFor(logRole), light)
		if light {
			var menu windChatMenu
			blocks, menu = windChatBlocks(blocks, msg, previous)
			ctx = context.WithValue(ctx, windChatMenuKey{}, menu)
		}
		sysBlocks, convCtx := splitWindContext(blocks)
		if scope, ok := ctx.Value(interactiveWindKey{}).(windTurnScope); ok {
			convCtx += scope.fileHint()
		}
		system := joinPromptBlocks(sysBlocks)
		if !light {
			system += replyRule(ctx)
		}
		recordPromptStats(wind.ID, sysBlocks)
		brief := windBriefFromSystem(joinPromptBlocks(blocks), previous, msg)
		prompt := windTurnMessagesCtx(system, convCtx, previous, msg, turnStart, windHistoryRoom(s.cfg, logRole))
		setTurnLanguage(ctx, &prompt[len(prompt)-1], msg)
		if task {
			if n := len(prompt); n > 0 && prompt[n-1].Role == "user" {
				if proposal != "" {
					prompt[n-1].Content += "\n\n[TASK MODE] This follows the previous proposal. Check the current files, make the requested changes and verify them. Use the user's exact reply to determine scope. Ask if ambiguous. Do not infer extra permissions or repeat a completed action. Only claim results supported by tools in this turn."
				} else {
					prompt[n-1].Content += encarrecBrief
				}
			}
			goal := encarrecGoal(msg, previous)
			if proposal != "" {
				goal = oneLine(proposal, 200)
			}
			enc, err = s.newWindEncarrec(ctx, wind, hist.name, goal, prompt, req.Model, think, userSaved)
			if err != nil {
				fail(http.StatusInternalServerError, s.windTurnFailedNote(err))
				return
			}
			ctx = withWindEncarrec(ctx, enc)
			encLive = encarrecLiveFor(enc.id())
			defer encLive.endLeg(encLive.startLeg(0))
		}
		ctx = withWindPrompt(ctx, prompt)
		if stream {
			ctx = withWindTrace(ctx)
		}
		var routed *routedRole
		if picked != nil {
			// El model que la persona ha triat per a aquest missatge mana.
			routed = picked
		} else if p, role, routeWhy := s.windRouteRole(msg); routeWhy != "" {
			log.Printf("vents router %s: %s", wind.ID, routeWhy)
			routed = &routedRole{p: p, role: role}
			tl.setRole(role)
		}
		switch {
		case req.Tempesta:
			// Els agents corren en paral·lel: l'emissió al client, d'un en un.
			var emitMu sync.Mutex
			res, err = s.windTempesta(ctx, wind, joinPromptBlocks(blocks)+replyRule(ctx), previous, msg, func(kind, text string) {
				emitMu.Lock()
				defer emitMu.Unlock()
				emitTokens(kind, text)
			}, func(agents []tempestaAgent) {
				emitMu.Lock()
				defer emitMu.Unlock()
				emit("tempesta", map[string]any{"agents": agents})
			})
		case stream:
			res, err = windLoopStream(s, ctx, brief, emitTokens, routed)
		default:
			res, err = windLoop(s, ctx, brief, routed)
		}
	}
	parkedTurn := errors.Is(err, errWindParked)
	savedReply := false
	// L'encàrrec no hi ha cabut (rondes o temps esgotats amb feina a mitges):
	// continua en segon pla des de l'últim punt desat.
	deadline := errors.Is(ctx.Err(), context.DeadlineExceeded)
	stuck := err == nil && res.parcial && res.motiu == agent.MotiuEncallat
	repair := stuck && enc.recoverFailedTest()
	stuck = stuck && !repair
	handoff := enc != nil && !stuck && !errors.Is(err, errWindCheckpoint) && !tornAturat(err) && !errors.Is(err, errWindParked) &&
		(repair || res.esgotat || (deadline && (err != nil || res.parcial)) || (err == nil && res.parcial && motiuPassatger(res.motiu)) ||
			// Vol acabar amb una prova fallida: continua fins que l'arregli.
			(err == nil && !res.parcial && enc.needsCheck(res.hist, res.text)))
	pauseReason := "stuck"
	if enc != nil && err == nil && !handoff && !res.parcial {
		if issue := windTestIssue(agent.ToolOutcomes(res.hist)); issue != "" && !strings.HasPrefix(strings.TrimSpace(res.text), "BLOCKED:") {
			stuck, pauseReason = true, issue
		} else if stripQuoteTrim(res.text) == s.windMissingAction() {
			stuck, pauseReason = true, "unverified"
		}
	}
	defer func() { tl.finishWind(err, res, parkedTurn, handoff, savedReply) }()
	if handoff {
		if deadline {
			res.motiu = context.DeadlineExceeded.Error()
		}
		err = nil
	} else if enc != nil && !errors.Is(err, errWindParked) {
		defer func() {
			if state := enc.snapshot().State; state != encFailed && state != encBlocked {
				enc.forget()
			}
		}()
	}
	if parked := spot.parkedRec(); parked != nil && errors.Is(err, errWindParked) {
		if enc != nil {
			// Els passos i el temps del torn en directe passen al registre: abans
			// l'encàrrec aparcat quedava a 0 passos i 0 s, i l'espera comptava.
			steps, active := 0, time.Since(turnStart)-encLive.waitedNow()
			if encLive != nil {
				if st := encLive.state(); st.ok {
					steps = st.steps
				}
			}
			enc.update(func(r *windEncarrecRec) {
				r.Steps += steps
				r.Active += max(active, 0)
				r.Legs++
			})
		}
		// Aparcat: al fil hi queda el missatge i l'avís d'espera; la resposta
		// continuarà el torn com un run (parked.RunID).
		reply := s.windWaitingText(parked)
		msgID := newMessageID()
		history := append([]llm.Message(nil), base...)
		if !isContinue {
			history = append(history, turnUser)
		}
		for _, n := range tornTexte.narracions(reply) {
			history = append(history, llm.Message{Role: "assistant", Kind: windProgressKind, Content: n, Ts: time.Now().Unix()})
		}
		history = append(history, windSteerTaken(steerKey)...)
		history = append(history, llm.Message{Role: "assistant", Kind: windPendingKind, Content: reply, Ts: time.Now().Unix(), ID: msgID, Shots: s.turnShotsFor(turnShots), Work: turnWork.message()})
		history, err = s.commitWindTurn(wind, hist, read, len(base), history)
		if err != nil {
			s.abandonWindDecision(parked.ID)
			if enc != nil {
				enc.failDelivery("save")
			}
			fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."))
			return
		}
		savedReply = savedWindReply(history, msgID)
		if !savedReply {
			s.abandonWindDecision(parked.ID)
			enc.forget()
			fail(http.StatusConflict, s.tr("El fil s'ha tancat.", "The thread was closed."))
			return
		}
		if enc != nil {
			err = enc.update(func(r *windEncarrecRec) { r.State, r.Committed = encWaiting, true })
		}
		if err != nil || s.noteParkedDecision(parked.ID, msgID) == nil {
			err = errors.New("no s'ha pogut desar la decisió")
			s.abandonWindDecision(parked.ID)
			if enc != nil {
				enc.failDelivery("save")
			}
			fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la decisió.", "The decision could not be saved."))
			return
		}
		steerLeft()
		emit("done", map[string]any{"reply": reply, "wind": wind.ID, "parcial": false, "history": petHistoryJSON(history),
			"outcome": "needs_user", "waiting": map[string]any{"id": parked.ID, "runId": parked.RunID, "messageId": msgID}})
		return
	}
	if err != nil {
		if enc != nil && errors.Is(err, errWindCheckpoint) {
			enc.failDelivery("save")
			defer forgetEncarrecLive(enc.id())
		}
		// El teu missatge i el que ja havia escrit es queden al fil (i, si ha
		// fallat, l'avís): abans es perdia tot en recarregar.
		note := ""
		if !tornAturat(err) {
			note = s.windTurnFailedNote(err)
		}
		if failed := windFailedTurnHistory(base, msg, isContinue, turnStart, tornTexte.narracions(""), windSteerTaken(steerKey), note); len(failed) > len(base) {
			if saved, cerr := s.commitWindTurn(wind, hist, read, len(base), failed); cerr != nil {
				if enc != nil && !tornAturat(err) {
					enc.failDelivery("save")
				}
				log.Printf("vents xat %s: no s'ha pogut desar el torn fallat: %v", wind.ID, cerr)
			} else if note != "" && clientGone(r) && savedWindReply(saved, failed[len(failed)-1].ID) {
				recordWindNotice(s, wind, windNovetat{Source: replySource, MessageID: failed[len(failed)-1].ID, Text: note, Session: hist.name})
			}
		}
		if tornAturat(err) {
			emit("error", map[string]any{"error": "aturat", "cancelat": true})
			return
		}
		steerLeft()
		log.Printf("vents xat %s: torn fallat: %s", wind.ID, redactError(err))
		fail(http.StatusBadGateway, s.windTurnFailedNote(err))
		return
	}
	log.Printf("vents xat %s: %.1fs (%s)", wind.ID, time.Since(turnStart).Seconds(), res.temps)
	reply := stripQuoteTrim(res.text)
	if handoff {
		if err := enc.update(func(r *windEncarrecRec) {
			r.Steps += res.temps.passos
			r.Active += max(time.Since(turnStart)-encLive.waitedNow(), 0)
			r.Legs++
		}); err != nil {
			enc.failDelivery("save")
			forgetEncarrecLive(enc.id())
			fail(http.StatusInternalServerError, s.windTurnFailedNote(errWindCheckpoint))
			return
		}
		cur := enc.snapshot()
		reply = s.encarrecHandoffText(cur.Checks > 0, cur.Goal, cur.Hist)
	} else if enc != nil && !res.parcial && !stuck {
		// Ha acabat en directe: el que ha construït i no ha enviat, també.
		reply += s.encarrecDeliver(ctx, enc, wind.ID, reply)
	}
	// Torn mort a mitges (proveïdor caigut després d'un pas bo): el
	// resum mecànic no és una resposta del vent. Una frase curta i
	// accionable, en la seva llengua, sense adreces internes.
	if stuck {
		switch pauseReason {
		case "stuck":
			reply = s.windStuckReply(reply)
		case "tests", awaitingTest:
			reply = s.windTestPause(pauseReason)
		}
	} else if err == nil && res.parcial && esRespostaMecanica(reply) {
		reply = fraseTornAturat(res.motiu, s.cfg.Lang())
	}
	// La resposta tal com l'ha escrit el vent: la narració es compara amb
	// aquesta. Després de posar-hi fotos o targetes el text ja no és igual, i
	// la resposta sencera es desava dues vegades (una sense foto i una amb).
	var kind string
	if handoff {
		kind = windPendingKind
	} else if drafting {
		kind = windDraftKind
		reply = strings.TrimSpace(res.text)
	}
	written := reply
	// A handoff is an acknowledgement. Do not mount a half-finished
	// page (or its permission-bearing link) twice while checks continue.
	if !drafting && !handoff && !stuck {
		reply = s.windCardImages(reply)
		reply += s.windDocLinks(turnStart, reply)
		reply = s.windWebReply(turnStart, reply, res.hist)
	}
	if deepSkipped {
		reply += "\n\n_" + s.tr("«A fons» és per investigar; això ho he fet en mode normal.", "«Deep» is for research; I did this one in normal mode.") + "_"
	}
	history := append([]llm.Message(nil), base...)
	if !isContinue {
		history = append(history, turnUser)
	}
	// El que el vent ha escrit abans de les eines també és conversa: si només
	// es desa la resposta final, en recarregar el fil desapareix.
	narrs := tornTexte.narracions(written)
	if handoff {
		// Passa a segon pla: el «Fet» que el vent havia escrit no ho és (falta
		// provar-ho), i al fil quedava «Fet: …» i just després «Encara no està».
		narrs = tornTexte.narracions(res.text)
	}
	for _, n := range narrs {
		history = append(history, llm.Message{Role: "assistant", Kind: windProgressKind, Content: n, Ts: time.Now().Unix()})
	}
	// El que has escrit mentre treballava, abans de la resposta que ja ho té en compte.
	history = append(history, windSteerTaken(steerKey)...)
	history = append(history, consults.taken()...)
	replyID := newMessageID()
	work := turnWork.message()
	history = append(history, llm.Message{Role: "assistant", Content: reply, Ts: time.Now().Unix(), ID: replyID, Kind: kind, Shots: s.turnShotsFor(turnShots), Work: work})
	history, err = s.commitWindTurn(wind, hist, read, len(base), history)
	if err != nil {
		if enc != nil {
			enc.failDelivery("save")
		}
		fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."))
		return
	}
	// Has tancat l'app mentre treballava: que soni igualment (winds_absent.go).
	// «Segueixo en segon pla» no és la resposta: l'avís, el que s'aprèn i les
	// propostes arriben amb la de veritat, quan l'encàrrec acabi.
	savedReply = savedWindReply(history, replyID)
	if !savedReply {
		if handoff {
			enc.forget()
		}
		fail(http.StatusConflict, s.tr("El fil s'ha tancat.", "The thread was closed."))
		return
	}
	if stuck && enc != nil {
		// The final tool results are already checkpointed. Preserve them for
		// Resume, without launching another automatic background round.
		defer forgetEncarrecLive(enc.id())
		err = enc.update(func(r *windEncarrecRec) {
			r.State, r.Reason, r.MessageID, r.Committed = encBlocked, pauseReason, replyID, true
			r.Steps += res.temps.passos
			r.Active += max(time.Since(turnStart)-encLive.waitedNow(), 0)
			r.Legs++
		})
		if err != nil {
			enc.failDelivery("save")
			fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la pausa de l'encàrrec.", "The task pause could not be saved."))
			return
		}
	}
	courtesy := !req.Continue && !req.Autonomous && windCourtesy(msg)
	if handoff {
		if err = s.encarrecHandoff(enc, replyID); err != nil {
			note := s.tr("No he pogut iniciar l'encàrrec en segon pla. Obre Encàrrecs per reprendre'l.",
				"I couldn't start the background task. Open Tasks to resume it.")
			id := newMessageID()
			if saveErr := s.appendWindThreadSettling(wind, hist, replyID, llm.Message{Role: "assistant", Kind: turnErrorKind, ID: id, Ts: time.Now().Unix(), Content: note}); saveErr == nil && clientGone(r) {
				recordWindNotice(s, wind, windNovetat{Source: replySource, MessageID: id, Text: note, Session: hist.name})
			}
			fail(http.StatusServiceUnavailable, note)
			return
		}
	} else {
		if clientGone(r) {
			recordWindNotice(s, wind, windNovetat{Source: replySource, MessageID: replyID, Text: reply, Session: hist.name})
		}
		if !drafting && !stuck {
			if !courtesy && !windChangedMemory(res.hist) {
				s.startWindMemoryLearnInThread(wind, msg, reply, hist)
			}
			s.startWindOffer(wind, msg, reply)
			if wind.Followups != "off" {
				_ = s.ensureCuriosity()
			}
		}
	}
	steerLeft()
	done := map[string]any{"reply": reply, "wind": wind.ID, "parcial": res.parcial && !handoff, "history": petHistoryJSON(history), "actions": s.turnActionsSince(wind.ID, turnStart)}
	done["outcome"] = "done"
	switch {
	case handoff:
		done["outcome"] = "background"
	case stuck:
		done["outcome"] = "needs_user"
	case res.parcial:
		done["outcome"] = "partial"
	}
	if req.Persistent && done["outcome"] == "done" && !courtesy {
		s.nameAfterReply(hist.name, len(podaHistorialVent(history)))
	}
	if done["outcome"] == "done" && !drafting && !req.Autonomous && !isContinue {
		if brief := s.skillOffer(msg, written, work, res.hist); brief != "" {
			done["skillBrief"] = brief
			s.startSkillDraft(wind.ID, brief)
		}
	}
	if !handoff && !drafting {
		s.recordSkillUses(wind.ID, turnWork, done["outcome"] == "done", written, res.hist)
	}
	done["messageId"] = replyID
	done["session"] = hist.name
	// «X en sap més de …»: l'app ho pregunta amb aquesta clau (winds_suggest_other.go).
	if !handoff && !drafting && !req.Tempesta && err == nil && !res.parcial && !stuck && !courtesy {
		if key := s.offerWindSuggest(wind, history); key != "" {
			done["suggest"] = key
		}
	}
	if handoff {
		done["background"] = map[string]any{"id": enc.id(), "state": encRunning}
	}
	emit("done", done)
}

// windTurnToEncarrec: un missatge al vent mentre fa un encàrrec en segon pla.
// Al mateix fil, li arriba com a steer i el vent contesta de seguida; a un
// altre fil, es diu que està ocupat (un torn nou aturaria l'encàrrec).
func (s *Server) windTurnToEncarrec(ctx context.Context, e *windEncarrec, wind companion.Wind, hist *windHistoryEntry, msg string, emit func(string, any), fail func(int, string)) {
	cur := e.snapshot()
	current := func() []llm.Message {
		hist.mu.RLock()
		defer hist.mu.RUnlock()
		return append([]llm.Message(nil), hist.messages...)
	}
	bg := map[string]any{"id": cur.ID, "state": encRunning}
	if hist.name != cur.Thread || strings.TrimSpace(msg) == "" {
		reply := s.tr("Ara estic fent un encàrrec («", "I'm working on a task right now («") + oneLine(cur.Goal, 80) +
			s.tr("»). T'aviso quan acabi; si el vols parar, toca «Atura».", "»). I'll let you know when it's done; tap «Stop» to stop it.")
		emit("done", map[string]any{"reply": reply, "wind": wind.ID, "parcial": false, "history": petHistoryJSON(current()), "background": bg})
		return
	}
	// Persist before the auxiliary reply. The main loop may start its next
	// tool step while the side model is still composing the acknowledgement.
	if err := e.addPending(msg); err != nil {
		fail(http.StatusInternalServerError, s.tr("No he pogut afegir el missatge a l’encàrrec.", "I couldn't add your message to the task."))
		return
	}
	ack := s.encarrecSideReply(ctx, cur, msg)
	if ack == "" {
		ack = s.tr("Apuntat: ho tinc en compte en l'encàrrec que estic fent. T'aviso quan acabi.",
			"Noted: I'll take it into account in the task I'm working on. I'll let you know when it's done.")
	}
	now := time.Now().Unix()
	if err := s.appendWindThread(wind, hist,
		llm.Message{Role: "user", Content: msg, Ts: now, ID: newMessageID()},
		// Nota de seguiment, no resposta: no torna al model com una cosa que
		// el vent va contestar a la pregunta.
		llm.Message{Role: "assistant", Kind: windProgressKind, Content: ack, Ts: now, ID: newMessageID()}); err != nil {
		fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."))
		return
	}
	emit("done", map[string]any{"reply": ack, "wind": wind.ID, "parcial": false, "history": petHistoryJSON(current()), "background": bg})
}

// handleRotllanaChatStream és el torn en grup amb emissió en directe.
func (s *Server) handleRotllanaChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	s.handleRotllanaTurn(w, r, true)
}

func (s *Server) handleRotllanaTurn(w http.ResponseWriter, r *http.Request, stream bool) {
	var req struct {
		Rotllana string `json:"rotllana"`
		Message  string `json:"message"`
		Wind     string `json:"wind"`
		Continue bool   `json:"continue"` // reprèn l'última resposta parcial
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	rot, ok := s.rotllanaByID(strings.TrimSpace(req.Rotllana))
	if !ok {
		http.Error(w, "unknown rotllana", http.StatusBadRequest)
		return
	}
	msg := strings.TrimSpace(req.Message)
	// Un fil del cap de gabinet: el cap reparteix la feina (winds_gabinet_run.go).
	if st, ok := gabinetLoad(s, rot.ID); ok && !req.Continue && msg != "" {
		if wk := st.worker(strings.TrimSpace(req.Wind)); wk != nil {
			msg = "@" + wk.Name + " " + msg
		}
		s.gabinetChat(w, r, rot, msg, stream)
		return
	}
	if wanted := strings.TrimSpace(req.Wind); wanted != "" {
		if _, err := s.nextWindInHistory(rot, wanted, nil); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	// La colla d'aquest fil espera resposta: el missatge la reprèn.
	if !req.Continue && msg != "" {
		switch s.crewTakeAnswer(rot, msg) {
		case crewAnswerConsumed:
			// La colla es reprèn: se'n segueix la feina en directe com quan comença.
			if v, ok := crewJobs.Load(crewRegistryKey(s, rot.ID)); ok {
				s.followCrewJob(w, r, rot, v.(*crewJob), len(s.crewHistory(rot)), stream)
				return
			}
			emit, _, closeStream := windTurnOutput(w, r, stream)
			defer closeStream()
			emit("done", map[string]any{"reply": map[string]string{"wind": "", "text": ""}, "silenci": true, "history": s.rotllanaHistoryJSON(s.crewHistory(rot))})
			return
		case crewAnswerFailed:
			errText := "could not resume the crew; the answer may not have been saved. Please retry."
			if s.cfg.Lang() == "ca" {
				errText = "No s'ha pogut reprendre la colla; potser la resposta no s'ha desat. Torna-ho a provar."
			}
			http.Error(w, errText, http.StatusInternalServerError)
			return
		}
	}
	if crewChatBusyFor(s, rot.ID) {
		// La colla treballa: el que escrius li arriba a la bústia (la llegeix entre passos) i queda
		// al fil, en lloc d'un 409 que el mòbil pintava com «Torn interromput».
		if strings.TrimSpace(msg) != "" && !req.Continue && s.crewTakeMessage(rot, msg) {
			emit, _, stopStream := windTurnOutput(w, r, stream)
			defer stopStream()
			emit("done", map[string]any{"reply": map[string]string{"wind": "", "text": ""}, "silenci": true, "queued": true,
				"history": s.rotllanaHistoryJSON(s.crewHistory(rot))})
			return
		}
		http.Error(w, s.crewBusyMessage(), http.StatusConflict)
		return
	}
	intent := s.crewChatIntent(msg)
	if !req.Continue && strings.TrimSpace(req.Wind) == "" && (intent == "work" || s.crewGroupWork(msg)) {
		s.crewChat(w, r, rot, msg, stream)
		return
	}
	if msg == "" && !req.Continue {
		http.Error(w, "missatge buit", http.StatusBadRequest)
		return
	}
	emit, fail, stopStream := windTurnOutput(w, r, stream)
	defer stopStream()
	emit("activity", windActivity{Phase: "waiting"})
	hist := rotllanaHistory(s, rot.ID)
	// torn serialitza les escriptures del fil; mu queda lliure per als GET.
	hist.torn.Lock()
	defer hist.torn.Unlock()
	hist.mu.RLock()
	base := append([]llm.Message(nil), hist.messages...)
	gotGen := hist.gen
	hist.mu.RUnlock()
	commitRotllana := func(next []llm.Message) []llm.Message {
		next = podaHistorialVent(next)
		hist.mu.Lock()
		if hist.gen == gotGen {
			hist.messages = next
			hist.gen++
			gotGen = hist.gen
		}
		out := append([]llm.Message(nil), hist.messages...)
		hist.mu.Unlock()
		return out
	}
	isContinue := req.Continue && len(base) > 0
	if msg == "" && !isContinue {
		fail(http.StatusBadRequest, "missatge buit")
		return
	}
	emit("activity", windActivity{Phase: "choosing"})
	// Tria local: membres nomenats (màxim dos) o participació equilibrada;
	// «continua» conserva l’última veu, sense una crida extra al model.
	tRoute := time.Now()
	speakers := s.rotllanaTurnSpeakers(context.Background(), rot, strings.TrimSpace(req.Wind), msg, base, isContinue)
	routeDur := time.Since(tRoute)
	var tempsVeus []string
	if len(speakers) == 0 && (strings.TrimSpace(req.Wind) != "" || isContinue) {
		speakingWind, err := s.nextWindInHistory(rot, strings.TrimSpace(req.Wind), base)
		if err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		speakers = []companion.Wind{speakingWind}
	}
	var progress *windInflight
	conversation := append([]llm.Message(nil), base...)
	if !isContinue {
		userMsg := llm.Message{Role: "user", Content: msg, Ts: time.Now().Unix()}
		conversation = append(conversation, userMsg)
		// Fins que es desa, el veu qui llegeixi el fil a mig torn (winds_inflight.go).
		var end func()
		progress, end = trackWindTurn(historyKey(s, "rotllana", rot.ID), userMsg, turnKey{scope: s.sessDir(), kind: "rotllana", id: rot.ID})
		defer end()
	}

	// Silenci: ningú hi té res a dir. Es desa el missatge i prou.
	if len(speakers) == 0 {
		if err := saveRotllanaHistory(s, rot.ID, conversation); err != nil {
			fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."))
			return
		}
		commitRotllana(conversation)
		emit("done", map[string]any{
			"reply":   map[string]string{"wind": "", "text": ""},
			"silenci": true,
			"history": s.rotllanaHistoryJSON(conversation),
		})
		return
	}
	turnStart := time.Now()
	speakingWind := speakers[0]
	var veuLog *turnLog // la veu que parla ara (un registre per veu)
	tornTexte := &tornText{}
	emitTokens := func(kind, text string) {
		progress.observe(kind, text)
		switch kind {
		case "activity":
			emitWindActivity(emit, text)
		case "token":
			if veuLog != nil {
				veuLog.token()
			}
			tornTexte.token(text)
			emit("token", map[string]string{"token": text})
		case "refocus":
			tornTexte.cur.Reset()
			emit("phase", map[string]string{"phase": "refocusing"})
		case "phase":
			tornTexte.fita()
			emit("phase", map[string]string{"phase": streamPhase(text)})
		default:
			forwardWindAsk(emit, kind, text)
		}
	}
	type veu struct {
		wind companion.Wind
		text string
		id   string
		// writes: el torn podia escriure; la rèplica a la revisió hereta el permís.
		writes bool
	}
	var veus []veu
	members := s.rotMembersOf(rot)
	turnCtx, doneTurn := s.beginWindTurn("rotllana", rot.ID, tools.WithImageSearch(s.withReplyLanguage(context.Background(), r, base, msg), windPhotos))
	defer doneTurn()
	rotSteerKey := turnKey{scope: s.sessDir(), kind: "rotllana", id: rot.ID}
	// Com al xat directe: si qui ha enviat el torn ja no escolta, es desa al fil.
	rotSteerLeft := func() {
		left := windSteerLeft(rotSteerKey)
		if len(left) == 0 {
			return
		}
		if r.Context().Err() != nil {
			hist.mu.RLock()
			next := append([]llm.Message(nil), hist.messages...)
			hist.mu.RUnlock()
			next = append(next, windUserMessages(left)...)
			if err := saveRotllanaHistory(s, rot.ID, next); err == nil {
				commitRotllana(next)
			}
			return
		}
		emit("steer_unread", map[string]any{"texts": left})
	}
	emit("phase", map[string]string{"phase": "thinking"})
	var failed []string
	var lastErr error
	parcial := false
	var summaryReply, summaryID string
	// Un grup amb diverses veus treballa com la Tempesta (winds_tempesta.go):
	// totes alhora, cadascuna des de la seva especialitat i amb la conversa
	// sencera; les veus queden plegades («debate») i el que porta el fil en
	// fa SEMPRE una resposta conjunta. Abans parlaven d'una en una, la
	// primera proposava i les altres només podien afegir «un risc» o callar,
	// i la resposta conjunta només sortia si deies «debateu».
	debate := len(speakers) >= 2 && !isContinue && rotllanaVolDebat(msg)
	parallelVoices := len(speakers) >= 2 && !isContinue && !debate
	if parallelVoices {
		agents := make([]tempestaAgent, len(speakers))
		for i, sp := range speakers {
			agents[i] = tempestaAgent{Index: i, Angle: sp.ID, Label: sp.Name, Ca: sp.Name, En: sp.Name, State: "working"}
		}
		var amu sync.Mutex
		var emitMu sync.Mutex
		emitAgents := func() {
			amu.Lock()
			snap := append([]tempestaAgent(nil), agents...)
			amu.Unlock()
			emitMu.Lock()
			emit("tempesta", map[string]any{"agents": snap})
			emitMu.Unlock()
		}
		emitAgents()
		type veuRes struct {
			text string
			res  exploracio
			err  error
			at   time.Time
			// passed: la veu ha dit «-»; no és una fallada.
			passed bool
		}
		results := make([]veuRes, len(speakers))
		var wg sync.WaitGroup
		for si, sp := range speakers {
			wg.Add(1)
			go func(si int, sp companion.Wind) {
				defer wg.Done()
				defer recoverGo("rotllana:veu")
				tVeu := time.Now()
				system, brief := rotllanaChatBrief(s, rot, sp, conversation, msg)
				brief += windDocsBrief + "\n\nNow only YOU, " + sp.Name + ", speak, from your own specialty. The other members answer the same message in parallel and the lead will merge the answers, so give your own concrete view: the facts, the proposal or the risk you see, with sources. Do not ask the user questions and do not speak for the others."
				if si > 0 {
					// Qui porta el fil respon sempre; la resta pot passar. Abans
					// tothom cridat havia de dir alguna cosa, hi toqués o no.
					brief += " If the message is outside your specialty, or you have nothing of your own to add, reply with exactly - and nothing else."
				}
				ctx, cancel := context.WithTimeout(turnCtx, rotllanaTurnTimeout)
				defer cancel()
				ctx = s.readOnlyWindCtx(s.interactiveWindCtx(s.withWindSteerKey(withLinkBase(ctx, r), "rotllana", rot.ID)))
				ctx = s.withWindQuery(ctx, sp.ID, msg)
				s.mu.Lock()
				_, logRole := s.windRoleRef()
				s.mu.Unlock()
				vl := startTurnLog("rotllana", rot.ID+":"+sp.ID, logRole)
				// En paral·lel cap veu no escriu a la bombolla: els tokens es descarten
				// (es veu l'estat de cada veu i, al final, la resposta conjunta).
				var res exploracio
				var err error
				if stream {
					res, err = rotllanaVoiceLoopStream(s, vl.withUsage(ctx), brief, func(kind, text string) {
						if kind != "token" && kind != "phase" && kind != "activity" {
							emitMu.Lock()
							forwardWindAsk(emit, kind, text)
							emitMu.Unlock()
						}
					})
				} else {
					res, err = rotllanaVoiceLoop(s, vl.withUsage(ctx), brief, nil)
				}
				vl.finish(err, tornAturat(err), res.parcial, &res.temps)
				out := ""
				passed := false
				if err == nil && !(res.parcial && esRespostaMecanica(res.text)) {
					out = rotllanaOwnReply(stripQuoteTrim(res.text), members, sp)
					passed = out == "" && si > 0
				} else if err == nil || !tornAturat(err) {
					// Com al camí d'una en una: si la cerca falla, la veu respon sense
					// eines, amb un termini propi (la conversa ja hi és).
					if p, role, ok := s.windSideRoleRef(); ok {
						s.mu.Lock()
						cfg, client := s.cfg, s.client
						s.mu.Unlock()
						msgs := []llm.Message{{Role: "system", Content: system + replyRule(turnCtx)}}
						msgs = append(msgs, rotllanaLabelled(conversation, sp)...)
						if len(msgs) > 41 {
							msgs = append(msgs[:1], msgs[len(msgs)-40:]...)
						}
						fctx, fcancel := context.WithTimeout(turnCtx, rotllanaFallbackTimeout)
						plain, perr := petChatter(fctx, client, cfg, p, role, msgs)
						fcancel()
						if perr == nil {
							out, err = rotllanaOwnReply(stripQuoteTrim(plain), members, sp), nil
						} else {
							err = perr
						}
					}
				}
				results[si] = veuRes{text: out, res: res, err: err, at: tVeu, passed: passed}
				amu.Lock()
				if passed {
					// «done» i no un estat nou: les apps mostren qualsevol altre
					// estat com a fallada (web) o com a «treballant» (Android).
					agents[si].State, agents[si].DescCa, agents[si].DescEn = "done", "no hi té res a afegir", "nothing to add"
				} else if out != "" {
					agents[si].State = "done"
				} else {
					agents[si].State = "failed"
				}
				amu.Unlock()
				emitAgents()
			}(si, sp)
		}
		wg.Wait()
		for si, sp := range speakers {
			r0 := results[si]
			if r0.err != nil && tornAturat(r0.err) {
				lastErr = r0.err
				continue
			}
			if r0.passed {
				continue
			}
			if r0.text == "" {
				if r0.err != nil {
					lastErr = r0.err
				}
				failed = append(failed, sp.Name)
				continue
			}
			parcial = parcial || r0.res.parcial
			reply := s.windCardImages(r0.text)
			reply += s.windDocLinks(r0.at, reply)
			voiceID := newMessageID()
			conversation = append(conversation, llm.Message{Role: "assistant", Content: reply, SpeakerID: sp.ID, SpeakerName: sp.Name, Ts: time.Now().Unix(), ID: voiceID, Kind: "debate"})
			veus = append(veus, veu{sp, reply, voiceID, false})
			if strings.Contains(reply, "@") {
				s.mentionCalls(sp.Name, reply, "rotllana:"+rot.ID, "rot:"+voiceID, "chat")
			}
			tempsVeus = append(tempsVeus, fmt.Sprintf("%s %.1fs (%s)", sp.Name, time.Since(r0.at).Seconds(), r0.res.temps))
		}
		conversation = append(conversation, windSteerTaken(rotSteerKey)...)
		if len(veus) > 0 {
			if err := saveRotllanaHistory(s, rot.ID, conversation); err != nil {
				fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."))
				return
			}
			conversation = commitRotllana(conversation)
		}
		// La resposta conjunta, sempre que hi hagi més d'una veu. Si falla, les
		// veus deixen d'estar plegades: millor llegir-les que no veure res.
		unfold := func() {
			for i := range conversation {
				if conversation[i].Kind == "debate" && conversation[i].Ts >= turnStart.Unix() {
					conversation[i].Kind = ""
				}
			}
			if err := saveRotllanaHistory(s, rot.ID, conversation); err == nil {
				conversation = commitRotllana(conversation)
			}
		}
		switch {
		case len(veus) == 1:
			unfold()
		case len(veus) >= 2 && turnCtx.Err() == nil:
			ctx, cancel := context.WithTimeout(turnCtx, rotllanaTurnTimeout)
			emit("phase", map[string]string{"phase": "speaker:" + speakingWind.ID})
			emit("phase", map[string]string{"phase": "writing"})
			summary, err := s.rotllanaSummary(ctx, rot, speakingWind, conversation, msg)
			cancel()
			if err != nil || strings.TrimSpace(summary) == "" {
				if err != nil {
					log.Printf("vents rotllana %s: la resposta conjunta ha fallat: %v", rot.ID, err)
				}
				unfold()
			} else {
				summary = s.windCardImages(summary)
				summaryID = newMessageID()
				final := append(conversation, llm.Message{Role: "assistant", Content: summary, SpeakerID: speakingWind.ID, SpeakerName: speakingWind.Name, Ts: time.Now().Unix(), ID: summaryID})
				if err := saveRotllanaHistory(s, rot.ID, final); err != nil {
					unfold()
				} else {
					conversation = commitRotllana(final)
					summaryReply = summary
				}
			}
		}
	}
	for si, sp := range speakers {
		if parallelVoices {
			break
		}
		if turnCtx.Err() != nil {
			break
		}
		// Cada veu té la seva narració: el text de l'anterior ja s'ha desat.
		tornTexte = &tornText{}
		// Nova veu, bombolla nova: l'app tanca l'anterior en veure-ho.
		emit("phase", map[string]string{"phase": "speaker:" + sp.ID})
		emit("activity", windActivity{Phase: "preparing"})
		system, brief := rotllanaChatBrief(s, rot, sp, conversation, msg)
		brief += windDocsBrief
		perspective := rotllanaPerspective(sp, si, len(speakers))
		brief += perspective
		system += perspective
		var res exploracio
		var err error
		// La primera veu és la que pot fer canvis i, per tant, demanar permís:
		// amb el termini de 3 minuts, un permís que contestaves des del mòbil
		// al cap de més estona arribava tard i la veu es perdia.
		writes := si == 0 && intent != "review" && !debate
		limit := rotllanaTurnTimeout
		if writes && rotllanaAskTimeout > limit {
			limit = rotllanaAskTimeout
		}
		ctx, cancel := context.WithTimeout(turnCtx, limit)
		ctx = s.interactiveWindCtx(s.withWindSteerKey(withLinkBase(ctx, r), "rotllana", rot.ID))
		if !writes {
			ctx = s.readOnlyWindCtx(ctx)
		} else {
			ctx = s.windDocsCtx(ctx)
		}
		tVeu := time.Now()
		s.mu.Lock()
		_, logRole := s.windRoleRef()
		s.mu.Unlock()
		veuLog = startTurnLog("rotllana", rot.ID+":"+sp.ID, logRole)
		ctx = agentSkills(veuLog.withUsage(ctx), s, sp.ID)
		if isContinue && si == 0 {
			s.mu.Lock()
			p, role := s.windRoleRef()
			s.mu.Unlock()
			if stream {
				res, err = s.runReadOnlyLoopForRoleStream(ctx, "", 6, p, role, emitTokens, rotllanaLabelled(conversation, sp))
			} else {
				res, err = s.runReadOnlyLoopForRole(ctx, "", 6, p, role, rotllanaLabelled(conversation, sp))
			}
		} else {
			ctx = s.withWindQuery(ctx, sp.ID, msg)
			if stream {
				res, err = rotllanaVoiceLoopStream(s, ctx, brief, emitTokens)
			} else {
				var routed *routedRole
				if p, role, why := s.windRouteRole(msg); why != "" {
					routed = &routedRole{p: p, role: role}
					veuLog.setRole(role)
				}
				res, err = rotllanaVoiceLoop(s, ctx, brief, routed)
			}
		}
		if err == nil {
			parcial = parcial || res.parcial
		}
		cancel()
		veuLog.finish(err, tornAturat(err), res.parcial, &res.temps)
		out := ambNarracions(tornTexte.narracions(res.text), res.text)
		// Un torn que mor a mitges no és una resposta del vent: cau al
		// xat pla com al clàssic (vegeu winds_rotllanes.go).
		if err == nil && res.parcial && esRespostaMecanica(out) {
			err = errors.New(res.motiu)
			out = ""
		}
		if err != nil {
			if tornAturat(err) {
				// Aturada per la persona: no es fa el pla B ni parlen les altres veus.
				lastErr = err
				break
			}
			// Com al clàssic: la cerca no pot tombar el torn (però sense tokens).
			p, role, ok2 := s.windSideRoleRef()
			if !ok2 {
				lastErr = errors.New("no side role available")
				failed = append(failed, sp.Name)
				continue
			}
			s.mu.Lock()
			cfg, client := s.cfg, s.client
			s.mu.Unlock()
			msgs := []llm.Message{{Role: "system", Content: system + replyRule(turnCtx)}}
			msgs = append(msgs, rotllanaLabelled(conversation, sp)...)
			if len(msgs) > 41 {
				msgs = append(msgs[:1], msgs[len(msgs)-40:]...)
			}
			fctx, fcancel := context.WithTimeout(turnCtx, rotllanaFallbackTimeout)
			emit("activity", windActivity{Phase: "fallback"})
			plain, perr := petChatter(fctx, client, cfg, p, role, msgs)
			fcancel()
			if perr != nil {
				// Aquesta veu calla; les altres continuen i el que ja s'ha dit es manté.
				lastErr = perr
				failed = append(failed, sp.Name)
				continue
			}
			out = plain
		}
		reply := rotllanaOwnReply(stripQuoteTrim(out), members, sp)
		if reply == "" {
			continue
		}
		reply = s.windCardImages(reply)
		reply += s.windDocLinks(tVeu, reply)
		reply = s.windWebReply(tVeu, reply, res.hist)
		conversation = append(conversation, windSteerTaken(rotSteerKey)...)
		voiceID := newMessageID()
		conversation = append(conversation, llm.Message{Role: "assistant", Content: reply, SpeakerID: sp.ID, SpeakerName: sp.Name, Ts: time.Now().Unix(), ID: voiceID})
		veus = append(veus, veu{sp, reply, voiceID, writes})
		if strings.Contains(reply, "@") {
			s.mentionCalls(sp.Name, reply, "rotllana:"+rot.ID, "rot:"+voiceID, "chat")
		}
		// Cada veu acabada es desa de seguida (amb el missatge de l'usuari, la
		// primera vegada): si una veu posterior falla, aquesta no es perd.
		if err := saveRotllanaHistory(s, rot.ID, conversation); err != nil {
			fail(http.StatusInternalServerError, s.tr("No s'ha pogut desar la conversa.", "The conversation could not be saved."))
			return
		}
		conversation = commitRotllana(conversation)
		tempsVeus = append(tempsVeus, fmt.Sprintf("%s %.1fs (%s)", sp.Name, time.Since(tVeu).Seconds(), res.temps))
		if stream {
			emit("reply", map[string]any{"wind": sp.ID, "history": s.rotllanaHistoryJSON(conversation)})
		}
	}
	if debate && len(veus) >= 2 && !parcial && lastErr == nil {
		ctx, cancel := context.WithTimeout(turnCtx, rotllanaTurnTimeout)
		emit("phase", map[string]string{"phase": "speaker:" + speakingWind.ID})
		emit("activity", windActivity{Phase: "thinking"})
		if summary, err := s.rotllanaSummary(ctx, rot, speakingWind, conversation, msg); err != nil {
			lastErr = err
			failed = append(failed, speakingWind.Name)
		} else if summary != "" {
			summaryID = newMessageID()
			final := append(conversation, llm.Message{Role: "assistant", Content: summary, SpeakerID: speakingWind.ID, SpeakerName: speakingWind.Name, Ts: time.Now().Unix(), ID: summaryID})
			if err := saveRotllanaHistory(s, rot.ID, final); err != nil {
				lastErr = err
				failed = append(failed, speakingWind.Name)
			} else {
				conversation = commitRotllana(final)
				summaryReply = summary
			}
		}
		cancel()
	}
	// Revisió entre companys: un membre que no ha parlat llegeix la resposta i,
	// si hi veu un error o una millora, ho diu; l'autor contesta. Mai no tomba
	// el torn: si falla o calla, no es veu res.
	if len(veus) > 0 && lastErr == nil && !parcial && turnCtx.Err() == nil {
		author, authorText := veus[len(veus)-1].wind, veus[len(veus)-1].text
		if summaryReply != "" {
			author, authorText = speakingWind, summaryReply
		}
		authorWrites := false
		for _, v := range veus {
			if v.wind.ID == author.ID {
				authorWrites = v.writes
				break
			}
		}
		directed := strings.TrimSpace(req.Wind) != "" || len(windsNamedIn(members, msg)) > 0
		if rotllanaWantsReview(directed, isContinue, intent, authorText) {
			spoke := make([]companion.Wind, 0, len(veus))
			for _, v := range veus {
				spoke = append(spoke, v.wind)
			}
			reviewer, ok := s.rotllanaReviewer(members, spoke, msg, conversation)
			if ok {
				// Qui revisa només llegeix; l'autor contesta amb el permís que tenia
				// el seu torn, perquè pugui aplicar la correcció que accepta.
				peerSay := func(sp companion.Wind, extra string, writes bool) string {
					tornTexte = &tornText{}
					emit("phase", map[string]string{"phase": "speaker:" + sp.ID})
					_, brief := rotllanaChatBrief(s, rot, sp, conversation, msg)
					brief += extra
					limit := rotllanaTurnTimeout
					if writes && rotllanaAskTimeout > limit {
						limit = rotllanaAskTimeout
					}
					ctx, cancel := context.WithTimeout(turnCtx, limit)
					defer cancel()
					ctx = s.interactiveWindCtx(s.withWindSteerKey(withLinkBase(ctx, r), "rotllana", rot.ID))
					if writes {
						ctx = s.windDocsCtx(ctx)
					} else {
						ctx = s.readOnlyWindCtx(ctx)
					}
					ctx = s.withWindQuery(ctx, sp.ID, msg)
					s.mu.Lock()
					_, logRole := s.windRoleRef()
					s.mu.Unlock()
					veuLog = startTurnLog("rotllana-revisio", rot.ID+":"+sp.ID, logRole)
					tV := time.Now()
					var res exploracio
					var err error
					if stream {
						res, err = rotllanaVoiceLoopStream(s, veuLog.withUsage(ctx), brief, emitTokens)
					} else {
						res, err = rotllanaVoiceLoop(s, veuLog.withUsage(ctx), brief, nil)
					}
					veuLog.finish(err, tornAturat(err), res.parcial, &res.temps)
					if err != nil || res.parcial {
						return ""
					}
					text := rotllanaOwnReply(stripQuoteTrim(res.text), members, sp)
					if text == "" {
						return ""
					}
					text += s.windDocLinks(tV, text)
					conversation = append(conversation, llm.Message{Role: "assistant", Content: text, SpeakerID: sp.ID, SpeakerName: sp.Name, Ts: time.Now().Unix(), ID: newMessageID()})
					if err := saveRotllanaHistory(s, rot.ID, conversation); err != nil {
						return ""
					}
					conversation = commitRotllana(conversation)
					if stream {
						emit("reply", map[string]any{"wind": sp.ID, "history": s.rotllanaHistoryJSON(conversation)})
					}
					return text
				}
				if note := peerSay(reviewer, rotllanaReviewBrief(reviewer, author), false); note != "" && turnCtx.Err() == nil {
					peerSay(author, rotllanaAuthorBrief(author, reviewer), authorWrites)
				}
			}
		}
	}
	if turnCtx.Err() != nil {
		emit("error", map[string]any{"error": "aturat", "cancelat": true})
		return
	}
	log.Printf("vents rotllana %s: tria %.1fs · %s", rot.ID, routeDur.Seconds(), strings.Join(tempsVeus, " · "))
	rotSteerLeft()
	if len(veus) == 0 {
		// Preserve the draft on failure. A deliberate silence is not an error.
		if lastErr != nil {
			log.Printf("vents rotllana %s: torn fallat: %s", rot.ID, redactError(lastErr))
			fail(http.StatusBadGateway, s.windTurnFailedNote(lastErr))
		} else {
			emit("done", map[string]any{"reply": map[string]string{}, "silenci": true, "history": s.rotllanaHistoryJSON(base)})
		}
		return
	}
	// Has tancat l'app mentre parlaven: l'avís porta a la primera veu (o al resum).
	if summaryReply != "" {
		s.noteReplyIfAway(r, speakingWind, replySource+":"+rot.ID, summaryID, summaryReply)
	} else {
		s.noteReplyIfAway(r, veus[0].wind, replySource+":"+rot.ID, veus[0].id, veus[0].text)
	}
	if strings.TrimSpace(msg) != "" {
		for _, v := range veus {
			s.startWindMemoryLearn(v.wind, msg, v.text)
		}
	}
	emit("done", map[string]any{
		"reply":         map[string]string{"wind": veus[0].wind.ID, "text": firstNonEmpty(summaryReply, veus[0].text)},
		"parcial":       parcial,
		"history":       s.rotllanaHistoryJSON(conversation),
		"actions":       s.turnActionsSince(speakingWind.ID, turnStart),
		"failed":        failed,
		"failed_reason": redactError(lastErr),
	})
}
