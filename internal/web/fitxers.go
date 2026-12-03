package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gregal/internal/profile"
	"gregal/internal/tools"
)

// fitxersPrefix són els enllaços de fitxers enviats al xat. La clau del camí és
// aleatòria i prou llarga: qui la té, té el fitxer (com els enllaços de vista
// prèvia), i així el mòbil el pot baixar sense capçaleres d'autenticació.
const fitxersPrefix = "/f/"

// maxFitxerEnviat limita què s'envia pel xat: un APK hi cap de sobres, una
// imatge de disc no.
const maxFitxerEnviat = 250 << 20

// fitxersCaduquen: un enllaç de /f/ és públic (qui el té, el baixa), així que
// no viu per sempre. Passat aquest temps no se serveix i la neteja l'esborra.
const fitxersCaduquen = 7 * 24 * time.Hour

// fitxersNetejaCada: la neteja corre en publicar i en servir un enllaç, com
// a molt una vegada per aquest interval.
const fitxersNetejaCada = time.Hour

var (
	fitxersNetejaMu   sync.Mutex
	fitxersNetejaDarr time.Time
)

func (s *Server) fitxersDir() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil {
			base = filepath.Join(home, ".config")
		}
	}
	return filepath.Join(base, profile.DirName(), "fitxers")
}

// publicaFitxer copia un fitxer del disc a la carpeta d'enllaços públics i en
// torna l'adreça pública (base del servidor + clau + nom).
func (s *Server) publicaFitxer(ctx context.Context, path string) (string, string, int64, error) {
	ruta := strings.TrimSpace(path)
	if ruta == "" {
		return "", "", 0, errors.New("falta la ruta del fitxer")
	}
	ruta = tools.ExpandeixCasa(ruta)
	abs, err := filepath.Abs(ruta)
	if err != nil {
		return "", "", 0, err
	}
	// La política ja ho atura abans (agent/sendfile_policy.go), però aquí és
	// on es copia: un fitxer de secrets no surt mai, tampoc per un enllaç
	// simbòlic que hi porti ni amb un permís del config.
	if why, secret := tools.FitxerSecret(abs); secret {
		return "", "", 0, errors.New("és un fitxer de secrets i no es publica mai (" + why + ")")
	}
	origen := abs
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		origen = real
	}
	info, err := os.Stat(origen)
	if err != nil {
		return "", "", 0, err
	}
	if !info.Mode().IsRegular() {
		return "", "", 0, errors.New("no és un fitxer normal")
	}
	if info.Size() > maxFitxerEnviat {
		return "", "", 0, errors.New("el fitxer és massa gran per enviar-lo pel xat")
	}
	if tools.ContingutSecret(origen) {
		return "", "", 0, errors.New("porta una clau privada i no es publica mai")
	}
	s.netejaFitxersDeTantEnTant(time.Now())
	clau := make([]byte, 12)
	if _, err := rand.Read(clau); err != nil {
		return "", "", 0, err
	}
	id := hex.EncodeToString(clau)
	nom := filepath.Base(abs)
	dir := filepath.Join(s.fitxersDir(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", 0, err
	}
	if err := copiaFitxer(origen, filepath.Join(dir, nom)); err != nil {
		return "", "", 0, err
	}
	base := strings.TrimSuffix(linkBaseOf(ctx), "/")
	enllac := base + fitxersPrefix + id + "/" + nom
	return enllac, nom, info.Size(), nil
}

// netejaFitxersDeTantEnTant neteja els enllaços caducats si fa prou que no
// s'ha fet.
func (s *Server) netejaFitxersDeTantEnTant(ara time.Time) {
	fitxersNetejaMu.Lock()
	if ara.Sub(fitxersNetejaDarr) < fitxersNetejaCada {
		fitxersNetejaMu.Unlock()
		return
	}
	fitxersNetejaDarr = ara
	fitxersNetejaMu.Unlock()
	netejaFitxers(s.fitxersDir(), ara)
}

// netejaFitxers esborra les carpetes d'enllaços de /f/ que han caducat.
// Només toca carpetes amb nom de clau (24 xifres hex): res més de la carpeta.
func netejaFitxers(dir string, ara time.Time) int {
	entrades, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entrades {
		if !e.IsDir() || !esClauFitxer(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil || ara.Sub(info.ModTime()) <= fitxersCaduquen {
			continue
		}
		if os.RemoveAll(filepath.Join(dir, e.Name())) == nil {
			n++
		}
	}
	return n
}

func esClauFitxer(id string) bool {
	if len(id) != 24 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func copiaFitxer(des, a string) error {
	in, err := os.Open(des)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(a, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := out.ReadFrom(in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// handleFitxer serveix un fitxer enviat al xat: /f/<clau>/<nom>.
func (s *Server) handleFitxer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, fitxersPrefix)
	id, nom, ok := strings.Cut(rest, "/")
	if !ok || !esClauFitxer(id) || len(nom) == 0 || strings.Contains(nom, "..") {
		http.NotFound(w, r)
		return
	}
	s.netejaFitxersDeTantEnTant(time.Now())
	ruta := filepath.Join(s.fitxersDir(), id, filepath.Base(nom))
	f, err := os.Open(ruta)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	// Caducat: no se serveix encara que la neteja no hi hagi passat.
	if time.Since(info.ModTime()) > fitxersCaduquen {
		_ = f.Close()
		_ = os.RemoveAll(filepath.Join(s.fitxersDir(), id))
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(nom)+"\"")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// ServeContent i no ServeFile: ServeFile redirigeix «…/index.html» a «./»,
	// i un index.html enviat pel xat acabava en un enllaç que no portava enlloc.
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}
