package web

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

// Lliçons de feina: el que un vent aprèn fent.
//
// El cervell (windbrain_web.go) només desa fets del tema amb font citada, i
// l'estudi (winds_expert.go) es fa un cop. Però el que fa bo un especialista
// és el que passa a la feina: quina ordre funciona en aquest servidor, quin
// error ha sortit i com s'ha resolt, quin pas no es pot saltar. Després de
// cada torn amb eines, una crida petita al model lateral llegeix el rastre
// (eines, errors, resultat) i escriu 0-3 lliçons noves al coneixement
// `llicons-de-feina` del vent. Les últimes van directament al prompt dels
// torns següents (no cal que el vent obri la skill per seguir-les).

const (
	windLessonsSkill   = "llicons-de-feina"
	windLessonsMax     = 40
	windLessonsInBrief = 12
)

var windLessonsMu sync.Map // windID → *sync.Mutex

func windLessonsLock(id string) *sync.Mutex {
	m, _ := windLessonsMu.LoadOrStore(id, &sync.Mutex{})
	return m.(*sync.Mutex)
}

// windLessons torna les lliçons desades (línies «- …»), les més noves al final.
func (s *Server) windLessons(windID string) []string {
	for _, sk := range s.windSkills(windID) {
		if sk.Nom == windLessonsSkill {
			return lessonLines(sk.Cos)
		}
	}
	return nil
}

func lessonLines(body string) []string {
	var out []string
	for _, l := range strings.Split(body, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "- ") && len(l) > 4 && !staleRemindLesson(l) && !blockedToolLesson(l) && !extraCheckLesson(l) && !workaroundLesson(l) {
			out = append(out, l)
		}
	}
	return out
}

// windLessonsBrief va al prompt del torn: les últimes lliçons, per seguir-les.
func (s *Server) windLessonsBrief(windID string, request ...string) string {
	ls := relevantLessons(s.windLessons(windID), strings.Join(request, " "))
	if len(ls) == 0 {
		return ""
	}
	return "\n\nLESSONS FROM YOUR PAST JOBS ON THIS SERVER (hints only; current configuration, permissions and user instructions take precedence):\n" + strings.Join(ls, "\n")
}

