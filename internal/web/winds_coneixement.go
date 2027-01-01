package web

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

// Coneixements d'un vent (estil skill): al prompt només hi van les
// descripcions; el cos arriba quan el vent crida l'eina `skill`.
// Cada vent té la seva carpeta dins l'estat de l'usuari:
//
//	wind-skills/<ventID>/<nom>.md
//
//	---
//	nom: cuina-italiana
//	titol: Cuina italiana
//	descripcio: Receptes i tècniques de la cuina italiana.
//	---
//	<cos en markdown>
//
// Markdown a propòsit: l'usuari ho pot llegir i editar a mà, al mòbil
// (perfil del vent) o a l'escriptori, amb els mateixos fitxers.

// windSkillsDir és la carpeta de coneixements d'un vent.
func (s *Server) windSkillsDir(windID string) string {
	return filepath.Join(s.windStateDir(), "wind-skills", windID)
}

// windSkills torna els coneixements del vent ordenats per nom.
func (s *Server) windSkills(windID string) []skills.Skill {
	cat := skills.DeDir(s.windSkillsDir(windID))
	sort.Slice(cat, func(i, j int) bool { return cat[i].Nom < cat[j].Nom })
	return cat
}

// Listing, routing and choosing a trade only need the labels. The historical
// lessons file is the sole exception when calculating the old skill level.
func (s *Server) windHeaders(id string) []skills.Skill {
	headers := skills.HeadersIn(s.windSkillsDir(id))
	sort.SliceStable(headers, func(i, j int) bool { return headers[i].Nom < headers[j].Nom })
	return headers
}

func (s *Server) windLessonCount(id string, header skills.Skill) int {
	sk, _ := skills.OpenHeader(s.windSkillsDir(id), header, 0)
	return strings.Count(sk.Cos, "\n- ")
}

// windSkillsSystem és l'índex que va al prompt del vent: només noms i
// descripcions. El cos només arriba via l'eina `skill`. Les lliçons que
// Gregal apuntava sol abans de la 2.1.51 es conserven al perfil, però ja no
// s'anuncien al model.
func (s *Server) windSkillsSystem(windID string) string {
	return s.windSkillIndex(windID, true)
}

func (s *Server) windSkillIndex(windID string, includeGuides bool) string {
	dir := s.windSkillsDir(windID)
	own := skills.HeadersIn(dir)
	d, err := s.procedureShelf(windID)
	if err != nil {
		own = nil
	}
	now := time.Now().Unix()
	checks := d.revisionChecks(now, false)
	// Les que el vent es va desar per esquivar el prefix de les apps ja no
	// valen: Gregal el posa i el treu sol (agent.AppPrefixWorkaround).
	kept := own[:0:0]
	for _, sk := range own {
		if checks.matches(sk) {
			revision, ok := skills.OpenHeader(dir, sk, maxProcedureSize)
			if !ok || !d.Marks[procedureKey(windID, revision)].usable(now) {
				continue
			}
		}
		if sk.Nom != windLessonsSkill && !agent.AppPrefixWorkaround(sk.Nom+" "+sk.Descripcio) {
			kept = append(kept, sk)
		}
	}
	own = kept
	priority := map[string]bool{}
	for _, sk := range own {
		priority[sk.Nom] = true
	}
	if includeGuides {
		own = append(skills.ProductGuides(), own...)
	}
	idx := skills.WindIndex(windAndPersonalSkills(own, agent.DirsSkillsWith(s.userSkillsDirs(), "")), priority)
	if idx == "" {
		return ""
	}
	return "\n\n" + idx
}

// windMemorySystem és el que el vent recorda de l'usuari.
func (s *Server) windMemorySystem(windID string) string {
	mem := companion.LoadWindMemory(s.windStateDir(), windID)
	if strings.TrimSpace(mem) == "" {
		return ""
	}
	return "\n\nWHAT YOU REMEMBER ABOUT THE USER (your own notes, oldest first. What they say now wins, then what you can check, then the newest note. If notes conflict on something that matters now, ask briefly, then correct them with the memory tool. Never recite them):\n" + mem
}

