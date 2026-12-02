// Package drassana és el mode de llarg recorregut sobre GitHub: un
// conductor determinista que agafa un pla (escrit abans per un model bo) i
// el recorre peça a peça —issue, branca, implementació, comprovacions,
// revisió, PR, CI, merge i, quan el pla ho diu, la PR de la release—.
//
// El model (pot ser un de local i petit) només fa dues coses: implementar
// una peça petita i arreglar una fallada concreta. Tota la resta és codi:
// la màquina d'estats, les regles de merge, els límits i el log. L'estat es
// desa a disc a cada transició, de manera que un reinici reprèn la feina
// on era. Vegeu docs/drassana.md.
package drassana

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Piece és una peça del pla: una tasca prou petita per fer-la en un pas.
type Piece struct {
	Key        string   `json:"key"`
	Title      string   `json:"title"`
	Type       string   `json:"type,omitempty"` // feature|bug|task (per defecte task)
	Why        string   `json:"why"`
	Size       string   `json:"size,omitempty"` // S|M
	DependsOn  []string `json:"depends_on,omitempty"`
	Hints      []string `json:"hints,omitempty"`
	Criteria   []string `json:"criteria"`
	Check      string   `json:"check,omitempty"`
	OutOfScope string   `json:"out_of_scope,omitempty"`
	Release    *Release `json:"release,omitempty"`
}

// Release és la marca «release: vX.Y.Z "Títol"» d'una peça: quan la peça
// es fusiona, es fa la PR de la release.
type Release struct {
	Version string `json:"version"`
	Title   string `json:"title"`
}

// Plan és el pla sencer. Base és la branca on van les PRs: per defecte
// «drassana», una branca d'integració que es crea des de From (main) i que
// la persona fusiona a main quan ho ha validat tot.
type Plan struct {
	Title  string  `json:"title"`
	Base   string  `json:"base"`
	From   string  `json:"from"`
	Pieces []Piece `json:"pieces"`
}

var (
	reTitol   = regexp.MustCompile(`^#\s+(?:Pla|Plan)\s*:\s*(.+)$`)
	rePeca    = regexp.MustCompile(`^##\s+([A-Za-z][A-Za-z0-9_-]{0,23})\s*(?:—|–|-|:)\s*(.+)$`)
	reClau    = regexp.MustCompile(`^([a-z_]+)\s*:\s*(.*)$`)
	reVersio  = regexp.MustCompile(`^v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)$`)
	reBranca  = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,80}$`)
	clausPeca = map[string]bool{
		"why": true, "type": true, "size": true, "depends_on": true, "hints": true,
		"criteria": true, "check": true, "out_of_scope": true, "release": true,
	}
)

// ParsePlan llegeix el Markdown d'un pla. És estricte a posta: el pla
// l'escriu un model bo un cop, i un pla mal format es diu ara, no a mitja
// nit amb la meitat de les peces fetes.
func ParsePlan(text string) (Plan, error) {
	var p Plan
	var cur *Piece
	clau := "" // la clau multilínia oberta (why, criteria, out_of_scope)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	for n, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, " \t")
		trim := strings.TrimSpace(line)
		lineNo := n + 1
		if strings.HasPrefix(trim, "<!--") {
			continue
		}
		if strings.HasPrefix(trim, "## ") {
			m := rePeca.FindStringSubmatch(trim)
			if m == nil {
				return p, fmt.Errorf("line %d: a piece heading is «## P1 — Title» (key: letters, digits, - or _)", lineNo)
			}
			p.Pieces = append(p.Pieces, Piece{Key: m[1], Title: strings.TrimSpace(m[2])})
			cur = &p.Pieces[len(p.Pieces)-1]
			clau = ""
			continue
		}
		if cur == nil {
			p.header(trim)
			continue
		}
		if m := reClau.FindStringSubmatch(trim); m != nil && clausPeca[m[1]] && line == trim {
			clau = m[1]
			if err := cur.setKey(clau, strings.TrimSpace(m[2])); err != nil {
				return p, fmt.Errorf("line %d: %v", lineNo, err)
			}
			continue
		}
		if trim == "" {
			continue
		}
		if err := cur.addLine(clau, trim); err != nil {
			return p, fmt.Errorf("line %d: %v", lineNo, err)
		}
	}
	if p.Base == "" {
		p.Base = "drassana"
	}
	if p.From == "" {
		p.From = "main"
	}
	return p, p.Validate()
}

// header llegeix el que hi ha abans de la primera peça: el títol i les claus
// del pla (base, from).
func (p *Plan) header(trim string) {
	if m := reTitol.FindStringSubmatch(trim); m != nil {
		p.Title = strings.TrimSpace(m[1])
		return
	}
	m := reClau.FindStringSubmatch(trim)
	if m == nil {
		return
	}
	switch m[1] {
	case "base":
		p.Base = strings.TrimSpace(m[2])
	case "from":
		p.From = strings.TrimSpace(m[2])
	}
}

// setKey desa una clau «clau: valor» d'una peça.
func (pc *Piece) setKey(clau, val string) error {
	switch clau {
	case "why":
		pc.Why = val
	case "out_of_scope":
		pc.OutOfScope = val
	case "type":
		pc.Type = strings.ToLower(val)
	case "size":
		pc.Size = strings.ToUpper(val)
	case "depends_on":
		pc.DependsOn = llista(val)
	case "hints":
		pc.Hints = llista(val)
	case "check":
		pc.Check = strings.Trim(val, "`")
	case "release":
		r, err := parseRelease(val)
		if err != nil {
			return err
		}
		pc.Release = r
	case "criteria":
		if val != "" {
			return errors.New("criteria go one per line, starting with «- »")
		}
	}
	return nil
}

