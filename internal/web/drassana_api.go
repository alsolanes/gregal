package web

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gregal/internal/backlog"
	"gregal/internal/drassana"
	"gregal/internal/events"
	"gregal/internal/profile"
)

// Drassana a la web: seguir-la, aturar-la, respondre-li i triar quines
// issues ataca. El conductor (internal/drassana) corre en una goroutine del
// servidor, una per projecte; l'estat és a disc, de manera que en tornar a
// arrencar el servidor els recorreguts que corrien es reprenen sols.
//
//   GET  /api/drassana              estat, log i si el bucle és viu
//   GET  /api/drassana?issues=1     issues obertes del repo (el selector)
//   POST /api/drassana              {action, …} (vegeu handleDrassana)

var (
	drassanaMu  sync.Mutex
	drassanaRun = map[string]*drassanaEntry{} // dir d'estat → conductor
)

type drassanaEntry struct {
	d *drassana.Driver
	// chosen és el model triat amb què es va crear: si canvia, es refà.
	chosen string
}

func drassanaDataDir() string { return profile.DataDir() }

// drassanaFor torna el conductor del projecte (el crea si cal).
func (s *Server) drassanaFor(root string) *drassana.Driver {
	dir := drassana.StateDir(drassanaDataDir(), root)
	s.mu.Lock()
	_, chosen := s.chosenModel()
	s.mu.Unlock()
	drassanaMu.Lock()
	defer drassanaMu.Unlock()
	if e, ok := drassanaRun[dir]; ok && (e.chosen == chosen || e.d.Running()) {
		return e.d
	}
	d := drassana.New(dir, root, s.chosenCfg(), s.client)
	d.Notify = s.drassanaNotify(root)
	_ = d.Load()
	drassanaRun[dir] = &drassanaEntry{d: d, chosen: chosen}
	return d
}

// drassanaNotify deixa cada avís (bloqueig, espera, release) al registre
// durable d'esdeveniments: la web, l'escriptori i el mòbil el veuen encara
// que no hi fossin quan va passar.
func (s *Server) drassanaNotify(root string) func(kind, text string) {
	return func(kind, text string) {
		_ = s.Hub().appendEvent(events.Event{
			SessionID: s.id, User: s.usuari(), Kind: "drassana", Text: kind + ": " + text,
			Payload: drassanaPayload(kind, text, root),
		})
	}
}

// drassanaGo engega el bucle si no corre. RunWhenFree: en reprendre després
// d'un reinici, el batec del procés d'abans encara sembla viu una estona.
func drassanaGo(d *drassana.Driver) {
	if d.Running() {
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("drassana: %s s'ha aturat per un pànic: %v", d.Dir, r)
			}
		}()
		if err := d.RunWhenFree(context.Background()); err != nil && !errors.Is(err, drassana.ErrBusy) {
			log.Printf("drassana: %s: %v", d.Dir, err)
		}
	}()
}

// drassanaStopAll talla els bucles en tancar el servidor. L'estat queda
// «running» a disc: en tornar a arrencar es reprenen (drassanaResumeAll).
// Talla el bucle que de debò corre (el context que el conductor ha
// reclamat), no el darrer que s'ha intentat engegar: dos drassanaGo alhora
// deixaven aquí el cancel del que havia perdut.
func drassanaStopAll() {
	drassanaMu.Lock()
	defer drassanaMu.Unlock()
	for _, e := range drassanaRun {
		e.d.Cancel()
	}
}

// drassanaResumeAll reprèn els recorreguts que corrien o esperaven feina.
func (s *Server) drassanaResumeAll() {
	dirs, _ := filepath.Glob(filepath.Join(drassanaDataDir(), "drassana", "*", "state.json"))
	for _, f := range dirs {
		st, err := drassana.Load(filepath.Dir(f))
		if err != nil || (st.Status != drassana.StatusRunning && st.Status != drassana.StatusWaiting) {
			continue
		}
		if fi, err := os.Stat(st.Root); err != nil || !fi.IsDir() {
			continue
		}
		d := s.drassanaFor(st.Root)
		log.Printf("drassana: reprenc %s (%s)", st.Root, st.PlanTitle)
		drassanaGo(d)
	}
}

