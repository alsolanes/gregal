package ownership

import (
	"bufio"
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Module és una fila del mapa de teoria: un directori de primer nivell.
type Module struct {
	Name string `json:"name"`
	// ADRs: les decisions registrades que el toquen (noms de fitxer).
	ADRs []string `json:"adrs"`
	// Línies segons git blame: de la persona, de l'agent (commits amb
	// tràiler Co-Authored-By de Claude o Gregal), d'altres autors i sense
	// commit. Sampled diu quants fitxers s'han mirat de Files.
	Files       int     `json:"files"`
	Sampled     int     `json:"sampled"`
	Lines       int     `json:"lines"`
	User        int     `json:"user_lines"`
	Agent       int     `json:"agent_lines"`
	Others      int     `json:"other_lines"`
	Uncommitted int     `json:"uncommitted_lines"`
	UserShare   float64 `json:"user_share"`
	AgentShare  float64 `json:"agent_share"`
	// Preguntes de defensa: quantes n'hi ha, quantes toquen i l'últim
	// encert de la persona.
	Questions    int        `json:"questions"`
	DueQuestions int        `json:"due_questions"`
	LastDefended *time.Time `json:"last_defended,omitempty"`
}

// TheoryMap és el mapa sencer.
type TheoryMap struct {
	Root    string   `json:"root"`
	Git     bool     `json:"git"`
	User    string   `json:"user,omitempty"`
	Modules []Module `json:"modules"`
	// Note explica per què falten dades (sense git, retallat per temps).
	Note string `json:"note,omitempty"`
}

// Límits perquè el mapa d'un repo gran no trigui minuts.
const (
	maxFilesPerModule = 25
	maxModules        = 60
	mapBudget         = 45 * time.Second
	logCommits        = 20000
)

var agentTrailerRe = regexp.MustCompile(`(?im)^\s*co-authored-by:.*(claude|gregal|noreply@anthropic\.com)|generated (with|by) .*(claude|gregal)`)

var binaryExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".ico": true, ".pdf": true,
	".zip": true, ".gz": true, ".jar": true, ".apk": true, ".exe": true, ".dll": true, ".so": true,
	".woff": true, ".woff2": true, ".ttf": true, ".otf": true, ".mp3": true, ".mp4": true, ".wasm": true,
	".docx": true, ".xlsx": true, ".pptx": true, ".bin": true,
}

// Map construeix el mapa de teoria del projecte. Sense git (o fora d'un
// repo) torna igualment els mòduls amb les decisions i les preguntes.
func Map(root string) (TheoryMap, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mapBudget)
	defer cancel()
	return mapCtx(ctx, root, time.Now())
}

func mapCtx(ctx context.Context, root string, now time.Time) (TheoryMap, error) {
	tm := TheoryMap{Root: root}
	mods := map[string]*Module{}
	get := func(name string) *Module {
		if m, ok := mods[name]; ok {
			return m
		}
		m := &Module{Name: name, ADRs: []string{}}
		mods[name] = m
		return m
	}

	files, gitOK := gitFiles(ctx, root)
	tm.Git = gitOK
	byMod := filesByModule(files)
	addADRs(root, get)
	addQuestions(root, now, get)

	if !gitOK {
		tm.Note = "sense git: només decisions i preguntes"
	} else {
		addAuthorship(ctx, root, byMod, get, &tm)
	}

	for _, m := range mods {
		tm.Modules = append(tm.Modules, *m)
	}
	sort.Slice(tm.Modules, func(i, j int) bool { return tm.Modules[i].Name < tm.Modules[j].Name })
	return tm, nil
}

// filesByModule agrupa els fitxers per mòdul, sense els de .gregal/.
func filesByModule(files []string) map[string][]string {
	byMod := map[string][]string{}
	for _, f := range files {
		if strings.HasPrefix(f, ".gregal/") {
			continue
		}
		mod := ModuleOf(f)
		byMod[mod] = append(byMod[mod], f)
	}
	return byMod
}

// addADRs apunta cada decisió als mòduls dels fitxers que toca.
func addADRs(root string, get func(string) *Module) {
	adrs, _ := ListADRs(root)
	for _, a := range adrs {
		seen := map[string]bool{}
		for _, f := range a.Files {
			mod := ModuleOf(f)
			if mod == "" || seen[mod] {
				continue
			}
			seen[mod] = true
			m := get(mod)
			m.ADRs = append(m.ADRs, filepath.Base(a.Path))
		}
	}
}

// addQuestions compta les preguntes de cada mòdul, les que toquen i
// l'última defensa encertada.
func addQuestions(root string, now time.Time, get func(string) *Module) {
	qs, _ := LoadQuestions(root)
	for _, q := range qs {
		if q.Module == "" {
			continue
		}
		m := get(q.Module)
		m.Questions++
		if !q.Due.After(now) {
			m.DueQuestions++
		}
		if !q.LastRight.IsZero() && (m.LastDefended == nil || q.LastRight.After(*m.LastDefended)) {
			t := q.LastRight
			m.LastDefended = &t
		}
	}
}

