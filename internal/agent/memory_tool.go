package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// L'eina memory: l'agent llegeix i manté les notes persistents del
// projecte (.gregal/memory.md). En desar, la comparació la fa el mateix
// agent: si hi ha records que parlen del mateix, l'eina no desa res i els
// hi ensenya; ell decideix si és una actualització (update), si el
// contradiu (pregunta a la persona i després resolve o update) o si és una
// altra cosa (save amb force). Les contradiccions que la memòria
// automàtica ha deixat pendents també es resolen aquí.

func memoryToolSpec() llm.ToolSpec {
	str := map[string]any{"type": "string"}
	return llm.ToolSpec{Name: "memory", Description: "The persistent notes of this project (.gregal/memory.md), loaded into your prompt every session. Actions: " +
		"list (optional query); " +
		"save (type, text: one standalone line under 200 characters; type is preferencia, context, decisio, convencio, ordre, parany or altre); " +
		"update (id, text, optional type: rewrite a saved record that changed); " +
		"resolve (id of a pending record, keep = new | old | both); " +
		"forget (id). " +
		"Save only durable facts that will matter in future sessions, never secrets or temporary state. " +
		"When save answers that similar records exist, nothing was saved: if the new note just restates one, do nothing; if it refines one, call update with that id; if it contradicts one, ask the user which is right before changing anything, then update or forget; if it is about something else, call save again with force=true. " +
		"Pending records in your prompt are contradictions found automatically: ask the user and then call resolve.",
		Parameters: map[string]any{"type": "object", "properties": map[string]any{
			"action": map[string]any{"type": "string", "enum": []string{"list", "save", "update", "resolve", "forget"}},
			"id":     str, "text": str, "type": str, "query": str,
			"keep":  map[string]any{"type": "string", "enum": []string{config.KeepNew, config.KeepOld, config.KeepBoth}},
			"force": map[string]any{"type": "boolean"},
		}, "required": []string{"action"}}}
}

type memoryArgs struct {
	Action string `json:"action"`
	ID     string `json:"id"`
	Text   string `json:"text"`
	Type   string `json:"type"`
	Query  string `json:"query"`
	Keep   string `json:"keep"`
	Force  bool   `json:"force"`
}

// MemoryToolWrites diu si la crida canvia la memòria (per als modes de
// només lectura).
func MemoryToolWrites(argsJSON string) bool {
	var a memoryArgs
	_ = json.Unmarshal([]byte(argsJSON), &a)
	return a.Action != "list"
}

func recordLine(r config.Record) string {
	s := fmt.Sprintf("%s [%s] %s (created %s, reviewed %s)", r.ID, r.Type, r.Text, orDash(r.Created), orDash(r.Reviewed))
	if r.Stale {
		s += " STALE"
	}
	if r.Conflict != "" {
		s += " PENDING: contradicts " + r.Conflict
	}
	return s
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

var memoryActions = map[string]func(path string, a memoryArgs) (string, error){
	"list": memoryList, "": memoryList, "save": memorySave, "update": memoryUpdate,
	"resolve": memoryResolve, "forget": memoryForget,
}

func memoryExec(dir, argsJSON string) (string, error) {
	var a memoryArgs
	if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
		return "", err
	}
	path := config.ProjectMemoryPath(procDirOr(dir))
	if path == "" {
		return "", errors.New("this session has no project folder, so there are no project notes")
	}
	fn, ok := memoryActions[a.Action]
	if !ok {
		return "", fmt.Errorf("unknown memory action %q", a.Action)
	}
	return fn(path, a)
}

func memoryList(path string, a memoryArgs) (string, error) {
	q := strings.ToLower(strings.TrimSpace(a.Query))
	var b strings.Builder
	n := 0
	for _, r := range config.LoadMemoryDoc(path).Ordered() {
		if q != "" && !strings.Contains(strings.ToLower(r.Text+" "+r.Type), q) {
			continue
		}
		b.WriteString(recordLine(r) + "\n")
		n++
	}
	if n == 0 && q != "" {
		return "No project notes match «" + a.Query + "».", nil
	}
	if n == 0 {
		return "No project notes yet.", nil
	}
	return fmt.Sprintf("%d notes in %s:\n%s", n, path, b.String()), nil
}

