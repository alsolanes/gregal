package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type skillSource struct {
	Label  string
	ID     string
	Name   string
	Hermes bool
	home   string
}

// Only the server operator can assign a local profile to a named account.
// Never infer ownership from a display name or a directory name.
func serverProfile(label, base string) (skillSource, bool) {
	if !filepath.IsAbs(base) || strings.TrimSpace(label) == "" {
		return skillSource{}, false
	}
	if !profileDir(base) {
		return skillSource{}, false
	}
	dir := filepath.Join(base, "skills")
	if !profileDir(dir) {
		if _, err := os.Lstat(dir); !os.IsNotExist(err) || !hasSoul(base) {
			return skillSource{}, false
		}
	}
	name := ""
	if _, tail, ok := strings.Cut(label, " · "); ok && tail != "default" {
		name = tail
	}
	return skillSource{Label: label, ID: respHash(label, filepath.Clean(base)), Name: name, home: base}, true
}

func profileDir(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.IsDir() && fi.Mode()&os.ModeSymlink == 0
}

func hasSoul(base string) bool {
	fi, err := os.Lstat(filepath.Join(base, "SOUL.md"))
	return err == nil && fi.Mode().IsRegular() && fi.Size() > 0 && fi.Size() <= 16<<10
}

func (s *Server) skillSources(r *http.Request) []skillSource {
	if s.user != nil && !s.user.Tothom {
		return accountSources(s.user)
	}
	if s.localProfileAccess(r) {
		return localSkillSources()
	}
	// Paired Android and web clients of a single-user server can discover
	// Hermes without exposing the server's other applications remotely.
	if s.user != nil && s.user.Tothom && s.user.Admin && s.Token != "" && !s.users.Actiu() {
		return discoverHermes(nil, nil)
	}
	return nil
}

