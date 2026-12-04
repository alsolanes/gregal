// Package equip és l'equip d'agents que treballa com una empresa: abans de
// començar es pacta un contracte (criteris d'acceptació, un lot per rol amb
// la seva zona del codi, interfícies i dependències); cada cap de rol
// treballa en la seva branca i el seu worktree, pot delegar en subagents i
// no toca fora de la seva zona; un integrador fusiona les branques i passa
// les comprovacions; un altre rol revisa cada canvi sobre el diff; i l'equip
// continua mentre quedin criteris oberts i pressupost. Un dubte que només
// pot resoldre una persona és una crida: el lot afectat s'espera i la resta
// segueix (docs/pla-equip-autonomia-ownership.ca.md).
package equip

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// MaxLots és quants caps de rol pot tenir un objectiu.
const MaxLots = 4

// Contract és l'acord de l'equip abans de treballar.
type Contract struct {
	Criteria []string `json:"criteria"`
	Checks   []string `json:"checks,omitempty"`
	Lots     []Lot    `json:"lots"`
}

// Lot és la feina d'un cap de rol.
type Lot struct {
	Role       string   `json:"role"`
	Task       string   `json:"task"`
	Zone       []string `json:"zone"`
	DependsOn  []string `json:"depends_on,omitempty"`
	Interfaces string   `json:"interfaces,omitempty"`
	// Model i Prompt venen del rol configurat (team.roles).
	Model  string `json:"model,omitempty"`
	Prompt string `json:"prompt,omitempty"`
}

var jsonObjRe = regexp.MustCompile(`(?s)\{.*\}`)

// ParseContract llegeix el contracte que ha escrit el coordinador.
func ParseContract(raw string) (Contract, error) {
	var c Contract
	obj := strings.TrimSpace(raw)
	if !strings.HasPrefix(obj, "{") {
		obj = jsonObjRe.FindString(raw)
	}
	if obj == "" {
		return c, errors.New("el contracte no és JSON")
	}
	if err := json.Unmarshal([]byte(obj), &c); err != nil {
		return c, fmt.Errorf("contracte: %w", err)
	}
	return c, nil
}

// RoleSpec és un rol permanent configurat.
type RoleSpec struct {
	Name   string
	Zone   []string
	Model  string
	Prompt string
}

// Normalize neteja i valida el contracte. Amb rols configurats, un lot ha
// de ser d'un d'aquests rols i, si no porta zona, hereta la del rol.
func (c *Contract) Normalize(roles []RoleSpec) error {
	crit := trimNonEmpty(c.Criteria)
	if len(crit) == 0 {
		return errors.New("el contracte necessita criteris d'acceptació")
	}
	c.Criteria = crit
	c.Checks = trimNonEmpty(c.Checks)
	if len(c.Lots) == 0 {
		return errors.New("el contracte necessita almenys un lot")
	}
	if len(c.Lots) > MaxLots {
		return fmt.Errorf("massa lots (%d): com a molt %d", len(c.Lots), MaxLots)
	}
	byName := map[string]RoleSpec{}
	for _, r := range roles {
		byName[Slug(r.Name)] = r
	}
	seen := map[string]bool{}
	for i := range c.Lots {
		if err := normalizeLot(i, &c.Lots[i], seen, roles, byName); err != nil {
			return err
		}
	}
	if err := checkLotLinks(c.Lots, seen); err != nil {
		return err
	}
	if cyclic(c.Lots) {
		return errors.New("les dependències entre lots fan un cercle")
	}
	return nil
}

// trimNonEmpty retalla cada element i descarta els buits.
func trimNonEmpty(xs []string) []string {
	var out []string
	for _, k := range xs {
		if k = strings.TrimSpace(k); k != "" {
			out = append(out, k)
		}
	}
	return out
}

// normalizeLot neteja i valida el lot i-èsim: rol únic, feina, rol
// configurat (del qual hereta zona, model i prompt) i zona.
func normalizeLot(i int, l *Lot, seen map[string]bool, roles []RoleSpec, byName map[string]RoleSpec) error {
	l.Role = Slug(l.Role)
	if l.Role == "" {
		return fmt.Errorf("el lot %d no té rol", i+1)
	}
	if seen[l.Role] {
		return fmt.Errorf("el rol %s té dos lots", l.Role)
	}
	seen[l.Role] = true
	if strings.TrimSpace(l.Task) == "" {
		return fmt.Errorf("el lot de %s no té feina", l.Role)
	}
	if len(roles) > 0 {
		spec, ok := byName[l.Role]
		if !ok {
			return fmt.Errorf("el rol %s no és cap dels configurats", l.Role)
		}
		if len(cleanZone(l.Zone)) == 0 {
			l.Zone = spec.Zone
		}
		l.Model, l.Prompt = spec.Model, spec.Prompt
	}
	l.Zone = cleanZone(l.Zone)
	if len(l.Zone) == 0 {
		return fmt.Errorf("el lot de %s no té zona", l.Role)
	}
	return nil
}

// checkLotLinks comprova que les dependències apuntin a lots existents i
// que les zones de dos lots no es trepitgin.
func checkLotLinks(lots []Lot, seen map[string]bool) error {
	for i := range lots {
		for _, d := range lots[i].DependsOn {
			if !seen[Slug(d)] {
				return fmt.Errorf("%s depèn de %s, que no és cap lot", lots[i].Role, d)
			}
		}
		for j := i + 1; j < len(lots); j++ {
			if a, b, ok := zonesOverlap(lots[i].Zone, lots[j].Zone); ok {
				return fmt.Errorf("les zones de %s (%s) i %s (%s) es trepitgen", lots[i].Role, a, lots[j].Role, b)
			}
		}
	}
	return nil
}