func (s *Server) handleDrassana(w http.ResponseWriter, r *http.Request) {
	if u := userFrom(r); u != nil && !u.Admin {
		writeJSONStatus(w, http.StatusForbidden, map[string]string{"error": "drassana needs an administrator"})
		return
	}
	cwd := s.sessionCwd()
	root := backlog.Root(cwd)
	if root == "" {
		writeJSONStatus(w, 400, map[string]string{"error": "no project folder"})
		return
	}
	d := s.drassanaFor(root)
	if r.Method == http.MethodGet {
		if r.URL.Query().Get("issues") == "1" {
			s.drassanaIssues(w, r, d, root)
			return
		}
		st := d.Snapshot()
		var logs []drassana.LogEntry
		if st != nil {
			logs = drassana.ReadLog(d.Dir, 80)
		}
		writeJSON(w, map[string]any{
			"project": projectName(root), "root": root, "state": st, "running": d.Running(),
			"log": logs, "forge": d.ForgeName(),
		})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET o POST", http.StatusMethodNotAllowed)
		return
	}
	var req drassanaReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSONStatus(w, 400, map[string]string{"error": "invalid JSON"})
		return
	}
	code, out, err := drassanaAction(r.Context(), d, root, req)
	if err != nil {
		writeJSONStatus(w, code, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, out)
}

type drassanaReq struct {
	Action string `json:"action"`
	Plan   string `json:"plan"`
	DryRun bool   `json:"dry_run"`
	Piece  string `json:"piece"`
	Note   string `json:"note"`
	Issue  int    `json:"issue"`
	Reason string `json:"reason"`
}

// drassanaAction fa una acció del POST i torna el codi d'error (si n'hi ha) i
// la resposta.
func drassanaAction(ctx context.Context, d *drassana.Driver, root string, req drassanaReq) (int, map[string]any, error) {
	switch req.Action {
	case "validate":
		p, err := drassana.ParsePlan(req.Plan)
		if err != nil {
			return 400, nil, err
		}
		return 200, map[string]any{"ok": true, "plan": p}, nil
	case "start":
		p, err := drassana.ParsePlan(req.Plan)
		if err != nil {
			return 400, nil, err
		}
		if err := d.Start(root, p, req.DryRun); err != nil {
			if errors.Is(err, drassana.ErrBusy) {
				return 409, nil, err
			}
			return 400, nil, err
		}
		drassanaGo(d)
		return 200, map[string]any{"ok": true, "state": d.Snapshot()}, nil
	case "pause", "resume", "stop", "answer", "skip":
		if err := drassanaControl(d, req); err != nil {
			return 400, nil, err
		}
		if req.Action == "resume" || req.Action == "answer" {
			drassanaGo(d)
		}
		return 200, map[string]any{"ok": true, "state": d.Snapshot()}, nil
	case "attack", "dismiss":
		return drassanaLabel(ctx, d, root, req)
	}
	return 400, nil, errors.New("unknown action (validate|start|pause|resume|stop|answer|skip|attack|dismiss)")
}

func drassanaControl(d *drassana.Driver, req drassanaReq) error {
	switch req.Action {
	case "pause":
		return d.Pause(firstNonEmpty(req.Reason, "paused from the panel"))
	case "resume":
		return d.Resume()
	case "stop":
		return d.Stop(firstNonEmpty(req.Reason, "stopped from the panel"))
	case "answer":
		return d.Answer(req.Piece, req.Note)
	default:
		return d.Skip(req.Piece)
	}
}

// drassanaLabel és el selector: «Ataca» posa drassana:ready a una issue i
// «Descarta» la treu.
func drassanaLabel(ctx context.Context, d *drassana.Driver, root string, req drassanaReq) (int, map[string]any, error) {
	if req.Issue < 1 {
		return 400, nil, errors.New("issue is required")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if req.Action == "dismiss" {
		if err := d.Dismiss(ctx, root, req.Issue); err != nil {
			return 502, nil, err
		}
		return 200, map[string]any{"ok": true}, nil
	}
	if err := d.Attack(ctx, root, req.Issue); err != nil {
		return 502, nil, err
	}
	drassanaGo(d)
	return 200, map[string]any{"ok": true}, nil
}

// drassanaIssues és el selector: les issues obertes del repo, amb les
// seves etiquetes i, si Drassana ja la coneix, la peça i la fase.
func (s *Server) drassanaIssues(w http.ResponseWriter, r *http.Request, d *drassana.Driver, root string) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	list, err := d.OpenIssues(ctx, root)
	if err != nil {
		writeJSONStatus(w, 502, map[string]string{"error": err.Error()})
		return
	}
	st := d.Snapshot()
	out := make([]map[string]any, 0, len(list))
	for _, is := range list {
		row := map[string]any{"number": is.Number, "title": is.Title, "labels": is.Labels, "body": strings.TrimSpace(trimRunes(is.Body, 600))}
		if st != nil {
			if p := st.FindIssue(is.Number); p != nil {
				row["piece"], row["phase"] = p.Piece.Key, p.Phase
			}
		}
		out = append(out, row)
	}
	writeJSON(w, map[string]any{"issues": out, "forge": d.ForgeName()})
}

func drassanaPayload(kind, text, root string) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{"kind": kind, "text": text, "project": projectName(root), "root": root})
	return raw
}