// saveWindSkill desa un coneixement (nom normalitzat, escriptura atòmica).
func (s *Server) saveWindSkill(windID string, sk skills.Skill) error {
	if windID == "" || !validWindSkillName(sk.Nom) || sk.Descripcio == "" || sk.Cos == "" {
		return errBadSkill
	}
	dir := s.windSkillsDir(windID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("nom: " + sk.Nom + "\n")
	if sk.Titol != "" {
		b.WriteString("titol: " + sk.Titol + "\n")
	}
	b.WriteString("descripcio: " + sk.Descripcio + "\n")
	b.WriteString("---\n" + strings.TrimSpace(sk.Cos) + "\n")
	tmp, err := os.CreateTemp(dir, ".skill-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, sk.Nom+".md"))
}

func validWindSkillName(name string) bool {
	if strings.TrimSpace(name) == "" || len(name) > 160 || name == "." || name == ".." || strings.ContainsAny(name, "/\\<>:\"|?*\x00\r\n") {
		return false
	}
	for _, r := range name {
		if r < 32 {
			return false
		}
	}
	return true
}

var errBadSkill = skillError("coneixement incomplet: cal nom, descripció i cos")

// windLessonsSkill és el fitxer de les lliçons automàtiques d'abans.
const windLessonsSkill = "llicons-de-feina"

type skillError string

func (e skillError) Error() string { return string(e) }

// startWindMemoryLearn extreu en segon pla els fets duradors SOBRE
// L'USUARI (gustos, preferències, fets de converses). Ho fa sol, sense
// demanar permís; l'usuari ho veu i ho pot editar al perfil.
func (s *Server) startWindMemoryLearn(w companion.Wind, question, answer string) {
	revision := companion.WindMemoryRevision(s.windStateDir(), w.ID)
	goBackground(func() { s.windMemoryLearnRevision(w, question, answer, revision) })
}

// learnedReplaces: «[2, 5] fet nou» diu quines notes deixa velles.
var learnedReplaces = regexp.MustCompile(`^\[([\d,\s]+)\]\s*(.+)$`)

func (s *Server) windMemoryLearnRevision(w companion.Wind, question, answer string, revision uint64) (learned []string) {
	// Even when a writing task also needed tools, example recipients and
	// signatures should never be learned as a permanent user identity.
	if _, explicit := draftText(question); explicit || windDraftStart.MatchString(foldText(strings.TrimSpace(question))) {
		return
	}
	defer func() { _ = recover() }() // la memòria no pot tombar el xat
	p, role, ok := s.windSideRoleRef()
	if !ok {
		return
	}
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	var b strings.Builder
	b.WriteString("You track what " + w.Name + " knows ABOUT THE USER (tastes, preferences, durable personal facts — never topic facts, never chit-chat).\n")
	b.WriteString("From the exchange below, extract DURABLE facts about the user. Reply ONLY with bullet lines starting with '- ', one fact per line, max 3 lines, in the user's language and the third person.\n")
	b.WriteString("If nothing is durable about the user, reply exactly NONE on its own, without a bullet.\n")
	// Amb DeepSeek, un informe sobre «un pis a Barcelona» que suposava 85 m²
	// i gas va acabar desat com a «Té un pis de 85 m² amb calefacció de gas».
	b.WriteString("Only what the USER states about themselves in their own words counts. Never describe the conversation (\"asks about…\", \"wants to know…\", \"was told…\"): a question or a topic they are curious about today is not a fact about them. " +
		"A single task they asked for (a script, a report, a fix) is not a durable fact about them. Most messages contain nothing durable: then reply NONE.\n")
	known := companion.WindMemoryNotes(s.windStateDir(), w.ID)
	if len(known) > 0 {
		b.WriteString("\nAlready known, oldest first (do NOT repeat these). If a new fact makes some of them false or outdated, or says the same better, put the numbers of all of them first, like \"- [2, 5] the new fact\":\n")
		for i, k := range known {
			fmt.Fprintf(&b, "%d. %s\n", i+1, k)
		}
	}
	// Només el que ha escrit la persona: la resposta del vent pot portar
	// suposicions o, pitjor, dades inventades, i acabaven desades com a fets.
	b.WriteString("\nWhat the user wrote:\n" + question)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	ask := func(ctx context.Context, prompt string) (string, error) {
		return windLearnLoop(s, backgroundModelCtx(ctx), client, cfg, p, role, []llm.Message{{Role: "user", Content: prompt}})
	}
	out, err := ask(ctx, b.String())
	if err != nil {
		return
	}
	facts, superseded := windLearnedFacts(out, known)
	learned, err = companion.LearnWindMemory(s.windStateDir(), w.ID, revision, facts, superseded)
	if err != nil {
		return nil
	}
	// Endreçar-la és més llarg que aprendre'n un fet: límits propis.
	role.MaxTokens = max(role.MaxTokens, 8192)
	tctx, stop := context.WithTimeout(context.Background(), 5*time.Minute)
	defer stop()
	s.tidyWindMemory(tctx, w, ask)
	return learned
}

// Only count a validated fact and only then apply its replacement numbers.
// "- [1] None" must not consume a slot or delete the user's first note.
func windLearnedFacts(raw string, known []string) (facts, superseded []string) {
	for line := range strings.SplitSeq(raw, "\n") {
		fact, ok := strings.CutPrefix(strings.TrimSpace(line), "- ")
		if !ok {
			continue
		}
		var replaces string
		if m := learnedReplaces.FindStringSubmatch(strings.TrimSpace(fact)); m != nil {
			replaces, fact = m[1], m[2]
		}
		fact = strings.Join(strings.Fields(fact), " ")
		if companion.EmptyWindNote(fact) || len([]rune(fact)) > windMemoryNoteMax {
			continue
		}
		facts = append(facts, fact)
		for _, n := range noteNumbers(replaces, len(known)) {
			superseded = append(superseded, known[n])
		}
		if len(facts) == 3 {
			break
		}
	}
	return facts, superseded
}

// --- Endpoints (mòbil, escriptori i edició a mà comparteixen fitxers) ---

func (s *Server) handleWindMemoria(w http.ResponseWriter, r *http.Request) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	switch r.Method {
	case http.MethodGet:
		id := strings.TrimSpace(r.URL.Query().Get("wind"))
		if _, ok := s.winds.ByID(id); !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"wind": id, "memoria": companion.LoadWindMemory(s.windStateDir(), id)})
	case http.MethodPut:
		var req struct {
			Wind    string `json:"wind"`
			Memoria string `json:"memoria"`
		}
		if !decodeSmall(w, r, &req) {
			return
		}
		if _, ok := s.winds.ByID(strings.TrimSpace(req.Wind)); !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		if err := companion.ReplaceWindMemory(s.windStateDir(), strings.TrimSpace(req.Wind), req.Memoria); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleWindConeixements(w http.ResponseWriter, r *http.Request) {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	switch r.Method {
	case http.MethodGet:
		id := strings.TrimSpace(r.URL.Query().Get("wind"))
		if _, ok := s.winds.ByID(id); !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		type resum struct {
			Nom        string `json:"nom"`
			Titol      string `json:"titol"`
			Descripcio string `json:"descripcio"`
		}
		var out []resum
		for _, sk := range s.windHeaders(id) {
			out = append(out, resum{sk.Nom, sk.Titol, sk.Descripcio})
		}
		writeJSON(w, map[string]any{"wind": id, "coneixements": out})
	case http.MethodPut:
		var req struct {
			Wind       string `json:"wind"`
			Nom        string `json:"nom"`
			Titol      string `json:"titol"`
			Descripcio string `json:"descripcio"`
			Cos        string `json:"cos"`
		}
		if !decodeSmall(w, r, &req) {
			return
		}
		id := strings.TrimSpace(req.Wind)
		if _, ok := s.winds.ByID(id); !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		sk := skills.Skill{
			Nom:        skills.Normalitza(req.Nom),
			Titol:      strings.TrimSpace(req.Titol),
			Descripcio: strings.TrimSpace(req.Descripcio),
			Cos:        strings.TrimSpace(req.Cos),
		}
		if err := s.saveWindSkill(id, sk); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.protectShelf(id, sk.Nom, false); err != nil {
			http.Error(w, "cannot protect knowledge", 500)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "nom": sk.Nom})
	case http.MethodDelete:
		var req struct {
			Wind string `json:"wind"`
			Nom  string `json:"nom"`
		}
		if !decodeSmall(w, r, &req) {
			return
		}
		id := strings.TrimSpace(req.Wind)
		if _, ok := s.winds.ByID(id); !ok {
			http.Error(w, "unknown wind", http.StatusBadRequest)
			return
		}
		nom := skills.Normalitza(req.Nom)
		if nom == "" || strings.ContainsAny(nom, "/\\") {
			http.Error(w, "bad nom", http.StatusBadRequest)
			return
		}
		if err := os.Remove(filepath.Join(s.windSkillsDir(id), nom+".md")); err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if err := s.protectShelf(id, nom, true); err != nil {
			http.Error(w, "cannot forget knowledge", 500)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleWindConeixement(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("wind"))
	nom := skills.Normalitza(r.URL.Query().Get("nom"))
	if _, ok := s.winds.ByID(id); !ok || nom == "" {
		http.Error(w, "unknown wind o nom", http.StatusBadRequest)
		return
	}
	for _, h := range s.windHeaders(id) {
		if h.Nom == nom {
			sk, ok := skills.OpenHeader(s.windSkillsDir(id), h, 0)
			if !ok {
				break
			}
			writeJSON(w, map[string]any{"wind": id, "nom": sk.Nom, "titol": sk.Titol, "descripcio": sk.Descripcio, "cos": sk.Cos})
			return
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

// handleWindsResum serveix tots els vents amb rol i índex de coneixements:
// un sol cop per pintar el selector de membres (nom + de què és expert).
func (s *Server) handleWindsResum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	winds, _ := s.winds.List()
	out := make([]map[string]any, 0, len(winds))
	for _, wind := range winds {
		breus := make([]map[string]string, 0)
		for _, c := range skills.HeadersIn(s.windSkillsDir(wind.ID)) {
			breus = append(breus, map[string]string{"nom": c.Nom, "titol": c.Titol, "descripcio": c.Descripcio})
		}
		out = append(out, map[string]any{"id": wind.ID, "nom": wind.Name, "rol": wind.Role, "coneixements": breus})
	}
	writeJSON(w, map[string]any{"vents": out})
}

// windAndPersonalSkills ajunta els coneixements del vent amb les skills de
// la persona (~/.config/gregal/skills, també les importades de Hermes): els
// vents les han de veure com Codi. Amb el mateix nom mana la de la persona,
// com quan l'eina `skill` en busca una (agent.DirsSkillsWith).
func windAndPersonalSkills(wind []skills.Skill, personal []string) []skills.Skill {
	per := map[string]skills.Skill{}
	for _, sk := range wind {
		per[sk.Nom] = sk
	}
	for _, d := range personal {
		for _, sk := range skills.HeadersIn(d) {
			per[sk.Nom] = sk
		}
	}
	out := make([]skills.Skill, 0, len(per))
	for _, sk := range per {
		out = append(out, sk)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nom < out[j].Nom })
	return out
}
