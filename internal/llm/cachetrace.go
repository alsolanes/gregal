package llm

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"log"
	"os"
	"sync"
)

// Traça de la caché de prefix (GREGAL_CACHE_TRACE=1): per a cada petició diu
// on comença a ser diferent de l'anterior del mateix model. DeepSeek i
// llama.cpp només reaprofiten el prefix idèntic; un canvi a les eines (que
// molts models pinten al principi del prompt) o a un missatge vell obliga a
// tornar a processar tot el que ve després.
var cacheTrace = struct {
	sync.Mutex
	on    bool
	last  map[string][]json.RawMessage
	tools map[string][32]byte
}{on: os.Getenv("GREGAL_CACHE_TRACE") != "", last: map[string][]json.RawMessage{}, tools: map[string][32]byte{}}

func traceCachePrefix(model string, msgs []json.RawMessage, tools []any) {
	if !cacheTrace.on {
		return
	}
	tb, _ := json.Marshal(tools)
	th := sha256.Sum256(tb)
	cacheTrace.Lock()
	defer cacheTrace.Unlock()
	prev, seen := cacheTrace.last[model]
	prevTools := cacheTrace.tools[model]
	cacheTrace.last[model] = msgs
	cacheTrace.tools[model] = th
	total := 0
	for _, m := range msgs {
		total += len(m)
	}
	if !seen {
		log.Printf("cache-trace model=%s msgs=%d chars=%d first", model, len(msgs), total)
		return
	}
	diff, stable := len(msgs), 0
	for i, m := range msgs {
		if i >= len(prev) || !bytes.Equal(m, prev[i]) {
			diff = i
			break
		}
		stable += len(m)
	}
	toolsChanged := th != prevTools
	what := "append-only"
	switch {
	case toolsChanged:
		what = "TOOLS CHANGED (whole prompt recomputed on most templates)"
	case diff < len(prev):
		role := ""
		var r struct {
			Role string `json:"role"`
		}
		if json.Unmarshal(msgs[diff], &r) == nil {
			role = r.Role
		}
		what = "REWROTE msg " + itoa(diff) + " (" + role + ")"
	}
	log.Printf("cache-trace model=%s msgs=%d prev=%d stable_chars=%d/%d %s", model, len(msgs), len(prev), stable, total, what)
}
