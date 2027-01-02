package web

import (
	"context"
	"gregal/internal/companion"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"gregal/internal/llm"
	"gregal/internal/team"
)

// Deliberately conservative: conversational questions and general requests must
// not unexpectedly start an autonomous code-writing pipeline.
var crewCodeAction = regexp.MustCompile(`(?i)(?:^|[^\pL])(implementa|implementar|implement|implementi|programa|programar|program|build|desenvolupa|desenvolupar|develop|crea|crear|creï|creïs|creïu|creeu|creis|create|afegeix|afegiu|añade|add|arregla|fix|modifica|modify|refactoritza|refactoritzaci[oó]|refactoriza|refactorización|refactor|refactoring|mou|moveu|move|mueve|reanomena|rename|renombra|migra|migrate|fes|feu|haz|haced|make)(?:$|[^\pL])`)
var crewCodeObject = regexp.MustCompile(`(?i)(?:^|[^\pL])(codi|código|codigo|code|software|app|aplicaci[oó]|aplicación|aplicacion|application|programa|program|python|kotlin|golang|website|web|p[aà]gina|page|joc|juego|game|projecte|proyecto|project|fitxer|archivo|file|script|api|servidor|server|bug|error|test|prova|funci[oó]|función|funcion|function|component|bot|m[oò]dul|módulo|modulo|module|paquet|paquete|package|classe|clase|class|biblioteca|llibreria|library|endpoint|repo|repositori|repository)(?:$|[^\pL])`)
var crewCodeNegation = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:(?:no\s+(?:vull|volem|quiero|queremos)|(?:do\s+not|don't|dont)\s+ever)(?:$|[^\pL])|(?:no|not|never|don't|dont|evita|evitar)\s+(?:cre\pL*|crear|escri\pL*|escrib\pL*|write|writ\pL*|modifi\pL*|modify|modific\pL*|canvi\pL*|edit\pL*|implement\pL*|program\pL*|build|constru\pL*|gener\pL*|afegeix\pL*|afeg\pL*|añad\pL*|add|facis|feu|fes)(?:$|[^\pL]))`)
var crewExplanation = regexp.MustCompile(`(?i)\b(?:explain|describe|what does|what do|what is the meaning|what does .* mean|què vol dir|que vol dir|com s'interpreta|how to implement|how would you implement)\b`)
var crewQuotedCode = regexp.MustCompile("[\\\"“”‘’].*[\\\"“”‘’]")
var crewEmbeddedNegation = regexp.MustCompile(`(?i)\b(?:not asking|not requesting|don't want|do not want|no estic demanant|no vull que)\b`)
var crewQuestion = regexp.MustCompile(`(?i)^(?:(?:ara|ahora|now)\s+)?(com|cómo|como|how|què|que|qué|what|why|per què|por qué|when|which|explain|explica|describe|descriu|planifica|plan)(?:$|[^\pL])`)
var crewReview = regexp.MustCompile(`(?i)^(revisa|reviseu|review|audita|auditeu|audit|inspecciona|inspect)(?:$|[^\pL])`)

func crewChatBusyFor(s *Server, id string) bool {
	if v, ok := crewJobs.Load(crewRegistryKey(s, id)); ok {
		switch v.(*crewJob).get() {
		case "discussing", "working", "waiting":
			return true
		}
	}
	return false
}

// crewBusyMessage és el text del 409 quan la colla ja treballa: la UI del
// mòbil mostra el text del servidor tal qual, així que surt en l'idioma del
// servidor, no en anglès.
func (s *Server) crewBusyMessage() string {
	if s.cfg.Lang() == "ca" {
		return "La colla ja està treballant en aquest fil; espera que acabi o atura-la."
	}
	return "The crew is already working in this thread; wait for it to finish or stop it."
}

// A filename, path or URL can contain imperative verbs. Only inspect prose
// for positive action cues. Keep the original text for objects, restrictions,
// negation and the actual request sent to the model.
var actionReference = regexp.MustCompile(`(?i)(?:[a-z][a-z0-9+.-]*://[^\s]*[^\s.,;!?]|[\pL\pN_-]*(?:[./\\][\pL\pN_-]+)+)`)

func actionProse(msg string) string {
	return actionReference.ReplaceAllString(msg, "reference")
}

func (s *Server) crewChatAllowed(msg string) bool {
	m := strings.TrimLeft(strings.ToLower(strings.TrimSpace(msg)), "¿")
	if strings.HasPrefix(m, "?") || crewQuestion.MatchString(m) || crewCodeNegation.MatchString(m) || crewExplanation.MatchString(m) || (crewQuotedCode.MatchString(m) && crewCodeAction.MatchString(m) && crewCodeObject.MatchString(m)) || (crewEmbeddedNegation.MatchString(m) && crewCodeAction.MatchString(m)) {
		return false
	}
	return crewCodeAction.MatchString(actionProse(m)) && crewCodeObject.MatchString(m)
}

// Una ordre a tot el grup («feu», «prepareu», «entre tots», «as a team») amb
// alguna cosa per lliurar també és feina de colla, encara que no sigui codi:
// un informe, un pla, una presentació. Només val als xats de grup; al xat
// d'un sol vent decideix crewChatIntent, que no canvia.
var crewGroupAction = regexp.MustCompile(`(?i)(?:^|[^\pL])(feu|prepareu|creeu|munteu|escriviu|redacteu|organitzeu|dissenyeu|elaboreu|construïu|investigueu|compareu|analitzeu|resoleu|acabeu|haced|preparad|cread|montad|escribid|redactad|organizad|diseñad|elaborad|construid|investigad|comparad|analizad|resolved|acabad)(?:-(?:me|nos|ho|lo|la|los|les|me'n|nos-en))?(?:$|[^\pL])`)
var crewTeamCue = regexp.MustCompile(`(?i)(?:^|[^\pL])(entre tots|entre totes|entre vosaltres|en equip|tots junts|plegats|repartiu-vos|reparteix-vos|repartiu la feina|dividiu-vos|poseu-vos d'acord|coordineu-vos|entre todos|entre vosotros|en equipo|repartíos|repartid el trabajo|as a team|work together|working together|together|between you|among you|split (?:up )?the work|divide the work|team up|all of you)(?:$|[^\pL])`)
var crewMakeAction = regexp.MustCompile(`(?i)(?:^|[^\pL])(prepara|prepare|escriu|write|redacta|draft|organitza|organise|organize|dissenya|design|elabora|investiga|research|compara|compare|analitza|analyse|analyze|resol|solve|acaba|finish|produce|deliver|put together|come up with)(?:$|[^\pL])`)
var crewDeliverable = regexp.MustCompile(`(?i)(?:^|[^\pL])(informe|document|doc|pla|presentaci[oó]|diapositives|guia|resum|estudi|comparativa|proposta|pressupost|llista|taula|full de c[aà]lcul|article|carta|manual|itinerari|viatge|men[uú]|calendari|horari|campanya|curs|dossier|an[aà]lisi|recerca|estrat[eè]gia|informe|documento|plan|presentación|guía|resumen|estudio|propuesta|presupuesto|lista|tabla|artículo|itinerario|viaje|calendario|campaña|curso|análisis|estrategia|report|slides|deck|guide|summary|study|comparison|proposal|budget|list|table|spreadsheet|letter|itinerary|trip|schedule|campaign|course|analysis|research|strategy|brief|essay)(?:$|[^\pL])`)

// crewGroupWork diu si un missatge dit a un grup és un encàrrec per a tots:
// la colla en parla, se'l reparteix i el porta fins al final.
func (s *Server) crewGroupWork(msg string) bool {
	if s.crewChatAllowed(msg) {
		return true
	}
	m := strings.TrimLeft(strings.ToLower(strings.TrimSpace(msg)), "¿")
	if strings.HasPrefix(m, "?") || strings.HasSuffix(m, "?") || crewQuestion.MatchString(m) || crewCodeNegation.MatchString(m) || crewExplanation.MatchString(m) || crewEmbeddedNegation.MatchString(m) || crewReview.MatchString(m) {
		return false
	}
	thing := crewDeliverable.MatchString(m) || crewCodeObject.MatchString(m)
	prose := actionProse(m)
	if crewGroupAction.MatchString(prose) && thing {
		return true
	}
	return crewTeamCue.MatchString(m) && thing && (crewCodeAction.MatchString(prose) || crewMakeAction.MatchString(prose) || crewGroupAction.MatchString(prose))
}

// A review alone must stay read-only. A follow-up like "review the text
// and correct the typo" can omit the project name. Require a separate,
// affirmative imperative, never just a word in quoted content or a question.
var reviewChange = regexp.MustCompile(`(?i)(?:[.!;]\s+|\s+(?:i|y|and|then|despr[eé]s|luego)\s+)(?:corregeix|corregiu|arregla|arregleu|elimina|elimineu|treu|treieu|substitueix|canvia|actualitza|modifica|edita|aplica|repara|corrige|sustituye|cambia|actualiza|fix|correct|remove|replace|update|edit|apply|repair)(?:$|[\s-])`)
var reviewOnly = regexp.MustCompile(`(?i)(?:nom[eé]s (?:de )?(?:lectura|revisa)|sense (?:fer |tocar|canviar|modificar|escriure|editar|canvis)|no (?:toquis|tocar|apliquis|arreglis|corregeixis|eliminis|treguis)|solo (?:lectura|revisa)|sin (?:cambios|modificar|editar)|read[ -]only|only review|review only|without (?:making|changing|editing)|no (?:edits|changes)|do not|don['’]t)`)

func (s *Server) crewChatIntent(msg string) string {
	msg = strings.TrimSpace(msg)
	if crewReview.MatchString(msg) {
		if !strings.ContainsAny(msg, "?¿") && !reviewOnly.MatchString(msg) && !crewCodeNegation.MatchString(msg) &&
			!crewEmbeddedNegation.MatchString(msg) && !crewExplanation.MatchString(msg) &&
			!strings.ContainsAny(msg, "\"`“”‘") && reviewChange.MatchString(actionProse(msg)) {
			return "work"
		}
		return "review"
	}
	if s.crewChatAllowed(msg) {
		return "work"
	}
	return "chat"
}

// The desktop uses this decision when preparing a new thread and proposing
// missing specialists. Existing threads route the actual turn directly.
func (s *Server) handleWindIntent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	if decodeSmall(w, r, &req) {
		writeJSON(w, map[string]string{"intent": s.crewChatIntent(req.Message)})
	}
}