// similarWarning és la resposta de save quan hi ha records que parlen del
// mateix ("" si no n'hi ha): l'agent decideix què fer.
func similarWarning(path, text string) string {
	d := config.LoadMemoryDoc(path)
	if hasSameRecord(d, text) {
		return ""
	}
	similar := d.SimilarRecords(text)
	if len(similar) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("NOT SAVED: similar records exist. If the new note restates one, do nothing; if it refines one, call update with its id; if it contradicts one, ask the user which is right first; if it is about something else, save again with force=true.\n")
	for i, r := range similar {
		if i == maxJudgeCandidates {
			break
		}
		b.WriteString("- " + recordLine(r) + "\n")
	}
	return b.String()
}

func memorySave(path string, a memoryArgs) (string, error) {
	text := strings.Join(strings.Fields(a.Text), " ")
	if text == "" {
		return "", errors.New("save needs text")
	}
	if len([]rune(text)) > maxNoteChars {
		return "", fmt.Errorf("a note is one line under %d characters", maxNoteChars)
	}
	if !a.Force {
		if w := similarWarning(path, text); w != "" {
			return w, nil
		}
	}
	var res config.SaveResult
	err := config.UpdateMemoryFile(path, func(d *config.MemoryDoc) error {
		res = d.AddRecord(config.NewRecord(a.Type, text))
		return nil
	})
	switch {
	case err != nil:
		return "", err
	case res.Action == config.SaveRefreshed:
		return "Already saved as " + res.Record.ID + "; marked as reviewed today.", nil
	case res.Action == config.SaveUpdated:
		return "Updated " + res.Record.ID + ": " + res.Record.Text, nil
	}
	return "Saved " + res.Record.ID + " [" + res.Record.Type + "]: " + res.Record.Text, nil
}

func memoryUpdate(path string, a memoryArgs) (string, error) {
	text := strings.Join(strings.Fields(a.Text), " ")
	if a.ID == "" || text == "" {
		return "", errors.New("update needs id and text")
	}
	var res config.SaveResult
	err := config.UpdateMemoryFile(path, func(d *config.MemoryDoc) error {
		var ok bool
		if res, ok = d.UpdateRecord(a.ID, a.Type, text); !ok {
			return fmt.Errorf("no record with id %s", a.ID)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return "Updated " + res.Record.ID + ": " + res.Record.Text + " (was: " + res.Previous.Text + ")", nil
}

func memoryResolve(path string, a memoryArgs) (string, error) {
	if a.ID == "" || (a.Keep != config.KeepNew && a.Keep != config.KeepOld && a.Keep != config.KeepBoth) {
		return "", errors.New("resolve needs id and keep = new, old or both")
	}
	var kept config.Record
	err := config.UpdateMemoryFile(path, func(d *config.MemoryDoc) error {
		r, ok := d.ResolveConflict(a.ID, a.Keep)
		if !ok {
			return fmt.Errorf("no pending record with id %s", a.ID)
		}
		kept = r
		return nil
	})
	switch {
	case err != nil:
		return "", err
	case kept.ID == "":
		return "Resolved: the pending note was discarded.", nil
	}
	return "Resolved: " + recordLine(kept), nil
}

func memoryForget(path string, a memoryArgs) (string, error) {
	if a.ID == "" {
		return "", errors.New("forget needs id")
	}
	var gone config.Record
	err := config.UpdateMemoryFile(path, func(d *config.MemoryDoc) error {
		r, ok := d.Find(a.ID)
		if !ok {
			return fmt.Errorf("no record with id %s", a.ID)
		}
		gone = r
		d.RemoveRecord(a.ID)
		return nil
	})
	if err != nil {
		return "", err
	}
	return "Forgot " + gone.ID + ": " + gone.Text, nil
}
