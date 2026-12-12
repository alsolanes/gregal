package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"gregal/internal/brand"
	"gregal/internal/gdocs"
	"gregal/internal/ooxml"
	"gregal/internal/tema"
)

// Els temes de Gregal Docs: els de sèrie, les marques instal·lades i els
// importats d'un fitxer d'Office. Cada document en tria un (Doc.Theme) i
// s'exporta i es pinta amb aquell.

// themeItem és un tema tal com el veu el selector.
func themeItem(t ooxml.Theme, lang, def string) map[string]any {
	source := "builtin"
	switch {
	case strings.HasPrefix(t.Name, brand.PrefixOffice):
		source = "office"
	case strings.HasPrefix(t.Name, tema.PrefixBrand):
		source = "brand"
	}
	it := map[string]any{
		"name": t.Name, "label": ooxml.ThemeLabel(t, lang), "source": source,
		"heading_font": t.HeadingFont, "body_font": t.BodyFont,
		"colors": map[string]string{
			"dark": "#" + t.Dark, "primary": "#" + t.Primary, "accent": "#" + t.Accent, "accent2": "#" + t.Accent2,
			"light": "#" + t.Light, "text": "#" + t.Text, "muted": "#" + t.Muted,
		},
		"default": t.Name == def,
		// Com a PowerPoint: un tema amb filets els posa sota els títols.
		"rules": t.Rules,
	}
	if source == "office" {
		for _, k := range []string{"docx", "pptx"} {
			if brand.OfficeTemplate(t.Name, k) != "" {
				it["template"] = k
			}
		}
	}
	return it
}

func themesState(lang string) map[string]any {
	def := gdocs.DefaultTheme()
	items := []map[string]any{}
	for _, t := range ooxml.AllThemes() {
		items = append(items, themeItem(t, lang, def))
	}
	return map[string]any{"items": items, "default": def}
}

func themeAdmin(w http.ResponseWriter, r *http.Request) bool {
	if u := userFrom(r); u != nil && !u.Admin {
		writeJSONStatus(w, http.StatusForbidden, map[string]string{"error": "only the administrator can add or remove themes"})
		return false
	}
	return true
}

// handleDocThemes llista els temes o n'importa un d'un fitxer d'Office
// (.thmx, .dotx/.docx, .potx/.pptx, .xltx/.xlsx o un theme1.xml): el cos
// és el fitxer tal qual i ?filename= en dona el nom.
//
//	GET /api/doc-themes?lang=ca|en → {items, default}
//	POST /api/doc-themes?filename= → el tema importat
func (s *Server) handleDocThemes(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, themesState(lang))
	case http.MethodPost:
		if !themeAdmin(w, r) {
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, brand.MaxOfficeTheme+1))
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		ot, err := brand.ImportOfficeTheme(raw, r.URL.Query().Get("filename"))
		if err != nil {
			writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, themeItem(ot.Theme, lang, gdocs.DefaultTheme()))
	default:
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
	}
}

// handleDocThemeThmx baixa un tema com a .thmx per obrir-lo a Office.
//
//	GET /api/doc-themes/{name}/thmx
func (s *Server) handleDocThemeThmx(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	t := gdocs.ThemeOf(name)
	if !ooxml.HasTheme(name) && t.Name != name {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "there is no theme " + name})
		return
	}
	data, err := ooxml.ThmxBytes(t)
	if err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	file := ooxml.ThemeLabel(t, r.URL.Query().Get("lang")) + ".thmx"
	w.Header().Set("Content-Type", "application/vnd.ms-officetheme")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+senseEspais(file)+"\"; filename*=UTF-8''"+url.PathEscape(file))
	_, _ = w.Write(data)
}

// handleDocThemeItem esborra un tema importat.
//
//	DELETE /api/doc-themes/{name}
func (s *Server) handleDocThemeItem(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if r.Method != http.MethodDelete {
		http.Error(w, "DELETE required", http.StatusMethodNotAllowed)
		return
	}
	if !ooxml.HasTheme(name) {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"error": "there is no theme " + name})
		return
	}
	if !themeAdmin(w, r) {
		return
	}
	err := brand.RemoveOfficeTheme(name)
	if errors.Is(err, brand.ErrNotImported) {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": "only imported themes can be removed"})
		return
	}
	if err != nil {
		writeJSONStatus(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

// handleDocSetTheme tria el tema d'un document ("" = el per defecte).
//
//	PUT /api/docs/{id}/theme {theme}
func (s *Server) handleDocSetTheme(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "PUT required", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Theme string `json:"theme"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	st, ok := s.docStore(w, r)
	if !ok {
		return
	}
	d, err := st.SetTheme(r.PathValue("id"), body.Theme, gdocs.AuthorUser)
	if !docWriteErr(w, err) {
		writeJSON(w, d)
	}
}
