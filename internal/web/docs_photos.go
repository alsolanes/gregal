package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"gregal/internal/gdocs"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

func docPhotoURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && (u.Host == "upload.wikimedia.org" || u.Host == "thumb.wikimedia.org") && u.User == nil && strings.HasPrefix(u.Path, "/wikipedia/commons/") && !strings.Contains(u.Path, "..")
}

func docPhotoData(ctx context.Context, raw string) ([]byte, error) {
	if !docPhotoURL(raw) {
		return nil, errors.New("invalid Wikimedia image")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GregalDocs/2.0 (https://github.com/alsolanes/gregal)")
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("image unavailable (%d)", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxDocImage+1))
	if err != nil || len(b) > maxDocImage {
		return nil, errors.New("cannot load image")
	}
	switch http.DetectContentType(b) {
	case "image/jpeg", "image/png", "image/gif":
		return b, nil
	}
	return nil, errors.New("unsupported image format")
}

func docPhotoSearch(ctx context.Context, q string) ([]tools.ImageHit, error) {
	q = strings.TrimSpace(q)
	if q == "" || len(q) > 400 {
		return nil, errors.New("invalid query")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	hits, err := tools.CommonsPhotos(ctx, q)
	if err != nil {
		return nil, err
	}
	out := []tools.ImageHit{}
	for _, h := range hits {
		if docPhotoURL(h.Img) && strings.HasPrefix(h.Page, "https://commons.wikimedia.org/") {
			out = append(out, h)
		}
		if len(out) == 6 {
			break
		}
	}
	return out, nil
}

func (s *Server) handleDocPhotos(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.sessionDoc(w, r); !ok {
		return
	}
	if raw := r.URL.Query().Get("img"); raw != "" {
		serveCommonsPhoto(w, r, raw)
		return
	}
	hits, err := docPhotoSearch(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		http.Error(w, "search unavailable", http.StatusBadGateway)
		return
	}
	writeJSON(w, hits)
}

func serveCommonsPhoto(w http.ResponseWriter, r *http.Request, raw string) {
	b, err := docPhotoData(r.Context(), raw)
	if err != nil {
		http.Error(w, "image unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Header().Set("Cache-Control", "private, max-age=600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(b)
}

// Searching for a visual reference is explicit. Never use a document ID,
// project, brief, private upload or model-generated URL as the search query.
func (s *Server) handleDesignReferences(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	params := r.URL.Query()
	if raw := params.Get("img"); raw != "" {
		serveCommonsPhoto(w, r, raw)
		return
	}
	q := strings.TrimSpace(params.Get("q"))
	page, err := strconv.Atoi(params.Get("page"))
	if q == "" || len(q) > 400 || page < 0 || page > 100 || (params.Has("page") && err != nil) {
		http.Error(w, "invalid reference search", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	hits, err := tools.CommonsPhotoPage(ctx, q, page)
	if err != nil {
		http.Error(w, "search unavailable", http.StatusBadGateway)
		return
	}
	photos := make([]tools.ImageHit, 0, len(hits))
	for _, h := range hits {
		if docPhotoURL(h.Img) && strings.HasPrefix(h.Page, "https://commons.wikimedia.org/") {
			photos = append(photos, h)
		}
	}
	writeJSON(w, photos)
}

func docPhotoSpec() llm.ToolSpec {
	return llm.ToolSpec{
		Name:        "doc_photo",
		Description: "Find a real Wikimedia Commons photo for a document. Use short public search terms only. For a specific place or landmark, set subject to the actual place or landmark. Verify title and source before inserting the returned path via doc. Include the source page for credit and licence review.",
		Parameters: map[string]any{"type": "object", "properties": map[string]any{
			"query":   map[string]any{"type": "string", "description": "Search terms including the subject"},
			"subject": map[string]any{"type": "string", "description": "Required phrase in the photo title for location-specific images, e.g. Costa Brava. Empty for generic imagery."},
		}, "required": []string{"query", "subject"}},
	}
}

func photoMatches(title, subject string) bool {
	if strings.TrimSpace(subject) == "" {
		return true
	}
	words := func(s string) string {
		s = strings.Map(func(r rune) rune {
			if unicode.Is(unicode.Mn, r) {
				return -1
			}
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return ' '
		}, norm.NFD.String(s))
		return strings.Join(strings.Fields(s), " ")
	}
	key := words(subject)
	return key != "" && strings.Contains(" "+words(title)+" ", " "+key+" ")
}

func docPhoto(ctx context.Context, st *gdocs.Store, id, args string) (string, error) {
	var a struct{ Query, Subject string }
	if err := json.Unmarshal([]byte(args), &a); err != nil {
		return "", err
	}
	hits, err := docPhotoSearch(ctx, a.Query)
	if err == nil && len(hits) == 0 && a.Subject != "" && a.Subject != a.Query && strings.Contains(a.Query, a.Subject) {
		hits, err = docPhotoSearch(ctx, a.Subject)
	}
	if err != nil {
		return "", err
	}
	for _, h := range hits {
		if !photoMatches(h.Title, a.Subject) {
			continue
		}
		b, err := docPhotoData(ctx, h.Img)
		if err != nil {
			continue
		}
		path, err := st.AddImage(id, b)
		if err != nil {
			return "", err
		}
		data, _ := json.Marshal(map[string]string{"path": path, "title": h.Title, "source": h.Page})
		return string(data), nil
	}
	return "", errors.New("no matching photo found; retry with a shorter query or a relevant local landmark, never substitute another place")
}
