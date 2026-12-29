package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"gregal/internal/tools"
)

// A static site needs no shell command, public address or persistent process
// for testing. Register just its web assets on loopback for this loop only.
// No token for the user's /p/ file browser enters tool arguments or output.
type windSiteChecks struct {
	mu    sync.Mutex
	sites map[string]*windSiteCheck
	// made: folders whose first page was written in this job.
	made []string
}

type windSiteCheck struct {
	base   string
	server *http.Server
	forget func()
}

// newPageDir is the folder where this call writes the first page of a new
// site, or "". Adding to a site that was already there does not count.
func newPageDir(workspace, name, args string) string {
	var a struct {
		Path string `json:"path"`
	}
	if name != "write" || json.Unmarshal([]byte(args), &a) != nil || a.Path == "" {
		return ""
	}
	file := filepath.FromSlash(a.Path)
	if !filepath.IsAbs(file) {
		file = filepath.Join(workspace, file)
	}
	dir := filepath.Dir(file)
	before, err := os.ReadDir(dir)
	if !isPage(file) || (err != nil && !errors.Is(err, os.ErrNotExist)) ||
		slices.ContainsFunc(before, func(e os.DirEntry) bool { return isPage(e.Name()) }) {
		return ""
	}
	return dir
}

func isPage(file string) bool {
	ext := strings.ToLower(filepath.Ext(file))
	return ext == ".html" || ext == ".htm"
}

// noteMade remembers it for the job, which may go on in the background.
func (b *windSiteChecks) noteMade(ctx context.Context, dir string) {
	if e := windEncarrecOf(ctx); e != nil {
		_ = e.update(func(r *windEncarrecRec) { r.Made = append(r.Made, dir) })
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.made = append(b.made, dir)
}

func (b *windSiteChecks) madeHere(ctx context.Context, dir string) bool {
	if e := windEncarrecOf(ctx); e != nil {
		e.mu.Lock()
		defer e.mu.Unlock()
		if slices.Contains(e.r.Made, dir) {
			return true
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Contains(b.made, dir)
}

func (b *windSiteChecks) close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, site := range b.sites {
		_ = site.server.Close()
		site.forget()
	}
	b.sites = nil
}

func (b *windSiteChecks) serve(dir string, own bool) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if site := b.sites[dir]; site != nil {
		return site.base, nil
	}
	if len(b.sites) >= 8 {
		return "", errors.New("too many distinct sites for one check")
	}
	key, err := newShareID()
	if err != nil {
		return "", err
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	prefix := "/site/" + key + "/"
	host := l.Addr().String()
	srv := &http.Server{
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 15 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			file, ok := strings.CutPrefix(r.URL.Path, prefix)
			if !ok || r.Host != host {
				http.NotFound(w, r)
				return
			}
			if file == "" || strings.HasSuffix(file, "/") {
				file += "index.html"
			}
			serveSiteAsset(w, r, dir, file)
		}),
	}
	base := "http://" + host + prefix
	if b.sites == nil {
		b.sites = make(map[string]*windSiteCheck)
	}
	site := &windSiteCheck{base: base, server: srv, forget: func() {}}
	if own {
		site.forget = tools.AllowOwnPreview(base)
	}
	b.sites[dir] = site
	go func() { _ = srv.Serve(l) }()
	return base, nil
}

func missingPage(file string) error {
	return fmt.Errorf("no page %q in the projects folder %s: project: paths start there", file, projectesDir())
}

func (b *windSiteChecks) prepare(ctx context.Context, s *Server, args string) (string, error) {
	if !strings.Contains(args, "project:") {
		return args, nil
	}
	var a map[string]any
	if err := json.Unmarshal([]byte(args), &a); err != nil {
		return "", err
	}
	scope, interactive := ctx.Value(interactiveWindKey{}).(windTurnScope)
	prepare := func(m map[string]any) error {
		raw, _ := m["url"].(string)
		requested, ok := strings.CutPrefix(raw, "project:")
		if !ok {
			return nil
		}
		if !interactive || scope.policy == nil || (m["action"] != "open" && m["action"] != "tab_new") {
			return errNoSite
		}
		file, fragment, _ := strings.Cut(strings.TrimPrefix(requested, "//"), "#")
		if !strings.Contains(file, "/") || !siteAsset(file) || (path.Ext(file) != ".html" && path.Ext(file) != ".htm") {
			return errors.New("browser opens project pages only from a folder inside the projects folder (project:folder/index.html). For a page anywhere else, do not move it: use screenshot with target page and its path")
		}
		dir, err := siteDirectory(projectesDir(), path.Dir(file))
		if err != nil {
			return missingPage(file)
		}
		full := filepath.Join(dir, path.Base(file))
		if _, err = s.resolveFilePath(full); err != nil {
			return errNoSite
		}
		read, _ := json.Marshal(map[string]string{"path": full})
		if d, _ := scope.policy.Decide(scope.mode, "read", string(read)); d != "allow" {
			return errNoSite
		}
		if rv := s.windRulesReview(ctx, "read", string(read)); rv.Kind == "never" || rv.Kind == "ask" || rv.Kind == "blocked" {
			return errNoSite
		}
		if info, err := os.Lstat(full); err != nil || !info.Mode().IsRegular() {
			return missingPage(file)
		}
		base, err := b.serve(dir, b.madeHere(ctx, dir))
		if err != nil {
			return err
		}
		m["url"] = base + path.Base(file)
		if fragment != "" {
			m["url"] = base + path.Base(file) + "#" + fragment
		}
		return nil
	}
	if err := prepare(a); err != nil {
		return "", err
	}
	if steps, ok := a["steps"].([]any); ok {
		for _, v := range steps {
			if m, ok := v.(map[string]any); ok {
				if err := prepare(m); err != nil {
					return "", err
				}
			}
		}
	}
	out, err := json.Marshal(a)
	return string(out), err
}
