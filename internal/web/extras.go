package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/events"
	"gregal/internal/llm"
	"gregal/internal/session"
)

// Rutes de subagents definits, preguntes al marge (/btw), resums de sessió
// (/recap) i memòria automàtica amb higiene. Viuen aquí per no engreixar
// serve.go: mux() només crida extraRoutes.

func (h *Hub) extraRoutes(handle func(string, http.HandlerFunc)) {
	handle("/api/agents/defined", h.route((*Server).handleAgentsDefined))
	handle("/api/btw", h.route((*Server).handleBtw))
	handle("/api/recap", h.route((*Server).handleRecap))
	handle("/api/memory/suggest", h.route((*Server).handleMemorySuggest))
	handle("/api/memory/tidy", h.route((*Server).handleMemoryTidy))
	handle("/api/memory/tidy/apply", h.route((*Server).handleMemoryTidyApply))
	handle("/api/companion/memory", h.route((*Server).handleCompanionMemory))
	handle("/api/companion/checkin", h.route((*Server).handleCompanionCheckinPet))
	handle("/api/companion/pets", h.route((*Server).handleCompanionPets))
	handle("/api/companion/chat", h.route((*Server).handleCompanionPetChat))
	handle("/api/winds/skill-starters", h.route((*Server).handleWindStarters))
	handle("/api/winds/skill-draft", h.route((*Server).handleSkillDraft))
	handle("/api/winds/import-skills", h.route((*Server).handleSkillImport))
	handle("/api/winds", h.route((*Server).handleWinds))
	handle("/api/winds/avatar-theme", h.route((*Server).handleWindsAvatarTheme))
	handle("/api/winds/photo", h.route((*Server).handleWindPhoto))
	handle("/api/winds/sessions", h.route((*Server).handleWindSessions))
	handle("/api/winds/threads", h.route((*Server).handleWindThreads))
	handle("/api/winds/avui", h.route((*Server).handleWindsAvui))
	handle("/api/winds/avui/settings", h.route((*Server).handleWindsAvuiSettings))
	handle("/api/winds/tidy", h.route((*Server).handleWindTidy))
	handle("/api/winds/local", h.route((*Server).handleWindsLocal))
	handle("/api/winds/local/locate", h.route((*Server).handleWindsLocalLocate))
	handle("/api/winds/local/try", h.route((*Server).handleWindsLocalTry))
	handle("/api/winds/calaix", h.route((*Server).handleWindsCalaix))
	handle("/api/winds/weather", h.route((*Server).handleWindsWeather))
	handle("/api/winds/weather/places", h.route((*Server).handleWindsWeatherPlaces))
	handle("/api/winds/session/open", h.route((*Server).handleWindSessionOpen))
	handle("/api/winds/chat", h.route((*Server).handleWindChat))
	handle("/api/winds/chat/stream", h.route((*Server).handleWindChatStream))
	handle("/api/winds/intent", h.route((*Server).handleWindIntent))
	handle("/api/winds/cancel", h.route((*Server).handleWindCancel))
	handle("/api/winds/profile", h.route((*Server).handleWindProfile))
	handle("/api/winds/shelf", h.route((*Server).handleShelf))
	handle("/api/winds/cards", h.route((*Server).handleWindCards))
	handle("/api/server/accounts", h.global(adminOnly((*Server).handleServerAccounts)))
	handle("/api/server/invitations", h.global(adminOnly((*Server).handleServerInvite)))
	handle("/api/server/powers", h.global(adminOnly((*Server).handleServerPowers)))
	handle("/api/connections", h.route((*Server).handleConnections))
	// Connexions (B5): model únic per compte; cap secret al payload.
	handle("/api/connexions", h.global((*Server).handleConnexions))
	handle("/api/connexions/connect", h.global((*Server).handleConnexioConnect))
	handle("/api/connexions/check", h.global((*Server).handleConnexioCheck))
	handle("/api/connexions/disconnect", h.global((*Server).handleConnexioDisconnect))
	handle("/api/connexions/remove", h.global((*Server).handleConnexioRemove))
	handle("/api/connexions/update", h.global((*Server).handleConnexioUpdate))
	handle("/api/ordinador", h.global((*Server).handleOrdinador))
	// B3: visor i control humà (ordinador_visor.go). El visor és fora de
	// /api i s'autentica amb la sessió curta del visor.
	handle("/api/ordinador/viewer", h.global((*Server).handleOrdinadorViewer))
	handle("/api/ordinador/control", h.global((*Server).handleOrdinadorControl))
	handle("/api/ordinador/accions", h.global((*Server).handleOrdinadorAccions))
	handle("/api/ordinador/live", h.global((*Server).handleOrdinadorLive))
	handle("/api/ordinador/accions/captura", h.global((*Server).handleOrdinadorAccionsCaptura))
	handle(visorPrefix, func(w http.ResponseWriter, r *http.Request) { h.def.handleVisor(w, r) })
	handle("/api/register", h.global((*Server).handleServerRegister))
	handle("/api/winds/library", h.route((*Server).handleWindLibrary))
	handle("/api/winds/transfer", h.route((*Server).handleWindsTransfer))
	handle("/api/winds/tasks", h.route((*Server).handleWindTasks))
	handle("/api/winds/squads", h.route((*Server).handleWindSquads))
	handle("/api/winds/crew/propose", h.route((*Server).handleCrewPropose))
	handle("/api/winds/doc", h.route((*Server).handleWindDoc))
	handle("/api/winds/image", h.route((*Server).handleWindImage))
	// Veu amb els models del servidor (voice_*.go).
	handle("/api/voice", h.global((*Server).handleVoice))
	handle("/api/voice/transcribe", h.global((*Server).handleVoiceTranscribe))
	handle("/api/voice/speech", h.global((*Server).handleVoiceSpeech))
	handle("/api/winds/crew/start", h.route((*Server).handleCrewStart))
	handle("/api/winds/crew/status", h.route((*Server).handleCrewStatus))
	handle("/api/winds/gabinet", h.route((*Server).handleGabinet))
	handle("/api/v2/calls", h.route((*Server).handleCalls))
	handle("/api/v2/calls/answer", h.route((*Server).handleCallAnswer))
	handle("/api/v2/calls/scan", h.route((*Server).handleCallScan))
	handle("/api/v2/team/stop", h.route((*Server).handleTeamStop))
	handle("/api/v2/equip/start", h.route((*Server).handleEquipStart))
	handle("/api/v2/equip/resume", h.route((*Server).handleEquipResume))
	handle("/api/v2/equip/stop", h.route((*Server).handleEquipStop))
	handle("/api/v2/equip/status", h.route((*Server).handleEquipStatus))
	handle("/api/v2/equip/maintain", h.route((*Server).handleMaintain))
	handle(githubWebhookPath, h.global((*Server).handleGitHubWebhook))
	handle("/api/v2/ownership/explain", h.route((*Server).handleOwnershipExplain))
	handle("/api/v2/ownership/questions", h.route((*Server).handleOwnershipQuestions))
	handle("/api/v2/ownership/answer", h.route((*Server).handleOwnershipAnswer))
	handle("/api/v2/ownership/map", h.route((*Server).handleOwnershipMap))
	handle("/api/winds/memory", h.route((*Server).handleWindMemory))
	handle("/api/winds/rotllanes", h.route((*Server).handleRotllanes))
	handle("/api/winds/rotllana", h.route((*Server).handleRotllanaChat))
	handle("/api/winds/rotllana/stream", h.route((*Server).handleRotllanaChatStream))
	h.sharedChatRoutes(handle)
	handle("/api/winds/novetats", h.route((*Server).handleWindNovetats))
	handle("/api/winds/novetats/read", h.route((*Server).handleWindNovetatsRead))
	handle("/api/v2/push", h.route((*Server).handlePush))
	handle("/api/v2/push/test", h.route((*Server).handlePushTest))
	handle("/api/winds/programats", h.route((*Server).handleWindsProgramats))
	handle("/api/winds/activity", h.route((*Server).handleWindsActivity))
	handle("/api/winds/outputs", h.route((*Server).handleWindOutputs))
	handle("/api/winds/encarrecs", h.route((*Server).handleWindEncarrecs))
	handle("/api/winds/encarrecs/trace", h.route((*Server).handleWindEncarrecTrace))
	handle("/api/winds/automations", h.route((*Server).handleWindsAutomations))
	handle("/api/winds/saved", h.route((*Server).handleWindsSaved))
	handle("/api/winds/clip", h.route((*Server).handleWindClip))
	handle("/api/winds/send", h.route((*Server).handleWindSend))
	handle("/api/winds/inbox", h.route((*Server).handleWindInbox))
	handle("/api/winds/steer", h.route((*Server).handleWindSteer))
	handle("/api/winds/regles", h.route((*Server).handleWindRules))
	handle("/api/winds/secrets", h.route((*Server).handleWindSecrets))
	handle("/api/winds/apres", h.route((*Server).handleWindApres))
	handle("/api/winds/invite", h.route((*Server).handleWindInvite))
	handle("/api/notes", h.route((*Server).handleNotes))
	handle("/api/notes/ai", h.route((*Server).handleNotesAI))
	handle("/api/winds/wiki", h.route((*Server).handleWindsWiki))
	handle("/api/winds/wiki/summary", h.route((*Server).handleWikiSummary))
	handle("/api/winds/wiki/", h.route((*Server).handleWindsWiki))
	handle("/api/winds/expert", h.route((*Server).handleWindsExpert))
	handle("/api/winds/rutina", h.route((*Server).handleWindsRutina))
	handle("/api/winds/rutines", h.route((*Server).handleWindsRutines))
	handle("/api/winds/rutines/delete", h.route((*Server).handleWindsRutinaDelete))
	handle("/api/winds/rutines/run", h.route((*Server).handleWindsRutinaRun))
	handle("/api/winds/rutines/toggle", h.route((*Server).handleWindsRutinaToggle))
	handle("/api/winds/rutines/runs", h.route((*Server).handleWindsRutinaRuns))
	handle("/api/winds/rutines/edit", h.route((*Server).handleWindsRutinaEdit))
	handle("/api/winds/rutines/teach", h.route((*Server).handleWindsRutinaTeach))
	handle("/api/winds/remind/edit", h.route((*Server).handleWindsRemindEdit))
	handle("/api/winds/responsabilitats", h.route((*Server).handleWindsResponsabilitats))
	handle("/api/winds/responsabilitats/why", h.route((*Server).handleWindsResponsabilitatWhy))
	handle("/api/winds/meta", h.route((*Server).handleWindsMeta))
	handle("/api/winds/collective", h.route((*Server).handleWindsCollective))
	handle("/api/winds/names", h.route((*Server).handleWindsNames))
	handle("/api/profile", h.route((*Server).handleProfile))
	handle("/api/profile/photo", h.route((*Server).handleProfilePhoto))
	handle("/api/think", h.route((*Server).handleThink))
	handle("/api/image/normalize", h.route((*Server).handleImageNormalize))
	handle("/api/image/studio", h.route((*Server).handleImageStudio))
	handle("/api/news", h.route((*Server).handleNews))
	handle("/api/persistent", h.route((*Server).handlePersistent))
	handle("/api/design/text", h.route((*Server).handleDesignText))
	handle("/api/design/ideas", h.route((*Server).handleDesignIdeas))
	handle("/api/design/layout", h.route((*Server).handleDesignLayout))
	handle("/api/design/illustration", h.route((*Server).handleDesignIllustration))
	handle("/api/design/references", h.route((*Server).handleDesignReferences))
	handle("/api/design/slides", h.route((*Server).handleDesignSlides))
	handle("/api/design/projects", h.route((*Server).handleDesignProjects))
	handle("/api/design/templates", h.route((*Server).handleDesignTemplates))
	handle("/api/winds/pending", h.route((*Server).handleWindsPending))
	handle("/api/winds/answer", h.route((*Server).handleWindsAnswer))
	handle("/api/winds/memoria", h.route((*Server).handleWindMemoria))
	handle("/api/winds/coneixements", h.route((*Server).handleWindConeixements))
	handle("/api/winds/coneixement", h.route((*Server).handleWindConeixement))
	handle("/api/winds/resum", h.route((*Server).handleWindsResum))
	handle("/api/winds/suggest", h.route((*Server).handleWindSuggest))
	handle("/api/winds/cap", h.route((*Server).handleCap))
	handle("/api/winds/cap/stream", h.route((*Server).handleCapStream))
	handle("/api/winds/cap/profile", h.route((*Server).handleCapProfile))
	handle("/api/winds/cap/play", h.route((*Server).handleCapPlay))
	handle("/api/winds/cap/go", h.route((*Server).handleCapGo))
	handle("/api/winds/cap/link", h.route((*Server).handleCapLink))
	handle("/api/winds/summaries", h.route((*Server).handleWindsSummaries))
	handle("/api/winds/working", h.route((*Server).handleWindsWorking))
	handle("/api/user/skills", h.route((*Server).handleUserSkills))
}

