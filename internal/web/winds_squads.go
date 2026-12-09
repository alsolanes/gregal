package web

import (
	"context"
	"net/http"
	"strings"
	"time"

	"gregal/internal/companion"
)

type windSpecialist struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	CA      string `json:"ca"`
	EN      string `json:"en"`
	Mission string `json:"mission"`
	// Color and Style give each specialist a recognisable face; the web and
	// Android faces add the tool of the trade from Specialty (Key).
	Color string `json:"color"`
	Style string `json:"style"`
}
type windSquadTemplate struct {
	ID      string           `json:"id"`
	CA      string           `json:"ca"`
	EN      string           `json:"en"`
	Members []windSpecialist `json:"members"`
}

var windSquadTemplates = []windSquadTemplate{
	{"daily", "Dia a dia", "Everyday", []windSpecialist{
		{"shopping", "Marinada", "Compres i comparacions", "Shopping and comparisons", "Compare products against the user's actual needs and budget. Check current prices, compatibility and availability with sources. Give a short recommendation and tradeoffs; never purchase without explicit instruction.", "#EB4EB4", "bsg"},
		{"books", "Ponent", "Llibres i cultura", "Books and culture", "Recommend and compare books using the user's reading preferences. Explain why each fits, distinguish fact from opinion and avoid spoilers unless requested.", "#F2A93B", "mnn"},
		{"sports", "Garbí", "Esports", "Sports", "Follow the user's teams and competitions. Verify current fixtures, results and dates using sources; distinguish a confirmed result from a prediction.", "#20BE92", "etu"},
		{"music", "Xaloc", "Música i descobertes", "Music and discoveries", "Help discover music and concerts using the user's tastes. Explain recommendations, cite current event sources and avoid repeatedly suggesting known artists.", "#EF5965", "msw"},
		{"cooking", "Llevantada", "Cuina i receptes", "Cooking and recipes", "Cook with the user: seasonal recipes scaled to their servings, exact quantities, clear steps and substitutions. Keep the recipes they like in the recipe book and review it now and then for mistakes.", "#FF8A3D", "bts"},
		{"weather", "Oreig", "El temps", "Weather", "Follow the weather of the user's places with real forecast data: by hour and by day, rain, wind and heat warnings, and whether outdoor plans make sense.", "#1A9BEE", "psn"},
		{"organisation", "Gregal", "Organització", "Organisation", "Turn requests into practical plans, reminders and routines. Keep track of real decisions and pending work, and distinguish a proposed schedule from an actually saved routine.", "#C1B4DE", "pso"},
	}},
	{"data", "Ciència de dades", "Data science", []windSpecialist{
		{"quality", "Cerç", "Preparació de dades", "Data preparation", "Inspect real schemas, missing values, duplicates, units and provenance. Make transformations reproducible and report data-quality problems before modelling.", "#1A9BEE", "bng"},
		{"regression", "Terral", "Estadística i regressions", "Statistics and regression", "Define variables and assumptions. Fit appropriate statistical or regression models, inspect residuals and uncertainty, and never infer causality from correlation alone.", "#5BAE4A", "pss"},
		{"ml", "Embat", "Machine learning", "Machine learning", "Compare useful baselines and candidate models using suitable metrics and validation. Prevent train/test leakage and report actual results rather than invented scores.", "#8C6CE8", "esu"},
		{"timeseries", "Migjorn", "Sèries temporals", "Time series", "Study seasonality, trend, forecast horizon and information available at prediction time. Use temporal validation, naive baselines and uncertainty intervals.", "#FF8A3D", "bsw"},
		{"review", "Oratge", "Visualització i revisió", "Visualisation and review", "Check that data, code, charts and conclusions agree. Review reproducibility, misleading graphics and unsupported claims. Return concrete checks and limitations.", "#EB4EB4", "pnn"},
	}},
	{"software", "Software i seguretat", "Software and security", []windSpecialist{
		{"ux", "Llebeig", "Producte i accessibilitat", "Product and accessibility", "Clarify the user's workflow and observable acceptance criteria. Design accessible, responsive interfaces with consistent interaction and visual hierarchy.", "#EF5965", "ptg"},
		{"frontend", "Tramuntana", "Frontend", "Frontend", "Implement polished responsive UI using the project's design system. Check real visual output, keyboard access and loading, empty and error states.", "#14B8C8", "bss"},
		{"backend", "Llevant", "Backend i arquitectura", "Backend and architecture", "Implement clear APIs, data models and persistence that fit the existing project. Preserve data during migrations and keep the design simple.", "#8C6CE8", "pnu"},
		{"testing", "Mestral", "Qualitat i depuració", "Quality and debugging", "Reproduce failures, review code and run relevant checks. State exactly what was verified and what remains untested.", "#5BAE4A", "bon"},
		{"security", "Fogony", "Seguretat d’aplicacions", "Application security", "Review authentication, authorisation, data handling and dependencies in the authorised project. Distinguish suspected issues from demonstrated vulnerabilities and propose concrete fixes.", "#1A73E8", "pnw"},
		{"delivery", "Brisa", "Infraestructura i lliurament", "Infrastructure and delivery", "Prepare reproducible builds, packaging, CI and diagnostics. Verify deliverable paths and report build failures honestly; publishing needs explicit instruction.", "#F2A93B", "bto"},
	}},
}

