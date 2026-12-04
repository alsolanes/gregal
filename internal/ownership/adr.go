// Package ownership és la funció 3 del pla d'equip
// (docs/pla-equip-autonomia-ownership.ca.md): que la persona continuï sent
// qui porta el projecte i pugui defensar-ne cada part. Hi viuen les
// decisions registrades (ADR), l'explicació ancorada al diff, les preguntes
// de defensa espaiades i el mapa de teoria.
//
// Les crides al model sempre entren com una funció Chat injectada, perquè
// les proves no en facin cap de real.
package ownership

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"gregal/internal/crida"
)

// Chat és una crida al model: system + user → text.
type Chat func(ctx context.Context, system, user string) (string, error)

// Option és una branca d'una decisió amb el que costa triar-la.
type Option struct {
	Label    string `json:"label"`
	Tradeoff string `json:"tradeoff,omitempty"`
}

// Decision és una bifurcació de disseny abans del codi.
type Decision struct {
	Question    string   `json:"question"`
	Context     string   `json:"context,omitempty"`
	Options     []Option `json:"options"`
	Recommended string   `json:"recommended,omitempty"`
	Files       []string `json:"files,omitempty"`
	// Resposta.
	Chosen string    `json:"chosen,omitempty"`
	Reason string    `json:"reason,omitempty"`
	By     string    `json:"by,omitempty"`
	Date   time.Time `json:"date"`
	// PendingCall: si no hi havia ningú per decidir, la crida oberta que
	// espera la persona (l'ADR és provisional fins que es respon).
	PendingCall string `json:"pending_call,omitempty"`
}

// ADR és una decisió ja escrita a .gregal/decisions.
type ADR struct {
	Num         int      `json:"num"`
	Path        string   `json:"path"`
	Title       string   `json:"title"`
	Chosen      string   `json:"chosen"`
	Reason      string   `json:"reason"`
	By          string   `json:"by"`
	Date        string   `json:"date"`
	Files       []string `json:"files,omitempty"`
	Provisional bool     `json:"provisional"`
	PendingCall string   `json:"pending_call,omitempty"`
}

// DecisionsDir és on viuen els ADR del projecte.
func DecisionsDir(root string) string { return filepath.Join(root, ".gregal", "decisions") }

// ParseDecision valida els arguments de l'eina decide: una pregunta i
// 2-4 opcions amb label. recommended pot ser el label o el número (1-n);
// si no casa amb cap opció, és la primera.
func ParseDecision(argsJSON string) (Decision, error) {
	var a struct {
		Question    string          `json:"question"`
		Query       string          `json:"query"`
		Context     string          `json:"context"`
		Options     json.RawMessage `json:"options"`
		Recommended json.RawMessage `json:"recommended"`
		Files       json.RawMessage `json:"files"`
	}
	if err := json.Unmarshal([]byte(argsJSON), &a); err != nil {
		return Decision{}, err
	}
	d := Decision{Question: strings.TrimSpace(a.Question), Context: strings.TrimSpace(a.Context)}
	if d.Question == "" {
		d.Question = strings.TrimSpace(a.Query)
	}
	if d.Question == "" {
		return Decision{}, errors.New("cal una pregunta")
	}
	opts, err := parseOptions(a.Options)
	if err != nil {
		return Decision{}, err
	}
	d.Options = opts
	if len(d.Options) < 2 || len(d.Options) > 4 {
		return Decision{}, fmt.Errorf("calen 2-4 opcions (n'hi ha %d)", len(d.Options))
	}
	d.Recommended = d.recommendedLabel(a.Recommended)
	d.Files = parseFiles(a.Files)
	d.Question, d.Context = clip(d.Question, 500), clip(d.Context, 2000)
	return d, nil
}

