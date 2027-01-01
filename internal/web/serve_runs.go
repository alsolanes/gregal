package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gregal/internal/events"
	"gregal/internal/runs"
	"gregal/internal/tools"
)

// handleV2Runs reparteix el recurs de col·lecció: POST encua, GET llista.
func (s *Server) handleV2Runs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handleV2RunCreate(w, r)
	case http.MethodGet:
		s.handleV2RunList(w, r)
	default:
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
	}
}

// handleV2Run reparteix el recurs individual (GET consulta l'estat).
func (s *Server) handleV2Run(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	s.handleV2RunGet(w, r)
}

// handleV2RunCreate encua un torn per a la sessió i torna l'execució
// (202). Amb clau d'idempotència, reenviar el mateix missatge retorna
// l'execució ja existent (200) en comptes de crear-ne una altra.
func (s *Server) handleV2RunCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Persistent     bool     `json:"persistent"`
		Task           string   `json:"task"`
		Images         []string `json:"images"`
		Mode           string   `json:"mode"`
		IdempotencyKey string   `json:"idempotency_key"`
		// Workspace és el directori on ha de córrer el torn (el del client
		// que delega). Buit = el de la sessió, com abans.
		Workspace string `json:"workspace"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Task) == "" {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "tasca buida"})
		return
	}
	if len(req.Images) > 3 {
		w.WriteHeader(http.StatusBadRequest)
		writeJSON(w, map[string]string{"error": "màxim 3 imatges per torn"})
		return
	}
	s.mu.Lock()
	gated := s.gated
	s.mu.Unlock()
	if gated {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusLocked)
		w.Write([]byte(`{"gated":true,"error":"torn bloquejat: el revisor ha dit CAL REVISAR. Aprova'l o comença de nou."}`))
		return
	}
	imgs := make([]string, 0, len(req.Images))
	for i, u := range req.Images {
		n, err := tools.NormalizeDataURL(u, fmt.Sprintf("imatge %d", i+1))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		imgs = append(imgs, n)
	}
	// El client delegat (TUI) treballa en un altre directori que la sessió
	// del servei: sense això el torn actuaria al projecte equivocat.
	ws, code, msg := s.resolveWorkspace(req.Workspace)
	if code != 0 {
		w.WriteHeader(code)
		writeJSON(w, map[string]string{"error": msg})
		return
	}
	exec := s.turnExecutor(turnOpts{
		android: r.Header.Get("X-Gregal-Client") == "android",
		task:    strings.TrimSpace(req.Task), imgs: imgs, mode: req.Mode, persistent: req.Persistent,
		workspace: ws,
		emit:      func(event string, value any) { s.recordActive(event, value) },
	})
	cursor := uint64(0)
	if s.hub != nil && s.hub.eventStore != nil {
		cursor = s.hub.eventStore.Cursor()
	}
	run, existing, err := s.Hub().Queue().Submit(exec, runs.Run{
		Session: s.id, Workspace: runs.WorkspaceKey(ws),
		Priority: runs.PriorityInteractive, Key: req.IdempotencyKey,
	})
	if err != nil {
		w.WriteHeader(http.StatusTooManyRequests)
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}
	if existing {
		writeJSON(w, map[string]any{"run": run, "cursor": 0})
		return
	}
	s.appendRunEvent(run, "run_queued", "torn encuat")
	s.watchRun(run)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	writeJSON(w, map[string]any{"run": run, "cursor": cursor})
}

// resolveWorkspace valida el workspace demanat per a un torn: buit = el de
// la sessió; si no, ha de ser absolut, existir com a directori i passar el
// guard de l'usuari. Torna el codi HTTP i el missatge quan no val (0 = bé).
func (s *Server) resolveWorkspace(req string) (string, int, string) {
	ws := strings.TrimSpace(req)
	if ws == "" {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.cwd, 0, ""
	}
	if !filepath.IsAbs(ws) {
		return "", http.StatusBadRequest, "workspace relatiu: cal ruta absoluta"
	}
	ws = filepath.Clean(ws)
	fi, err := os.Stat(ws)
	if err != nil || !fi.IsDir() {
		return "", http.StatusBadRequest, "workspace inexistent"
	}
	// El guard no filtra què hi ha a fora: el missatge és genèric a posta.
	if err := s.user.Allow(ws); err != nil {
		return "", http.StatusForbidden, err.Error()
	}
	return ws, 0, ""
}

// handleV2RunList torna les execucions de la sessió, de més nova a més vella.
func (s *Server) handleV2RunList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"runs": s.Hub().Queue().ListSession(s.id)})
}

// handleV2RunGet torna l'estat d'una execució de la sessió.
func (s *Server) handleV2RunGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invàlid", http.StatusBadRequest)
		return
	}
	run, ok := s.runOwned(id)
	if !ok {
		http.Error(w, "execució desconeguda", http.StatusNotFound)
		return
	}
	writeJSON(w, map[string]any{"run": run})
}

// handleV2RunCancel cancel·la una execució identificada: en cua no s'executa
// mai; en marxa talla el context de l'executor.
func (s *Server) handleV2RunCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "mètode no permès", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "id invàlid", http.StatusBadRequest)
		return
	}
	run, ok := s.runOwned(id)
	if !ok {
		http.Error(w, "execució desconeguda", http.StatusNotFound)
		return
	}
	cancelled := s.Hub().Queue().Cancel(id)
	if cancelled && run.State.Waiting() {
		// Aparcat: cap executor no tancarà el cicle. Les decisions que
		// esperava ja no tindran efecte.
		s.appendRunEvent(run, "run_cancelled", "torn cancel·lat")
		if run.State == runs.WaitingUser {
			s.cancelParkedDecisions(id)
		} else {
			forgetComputerWait(id)
		}
	}
	writeJSON(w, map[string]any{"ok": true, "cancelled": cancelled})
}

func (s *Server) recordActive(event string, value any) {
	if event == "token" {
		chunk, _ := value.(map[string]string)
		s.mu.Lock()
		if s.active != nil {
			firstChunk := s.tokenBuf == ""
			s.tokenBuf += chunk["text"]
			// El primer fragment surt de seguida: si el model s'atura un instant
			// després, no podem esperar un altre token per buidar el buffer.
			// Després agrupem les escriptures per no saturar registre i SSE.
			if firstChunk || len(s.tokenBuf) >= 512 || time.Since(s.tokenAt) >= 180*time.Millisecond {
				s.flushTokensLocked()
			}
		}
		s.mu.Unlock()
		return
	}
	if event == "progress" {
		s.recordProgress(value)
		return
	}
	b, _ := json.Marshal(value)
	var data map[string]string
	_ = json.Unmarshal(b, &data)
	text := ""
	kind := "activity"
	switch event {
	case "thinking":
		text = "💭 " + data["text"]
	case "visual_checkpoint":
		kind, text = event, data["visual_kind"]
	case "delegate":
		kind = "delegate"
		text = data["status"] + ": " + data["task"]
	case "tool_call":
		text = "🔧 " + data["name"]
	case "tool_result":
		text = "↳ " + data["name"] + ": " + data["output"]
	case "blocked":
		text = "⛔️ " + data["reason"]
	case "review":
		text = "reviewer " + data["decision"] + ": " + data["name"] + " - " + data["reason"]
	case "verify":
		text = "✅ " + data["verdict"] + " " + data["detail"]
	case "assistant":
		kind, text = "text", data["text"]
	case "error":
		kind, text = "error", "⚠️ "+data["message"]
	case "done":
		kind, text = "done", data["reply"]
		if text == "" {
			text = "torn completat"
		}
	case "backlog_item":
		// La tasca sencera va al payload; al text, la nota d'una línia.
		kind = event
		if m, ok := value.(map[string]any); ok {
			text, _ = m["note"].(string)
		}
	default:
		kind = event
		text = data["text"]
		if text == "" {
			text = data["message"]
		}
		if text == "" {
			text = data["name"]
		}
		if text == "" {
			text = strings.TrimSpace(string(b))
		}
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	// Les entrades d'activitat són resums. El text de l'assistent i la
	// resposta final han d'arribar sencers al transcript durable del desktop.
	if kind != "text" && kind != "done" && len([]rune(text)) > 900 {
		text = string([]rune(text)[:900]) + "…"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return
	}
	s.flushTokensLocked()
	// Els carrils i relleus de la sala són per a la sala i la repetició:
	// a la llista d'activitat de /api/active serien soroll.
	if event != "lane" && event != "handoff" && event != "visual_checkpoint" {
		s.active.Events = append(s.active.Events, liveEvent{Kind: kind, Text: text})
		if len(s.active.Events) > 80 {
			s.active.Events = s.active.Events[len(s.active.Events)-80:]
		}
	}
	// Escrivim dins el mateix bloqueig de sessió perquè l'event queda lligat
	// al run que encara és visible a /api/active.
	runID := s.active.ID
	// Al registre durable, les eines i el text de treball conserven el seu
	// nom: la web (app/runs.js) hi pinta les targetes d'eina i hi tanca la
	// bombolla de cada pas. /api/active continua veient "activity".
	durable := kind
	switch event {
	case "thinking", "tool_call", "tool_result", "blocked", "review":
		durable = event
	}
	s.hub.appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: runID, Kind: durable, Text: text,
		Payload: interactiveEventPayload(event, value),
	})
}

// recordProgress grava l'event `progress` (senyal de vida del torn) al
// registre durable amb el payload estructurat, perquè /api/v2/events i el
// seu stream el lliurin. No s'afegeix a la llista d'activitat de
// /api/active (80 entrades): allà només queda l'últim, a Progress. Hi
// arriben els canvis de fase i, durant una crida al model, com a molt una
// actualització cada intervalProgres (progres.go).
func (s *Server) recordProgress(value any) {
	payload := interactiveEventPayload("progress", value)
	if payload == nil {
		return
	}
	var snap map[string]string
	if err := json.Unmarshal(payload, &snap); err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return
	}
	s.active.Progress = snap
	// El text en viu pendent va abans: el registre conserva l'ordre real.
	s.flushTokensLocked()
	s.hub.appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: s.active.ID,
		Kind: "progress", Text: textProgres(snap), Payload: payload,
	})
}

// flushTokensLocked envia un fragment de text en viu sense convertir cada
// token en una transacció del registre durable. Cal tenir s.mu.
func (s *Server) flushTokensLocked() {
	if s.active == nil || s.tokenBuf == "" {
		return
	}
	s.hub.appendEvent(events.Event{
		SessionID: s.id, User: s.usuari(), RunID: s.active.ID,
		Kind: "token", Text: s.tokenBuf,
	})
	s.tokenBuf = ""
	s.tokenAt = time.Now()
}
