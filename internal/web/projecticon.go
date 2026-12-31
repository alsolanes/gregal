package web

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Icona real del projecte (projecticon.go). La barra lateral i el selector
// de projectes hi posen la icona de l'app Android o el favicon del web
// quan el projecte en té una; si no, la carpeta de sempre.
//
// Seguretat: l'accés és de només lectura, lligat a un projecte autoritzat
// (el workspace d'ara o un dels recents), amb llistes de candidats tancades
// (res de passejar el disc), mida màxima, i tota lectura i tota lectura de
// metadades passa per os.OpenRoot de l'arres del projecte: cap enllaç
// simbòlic no pot escapar de l'arrel, ni tan sols amb una cursa entre la
// comprovació i l'obertura. Cap SVG ni cap petició externa: si el manifest
// diu https://… o data:, s'ignora.

const (
	// Una icona més gran que això no n'és una: es refusa abans de llegir-la.
	maxIconFile = 2 << 20
	// Els fitxers petits que es llegeixen per detectar la icona.
	maxManifestRead = 256 << 10
	maxHTMLRead     = 512 << 10
	maxWebsManifest = 64 << 10
	// Sense rescan infinit: si cap fitxer marcador ha canviat, es torna
	// la resposta de l'escaneig anterior. Els marcadors són els candidats
	// mateixos, així que afegir una icona nova es veu en el següent toc.
	iconScanInterval = 30 * time.Second
	// Cerca genèrica dins del projecte: prou fonda per trobar un index.html
	// o una icona en un monorepo, amb un sostre d'entrades perquè no es
	// converteixi en un `find /` en projectes enormes.
	iconWalkMaxDepth   = 5
	iconWalkMaxEntries = 6000
)

// Candidats tancats: res de caminar el projecte sencer per trobar una icona.
var (
	androidManifestCandidates = []string{
		"app/src/main/AndroidManifest.xml",
		"src/main/AndroidManifest.xml",
		"AndroidManifest.xml",
		"android/app/src/main/AndroidManifest.xml",
		"platforms/android/app/src/main/AndroidManifest.xml",
	}
	htmlCandidates = []string{
		"index.html", "public/index.html", "static/index.html", "web/index.html",
		"www/index.html", "dist/index.html", "docs/index.html", "src/index.html",
		"app/index.html", "site/index.html",
	}
	websManifestCandidates = []string{
		"manifest.webmanifest", "site.webmanifest", "manifest.json",
		"public/manifest.json", "static/manifest.json", "web/manifest.json",
		"dist/manifest.json", "www/manifest.json",
	}
	// Ubicacions de favicon de tota la vida, per carpetes.
	faviconDirs  = []string{"", "public", "static", "web", "www", "dist", "docs", "assets", "src", "app", "images", "img"}
	faviconNames = []string{"favicon.png", "apple-touch-icon.png", "apple-touch-icon-precomposed.png", "favicon.ico", "favicon.webp", "favicon.jpg"}
	// Densitats d'Android, de més a menys ("" = carpeta sense qualificador).
	// anydpi-v26 primer: una icona adaptativa amb foreground raster escala
	// millor que cap raster fix.
	densityDirs = []string{"anydpi-v26", "xxxhdpi", "xxhdpi", "xhdpi", "hdpi", "mdpi", "ldpi", ""}
	rasterExts  = []string{".png", ".webp", ".jpg", ".jpeg"}
)

var (
	iconAttrRe = regexp.MustCompile(`android:icon\s*=\s*"([^"]+)"`)
	// El foreground (i el background) d'una icona adaptativa (anydpi-v26).
	adaptiveRe  = regexp.MustCompile(`android:drawable\s*=\s*"([^"]+)"`)
	linkTagRe   = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	relAttrRe   = regexp.MustCompile(`(?i)\brel\s*=\s*"([^"]*)"`)
	hrefAttrRe  = regexp.MustCompile(`(?i)\bhref\s*=\s*"([^"]*)"`)
	sizesAttrRe = regexp.MustCompile(`(?i)\bsizes\s*=\s*"([^"]*)"`)
	xmlEntities = strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'")
)

// iconKind marca d'on ha sortit la icona (android, manifest de la web,
// enllaç de l'HTML o favicon convencional).
type iconKind string