var lessonTopics = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(cloudflared?|tunnels?|túnels?|túnel|dns)\b`),
	regexp.MustCompile(`(?i)/share/|\b(publish|deploy|publica\w*|desplega\w*|webs?|websites?)\b`),
	regexp.MustCompile(`(?i)\b(android|apk|gradle|kotlin|adb)\b`),
	regexp.MustCompile(`(?i)\b(npm|pnpm|yarn|node|vite|react)\b`),
	regexp.MustCompile(`(?i)\b(python3?|pip3?|venv|pytest)\b`),
}

// Keep the same prompt budget. Rescue at most three older lessons, newest
// matches first, without changing their order or the stored playbook.
func relevantLessons(lines []string, request string) []string {
	if len(lines) <= windLessonsInBrief {
		return lines
	}
	cut := len(lines) - windLessonsInBrief
	var active []*regexp.Regexp
	for _, topic := range lessonTopics {
		if topic.MatchString(request) {
			active = append(active, topic)
		}
	}
	if len(active) == 0 {
		return lines[cut:]
	}
	matches := func(line string) bool {
		for _, topic := range active {
			if topic.MatchString(line) {
				return true
			}
		}
		return false
	}
	recent := append([]string(nil), lines[cut:]...)
	var older []string
	for i := cut - 1; i >= 0 && len(older) < 3; i-- {
		if !matches(lines[i]) {
			continue
		}
		for j, line := range recent {
			if !matches(line) {
				recent = append(recent[:j], recent[j+1:]...)
				older = append([]string{lines[i]}, older...)
				break
			}
		}
	}
	return append(older, recent...)
}

// addWindLessons afegeix lliçons noves (sense repetides) i en guarda les
// últimes windLessonsMax.
func (s *Server) addWindLessons(windID string, nous []string) (int, error) {
	mu := windLessonsLock(windID)
	mu.Lock()
	defer mu.Unlock()
	have := s.windLessons(windID)
	seen := map[string]bool{}
	for _, l := range have {
		seen[lessonKey(l)] = true
	}
	added := 0
	for _, l := range nous {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "- ") {
			l = "- " + strings.TrimLeft(l, "-*• ")
		}
		if len([]rune(l)) > 260 || len(l) < 8 || blockedToolLesson(l) || extraCheckLesson(l) || workaroundLesson(l) {
			continue
		}
		k := lessonKey(l)
		if seen[k] {
			continue
		}
		seen[k] = true
		have = append(have, l)
		added++
	}
	if added == 0 {
		return 0, nil
	}
	if len(have) > windLessonsMax {
		have = have[len(have)-windLessonsMax:]
	}
	err := s.saveWindSkill(windID, skills.Skill{
		Nom:        windLessonsSkill,
		Titol:      "Lliçons de feina",
		Descripcio: "Lessons from my past jobs on this server: commands that work here, errors I hit and how I fixed them. Read before building.",
		Cos:        "# Lliçons de feina\n\n" + strings.Join(have, "\n"),
	})
	return added, err
}

func lessonKey(l string) string {
	return strings.Join(paraulesDe(strings.TrimPrefix(l, "- ")), " ")
}

// lessonTrace resumeix el rastre d'eines d'un torn: què s'ha cridat, què ha
// fallat i què ha funcionat. Buit si el torn no ha fet servir eines.
func lessonTrace(hist []llm.Message) string {
	args := map[string]string{}
	var lines []string
	for _, m := range hist {
		if m.Role == "assistant" {
			for _, c := range m.ToolCalls {
				args[c.ID] = c.Function.Name + " " + compactArgs(c.Function.Arguments)
			}
			continue
		}
		if m.Role != "tool" {
			continue
		}
		call := args[m.ToolCallID]
		if call == "" {
			call = m.Name
		}
		out := strings.TrimSpace(m.Content)
		mark := "ok"
		low := strings.ToLower(out)
		if strings.HasPrefix(out, "ERROR") || strings.Contains(low, "requires approval") || strings.Contains(low, "denied") || strings.Contains(low, "denegat") || strings.Contains(low, "exit status") || strings.Contains(low, "not found") || strings.Contains(low, "traceback") || strings.Contains(low, "error:") {
			mark = "FAILED"
		}
		lines = append(lines, fmt.Sprintf("[%s] %s → %s", mark, cut(call, 200), cut(strings.ReplaceAll(out, "\n", " ⏎ "), 260)))
	}
	if len(lines) == 0 {
		return ""
	}
	if len(lines) > 28 {
		lines = append(lines[:6], lines[len(lines)-22:]...)
	}
	return strings.Join(lines, "\n")
}

func compactArgs(raw string) string {
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return cut(raw, 160)
	}
	// El contingut sencer d'un fitxer no ensenya res: només on.
	delete(m, "content")
	delete(m, "patch")
	delete(m, "new_string")
	delete(m, "old_string")
	b, _ := json.Marshal(m)
	return string(b)
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// startWindLessons aprèn del torn en segon pla (mai no fa fallar el xat).
func (s *Server) startWindLessons(w companion.Wind, task, reply string, hist []llm.Message) {
	trace := lessonTrace(hist)
	if trace == "" {
		return
	}
	goBackground(func() { s.windLessonsLearn(w, task, reply, trace) })
}

// windLessonsLoop és la crida al model lateral; els tests la substitueixen.
var windLessonsLoop = func(s *Server, ctx context.Context, msgs []llm.Message) (string, error) {
	p, role, ok := s.sideRoleRef()
	if !ok {
		return "", fmt.Errorf("no side model")
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	return windLearnLoop(s, ctx, client, cfg, p, role, msgs)
}

func (s *Server) windLessonsLearn(w companion.Wind, task, reply, trace string) {
	defer func() { _ = recover() }()
	known := s.windLessons(w.ID)
	var b strings.Builder
	b.WriteString("You keep the work playbook of " + w.Name + ", a specialist helper whose trade is: " + w.Role + ".\n")
	b.WriteString("Below is the trace of a job it just did on this server (tool calls, what failed, what worked) and its final answer.\n")
	b.WriteString("Write 0-3 NEW lessons that will make the next similar job faster or avoid a repeated error: facts about this environment (which commands and tools exist and work here, which commands are blocked and the alternative that worked; never that web_search, web_fetch, web_images or image are blocked or disabled: a failure or a research-budget cut there is temporary), fixes to errors that happened, steps that proved necessary, patterns that worked well.\n")
	b.WriteString("Rules: each lesson is ONE line starting with '- ', imperative and concrete (a command, a flag, a file name), at most 200 characters, in the user's language (Catalan if unsure). Nothing specific to this one project's content. Never a lesson that adds checking steps (re-reading or grepping a file after write/edit/patch, a second verification pass, a separate script to validate the output): the tools already say whether they worked, and every extra check makes every later job slower. Never a lesson that works around a tool error or a cut-off answer (calling a blocked tool again, writing a file in pieces with cat >> so it is not cut): the system handles those itself. Lessons that save steps are the valuable ones. No lesson that repeats a known one. If there is nothing new worth keeping, reply exactly NONE.\n")
	if len(known) > 0 {
		b.WriteString("\nKnown lessons (do NOT repeat):\n" + strings.Join(known, "\n") + "\n")
	}
	b.WriteString("\nTask: " + cut(task, 600) + "\n\nTrace:\n" + trace + "\n\nFinal answer: " + cut(reply, 800))
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// Com la memòria i el coneixement: sense raonar i com a crida lateral. Amb
	// Qwen a halogen arribava a 3.900 tokens de pensament (80 s) per triar 0-3
	// línies, al slot de la conversa, i el missatge següent esperava al darrere.
	out, err := windLessonsLoop(s, backgroundModelCtx(ctx), []llm.Message{{Role: "user", Content: b.String()}})
	if err != nil || strings.Contains(strings.ToUpper(out), "NONE") && !strings.Contains(out, "\n- ") && !strings.HasPrefix(strings.TrimSpace(out), "- ") {
		return
	}
	var nous []string
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "- ") {
			nous = append(nous, l)
			if len(nous) == 3 {
				break
			}
		}
	}
	_, _ = s.addWindLessons(w.ID, nous)
}

// extraCheckLesson: una lliçó que afegeix comprovacions a cada feina («verifica
// el patch amb grep», «fes una segona passada amb un script separat»). El
// model lateral les apuntava com a «passos que han funcionat» i el vent les
// seguia totes: una web de cafeteria acabava amb grep després de cada edició
// i una bateria de tests amb jsdom, el doble de passos que un altre agent amb
// el mateix model. Les eines ja diuen si han anat bé.
func extraCheckLesson(line string) bool {
	l := strings.ToLower(line)
	check := false
	for _, w := range []string{"verific", "comprov", "valida", "revisa", "confirm", "verify", "check", "double-check"} {
		if strings.Contains(l, w) {
			check = true
			break
		}
	}
	if !check {
		return false
	}
	for _, how := range []string{"grep", "segona passada", "second pass", "script separat", "separate script", "un altre script", "another script", "jsdom", "puppeteer", "playwright", "torna a llegir", "rellegeix", "re-read", "read it again", "node -e", "python -c"} {
		if strings.Contains(l, how) {
			return true
		}
	}
	return false
}

// staleRemindLesson: abans de la v1.55 la política de la sessió denegava
// l'eina remind («eina desconeguda») i els vents en van aprendre que no
// existia o que els avisos s'havien de fer amb el calendari (que només
// llegeix). Aquelles lliçons ja són falses i els treien la capacitat d'avisar.
func staleRemindLesson(line string) bool {
	l := strings.ToLower(line)
	mentions := strings.Contains(l, "remind") || strings.Contains(l, "recordatori") || strings.Contains(l, "reminder") || strings.Contains(l, "avís") || strings.Contains(l, "avisos")
	if !mentions {
		return false
	}
	for _, bad := range []string{"desconeguda", "unknown", "no invoquis", "don't call", "do not call", "no existeix", "doesn't exist", "does not exist", "no està disponible", "not available", "calendar"} {
		if strings.Contains(l, bad) {
			return true
		}
	}
	return false
}

// blockedToolLesson: una lliçó que diu que una eina de recerca, d'imatges o
// el navegador està bloquejada, desactivada o no respon. Aquestes eines sempre
// hi són: si un dia van fallar, era un error de xarxa, el pressupost de
// recerca del torn o un Chrome que no arrencava. Un vent que es va apuntar
// «web_images està bloquejada» no tornava a buscar mai cap foto i feia webs
// amb SVG; un que es va apuntar «el navegador no respon» provava cada web amb
// jsdom encara que el navegador ja funcionés.
func blockedToolLesson(line string) bool {
	l := strings.ToLower(line)
	tool := false
	for _, t := range []string{"web_images", "web_search", "web_fetch", "cercador d'imatges", "cerca d'imatges", "image search", "`image`", "browser", "navegador"} {
		if strings.Contains(l, t) {
			tool = true
			break
		}
	}
	if !tool {
		return false
	}
	for _, bad := range []string{"bloquejad", "blocked", "desactivad", "disabled", "no està disponible", "not available", "no funciona", "doesn't work", "does not work", "no es pot fer servir", "unavailable", "no respon", "doesn't respond", "does not respond", "not responding", "sense navegador", "without a browser"} {
		if strings.Contains(l, bad) {
			return true
		}
	}
	return false
}

// workaroundLesson: una lliçó que esquiva una fallada de l'arnès d'un dia. «Si
// patch torna TOOL BLOCKED, torna-la a cridar» (eines diferides) o «escriu
// l'HTML llarg amb write i després cat >> per seccions, que no es talla»
// (respostes tallades pel límit de sortida del servidor). L'arnès ja ho
// resol, i la lliçó feia que cada web llarga costés cinc o sis passos més.
func workaroundLesson(line string) bool {
	l := strings.ToLower(line)
	if agent.AppPrefixWorkaround(l) {
		return true
	}
	for _, t := range []string{"tool blocked", "load this tool first", "load_tool"} {
		if strings.Contains(l, t) {
			return true
		}
	}
	cut := false
	for _, w := range []string{"trunc", "es talla", "tallat", "talla el", "cut off", "gets cut", "is cut"} {
		if strings.Contains(l, w) {
			cut = true
			break
		}
	}
	if !cut {
		return false
	}
	for _, how := range []string{"cat >>", ">>", "heredoc", "<< 'eof'", "<<'eof'", "<< eof", "<<eof", "per parts", "in parts", "in chunks", "a trossos", "per trossos", "append", "afegir seccions", "afegeix seccions", "afegir-hi"} {
		if strings.Contains(l, how) {
			return true
		}
	}
	return false
}
