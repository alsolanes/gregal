package web

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const siteCopyDays = 7

type siteCopyManifest struct {
	Paths   []string `json:"paths"`
	Bytes   int      `json:"bytes"`
	Days    int      `json:"days"`
	Public  bool     `json:"public"`
	Confirm string   `json:"confirm"`
}

// Review and confirmation do not need a staging area. A change to a name,
// the content or the advertised public address requires another review.
func previewManifest(files []siteFile) siteCopyManifest {
	m := siteCopyManifest{Days: siteCopyDays, Public: publicBase() != ""}
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%d\x00%s\x00", m.Days, publicBase())
	for _, f := range files {
		m.Paths = append(m.Paths, f.rel)
		m.Bytes += len(f.data)
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00", f.rel, len(f.data))
		h.Write(f.data)
	}
	m.Confirm = hex.EncodeToString(h.Sum(nil))
	return m
}

func (s *Server) previewSnapshot(raw string) ([]siteFile, error) {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errNoSite
	}
	dir, file, err := s.sitePreviewTarget(u.Path)
	if err != nil {
		return nil, errNoSite
	}
	if _, err := s.resolveFilePath(dir); err != nil {
		return nil, err
	}
	// Root-level single files or a page other than the project's index
	// are not consent to share the rest of the workspace.
	key, _, _ := strings.Cut(strings.TrimPrefix(u.Path, previewPrefix), "/")
	single := strings.HasPrefix(key, "00") || file != "index.html"
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errNoSite
	}
	defer func() { _ = root.Close() }()
	total := 0
	var files []siteFile
	add := func(rel, name string) error {
		if len(files) >= siteMaxFiles {
			return fmt.Errorf("more than %d files", siteMaxFiles)
		}
		f, err := root.Open(filepath.FromSlash(rel))
		if err != nil {
			return errNoSite
		}
		defer func() { _ = f.Close() }()
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			return errNoSite
		}
		limit := min(siteMaxFileBytes, siteMaxBytes-total)
		if st.Size() > int64(limit) {
			return fmt.Errorf("site too large")
		}
		body, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
		if err != nil || len(body) > limit {
			return errNoSite
		}
		total += len(body)
		files = append(files, siteFile{rel: name, data: body})
		return nil
	}
	if single {
		if !strings.HasSuffix(strings.ToLower(file), ".html") && !strings.HasSuffix(strings.ToLower(file), ".htm") {
			return nil, errNoSite
		}
		if err := add(file, "index.html"); err != nil {
			return nil, err
		}
		return files, nil
	}
	hasIndex := false
	err = fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return errNoSite
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if !sitePath(rel) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !siteAsset(rel) {
			return nil
		}
		if rel == "index.html" {
			hasIndex = true
		}
		return add(rel, rel)
	})
	if err != nil {
		return nil, err
	}
	if !hasIndex {
		return nil, errNoSite
	}
	return files, nil
}
