// Package skillimport porta a Gregal les skills de Hermes Agent (`gregal
// skills import`). Hermes desa cada skill en una carpeta amb SKILL.md, el
// mateix format que Gregal ja llegeix (internal/skills), i en crea de noves
// sol quan aprèn una manera de fer (created_by: agent a .usage.json). Per
// defecte s'importen aquestes i les que la persona hi ha instal·lat; les que
// venen amb Hermes (.bundled_manifest) només amb --all, perquè moltes són
// d'eines que Gregal no té. Res no s'escriu fins que la persona diu que sí, i
// una skill que ja hi és a Gregal no es toca mai.
package skillimport

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gregal/internal/skills"
)

// Found és una skill trobada a Hermes.
type Found struct {
	Name, Description string
	Dir               string // la carpeta a Hermes
	ByAgent           bool   // l'ha creada l'agent de Hermes, no venia amb ell
	Bundled           bool   // ve amb Hermes
	State             string // active, stale o archived, segons .usage.json
	Uses              int
}

// Skipped és una skill que no s'importa, i per què.
type Skipped struct {
	Found
	Reason string
}

// Plan és el que faria una importació.
type Plan struct {
	Add  []Found
	Skip []Skipped
}

// Homes són les carpetes de Hermes que hi ha en aquest ordinador:
// $HERMES_HOME, %LOCALAPPDATA%\hermes (Windows) i ~/.hermes.
func Homes(home string) []string {
	var cands []string
	if h := strings.TrimSpace(os.Getenv("HERMES_HOME")); h != "" {
		cands = append(cands, h)
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		cands = append(cands, filepath.Join(la, "hermes"))
	}
	if home != "" {
		cands = append(cands, filepath.Join(home, ".hermes"))
	}
	var out []string
	seen := map[string]bool{}
	for _, c := range cands {
		if fi, err := os.Stat(filepath.Join(c, "skills")); err == nil && fi.IsDir() && !seen[filepath.Clean(c)] {
			seen[filepath.Clean(c)] = true
			out = append(out, c)
		}
	}
	return out
}

func profileMetadata(path string) ([]byte, error) {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > 4<<20 {
		return nil, os.ErrInvalid
	}
	return os.ReadFile(path)
}

// Discover llegeix les skills de la carpeta de Hermes hermesHome.
func Discover(hermesHome string) ([]Found, error) {
	dir := filepath.Join(hermesHome, "skills")
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("no hi ha skills de Hermes a %s", dir)
	}
	bundled := map[string]bool{}
	if raw, err := profileMetadata(filepath.Join(dir, ".bundled_manifest")); err == nil {
		for _, l := range strings.Split(string(raw), "\n") {
			if name, _, ok := strings.Cut(strings.TrimSpace(l), ":"); ok {
				bundled[skills.Normalitza(name)] = true
			}
		}
	}
	var usage map[string]struct {
		CreatedBy *string `json:"created_by"`
		State     string  `json:"state"`
		UseCount  int     `json:"use_count"`
	}
	if raw, err := profileMetadata(filepath.Join(dir, ".usage.json")); err == nil {
		_ = json.Unmarshal(raw, &usage)
	}
	var out []Found
	for _, s := range skillsAnyDepth(dir) {
		u := usage[s.Nom]
		out = append(out, Found{Name: s.Nom, Description: s.Descripcio, Dir: s.Dir,
			ByAgent: u.CreatedBy != nil && *u.CreatedBy == "agent", Bundled: bundled[s.Nom], State: u.State, Uses: u.UseCount})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// skillsAnyDepth són les skills en carpeta de dir a qualsevol fondària
// (Hermes en té a <categoria>/<subcategoria>/<nom>), sense les carpetes
// amagades (còpies del curator, arxivades).
func skillsAnyDepth(dir string) []skills.Skill {
	var out []skills.Skill
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	_ = fs.WalkDir(root.FS(), ".", func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && p != "." && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if d.IsDir() || d.Name() != "SKILL.md" || !d.Type().IsRegular() {
			return nil
		}
		if s, ok := skills.FolderHeader(root, filepath.FromSlash(p)); ok {
			out = append(out, s)
		}
		return filepath.SkipDir
	})
	return out
}

