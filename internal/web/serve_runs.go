package web

import (
	"encoding/json"
	"fmt"
	"gregal/internal/runs"
	"gregal/internal/tools"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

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
		_, _ = w.Write([]byte(`{"gated":true,"error":"torn bloquejat: el revisor ha dit CAL REVISAR. Aprova'l o comença de nou."}`))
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
		task: strings.TrimSpace(req.Task), imgs: imgs, mode: req.Mode,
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
