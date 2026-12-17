package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		http.Error(w, "missatge buit", 400)
		return
	}
	// Via ràpida també en mode objectiu: un "hola" no necessita el model.
	// Un «ok» a mitja conversa és una resposta, no cortesia (SmallTalkFor).
	if reply, ok := s.smallTalk(req.Message); ok {
		task := strings.TrimSpace(req.Message)
		s.mu.Lock()
		s.convo = append(s.convo, llm.Message{Role: "user", Content: task})
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
		tools.Active.MarkConvoFor(s.id, len(s.convo))
		s.mu.Unlock()
		emit := sse(w)
		emit("assistant", map[string]string{"text": reply})
		emit("done", map[string]string{"reply": reply})
		s.autosave()
		return
	}
	// Tot mode que promet eines passa per l'agent (mateix motiu que al TUI):
	// chat i consulta anaven per ChatStream, sense `tools`, amb un prompt que
	// deia "POTS llegir": DeepSeek escrivia la crida en DSML com a text. La
	// política de l'agent ja hi denega escriure. Només goal es queda parlant.
	s.mu.Lock()
	mode := s.mode
	s.mu.Unlock()
	if mode != agent.ModeGoal {
		body, _ := json.Marshal(map[string]string{"task": req.Message})
		r.Body = io.NopCloser(bytes.NewReader(body))
		s.handleAgent(w, r)
		return
	}
	runCtx, endRun := s.runContext()
	defer endRun()
	emit, stopHeartbeat := sseWithHeartbeat(w, runCtx, 15*time.Second)
	defer stopHeartbeat()
	s.mu.Lock()
	roleName := s.role
	s.mu.Unlock()
	if selection, unavailable := s.refreshModelAvailability(roleName); unavailable {
		fallback := s.cfg.Roles[roleName]
		emit("status", map[string]string{"message": fmt.Sprintf(s.tr("Model %s no està disponible; faré servir %s/%s.", "Model %s is unavailable; using %s/%s instead."), selection, fallback.Provider, fallback.Model)})
	}
	s.mu.Lock()
	pComp, roleComp := s.roleRefFor(roleName)
	s.mu.Unlock()
	s.compactaSiCal(r.Context(), pComp, roleComp, emit)
	s.mu.Lock()
	content := s.expandMentions(req.Message, s.cwd)
	s.convo = append(s.convo, llm.Message{Role: "user", Content: content})
	p, role := s.roleRefFor(roleName)
	hist := append([]llm.Message{{Role: "system", Content: s.sysPrompt()}}, s.convo...)
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(runCtx, 900*time.Second)
	defer cancel()
	ctx = llm.WithRetryHook(ctx, func(attempt, total int, wait time.Duration, err error) {
		emit("status", map[string]string{"message": llm.RetryNote(attempt, total, wait, err)})
	})
	reply, err := s.client.ChatStream(ctx, p.BaseURL, p.APIKey, role.Model, hist, role.Temperature, role.MaxTokens,
		func(tok string) { emit("token", map[string]string{"text": tok}) }, nil)
	if err != nil {
		if exceeded, actualCtx := agent.ParseContextExceeded(err); exceeded {
			s.mu.Lock()
			if actualCtx > 0 {
				agent.LearnWindow(p.BaseURL, role.Model, actualCtx)
				role.ContextWindow = actualCtx
				unlockCfg := bloquejaConfig(s.cfg)
				if rcfg, ok := s.cfg.Roles[s.role]; ok {
					rcfg.ContextWindow = actualCtx
					s.cfg.Roles = ambClau(s.cfg.Roles, s.role, rcfg)
				}
				unlockCfg()
			}
			if len(s.convo) > 4 {
				abans := len(s.convo)
				s.convo = agent.TrimKeep(s.convo, 4)
				hist = append([]llm.Message{{Role: "system", Content: s.sysPrompt()}}, s.convo...)
				s.mu.Unlock()
				emit("compact", map[string]int{"abans": abans, "despres": len(s.convo)})
				ctx2, cancel2 := context.WithTimeout(runCtx, 900*time.Second)
				defer cancel2()
				reply, err = s.client.ChatStream(ctx2, p.BaseURL, p.APIKey, role.Model, hist, role.Temperature, role.MaxTokens,
					func(tok string) { emit("token", map[string]string{"text": tok}) }, nil)
			} else {
				s.mu.Unlock()
			}
		}
	}
	if err != nil {
		emit("error", map[string]string{"message": s.keylessHint(p, role.Provider, err.Error())})
		return
	}
	s.mu.Lock()
	if strings.TrimSpace(reply) != "" {
		s.convo = append(s.convo, llm.Message{Role: "assistant", Content: reply})
	}
	tools.Active.MarkConvoFor(s.id, len(s.convo))
	mode = s.mode
	s.mu.Unlock()
	if mode == agent.ModeGoal {
		s.emitGoal(emit, reply)
	}
	emit("done", map[string]string{"reply": reply})
	s.autosave()
	if s.autoVerify() {
		s.emitVerify(emit, s.cwd)
	}
}