// startCrewChat persists the user message once before launching. A single
// lock protects job reservation and the initial history append from duplicates.
func (s *Server) startCrewChat(rot Rotllana, msg string) (*crewJob, int, error) {
	reservation := crewReservationLock(s, rot.ID)
	reservation.Lock()
	defer reservation.Unlock()
	key := crewRegistryKey(s, rot.ID)
	if v, ok := crewJobs.Load(key); ok {
		switch v.(*crewJob).get() {
		case "discussing", "working", "waiting":
			return nil, 0, errConst("crew already running")
		}
	}
	if st, exists, stateErr := readCrewState(s, rot.ID); stateErr != nil {
		return nil, 0, stateErr
	} else if exists && crewStateIsStale(s, rot.ID, st) {
		// Una colla que ja ha acabat (fallada, feta o aturada) i no espera cap
		// resposta però ha deixat l'estat al disc (un error en desar) no pot
		// bloquejar el fil per sempre: reiniciar no ho arreglava, perquè la
		// recuperació només reprèn colles interrompudes.
		if err := removeCrewRunState(s, rot.ID); err != nil {
			return nil, 0, err
		}
	} else if exists {
		return nil, 0, errConst("crew state needs recovery")
	}
	hist := rotllanaHistory(s, rot.ID)
	hist.mu.Lock()
	start := len(hist.messages)
	messages := append(append([]llm.Message(nil), hist.messages...), llm.Message{Role: "user", Content: msg, Ts: time.Now().Unix()})
	err := saveRotllanaHistory(s, rot.ID, messages)
	if err == nil {
		hist.messages = podaHistorialVent(messages)
	}
	hist.mu.Unlock()
	if err != nil {
		return nil, 0, err
	}
	job := &crewJob{path: crewJobPath(s, rot.ID)}
	clearCrewRun(s, rot.ID)
	if err := job.set("discussing"); err != nil {
		return nil, 0, err
	}
	crewJobs.Store(key, job)
	ctx, cancel := context.WithTimeout(context.Background(), teamRunTimeout+15*time.Minute)
	ctx, doneTurn := s.beginWindTurn("rotllana", rot.ID, ctx)
	goBackground(func() {
		defer cancel()
		defer doneTurn()
		// La colla parla l'idioma del missatge, no el de la configuració: un
		// encàrrec en català rebia l'informe en anglès.
		ca := crewSpeaksCatalan(msg, s.cfg.Lang())
		s.runCrewContext(ctx, rot, msg, ca, job)
	})
	return job, start + 1, nil
}