// ---- traça viva del torn (per a /btw) ----

// liveTraces guarda, per sessió, una còpia de l'historial del torn en
// curs. El conductor la refresca a cada ordre; /btw la llegeix sense tocar
// el torn (que és d'una altra goroutine).
var liveTraces sync.Map // *Server -> []llm.Message

func (s *Server) setLiveTrace(hist []llm.Message) {
	liveTraces.Store(s, append([]llm.Message(nil), hist...))
}

func (s *Server) clearLiveTrace() { liveTraces.Delete(s) }

func (s *Server) liveTrace() []llm.Message {
	if v, ok := liveTraces.Load(s); ok {
		return v.([]llm.Message)
	}
	return nil
}

// sideRoleRef és el rol de les crides al marge (/btw, /recap, endreçar la
// memòria). Primer el de la sessió: és el model amb què l'usuari treballa i
// que sap que respon. Abans era sempre el rol chat, i amb un model de chat
// que el proveïdor ja no servia («Model is unavailable») el recap fallava
// cada cop encara que la sessió anés bé. El rol chat (o el que hi hagi)
// queda com a reserva si el rol de la sessió no en porta cap.
func (s *Server) sideRoleRef() (config.Provider, config.Role, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	side, _, sideOK := agent.SideRole(s.cfg)
	if p, r := s.roleRefFor(s.role); s.role != "" && strings.TrimSpace(r.Model) != "" {
		if _, known := s.cfg.Providers[r.Provider]; known {
			if sideOK && !r.Chosen && side != s.role && strings.TrimSpace(r.FallbackModel) == "" {
				if _, sr := s.roleRefFor(side); sr.Model != "" && (sr.Provider != r.Provider || sr.Model != r.Model) {
					r.FallbackProvider, r.FallbackModel = sr.Provider, sr.Model
				}
			}
			return p, r, true
		}
	}
	if !sideOK {
		return config.Provider{}, config.Role{}, false
	}
	p, r := s.roleRefFor(side)
	if _, known := s.cfg.Providers[r.Provider]; !known {
		return config.Provider{}, config.Role{}, false
	}
	return p, r, true
}

