package web

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func projectStack(dir string) string {
	if dir == "" {
		return ""
	}
	var stack []string
	for _, pair := range [][2]string{{"go.mod", "Go"}, {"package.json", "Node.js"}, {"tsconfig.json", "TypeScript"}, {"Cargo.toml", "Rust"}, {"pyproject.toml", "Python"}, {"build.gradle.kts", "Kotlin"}, {"pubspec.yaml", "Flutter"}, {"index.html", "HTML"}} {
		if info, err := os.Stat(filepath.Join(dir, pair[0])); err == nil && info.Mode().IsRegular() {
			stack = append(stack, pair[1])
		}
	}
	return strings.Join(stack, " · ")
}

// Only the owner's published static files, never a URL, source tree or running app.
func (s *Server) handleProjectCover(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	id := r.PathValue("id")
	dir := ""
	switch r.PathValue("kind") {
	case "named":
		site := getWeb(id)
		if site != nil && site.Owner == s.remindOwner() && site.Current > 0 && strconv.Itoa(site.Current) == r.URL.Query().Get("version") {
			dir = webVersionDir(site.Name, site.Current)
		}
	case "site":
		if m, err := readShareMeta(id); err == nil && m.Kind == "site" && m.Owner == s.usuari() && !siteExpired(m) {
			dir = siteDir(id)
		}
	}
	if dir == "" {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	files := map[string][]byte{}
	remaining := 2 << 20
	add := func(name string) {
		f, e := root.Open(name)
		if e != nil {
			return
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() || info.Size() > int64(remaining) {
			return
		}
		b, e := io.ReadAll(io.LimitReader(f, int64(remaining+1)))
		if e == nil && len(b) <= remaining {
			files[name] = b
			remaining -= len(b)
		}
	}
	add("index.html")
	if len(files) == 0 {
		http.NotFound(w, r)
		return
	}
	var images []string
	_ = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".css":
			add(path)
		case ".jpg", ".jpeg", ".png", ".webp":
			images = append(images, path)
		}
		if len(files) >= 64 || remaining == 0 {
			return fs.SkipAll
		}
		return nil
	})
	for _, path := range images {
		if len(files) >= 64 || remaining == 0 {
			break
		}
		add(path)
	}
	writeJSON(w, map[string]any{"files": files})
}
