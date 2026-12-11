package web

// El cap de gabinet ajunta el que ha fet l'equip (winds_gabinet.go) en una
// sola resposta i decideix si cal preguntar res a la persona o fer una altra
// volta sola (línies de control ASK / NEXT al final).

import (
	"context"
	"fmt"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
)

const gabinetMergeSystem = "You are %s, the user's chief of staff. Your team just finished their parts of the user's request; their results are below. " +
	"Write ONE reply to the user in their language and in your own voice: lead with the outcome, then merge what they found (keep the useful details, figures, links, files and cards; " +
	"where they disagree, say which you trust and why). Do not paste their texts one after another and do not describe the process; at most one short closing line saying who did what. " +
	"Then, only if needed, end with ONE control line:\n" +
	"«ASK: <question> | <option> | <option>» when a decision truly needs the user (a worker's NEEDS USER line, a choice that changes the result);\n" +
	"«NEXT: <what the team must do now>» when important work is still missing or a reviewer found problems that the team can fix without the user (it runs at once).\n" +
	"Check the results against EVERY part of the request: a file, screen or feature the user asked for that nobody delivered is missing work (NEXT), not done. " +
	"Never say tests pass or that something works unless a worker actually ran it; if nobody could, say so plainly.\n" +
	"No control line when the work is done."

// gabinetMerge: una crida sense eines que ajunta els resultats. Torna el text
// per a la persona i, si n'hi ha, la volta següent o la pregunta.
func (s *Server) gabinetMerge(ctx context.Context, th gabinetThread, st gabinetState, previous []llm.Message, msg string, ids []string, results map[string]string) (text, next, question string, options []string) {
	chief := s.gabinetChief()
	var b strings.Builder
	fmt.Fprintf(&b, "%sCONVERSATION SO FAR (context):\n%s\n\nTHE REQUEST:\n%s\n\n", th.audience(), agent.TranscriptDigestSpeakers(previous, 5000), msg)
	var only string
	for _, id := range ids {
		w, r := st.worker(id), results[id]
		if w == nil || r == "" {
			continue
		}
		only = r
		fmt.Fprintf(&b, "=== %s (%s) — task: %s ===\n%s\n\n", w.Name, w.Role, oneLine(w.Task, 300), clipRunes(r, 9000))
	}
	b.WriteString("Write your reply now.")
	s.mu.Lock()
	cfg, client := s.cfg, s.client
	s.mu.Unlock()
	p, role := s.gabinetChiefRole()
	tl := startTurnLog("gabinet-merge", chief.ID, role)
	mctx, cancel := context.WithTimeout(ctx, gabinetChiefTimeout)
	defer cancel()
	out, err := petChatter(tl.withUsage(mctx), client, cfg, p, role, []llm.Message{
		{Role: "system", Content: fmt.Sprintf(gabinetMergeSystem, chief.Name) + companion.ReplyLanguageBrief(msg)},
		{Role: "user", Content: b.String()}})
	tl.finish(err, tornAturat(err), false, nil)
	out = stripQuoteTrim(out)
	if err != nil || out == "" {
		if len(results) == 1 {
			return only, "", "", nil
		}
		if st.Lang == "ca" {
			return "L'equip ha acabat; tens el detall de cada part just a sobre.", "", "", nil
		}
		return "The team is done; each part is just above.", "", "", nil
	}
	return gabinetControl(out)
}

// gabinetControl separa la línia de control (ASK/NEXT) del text.
func gabinetControl(out string) (text, next, question string, options []string) {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for len(lines) > 0 {
		last := strings.Trim(strings.TrimSpace(lines[len(lines)-1]), "«»*_`")
		upper := strings.ToUpper(last)
		switch {
		case strings.HasPrefix(upper, "ASK:"):
			parts := strings.Split(strings.TrimSpace(last[4:]), "|")
			question = strings.TrimSpace(parts[0])
			for _, o := range parts[1:] {
				options = append(options, strings.TrimSpace(o))
			}
		case strings.HasPrefix(upper, "NEXT:"):
			next = strings.TrimSpace(last[5:])
		case last == "":
		default:
			return strings.TrimSpace(strings.Join(lines, "\n")), next, question, options
		}
		lines = lines[:len(lines)-1]
	}
	return "", next, question, options
}
