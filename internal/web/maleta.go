package web

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Maleta: fitxers que l'usuari s'envia a si mateix des de l'app (un APK, un
// document…) sense cap servei extern. Viuen al disc del servidor, per usuari,
// i només els veu qui ha iniciat sessió: no són enllaços públics com /f/.
//
// GET  /api/maleta                → {files:[{id,name,size,at,url}]}
// POST /api/maleta?name=<nom>     → cos cru; torna l'entrada creada
// GET  /api/maleta/<id>/<nom>     → baixa el fitxer (amb la clau)
// DELETE /api/maleta/<id>         → esborra el fitxer
const maletaPrefix = "/api/maleta/"

// maletaPart és el fitxer d'una pujada a mitges: no es llista ni es baixa.
const maletaPart = ".part"

type maletaEntry struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	At   int64  `json:"at"`
	URL  string `json:"url"`
}

// maletaUserKey dona una carpeta estable per usuari. Sense usuaris (servidor
// local) tot va a "default", com la resta de l'app.
func maletaUserKey(u *User) string {
	if u == nil || u.Tothom || strings.TrimSpace(u.Name) == "" {
		return "default"
	}
	var b strings.Builder
	for _, r := range u.Name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	// «anna.b» i «anna_b» no poden compartir carpeta: si el nom ha canviat en netejar-lo, s'hi afegeix un tros de hash.
	if b.String() != u.Name {
		sum := sha256.Sum256([]byte(u.Name))
		b.WriteString("-" + hex.EncodeToString(sum[:4]))
	}
	return b.String()
}

func (s *Server) maletaDir(r *http.Request) string {
	return filepath.Join(filepath.Dir(s.fitxersDir()), "maleta", maletaUserKey(userFrom(r)))
}

// nomMaleta neteja el nom que arriba del client: mai pot sortir de la carpeta.
func nomMaleta(raw string) (string, error) {
	raw = strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
	raw = filepath.Base(raw)
	if raw == "" || raw == "." || raw == ".." || raw == maletaPart || raw == "/" || strings.ContainsAny(raw, "\x00\r\n") {
		return "", errors.New("nom de fitxer no vàlid")
	}
	// Els caràcters que Windows no accepta en un nom passen a «_»: el mateix fitxer es desa a qualsevol servidor.
	raw = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"|?*`, r) || r < 0x20 {
			return '_'
		}
		return r
	}, raw)
	// Retalla per lletres, no per bytes: un nom llarg amb accents no pot quedar amb mitja lletra.
	if len(raw) > 180 {
		cut := 0
		for i := range raw {
			if i > 180 {
				break
			}
			cut = i
		}
		raw = raw[:cut]
	}
	return raw, nil
}

func (s *Server) listMaleta(dir string) []maletaEntry {
	out := []maletaEntry{}
	dirs, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, d := range dirs {
		if !d.IsDir() || !esClauFitxer(d.Name()) {
			continue
		}
		sub := filepath.Join(dir, d.Name())
		files, err := os.ReadDir(sub)
		if err != nil {
			continue
		}
		for _, f := range files {
			if f.IsDir() || f.Name() == maletaPart {
				continue
			}
			info, err := f.Info()
			if err != nil {
				continue
			}
			out = append(out, maletaEntry{
				ID: d.Name(), Name: f.Name(), Size: info.Size(),
				At:  info.ModTime().UnixMilli(),
				URL: maletaPrefix + d.Name() + "/" + url.PathEscape(f.Name()),
			})
			break // una entrada = un fitxer
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At > out[j].At })
	return out
}

func (s *Server) handleMaleta(w http.ResponseWriter, r *http.Request) {
	dir := s.maletaDir(r)
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, map[string]any{"files": s.listMaleta(dir)})
	case http.MethodPost:
		nom, err := nomMaleta(r.URL.Query().Get("name"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		clau := make([]byte, 12)
		if _, err := rand.Read(clau); err != nil {
			http.Error(w, "no s'ha pogut crear el fitxer", http.StatusInternalServerError)
			return
		}
		id := hex.EncodeToString(clau)
		sub := filepath.Join(dir, id)
		if err := os.MkdirAll(sub, 0o755); err != nil {
			http.Error(w, "no s'ha pogut crear el fitxer", http.StatusInternalServerError)
			return
		}
		tmp := filepath.Join(sub, maletaPart)
		f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			_ = os.RemoveAll(sub)
			http.Error(w, "no s'ha pogut crear el fitxer", http.StatusInternalServerError)
			return
		}
		n, err := io.Copy(f, http.MaxBytesReader(w, r.Body, maxFitxerEnviat))
		ferr := f.Close()
		if err != nil || ferr != nil {
			_ = os.RemoveAll(sub)
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, "el fitxer és massa gran", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "no s'ha pogut desar el fitxer", http.StatusBadRequest)
			return
		}
		if n == 0 {
			_ = os.RemoveAll(sub)
			http.Error(w, "el fitxer és buit", http.StatusBadRequest)
			return
		}
		final := filepath.Join(sub, nom)
		if err := os.Rename(tmp, final); err != nil {
			_ = os.RemoveAll(sub)
			http.Error(w, "no s'ha pogut desar el fitxer", http.StatusInternalServerError)
			return
		}
		writeJSON(w, maletaEntry{
			ID: id, Name: nom, Size: n, At: time.Now().UnixMilli(),
			URL: maletaPrefix + id + "/" + url.PathEscape(nom),
		})
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleMaletaFile(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, maletaPrefix)
	id, nom, _ := strings.Cut(rest, "/")
	if !esClauFitxer(id) {
		http.NotFound(w, r)
		return
	}
	dir := filepath.Join(s.maletaDir(r), id)
	switch r.Method {
	case http.MethodDelete:
		_ = os.RemoveAll(dir)
		writeJSON(w, map[string]any{"ok": true})
	case http.MethodGet, http.MethodHead:
		if nom == "" {
			// Sense nom: si només n'hi ha un, es baixa aquell.
			files, err := os.ReadDir(dir)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			for _, f := range files {
				if !f.IsDir() && f.Name() != maletaPart {
					nom = f.Name()
					break
				}
			}
		}
		net, err := nomMaleta(nom)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		f, err := os.Open(filepath.Join(dir, net))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer func() { _ = f.Close() }()
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		// FormatMediaType escapa les cometes i fa servir filename* per als noms amb accents.
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": net}))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeContent(w, r, info.Name(), info.ModTime(), f)
	default:
		w.Header().Set("Allow", "GET, HEAD, DELETE")
		http.Error(w, "GET, HEAD or DELETE required", http.StatusMethodNotAllowed)
	}
}
