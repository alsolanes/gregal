package web

import (
	"encoding/json"
	"fmt"
	"gregal/internal/skillimport"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type skillSource struct {
	Label string
	ID    string
	Name  string
	home  string
}

// Only the server operator can assign a local profile to a named account.
// Never infer ownership from a display name or a directory name.
func serverProfile(label, base string) (skillSource, bool) {
	if !filepath.IsAbs(base) || strings.TrimSpace(label) == "" {
		return skillSource{}, false
	}
	for _, p := range []string{base, filepath.Join(base, "skills")} {
		fi, err := os.Lstat(p)
		if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return skillSource{}, false
		}
	}
	name := ""
	if _, tail, ok := strings.Cut(label, " · "); ok && tail != "default" {
		name = tail
	}
	return skillSource{Label: label, ID: respHash(label, filepath.Clean(base)), Name: name, home: base}, true
}

func (s *Server) skillSources(r *http.Request) []skillSource {
	var out []skillSource
	if s.user != nil && !s.user.Tothom {
		var accounts map[string]map[string]string
		if s.user.Name == "" || json.Unmarshal([]byte(os.Getenv("GREGAL_AGENT_PROFILES")), &accounts) != nil {
			return nil
		}
		for name, base := range accounts[s.user.Name] {
			if src, ok := serverProfile(name, base); ok {
				if src.Name == "" {
					src.Name = name
				}
				out = append(out, src)
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
		return out
	}
	if !s.localProfileAccess(r) {
		return nil
	}
	return localSkillSources()
}

func (s *Server) localProfileAccess(r *http.Request) bool {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	if !net.ParseIP(ip).IsLoopback() || (host != "localhost" && !net.ParseIP(host).IsLoopback()) ||
		r.Header.Get("Forwarded") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("X-Real-IP") != "" ||
		(s.user != nil && (!s.user.Tothom || !s.user.Admin)) || (s.users != nil && s.users.Actiu() && s.user == nil) {
		return false
	}
	return true
}

func localSkillSources() []skillSource {
	var out []skillSource
	home, err := os.UserHomeDir()
	if err != nil {
		return out
	}
	seen := map[string]bool{}
	add := func(label, base string) {
		if base == "" {
			return
		}
		dir := filepath.Join(base, "skills")
		src, ok := serverProfile(label, base)
		if !ok || seen[dir] {
			return
		}
		seen[dir] = true
		out = append(out, src)
	}
	roots := []string{os.Getenv("HERMES_HOME"), filepath.Join(home, ".hermes")}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		roots = append(roots, filepath.Join(la, "hermes"))
	}
	visited := map[string]bool{}
	for i, base := range roots {
		if base == "" || visited[base] {
			continue
		}
		visited[base] = true
		label := fmt.Sprintf("Hermes %d · ", i+1)
		add(label+"default", base)
		profiles := filepath.Join(base, "profiles")
		entries, _ := os.ReadDir(profiles)
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				add(label+e.Name(), filepath.Join(profiles, e.Name()))
			}
		}
	}
	add("Claude Code", filepath.Join(home, ".claude"))
	add("Codex", os.Getenv("CODEX_HOME"))
	add("Codex · default", filepath.Join(home, ".codex"))
	add("Agent Skills", filepath.Join(home, ".agents"))
	return out
}

type skillCard struct {
	Name, Description, Body, Category string
	Learned, Bundled                  bool
}

func (src skillSource) cards() []skillCard {
	found, _ := skillimport.Discover(src.home)
	var out []skillCard
	total := 0
	for _, f := range found {
		if f.State == "archived" {
			continue
		}
		raw, err := smallProfileFile(filepath.Join(f.Dir, "SKILL.md"), 256<<10)
		if err != nil || len(raw) > 256<<10 {
			continue
		}
		total += len(raw)
		if total > 8<<20 {
			break
		}
		category, _ := filepath.Rel(filepath.Join(src.home, "skills"), filepath.Dir(f.Dir))
		if category == "." {
			category = ""
		}
		out = append(out, skillCard{f.Name, f.Description, string(raw), category, f.ByAgent, f.Bundled})
	}
	return out
}

func smallProfileFile(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, os.ErrInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, limit))
}

func (src skillSource) persona() string {
	data, _ := smallProfileFile(filepath.Join(src.home, "SOUL.md"), 16<<10)
	if strings.ContainsRune(string(data), 0) {
		return ""
	}
	return strings.TrimSpace(string(data))
}

type profileOffer struct {
	skillSource
	Revision string
	Count    int
}

// The home screen needs file metadata only. Never expose bodies or paths here.
func (src skillSource) offer() profileOffer {
	var parts []string
	root := filepath.Join(src.home, "skills")
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if d.Name() != "SKILL.md" || !d.Type().IsRegular() {
			return nil
		}
		if fi, e := d.Info(); e == nil && fi.Size() > 0 && fi.Size() <= 256<<10 {
			parts = append(parts, fmt.Sprintf("%s:%d:%d", p, fi.Size(), fi.ModTime().UnixNano()))
		}
		return nil
	})
	return profileOffer{src, respHash(parts...), len(parts)}
}

func (s *Server) offerPath(src skillSource) string {
	return filepath.Join(s.windStateDir(), "agent-offers", src.ID)
}
func (s *Server) profileOffers(sources []skillSource) []profileOffer {
	var offers []profileOffer
	for _, src := range sources {
		o := src.offer()
		if o.Count == 0 {
			continue
		}
		old, _ := os.ReadFile(s.offerPath(src))
		if string(old) != o.Revision {
			offers = append(offers, o)
		}
	}
	return offers
}
func (s *Server) dismissProfile(src skillSource, revision string) error {
	if revision == "" || src.offer().Revision != revision {
		return os.ErrInvalid
	}
	path := s.offerPath(src)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(revision), 0600)
}
