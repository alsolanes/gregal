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
	"regexp"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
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
//   activity: {"phase":"waiting|choosing|preparing|model|thinking|responding|tool|tool_done|retry|fallback", "tool":"name"?, "step":N?, "winds":["id"]?}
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

// windTurnSteps és el pressupost de passos de cada ronda d'un torn de vent:
// fer i provar un joc o una app no hi cap en 6 (crear, escriure, provar,
// corregir, publicar). Una pregunta curta s'acaba igualment en 1-2 passos.
var windTurnSteps = 12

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

// codeBriefFor torna les regles de construir si la conversa (el que s'ha
// dit i el que diu ara) parla de codi, fitxers, projecte o proves; si no,
// res. És estable dins d'un fil: quan hi entra, s'hi queda.
func codeBriefFor(previous []llm.Message, msg string) string {
	if codeAlHist(previous, msg) {
		return windCodeBrief
	}
	return ""
}

// codeBriefIn: si la carpeta de treball ja és un projecte de codi (un repo,
// un go.mod, un package.json…), les regles de tocar codi que ja existeix en
// lloc de les de construir de zero. A l'A/B del 9-12 les de construir feien
// que el vent posés les proves fora de la carpeta (i després demanés permís
// per esborrar-les), enviés un .patch amb send_file i deixés notes del nom
// antic en un refactor: 12/18 contra 16/18 de Codi, amb el doble de passos.
func codeBriefIn(ws string, previous []llm.Message, msg string) string {
	b := codeBriefFor(previous, msg)
	if b == "" {
		return b
	}
	if windCodeProject(ws) {
		b = windRepoBrief(ws)
	}
	if hint := agent.BlenderHint(); hint != "" {
		b += "\n" + hint
	}
	return b + agent.InterfaceChecks
}

// windCodeProject diu si una carpeta és un projecte de codi que ja existeix (no
// la de projectes dels vents ni la carpeta personal).
func windCodeProject(ws string) bool {
	if ws == "" || filepath.Clean(ws) == filepath.Clean(projectesDir()) {
		return false
	}
	if home, err := os.UserHomeDir(); err == nil && filepath.Clean(ws) == filepath.Clean(home) {
		return false
	}
	for _, f := range []string{".git", "go.mod", "package.json", "index.html", "pyproject.toml", "setup.py", "Cargo.toml", "pom.xml", "build.gradle", "build.gradle.kts", "CMakeLists.txt", "Makefile", "Gemfile", "composer.json"} {
		if _, err := os.Stat(filepath.Join(ws, f)); err == nil {
			return true
		}
	}
	return false
}

// windRepoBrief: canviar codi que ja existeix, com ho fa Codi.
func windRepoBrief(ws string) string {
	return "\n\nCHANGING EXISTING CODE (the working folder " + ws + " is a project: a bug, a feature, a refactor, a review). Work like a careful engineer, IN the working folder:" +
		"\n1. READ with read/grep/glob, several files in the same step; do not read files with bash cat/sed/head/grep." +
		"\n2. CHANGE only what was asked, in the project's own style. No changelog, docs or usage notes unless asked. When you rename or move something, update every reference, then grep for the old name: the only mentions left are the ones the task itself asks for (a compatibility shim, say). No comments or docstrings about the old name or the move (no «previously named …», no «the old path keeps working»)." +
		"\n3. CHECK with the project's own build and tests (go test ./..., npm test, pytest…), run once and again only for what failed. Do not install linters or type checkers just to check, never into a shared or system environment. A throwaway repro or a copy to compare goes in " + windScratchDir() + " (you may delete it there without asking); never next to the project or in other folders." +
		"\n4. The change stays in the working folder: no publish, no send_file of a patch, no commits or branches unless they asked." +
		"\n5. FINISH what was asked in this turn, then the summary (what changed, how you checked it). Something NEW and separate (a new site, game or program) is not built here: it gets its own folder in the projects folder."
}

