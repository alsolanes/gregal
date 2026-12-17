package web

import (
	"encoding/json"
	"io"
	"net/http"

	"gregal/internal/gdocs"
	"gregal/internal/ooxml"
)

func decodeDocAction(w http.ResponseWriter, r *http.Request, maxBytes int64, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "invalid document action or request too large"})
		return false
	}
	return true
}

func (s *Server) handleDocVersions(w http.ResponseWriter, r *http.Request) {
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	key := r.URL.Query().Get("version")
	switch r.Method {
	case http.MethodGet:
		if key != "" {
			d, e := st.RevisionDoc(id, key)
			if !docWriteErr(w, e) {
				d.Deleted = nil
				writeJSON(w, d)
			}
			return
		}
		items, e := st.Revisions(id)
		if !docWriteErr(w, e) {
			writeJSON(w, map[string]any{"items": items})
		}
	case http.MethodPost:
		var q struct {
			Label   string `json:"label"`
			Base    int    `json:"base_version"`
			Restore string `json:"restore"`
		}
		if !decodeDocAction(w, r, 4096, &q) {
			return
		}
		if q.Restore != "" {
			d, e := st.RestoreRevision(id, q.Restore, q.Base, q.Label)
			if !docWriteErr(w, e) {
				d.Deleted = nil
				writeJSON(w, d)
			}
			return
		}
		rev, e := st.SaveRevision(id, q.Label, q.Base)
		if !docWriteErr(w, e) {
			writeJSON(w, rev)
		}
	case http.MethodDelete:
		e := st.DropRevision(id, key)
		if !docWriteErr(w, e) {
			writeJSON(w, map[string]bool{"ok": true})
		}
	default:
		http.Error(w, "GET, POST or DELETE", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleDocComments(w http.ResponseWriter, r *http.Request) {
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	var items []gdocs.Comment
	var e error
	switch r.Method {
	case http.MethodGet:
		items, e = st.Comments(id)
	case http.MethodPost:
		var op gdocs.CommentEdit
		if !decodeDocAction(w, r, 32768, &op) {
			return
		}
		items, e = st.Annotate(id, op)
	default:
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	if !docWriteErr(w, e) {
		writeJSON(w, map[string]any{"items": items})
	}
}

func (s *Server) handleDocMove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var q struct {
		Block string `json:"block"`
		After string `json:"after"`
		Base  int    `json:"base_version"`
	}
	if !decodeDocAction(w, r, 4096, &q) {
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	d, e := st.MoveBlock(r.PathValue("id"), q.Block, q.After, q.Base)
	if !docWriteErr(w, e) {
		d.Deleted = nil
		writeJSON(w, d)
	}
}

func (s *Server) handleDocText(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	var q struct {
		Edits     []gdocs.TextEdit `json:"edits"`
		RequestID string           `json:"request_id,omitempty"`
	}
	if !decodeDocAction(w, r, 8<<20, &q) {
		return
	}
	version, inserted, e := st.EditTextOnce(r.PathValue("id"), q.RequestID, q.Edits)
	if !docWriteErr(w, e) {
		writeJSON(w, map[string]any{"version": version, "inserted": inserted})
	}
}

func (s *Server) handleDocGrid(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	var action gdocs.GridEdit
	if !decodeDocAction(w, r, gdocs.MaxGridRequest, &action) {
		return
	}
	doc, inverse, e := st.EditGrid(r.PathValue("id"), action)
	if !docWriteErr(w, e) {
		doc.Deleted = nil
		writeJSON(w, map[string]any{"doc": doc, "inverse": inverse})
	}
}

func (s *Server) handleDocPaper(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var q struct {
		Base  int              `json:"base_version"`
		Paper *ooxml.PageSetup `json:"paper"`
		Reset bool             `json:"reset"`
	}
	if !decodeDocAction(w, r, 4096, &q) {
		return
	}
	if (q.Paper == nil) != q.Reset {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "specify page settings or reset"})
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	d, e := st.SetPageSetup(r.PathValue("id"), q.Base, q.Paper)
	if !docWriteErr(w, e) {
		writeJSON(w, map[string]any{"version": d.Version, "paper": d.Paper})
	}
}

// Both routes resolve a store through the current session, exactly like
// /api/docs. Library preferences are private to the authenticated reader.
func (s *Server) handleDocLibrary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	owner := "local"
	if s.user != nil && !s.user.Tothom {
		owner = "user:" + s.user.Name
	}
	switch r.Method {
	case http.MethodGet:
		c, e := st.Catalog(owner)
		if !docWriteErr(w, e) {
			writeJSON(w, c)
		}
	case http.MethodPost:
		var q gdocs.OrganizeRequest
		if !decodeDocAction(w, r, 20<<10, &q) {
			return
		}
		v, e := st.Organize(owner, q)
		if !docWriteErr(w, e) {
			writeJSON(w, v)
		}
	default:
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleDocTrash(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	switch r.Method {
	case http.MethodGet:
		items, e := st.Trash()
		if !docWriteErr(w, e) {
			writeJSON(w, map[string]any{"items": items})
		}
	case http.MethodPost:
		var q struct {
			Key string `json:"key"`
		}
		if !decodeDocAction(w, r, 1024, &q) {
			return
		}
		v, e := st.RestoreRemoved(q.Key)
		if !docWriteErr(w, e) {
			writeJSON(w, v)
		}
	default:
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
	}
}

// Keep partial recovery separate from the full restore action so an older
// server can never interpret an unknown parts list as a full replacement.
func (s *Server) handleDocRecover(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST", http.StatusMethodNotAllowed)
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	var q struct {
		Version string               `json:"version"`
		Base    int                  `json:"base_version"`
		Parts   []gdocs.RevisionPart `json:"parts"`
	}
	if !decodeDocAction(w, r, 48<<10, &q) {
		return
	}
	d, e := st.RecoverParts(r.PathValue("id"), q.Version, q.Base, q.Parts)
	if !docWriteErr(w, e) {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, map[string]any{"version": d.Version})
	}
}

func (s *Server) handleDocSuggestions(w http.ResponseWriter, r *http.Request) {
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	var items []gdocs.Suggestion
	var e error
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
		items, e = st.Suggestions(id)
	case http.MethodPost:
		var q gdocs.SuggestionEdit
		if !decodeDocAction(w, r, 32768, &q) {
			return
		}
		items, e = st.Suggest(id, q)
	default:
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	if !docWriteErr(w, e) {
		writeJSON(w, map[string]any{"items": items})
	}
}
