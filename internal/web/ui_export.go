package web

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// uiBuild és la web tal com la serveix el servidor: les pàgines amb els fitxers versionats (?fgv=) i
// els mòduls amb els imports versionats. La fan servir el servidor (serve.go) i ExportUI, que la
// deixa en una carpeta perquè l'escriptori la porti a dins i no la baixi pel túnel.
type uiBuild struct {
	version     string // el fingerprint de la web (?fgv=)
	html, vents string // la pàgina de / i la de /vents
}

// La versió canvia també quan només es modifica un JS, una imatge o un CSS.
// Els fitxers incrustats són immutables. Llegeix-los un sol cop per procés.
var linkedUI = sync.OnceValue(func() string { return uiDigest(indexHTML, assets) })

func uiDigest(html []byte, files fs.FS) string {
	h := sha256.New()
	h.Write(html)
	err := fs.WalkDir(files, "app", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := files.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		_, _ = fmt.Fprintf(h, "\x00%s\x00", path)
		_, err = io.Copy(h, f)
		return err
	})
	if err != nil {
		return "" // Si no sabem la versió, no activis la memòria cau llarga.
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func newUIBuild() uiBuild {
	digest := linkedUI()
	b := uiBuild{version: fmt.Sprintf("%x", sha256.Sum256([]byte(digest+productsDigest())))[:16]}
	b.html = b.versiona(fillProductSlots(string(indexHTML), nil))
	// Gregal Vents (/vents/) és la mateixa web amb un altre producte: només els vents i el que en
	// penja. El codi queda a /, net com un agent de codi. Mateix backend i mateix login.
	v := strings.Replace(b.html, `<html lang="ca">`, `<html lang="ca" data-product="vents">`, 1)
	v = strings.Replace(v, `<title data-i18n="ui.title">Gregal - Coding Agent</title>`, `<title data-i18n="ui.titleVents">Gregal Vents</title>`, 1)
	b.vents = strings.Replace(v, `<meta name="viewport" content="width=device-width, initial-scale=1">`, `<meta name="viewport" content="width=device-width, initial-scale=1"><link rel="manifest" href="/app/vents.webmanifest">`, 1)
	return b
}

func (b uiBuild) versiona(page string) string {
	page = reAsset.ReplaceAllString(page, "$1?fgv="+b.version)
	return reImportAbs.ReplaceAllString(page, "$1$2?fgv="+b.version)
}

// asset és app/<...> tal com es serveix: els mòduls que n'importen d'altres amb rutes relatives
// (import './i18n.js') també porten la versió, perquè la vora no en serveixi un de vell.
func (b uiBuild) asset(name string) ([]byte, error) {
	if strings.Contains(name, "..") {
		return nil, fs.ErrNotExist
	}
	raw, err := assets.ReadFile(name)
	if err != nil {
		// Els fitxers dels productes de fora (product.go), a les mateixes URL.
		if raw, err = productAsset(name); err != nil {
			return nil, err
		}
	}
	if strings.HasSuffix(name, ".js") {
		raw = []byte(reImport.ReplaceAllString(string(raw), "$1$2?fgv="+b.version))
	}
	return raw, nil
}

// uiContentType: el tipus dels fitxers de app/ ("" si el navegador ja l'endevina).
func uiContentType(name string) string {
	switch filepath.Ext(name) {
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".json":
		return "application/json"
	}
	return ""
}

// BuildVersion és la versió del binari (main.version), que la CLI hi posa en arrencar. /api/health la
// diu perquè l'escriptori i el mòbil puguin avisar quan el servidor és més antic que l'app.
var BuildVersion string

// UIInfo és ui.json, al costat de la web exportada: de quin Gregal surt i quin protocol parla.
type UIInfo struct {
	Gregal   string `json:"gregal"`
	UI       string `json:"ui"`
	Protocol string `json:"protocol"`
}

// ExportUI escriu la web a dir: index.html (/), vents.html (/vents) i app/ tal com els serveix el
// servidor, i ui.json. L'escriptori la porta a dins i només demana /api/ al servidor.
func ExportUI(dir, gregalVersion string) error {
	b := newUIBuild()
	write := func(rel string, raw []byte) error {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		return os.WriteFile(p, raw, 0o644)
	}
	if err := write("index.html", []byte(b.html)); err != nil {
		return err
	}
	if err := write("vents.html", []byte(b.vents)); err != nil {
		return err
	}
	names := map[string]bool{}
	collect := func(fsys fs.FS, root string) error {
		return fs.WalkDir(fsys, root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasPrefix(p, "app/") {
				names[p] = true
			}
			return err
		})
	}
	if err := collect(assets, "app"); err != nil {
		return err
	}
	for _, p := range products() {
		if p.Assets != nil {
			if err := collect(p.Assets, "."); err != nil {
				return err
			}
		}
	}
	for name := range names {
		raw, err := b.asset(name)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if err := write(name, raw); err != nil {
			return err
		}
	}
	info, _ := json.MarshalIndent(UIInfo{Gregal: gregalVersion, UI: b.version, Protocol: APIProtocol}, "", "  ")
	return write("ui.json", info)
}
