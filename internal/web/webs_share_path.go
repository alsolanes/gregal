package web

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"gregal/internal/companion"
)

// Publicar una web, per defecte, és posar-la al domini del servidor en una carpeta amb nom:
// <adreça pública>/share/<nom>/. El nom, si no se'n dona cap, surt de la carpeta del projecte
// («Receptes de l'àvia» → receptes-de-l-avia). /w/<nom>/ i <nom>.<domini> continuen funcionant,
// i els enllaços antics /share/<40 xifres>/ també: un nom no pot tenir aquella forma.

// webSharePath és el camí d'una web amb nom.
func webSharePath(name string) string { return "/share/" + name + "/" }

// webNameFromDir treu el nom de la web de la carpeta; "" si no en surt cap de vàlid.
func webNameFromDir(dir string) string {
	dir = strings.TrimRight(strings.ReplaceAll(strings.TrimSpace(dir), "\\", "/"), "/")
	if dir == "" {
		return ""
	}
	name := companion.SlugWind(filepath.Base(filepath.FromSlash(dir)))
	if len(name) > 63 {
		name = strings.Trim(name[:63], "-")
	}
	if validWebName(name) != nil {
		return ""
	}
	return name
}

// publishArgs llegeix els arguments de l'eina publish amb els valors per defecte: sense nom, el de la
// carpeta (resolta: «.» és la del projecte); sense visibilitat, pública (la primera vegada t'ho pregunta).
func (s *Server) publishArgs(argsJSON string) (name, vis string, derived bool) {
	var a struct {
		Dir        string `json:"dir"`
		Name       string `json:"name"`
		Visibility string `json:"visibility"`
	}
	_ = json.Unmarshal([]byte(argsJSON), &a)
	name = strings.ToLower(strings.TrimSpace(a.Name))
	if name == "" {
		derived = true
		dir := strings.TrimSpace(a.Dir)
		if dir == "" {
			dir = "."
		}
		if abs, err := s.resolveToolPath(dir); err == nil {
			name = webNameFromDir(abs)
		}
	}
	vis = strings.ToLower(strings.TrimSpace(a.Visibility))
	if vis == "" {
		vis = webPublic
	}
	return name, vis, derived
}

// webMainURL és l'enllaç que es dona d'una web: a la carpeta del domini públic si el servidor en té;
// si no, el subdomini (publish.domain) o, sense res, l'adreça per on ha arribat la petició.
func (s *Server) webMainURL(name, vis, base string) string {
	if vis != webLAN {
		if pub := strings.TrimRight(publicBase(), "/"); pub != "" {
			return pub + webSharePath(name)
		}
	}
	if u := s.webPublicURL(name, vis); u != "" {
		return u
	}
	if base = strings.TrimRight(base, "/"); base != "" {
		return base + webSharePath(name)
	}
	return ""
}