type projectIcon struct {
	// File és la ruta resolta (sense enllaços simbòlics) dins del projecte,
	// per als tests i per entendre què s'ha servit. El que s'obre de debò
	// és Root+Rel amb os.Root, que no pot escapar ni amb una cursa.
	Root string // l'arrel del projecte, resolta
	Rel  string // ruta relativa a Root, amb barres
	Kind iconKind
}

// Buit?
func (ic projectIcon) Empty() bool { return ic.Rel == "" || ic.Root == "" }

// La cau d'icones: una entrada per projecte autoritzat. La signatura dels
// marcadors (mida + mtime dels candidats) evita reescanejar res que no
// hagi canviat; res d'escanejos carregosos a cada pintada de la barra.
type iconEntry struct {
	icon    projectIcon
	sig     string
	scanned time.Time
}

var iconCache sync.Map // arrel del projecte -> *iconEntry

// Quants escanejos complets s'han fet (per als tests: la cau ha d'estalviar-los).
var iconScans atomic.Int64

// iconContentTypeMagic reconeix els format raster per la capçalera.
func iconContentTypeMagic(raw []byte) string {
	switch {
	case len(raw) >= 8 && string(raw[:8]) == "\x89PNG\r\n\x1a\n":
		return "image/png"
	case len(raw) >= 3 && raw[0] == 0xff && raw[1] == 0xd8:
		return "image/jpeg"
	case len(raw) >= 6 && (string(raw[:6]) == "GIF87a" || string(raw[:6]) == "GIF89a"):
		return "image/gif"
	}
	return ""
}

// iconContentTypeMore reconeix els formats amb capçalera més llarga.
func iconContentTypeMore(raw []byte) string {
	switch {
	case len(raw) >= 12 && string(raw[:4]) == "RIFF" && string(raw[8:12]) == "WEBP":
		return "image/webp"
	case len(raw) >= 4 && raw[0] == 0 && raw[1] == 0 && raw[2] == 1 && raw[3] == 0:
		return "image/x-icon"
	case len(raw) >= 2 && raw[0] == 'B' && raw[1] == 'M':
		return "image/bmp"
	}
	return ""
}

// iconContentType d'una icona per màgia, no per extensió: SVG i companyia
// mai surten d'aquí.
func iconContentType(raw []byte) string {
	if ct := iconContentTypeMagic(raw); ct != "" {
		return ct
	}
	return iconContentTypeMore(raw)
}

// sameDir compara dos directoris resolt-ne els enllaços simbòlics (i, a
// Windows, sense distingir majúscules: el mateix camí hi arriba amb dues
// caixes diferents).
func sameDir(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	ra, erra := filepath.EvalSymlinks(a)
	rb, errb := filepath.EvalSymlinks(b)
	if erra != nil || errb != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ra, rb)
	}
	return ra == rb
}

// authorizedProjectRoot dona l'arrel d'un projecte autoritzat per a la
// icona: el workspace d'ara o un dels recents, sempre passant pel repo
// mare si és un worktree. Fora d'aquí, res. És exactament el mateix
// conjunt que ensenya /api/workspaces, que és d'on la web treu la llista
// de projectes: la icona no amplia mai el que l'usuari ja veu.
func (s *Server) authorizedProjectRoot(path string) string {
	abs, err := resolveWorkspace(path)
	if err != nil {
		return ""
	}
	root := projectDirOf(abs)
	if root == "" {
		return ""
	}
	s.mu.Lock()
	cur := s.cwd
	s.mu.Unlock()
	if sameDir(root, projectDirOf(cur)) {
		return root
	}
	wsMu.Lock()
	list := loadWorkspaces()
	wsMu.Unlock()
	for _, e := range list {
		if sameDir(root, projectDirOf(e.Path)) {
			return root
		}
	}
	return ""
}

// resolveRoot dóna l'arrel del projecte sense enllaços simbòlics, que és
// la que s'obre amb os.OpenRoot.
func resolveRoot(root string) string {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return ""
	}
	return resolved
}

