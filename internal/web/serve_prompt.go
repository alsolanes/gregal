package web

import (
	"context"
	"fmt"
	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
	"gregal/internal/verify"
	"path/filepath"
	"strings"
	"time"
)

func (s *Server) sysPrompt() string { return s.sysPromptAmb(s.mode, s.cwd) }

// sysPromptAmb és el system prompt per a un mode concret (un torn pot
// anar més restringit que la sessió: vegeu handleAgent). Rep el workspace
// efectiu del torn perquè el model vegi el projecte on realment treballa,
// no el de la sessió quan un client delega des d'un altre directori.
//
// El prompt queda congelat a la sessió (s.prefix): el resum de compactació
// viu a la conversa i els canvis de memòria o skills arriben com a nota
// amb la tasca següent (sysPromptNovetats), perquè el prefix que reaprofita
// la caché del model no canviï d'un torn a l'altre.
func (s *Server) sysPromptAmb(mode, workspace string) string {
	base, ctxProj, build := s.sysPromptParts(mode, workspace)
	return s.prefix.Sys(base, ctxProj, build)
}

// sysPromptNovetats és la nota per a la tasca nova si la memòria, les
// skills o el coneixement del projecte han canviat ("" si no).
func (s *Server) sysPromptNovetats(mode, workspace string) string {
	base, ctxProj, _ := s.sysPromptParts(mode, workspace)
	return s.prefix.Novetats(base, ctxProj)
}

// sysPromptParts separa el system prompt en la part que depèn del mode i
// del workspace (base), la dels fitxers del projecte (ctxProj) i com es
// munta.
func (s *Server) sysPromptParts(mode, workspace string) (base, ctxProj string, build func(string) string) {
	prompt := agent.AmbOwnership(agent.PromptForModel(s.cfg.SystemPrompt(), mode, s.cfg.CompactCode()), s.cfg, mode)
	project := filepath.Base(filepath.Clean(workspace))
	fets := fmt.Sprintf(`WORKSPACE FACTS (authoritative, do not infer them):
- Working directory: %q
- Current project: %q
- You have no implicit list of files, folders or other projects.

Do not invent project names, files, results or content. If you are asked
what is in the project, check it first with the available tools
(glob/read/grep) and cite what you checked. In chat mode, if you cannot
inspect the disk, say explicitly that you cannot know instead of making it up.`, workspace, project)
	// Les regles de gràfics (~2,3 KB) només van fixes al system del xat; a
	// la resta de modes arriben amb la tasca quan parla de gràfics
	// (plotNoteFor), perquè no inflin cada torn de codi.
	plot := ""
	if plotInSystem(mode) {
		plot = strings.TrimPrefix(plotPrompt, "\n\n")
	}
	// La comparació en fitxes és curta i va a tots els modes, com als vents:
	// el model ha de saber que la té abans que li demanin comparar.
	compare := "The Gregal web, desktop and Android chat render comparison cards: one short sentence, the fence, a NEW line with one JSON object, the closing fence. " + companion.CompareGuide
	// Fets i memòria del projecte van abans de la directiva d'idioma, que
	// ha de tancar el prompt (agent.AmbContext).
	build = func(c string) string { return agent.AmbContext(prompt, plot, compare, fets, c) }
	return prompt + "\x00" + plot + "\x00" + compare + "\x00" + fets, agent.ContextProjecteExtra(workspace, s.id, s.userSkillsDirs()...), build
}

// compactaSiCal resumeix la conversa quan l'estimació passa del llindar de
// la finestra i deixa només els darrers missatges. Es crida abans de cada
// torn: així el torn que ve ja hi cap, en comptes d'assabentar-nos que no
// hi cabia quan el model retalla o peta.
//
// Cal cridar-la SENSE el mutex: fa una crida al model. Si el resum falla no
// passa res —continuem amb la conversa llarga—, perquè quedar-se sense
// resum és molest i perdre el torn ho és molt més.
func (s *Server) compactaSiCal(ctx context.Context, p config.Provider, role config.Role, emet func(string, any)) {
	s.mu.Lock()
	convo := append([]llm.Message(nil), s.convo...)
	sys := s.sysPrompt()
	s.mu.Unlock()
	hist := append([]llm.Message{{Role: "system", Content: sys}}, convo...)
	if !agent.NeedsCompact(agent.EstimaCalibrat(role.Model, hist), agent.Budget(s.cfg, role)) {
		return
	}
	cctx, cancel := context.WithTimeout(ctx, 900*time.Second)
	defer cancel()
	// El resum anterior ja és el primer missatge de convo (MissatgeResum):
	// el nou l'incorpora.
	font := append([]llm.Message(nil), convo...)
	resum, err := agent.Summarize(cctx, s.client, s.cfg.PrimTarget(p, role), s.cfg.FallbackTarget(role), font, s.cfg.Lang())
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// El torn està serialitzat, però si mentrestant la conversa s'ha
	// escurçat (un rewind) no la retallem més: el resum ja no la descriu.
	if len(s.convo) < len(convo) {
		return
	}
	abans := len(s.convo)
	// El resum nou ja incorpora l'anterior. Substituir-lo manté el prompt
	// acotat al llarg de centenars de tasques i en reprendre sessions.
	// 16.000 runes: hi cap un resum sencer de summarizeMaxTokens (4.096).
	if r := []rune(resum); len(r) > 16000 {
		resum = "[oldest part of the summary truncated]\n" + string(r[len(r)-16000:])
	}
	s.compacted = resum
	// Resum al davant com a missatge marcat i la cua sense mapes vells
	// (tots de cop: la compactació ja reescriu el principi), i el system
	// es refà amb el context del projecte d'ara.
	s.convo = agent.CompactaConvo(s.convo, resum, 4)
	s.lastPrompt.Store(0)
	s.prefix.Reset()
	if emet != nil {
		emet("compact", map[string]int{"abans": abans, "despres": len(s.convo)})
	}
}