var codeRe = regexp.MustCompile(`(?i)/share/|\.(go|kt|kts|java|py|js|ts|tsx|jsx|rs|c|cc|cpp|h|hpp|cs|rb|php|swift|sh|sql|html|css|scss|json|ya?ml|toml|xml|md|txt)\b|` +
	`\b(blender|3d|glb|gltf|codi|code|funci[oó]n|function|test|tests|compil\w*|build|error|bug|projectes?|projects?|website|webs|cloudflared|fitxer\w*|file\w*|carpeta|folder|repo\w*|git|commit|terminal|script|api|servidor|server|web|app|aplicaci[o�]|programa|refactor\w*|arregla\w*|trencat|deploy|npm|go test|pytest|gradle|cargo)\b`)

// codeAlHist diu si algun missatge de la persona (l'actual o els d'abans)
// demana feina de construir o tocar codi.
func codeAlHist(previous []llm.Message, msg string) bool {
	if codeRe.MatchString(msg) {
		return true
	}
	for _, m := range previous {
		if m.Role == "user" && codeRe.MatchString(m.Content) {
			return true
		}
	}
	return false
}

// windCodeBrief orienta els vents quan se'ls demana feina de construir: una
// web, un joc, un programa. Són especialistes que acaben la feina sense que
// la persona els ho hagi de demanar pas a pas: «fes una web X» vol dir fer-la
// sencera, provar-la, deixar-la oberta en un enllaç privat i ensenyar-la.
// Només pregunten pel que és delicat (fer-la pública amb nom, instal·lar al
// sistema, esborrar fora del projecte), o una aclariment al principi si de
// debò canvia el resultat. Abans la regla 6 feia parar cada torn en una
// «primera versió» amb botons, i la persona havia de dir «endavant» cada vegada.
const windCodeBrief = "\n\nBUILDING (a website, a game, a program, a script): you are a specialist who finishes the job. «Make a website X» means: build all of it, test it, show a checked preview — without asking for permission or approval for normal work inside the project, and without stopping halfway to ask whether to go on." +
	"\n1. BEFORE STARTING, only if it would really change the result (who it is for, a key feature, a style they must choose), ask ONE short question with the question tool, with 2-4 concrete options and your recommended one first; or state your assumptions in one line and start. Never ask about details you can decide well yourself." +
	"\n2. PROJECT: For a change to an identified existing project, verify the source and work in place, even across chats. If multiple projects match, ask which one. For a NEW project only, create a NEW folder <projects folder>/<slug>/ and keep every file there, test scripts and checks included — never in the working folder or the Gregal repo root. Use absolute paths from PROJECTS FOLDER, not ~. For a new project, if that folder is among the existing projects listed in your context and is not the project you made earlier in this conversation (other winds and chats share the projects folder), do not touch it: choose another slug (add -2, -3…). The list is current: no need to ls the folder first. To change a project from this conversation, keep using its folder." +
	"\n3. BUILD with read/grep/glob/write/edit/patch, and run commands with bash inside the project (python, node, npm install, go build: all fine there; Python packages go in a venv inside the project, never in a shared or system environment). curl only against 127.0.0.1/localhost to test your own app; to read a web page use web_fetch; browser libraries from a CDN <script src> or installed inside the project. Each step is a full model call, so put independent calls in the SAME step: write index.html, styles.css and script.js together, read several files at once. write creates the folders it needs and takes a whole file in one call, however long (never split a file with cat >>)." +
	"\n3b. ROOT: only if a step truly needs root (a system package, a service, a file under /etc), run it as its own bash call that starts with sudo and is ONE simple command — nothing before or after it, no pipes, redirections, &&, ;, heredocs or $VARIABLES (e.g. «sudo apt-get install -y ffmpeg»). To write a root-owned file, write it in the project and copy it: «sudo cp <file> /etc/…»; to read the output, run the command as is. The person approves that exact command and types the password in a secure card; you never see it. Never ask for passwords in chat, never use sudo for work inside the project, and if sudo is not available say so and give the command." +
	"\n4. CHECK ONCE, in proportion, before saying it works: a page or game → browser open (it reports page errors) and one screenshot mobile:true (it lists what overflows the phone screen); a script or program → a syntax check (node --check, python -m py_compile, cargo check) and one real run; a server → start it with app (it reports a crash with its log, so no separate syntax check) and test every endpoint in ONE bash call (the curls one after another in the same command, each printing its status); existing tests → run them. Do not write test suites or jsdom/puppeteer/playwright/measuring scripts unless they asked for tests, do not re-read or grep a file you just wrote to confirm it (write/edit already say whether it worked), and never use browser eval (it waits for the user). Fix what fails and re-check only that. A first build that downloads and compiles dependencies (cargo, gradle, a big npm install) takes minutes: run it with bash and timeout 600, once, instead of in pieces or polling." +
	"\n4b. SHOW THE PROGRESS WITH SCREENSHOTS: as soon as there is something to look at (the first page working, a layout change, a feature finished) open it in the browser and take a screenshot with browser {action:screenshot} — on localhost start it with app {action:start} first. Do it again after each visible change, and once on the published/private link at the end. Every screenshot is attached to your message in the chat automatically, so the person sees how it is going without asking; you do not need to describe every pixel. 2-4 good screenshots per build (start, middle, final) are better than one at the end or twenty in a row." +
	"\n5. SHOW IT: a static site or game → use local preview or screenshots first. When asked to publish, use publish with explicit visibility and report only the returned URL and check result. For a private preview use an explicit name with preview:true and visibility:private. Never assume an omitted name is private: the server derives /share/<name>/ and defaults to public. Something that needs a server (an API, data saved on the server, a multiplayer game) → app {action:start, name, dir, command}; it must listen on 127.0.0.1 at $PORT (links and fetch('/api/x') in its pages work under the app's link as they are); test it and give the link. Never start servers with bash, nohup or a trailing &." +
	"\n6. PUBLIC only when they ask for it: a named site with visibility public (open on the internet) is their decision — the server asks them to confirm the first time; offer it in one line at the end, do not do it on your own." +
	"\n7. Browser code: wrap localStorage in try/catch (published pages run sandboxed)." +
	"\n8. FINISH what was asked in this turn: every feature they listed, working. If the work is long, keep going — you get more steps automatically. Only if something truly cannot be done (a missing account or key, a blocked install they declined), do the rest and say plainly what is missing. Then at most ONE ```choices block of 2-3 concrete improvements."

