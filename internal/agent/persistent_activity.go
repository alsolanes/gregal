package agent

import (
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// PersistentActivity is ephemeral UI metadata. It is never added to a
// prompt, the review evidence or the task file. Never pass a request, error,
// command line, search pattern or tool output as a display string.
type PersistentActivity struct {
	At        time.Time `json:"at"`
	Round     int       `json:"round"`
	Kind      string    `json:"kind"` // work, summarize, review, retry or a known tool name
	Sequence  int       `json:"seq,omitempty"`
	State     string    `json:"state,omitempty"`
	File      string    `json:"file,omitempty"`
	ElapsedMS int64     `json:"elapsed_ms,omitempty"`
	Attempt   int       `json:"attempt,omitempty"`
	Total     int       `json:"total,omitempty"`
	WaitMS    int64     `json:"wait_ms,omitempty"`
}

func (o *PersistentOptions) retryActivity(round int) func(attempt, total int, wait time.Duration) {
	if o.Activity == nil {
		return nil
	}
	return func(attempt, total int, wait time.Duration) {
		if total <= 1 || attempt < 1 || attempt >= total {
			return
		}
		o.Activity(PersistentActivity{At: time.Now().UTC(), Round: round, Kind: "retry",
			Attempt: attempt + 1, Total: total, WaitMS: max(0, wait.Milliseconds())})
	}
}

func (t *persistentTools) toolActivity(n int, name, rel string) func(bool) {
	start := time.Now()
	item := PersistentActivity{At: start.UTC(), Round: t.round, Sequence: n, Kind: name, State: "running"}
	switch name {
	case "read", "write", "edit", "patch":
		if rel != "." && filepath.IsLocal(rel) && len(rel) <= 240 && strings.IndexFunc(rel, func(r rune) bool {
			return unicode.IsControl(r) || unicode.In(r, unicode.Cf)
		}) < 0 {
			item.File = rel
		}
	}
	t.opts.Activity(item)
	return func(ok bool) {
		now := time.Now()
		item.At = now.UTC()
		item.ElapsedMS = max(1, now.Sub(start).Milliseconds())
		item.State = "failed"
		if ok {
			item.State = "ok"
		}
		t.opts.Activity(item)
	}
}