// Lot torna el lot d'un rol.
func (c Contract) Lot(role string) (Lot, bool) {
	for _, l := range c.Lots {
		if l.Role == role {
			return l, true
		}
	}
	return Lot{}, false
}

// Owner és el rol a qui pertany un fitxer ("" = de ningú).
func (c Contract) Owner(file string) string {
	for _, l := range c.Lots {
		if InZone(file, l.Zone) {
			return l.Role
		}
	}
	return ""
}

func cleanZone(z []string) []string {
	var out []string
	for _, p := range z {
		p = strings.TrimSpace(strings.ReplaceAll(p, "\\", "/"))
		p = strings.TrimPrefix(p, "./")
		if p == "" || p == "." || strings.HasPrefix(p, "/") || strings.Contains(p, "..") {
			continue
		}
		out = append(out, p)
	}
	return out
}

// zonePrefix és la part fixa d'un patró (abans del primer comodí).
func zonePrefix(p string) string {
	if i := strings.IndexAny(p, "*?["); i >= 0 {
		return p[:i]
	}
	return p
}

// InZone diu si un fitxer (relatiu, amb «/») és dins de la zona.
//
//	"internal/web/"     tot el que hi ha a sota
//	"internal/web/**"   igual
//	"internal/web"      el fitxer o la carpeta
//	"docs/*.md"         patró d'un nivell (path.Match)
func InZone(file string, zone []string) bool {
	file = strings.TrimPrefix(strings.ReplaceAll(file, "\\", "/"), "./")
	for _, p := range zone {
		switch {
		case strings.HasSuffix(p, "/"):
			if strings.HasPrefix(file, p) {
				return true
			}
		case strings.Contains(p, "**"):
			if strings.HasPrefix(file, zonePrefix(p)) {
				return true
			}
		default:
			if file == p || strings.HasPrefix(file, p+"/") {
				return true
			}
			if ok, _ := path.Match(p, file); ok {
				return true
			}
		}
	}
	return false
}

// zonesOverlap busca dos patrons que poden cobrir el mateix fitxer.
func zonesOverlap(a, b []string) (string, string, bool) {
	for _, x := range a {
		for _, y := range b {
			if patternsOverlap(x, y) {
				return x, y, true
			}
		}
	}
	return "", "", false
}

// patternsOverlap diu si dos patrons de zona poden cobrir el mateix fitxer.
func patternsOverlap(x, y string) bool {
	px, py := strings.TrimSuffix(zonePrefix(x), "/"), strings.TrimSuffix(zonePrefix(y), "/")
	exactX, exactY := !strings.ContainsAny(x, "*?["), !strings.ContainsAny(y, "*?[")
	nested := strings.HasPrefix(px, py+"/") || strings.HasPrefix(py, px+"/")
	switch {
	case px == "" || py == "":
		return true
	case exactX && exactY:
		return px == py || nested
	default:
		// Amb comodins només es pot dir que es trepitgen si un prefix
		// conté l'altre i cap dels dos és un patró d'un sol nivell
		// diferent («docs/*.md» i «docs/*.txt» no es toquen).
		if px == py && x != y && strings.Contains(x+y, "**") {
			return true
		}
		if px != py && nested {
			return true
		}
		return x == y
	}
}

func cyclic(lots []Lot) bool {
	deps := map[string][]string{}
	for _, l := range lots {
		for _, d := range l.DependsOn {
			deps[l.Role] = append(deps[l.Role], Slug(d))
		}
	}
	state := map[string]int{} // 0 nou, 1 en curs, 2 fet
	var visit func(string) bool
	visit = func(r string) bool {
		switch state[r] {
		case 1:
			return true
		case 2:
			return false
		}
		state[r] = 1
		for _, d := range deps[r] {
			if visit(d) {
				return true
			}
		}
		state[r] = 2
		return false
	}
	for _, l := range lots {
		if visit(l.Role) {
			return true
		}
	}
	return false
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slug fa un nom curt apte per a branques: minúscules, xifres i guions.
func Slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	repl := strings.NewReplacer("à", "a", "á", "a", "è", "e", "é", "e", "í", "i", "ï", "i", "ò", "o", "ó", "o", "ú", "u", "ü", "u", "ç", "c", "ñ", "n", "l·l", "ll")
	s = slugRe.ReplaceAllString(repl.Replace(s), "-")
	s = strings.Trim(s, "-")
	if len(s) > 32 {
		s = strings.Trim(s[:32], "-")
	}
	return s
}

// Summary és el contracte en text per als prompts.
func (c Contract) Summary() string {
	var b strings.Builder
	b.WriteString("ACCEPTANCE CRITERIA:\n")
	for i, k := range c.Criteria {
		fmt.Fprintf(&b, "%d. %s\n", i+1, k)
	}
	if len(c.Checks) > 0 {
		b.WriteString("CHECKS THE INTEGRATOR RUNS: " + strings.Join(c.Checks, " ; ") + "\n")
	}
	b.WriteString("LOTS (one per role; each role edits only its zone):\n")
	for _, l := range c.Lots {
		fmt.Fprintf(&b, "- %s: %s\n  zone: %s\n", l.Role, l.Task, strings.Join(l.Zone, ", "))
		if len(l.DependsOn) > 0 {
			fmt.Fprintf(&b, "  depends on: %s\n", strings.Join(l.DependsOn, ", "))
		}
		if l.Interfaces != "" {
			fmt.Fprintf(&b, "  interfaces: %s\n", l.Interfaces)
		}
	}
	return b.String()
}
