package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"gregal/internal/companion"
	"gregal/internal/jobs"
)

// Les rutines d'un vent: feines programades (daily/interval) que, quan toca,
// obren un torn real del vent — LLM amb la seva persona, memòria i eines
// (web_search, web_fetch, web_images…) — i parlen al seu xat només si el
// que han trobat val la pena. A diferència dels recordatoris (remind), que
// només repeteixen un text ja escrit, aquí el vent decideix cada cop: pot
// buscar, comparar, fer comptes i callar si no hi ha res.

const rutinaMaxPrompt = 2000

// RutinaInfo és una rutina tal com la veu l'app a «Programats».
type RutinaInfo struct {
	ID         string     `json:"id"`
	Wind       string     `json:"wind"`
	WindName   string     `json:"wind_name"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"` // "daily" | "interval"
	Time       string     `json:"time,omitempty"`
	IntervalH  float64    `json:"interval_h,omitempty"`
	Prompt     string     `json:"prompt"`
	Enabled    bool       `json:"enabled"`
	NextDue    string     `json:"next_due,omitempty"`
	NextDueAt  string     `json:"next_due_at,omitempty"`
	LastAt     *time.Time `json:"last_at,omitempty"`
	LastStatus string     `json:"last_status,omitempty"`
	// El que l'usuari ha ensenyat a la rutina (winds_rutines_teach.go).
	Howto string           `json:"howto,omitempty"`
	Refs  []jobs.ResultRef `json:"refs,omitempty"`
}

// Serialize lookup and creation so retries also resume legacy jobs only once.
var tradeActivationMu sync.Mutex

func (s *Server) activateWatch(wind companion.Wind, j jobs.Job) (jobs.Job, error) {
	tradeActivationMu.Lock()
	defer tradeActivationMu.Unlock()
	_, kit, _ := tradeKitOf(wind)
	for _, wt := range kit.Watches {
		if j.Prompt != wt.PromptCA && j.Prompt != wt.PromptEN {
			continue
		}
		list, err := s.jobs.List()
		if err != nil {
			return jobs.Job{}, err
		}
		old := s.tradeRoutine(list, wind.ID, wt)
		if old.Enabled {
			return old, nil
		}
		if old.ID != "" {
			now := time.Now()
			old.LastAt = &now
			old.Enabled = true
			return s.jobs.Save(old)
		}
		j.ID = s.tradeID(wind.ID, wt)
		break
	}
	return s.jobs.Save(j)
}