// boundedReadRel llegeix com a molt limit octets d'un fitxer regular dins
// de l'arrel, amb os.Root: res de directoris, res de fitxers gegants, cap
// enllaç simbòlic que escapi (ni als components ni amb una cursa).
func boundedReadRel(rroot *os.Root, rel string, limit int64) ([]byte, error) {
	f, err := rroot.Open(rel)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > limit {
		return nil, errFitxerFora
	}
	return io.ReadAll(io.LimitReader(f, limit))
}

type boundedReadError struct{}

func (boundedReadError) Error() string { return "fitxer fora dels límits d'icona" }

var errFitxerFora error = boundedReadError{}

// iconRelInside valida rel com a icona dins d'una arrel ja oberta amb
// os.Root: netejat, local, regular, dins dels límits i amb màgia
// d'imatge. os.Root no segueix enllaços simbòlics en cap component, i la
// Stat és la del fitxer ja obert: cap cursa possible. Retorna el rel net
// (amb barres) i el tipus.
func iconRelInside(rroot *os.Root, rel string) (string, iconKind, bool) {
	rel = strings.TrimSpace(xmlEntities.Replace(rel))
	if rel == "" || !filepath.IsLocal(rel) || strings.Contains(rel, "\x00") {
		return "", "", false
	}
	rel = filepath.ToSlash(filepath.Clean(rel))
	f, err := rroot.Open(rel)
	if err != nil {
		return "", "", false
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > maxIconFile {
		return "", "", false
	}
	raw, err := io.ReadAll(io.LimitReader(f, 512))
	if err != nil || iconContentType(raw) == "" {
		return "", "", false
	}
	return rel, iconKind(strings.TrimPrefix(strings.ToLower(path.Ext(rel)), ".")), true
}

// iconRelProjecte munta el projectIcon d'un rel ja validat.
func iconRelProjecte(rootResolved, rel string, kind iconKind) projectIcon {
	return projectIcon{Root: rootResolved, Rel: rel, Kind: kind}
}

// iconAliasParse separa "«@mipmap/ic_launcher»" en tipus i nom, o dona
// buit si no n'és un àlies de recurs.
func iconAliasParse(value string) (string, string) {
	v := strings.TrimPrefix(strings.TrimSpace(value), "@")
	typ, name, ok := strings.Cut(v, "/")
	if !ok || typ == "" || name == "" || strings.ContainsAny(name, "./\\") {
		return "", ""
	}
	return typ, name
}

// Directoris que no es recorren mai buscant una icona: cauen, són
// dependències o sortides generades, o poden contenir altres projectes.
var iconWalkSkipDirs = map[string]bool{
	".git": true, ".hg": true, ".svn": true, ".gregal": true,
	"node_modules": true, "vendor": true, "venv": true, ".venv": true,
	"__pycache__": true, "build": true, "target": true, "dist": true,
	"out": true, ".gradle": true, ".next": true, ".nuxt": true,
	"coverage": true, "pods": true, "deriveddata": true, "bin": true, "obj": true,
}

var (
	conventionalIconNames = map[string]int{
		"app-icon.png": 100, "apple-touch-icon.png": 95, "apple-touch-icon-precomposed.png": 94,
		"favicon.png": 80, "favicon.ico": 78, "favicon.webp": 76, "favicon.jpg": 75, "favicon.jpeg": 75,
		"icon.png": 70, "icon.ico": 69, "icon.webp": 68, "icon.jpg": 67, "icon.jpeg": 67,
	}
	numberedIconRe = regexp.MustCompile(`^(?:icon|app-icon)[-_]?(\d+)\.(png|webp|jpg|jpeg|ico)$`)
)

func conventionalIconScore(name string) int {
	if score, ok := conventionalIconNames[name]; ok {
		return score
	}
	if m := numberedIconRe.FindStringSubmatch(name); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return 50 + min(n, 1024)/16
		}
	}
	return 0
}

// iconWalk són els candidats trobats recorrent el projecte de manera
// genèrica, sense una ruta feta a mida per a un projecte concret.
type iconWalk struct {
	android   []string
	html      []string
	manifests []string
	icons     []string
}