// parseOptions llegeix les opcions, com a objectes amb label o com a
// llista de textos.
func parseOptions(rawJSON json.RawMessage) ([]Option, error) {
	var raw []map[string]any
	if err := json.Unmarshal(rawJSON, &raw); err != nil {
		var strs []string
		if json.Unmarshal(rawJSON, &strs) != nil {
			return nil, errors.New("calen 2-4 opcions")
		}
		for _, s := range strs {
			raw = append(raw, map[string]any{"label": s})
		}
	}
	var out []Option
	for _, m := range raw {
		o := Option{Label: strings.TrimSpace(str(m["label"])), Tradeoff: strings.TrimSpace(str(m["tradeoff"]))}
		if o.Tradeoff == "" {
			o.Tradeoff = strings.TrimSpace(str(m["description"]))
		}
		if o.Label == "" {
			return nil, errors.New("opció sense label")
		}
		out = append(out, Option{Label: clip(o.Label, 60), Tradeoff: clip(o.Tradeoff, 300)})
	}
	return out, nil
}

// recommendedLabel resol recommended (label o número 1-n); per defecte, la
// primera opció.
func (d Decision) recommendedLabel(rawJSON json.RawMessage) string {
	var rec any
	_ = json.Unmarshal(rawJSON, &rec)
	switch v := rec.(type) {
	case string:
		if o, ok := d.Option(v); ok {
			return o.Label
		} else if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n >= 1 && n <= len(d.Options) {
			return d.Options[n-1].Label
		}
	case float64:
		if n := int(v); n >= 1 && n <= len(d.Options) {
			return d.Options[n-1].Label
		}
	}
	return d.Options[0].Label
}

// parseFiles llegeix els fitxers afectats, com a llista o separats per
// comes; com a molt 20.
func parseFiles(rawJSON json.RawMessage) []string {
	var files []string
	if json.Unmarshal(rawJSON, &files) != nil {
		var one string
		if json.Unmarshal(rawJSON, &one) == nil && one != "" {
			files = strings.Split(one, ",")
		}
	}
	var out []string
	for _, f := range files {
		if f = strings.TrimSpace(filepath.ToSlash(f)); f != "" && len(out) < 20 {
			out = append(out, f)
		}
	}
	return out
}

// Option busca una opció pel label (sense majúscules ni espais de més).
func (d Decision) Option(label string) (Option, bool) {
	l := strings.ToLower(strings.TrimSpace(label))
	for _, o := range d.Options {
		if strings.ToLower(o.Label) == l {
			return o, true
		}
	}
	return Option{}, false
}

// MatchAnswer interpreta la resposta lliure d'una persona: «2», «Postgres»,
// «2: perquè …», «Postgres — perquè …». Torna l'opció triada i la raó
// (buida si no n'hi ha). Si no casa amb cap opció, ok és fals.
func (d Decision) MatchAnswer(text string) (chosen, reason string, ok bool) {
	t := strings.TrimSpace(text)
	if t == "" {
		return "", "", false
	}
	low := strings.ToLower(t)
	// Primer el label més llarg que encapçala la resposta.
	best := -1
	for i, o := range d.Options {
		if strings.HasPrefix(low, strings.ToLower(o.Label)) && (best < 0 || len(o.Label) > len(d.Options[best].Label)) {
			best = i
		}
	}
	rest := ""
	if best >= 0 {
		rest = t[len(d.Options[best].Label):]
	} else {
		// Després un número al davant: «2», «2.», «2: …», «opció 2 …».
		m := numRe.FindStringSubmatch(low)
		if m == nil {
			return "", "", false
		}
		n, _ := strconv.Atoi(m[1])
		if n < 1 || n > len(d.Options) {
			return "", "", false
		}
		best, rest = n-1, t[len(m[0]):]
	}
	return d.Options[best].Label, cleanReason(rest), true
}

var numRe = regexp.MustCompile(`^(?:opci[oó]\s*|option\s*)?(\d)\b[.):]?`)

// cleanReason treu la puntuació i el «perquè» que lliguen opció i raó.
func cleanReason(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimLeft(s, ":;,.-–—() ")
	// El «perquè» es manté: es llegeix bé a l'ADR.
	return clip(strings.TrimRight(s, ") "), 500)
}

// WriteADR escriu la decisió com a NNNN-<slug>.md i torna el camí.
func WriteADR(root string, d Decision) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", errors.New("cap projecte on desar la decisió")
	}
	dir := DecisionsDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if d.Date.IsZero() {
		d.Date = time.Now()
	}
	num := nextNum(dir)
	name := fmt.Sprintf("%04d-%s.md", num, Slug(d.Question))
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	for err != nil && errors.Is(err, os.ErrExist) && num < 9999 {
		// Una altra decisió ha agafat el número alhora: el següent.
		num++
		name = fmt.Sprintf("%04d-%s.md", num, Slug(d.Question))
		path = filepath.Join(dir, name)
		f, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	}
	if err != nil {
		return "", err
	}
	_, werr := f.WriteString(renderADR(num, d))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	return path, werr
}

