package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/llm"
)

// La memòria del vent, a les seves mans. Abans l'eina memory d'un vent era la
// de les notes d'un projecte de codi: quan algú li deia «actualitza la teva
// memòria», la buscava pel disc.

const windMemoryNoteMax = 300

func withWindMemorySpec(specs []llm.ToolSpec) []llm.ToolSpec {
	out := slices.Clone(specs)
	for i := range out {
		if out[i].Name == "memory" {
			out[i].Description = "Change what you remember about the user from one conversation to the next (the notes in your prompt). Use it when they ask you to remember, correct or forget something, and when they tell you something lasting that will matter another day or that contradicts a note. " +
				"note: one short standalone fact, in their language. replaces: the old notes it corrects or repeats, copied exactly; without note, they are forgotten. Never secrets or passing details. How to do a task goes in a skill instead."
			out[i].Parameters = map[string]any{"type": "object", "properties": map[string]any{
				"note":     map[string]any{"type": "string"},
				"replaces": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			}}
		}
	}
	return out
}

func (s *Server) windMemoryTool(windID, args string, compact bool) (string, error) {
	var a struct {
		Note     string   `json:"note"`
		Replaces []string `json:"replaces"`
	}
	if err := json.Unmarshal([]byte(args), &a); err != nil {
		return "", err
	}
	var add []string
	if a.Note = strings.TrimSpace(a.Note); a.Note != "" {
		add = []string{a.Note}
	}
	if len(add)+len(a.Replaces) == 0 {
		return "", errors.New("give a note to save, or the notes to forget in replaces")
	}
	if len([]rune(a.Note)) > windMemoryNoteMax {
		return "", fmt.Errorf("a note is one fact under %d characters", windMemoryNoteMax)
	}
	notes, missing, err := companion.EditWindMemory(s.windStateDir(), windID, add, a.Replaces)
	if err != nil {
		return "", err
	}
	out := "Memory updated."
	if compact && len(missing) == 0 {
		return out, nil
	}
	if len(missing) > 0 {
		out = "Some notes to replace were not found: " + strings.Join(missing, " | ") + ". Copy them exactly."
	}
	return out + " Your notes now:\n- " + strings.Join(notes, "\n- "), nil
}

// windChangedMemory diu si el vent ja ha tocat la memòria en aquest torn:
// llavors ja ha decidit què n'ha de quedar i no cal repassar-lo.
func windChangedMemory(turn []llm.Message) bool {
	for _, o := range agent.ToolOutcomes(turn) {
		if o.Call.Function.Name == "memory" && o.HasResult() && !o.Failed() {
			return true
		}
	}
	return false
}

// noteNumbers torna les posicions (de zero) de «1, 5» que existeixen.
func noteNumbers(text string, total int) (out []int) {
	for _, f := range strings.FieldsFunc(text, func(r rune) bool { return r < '0' || r > '9' }) {
		if n, err := strconv.Atoi(f); err == nil && n > 0 && n <= total {
			out = append(out, n-1)
		}
	}
	return out
}

// windMemoryTidyAt: per sobre d'això, la memòria s'endreça en segon pla (com a
// molt un cop al dia) en lloc de créixer fins que cauen les notes antigues.
const windMemoryTidyAt = 4 * 1024

var (
	windMemoryTidied sync.Map // ruta del vent -> time.Time
	tidyLine         = regexp.MustCompile(`(?i)^\W*(MERGE|DROP)\s+([\d,\s]+)(?::\s*(.+))?$`)
)

func (s *Server) tidyWindMemory(ctx context.Context, w companion.Wind, ask func(context.Context, string) (string, error)) {
	dir := s.windStateDir()
	old := companion.LoadWindMemory(dir, w.ID)
	if len(old) < windMemoryTidyAt {
		return
	}
	key := dir + "|" + w.ID
	if last, ok := windMemoryTidied.Load(key); ok && time.Since(last.(time.Time)) < 24*time.Hour {
		return
	}
	windMemoryTidied.Store(key, time.Now())
	notes := companion.WindMemoryNotes(dir, w.ID)
	var b strings.Builder
	b.WriteString("These are the notes " + w.Name + " keeps about the user, oldest first. Today is " + time.Now().Format("2006-01-02") + ". Tidy them without losing anything that is still true.\n" +
		"- Repeated or closely related notes: one line \"MERGE 3, 7, 12: one note\" that includes every detail of all of them.\n" +
		"- Notes that cannot both be true: MERGE them too. When one is clearly a later change, keep the later one (higher number). When you cannot tell, write \"To confirm with the user: \" and both versions.\n" +
		"- Notes only about a moment that has passed, or about the conversation instead of the user: one line \"DROP 5, 9\".\n" +
		"Leave the other notes out: they stay as they are. Use only what the notes say, in their language, without their numbers. Reply with those lines only, and DONE as the last one.\n")
	if name := s.windUserName(); name != "" {
		b.WriteString("The user's name is " + name + ".\n")
	}
	b.WriteString("\n")
	for i, n := range notes {
		fmt.Fprintf(&b, "%d. %s\n", i+1, n)
	}
	out, err := ask(ctx, b.String())
	if err != nil {
		return
	}
	if tidy := applyWindTidy(notes, out); len(tidy) < len(notes) {
		_ = companion.SwapWindMemory(dir, w.ID, old, tidy)
	}
}

// applyWindTidy aplica les línies MERGE i DROP. Cada nota es fa servir un sol
// cop, i la que no s'esmenta es queda com és. Sense el DONE del final la
// resposta s'ha tallat, potser a mitja nota: no s'aplica res.
func applyWindTidy(notes []string, out string) []string {
	if !strings.HasSuffix(strings.TrimSpace(out), "DONE") {
		return notes
	}
	next := slices.Clone(notes)
	used := map[int]bool{}
	for _, l := range strings.Split(out, "\n") {
		m := tidyLine.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		merge, text := strings.EqualFold(m[1], "MERGE"), strings.TrimSpace(m[3])
		if merge && companion.EmptyWindNote(text) {
			continue
		}
		last := -1
		for _, n := range noteNumbers(m[2], len(notes)) {
			if !used[n] {
				used[n] = true
				next[n] = ""
				last = max(last, n)
			}
		}
		if merge && last >= 0 {
			next[last] = text
		}
	}
	return slices.DeleteFunc(next, func(n string) bool { return n == "" })
}