// walkProjectIconFiles recorre el projecte en amplada (primer el que és
// més a prop de l'arrel), amb sostre de profunditat i d'entrades, sense
// seguir enllaços simbòlics ni entrar en directoris generats o de
// dependències. Tot passa per os.Root: no es pot sortir de l'arrel.
func walkProjectIconFiles(rroot *os.Root) iconWalk {
	var out iconWalk
	type dirItem struct {
		rel   string
		depth int
	}
	queue := []dirItem{{rel: ".", depth: 0}}
	seen := 0
	for len(queue) > 0 && seen < iconWalkMaxEntries {
		cur := queue[0]
		queue = queue[1:]
		entries, err := fs.ReadDir(rroot.FS(), cur.rel)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if seen >= iconWalkMaxEntries {
				break
			}
			seen++
			name := e.Name()
			lower := strings.ToLower(name)
			rel := name
			if cur.rel != "." {
				rel = cur.rel + "/" + name
			}
			if e.IsDir() {
				if strings.HasPrefix(name, ".") || iconWalkSkipDirs[lower] || cur.depth >= iconWalkMaxDepth {
					continue
				}
				queue = append(queue, dirItem{rel: rel, depth: cur.depth + 1})
				continue
			}
			if !e.Type().IsRegular() {
				continue
			}
			switch {
			case lower == "androidmanifest.xml":
				out.android = append(out.android, rel)
			case lower == "index.html" || lower == "index.htm":
				out.html = append(out.html, rel)
			case lower == "manifest.json" || lower == "manifest.webmanifest" ||
				lower == "site.webmanifest" || strings.HasSuffix(lower, ".webmanifest"):
				out.manifests = append(out.manifests, rel)
			case conventionalIconScore(lower) > 0:
				out.icons = append(out.icons, rel)
			}
		}
	}
	return out
}

// androidResourceFile troba el fitxer d'un recurs de res/ per densitat:
// xxxhdpi primer i la carpeta nua al final. Només rasters: una icona en
// XML vectorial no es pot renderitzar de manera segura aquí. resDir és
// relatiu a root, amb barres. prof és la profunditat de resolució
// d'àlies: un XML que es referenciï a si mateix (o un cicle) no pot
// embussar l'escaneig.
func androidResourceFile(rroot *os.Root, resDir, typ, name string, prof int) (string, iconKind) {
	if prof > iconAliasMaxProf {
		return "", ""
	}
	types := []string{typ}
	if typ != "mipmap" && typ != "drawable" {
		types = append(types, "mipmap", "drawable")
	}
	for _, t := range types {
		for _, dpi := range densityDirs {
			dir := t
			if dpi != "" {
				dir = t + "-" + dpi
			}
			for _, ext := range rasterExts {
				if rel, kind, ok := iconRelInside(rroot, resDir+"/"+dir+"/"+name+ext); ok {
					return rel, kind
				}
			}
			if rel, kind := adaptiveForeground(rroot, resDir, resDir+"/"+dir+"/"+name+".xml", prof+1); rel != "" {
				return rel, kind
			}
		}
	}
	return "", ""
}

// Un manifest que apunta a un XML que torna al mateix àlies no pot fer
// créixer la recursió: dos salts d'àlies i prou.
const iconAliasMaxProf = 2

// adaptiveForeground llegeix un XML d'icona adaptativa (mipmap-anydpi-v26)
// i dona el raster del seu foreground, si n'hi ha un de local. Un foreground
// vectorial no es pot rasteritzar aquí: es deixa per als PNG de densitat.
func adaptiveForeground(rroot *os.Root, resDir, xmlRel string, prof int) (string, iconKind) {
	if prof > iconAliasMaxProf {
		return "", ""
	}
	raw, err := boundedReadRel(rroot, xmlRel, maxManifestRead)
	if err != nil {
		return "", ""
	}
	// El foreground és el que es veu, però l'XML pot portar el background
	// abans: es proven tots els drawable fins que un resol a raster local.
	for _, m := range adaptiveRe.FindAllSubmatch(raw, -1) {
		typ, name := iconAliasParse(xmlEntities.Replace(string(m[1])))
		if typ == "" {
			continue
		}
		if rel, kind := androidResourceFile(rroot, resDir, typ, name, prof); rel != "" {
			return rel, kind
		}
	}
	return "", ""
}

