package web

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

// A template is a reusable, unlinked copy. Only a deliberate delete can
// change it. Filtering and pagination keep a large collection inexpensive
// to browse over a mobile connection.
func (lib designLibrary) templatePage(w http.ResponseWriter, r *http.Request, items []designMeta, used int64) {
	const pageSize = 18
	query := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		n, e := strconv.Atoi(raw)
		if e != nil || n < 0 || n > lib.capacity {
			http.Error(w, "invalid offset", 400)
			return
		}
		offset = n
	}
	total := len(items)
	found := items[:0]
	for _, m := range items {
		if strings.Contains(strings.ToLower(m.Title), query) {
			found = append(found, m)
		}
	}
	start := min(len(found), offset)
	window := found[start:min(start+pageSize, len(found))]
	for i, item := range window {
		if m, e := designHeader(filepath.Join(lib.dir, item.ID+designSuffix), item.ID); e == nil && m.Revision == item.Revision {
			window[i].Preview = m.Preview
		}
	}
	writeJSON(w, map[string]any{"templates": window, "total": total, "matches": len(found), "offset": start, "used": used, "limit": designStorageLimit, "max": lib.capacity})
}