// Publish only a real completed node's text, attributed to its actual wind.
// Review output is the deliverable; only Message contains reviewer feedback.
func (s *Server) crewPublishNode(rot Rotllana, flow team.FlowSpec, e team.Event) error {
	if e.Type != "completed" {
		return nil
	}
	for _, node := range flow.Nodes {
		if node.ID != e.Agent || node.Wind == "" {
			continue
		}
		for _, wind := range s.rotMembersOf(rot) {
			if wind.ID != node.Wind {
				continue
			}
			text := strings.TrimSpace(e.Output)
			if node.Mode == "review" {
				text = strings.TrimSpace(e.Message)
				// An invalid verdict is not the reviewer's words: do not publish
				// it as a review message; crewWork reports the incomplete review.
				if e.ReviewInvalid {
					return nil
				}
				// Do not expose a structured verdict as a chat message.
				if firstJSONObject(text) != "" {
					return nil
				}
			}
			if text == "" {
				return nil
			}
			return s.crewSayKind(rot, wind, "debate", oneLineKeepBreaks(text, 3000))
		}
	}
	return nil
}

// Serve actual saved crew messages, not synthesized speaker responses. The
// history mutex is held only while taking snapshots, never during the run.
func (s *Server) crewChat(w http.ResponseWriter, r *http.Request, rot Rotllana, msg string, stream bool) {
	job, next, err := s.startCrewChat(rot, msg)
	if err != nil {
		log.Printf("crew chat start rotllana=%s: %s", rot.ID, redactError(err))
		status, text := http.StatusInternalServerError, "Could not start the crew because its conversation could not be saved."
		if s.cfg.Lang() == "ca" {
			text = "No s'ha pogut iniciar la colla perquè no s'ha pogut desar la conversa."
		}
		if err.Error() == "crew already running" {
			status, text = http.StatusConflict, s.crewBusyMessage()
		}
		if err.Error() == "crew state needs recovery" {
			status = http.StatusConflict
			text = "This crew has a pending recovery; restart the server to finish it first."
			if s.cfg.Lang() == "ca" {
				text = "Aquesta colla té una recuperació pendent; reinicia el servidor per acabar-la."
			}
		}
		http.Error(w, text, status)
		return
	}
	s.followCrewJob(w, r, rot, job, next, stream)
}