// androidManifestNearRoot accepta els manifests d'una app Android pròpia
// del projecte (a l'arrel o en una carpeta de primer nivell com android/ o
// app-android/), no els d'un subprojecte dins d'una carpeta com jocs/ o
// packages/, que no és la icona d'aquest projecte.
func androidManifestNearRoot(rel string) bool {
	rel = path.Clean(filepath.ToSlash(rel))
	if rel == "AndroidManifest.xml" {
		return true
	}
	for _, tail := range []string{"/app/src/main/AndroidManifest.xml", "/src/main/AndroidManifest.xml"} {
		if strings.HasSuffix(rel, tail) {
			prefix := strings.TrimSuffix(rel, tail)
			return prefix == "" || !strings.Contains(prefix, "/")
		}
	}
	return false
}

// androidIcon segueix el manifest d'Android fins a un raster dins del
// projecte: l'àlies android:icon (amb densitats i icona adaptativa) o una
// ruta de fitxer directa. El res/ va al costat del manifest
// (app/src/main/res) o, amb el manifest a l'arrel, a res/ del projecte.
func androidIcon(rootResolved string, rroot *os.Root, discovered []string) projectIcon {
	candidates := make([]string, 0, len(androidManifestCandidates)+len(discovered))
	candidates = append(candidates, androidManifestCandidates...)
	candidates = append(candidates, discovered...)
	seen := map[string]bool{}
	for _, manifestRel := range candidates {
		if seen[manifestRel] {
			continue
		}
		seen[manifestRel] = true
		raw, err := boundedReadRel(rroot, manifestRel, maxManifestRead)
		if err != nil {
			continue
		}
		m := iconAttrRe.FindSubmatch(raw)
		if m == nil {
			continue
		}
		value := xmlEntities.Replace(string(m[1]))
		resDir := path.Join(path.Dir(manifestRel), "res")
		if strings.HasPrefix(value, "@") {
			typ, name := iconAliasParse(value)
			if typ == "" {
				continue
			}
			if rel, kind := androidResourceFile(rroot, resDir, typ, name, 0); rel != "" {
				return iconRelProjecte(rootResolved, rel, kind)
			}
			continue
		}
		if rel, kind, ok := iconRelInside(rroot, value); ok {
			return iconRelProjecte(rootResolved, rel, kind)
		}
	}
	return projectIcon{}
}

// webManifestSizesArea dona l'àrea declarada a "sizes" ("192x192"), o
// zero si no es pot interpretar.
func webManifestSizesArea(s string) int {
	w, h, ok := strings.Cut(strings.ToLower(strings.TrimSpace(s)), "x")
	if !ok {
		return 0
	}
	wi, err1 := strconv.Atoi(strings.TrimSpace(w))
	hi, err2 := strconv.Atoi(strings.TrimSpace(h))
	if err1 != nil || err2 != nil || wi <= 0 || hi <= 0 {
		return 0
	}
	return wi * hi
}

// webManifestEntry avalua una entrada del manifest: la icona local si n'hi
// ha (les URLs externes i data: s'ignoren: res de xarxa) i la seva àrea.
func webManifestEntry(rootResolved string, rroot *os.Root, dir, src, sizes, typ string) (projectIcon, int, bool) {
	src = stripURLQuery(strings.TrimSpace(xmlEntities.Replace(src)))
	if src == "" || strings.Contains(typ, "svg") || strings.HasSuffix(strings.ToLower(src), ".svg") {
		return projectIcon{}, 0, false
	}
	// Només fitxers locals: les URLs d'altres llocs no es toquen.
	if strings.Contains(src, "://") || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "//") {
		return projectIcon{}, 0, false
	}
	joined := strings.TrimPrefix(src, "/")
	if dir != "." && !strings.HasPrefix(src, "/") {
		joined = dir + "/" + joined
	}
	f, kind, ok := iconRelInside(rroot, joined)
	if !ok {
		return projectIcon{}, 0, false
	}
	return iconRelProjecte(rootResolved, f, kind), webManifestSizesArea(sizes), true
}