type parallelWebResult struct {
	Role     string `json:"role"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Reply    string `json:"reply,omitempty"`
	Error    string `json:"error,omitempty"`
}

func parallelRoleNamesWeb(cfg *config.Config, active string) []string {
	order := []string{active, "chat", "think", "reviewer", "code"}
	seenTarget, seenRole := map[string]bool{}, map[string]bool{}
	var out []string
	for _, name := range order {
		if name == "" || seenRole[name] {
			continue
		}
		r, ok := cfg.Roles[name]
		if !ok || strings.TrimSpace(r.Model) == "" {
			continue
		}
		seenRole[name] = true
		key := r.Provider + "\x00" + r.Model
		if seenTarget[key] {
			continue
		}
		seenTarget[key] = true
		out = append(out, name)
		if len(out) == 4 {
			break
		}
	}
	return out
}

// handleParallel compara explícitament els rols configurats. No s'activa en
// un torn normal: així el cloud només es factura quan l'usuari ho demana.
func (s *Server) handleParallel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Message) == "" {
		http.Error(w, "missatge buit", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	if s.agentBusy {
		s.mu.Unlock()
		http.Error(w, "ja hi ha una feina en marxa", http.StatusConflict)
		return
	}
	s.agentBusy = true
	active := s.role
	hist := append([]llm.Message{{Role: "system", Content: s.sysPrompt()}}, s.convo...)
	hist = append(hist, llm.Message{Role: "user", Content: strings.TrimSpace(req.Message)})
	names := parallelRoleNamesWeb(s.cfg, active)
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.agentBusy = false
		s.mu.Unlock()
	}()
	if len(names) < 2 {
		http.Error(w, "calen almenys dos rols amb models diferents", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 900*time.Second)
	defer cancel()
	results := make([]parallelWebResult, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func(i int, name string) {
			defer wg.Done()
			r := cfg.Roles[name]
			result := parallelWebResult{Role: name, Provider: r.Provider, Model: r.Model}
			p, ok := cfg.Providers[r.Provider]
			if !ok {
				result.Error = "provider desconegut: " + r.Provider
				results[i] = result
				return
			}
			answer, _, err := client.ChatFO(ctx, cfg.PrimTarget(p, r), cfg.FallbackTarget(r), hist, r.Temperature, r.MaxTokens, nil)
			if err != nil {
				result.Error = err.Error()
			} else {
				result.Reply = strings.TrimSpace(answer)
			}
			results[i] = result
		}(i, name)
	}
	wg.Wait()
	var combined strings.Builder
	for _, result := range results {
		if result.Error != "" {
			fmt.Fprintf(&combined, "%s (%s/%s): ERROR: %s\n\n", result.Role, result.Provider, result.Model, result.Error)
		} else {
			fmt.Fprintf(&combined, "%s (%s/%s):\n%s\n\n", result.Role, result.Provider, result.Model, result.Reply)
		}
	}
	s.mu.Lock()
	s.convo = append(s.convo, llm.Message{Role: "user", Content: strings.TrimSpace(req.Message)}, llm.Message{Role: "assistant", Content: strings.TrimSpace(combined.String())})
	tools.Active.MarkConvoFor(s.id, len(s.convo))
	s.mu.Unlock()
	writeJSON(w, map[string]any{"results": results})
}

// mentionRe accepta rutes absolutes de Windows (C:\…): el ":" i la "\" hi
// són permesos; els signes de puntuació finals es treuen després.
//
// La primera alternativa és @"amb cometes": sense això, una ruta amb
// espais —que a Windows són la norma, no l'excepció— es tallava al primer
// espai i l'agent deia que el fitxer no existia.
var mentionRe = regexp.MustCompile(`@"([^"]+)"|@([A-Za-z0-9_./~\\:-][^\s,;'"]*)`)

// reAsset casa amb els src/href="/app/…" del HTML per versionar-los amb
// ?fgv=<hash del build> a l'hora de servir la pàgina (vegeu "/" handler).
var reAsset = regexp.MustCompile(`((?:src|href)="(/app/[^"?]+))`)

// reImportAbs versiona els imports amb ruta absoluta dels <script type="module">
// inline de la pàgina: import '/app/runs.js' → import '/app/runs.js?fgv=<hash>'.
var reImportAbs = regexp.MustCompile(`((?:import|from)\s+['"])(/app/[^'"?;]+\.js)`)

// reImport versiona els imports de mòduls relatius dins el JS servit:
// import './prefs.js' → import './prefs.js?fgv=<hash>'. Sense això la
// vora podia servir el mòdul importat vell sota el pare nou.
var reImport = regexp.MustCompile(`((?:import|from)\s+['"])(\.{1,2}/[^'"?]+\.js)`)

// refDeMencio treu la ruta de qualsevol de les dues formes.
func refDeMencio(m []string) string {
	if m[1] != "" {
		return m[1]
	}
	return m[2]
}

// expandMentions adjunta fins a 200 línies per @fitxer (com el TUI).
func (s *Server) expandMentions(text, base string) string {
	var extra []string
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		ref := strings.TrimRight(refDeMencio(m), ".,;:")
		path := ref
		if strings.HasPrefix(path, "~") {
			if home, err := os.UserHomeDir(); err == nil {
				cleanHome := strings.TrimPrefix(path[1:], "/")
				cleanHome = strings.TrimPrefix(cleanHome, "\\")
				path = filepath.Join(home, filepath.FromSlash(cleanHome))
			}
		} else if !tools.IsRooted(path) && !filepath.IsAbs(path) {
			path = filepath.Join(base, ref)
		}
		var raw string
		var err error
		if tools.OfficeKind(path) != "" {
			// Un .docx/.xlsx/.pptx adjunt és el seu text, no el zip (com al TUI).
			raw, err = tools.OfficeRead(path)
		} else if tools.IsPDF(path) {
			// Un PDF és el seu text per pàgines; si és llarg, el model en
			// llegeix la resta (i les pàgines escanejades) amb pdf_read.
			raw, err = tools.PdfText(path)
			if len(raw) > 20000 {
				raw = raw[:20000] + "\n… (retallat: llegeix la resta amb pdf_read pages=\"N-M\")"
			}
		} else {
			raw, err = tools.Read(path, 1, 200)
		}
		if err != nil {
			extra = append(extra, fmt.Sprintf("[@%s: %s]", ref, err.Error()))
			continue
		}
		extra = append(extra, fmt.Sprintf("[@%s]\n%s", ref, raw))
	}
	if len(extra) == 0 {
		return text
	}
	return text + "\n\n" + strings.Join(extra, "\n\n")
}

// --- providers (mateixa lògica que /provider del TUI, via UI) ---