// followCrewJob acompanya una colla en marxa fins que acaba, s'atura o torna a
// preguntar: emet cada missatge nou i, al final, l'historial. També ho fa quan
// una resposta reprèn una colla que esperava (abans aquell flux es tancava de
// seguida i la colla treballava sense que l'app en veiés res).
func (s *Server) followCrewJob(w http.ResponseWriter, r *http.Request, rot Rotllana, job *crewJob, next int, stream bool) {
	var emit func(string, any)
	if stream {
		var stop func()
		emit, stop = windSSE(w, r.Context(), windPingInterval)
		defer stop()
		emit("phase", map[string]string{"phase": "thinking"})
	}
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	agentsVer := 0
	for {
		step := job.get()
		history := s.crewHistory(rot)
		if emit != nil {
			// Qui fa què ara mateix, cada cop que canvia.
			if agents, ver := job.agentsShown(); ver != agentsVer {
				agentsVer = ver
				if len(agents) > 0 {
					emit("tempesta", map[string]any{"agents": agents})
				}
			}
			for next < len(history) {
				m := history[next]
				next++
				if m.Role != "assistant" || m.SpeakerID == "" {
					continue
				}
				text := strings.TrimPrefix(m.Content, m.SpeakerName+": ")
				emit("phase", map[string]string{"phase": "speaker:" + m.SpeakerID})
				emit("token", map[string]string{"token": text})
			}
		}
		switch step {
		case "done", "failed", "cancelled", "waiting":
			history = s.crewHistory(rot)
			result := map[string]any{"reply": map[string]string{"wind": "", "text": ""}, "silenci": true, "history": s.rotllanaHistoryJSON(history)}
			if emit != nil {
				emit("done", result)
			} else {
				writeJSON(w, result)
			}
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

// crewSpeaksCatalan: l'idioma de l'encàrrec si es pot saber; si no, el de
// la configuració.
func crewSpeaksCatalan(msg, cfgLang string) bool {
	if l := companion.DetectLang(msg); l != "" {
		return l == "ca"
	}
	return cfgLang == "ca"
}

// crewStateIsStale: l'estat desat és d'una colla acabada que ningú no reprendrà.
func crewStateIsStale(s *Server, rotID string, st *crewState) bool {
	if st == nil || st.Waiting || strings.TrimSpace(st.PendingResult) != "" {
		return false
	}
	switch crewStepDesat(s, rotID) {
	case "failed", "done", "cancelled":
		return true
	}
	return false
}
