package agent

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"gregal/internal/llm"
)

// Count observations across batches, even when the model changes the query.
// Retain only fingerprints. A new chunk has to earn its own extension.
type evidenceWindow struct {
	seen                        map[[32]byte]bool
	batches, fresh, stale, done int
	advanced                    bool
}

func (w *evidenceWindow) resetChunk() { *w = evidenceWindow{seen: w.seen} }
func (w *evidenceWindow) canExtend(extensions int) bool {
	if w.batches == 0 || w.advanced {
		return true
	}
	return w.fresh > 0 && w.stale < 3 && extensions == 0
}
func (w *evidenceWindow) observe(batch []Execucio) bool {
	if w.seen == nil {
		w.seen = make(map[[32]byte]bool)
	}
	w.batches++
	newResult := false
	for _, r := range batch {
		out := strings.TrimSpace(r.Sortida)
		item := ToolOutcome{Call: r.Call, check: r.Call.Function.Name == "bash" && esComprovacioCrida(r.Call)}
		item.record(llm.Message{Content: out, Images: r.Imatges})
		if !item.HasResult() {
			continue
		}
		// Some clients omit diffs. A successful edit or check can have the
		// same receipt for different inputs, unlike a repeated search hit.
		milestone := r.Diff != "" || item.IsCheck() || SuccessfulEdits([]llm.Message{ToolMsg(r.Call, out)}) > 0
		hash := sha256.New()
		if milestone {
			hash.Write([]byte(r.Call.Function.Arguments))
		}
		for _, part := range append([]string{out, r.Diff}, r.Imatges...) {
			_, _ = fmt.Fprintf(hash, "%d:", len(part))
			hash.Write([]byte(part))
		}
		var key [32]byte
		copy(key[:], hash.Sum(nil))
		if w.seen[key] {
			continue
		}
		newResult = true
		if milestone {
			w.advanced = true
		}
		w.seen[key] = true
	}
	if newResult {
		w.fresh++
		w.stale = 0
	} else {
		w.stale++
	}
	return w.stale == 3 || w.batches%6 == 0
}
func (w evidenceWindow) status(ca bool) string {
	format := "Reviewed %d tool batches, %d with new results. Summarizing the evidence."
	if ca {
		format = "He revisat %d grups de crides, %d amb resultats nous. Resumeixo què he pogut comprovar."
	}
	return fmt.Sprintf(format, w.batches, w.fresh)
}
