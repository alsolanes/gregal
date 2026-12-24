package web

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"gregal/internal/equip"
)

// Automanteniment des del servidor: una passada cada
// team.maintenance.interval_minutes (0 = mai sola), una a mà
// (/api/v2/equip/maintain) i una quan GitHub avisa que una persona ha posat
// l'etiqueta a una issue (/api/v2/github/webhook, signat amb webhook_secret).

// githubWebhookPath no porta el token de Gregal: GitHub signa el cos amb
// el secret i handleGitHubWebhook ho comprova abans de llegir res.
const githubWebhookPath = "/api/v2/github/webhook"

var maintBusy atomic.Bool

// maintTick fa una passada si no n'hi ha cap en curs. false = ja n'hi havia.
func (s *Server) maintTick(why string) bool {
	if !maintBusy.CompareAndSwap(false, true) {
		return false
	}
	goBackground(func() {
		defer maintBusy.Store(false)
		cfg := s.chosenCfg()
		s.mu.Lock()
		dir := s.cwd
		s.mu.Unlock()
		if cfg == nil {
			return
		}
		var people []string
		for _, p := range cfg.TeamPeople() {
			people = append(people, p.Name)
		}
		r := s.equipRunner()
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Hour)
		defer cancel()
		rep, err := r.Maintain(ctx, dir, cfg, people)
		if err != nil {
			log.Printf("automanteniment (%s): %s", why, redactError(err))
			return
		}
		if len(rep.PRs) > 0 {
			recordNovetat(s, s.callWind("gregal"), "equip:manteniment", "L'equip ha obert "+strings.Join(rep.PRs, ", ")+" en esborrany: cal revisar-la.")
		}
		if cfg.Team.Maintenance.Propose {
			if opened, err := r.Propose(ctx, dir, cfg); err != nil {
				log.Printf("propostes de l'equip: %s", redactError(err))
			} else if len(opened) > 0 {
				recordNovetat(s, s.callWind("gregal"), "equip:propostes", "L'equip proposa millores: "+strings.Join(opened, ", ")+". Posa-hi l'etiqueta si vols que s'hi treballi.")
			}
		}
	})
	return true
}

// maintLoop fa les passades periòdiques (només si interval_minutes > 0).
func (s *Server) maintLoop(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	var last time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.ownershipDueReminder(time.Now())
			s.mu.Lock()
			every := 0
			if s.cfg != nil {
				every = s.cfg.Team.Maintenance.IntervalMinutes
			}
			s.mu.Unlock()
			if every <= 0 || time.Since(last) < time.Duration(every)*time.Minute {
				continue
			}
			last = time.Now()
			func() {
				defer recoverGo("maintLoop")
				s.maintTick("interval")
			}()
		}
	}
}

// handleMaintain: POST fa una passada ara; GET l'estat de l'automanteniment.
func (s *Server) handleMaintain(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		writeJSONStatus(w, http.StatusAccepted, map[string]any{"started": s.maintTick("manual")})
	case http.MethodGet:
		s.mu.Lock()
		dir := s.cwd
		s.mu.Unlock()
		ms, err := equip.LoadMaint(dir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if ms.Issues == nil {
			ms.Issues = []equip.MaintEntry{}
		}
		writeJSON(w, map[string]any{"maintenance": ms, "busy": maintBusy.Load()})
	default:
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
	}
}

// validGitHubSignature comprova X-Hub-Signature-256 (HMAC-SHA256 del cos).
func validGitHubSignature(secret string, body []byte, header string) bool {
	if secret == "" || !strings.HasPrefix(header, "sha256=") {
		return false
	}
	got, err := hex.DecodeString(strings.TrimPrefix(header, "sha256="))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}

// handleGitHubWebhook rep els avisos de GitHub. Sense secret configurat no
// accepta res: l'endpoint no pot ser una porta perquè qualsevol faci
// treballar l'equip.
func (s *Server) handleGitHubWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	m := s.cfg.Team.Maintenance
	s.mu.Unlock()
	if strings.TrimSpace(m.WebhookSecret) == "" {
		http.Error(w, "webhook not configured (team.maintenance.webhook_secret)", http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		http.Error(w, "unreadable body", http.StatusBadRequest)
		return
	}
	if !validGitHubSignature(m.WebhookSecret, body, r.Header.Get("X-Hub-Signature-256")) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	var ev struct {
		Action string `json:"action"`
		Label  struct {
			Name string `json:"name"`
		} `json:"label"`
		Issue struct {
			Number  int    `json:"number"`
			HTMLURL string `json:"html_url"`
		} `json:"issue"`
		Comment struct {
			Body    string `json:"body"`
			HTMLURL string `json:"html_url"`
			ID      int64  `json:"id"`
		} `json:"comment"`
		Review struct {
			Body    string `json:"body"`
			HTMLURL string `json:"html_url"`
			ID      int64  `json:"id"`
		} `json:"review"`
		Sender struct {
			Login string `json:"login"`
		} `json:"sender"`
	}
	if err := json.Unmarshal(body, &ev); err != nil {
		http.Error(w, "bad JSON", http.StatusBadRequest)
		return
	}
	kind := r.Header.Get("X-GitHub-Event")
	out := map[string]any{"event": kind}
	switch kind {
	case "ping":
	case "issues":
		if ev.Action == "labeled" && strings.EqualFold(ev.Label.Name, m.MaintenanceLabel()) {
			out["maintenance"] = s.maintTick("webhook")
		}
	case "issue_comment", "pull_request_review_comment":
		if ev.Comment.Body != "" {
			s.mentionCalls("github:"+ev.Sender.Login, ev.Comment.Body, ev.Comment.HTMLURL, "gh:comment:"+strconv.FormatInt(ev.Comment.ID, 10), "github")
		}
	case "pull_request_review":
		if ev.Review.Body != "" {
			s.mentionCalls("github:"+ev.Sender.Login, ev.Review.Body, ev.Review.HTMLURL, "gh:review:"+strconv.FormatInt(ev.Review.ID, 10), "github")
		}
	}
	writeJSON(w, out)
}