// MakePlan tria què s'importa a dest (la carpeta de skills de la persona):
// les que ha creat l'agent de Hermes i les instal·lades per la persona; amb
// all, també les que venen amb Hermes. Les arxivades i les que ja hi són a
// Gregal (amb el mateix nom) es deixen.
func MakePlan(found []Found, dest string, all bool) Plan {
	have := map[string]bool{}
	for _, s := range skills.DeDir(dest) {
		have[s.Nom] = true
	}
	var p Plan
	for _, f := range found {
		switch {
		case have[f.Name]:
			p.Skip = append(p.Skip, Skipped{f, "already in Gregal"})
		case f.State == "archived":
			p.Skip = append(p.Skip, Skipped{f, "archived in Hermes"})
		case f.Bundled && !f.ByAgent && !all:
			p.Skip = append(p.Skip, Skipped{f, "comes with Hermes (use --all)"})
		default:
			p.Add = append(p.Add, f)
		}
	}
	return p
}

// Report és el resum del pla per a la persona.
func Report(hermesHome string, p Plan) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Hermes skills in %s\n", filepath.Join(hermesHome, "skills"))
	if len(p.Add) > 0 {
		b.WriteString("\nWould import:\n")
		for _, f := range p.Add {
			tag := ""
			if f.ByAgent {
				tag = " (learned by Hermes)"
			}
			fmt.Fprintf(&b, "  + %s%s: %s\n", f.Name, tag, f.Description)
		}
	}
	reasons := map[string]int{}
	for _, s := range p.Skip {
		if s.Reason == "already in Gregal" || s.Reason == "archived in Hermes" {
			fmt.Fprintf(&b, "  = %s: %s\n", s.Name, s.Reason)
			continue
		}
		reasons[s.Reason]++
	}
	for r, n := range reasons {
		fmt.Fprintf(&b, "  (%d skipped: %s)\n", n, r)
	}
	return b.String()
}

// Apply copia les skills del pla a dest, cadascuna a dest/<nom>/, amb els
// seus fitxers (sense res d'amagat ni entorns com .venv o node_modules, i
// fins a 1 MB per fitxer i 5 MB per skill). Només les d'only, si n'hi ha.
// Torna els noms importats.
func Apply(p Plan, dest string, only []string) ([]string, error) {
	want := map[string]bool{}
	for _, o := range only {
		if o = skills.Normalitza(o); o != "" {
			want[o] = true
		}
	}
	var done []string
	for _, f := range p.Add {
		if len(want) > 0 && !want[f.Name] {
			continue
		}
		if err := copySkill(f.Dir, filepath.Join(dest, f.Name)); err != nil {
			return done, fmt.Errorf("%s: %w", f.Name, err)
		}
		done = append(done, f.Name)
	}
	return done, nil
}

// copySkill copia una carpeta de skill a una carpeta temporal i la
// canvia de nom al final: una còpia a mitges no queda mai com a skill.
func copySkill(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("%s already exists", dst)
	}
	tmp := dst + ".importing"
	_ = os.RemoveAll(tmp)
	total := int64(0)
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != src && notCopied(d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(tmp, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		fi, err := d.Info()
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > 1<<20 {
			return nil
		}
		if total += fi.Size(); total > 5<<20 {
			return fmt.Errorf("more than 5 MB of files")
		}
		return copyFile(p, target)
	})
	if err == nil {
		err = os.Rename(tmp, dst)
	}
	if err != nil {
		_ = os.RemoveAll(tmp)
	}
	return err
}

// notCopied: el que no és de la skill (amagats, entorns, memòria cau).
func notCopied(name string) bool {
	return strings.HasPrefix(name, ".") || name == "node_modules" || name == "venv" || name == "__pycache__"
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