func decodeSmall(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		badBody(w, err, 256<<10)
		return false
	}
	return true
}

// badBody respon a un cos que no es pot llegir. Un massa gran (un registre enganxat sencer) diu
// que és massa llarg i fins on arriba: abans era «invalid request», i a l'app semblava que s'havia trencat alguna cosa.
func badBody(w http.ResponseWriter, err error, limit int64) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		http.Error(w, fmt.Sprintf("El missatge és massa llarg (màxim %d KB). Escurça'l o adjunta'l com a fitxer.", limit>>10), http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "invalid request", http.StatusBadRequest)
}

// ---- subagents definits ----

func (s *Server) handleAgentsDefined(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	cwd := s.cwd
	s.mu.Unlock()
	defs := agent.LoadSubagents(cwd)
	if defs == nil {
		defs = []agent.SubagentDef{}
	}
	writeJSON(w, map[string]any{
		"agents":   defs,
		"dirs":     agent.DirsSubagents(cwd),
		"isolated": agent.IsolatedWorktree(cwd),
	})
}

// ---- /btw ----

// handleBtw respon una pregunta al marge amb el rol de xat sobre una
// còpia del transcript i de la traça viva. No espera el torn, no l'atura i
// no afegeix res a l'historial.
func (s *Server) handleBtw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Question string `json:"question"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	if req.Question == "" || len(req.Question) > 4000 {
		http.Error(w, "question required (max 4000 characters)", http.StatusBadRequest)
		return
	}
	p, role, ok := s.sideRoleRef()
	if !ok {
		http.Error(w, "configure an active model first", http.StatusBadRequest)
		return
	}
	hist := s.liveTrace()
	busy := hist != nil
	s.mu.Lock()
	if hist == nil {
		hist = append([]llm.Message(nil), s.convo...)
	}
	compacted := s.compacted
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	transcript := agent.TranscriptDigest(hist, 24000)
	if strings.TrimSpace(compacted) != "" {
		transcript = "EARLIER (compacted summary): " + compacted + "\n\n" + transcript
	}
	answer, err := agent.AnswerSide(r.Context(), client, cfg, p, role, req.Question, transcript)
	if err != nil {
		log.Printf("btw error: %s", redactError(err))
		http.Error(w, "side question failed: "+redactError(err), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"answer": answer, "model": role.Model, "busy": busy})
}

// ---- /recap ----

// recapSkipKinds no aporten res a un resum (text en viu, senyals de vida).
var recapSkipKinds = map[string]bool{"token": true, "progress": true, "ping": true, "speed": true}

// recapEventWindow és quants events globals es miren cap enrere: el
// registre és de tot el procés i llegir-lo sencer a cada recap no escala.
const recapEventWindow = 5000

func (s *Server) recapEvents(since time.Time) ([]events.Event, error) {
	if s.hub == nil || s.hub.eventError() != nil {
		return nil, fmt.Errorf("event log unavailable")
	}
	scope := s.hub.keyFor(s.user, s.id)
	cursor := s.hub.eventStore.Cursor()
	after := uint64(0)
	if cursor > recapEventWindow {
		after = cursor - recapEventWindow
	}
	var out []events.Event
	for pages := 0; pages < recapEventWindow/500+1; pages++ {
		got, err := s.hub.eventStore.AfterScope(after, 500, s.usuari(), scope)
		if err != nil {
			return nil, err
		}
		if len(got) == 0 {
			break
		}
		for _, e := range got {
			if !e.At.Before(since) && !recapSkipKinds[e.Kind] {
				out = append(out, e)
			}
		}
		after = got[len(got)-1].ID
		if len(got) < 500 {
			break
		}
	}
	return out, nil
}

func recapEventDigest(evs []events.Event, maxChars int) string {
	var b strings.Builder
	for _, e := range evs {
		text := strings.Join(strings.Fields(e.Text), " ")
		if r := []rune(text); len(r) > 400 {
			text = string(r[:400]) + "…"
		}
		fmt.Fprintf(&b, "[%s] %s: %s\n", e.At.Local().Format("15:04"), e.Kind, text)
	}
	out := b.String()
	if r := []rune(out); len(r) > maxChars {
		out = "…(earlier activity omitted)\n" + string(r[len(r)-maxChars:])
	}
	return out
}

// handleRecap resumeix què ha passat a la sessió des d'un moment (registre
// durable d'events) o en les últimes N peticions (transcript). Amb
// conversation, el transcript és el d'una conversa desada.
func (s *Server) handleRecap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Since        string `json:"since"`
		Turns        int    `json:"turns"`
		Conversation string `json:"conversation"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	if req.Turns < 0 || req.Turns > 50 {
		http.Error(w, "turns must be between 0 and 50", http.StatusBadRequest)
		return
	}
	p, role, ok := s.sideRoleRef()
	if !ok {
		http.Error(w, "configure an active model first", http.StatusBadRequest)
		return
	}
	var activity, source string
	count := 0
	switch {
	case strings.TrimSpace(req.Conversation) != "":
		sess, err := session.Load(s.sessDir(), strings.TrimSpace(req.Conversation))
		if err != nil {
			http.Error(w, "conversation not found", http.StatusNotFound)
			return
		}
		part := agent.RecapTurns(sess.Convo, req.Turns)
		activity, source, count = agent.TranscriptDigest(part, 24000), "conversation", len(part)
	case strings.TrimSpace(req.Since) != "":
		since, err := time.Parse(time.RFC3339, strings.TrimSpace(req.Since))
		if err != nil {
			http.Error(w, "since must be RFC3339", http.StatusBadRequest)
			return
		}
		evs, err := s.recapEvents(since)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		activity, source, count = recapEventDigest(evs, 24000), "events", len(evs)
	default:
		hist := s.liveTrace()
		s.mu.Lock()
		if hist == nil {
			hist = append([]llm.Message(nil), s.convo...)
		}
		s.mu.Unlock()
		part := agent.RecapTurns(hist, req.Turns)
		activity, source, count = agent.TranscriptDigest(part, 24000), "turns", len(part)
	}
	if count == 0 || strings.TrimSpace(activity) == "" {
		writeJSON(w, map[string]any{"summary": "", "empty": true, "source": source, "count": 0})
		return
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	summary, err := agent.Recap(r.Context(), client, cfg, p, role, activity)
	if err != nil {
		log.Printf("recap error: %s", redactError(err))
		http.Error(w, "recap failed: "+redactError(err), http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"summary": summary, "empty": false, "source": source, "count": count, "model": role.Model})
}

