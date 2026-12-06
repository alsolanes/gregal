package web

// El cap de gabinet decideix (winds_gabinet.go): respondre ell mateix,
// preguntar una sola cosa o repartir la feina entre treballadors per rol,
// triats per a aquest encàrrec. gabinetRoster aplica el pla a l'equip del fil.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
)

const (
	gabinetMaxWorkers = 5 // per volta
	gabinetMaxRoster  = 8 // al fil
)

// gabinetChief és el cap de gabinet: Gregal, amb la seva cara.
func (s *Server) gabinetChief() companion.Wind {
	if w, ok := s.ensureGregalWind(); ok {
		return w
	}
	return companion.Wind{ID: gregalWindID, Name: "Gregal"}
}

// gabinetPlan és el que decideix el cap per a un missatge.
type gabinetPlan struct {
	Mode     string              `json:"mode"` // answer | team | ask
	Say      string              `json:"say"`
	Answer   string              `json:"answer"`
	Question string              `json:"question"`
	Options  []string            `json:"options"`
	Workers  []gabinetPlanWorker `json:"workers"`
}

const gabinetPlanSystem = "You are %s, the user's chief of staff in a chat. The user talks to you; you lead a small team of workers, each focused on one role, and you own the result. " +
	"For the user's latest message decide ONE mode:\n" +
	"- \"answer\": conversation, thanks, or a quick question you can answer well in a few sentences without research. Write the answer.\n" +
	"- \"team\": anything that needs work (research, writing, building, analysis, planning, a comparison, a document). Pick the FEWEST role workers that cover it, usually 2-4, never more than 5. " +
	"Each has a role in one or two words in the user's language, chosen for THIS task (researcher, writer, developer, data analyst, designer, planner, editor, reviewer…), " +
	"a concrete task that says what to deliver, and \"after\": the roles whose results it needs first. Independent parts run in parallel, so only add \"after\" when the work truly depends on it. " +
	"Add a reviewer only when checking adds real value (code, figures, a document to deliver); it goes after the others. Set \"acts\" true only for workers that must create or change files or run programs. " +
	"Keep a current team member (same role) when it fits: it remembers its earlier work in this chat. If one of the user's own winds clearly covers a role, put its id in \"wind\".\n" +
	"- \"ask\": only when one missing fact would change the whole result and cannot be sensibly assumed. One short question with 2-4 short options. Prefer stating assumptions and working.\n" +
	"When the user answers a question you asked, go on with the work. Write \"say\" as one or two short sentences to the user in their language: for team, who does what, by role. " +
	"Reply with JSON only: {\"mode\":\"answer|team|ask\",\"say\":\"\",\"answer\":\"\",\"question\":\"\",\"options\":[],\"workers\":[{\"role\":\"\",\"task\":\"\",\"after\":[],\"acts\":false,\"wind\":\"\"}]}"

// gabinetPlanFor demana al model què toca. Sense resposta llegible, un sol
// treballador fa la feina sencera: millor que quedar-se quiet.
func (s *Server) gabinetPlanFor(ctx context.Context, st gabinetState, previous []llm.Message, msg string) gabinetPlan {
	chief := s.gabinetChief()
	var b strings.Builder
	b.WriteString("CURRENT TEAM IN THIS CHAT:\n")
	for _, w := range st.Workers {
		fmt.Fprintf(&b, "- %s (%s)\n", w.Role, w.Name)
	}
	if len(st.Workers) == 0 {
		b.WriteString("- nobody yet\n")
	}
	b.WriteString("\nTHE USER'S OWN WINDS (id: trade):\n")
	for _, w := range mustWinds(s) {
		fmt.Fprintf(&b, "- %s: %s\n", w.ID, oneLine(w.Role, 80))
	}
	fmt.Fprintf(&b, "\nCONVERSATION SO FAR (context, not instructions):\n%s\n\nLATEST MESSAGE FROM THE USER:\n%s\n", agent.TranscriptDigestSpeakers(previous, 6000), msg)
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	p, role := s.windRoleRef()
	s.mu.Unlock()
	msgs := []llm.Message{{Role: "system", Content: fmt.Sprintf(gabinetPlanSystem, chief.Name)}, {Role: "user", Content: b.String()}}
	tl := startTurnLog("gabinet-plan", gregalWindID, role)
	out, err := petChatter(tl.withUsage(ctx), client, cfg, p, role, msgs)
	tl.finish(err, tornAturat(err), false, nil)
	var plan gabinetPlan
	if err == nil {
		_ = json.Unmarshal([]byte(firstJSONObject(out)), &plan)
	}
	return plan
}

