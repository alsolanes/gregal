package web

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Chat embeds must not grant access to the project picker or sibling sites.
// The first byte is the depth of the signed directory (0 = single file at root).
const sitePreviewKeyLen = 2 + 40

func (s *Server) sitePreviewKey(root previewRootSlug, name string, depth int) string {
	secret := s.previewSecret()
	if secret == "" || depth < 0 || depth > 255 {
		return ""
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = fmt.Fprintf(mac, "gregal-site-v1\x00%s\x00%s\x00%d\x00%s", filepath.Clean(root.Dir), root.Slug, depth, name)
	return fmt.Sprintf("%02x", depth) + hex.EncodeToString(mac.Sum(nil)[:20])
}

func (s *Server) sitePreviewURL(root previewRootSlug, rel string) string {
	if !siteAsset(rel) {
		return ""
	}
	depth, scope := strings.Count(rel, "/"), path.Dir(rel)
	if depth == 0 {
		scope = rel
	}
	key := s.sitePreviewKey(root, scope, depth)
	if key == "" {
		return ""
	}
	return (&url.URL{Path: previewPrefix + key + "/" + root.Slug + "/" + rel}).EscapedPath()
}

var errNoSite = errors.New("site preview unavailable")

func sitePath(rel string) bool {
	if !fs.ValidPath(rel) || strings.ContainsAny(rel, "\\\x00:") || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return false
	}
	for _, p := range strings.Split(rel, "/") {
		if strings.HasPrefix(p, ".") || strings.HasSuffix(p, ".") || strings.TrimSpace(p) != p || strings.EqualFold(p, "node_modules") {
			return false
		}
	}
	return true
}

func siteAsset(rel string) bool {
	if !sitePath(rel) {
		return false
	}
	switch strings.ToLower(path.Ext(rel)) {
	case ".html", ".htm", ".css", ".js", ".mjs", ".svg", ".png", ".jpg", ".jpeg", ".webp", ".gif", ".avif", ".ico", ".bmp", ".webmanifest",
		".woff", ".woff2", ".ttf", ".otf", ".mp3", ".wav", ".ogg", ".mp4", ".webm", ".m4a", ".vtt", ".wasm", ".json":
		return true
	}
	return false
}

// A directory link, including a Windows junction, cannot extend a site's scope.
func siteDirectory(root, rel string) (string, error) {
	if !sitePath(rel) {
		return "", errNoSite
	}
	dir := filepath.Join(root, filepath.FromSlash(rel))
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", errNoSite
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil || real != filepath.Join(realRoot, filepath.FromSlash(rel)) {
		return "", errNoSite
	}
	return dir, nil
}

// decodedPath is a URL.Path, already unescaped exactly once.
func (s *Server) sitePreviewTarget(decodedPath string) (string, string, error) {
	rest, has := strings.CutPrefix(decodedPath, previewPrefix)
	key, rest, ok := strings.Cut(rest, "/")
	if !has || !ok || len(key) != sitePreviewKeyLen {
		return "", "", errNoSite
	}
	depth, err := strconv.ParseUint(key[:2], 16, 8)
	slug, rel, ok := strings.Cut(rest, "/")
	if err != nil || !ok || !siteAsset(rel) {
		return "", "", errNoSite
	}
	parts := strings.Split(rel, "/")
	if int(depth) >= len(parts) {
		return "", "", errNoSite
	}
	scope := strings.Join(parts[:depth], "/")
	if depth == 0 {
		if len(parts) != 1 {
			return "", "", errNoSite
		}
		scope = rel
	}
	for _, root := range s.previewRoots() {
		if root.Slug != slug || !hmac.Equal([]byte(key), []byte(s.sitePreviewKey(root, scope, int(depth)))) {
			continue
		}
		if depth == 0 {
			return root.Dir, rel, nil
		}
		dir, err := siteDirectory(root.Dir, scope)
		if err != nil {
			return "", "", err
		}
		return dir, strings.Join(parts[depth:], "/"), nil
	}
	return "", "", errNoSite
}

// No directory listings. All file opens are rooted, including asset requests
// from scripts and images, which arrive independently of the HTML request.
func serveSiteAsset(w http.ResponseWriter, r *http.Request, dir, file string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	if !siteAsset(file) {
		http.NotFound(w, r)
		return
	}
	f, err := os.OpenInRoot(dir, filepath.FromSlash(file))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	previewHeaders(w)
	ct := mime.TypeByExtension(strings.ToLower(path.Ext(file)))
	if ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	var content io.ReadSeeker = f
	if strings.HasPrefix(ct, "text/html") && st.Size() <= previewShimMax {
		raw, err := io.ReadAll(io.LimitReader(f, previewShimMax+1))
		if err != nil || len(raw) > previewShimMax {
			http.NotFound(w, r)
			return
		}
		content = bytes.NewReader(injectStorageShim(raw))
	}
	http.ServeContent(w, r, path.Base(file), st.ModTime(), content)
}
