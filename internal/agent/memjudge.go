package agent

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Comprovació de contradiccions en desar una nota (memòria automàtica):
// abans de desar-la, si hi ha records que parlen del mateix, el model diu
// si és el mateix (es renova), una actualització (es reescriu l'existent)
// o una contradicció (queda pendent i l'agent ho pregunta a la persona amb
// l'eina memory).

// Veredictes de la comparació d'una nota nova amb les existents.
const (
	VerdictNew           = "new"
	VerdictSame          = "same"
	VerdictUpdate        = "update"
	VerdictContradiction = "contradiction"
)

// MemoryVerdict és el que decideix el jutge.
type MemoryVerdict struct {
	Verdict string `json:"verdict"`
	ID      string `json:"id"`
	// Text és el record combinat quan és una actualització.
	Text string `json:"text"`
}

// MemoryJudge compara una nota nova amb els records semblants.
type MemoryJudge func(ctx context.Context, text string, similar []config.Record) (MemoryVerdict, error)

const memoryJudgeSystem = `You compare a NEW memory note of a coding agent with SAVED notes about the same subject. Decide one verdict:
- "same": the new note says the same as a saved note (nothing new).
- "update": it refines, extends or corrects a detail of a saved note in a way that is compatible with it (for example, a newer version number or an extra flag). Give "text": one line that merges both.
- "contradiction": it states something incompatible with a saved note, so both cannot be true now (for example "use tabs" vs "use spaces", "tests run with X" vs "never use X"). A human must choose.
- "new": it is about something different.
"id" is the id of the saved note you mean (empty for "new"). Reply with exactly one JSON object: {"verdict":"...","id":"...","text":"..."}`

// NewMemoryJudge fa servir el rol lateral per jutjar.
func NewMemoryJudge(client *llm.Client, cfg *config.Config, p config.Provider, r config.Role) MemoryJudge {
	if client == nil || cfg == nil || !cfg.Memory.ConflictCheckEnabled() {
		return nil
	}
	return func(ctx context.Context, text string, similar []config.Record) (MemoryVerdict, error) {
		var b strings.Builder
		for _, s := range similar {
			fmt.Fprintf(&b, "- id=%s [%s] %s\n", s.ID, s.Type, s.Text)
		}
		msgs := []llm.Message{
			{Role: "system", Content: memoryJudgeSystem},
			{Role: "user", Content: "SAVED NOTES:\n" + b.String() + "\nNEW NOTE:\n" + text},
		}
		out, err := sideCallLateral(ctx, client, cfg, p, r, msgs)
		if err != nil {
			return MemoryVerdict{}, err
		}
		var v MemoryVerdict
		if err := sideJSON(out, &v); err != nil {
			return MemoryVerdict{}, err
		}
		return v, nil
	}
}

// maxJudgeCandidates topa els records semblants que es passen al jutge.
const maxJudgeCandidates = 5

// SaveMemoryRecord desa una nota a path amb les dues comprovacions:
// la determinista (duplicats i reformulacions, sempre) i, si hi ha records
// semblants i jutge, la del model. Una contradicció no toca el record vell:
// queda pendent (SavePending) fins que la persona triï.
func SaveMemoryRecord(ctx context.Context, judge MemoryJudge, path, typ, text string) (config.SaveResult, error) {
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return config.SaveResult{}, errors.New("empty memory note")
	}
	rec := config.NewRecord(typ, text)
	d := config.LoadMemoryDoc(path)
	var verdict MemoryVerdict
	similar := d.SimilarRecords(text)
	if len(similar) > maxJudgeCandidates {
		similar = similar[:maxJudgeCandidates]
	}
	if judge != nil && len(similar) > 0 && !hasSameRecord(d, text) {
		v, err := judge(ctx, text, similar)
		if err != nil {
			log.Printf("memory conflict check failed, saving as new: %s", err)
		} else {
			verdict = v
			verdict.ID = pickSimilarID(similar, v.ID)
		}
	}
	var res config.SaveResult
	err := config.UpdateMemoryFile(path, func(cur *config.MemoryDoc) error {
		_, known := cur.Find(verdict.ID)
		switch {
		case verdict.Verdict == VerdictSame && known:
			prev, _ := cur.Find(verdict.ID)
			r, _ := cur.Refresh(verdict.ID)
			res = config.SaveResult{Action: config.SaveRefreshed, Record: r, Previous: &prev}
		case verdict.Verdict == VerdictUpdate && known:
			merged := strings.Join(strings.Fields(verdict.Text), " ")
			if merged == "" {
				merged = text
			}
			res, _ = cur.UpdateRecord(verdict.ID, typ, merged)
		case verdict.Verdict == VerdictContradiction && known:
			res = cur.AddConflict(rec, verdict.ID)
		default:
			res = cur.AddRecord(rec)
		}
		return nil
	})
	return res, err
}

func hasSameRecord(d config.MemoryDoc, text string) bool {
	for _, r := range d.Records {
		if r.Active() && config.SameRecord(r.Text, text) {
			return true
		}
	}
	return false
}

// pickSimilarID accepta l'id que diu el model només si és un dels
// candidats; si no, el més semblant.
func pickSimilarID(similar []config.Record, id string) string {
	id = strings.TrimSpace(id)
	for _, s := range similar {
		if s.ID == id {
			return id
		}
	}
	if len(similar) > 0 {
		return similar[0].ID
	}
	return ""
}
