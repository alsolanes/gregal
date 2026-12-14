package web

import (
	"net/http"
	"strconv"

	"gregal/internal/llm"
)

// before is exclusive and is paired with the ID of the first row already
// displayed. Appends leave it valid; a rewritten history must be refreshed.
func historyPage(w http.ResponseWriter, r *http.Request, all []llm.Message) ([]llm.Message, int, bool) {
	q := r.URL.Query()
	if !q.Has("limit") && !q.Has("before") {
		return all, 0, true
	}
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit < 1 || limit > 200 {
		http.Error(w, "invalid page size", http.StatusBadRequest)
		return nil, 0, false
	}
	end := len(all)
	if q.Has("before") {
		end, err = strconv.Atoi(q.Get("before"))
		if err != nil || end <= 0 || end >= len(all) || messageID(all[end]) != q.Get("anchor") {
			http.Error(w, "history changed", http.StatusConflict)
			return nil, 0, false
		}
	}
	start := max(0, end-limit)
	return all[start:end], start, true
}