// webManifestFromRel llegeix un candidat a manifest i en torna la millor
// icona local (l'última en cas d'empat d'àrea).
func webManifestFromRel(rootResolved string, rroot *os.Root, rel string) (projectIcon, int, bool) {
	raw, err := boundedReadRel(rroot, rel, maxWebsManifest)
	if err != nil {
		return projectIcon{}, 0, false
	}
	var manifest struct {
		Icons []struct {
			Src   string `json:"src"`
			Sizes string `json:"sizes"`
			Type  string `json:"type"`
		} `json:"icons"`
	}
	if json.Unmarshal(raw, &manifest) != nil {
		return projectIcon{}, 0, false
	}
	dir := path.Dir(rel)
	best, bestArea, found := projectIcon{}, 0, false
	for _, ic := range manifest.Icons {
		icon, area, ok := webManifestEntry(rootResolved, rroot, dir, ic.Src, ic.Sizes, ic.Type)
		if ok && area >= bestArea {
			best, bestArea, found = icon, area, true
		}
	}
	return best, bestArea, found
}

// webManifestIcon mira el manifest de la web app (icons[]) i n'agafa el
// raster més gran, entre les ubicacions conegudes i els trobats recorrent
// el projecte.
func webManifestIcon(rootResolved string, rroot *os.Root, discovered []string) projectIcon {
	best := projectIcon{}
	bestArea := 0
	seen := map[string]bool{}
	candidates := make([]string, 0, len(websManifestCandidates)+len(discovered))
	candidates = append(candidates, websManifestCandidates...)
	candidates = append(candidates, discovered...)
	for _, rel := range candidates {
		if seen[rel] {
			continue
		}
		seen[rel] = true
		if icon, area, ok := webManifestFromRel(rootResolved, rroot, rel); ok && area > bestArea {
			best, bestArea = icon, area
		}
	}
	return best
}

func stripURLQuery(raw string) string {
	if i := strings.IndexAny(raw, "?#"); i >= 0 {
		return raw[:i]
	}
	return raw
}

func localIconHref(dir, href string) string {
	href = stripURLQuery(strings.TrimSpace(xmlEntities.Replace(href)))
	if href == "" || strings.Contains(href, "://") || strings.HasPrefix(href, "data:") || strings.HasPrefix(href, "//") {
		return ""
	}
	href = strings.TrimPrefix(href, "/")
	if dir != "." {
		href = dir + "/" + href
	}
	return href
}

// htmlLinkSizesArea és l'àrea més gran declarada a sizes="32x32 64x64".
func htmlLinkSizesArea(s string) int {
	best := 0
	for _, f := range strings.Fields(s) {
		if area := webManifestSizesArea(f); area > best {
			best = area
		}
	}
	return best
}

// htmlIconFromRel processa un candidat a index.html i tria la icona local
// més bona: la del manifest, l'apple-touch-icon o el <link rel="icon"> de
// més mida. Els enllaços cap a fora (https, //, data:) i els SVG no compten:
// res de xarxa, res de vectorial.
func htmlIconFromRel(rootResolved string, rroot *os.Root, htmlRel string, manifests []string) projectIcon {
	raw, err := boundedReadRel(rroot, htmlRel, maxHTMLRead)
	if err != nil {
		return projectIcon{}
	}
	best, bestArea := projectIcon{}, 0
	for _, tag := range linkTagRe.FindAllString(string(raw), -1) {
		relm := relAttrRe.FindStringSubmatch(tag)
		hrefm := hrefAttrRe.FindStringSubmatch(tag)
		if relm == nil || hrefm == nil {
			continue
		}
		rel := strings.ToLower(relm[1])
		linked := localIconHref(path.Dir(htmlRel), hrefm[1])
		if linked == "" || strings.HasSuffix(strings.ToLower(linked), ".svg") {
			continue
		}
		if strings.Contains(rel, "manifest") {
			if webm, _, ok := webManifestFromRel(rootResolved, rroot, linked); ok && !webm.Empty() {
				return webm
			}
			if f, kind, ok := iconRelInside(rroot, linked); ok {
				return iconRelProjecte(rootResolved, f, kind)
			}
			if webm := webManifestIcon(rootResolved, rroot, manifests); !webm.Empty() {
				return webm
			}
			continue
		}
		if !strings.Contains(rel, "icon") {
			continue
		}
		f, kind, ok := iconRelInside(rroot, linked)
		if !ok {
			continue
		}
		area := 0
		if sm := sizesAttrRe.FindStringSubmatch(tag); sm != nil {
			area = htmlLinkSizesArea(sm[1])
		}
		// Un apple-touch-icon sense sizes sol ser la icona gran de l'app;
		// el rel="icon" sense mida és el favicon petit de sempre.
		if area == 0 {
			if strings.Contains(rel, "apple-touch-icon") {
				area = 180 * 180
			} else {
				area = 48 * 48
			}
		}
		if area > bestArea {
			best, bestArea = iconRelProjecte(rootResolved, f, kind), area
		}
	}
	return best
}