func nextNum(dir string) int {
	ents, _ := os.ReadDir(dir)
	max := 0
	for _, e := range ents {
		if n, err := strconv.Atoi(strings.SplitN(e.Name(), "-", 2)[0]); err == nil && n > max {
			max = n
		}
	}
	return max + 1
}

func renderADR(num int, d Decision) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %04d. %s\n\n", num, oneLine(d.Question))
	fmt.Fprintf(&b, "- Data: %s\n", d.Date.Format("2006-01-02"))
	if d.PendingCall != "" {
		fmt.Fprintf(&b, "- Estat: provisional: pendent de %s\n", d.PendingCall)
	} else {
		b.WriteString("- Estat: decidida\n")
	}
	by := d.By
	if by == "" {
		by = "?"
	}
	fmt.Fprintf(&b, "- Qui decideix: %s\n", oneLine(by))
	fmt.Fprintf(&b, "- Triada: %s\n", oneLine(d.Chosen))
	if len(d.Files) > 0 {
		fmt.Fprintf(&b, "- Fitxers: %s\n", strings.Join(d.Files, ", "))
	}
	if d.Context != "" {
		fmt.Fprintf(&b, "\n## Context\n\n%s\n", d.Context)
	}
	b.WriteString("\n## Opcions\n\n")
	for i, o := range d.Options {
		fmt.Fprintf(&b, "%d. **%s**", i+1, o.Label)
		if o.Tradeoff != "" {
			b.WriteString(" — " + oneLine(o.Tradeoff))
		}
		if o.Label == d.Recommended {
			b.WriteString(" _(recomanada)_")
		}
		b.WriteString("\n")
	}
	b.WriteString("\n## Decisió\n\n")
	fmt.Fprintf(&b, "**%s**.", oneLine(d.Chosen))
	if d.Reason != "" {
		fmt.Fprintf(&b, " Raó: %s", oneLine(d.Reason))
	}
	b.WriteString("\n")
	if d.PendingCall != "" {
		fmt.Fprintf(&b, "\nNingú no podia decidir en aquell moment: s'ha seguit la recomanada i la crida %s espera la persona.\n", d.PendingCall)
	}
	return b.String()
}

// ListADRs llegeix les decisions del projecte, per número.
func ListADRs(root string) ([]ADR, error) {
	dir := DecisionsDir(root)
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []ADR
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		n, err := strconv.Atoi(strings.SplitN(e.Name(), "-", 2)[0])
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		a := parseADR(string(raw))
		a.Num, a.Path = n, filepath.Join(dir, e.Name())
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Num < out[j].Num })
	return out, nil
}

func parseADR(s string) ADR {
	var a ADR
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case strings.HasPrefix(line, "# ") && a.Title == "":
			a.Title = adrTitle(line)
		case strings.HasPrefix(line, "- Data: "):
			a.Date = strings.TrimPrefix(line, "- Data: ")
		case strings.HasPrefix(line, "- Estat: provisional"):
			a.Provisional = true
			if i := strings.LastIndex(line, " "); i >= 0 {
				a.PendingCall = line[i+1:]
			}
		case strings.HasPrefix(line, "- Qui decideix: "):
			a.By = strings.TrimPrefix(line, "- Qui decideix: ")
		case strings.HasPrefix(line, "- Triada: "):
			a.Chosen = strings.TrimPrefix(line, "- Triada: ")
		case strings.HasPrefix(line, "- Fitxers: "):
			for _, f := range strings.Split(strings.TrimPrefix(line, "- Fitxers: "), ",") {
				if f = strings.TrimSpace(f); f != "" {
					a.Files = append(a.Files, f)
				}
			}
		case strings.HasPrefix(line, "**") && strings.Contains(line, " Raó: "):
			a.Reason = line[strings.Index(line, " Raó: ")+len(" Raó: "):]
		}
	}
	return a
}