// An explicit grant covers just that profile. Automatic discovery never
// infers ownership from the name of a user, an agent or a directory.
func accountSources(u *User) []skillSource {
	if u.Name == "" {
		return nil
	}
	var accounts map[string]map[string]string
	var out []skillSource
	if json.Unmarshal([]byte(os.Getenv("GREGAL_AGENT_PROFILES")), &accounts) == nil {
		for name, base := range accounts[u.Name] {
			if src, ok := serverProfile(name, base); ok {
				if src.Name == "" {
					src.Name = name
				}
				src.Hermes = strings.HasPrefix(strings.ToLower(name), "hermes")
				out = append(out, src)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return discoverHermes(out, u)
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

func hermesLocations(u *User) []string {
	paths := []string{strings.TrimSpace(os.Getenv("HERMES_HOME"))}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".hermes"))
	}
	for _, key := range []string{"LOCALAPPDATA", "APPDATA"} {
		if root := os.Getenv(key); root != "" {
			paths = append(paths, filepath.Join(root, "hermes"))
		}
	}
	if u != nil {
		for _, root := range append([]string{u.Home}, u.Roots...) {
			if !filepath.IsAbs(root) {
				continue
			}
			paths = append(paths, filepath.Join(root, ".hermes"), filepath.Join(root, "hermes"))
			if strings.EqualFold(filepath.Base(root), ".hermes") || strings.EqualFold(filepath.Base(root), "hermes") || strings.EqualFold(filepath.Base(filepath.Dir(root)), "profiles") {
				paths = append(paths, root)
			}
		}
	}
	return paths
}

func discoverHermes(out []skillSource, u *User) []skillSource {
	seen := map[string]bool{}
	for _, src := range out {
		seen[realPath(src.home)] = true
	}
	add := func(base, name string) {
		if !u.Allowed(base) || seen[realPath(base)] {
			return
		}
		label := "Hermes · " + name
		if name == "default" {
			label = "Hermes"
		}
		src, ok := serverProfile(label, base)
		if !ok {
			return
		}
		seen[realPath(base)] = true
		src.Hermes = true
		for _, previous := range out {
			if previous.Label == src.Label {
				src.Label = fmt.Sprintf("%s (%d)", label, len(out)+1)
				break
			}
		}
		if src.Name == "" {
			src.Name = "Hermes"
		}
		out = append(out, src)
	}
	visited := map[string]bool{}
	for _, base := range hermesLocations(u) {
		if !filepath.IsAbs(base) || !u.Allowed(base) || !profileDir(base) {
			continue
		}
		key := realPath(base)
		if visited[key] {
			continue
		}
		visited[key] = true
		if strings.EqualFold(filepath.Base(filepath.Dir(base)), "profiles") {
			add(base, filepath.Base(base))
		} else {
			add(base, "default")
		}
		visitHermesProfiles(u, base, add)
	}
	return out
}

func localSkillSources() []skillSource {
	out := discoverHermes(nil, nil)
	home, err := os.UserHomeDir()
	if err != nil {
		return out
	}
	seen := map[string]bool{}
	for _, src := range out {
		seen[realPath(src.home)] = true
	}
	add := func(label, base string) {
		src, ok := serverProfile(label, base)
		if ok && !seen[realPath(base)] {
			seen[realPath(base)] = true
			out = append(out, src)
		}
	}
	add("Claude Code", filepath.Join(home, ".claude"))
	add("Codex", os.Getenv("CODEX_HOME"))
	add("Codex · default", filepath.Join(home, ".codex"))
	add("Agent Skills", filepath.Join(home, ".agents"))
	return out
}

type skillCard struct {
	Name, Description, Category string
	Body                        string `json:"Body,omitempty"`
	Learned, Bundled            bool
	Ref                         string `json:"Ref,omitempty"`
	Size                        int64  `json:"Size,omitempty"`
	Digest                      string `json:"Digest,omitempty"`
}

// Older clients consume complete cards and retain their original size limit.
func (src skillSource) cards() []skillCard {
	root, err := os.OpenRoot(filepath.Join(src.home, "skills"))
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	var out []skillCard
	var size int64
	for _, e := range src.catalog() {
		if size+e.Size > maxProfileBatch {
			break
		}
		raw, err := e.read(root)
		if err != nil {
			continue
		}
		size += e.Size
		card := e.skillCard
		card.Body = raw
		card.Ref, card.Size = "", 0
		out = append(out, card)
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
	Wind     string `json:"Wind,omitempty"`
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
	count := len(parts)
	if hasSoul(src.home) {
		if fi, err := os.Lstat(filepath.Join(src.home, "SOUL.md")); err == nil {
			parts = append(parts, fmt.Sprintf("soul:%d:%d", fi.Size(), fi.ModTime().UnixNano()))
		}
	}
	return profileOffer{skillSource: src, Revision: respHash(parts...), Count: count}
}

func (s *Server) offerPath(src skillSource) string {
	return filepath.Join(s.windStateDir(), "agent-offers", src.ID)
}

// Only an explicit creation links a profile to a wind. Names and slugs alone
// are insufficient: a different account may have an identically named wind.
type profileReceipt struct {
	Revision string
	Wind     string
	Created  string
}

func (s *Server) profileReceipt(src skillSource) profileReceipt {
	var receipt profileReceipt
	raw, err := os.ReadFile(s.offerPath(src))
	if err != nil {
		return receipt
	}
	if json.Unmarshal(raw, &receipt) != nil {
		// Old receipts contained just the revision, including numeric hashes.
		return profileReceipt{Revision: string(raw)}
	}
	if receipt.Wind != "" {
		if wind, ok := s.winds.ByID(receipt.Wind); !ok || wind.Created == "" || wind.Created != receipt.Created {
			receipt.Wind, receipt.Created = "", ""
		}
	}
	return receipt
}

func (s *Server) profileOffers(sources []skillSource) []profileOffer {
	var offers []profileOffer
	for _, src := range sources {
		o := src.offer()
		previous := s.profileReceipt(src)
		o.Wind = previous.Wind
		if o.Revision == previous.Revision || (o.Count == 0 && (o.Wind != "" || !hasSoul(src.home))) {
			continue
		}
		offers = append(offers, o)
	}
	return offers
}
func (s *Server) dismissProfile(src skillSource, revision string) error {
	windLibraryMu.Lock()
	defer windLibraryMu.Unlock()
	if revision == "" || src.offer().Revision != revision {
		return os.ErrInvalid
	}
	return s.recordProfile(src, revision, "")
}

// Caller holds windLibraryMu. Dismissing an update never removes the link.
func (s *Server) recordProfile(src skillSource, revision, wind string) error {
	saved := s.profileReceipt(src)
	if wind != "" {
		w, ok := s.winds.ByID(wind)
		if !ok {
			return os.ErrInvalid
		}
		saved.Wind, saved.Created = w.ID, w.Created
	}
	saved.Revision = revision
	data, err := json.Marshal(saved)
	if err != nil {
		return err
	}
	path := s.offerPath(src)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return writeFileAtomic(path, data)
}

func visitHermesProfiles(u *User, base string, add func(string, string)) {
	profiles := filepath.Join(base, "profiles")
	if !profileDir(profiles) || !u.Allowed(profiles) {
		return
	}
	entries, _ := os.ReadDir(profiles)
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			add(filepath.Join(profiles, e.Name()), e.Name())
		}
	}
}