// htmlIcon segueix el <link rel="manifest"> o <link rel="icon"> de l'HTML
// local, primer a les ubicacions conegudes i després als index.html trobats
// recorrent el projecte.
func htmlIcon(rootResolved string, rroot *os.Root, discovered []string) projectIcon {
	seen := map[string]bool{}
	for _, list := range [][]string{htmlCandidates, discovered} {
		for _, htmlRel := range list {
			if seen[htmlRel] {
				continue
			}
			seen[htmlRel] = true
			if icon := htmlIconFromRel(rootResolved, rroot, htmlRel, discovered); !icon.Empty() {
				return icon
			}
		}
	}
	return projectIcon{}
}

// conventionalIcon mira les ubicacions de favicon de sempre i, si no hi
// ha res, les icones amb nom convencional trobades recorrent el projecte
// (la de més prioritat i menys fonda primer).
func conventionalIcon(rootResolved string, rroot *os.Root, discovered []string) projectIcon {
	for _, dir := range faviconDirs {
		for _, name := range faviconNames {
			rel := name
			if dir != "" {
				rel = dir + "/" + name
			}
			if f, kind, ok := iconRelInside(rroot, rel); ok {
				return iconRelProjecte(rootResolved, f, kind)
			}
		}
	}
	type cand struct {
		rel   string
		score int
		depth int
	}
	cands := make([]cand, 0, len(discovered))
	for _, rel := range discovered {
		score := conventionalIconScore(strings.ToLower(path.Base(rel)))
		if score == 0 {
			continue
		}
		cands = append(cands, cand{rel: rel, score: score, depth: strings.Count(rel, "/")})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		if cands[i].depth != cands[j].depth {
			return cands[i].depth < cands[j].depth
		}
		return cands[i].rel < cands[j].rel
	})
	for _, c := range cands {
		if f, kind, ok := iconRelInside(rroot, c.rel); ok {
			return iconRelProjecte(rootResolved, f, kind)
		}
	}
	return projectIcon{}
}

// scanProjectIcon fa la detecció completa: Android primer (la icona de
// l'app és la més pròpia), després el manifest de la web, l'HTML i el
// favicon convencional. Tot, amb l'arrel oberta amb os.Root.
func scanProjectIcon(root string) projectIcon {
	rootResolved := resolveRoot(root)
	if rootResolved == "" {
		return projectIcon{}
	}
	rroot, err := os.OpenRoot(rootResolved)
	if err != nil {
		return projectIcon{}
	}
	defer func() { _ = rroot.Close() }()
	if ic := androidIcon(rootResolved, rroot, nil); !ic.Empty() {
		return ic
	}
	found := walkProjectIconFiles(rroot)
	var nearAndroid []string
	for _, rel := range found.android {
		if androidManifestNearRoot(rel) {
			nearAndroid = append(nearAndroid, rel)
		}
	}
	if ic := androidIcon(rootResolved, rroot, nearAndroid); !ic.Empty() {
		return ic
	}
	if ic := webManifestIcon(rootResolved, rroot, found.manifests); !ic.Empty() {
		return ic
	}
	if ic := htmlIcon(rootResolved, rroot, found.html); !ic.Empty() {
		return ic
	}
	return conventionalIcon(rootResolved, rroot, found.icons)
}

