package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/ownership"
	"gregal/internal/profile"
)

// Ownership (funció 3 del pla d'equip): explicació ancorada al diff,
// preguntes de defensa espaiades i mapa de teoria del projecte de la
// sessió (s.cwd). Les decisions abans del codi viuen al motor (eina decide).

// ownershipChatTest substitueix el model a les proves.
var ownershipChatTest ownership.Chat

// ownershipChat és la crida al model del servidor per a l'ownership.
func (s *Server) ownershipChat() (ownership.Chat, bool) {
	if ownershipChatTest != nil {
		return ownershipChatTest, true
	}
	p, role, ok := s.windSideRoleRef()
	if !ok {
		return nil, false
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	return agent.SideChat(client, cfg, p, role), true
}

// decodeOptional és decodeSmall per a un cos que pot ser buit.
func decodeOptional(w http.ResponseWriter, r *http.Request, v any) bool {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<10))
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return false
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return true
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Server) ownershipRoot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cwd
}

// handleOwnershipExplain: POST {base?} → una nota de «per què» per tros
// significatiu del diff (per defecte, els canvis sense commit).
func (s *Server) handleOwnershipExplain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Base string `json:"base"`
	}
	if !decodeOptional(w, r, &req) {
		return
	}
	root := s.ownershipRoot()
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	diff, err := ownership.Diff(ctx, root, req.Base)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(diff) == "" {
		writeJSON(w, map[string]any{"notes": []ownership.Note{}, "empty": true, "base": req.Base})
		return
	}
	chat, ok := s.ownershipChat()
	if !ok {
		http.Error(w, "configure an active model first", http.StatusBadRequest)
		return
	}
	notes, err := ownership.ExplainDiff(ctx, chat, diff)
	if err != nil {
		writeJSONStatus(w, http.StatusBadGateway, map[string]string{"error": redactError(err)})
		return
	}
	if notes == nil {
		notes = []ownership.Note{}
	}
	writeJSON(w, map[string]any{"notes": notes, "empty": false, "base": req.Base})
}

// handleOwnershipQuestions: GET [?due=1] llista les preguntes de defensa
// (sense la resposta esperada); POST {base?} en genera de noves a partir
// del diff i de les decisions registrades.
func (s *Server) handleOwnershipQuestions(w http.ResponseWriter, r *http.Request) {
	root := s.ownershipRoot()
	switch r.Method {
	case http.MethodGet:
		var qs []ownership.Question
		var err error
		if r.URL.Query().Get("due") == "1" {
			qs, err = ownership.DueQuestions(root, time.Now())
		} else {
			qs, err = ownership.LoadQuestions(root)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"questions": publicQuestions(qs)})
	case http.MethodPost:
		var req struct {
			Base string `json:"base"`
		}
		if !decodeOptional(w, r, &req) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		diff, err := ownership.Diff(ctx, root, req.Base)
		if err != nil && strings.TrimSpace(req.Base) != "" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Sense git (o sense canvis) encara es pot preguntar sobre els ADR.
		chat, ok := s.ownershipChat()
		if !ok {
			http.Error(w, "configure an active model first", http.StatusBadRequest)
			return
		}
		qs, err := ownership.GenerateQuestions(ctx, chat, root, diff)
		if err != nil {
			writeJSONStatus(w, http.StatusBadGateway, map[string]string{"error": redactError(err)})
			return
		}
		writeJSON(w, map[string]any{"questions": publicQuestions(qs)})
	default:
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
	}
}

// publicQuestions amaga la resposta esperada: es veu en corregir.
func publicQuestions(qs []ownership.Question) []ownership.Question {
	out := make([]ownership.Question, 0, len(qs))
	for _, q := range qs {
		q.Expected = ""
		out = append(out, q)
	}
	return out
}

// handleOwnershipAnswer: POST {id, answer} → correcció del model i nova
// data de la pregunta (Leitner).
func (s *Server) handleOwnershipAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID     string `json:"id"`
		Answer string `json:"answer"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.ID) == "" || strings.TrimSpace(req.Answer) == "" {
		http.Error(w, "id and answer are required", http.StatusBadRequest)
		return
	}
	chat, ok := s.ownershipChat()
	if !ok {
		http.Error(w, "configure an active model first", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	g, err := ownership.AnswerQuestion(ctx, chat, s.ownershipRoot(), req.ID, req.Answer, time.Now())
	switch {
	case errors.Is(err, ownership.ErrNoQuestion):
		http.Error(w, "question not found", http.StatusNotFound)
	case err != nil:
		writeJSONStatus(w, http.StatusBadGateway, map[string]string{"error": redactError(err)})
	default:
		writeJSON(w, g)
	}
}

// handleOwnershipMap: GET → el mapa de teoria (per mòdul: decisions, línies
// de la persona i de l'agent, últim encert en una pregunta de defensa).
// Abans tanca els ADR provisionals que ja tenen la crida resposta.
func (s *Server) handleOwnershipMap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	root := s.ownershipRoot()
	ownership.SyncProvisional(root, profile.DataDir())
	tm, err := ownership.Map(root)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	adrs, _ := ownership.ListADRs(root)
	if adrs == nil {
		adrs = []ownership.ADR{}
	}
	writeJSON(w, map[string]any{"map": tm, "decisions": adrs})
}