// addLine afegeix una línia a la clau multilínia oberta (criteria, why,
// out_of_scope); a qualsevol altre lloc, el text no s'espera.
func (pc *Piece) addLine(clau, trim string) error {
	switch clau {
	case "criteria":
		if !strings.HasPrefix(trim, "- ") && !strings.HasPrefix(trim, "* ") {
			return errors.New("a criterion starts with «- »")
		}
		pc.Criteria = append(pc.Criteria, strings.TrimSpace(trim[2:]))
	case "why":
		pc.Why = strings.TrimSpace(pc.Why + "\n" + trim)
	case "out_of_scope":
		pc.OutOfScope = strings.TrimSpace(pc.OutOfScope + "\n" + trim)
	default:
		return fmt.Errorf("unexpected text in piece %s (keys: why, type, size, depends_on, hints, criteria, check, out_of_scope, release)", pc.Key)
	}
	return nil
}

func llista(v string) []string {
	v = strings.TrimSpace(strings.Trim(strings.TrimSpace(v), "[]"))
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.Trim(strings.TrimSpace(s), "`\"'"); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func parseRelease(v string) (*Release, error) {
	v = strings.TrimSpace(v)
	ver, title, _ := strings.Cut(v, " ")
	m := reVersio.FindStringSubmatch(strings.TrimSpace(ver))
	title = strings.Trim(strings.TrimSpace(title), `"«»'`)
	if m == nil || title == "" {
		return nil, errors.New(`release is «release: v1.2.3 "Title"»`)
	}
	return &Release{Version: m[1], Title: title}, nil
}

// Validate comprova el que el conductor dona per fet: claus úniques,
// dependències conegudes i sense cicles, peces petites amb criteris.
func (p Plan) Validate() error {
	if strings.TrimSpace(p.Title) == "" {
		return errors.New("the plan needs a title: «# Plan: …»")
	}
	for _, b := range []string{p.Base, p.From} {
		if !reBranca.MatchString(b) || strings.HasPrefix(b, "-") || strings.Contains(b, "..") {
			return fmt.Errorf("invalid branch name %q", b)
		}
	}
	if len(p.Pieces) == 0 {
		return errors.New("the plan has no pieces («## P1 — Title»)")
	}
	seen := map[string]int{}
	for i, pc := range p.Pieces {
		k := strings.ToLower(pc.Key)
		if _, dup := seen[k]; dup {
			return fmt.Errorf("piece %s appears twice", pc.Key)
		}
		seen[k] = i
		if err := pc.validate(); err != nil {
			return err
		}
	}
	for _, pc := range p.Pieces {
		for _, d := range pc.DependsOn {
			if _, ok := seen[strings.ToLower(d)]; !ok {
				return fmt.Errorf("piece %s depends on %s, which is not in the plan", pc.Key, d)
			}
		}
	}
	return p.noCycles(seen)
}

// validate comprova una peça sola: per què, criteris, mida i tipus.
func (pc Piece) validate() error {
	switch {
	case strings.TrimSpace(pc.Why) == "":
		return fmt.Errorf("piece %s: why is missing", pc.Key)
	case len(pc.Criteria) == 0:
		return fmt.Errorf("piece %s: it needs at least one verifiable criterion", pc.Key)
	case pc.Size == "L":
		return fmt.Errorf("piece %s: size L is too big for one step, split it", pc.Key)
	case pc.Size != "" && pc.Size != "S" && pc.Size != "M":
		return fmt.Errorf("piece %s: size is S or M", pc.Key)
	case pc.Type != "" && pc.Type != "feature" && pc.Type != "bug" && pc.Type != "task":
		return fmt.Errorf("piece %s: type is feature, bug or task", pc.Key)
	}
	return nil
}

// noCycles busca cicles de dependències (DFS amb tres colors). seen va de la
// clau en minúscules a l'índex de la peça.
func (p Plan) noCycles(seen map[string]int) error {
	color := make([]int, len(p.Pieces))
	var visit func(i int) error
	visit = func(i int) error {
		color[i] = 1
		for _, d := range p.Pieces[i].DependsOn {
			j := seen[strings.ToLower(d)]
			if color[j] == 1 {
				return fmt.Errorf("dependency cycle through %s and %s", p.Pieces[i].Key, p.Pieces[j].Key)
			}
			if color[j] == 0 {
				if err := visit(j); err != nil {
					return err
				}
			}
		}
		color[i] = 2
		return nil
	}
	for i := range p.Pieces {
		if color[i] == 0 {
			if err := visit(i); err != nil {
				return err
			}
		}
	}
	return nil
}

// ParsePieces llegeix peces soltes en el format del pla (la proposta de
// l'explorador): les que no passen la validació es tornen a part amb el
// motiu, perquè un model feble que n'escriu una de malament no faci perdre
// les bones. Les dependències no s'hi admeten: cada peça proposada és sola.
func ParsePieces(text string) (good []Piece, bad []string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var blocs []string
	cur := []string{}
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "## ") && len(cur) > 0 {
			blocs = append(blocs, strings.Join(cur, "\n"))
			cur = nil
		}
		cur = append(cur, l)
	}
	blocs = append(blocs, strings.Join(cur, "\n"))
	for _, b := range blocs {
		if !strings.Contains(b, "## ") {
			continue
		}
		p, err := ParsePlan("# Plan: proposal\n" + b)
		if err == nil && len(p.Pieces) == 1 && len(p.Pieces[0].DependsOn) > 0 {
			err = errors.New("a proposed piece cannot depend on others")
		}
		if err != nil {
			bad = append(bad, err.Error())
			continue
		}
		good = append(good, p.Pieces...)
	}
	return good, bad
}