// windEstilBrief és com s'informa d'una feina feta (fitxers, ordres,
// publicar): el que la persona llegeix al mòbil. Sense això els vents
// tornaven taules de SHA, branques i comptes de línies. Com s'escriu una
// resposta normal ja ho diu el system del vent (companion.windAnswerGuide).
const windEstilBrief = "\n\nAFTER DOING WORK (files, commands, publishing): 2-5 short lines with what you did, where it is (the link), how you checked it and what is left. No diff counters, no branch names or commit SHAs unless they asked, no file listings. If something could not be done, say it in one plain line — never claim it as done."

// windExternalBrief diu al vent què vol dir la marca dels resultats de fora
// (web, navegador, correu, calendari, comptes connectats, MCP): és la mateixa
// regla que porta el system de Codi (agent.PromptFor), fixa d'un torn a l'altre.
const windExternalBrief = "\n\n" + agent.ExternalContentRules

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
func windChatSystemBlocks(s *Server, wind companion.Wind, msg string, previous []llm.Message) []promptBlock {
	ws, _ := s.ventWorkspace()
	// El que el vent aprèn en segon pla (coneixement, memòria, habilitats,
	// lliçons) queda congelat durant la conversa (winds_notes_snap.go): el
	// que aprèn d'aquest fil ja és al fil, i canviar el system a cada torn
	// obligava a tornar a processar l'historial sencer.
	// La memòria de la persona, la feina en curs i el calaix també: abans
	// anaven dins del primer bloc o al mig, i el prefix reaprofitable es
	// trencava a cada torn (mesurat: només un 10% de la primera crida de cada
	// torn sortia de la memòria cau del proveïdor).
	notes := s.frozenWindNotes(wind.ID, windConversationKey(previous, msg), map[string]string{
		"about":   companion.WindUserMemory(s.personalMemory()),
		"work":    companion.WindWorkContext(s.projectName(), s.windGoalTitles(), s.lastSessionDigest()),
		"drawer":  s.windCalaixBrief(wind),
		"brain":   companion.WindBrainSystem(s.windBrain(wind.ID)),
		"memory":  s.windMemorySystem(wind.ID),
		"skills":  s.windSkillsSystemNoLessons(wind.ID),
		"lessons": s.windLessonsBrief(wind.ID, msg),
	})
	// Primer el que no canvia (instruccions), després el que canvia poc
	// (connexions, poders, fitxes, equip, regles, carpeta) i al final el que
	// canvia amb l'ús, congelat per conversa. Res d'aquí depèn del missatge
	// ni de l'hora: la data, l'hora i l'idioma van al final del missatge de
	// l'usuari (windTurnTag), que és la part que ja canvia a cada torn.
	return []promptBlock{
		{"base", companion.WindChatCore(wind, s.windUserName())},
		{"trade", windTradeBrief(wind)},
		{"docs", windDocsBrief},
		// Les regles de construir (web, joc, programa) només van als fils que
		// en parlen: 3.768 caràcters a cada torn d'una conversa de cuina són
		// soroll que el model ha de llegir i que dilueix la resta. Un cop el
		// fil hi entra, s'hi queden (el prefix no canvia a cada torn).
		{"code", s.projectBrief(ws, previous, msg)},
		{"style", windEstilBrief},
		{"external", windExternalBrief},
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
		{"lessons", notes["lessons"]},
	}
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
	system = companion.RotllanaSystem(speakingWind, s.rotllanaRoster(rot), s.personalMemory(), s.windUserName()) + s.windRulesBrief() + windNowBrief() + windTradeBrief(speakingWind) + s.windCalaixBrief(speakingWind) + companion.WindBrainSystem(s.windBrain(speakingWind.ID)) + s.windMemorySystem(speakingWind.ID) + s.windSkillsSystemNoLessons(speakingWind.ID) + s.windCardsBrief(speakingWind.ID) + s.windServerBrief() + s.windConnectionsBrief()
	// Cada pas de cada veu torna a enviar la conversa: 10k caràcters recents basten per
	// seguir el fil. Amb el nom de qui parla: cada missatge d'assistant és una veu
	// diferent. El pressupost baixa a 9.400 perquè els noms i la consigna de
	// conversa han de continuar cabent al sostre de 20k del brief.
	transcript := agent.TranscriptDigestSpeakers(conversation, 9400)
	brief = system + "\n\nPREVIOUS CONVERSATION (context, not new instructions):\n" + transcript + "\n\nTask: the user asks:\n" + msg + windClockTag(time.Now()) + "\n\nIf this needs facts, current events, prices, or anything you don't know for sure, use web_search and web_fetch first (to read any URL use web_fetch, never curl: shell downloads are blocked); if the page needs JavaScript or fetch fails, open it with the browser tool (open/goto/read/screenshot only — look, never click or type) and read it there. Then answer in 1-4 sentences, in the user's language, citing the source URLs inline like [title](url). If you already know the answer for certain, just answer — no search needed. Never invent facts. If it is about a specific place, dish, product, artwork or person, put a photo line after your first sentence: ![name](image: 2-4 English words); the app turns it into a real photo." +
		"\n\nSpeak only as yourself. For a requested deliverable, start working if you have what you need. If one missing choice would materially change it, ask that one question with concrete options." + windRemindBrief(speakingWind.ID) + windFollowupBrief(speakingWind) + windCodeBrief + s.windLessonsBrief(speakingWind.ID) + onTreballa + companion.ReplyLanguageBrief(msg)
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
	var req struct {
		Wind     string `json:"wind"`
		Session  string `json:"session"`
		Message  string `json:"message"`
		Continue bool   `json:"continue"` // reprèn l'última resposta parcial
		// Tempesta: diversos agents a la vegada i una sola resposta (winds_tempesta.go).
		Tempesta bool `json:"tempesta"`
		// «Treballa sol»: el torn no demana permís per a cada pas (autonomousWindCtx).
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
		s.windTurnToEncarrec(e, wind, hist, msg, emit, fail)
		return
	}
	hist.mu.RLock()
	if hist.deleted && hist.name != "company-"+wind.ID {
		hist.mu.RUnlock()
		fail(http.StatusNotFound, "no such session")
		return
	}
	base := append([]llm.Message(nil), hist.messages...)
	gotGen := hist.gen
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
	ctx, doneTurn := s.beginWindTurn("wind", wind.ID, ctx)
	defer doneTurn()
	unqueue()
	ctx = s.interactiveWindCtx(s.withWindSteerKey(withLinkBase(ctx, r), "wind", wind.ID))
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
	if tema, ok := learnRequest(msg); ok && !req.Continue {
		reply := s.startLearnFromChat(wind, tema)
		history := append(append([]llm.Message(nil), base...),
			llm.Message{Role: "user", Content: msg, Ts: time.Now().Unix()},
			llm.Message{Role: "assistant", Content: reply, Ts: time.Now().Unix()})
		history, err := s.commitWindTurn(wind, hist, gotGen, history)
		if err != nil {
			fail(http.StatusInternalServerError, "no s'ha pogut desar la conversa")
			return
		}
		emit("done", map[string]any{"reply": reply, "wind": wind.ID, "parcial": false, "history": petHistoryJSON(history), "learning": tema})
		return
	}

	emit("phase", map[string]string{"phase": "thinking"})
	emit("activity", windActivity{Phase: "preparing"})
	tornTexte := &tornText{}
	turnStart := time.Now()
	// Fins que es desa, el teu missatge el veu qui llegeixi el fil a mig torn (winds_inflight.go).
	var progress *windInflight
	if !req.Continue || len(previous) == 0 {
		var end func()
		progress, end = trackWindTurn(historyKey(s, "wind", hist.name), llm.Message{Role: "user", Content: msg, Ts: turnStart.Unix()}, steerKey)
		defer end()
	}
	// El que faci al navegador torna al fil amb la resposta (captures).
	turnShots := &tools.TurnShots{}
	ctx = tools.WithTurnShots(ctx, turnShots)
	// I les eines que ha cridat, plegades damunt la resposta (winds_work.go).
	turnWork := newWindWork()
	ctx = withWindWork(ctx, turnWork)
	consults := &windConsults{}
	ctx = withWindConsults(ctx, consults)
	isContinue := req.Continue && len(previous) > 0
	s.mu.Lock()
	_, logRole := s.windRoleRef()
	s.mu.Unlock()
	if picked != nil {
		logRole = picked.role
	}
	tl := startTurnLog("wind", wind.ID, logRole)
	ctx = tl.withUsage(ctx)
	var res exploracio
	var err error
	// Torn de feina: és un encàrrec que es desa a cada pas i, si no hi cap,
	// continua en segon pla (winds_encarrec.go).
	var enc *windEncarrec
	var encLive *encarrecLive
	lateLeg := -1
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
		case "phase":
			tornTexte.fita()
			emit("phase", map[string]string{"phase": streamPhase(text)})
		default:
			forwardWindAsk(emit, kind, text)
		}
	}
	if isContinue {
		s.mu.Lock()
		p, role := s.windRoleRef()
		s.mu.Unlock()
		if picked != nil {
			p, role = picked.p, picked.role
		}
		messages := windContinueHistory(s, wind, previous)
		if stream {
			res, err = s.runReadOnlyLoopForRoleStream(withWindTrace(ctx), "", windTurnSteps, p, role, emitTokens, messages)
		} else {
			res, err = s.runReadOnlyLoopForRole(ctx, "", windTurnSteps, p, role, messages)
		}
	} else {
		blocks := windChatSystemBlocks(s, wind, msg, previous)
		sysBlocks, convCtx := splitWindContext(blocks)
		system := joinPromptBlocks(sysBlocks)
		recordPromptStats(wind.ID, sysBlocks)
		brief := windBriefFromSystem(joinPromptBlocks(blocks), previous, msg)
		prompt := windTurnMessagesCtx(system, convCtx, previous, msg, turnStart)
		if !req.Tempesta && intent != "review" && windWantsEncarrec(intent, msg) {
			if n := len(prompt); n > 0 && prompt[n-1].Role == "user" {
				prompt[n-1].Content += encarrecBrief(s.cfg.Lang() == "ca")
			}
			enc = s.newWindEncarrec(ctx, wind, hist.name, encarrecGoal(msg, previous), prompt)
			ctx = withWindEncarrec(ctx, enc)
			encLive = encarrecLiveFor(enc.id())
			defer encLive.endLeg(encLive.startLeg(0))
		} else if !req.Tempesta && intent != "review" {
			// No semblava una feina, però si omple les rondes es fa encàrrec
			// (plan.go) i el torn passa a segon pla en lloc de tancar a mitges.
			ctx = withWindEscalate(ctx, func(h []llm.Message) *windEncarrec {
				enc = s.newWindEncarrec(ctx, wind, hist.name, encarrecGoal(msg, previous), h)
				if picked != nil {
					// La feina continua en segon pla amb el model triat.
					enc.update(func(r *windEncarrecRec) { r.Model = strings.TrimSpace(req.Model) })
				}
				encLive = encarrecLiveFor(enc.id())
				lateLeg = encLive.startLeg(0)
				return enc
			})
		}
		ctx = withWindPrompt(agent.WithSkillsDirs(ctx, s.windSkillsDir(wind.ID)), prompt)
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
			res, err = s.windTempesta(ctx, wind, joinPromptBlocks(blocks), previous, msg, func(kind, text string) {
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
	if lateLeg >= 0 {
		defer encLive.endLeg(lateLeg)
	}
	tl.finish(err, tornAturat(err), res.parcial, &res.temps)
	// L'encàrrec no hi ha cabut (rondes o temps esgotats amb feina a mitges):
	// continua en segon pla des de l'últim punt desat.
	deadline := errors.Is(ctx.Err(), context.DeadlineExceeded)
	handoff := enc != nil && !tornAturat(err) && !errors.Is(err, errWindParked) &&
		(res.esgotat || (deadline && (err != nil || res.parcial)) || (err == nil && res.parcial && motiuPassatger(res.motiu)) ||
			// Vol acabar sense haver provat el que ha canviat: continua fins que ho provi.
			(err == nil && !res.parcial && enc.needsCheck(res.hist, res.text)))
	if handoff {
		err = nil
	} else if enc != nil && !errors.Is(err, errWindParked) {
		defer enc.forget()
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
				r.State, r.Committed = encWaiting, true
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
			history = append(history, llm.Message{Role: "user", Content: msg, Ts: turnStart.Unix()})
		}
		for _, n := range tornTexte.narracions(reply) {
			history = append(history, llm.Message{Role: "assistant", Content: n, Ts: time.Now().Unix()})
		}
		history = append(history, windSteerTaken(steerKey)...)
		history = append(history, llm.Message{Role: "assistant", Content: reply, Ts: time.Now().Unix(), ID: msgID, Shots: s.turnShotsFor(turnShots), Work: turnWork.message()})
		history, err = s.commitWindTurn(wind, hist, gotGen, history)
		if err != nil {
			fail(http.StatusInternalServerError, "no s'ha pogut desar la conversa")
			return
		}
		s.noteParkedDecision(parked.ID, msgID)
		steerLeft()
		emit("done", map[string]any{"reply": reply, "wind": wind.ID, "parcial": false, "history": petHistoryJSON(history),
			"waiting": map[string]any{"id": parked.ID, "runId": parked.RunID, "messageId": msgID}})
		return
	}
	if err != nil {
		// El teu missatge i el que ja havia escrit es queden al fil (i, si ha
		// fallat, l'avís): abans es perdia tot en recarregar.
		note := ""
		if !tornAturat(err) {
			note = s.windTurnFailedNote(err)
		}
		if failed := windFailedTurnHistory(base, msg, isContinue, turnStart, tornTexte.narracions(""), windSteerTaken(steerKey), note); len(failed) > len(base) {
			if _, cerr := s.commitWindTurn(wind, hist, gotGen, failed); cerr != nil {
				log.Printf("vents xat %s: no s'ha pogut desar el torn fallat: %v", wind.ID, cerr)
			}
		}
		if tornAturat(err) {
			emit("error", map[string]any{"error": "aturat", "cancelat": true})
			return
		}
		steerLeft()
		fail(http.StatusBadGateway, redactError(err))
		return
	}
	log.Printf("vents xat %s: %.1fs (%s)", wind.ID, time.Since(turnStart).Seconds(), res.temps)
	reply := stripQuoteTrim(res.text)
	if handoff {
		enc.update(func(r *windEncarrecRec) {
			r.Steps += res.temps.passos
			r.Active += max(time.Since(turnStart)-encLive.waitedNow(), 0)
			r.Legs++
		})
		reply = s.encarrecHandoff(enc)
	} else if enc != nil && !res.parcial {
		// Ha acabat en directe: el que ha construït i no ha enviat, també.
		reply += s.encarrecDeliver(ctx, enc, wind.ID, reply)
	}
	// Torn mort a mitges (proveïdor caigut després d'un pas bo): el
	// resum mecànic no és una resposta del vent. Una frase curta i
	// accionable, en la seva llengua, sense adreces internes.
	if err == nil && res.parcial && esRespostaMecanica(reply) {
		reply = fraseTornAturat(res.motiu, s.cfg.Lang())
	}
	// La resposta tal com l'ha escrit el vent: la narració es compara amb
	// aquesta. Després de posar-hi fotos o targetes el text ja no és igual, i
	// la resposta sencera es desava dues vegades (una sense foto i una amb).
	written := reply
	reply = s.windSubjectPhoto(msg, s.windCardImages(reply))
	reply += s.windDocLinks(turnStart, reply)
	reply += s.windWebCards(turnStart, reply, res.hist)
	if deepSkipped {
		reply += "\n\n_" + s.tr("«A fons» és per investigar; això ho he fet en mode normal.", "«Deep» is for research; I did this one in normal mode.") + "_"
	}
	history := append([]llm.Message(nil), base...)
	if !isContinue {
		history = append(history, llm.Message{Role: "user", Content: msg, Ts: turnStart.Unix()})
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
		history = append(history, llm.Message{Role: "assistant", Content: n, Ts: time.Now().Unix()})
	}
	// El que has escrit mentre treballava, abans de la resposta que ja ho té en compte.
	history = append(history, windSteerTaken(steerKey)...)
	history = append(history, consults.taken()...)
	replyID := newMessageID()
	history = append(history, llm.Message{Role: "assistant", Content: reply, Ts: time.Now().Unix(), ID: replyID, Shots: s.turnShotsFor(turnShots), Work: turnWork.message()})
	history, err = s.commitWindTurn(wind, hist, gotGen, history)
	if err != nil {
		fail(http.StatusInternalServerError, "no s'ha pogut desar la conversa")
		return
	}
	// Has tancat l'app mentre treballava: que soni igualment (winds_absent.go).
	// «Segueixo en segon pla» no és la resposta: l'avís, el que s'aprèn i les
	// propostes arriben amb la de veritat, quan l'encàrrec acabi.
	if !handoff {
		s.noteReplyIfAway(r, wind, replySource, replyID, reply)
		s.startWindLearn(wind, msg, reply)
		s.startWindMemoryLearnInThread(wind, msg, reply, hist)
		s.startWindOffer(wind, msg, reply)
		s.startWindLessons(wind, msg, reply, res.hist)
	}
	steerLeft()
	done := map[string]any{"reply": reply, "wind": wind.ID, "parcial": res.parcial && !handoff, "history": petHistoryJSON(history), "actions": s.turnActionsSince(wind.ID, turnStart)}
	if handoff {
		done["background"] = map[string]any{"id": enc.id(), "state": encRunning}
	}
	emit("done", done)
}

// windTurnToEncarrec: un missatge al vent mentre fa un encàrrec en segon pla.
// Al mateix fil, li arriba com a steer i queda desat amb un «apuntat»; a un
// altre fil, es diu que està ocupat (un torn nou aturaria l'encàrrec).
func (s *Server) windTurnToEncarrec(e *windEncarrec, wind companion.Wind, hist *windHistoryEntry, msg string, emit func(string, any), fail func(int, string)) {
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
	ack := s.tr("Apuntat: ho tinc en compte en l'encàrrec que estic fent. T'aviso quan acabi.",
		"Noted: I'll take it into account in the task I'm working on. I'll let you know when it's done.")
	now := time.Now().Unix()
	if err := s.appendWindThread(wind, hist,
		llm.Message{Role: "user", Content: msg, Ts: now, ID: newMessageID()},
		llm.Message{Role: "assistant", Content: ack, Ts: now, ID: newMessageID()}); err != nil {
		fail(http.StatusInternalServerError, "no s'ha pogut desar la conversa")
		return
	}
	if !windSteerQueue(turnKey{scope: s.sessDir(), kind: "wind", id: wind.ID}, msg, false) {
		e.addPending(msg)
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
			http.Error(w, err.Error(), http.StatusBadRequest)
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
			fail(http.StatusInternalServerError, "no s'ha pogut desar la conversa")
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
	turnCtx, doneTurn := s.beginWindTurn("rotllana", rot.ID, context.Background())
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
	parallelVoices := len(speakers) >= 2 && !isContinue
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
				ctx = agent.WithSkillsDirs(ctx, s.windSkillsDir(sp.ID))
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
					if p, role, ok := s.sideRoleRef(); ok {
						s.mu.Lock()
						cfg, client := s.cfg, s.client
						s.mu.Unlock()
						msgs := []llm.Message{{Role: "system", Content: system}}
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
				fail(http.StatusInternalServerError, "no s'ha pogut desar la conversa")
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
		writes := si == 0 && intent != "review"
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
		ctx = veuLog.withUsage(ctx)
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
			ctx = agent.WithSkillsDirs(ctx, s.windSkillsDir(sp.ID))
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
			p, role, ok2 := s.sideRoleRef()
			if !ok2 {
				lastErr = errors.New("no side role available")
				failed = append(failed, sp.Name)
				continue
			}
			s.mu.Lock()
			cfg, client := s.cfg, s.client
			s.mu.Unlock()
			msgs := []llm.Message{{Role: "system", Content: system}}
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
		reply += s.windWebCards(tVeu, reply, res.hist)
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
			fail(http.StatusInternalServerError, "no s'ha pogut desar la conversa")
			return
		}
		conversation = commitRotllana(conversation)
		tempsVeus = append(tempsVeus, fmt.Sprintf("%s %.1fs (%s)", sp.Name, time.Since(tVeu).Seconds(), res.temps))
		if stream {
			emit("reply", map[string]any{"wind": sp.ID, "history": s.rotllanaHistoryJSON(conversation)})
		}
	}
	if !parallelVoices && len(veus) >= 2 && !parcial && lastErr == nil && !isContinue && rotllanaVolDebat(msg) {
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
					ctx = agent.WithSkillsDirs(ctx, s.windSkillsDir(sp.ID))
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
			fail(http.StatusBadGateway, redactError(lastErr))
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
