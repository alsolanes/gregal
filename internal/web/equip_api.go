package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	callreg "gregal/internal/crida"
	"gregal/internal/equip"
	"gregal/internal/llm"
)

// L'equip que treballa com una empresa (internal/equip) des de la web: es
// posa en marxa en segon pla i es mira l'estat, que viu al repo
// (.gregal/equip/<id>.json), igual que des del CLI (`gregal equip`).

var (
	equipMu      sync.Mutex
	equipRunning = map[string]context.CancelFunc{} // per id; "" = pactant el contracte
)

// newEquipRunner munta l'equip amb el model del servidor (les proves el canvien).
var newEquipRunner = func(s *Server) *equip.Runner {
	cfg := s.chosenCfg()
	s.mu.Lock()
	client := s.client
	user := s.usuari()
	s.mu.Unlock()
	r := equip.NewRunner(client, cfg, cridaStore(), teamLedger(), equip.AgentWorker{Approve: s.equipApprover(user)})
	r.Opts.To = user
	return r
}

// equipApproveWait és quant espera un cap de rol que una persona aprovi una
// acció; després es dona per denegada i el cap de rol segueix sense.
var equipApproveWait = 30 * time.Minute

// equipApprover porta les accions que demanen permís a una crida
// («Permet» / «Denega»): en segon pla no hi ha cap pantalla esperant.
func (s *Server) equipApprover(to string) func(ctx context.Context, call llm.ToolCall, reason string) bool {
	return func(ctx context.Context, call llm.ToolCall, reason string) bool {
		why := "Un cap de rol de l'equip vol fer servir " + call.Function.Name + ": " + oneLineKeepBreaks(call.Function.Arguments, 400)
		if reason = strings.TrimSpace(reason); reason != "" {
			why += "\nPer què demana permís: " + reason
		}
		sum := sha256.Sum256([]byte(call.Function.Name + "\x00" + call.Function.Arguments))
		c, err := s.raiseCall(callreg.Call{From: "equip", To: to, Kind: callreg.KindQuestion, Why: why, Urgent: true,
			Options: []callreg.Option{{Label: equipAllow}, {Label: equipDeny}}, Source: "team",
			Ref: "approve:" + hex.EncodeToString(sum[:8])}, true)
		if err != nil {
			return false
		}
		wctx, cancel := context.WithTimeout(ctx, equipApproveWait)
		defer cancel()
		got, err := cridaStore().Wait(wctx, c.ID, 2*time.Second)
		if err != nil || got.State != callreg.StateAnswered {
			if got.State == callreg.StateOpen {
				_, _ = cridaStore().Dismiss(c.ID, "equip")
			}
			return false
		}
		return strings.EqualFold(strings.TrimSpace(got.Answer), equipAllow)
	}
}

const (
	equipAllow = "Permet"
	equipDeny  = "Denega"
)

func (s *Server) equipRunner() *equip.Runner {
	r := newEquipRunner(s)
	r.Opts.OnCall = func(c callreg.Call) {
		recordNovetat(s, s.callWind(c.From), "crida:"+c.ID, c.Text())
	}
	r.Opts.OnEvent = func(ev equip.Event) {
		if ev.Kind == "done" || ev.Kind == "stop" {
			recordNovetat(s, s.callWind("gregal"), "equip:"+ev.Goal, "Equip ("+ev.Goal+"): "+ev.Text)
		}
		if ev.Kind == "done" {
			goBackground(func() { s.ownershipAfterGoal(ev.Goal) })
		}
	}
	return r
}

// runEquip fa treballar l'objectiu fins que acaba, s'atura o espera algú.
func (s *Server) runEquip(ctx context.Context, r *equip.Runner, st *equip.State) {
	equipMu.Lock()
	ctx, cancel := context.WithCancel(ctx)
	equipRunning[st.ID] = cancel
	equipMu.Unlock()
	defer func() {
		equipMu.Lock()
		delete(equipRunning, st.ID)
		equipMu.Unlock()
		cancel()
	}()
	if err := r.Run(ctx, st); err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("equip %s: %s", st.ID, redactError(err))
	}
}

// handleEquipStart: POST {goal, rounds} posa l'equip a treballar en segon pla.
func (s *Server) handleEquipStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Goal   string `json:"goal"`
		Rounds int    `json:"rounds"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	req.Goal = strings.TrimSpace(req.Goal)
	if req.Goal == "" {
		http.Error(w, "goal required", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	dir := s.cwd
	s.mu.Unlock()
	if _, err := equip.RepoRoot(dir); err != nil {
		http.Error(w, "the team works inside a git repository", http.StatusBadRequest)
		return
	}
	if err := teamLedger().Check(s.cfg.Team.Budget, "", ""); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	runner := s.equipRunner()
	if req.Rounds > 0 {
		runner.Opts.MaxRounds = min(req.Rounds, 10)
	}
	goBackground(func() {
		st, err := runner.Start(context.Background(), dir, req.Goal)
		if err != nil {
			log.Printf("equip: %s", redactError(err))
			recordNovetat(s, s.callWind("gregal"), "equip", "L'equip no ha pogut pactar el contracte: "+err.Error())
			return
		}
		s.runEquip(context.Background(), runner, st)
	})
	writeJSONStatus(w, http.StatusAccepted, map[string]any{"started": true})
}

// handleEquipResume: POST {id} reprèn un objectiu (després d'una resposta,
// d'una aturada o d'un reinici del servidor).
func (s *Server) handleEquipResume(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	s.mu.Lock()
	dir := s.cwd
	s.mu.Unlock()
	st, err := equip.Load(dir, req.ID)
	if err != nil {
		http.Error(w, "goal not found", http.StatusNotFound)
		return
	}
	equipMu.Lock()
	_, busy := equipRunning[st.ID]
	equipMu.Unlock()
	if busy {
		http.Error(w, "the team is already working on this goal", http.StatusConflict)
		return
	}
	if st.Status == equip.StatusDone {
		http.Error(w, "the goal is already met", http.StatusConflict)
		return
	}
	if st.Status != equip.StatusWaiting {
		st.Status = equip.StatusWorking
	}
	runner := s.equipRunner()
	goBackground(func() { s.runEquip(context.Background(), runner, st) })
	writeJSONStatus(w, http.StatusAccepted, map[string]any{"resumed": st.ID})
}

// handleEquipStop: POST {id} atura un objectiu que treballa.
func (s *Server) handleEquipStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	equipMu.Lock()
	cancel, ok := equipRunning[req.ID]
	equipMu.Unlock()
	if !ok {
		http.Error(w, "the team is not working on this goal", http.StatusNotFound)
		return
	}
	cancel()
	writeJSON(w, map[string]any{"stopping": req.ID})
}

// handleEquipStatus: GET ?id= l'estat d'un objectiu; sense id, la llista.
func (s *Server) handleEquipStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	dir := s.cwd
	s.mu.Unlock()
	equipMu.Lock()
	running := make([]string, 0, len(equipRunning))
	for id := range equipRunning {
		running = append(running, id)
	}
	equipMu.Unlock()
	if id := strings.TrimSpace(r.URL.Query().Get("id")); id != "" {
		st, err := equip.Load(dir, id)
		if err != nil {
			http.Error(w, "goal not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"goal": st, "running": contains(running, st.ID)})
		return
	}
	goals, err := equip.List(dir)
	if err != nil {
		goals = nil
	}
	if goals == nil {
		goals = []equip.State{}
	}
	writeJSON(w, map[string]any{"goals": goals, "running": running})
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
