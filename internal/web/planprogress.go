package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

// planProgress és el que va fent l'exploració del mode Pla, pas a pas, perquè
// la targeta «Explorant (sense actuar)» es pugui desplegar i dir què llegeix.
// /api/plan només respon al final (pot trigar minuts); la web en consulta el
// progrés a /api/plan/progress mentre espera.
type planProgress struct {
	mu    sync.Mutex
	start time.Time
	steps []planStep
}

type planStep struct {
	Tool   string `json:"tool"`
	Target string `json:"target,omitempty"`
	MS     int64  `json:"ms"` // des de l'inici de l'exploració
}

// planStepsMax limita el que es guarda: una exploració llarga no ha de fer
// créixer la resposta del sondeig sense fi.
const planStepsMax = 200

func (p *planProgress) add(tool, target string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.steps) >= planStepsMax {
		p.steps = p.steps[1:]
	}
	p.steps = append(p.steps, planStep{Tool: tool, Target: target, MS: time.Since(p.start).Milliseconds()})
}

func (p *planProgress) snapshot() []planStep {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]planStep(nil), p.steps...)
}

type planProgressKey struct{}

func withPlanProgress(ctx context.Context, p *planProgress) context.Context {
	return context.WithValue(ctx, planProgressKey{}, p)
}

func planProgressOf(ctx context.Context) *planProgress {
	p, _ := ctx.Value(planProgressKey{}).(*planProgress)
	return p
}

// planTarget treu de les crides de lectura el que val la pena ensenyar: la
// ruta, el patró o la consulta, en una línia curta. La resta d'eines surten
// només amb el nom.
func planTarget(name, argsJSON string) string {
	var a map[string]any
	if json.Unmarshal([]byte(argsJSON), &a) != nil {
		return ""
	}
	pick := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := a[k].(string); ok && strings.TrimSpace(v) != "" {
				return v
			}
		}
		return ""
	}
	var t string
	switch name {
	case "read", "read_image", "pdf_read", "office_read":
		t = pick("path", "file")
	case "grep":
		t = pick("pattern", "query")
		if p := pick("path", "glob", "include"); p != "" && t != "" {
			t += " · " + p
		}
	case "glob":
		t = pick("pattern", "glob")
	case "symbols":
		t = pick("query", "name", "path")
	case "web_search", "web_images", "knowledge_search":
		t = pick("query", "q")
	case "web_fetch":
		t = pick("url")
	}
	t = strings.Join(strings.Fields(t), " ")
	if r := []rune(t); len(r) > 90 {
		t = string(r[:89]) + "…"
	}
	return t
}

// handlePlanProgress torna els passos de l'exploració en curs (o de l'última).
func (s *Server) handlePlanProgress(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	p, running := s.planProg, s.planRunning
	s.mu.Unlock()
	out := map[string]any{"running": running, "steps": []planStep{}}
	if p != nil {
		out["steps"] = p.snapshot()
	}
	writeJSON(w, out)
}