// ---- memòria automàtica ----

// memSuggestion és el resultat de l'últim torn de codi d'una sessió.
// state: pending (el model hi pensa), saved (hi ha notes desades), none.
type memSuggestion struct {
	State     string    `json:"state"`
	Notes     []string  `json:"notes"`
	Workspace string    `json:"-"`
	At        time.Time `json:"at"`
}

var memSuggestions sync.Map // *Server -> memSuggestion

// memorySuggester és la crida al model; els tests la substitueixen.
var memorySuggester = agent.SuggestMemory

func (s *Server) queueMemorySuggestion(mode, workspace string, execs int, cutShort bool, hist []llm.Message) {
	if !agent.ShouldSuggestMemory(mode, execs, cutShort, hist) || strings.TrimSpace(workspace) == "" {
		return
	}
	p, role, ok := s.sideRoleRef()
	if !ok {
		return
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	personal := s.personalMemoryPath()
	started := time.Now().UTC()
	memSuggestions.Store(s, memSuggestion{State: "pending", Notes: []string{}, Workspace: workspace, At: started})
	go func() {
		defer recoverGo("extras")
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		defer cancel()
		notes, err := memorySuggester(ctx, client, cfg, p, role, hist, config.Notes(workspace, ""))
		if err != nil {
			log.Printf("memory suggestion error: %s", redactError(err))
		}
		saved := agent.RememberNotes(ctx, agent.NewMemoryJudge(client, cfg, p, role), workspace, notes)
		// Revisió periòdica (si toca), quan ja s'ha publicat l'estat: notes
		// del projecte i memòria personal de qui ha fet el torn.
		defer agent.MaybeReviewMemory(ctx, client, cfg, p, role, config.ProjectMemoryPath(workspace), personal)
		state := "none"
		if len(saved) > 0 {
			state = "saved"
		}
		// Un torn més nou ja n'ha encuat una altra: aquesta és vella.
		if cur, ok := memSuggestions.Load(s); ok && cur.(memSuggestion).At.After(started) {
			return
		}
		memSuggestions.Store(s, memSuggestion{State: state, Notes: saved, Workspace: workspace, At: started})
	}()
}

// handleMemorySuggest: GET torna l'última decisió del model (les notes que ja
// s'han desat); POST {action:"undo"} esborra les notes d'aquella decisió.
// accept/dismiss es mantenen per als clients vells que encara ensenyen la
// targeta: accept sobre una nota ja desada no duplica res.
func (s *Server) handleMemorySuggest(w http.ResponseWriter, r *http.Request) {
	cur := memSuggestion{State: "none", Notes: []string{}}
	if v, ok := memSuggestions.Load(s); ok {
		cur = v.(memSuggestion)
	}
	if r.Method == http.MethodGet {
		writeJSON(w, cur)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	if req.Action != "accept" && req.Action != "dismiss" && req.Action != "undo" {
		http.Error(w, "action must be accept, dismiss or undo", http.StatusBadRequest)
		return
	}
	if req.Action == "undo" {
		for _, n := range cur.Notes {
			_, _ = config.ForgetNote(cur.Workspace, n)
		}
		memSuggestions.Store(s, memSuggestion{State: "none", Notes: []string{}, At: cur.At})
		writeJSON(w, map[string]any{"ok": true, "forgotten": len(cur.Notes)})
		return
	}
	note := strings.TrimSpace(req.Note)
	idx := -1
	for i, n := range cur.Notes {
		if n == note {
			idx = i
		}
	}
	if req.Action == "dismiss" && note == "" {
		memSuggestions.Store(s, memSuggestion{State: "none", Notes: []string{}, At: cur.At})
		writeJSON(w, map[string]any{"ok": true})
		return
	}
	if idx < 0 {
		http.Error(w, "note is not in the current suggestion", http.StatusNotFound)
		return
	}
	if req.Action == "accept" {
		if err := config.Note(cur.Workspace, note); err != nil && !config.IsDuplicateNote(err) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	rest := append(append([]string{}, cur.Notes[:idx]...), cur.Notes[idx+1:]...)
	state := cur.State
	if len(rest) == 0 {
		state = "none"
	}
	memSuggestions.Store(s, memSuggestion{State: state, Notes: rest, Workspace: cur.Workspace, At: cur.At})
	writeJSON(w, map[string]any{"ok": true, "saved": req.Action == "accept", "path": config.ProjectMemoryPath(cur.Workspace)})
}

// memoryTidier és la crida al model de la consolidació (substituïble).
var memoryTidier = agent.TidyMemory

// handleMemoryTidy: GET torna les notes actuals i l'empremta; POST demana
// la proposta consolidada i en torna el diff. No escriu res.
func (s *Server) handleMemoryTidy(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	cwd := s.cwd
	s.mu.Unlock()
	before := config.Notes(cwd, "")
	if before == nil {
		before = []string{}
	}
	hash := config.NotesHash(cwd)
	if r.Method == http.MethodGet {
		writeJSON(w, map[string]any{"notes": before, "hash": hash, "path": config.ProjectMemoryPath(cwd)})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	if len(before) == 0 {
		writeJSON(w, map[string]any{"before": before, "after": before, "diff": "", "hash": hash, "changed": false})
		return
	}
	p, role, ok := s.sideRoleRef()
	if !ok {
		http.Error(w, "configure an active model first", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	after, err := memoryTidier(r.Context(), client, cfg, p, role, before)
	if err != nil {
		log.Printf("memory tidy error: %s", redactError(err))
		http.Error(w, "memory tidy failed", http.StatusBadGateway)
		return
	}
	if after == nil {
		after = []string{}
	}
	diff := agent.NotesDiff(before, after)
	writeJSON(w, map[string]any{"before": before, "after": after, "diff": diff, "hash": hash, "changed": strings.Join(before, "\n") != strings.Join(after, "\n")})
}

// handleMemoryTidyApply escriu la llista que l'usuari ha vist al diff,
// només si el fitxer no ha canviat des de la proposta (hash).
func (s *Server) handleMemoryTidyApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		After []string `json:"after"`
		Hash  string   `json:"hash"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	s.mu.Lock()
	cwd := s.cwd
	s.mu.Unlock()
	if config.NotesHash(cwd) != req.Hash {
		http.Error(w, "notes changed since the proposal; tidy again", http.StatusConflict)
		return
	}
	before := config.Notes(cwd, "")
	if len(req.After) > len(before) {
		http.Error(w, "tidy can merge and drop notes, not add them", http.StatusBadRequest)
		return
	}
	if err := config.ReplaceNotes(cwd, req.After); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "count": len(req.After), "hash": config.NotesHash(cwd), "kept": strconv.Itoa(len(req.After)) + "/" + strconv.Itoa(len(before))})
}