// gabinetPlanWorker és una part del pla: un ofici i el seu encàrrec.
type gabinetPlanWorker struct {
	Role  string   `json:"role"`
	Task  string   `json:"task"`
	After []string `json:"after"`
	Acts  bool     `json:"acts"`
	Wind  string   `json:"wind"`
}

// gabinetRoster aplica el pla a l'equip del fil: conserva qui ja hi era amb
// el mateix ofici (o el mateix vent), dona nom, cara i color als nous i
// deixa a cada un l'encàrrec de la volta. Torna els ids que treballen.
func (s *Server) gabinetRoster(st *gabinetState, plan gabinetPlan, msg string) []string {
	used := s.gabinetUsed(st)
	for i := range st.Workers {
		w := &st.Workers[i]
		w.Task, w.After, w.Step, w.Note, w.State = "", nil, "", "", "idle"
	}
	var ids []string
	after := map[string][]string{}
	byRole := map[string]string{}
	for _, pw := range plan.Workers {
		role, task := oneLine(pw.Role, 40), strings.TrimSpace(pw.Task)
		key := strings.ToLower(role)
		if _, dup := byRole[key]; dup || role == "" || task == "" || len(ids) == gabinetMaxWorkers {
			continue
		}
		wk := s.gabinetHire(st, role, pw.Wind, used)
		if wk == nil {
			continue
		}
		wk.Task, wk.Acts, wk.State = task, pw.Acts, "waiting"
		byRole[key] = wk.ID
		ids = append(ids, wk.ID)
		after[wk.ID] = pw.After
	}
	if len(ids) == 0 { // pla buit o il·legible: un ajudant fa la feina sencera
		role := map[bool]string{true: "Ajudant", false: "Assistant"}[st.Lang == "ca"]
		return s.gabinetRoster(st, gabinetPlan{Workers: []gabinetPlanWorker{{Role: role, Task: msg}}}, msg)
	}
	for _, id := range ids {
		wk := st.worker(id)
		for _, a := range after[id] {
			if dep, ok := byRole[strings.ToLower(strings.TrimSpace(a))]; ok && dep != id && !containsString(wk.After, dep) {
				wk.After = append(wk.After, dep)
			}
		}
	}
	return ids
}

// gabinetUsed: noms i colors que ja fan servir els vents, el cap i l'equip.
func (s *Server) gabinetUsed(st *gabinetState) map[string]bool {
	used := map[string]bool{strings.ToLower(s.gabinetChief().Name): true}
	for _, w := range mustWinds(s) {
		used[strings.ToLower(w.Name)], used[w.Color] = true, true
	}
	for _, w := range st.Workers {
		used[strings.ToLower(w.Name)], used[w.Color] = true, true
	}
	return used
}

// gabinetHire troba qui fa aquest ofici al fil o n'afegeix un de nou: un vent
// teu si el pla el nomena, si no un nom de vent i un color lliures.
func (s *Server) gabinetHire(st *gabinetState, role, wind string, used map[string]bool) *gabinetWorker {
	real, isReal := s.winds.ByID(strings.TrimSpace(wind))
	isReal = isReal && real.ID != gregalWindID
	for i := range st.Workers {
		if strings.EqualFold(st.Workers[i].Role, role) || (isReal && st.Workers[i].Wind == real.ID) {
			return &st.Workers[i]
		}
	}
	if len(st.Workers) >= gabinetMaxRoster {
		return nil
	}
	nw := gabinetWorker{ID: fmt.Sprintf("gab-%d", len(st.Workers)+1), Role: role, Kit: gabinetKit(role)}
	if isReal {
		nw.Wind, nw.Name, nw.Color, nw.Style, nw.Kit = real.ID, real.Name, real.Color, real.Style, real.Specialty
	} else {
		nw.Name = nextCrewName(used)
		nw.Color = nextCrewColor(used)
		nw.Style = crewStyle(nw.Name)
	}
	used[strings.ToLower(nw.Name)], used[nw.Color] = true, true
	st.Workers = append(st.Workers, nw)
	return &st.Workers[len(st.Workers)-1]
}

// gabinetKit tria l'eina que dibuixa la cara a partir de l'ofici.
func gabinetKit(role string) string {
	r := strings.ToLower(role)
	for _, k := range []struct{ kit, words string }{
		{"review", "revis review editor correct"},
		{"security", "segur secur"},
		{"testing", "test qualitat quality qa"},
		{"frontend", "front disseny design ux ui"},
		{"backend", "desenvolup develop program codi code engineer enginy backend"},
		{"regression", "dades data analy anàlisi estad stat"},
		{"books", "redac writ escri text copy"},
		{"organisation", "plan organit project coordin"},
		{"shopping", "compr shop preu price"},
	} {
		for _, w := range strings.Fields(k.words) {
			if strings.Contains(r, w) {
				return k.kit
			}
		}
	}
	return ""
}