// Markdown escriu la peça en el format del pla. És el cos de la seva issue:
// així PieceFromIssue la pot tornar a llegir igual.
func (pc Piece) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s — %s\n", pc.Key, pc.Title)
	fmt.Fprintf(&b, "why: %s\n", strings.ReplaceAll(strings.TrimSpace(pc.Why), "\n", "\n  "))
	if pc.Type != "" {
		fmt.Fprintf(&b, "type: %s\n", pc.Type)
	}
	if pc.Size != "" {
		fmt.Fprintf(&b, "size: %s\n", pc.Size)
	}
	if len(pc.Hints) > 0 {
		fmt.Fprintf(&b, "hints: %s\n", strings.Join(pc.Hints, ", "))
	}
	if pc.Check != "" {
		fmt.Fprintf(&b, "check: `%s`\n", pc.Check)
	}
	if pc.OutOfScope != "" {
		fmt.Fprintf(&b, "out_of_scope: %s\n", strings.ReplaceAll(strings.TrimSpace(pc.OutOfScope), "\n", "\n  "))
	}
	b.WriteString("criteria:\n")
	for _, c := range pc.Criteria {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	return b.String()
}

var reCasella = regexp.MustCompile(`^[-*]\s+\[[ xX]\]\s+(.+)$`)

// PieceFromIssue fa una peça d'una issue. Si el cos és en el format del pla
// (com les que obre Drassana), es llegeix tal qual; si l'ha escrita una
// persona, el text és el perquè i les caselles («- [ ] …») els criteris.
// Sense cap criteri no és feina que es pugui verificar: error.
func PieceFromIssue(number int, title, body string) (Piece, error) {
	key := fmt.Sprintf("I%d", number)
	body = strings.ReplaceAll(body, "\r\n", "\n")
	if strings.Contains(body, "\ncriteria:") {
		if i := strings.Index(body, "## "); i >= 0 {
			p, err := ParsePlan("# Plan: issue\n" + body[i:])
			if err != nil {
				return Piece{}, err
			}
			if len(p.Pieces) == 1 {
				pc := p.Pieces[0]
				pc.Key, pc.Title, pc.DependsOn, pc.Release = key, strings.TrimSpace(title), nil, nil
				return pc, nil
			}
		}
	}
	pc := Piece{Key: key, Title: strings.TrimSpace(title)}
	var why []string
	for _, l := range strings.Split(body, "\n") {
		t := strings.TrimSpace(l)
		if m := reCasella.FindStringSubmatch(t); m != nil {
			pc.Criteria = append(pc.Criteria, strings.TrimSpace(m[1]))
			continue
		}
		if t != "" && !strings.HasPrefix(t, "<!--") {
			why = append(why, t)
		}
	}
	pc.Why = strings.Join(why, "\n")
	if pc.Why == "" {
		pc.Why = pc.Title
	}
	if len(pc.Criteria) == 0 {
		return pc, errors.New("the issue has no acceptance criteria: add them as a checklist («- [ ] …») or in the plan format")
	}
	return pc, nil
}

// Piece torna la peça amb aquesta clau.
func (p Plan) Piece(key string) (Piece, bool) {
	for _, pc := range p.Pieces {
		if strings.EqualFold(pc.Key, key) {
			return pc, true
		}
	}
	return Piece{}, false
}