// addAuthorship reparteix les línies de cada mòdul entre la persona,
// l'agent i la resta amb git blame sobre una mostra de fitxers.
func addAuthorship(ctx context.Context, root string, byMod map[string][]string, get func(string) *Module, tm *TheoryMap) {
	userEmail := strings.ToLower(gitConfig(root, "user.email"))
	tm.User = gitConfig(root, "user.name")
	agentCommits, authors := commitKinds(ctx, root)
	names := make([]string, 0, len(byMod))
	for n := range byMod {
		names = append(names, n)
	}
	sort.Strings(names)
	if len(names) > maxModules {
		names = names[:maxModules]
		tm.Note = "massa mòduls: només els primers"
	}
	for _, n := range names {
		m := get(n)
		fs := byMod[n]
		m.Files = len(fs)
		for _, f := range sample(fs, maxFilesPerModule) {
			if ctx.Err() != nil {
				tm.Note = "temps esgotat: mapa parcial"
				break
			}
			if binaryExt[strings.ToLower(filepath.Ext(f))] {
				continue
			}
			m.Sampled++
			blameInto(ctx, root, f, userEmail, agentCommits, authors, m)
		}
		if m.Lines > 0 {
			m.UserShare = round2(float64(m.User) / float64(m.Lines))
			m.AgentShare = round2(float64(m.Agent) / float64(m.Lines))
		}
	}
}

func round2(f float64) float64 { return float64(int(f*100+0.5)) / 100 }

// sample tria n fitxers repartits per tota la llista (ordenada).
func sample(fs []string, n int) []string {
	if len(fs) <= n {
		return fs
	}
	out := make([]string, 0, n)
	step := float64(len(fs)) / float64(n)
	for i := 0; i < n; i++ {
		out = append(out, fs[int(float64(i)*step)])
	}
	return out
}

func gitOutput(ctx context.Context, root string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	return cmd.Output()
}

// gitFiles són els fitxers seguits per git (ok fals si no hi ha git o
// root no és un repo).
func gitFiles(ctx context.Context, root string) ([]string, bool) {
	if _, err := exec.LookPath("git"); err != nil {
		return nil, false
	}
	out, err := gitOutput(ctx, root, "ls-files", "-z")
	if err != nil {
		return nil, false
	}
	var fs []string
	for _, f := range bytes.Split(out, []byte{0}) {
		if len(f) > 0 {
			fs = append(fs, filepath.ToSlash(string(f)))
		}
	}
	sort.Strings(fs)
	return fs, true
}

// commitKinds classifica els commits: quins són de l'agent (tràiler) i el
// correu de l'autor de cadascun.
func commitKinds(ctx context.Context, root string) (map[string]bool, map[string]string) {
	agent, authors := map[string]bool{}, map[string]string{}
	out, err := gitOutput(ctx, root, "log", "-n", strconv.Itoa(logCommits), "--format=%H%x1f%ae%x1f%B%x1e")
	if err != nil {
		return agent, authors
	}
	for _, rec := range strings.Split(string(out), "\x1e") {
		parts := strings.SplitN(strings.TrimLeft(rec, "\r\n"), "\x1f", 3)
		if len(parts) < 3 {
			continue
		}
		sha := strings.TrimSpace(parts[0])
		authors[sha] = strings.ToLower(strings.TrimSpace(parts[1]))
		if agentTrailerRe.MatchString(parts[2]) {
			agent[sha] = true
		}
	}
	return agent, authors
}

const zeroSHA = "0000000000000000000000000000000000000000"

// blameInto suma les línies d'un fitxer al mòdul segons qui les va tocar
// per últim cop.
func blameInto(ctx context.Context, root, file, userEmail string, agentCommits map[string]bool, authors map[string]string, m *Module) {
	out, err := gitOutput(ctx, root, "blame", "--line-porcelain", "-w", "--", file)
	if err != nil {
		return
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	sha, mail := "", ""
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "\t"):
			m.Lines++
			switch {
			case sha == zeroSHA:
				m.Uncommitted++
			case agentCommits[sha]:
				m.Agent++
			case userEmail != "" && (mail == userEmail || authors[sha] == userEmail):
				m.User++
			default:
				m.Others++
			}
		case strings.HasPrefix(line, "author-mail "):
			mail = strings.ToLower(strings.Trim(strings.TrimPrefix(line, "author-mail "), "<> "))
		case len(line) >= 41 && isHex(line[:40]) && line[40] == ' ':
			sha, mail = line[:40], ""
		}
	}
}

func isHex(s string) bool {
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