// iconMarkersSignature estadística dels candidats: si ningú ha canviat
// (mida o mtime), el resultat de l'escaneig anterior encara val. La Stat
// també amb os.Root: cap metadada d'un fitxer fora de l'arrel, ni amb una
// cursa.
func iconMarkersSignature(root string) string {
	rootResolved := resolveRoot(root)
	if rootResolved == "" {
		return "sense-arrel;"
	}
	rroot, err := os.OpenRoot(rootResolved)
	if err != nil {
		return "sense-arrel;"
	}
	defer func() { _ = rroot.Close() }()
	var b strings.Builder
	marker := func(rel string) {
		st, err := rroot.Stat(rel)
		if err != nil {
			b.WriteString(rel + ":-;")
			return
		}
		b.WriteString(rel + ":" + strconv.FormatInt(st.Size(), 10) + ":" + strconv.FormatInt(st.ModTime().Unix(), 10) + ";")
	}
	for _, rel := range androidManifestCandidates {
		marker(rel)
	}
	for _, rel := range htmlCandidates {
		marker(rel)
	}
	for _, rel := range websManifestCandidates {
		marker(rel)
	}
	for _, dir := range faviconDirs {
		marker(path.Join(dir, "favicon.png"))
	}
	return b.String()
}

// iconaEncaraViva mira que la icona del cau encara sigui un raster vàlid
// dins de l'arrel: cau transparent i la propera petició torna a escanejar.
func iconaEncaraViva(icon projectIcon) bool {
	rroot, err := os.OpenRoot(icon.Root)
	if err != nil {
		return false
	}
	defer func() { _ = rroot.Close() }()
	_, _, ok := iconRelInside(rroot, icon.Rel)
	return ok
}

// projectIconFor dóna la icona d'un projecte autoritzat, amb la cau de
// marcadors per no reescanejar res que no hagi canviat. Els projectes
// autoritzats són els que ja té el servidor: mai una ruta qualsevol.
func (s *Server) projectIconFor(path string) projectIcon {
	root := s.authorizedProjectRoot(path)
	if root == "" {
		return projectIcon{}
	}
	sig := iconMarkersSignature(root)
	if e, ok := iconCache.Load(root); ok {
		entry := e.(*iconEntry)
		// Es reutilitza mentre els marcadors no hagin canviat i sigui
		// recent; passat l'interval es torna a mirar perquè hi ha icones
		// (favicon.ico, apple-touch-icon) que no són marcadors.
		if entry.sig == sig && time.Since(entry.scanned) < iconScanInterval {
			if entry.icon.Empty() {
				return projectIcon{}
			}
			if iconaEncaraViva(entry.icon) {
				return entry.icon
			}
			iconCache.Delete(root)
			return projectIcon{}
		}
	}
	iconScans.Add(1)
	icon := scanProjectIcon(root)
	iconCache.Store(root, &iconEntry{icon: icon, sig: sig, scanned: time.Now()})
	return icon
}

// handleProjectIcon serveix la icona del projecte demanada per ?path=.
// Només lectura, només dins del projecte autoritzat (os.Root), només
// imatges reconegudes per màgia, amb ETag perquè el navegador no la torni
// a baixar a cada pintada de la barra lateral.
func (s *Server) handleProjectIcon(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	icon := s.projectIconFor(r.URL.Query().Get("path"))
	if icon.Empty() {
		w.Header().Set("Cache-Control", "private, max-age=60")
		http.Error(w, "no icon", http.StatusNotFound)
		return
	}
	rroot, err := os.OpenRoot(icon.Root)
	if err != nil {
		http.Error(w, "no icon", http.StatusNotFound)
		return
	}
	defer func() { _ = rroot.Close() }()
	f, err := rroot.Open(icon.Rel)
	if err != nil {
		http.Error(w, "no icon", http.StatusNotFound)
		return
	}
	defer func() { _ = f.Close() }()
	// La Stat del fitxer ja obert: cap cursa entre la validació i el servei.
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > maxIconFile {
		http.Error(w, "no icon", http.StatusNotFound)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxIconFile))
	if err != nil {
		http.Error(w, "no icon", http.StatusNotFound)
		return
	}
	ct := iconContentType(raw)
	if ct == "" {
		http.Error(w, "no icon", http.StatusNotFound)
		return
	}
	etag := `"` + strconv.FormatInt(st.ModTime().Unix(), 16) + "-" + strconv.FormatInt(st.Size(), 16) + `"`
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", strconv.Itoa(len(raw)))
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if r.Method != http.MethodHead {
		_, _ = w.Write(raw)
	}
}