// handleWindsRutina crea una rutina o reprèn una proposta de l'ofici.
func (s *Server) handleWindsRutina(w http.ResponseWriter, r *http.Request) {
	if s.winds == nil || s.jobs == nil {
		http.Error(w, "rutines no disponibles", 500)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req struct {
		Wind      string  `json:"wind"`
		Kind      string  `json:"kind"`
		Time      string  `json:"time"`
		IntervalH float64 `json:"interval_h"`
		Prompt    string  `json:"prompt"`
		Name      string  `json:"name"`
		Notify    *bool   `json:"notify"`
		Trade     bool    `json:"trade"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "petició il·legible", 400)
		return
	}
	wind, ok := windByRef(s, strings.TrimSpace(req.Wind))
	if !ok {
		http.Error(w, "vent inexistent", 400)
		return
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		http.Error(w, "cal dir què ha de vigilar o fer", 400)
		return
	}
	if len([]rune(prompt)) > rutinaMaxPrompt {
		http.Error(w, "descripció massa llarga (màxim 2000)", 400)
		return
	}
	kind := req.Kind
	if kind == "" {
		kind = "daily"
	}
	timeStr := strings.TrimSpace(req.Time)
	name := strings.TrimSpace(req.Name)
	switch kind {
	case "daily":
		if _, err := time.Parse("15:04", timeStr); err != nil {
			http.Error(w, "hora amb format HH:MM", 400)
			return
		}
		if name == "" {
			name = "Rutina " + wind.Name
		}
	case "interval":
		if req.IntervalH <= 0 || req.IntervalH > 24*30 {
			http.Error(w, "interval entre 0 i 720 hores", 400)
			return
		}
		if name == "" {
			name = "Rutina " + wind.Name
		}
	default:
		http.Error(w, "kind ha de ser daily o interval", 400)
		return
	}
	// WindOwner: la rutina pertany a l'usuari que la crea (multitasca:
	// qui la veu i qui la corre), com fa handleJobSave.
	owner := ""
	if s.user != nil && !s.user.Tothom {
		owner = s.user.Name
	}
	notify := false
	if req.Notify != nil {
		notify = *req.Notify
	}
	id := "rutina-" + wind.ID + "-" + avuiID()
	save := s.jobs.Save
	if req.Trade {
		save = func(j jobs.Job) (jobs.Job, error) { return s.activateWatch(wind, j) }
	}
	j, err := save(jobs.Job{
		ID: id, Name: name, Prompt: prompt, Kind: kind,
		Time: timeStr, IntervalH: req.IntervalH,
		Enabled: true,
		Notify:  notify,
		Wind:    wind.ID, WindOwner: owner,
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"job": rutinaFromJob(s, j)})
}

// rutinaFromJob transforma un Job en la vista de l'app.
func rutinaFromJob(s *Server, j jobs.Job) RutinaInfo {
	nameOf := ""
	if s.winds != nil {
		if w, ok := s.winds.ByID(j.Wind); ok {
			nameOf = w.Name
		}
	}
	out := RutinaInfo{
		ID: j.ID, Wind: j.Wind, WindName: nameOf,
		Name: j.Name, Kind: j.Kind, Time: j.Time, IntervalH: j.IntervalH,
		Prompt: j.Prompt, Enabled: j.Enabled,
		LastAt: j.LastAt, LastStatus: j.LastStatus,
		Howto: j.Howto, Refs: j.Refs,
	}
	if nd := jobs.NextDue(j, time.Now()); !nd.IsZero() {
		out.NextDue = nd.Format("02-01 15:04")
		out.NextDueAt = nd.Format(time.RFC3339)
	}
	return out
}

// handleWindsRutines llista les rutines dels vents visibles per a l'usuari.
func (s *Server) handleWindsRutines(w http.ResponseWriter, r *http.Request) {
	if s.winds == nil || s.jobs == nil {
		writeJSON(w, map[string]any{"rutines": []any{}})
		return
	}
	list, err := s.jobs.List()
	if err != nil {
		http.Error(w, "could not read routines", 500)
		return
	}
	out := make([]RutinaInfo, 0, 4)
	for _, j := range list {
		// Només rutines de vent (kind daily/interval amb Wind), no cors ni
		// recordatoris: els dos primers tenen el seu lloc a Programats.
		if j.Wind == "" || (j.Kind != "daily" && j.Kind != "interval") || strings.HasPrefix(j.ID, respJobPrefix) {
			continue
		}
		if !s.canSeeWindRoutine(j) {
			continue
		}
		out = append(out, rutinaFromJob(s, j))
	}
	writeJSON(w, map[string]any{"rutines": out})
}

// handleWindsRutinaDelete esborra una rutina. POST amb {"id": ...}.
func (s *Server) handleWindsRutinaDelete(w http.ResponseWriter, r *http.Request) {
	if s.jobs == nil {
		http.Error(w, "rutines no disponibles", 500)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "només POST", 405)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		http.Error(w, "id obligatori", 400)
		return
	}
	// Només automatitzacions pròpies d'un vent: abans qualsevol job sense
	// vent (els de l'administrador) es podia esborrar per aquí.
	if _, ok := s.ownWindJob(req.ID); !ok {
		http.Error(w, "unknown routine", 404)
		return
	}
	if err := s.jobs.Delete(req.ID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// ownWindJob és un job d'un vent d'aquest compte (rutina, recordatori,
// resum, cor). Les accions per compte (executa, pausa, historial) només hi
// arriben: els jobs sense vent són de l'administrador (/api/jobs).
func (s *Server) ownWindJob(id string) (jobs.Job, bool) {
	if s.jobs == nil || strings.TrimSpace(id) == "" {
		return jobs.Job{}, false
	}
	list, err := s.jobs.List()
	if err != nil {
		return jobs.Job{}, false
	}
	for _, j := range list {
		if j.ID != id {
			continue
		}
		// El cor (wind-<id>) i els recordatoris antics no sempre porten Wind:
		// en aquest cas l'id ha de ser d'un vent d'aquest compte.
		if j.Wind != "" {
			if !s.canSeeWindRoutine(j) {
				return jobs.Job{}, false
			}
			return j, true
		}
		wid := automationWind(j)
		if wid == "" || s.winds == nil {
			return jobs.Job{}, false
		}
		if _, ok := s.winds.ByID(wid); !ok {
			return jobs.Job{}, false
		}
		return j, true
	}
	return jobs.Job{}, false
}

// handleWindsRutinaRun executa ara una rutina pròpia. POST {"id"}. El
// resultat arriba com sempre: missatge del vent al seu xat i novetat.
func (s *Server) handleWindsRutinaRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", 405)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	job, ok := s.ownWindJob(req.ID)
	if !ok {
		http.Error(w, "unknown routine", 404)
		return
	}
	// Una rutina pausada no corre, tampoc a mà: primer s'ha de reprendre.
	if !job.Enabled {
		http.Error(w, "paused: resume it first", http.StatusConflict)
		return
	}
	s.mu.Lock()
	busy := s.jobRunning
	s.mu.Unlock()
	if busy {
		http.Error(w, "another routine is running: try again in a moment", 409)
		return
	}
	go func() {
		defer func() { _ = recover() }()
		_, _ = s.runJob(req.ID, true)
	}()
	writeJSON(w, map[string]bool{"accepted": true})
}

// handleWindsRutinaToggle pausa o reprèn una rutina pròpia. POST {"id","enabled"}.
func (s *Server) handleWindsRutinaToggle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", 405)
		return
	}
	var req struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	j, ok := s.ownWindJob(req.ID)
	if !ok {
		http.Error(w, "unknown routine", 404)
		return
	}
	j.Enabled = req.Enabled
	if req.Enabled && !strings.HasPrefix(j.ID, remindJobPrefix) {
		// En reprendre, no es dispara per les franges que s'han saltat.
		now := time.Now()
		j.LastAt = &now
	}
	if _, err := s.jobs.Save(j); err != nil {
		http.Error(w, "cannot save", 500)
		return
	}
	writeJSON(w, map[string]any{"id": j.ID, "enabled": j.Enabled})
}

// handleWindsRutinaRuns és l'historial d'una rutina pròpia. GET ?id=.
func (s *Server) handleWindsRutinaRuns(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if _, ok := s.ownWindJob(id); !ok {
		http.Error(w, "unknown routine", 404)
		return
	}
	runs, err := s.jobs.Runs(id, 20)
	if err != nil {
		http.Error(w, "cannot read history", 500)
		return
	}
	if runs == nil {
		runs = []jobs.Run{}
	}
	writeJSON(w, map[string]any{"runs": runs})
}