func (s *Server) autoVerify() bool {
	return s.cfg.Verify.Mode == "auto" || s.cfg.Verify.Mode == "both" || s.cfg.Verify.Mode == "strict"
}

func (s *Server) transcriptTail(n int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	msgs := s.convo
	if len(msgs) > n {
		msgs = msgs[len(msgs)-n:]
	}
	var b strings.Builder
	for _, m := range msgs {
		b.WriteString(m.Role + ": " + m.Content + "\n")
	}
	return b.String()
}

// transcriptView retorna els últims n missatges de conversa i eines per
// reconstruir tant el fil com el flux de treball en canviar de pestanya.
// Notes que tanquen un torn que no ha acabat. Són per al model (que no el
// reprengui pel seu compte): a la conversa que es pinta no hi han de sortir,
// i en reprendre-la al mòbil semblava que Gregal les hagués dit.
const (
	turnFailedNote  = "[This request did not finish: it failed with an error. Do not resume it unless the user asks again.]"
	turnStoppedNote = "[Stopped by the user before finishing. Do not continue this request unless the user asks for it again.]"
)

// esNotaDeTorn diu si el missatge és una d'aquestes notes.
func esNotaDeTorn(m llm.Message) bool {
	if m.Role != "assistant" {
		return false
	}
	c := strings.TrimSpace(m.Content)
	return c == turnFailedNote || c == turnStoppedNote
}

//nolint:gocyclo // pre-existing complexity, tracked as tech debt
func transcriptView(convo []llm.Message, n int) []map[string]any {
	if n > 0 && len(convo) > n {
		convo = convo[len(convo)-n:]
	}
	out := make([]map[string]any, 0, len(convo))
	for _, m := range convo {
		if m.Role != "user" && m.Role != "assistant" && m.Role != "tool" {
			continue
		}
		if agent.EsResum(m) || esNotaDeTorn(m) {
			continue
		}
		if strings.TrimSpace(m.Content) == "" && len(m.ToolCalls) == 0 {
			continue
		}
		// El mapa del projecte és per al model: a la bombolla, el que va
		// escriure la persona.
		content := m.Content
		switch m.Role {
		case "user":
			content = agent.SenseMapa(content)
		case "tool":
			// La marca de contingut extern és per al model (agent/extern.go).
			content = agent.SenseMarcaExterna(content)
		}
		item := map[string]any{"role": m.Role, "content": content}
		if len(m.ToolCalls) > 0 {
			item["tool_calls"] = m.ToolCalls
		}
		if m.ToolCallID != "" {
			item["tool_call_id"] = m.ToolCallID
		}
		if m.Name != "" {
			item["name"] = m.Name
		}
		out = append(out, item)
	}
	return out
}

// resumeTranscript és la conversa desada tal com la veuen els clients en
// reprendre-la: el mateix format de missatge (Android el llegeix cru), però
// sense el mapa del projecte enganxat a les tasques, que és per al model i
// a la bombolla sortia com si l'hagués escrit la persona.
func resumeTranscript(convo []llm.Message) []llm.Message {
	out := make([]llm.Message, 0, len(convo))
	for _, m := range convo {
		if agent.EsResum(m) || esNotaDeTorn(m) {
			// El resum de compactació i les notes de torn són per al model.
			continue
		}
		switch m.Role {
		case "user":
			m.Content = agent.SenseMapa(m.Content)
		case "tool":
			m.Content = agent.SenseMarcaExterna(m.Content)
		}
		out = append(out, m)
	}
	return out
}

func (s *Server) emitVerify(emit func(string, any), workspace string) string {
	emit("verify_start", map[string]string{})
	r := s.cfg.Roles["reviewer"]
	p := s.cfg.Providers[r.Provider]
	// El que veurà el revisor es prepara ABANS d'engegar el seu rellotge: el
	// diff es calculava dins de la crida, quan el termini ja corria, i un git
	// lent el consumia sencer (el revisor fallava amb «context deadline
	// exceeded» sense haver arribat a preguntar res).
	transcript, diff := s.transcriptTail(6), tools.GitDiff(workspace)
	ctx, cancel := context.WithTimeout(context.Background(), 900*time.Second)
	defer cancel()
	// El veredicte és una línia i uns punts: sense «think» al rol revisor,
	// sense raonament llarg (els models que pensen per defecte hi gastaven
	// segons a cada torn amb canvis). Un think explícit al rol es respecta.
	think := r.Think
	if think == "" {
		think = "no"
	}
	ctx = llm.WithThink(ctx, think)
	v, raw, err := verify.Run(ctx, s.client, p, r, transcript, diff, s.cfg.Lang())
	if err != nil {
		emit("verify", map[string]string{"verdict": "error", "detail": err.Error()})
		return "error"
	}
	vs := verdictStr(v)
	emit("verify", map[string]string{"verdict": vs, "detail": raw})
	return vs
}

// feinaDeVeritat diu si un torn ha canviat alguna cosa: escriptures al
// journal o un diff git diferent del d'abans del torn. Comparar amb el
// diff d'abans (i no només mirar si n'hi ha) fa que en un repo amb canvis
// pendents una pregunta no dispari el revisor.
func feinaDeVeritat(journalAbans, journalAra int, diffAbans, diffAra string) bool {
	return journalAra > journalAbans || diffAra != diffAbans
}

// verdictStr resumeix el veredicte per la UI.
func verdictStr(v verify.Verdict) string {
	if v.Approved {
		return "APROVAT: " + v.Summary
	}
	return "CAL REVISAR: " + v.Summary
}

// --- agent ---