// adrTitle treu el «# NNNN. » del davant del títol d'un ADR.
func adrTitle(line string) string {
	t := strings.TrimPrefix(line, "# ")
	if i := strings.Index(t, ". "); i >= 0 && i <= 5 {
		t = t[i+2:]
	}
	return t
}

// Provisional resol una decisió sense ningú que la pugui prendre: obre una
// crida al registre (dataDir), segueix la recomanada i escriu l'ADR marcat
// «provisional: pendent de <id>». No bloqueja mai.
func Provisional(root, dataDir string, d Decision) (path, callID string, err error) {
	d.Chosen = d.Recommended
	if d.Chosen == "" && len(d.Options) > 0 {
		d.Chosen = d.Options[0].Label
	}
	d.Reason = "recomanada per l'agent; cap persona no podia decidir en aquell moment"
	d.By = "gregal (provisional)"
	why := d.Question
	if d.Context != "" {
		why += "\n\n" + d.Context
	}
	opts := make([]crida.Option, 0, len(d.Options))
	for _, o := range d.Options {
		opts = append(opts, crida.Option{Label: o.Label, Tradeoff: o.Tradeoff})
	}
	call, _, cerr := crida.Open(dataDir).Raise(crida.Call{
		From: "gregal", Kind: crida.KindDecision, Why: why, Options: opts,
		Source: "chat", Ref: "decide:" + filepath.Base(root) + ":" + Slug(d.Question),
	})
	if cerr != nil {
		// Sense registre la decisió igualment queda escrita, i provisional.
		call.ID = "(crida no registrada)"
	}
	d.PendingCall = call.ID
	path, err = WriteADR(root, d)
	if err != nil {
		return "", call.ID, err
	}
	return path, call.ID, nil
}

// SyncProvisional tanca els ADR provisionals la crida dels quals ja s'ha
// respost al registre: hi escriu què ha triat la persona i per què. Torna
// quants n'ha actualitzat.
func SyncProvisional(root, dataDir string) int {
	adrs, _ := ListADRs(root)
	store := crida.Open(dataDir)
	n := 0
	for _, a := range adrs {
		if !a.Provisional || a.PendingCall == "" {
			continue
		}
		c, err := store.Get(a.PendingCall)
		if err != nil || c.State != crida.StateAnswered {
			continue
		}
		raw, err := os.ReadFile(a.Path)
		if err != nil {
			continue
		}
		by := c.AnsweredBy
		if by == "" {
			by = "persona"
		}
		s := string(raw)
		s = replaceLine(s, "- Estat: ", "- Estat: decidida (abans provisional: "+c.ID+")")
		s = replaceLine(s, "- Qui decideix: ", "- Qui decideix: "+oneLine(by))
		s = replaceLine(s, "- Triada: ", "- Triada: "+oneLine(c.Answer))
		s += fmt.Sprintf("\n## Resolució de la crida\n\n**%s**. Raó: %s\n", oneLine(c.Answer), oneLine(c.Reason))
		// La raó buscada per parseADR ha de ser la de la persona: la línia
		// provisional deixa de comptar.
		s = strings.Replace(s, " Raó: recomanada per l'agent", " (provisional) recomanada per l'agent", 1)
		if os.WriteFile(a.Path, []byte(s), 0o644) == nil {
			n++
		}
	}
	return n
}

func replaceLine(s, prefix, line string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if strings.HasPrefix(l, prefix) {
			lines[i] = line
			return strings.Join(lines, "\n")
		}
	}
	return s
}

// WhoAmI és qui decideix: el user.name de git del projecte o, si no n'hi
// ha, l'usuari del sistema.
func WhoAmI(root string) string {
	if name := gitConfig(root, "user.name"); name != "" {
		return name
	}
	for _, k := range []string{"USER", "USERNAME"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return "persona"
}

func gitConfig(root, key string) string {
	if _, err := exec.LookPath("git"); err != nil {
		return ""
	}
	cmd := exec.Command("git", "config", "--get", key)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Slug fa un nom de fitxer curt i llegible a partir d'un text.
func Slug(s string) string {
	s = norm.NFD.String(strings.ToLower(s))
	var b strings.Builder
	dash := false
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
		if b.Len() >= 50 {
			break
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "decisio"
	}
	return out
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