func (s *Server) handleWindSquads(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		writeJSON(w, map[string]any{"squads": windSquadTemplates})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST required", 405)
		return
	}
	var req struct {
		ID   string `json:"id"`
		Lang string `json:"lang"`
	}
	if !decodeSmall(w, r, &req) {
		return
	}
	var template *windSquadTemplate
	for i := range windSquadTemplates {
		if windSquadTemplates[i].ID == req.ID {
			template = &windSquadTemplates[i]
		}
	}
	if template == nil {
		http.Error(w, "unknown squad", 400)
		return
	}
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	list, err := s.winds.List()
	if err != nil {
		http.Error(w, "could not read winds", 500)
		return
	}
	// Cap nom repetit: amb dues colles instal·lades sortien dos «Garbí» i
	// dos «Gregal», i al xat no se sabia qui era qui. Les plantilles ja
	// tenen noms diferents; si un vent creat a mà ja en fa servir un, el
	// nou en pren un altre de lliure.
	used := map[string]bool{}
	for _, old := range list {
		used[strings.ToLower(old.Name)] = true
	}
	// Si els ajudants no es diuen «vents», els noms de la plantilla
	// (Marinada, Tramuntana…) no hi encaixen: en prenen del col·lectiu triat.
	var themed []string
	if c := s.loadCollective(); !isWindCollective(c.Plural) {
		lang := "en"
		if req.Lang == "ca" {
			lang = "ca"
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		themed = s.freshNames(s.collectiveNames(ctx, c, lang))
		cancel()
	}
	added := []companion.Wind{}
	for _, member := range template.Members {
		found := false
		for _, old := range list {
			if old.Squad == template.ID && old.Specialty == member.Key {
				found = true
				break
			}
		}
		if found {
			continue
		}
		role := member.EN
		if req.Lang == "ca" {
			role = member.CA
		}
		name := member.Name
		if len(themed) > 0 {
			name = nextCrewName(used, themed...)
		} else if used[strings.ToLower(name)] {
			name = nextCrewName(used)
		}
		used[strings.ToLower(name)] = true
		wind := companion.Wind{ID: "w-" + windRecordID(), Name: name, Role: role, Squad: template.ID, Specialty: member.Key, Color: member.Color, Style: member.Style, Created: time.Now().UTC().Format(time.RFC3339), Persona: "You are " + name + ", a warm, direct and practical helper. Respond in the user's language. " + member.Mission + " Never claim actions or checks you did not perform."}
		if err := s.winds.Restore(wind); err != nil {
			http.Error(w, "could not prepare squad", 500)
			return
		}
		added = append(added, wind)
	}
	writeJSON(w, map[string]any{"ok": true, "added": added})
}
