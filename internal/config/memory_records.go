package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Memòria estructurada (format v2). Les dues memòries (usuari i projecte)
// continuen sent un fitxer markdown amb una línia per record, però ara:
//
//	<!-- gregal-memory v2 revisio=2026-11-30 nous=3 · … -->
//	## Commands
//	- 2026-10-01: go test ./internal/<pkg> <!-- id=1a2b3c4d tipus=ordre revisat=2026-11-30 -->
//
// La línia visible és la de sempre («- <creat>: <resum d'una línia>») i el
// comentari del final guarda el tipus, l'id i la data d'última revisió, de
// manera que el fitxer es llegeix bé, l'editor de la web el pot tocar a mà
// i Recall/Notes continuen tornant les línies de sempre als clients.
// Els fitxers vells (només «- data: text», o text lliure) es llegeixen igual
// (lectura tolerant) i es migren la primera vegada que s'hi escriu.

// Tipus de record, en l'ordre de l'índex.
const (
	TipusPreferencia = "preferencia"
	TipusContext     = "context"
	TipusDecisio     = "decisio"
	TipusConvencio   = "convencio"
	TipusOrdre       = "ordre"
	TipusParany      = "parany"
	TipusAltre       = "altre"
)

// MemoryTypes són els tipus vàlids, en l'ordre en què surten a l'índex.
var MemoryTypes = []string{TipusPreferencia, TipusContext, TipusDecisio, TipusConvencio, TipusOrdre, TipusParany, TipusAltre}

// Els títols de secció són en anglès com la resta del que s'injecta al
// prompt; el tipus de debò és el del comentari de cada línia.
var memoryTypeTitles = map[string]string{
	TipusPreferencia: "Preferences",
	TipusContext:     "Context",
	TipusDecisio:     "Decisions",
	TipusConvencio:   "Conventions",
	TipusOrdre:       "Commands",
	TipusParany:      "Gotchas",
	TipusAltre:       "Other",
}

const (
	memoryHeaderTag    = "gregal-memory v2"
	memoryDateLayout   = "2006-01-02"
	maxRecordTextRunes = 400
)

// NormalizeMemoryType tradueix el que digui un model o una persona
// («Command», «preferència», «gotcha»…) a un dels MemoryTypes.
func NormalizeMemoryType(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	r := strings.NewReplacer("à", "a", "è", "e", "é", "e", "í", "i", "ï", "i", "ò", "o", "ó", "o", "ú", "u", "ü", "u", "·", "")
	s = r.Replace(s)
	s = strings.TrimSuffix(strings.TrimSuffix(s, "s"), "e") // plurals: ordres, preferences
	switch {
	case s == "":
		return TipusAltre
	case strings.HasPrefix(s, "prefer"), s == "gust", s == "style":
		return TipusPreferencia
	case strings.HasPrefix(s, "context"), s == "user", s == "usuari", s == "fact", s == "persona", s == "profil", s == "profile":
		return TipusContext
	case strings.HasPrefix(s, "decisi"), strings.HasPrefix(s, "decid"):
		return TipusDecisio
	case strings.HasPrefix(s, "conven"), s == "rule", s == "regla", s == "norma":
		return TipusConvencio
	case strings.HasPrefix(s, "ordr"), strings.HasPrefix(s, "command"), strings.HasPrefix(s, "comand"), s == "cmd":
		return TipusOrdre
	case strings.HasPrefix(s, "parany"), strings.HasPrefix(s, "gotcha"), strings.HasPrefix(s, "pitfall"), strings.HasPrefix(s, "trap"), strings.HasPrefix(s, "warning"):
		return TipusParany
	}
	for _, t := range MemoryTypes {
		if s == t || s == strings.TrimSuffix(t, "o") {
			return t
		}
	}
	return TipusAltre
}

// Record és una entrada de memòria.
type Record struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Text     string `json:"text"`     // resum d'una línia
	Created  string `json:"created"`  // YYYY-MM-DD ("" si el record vell no en tenia)
	Reviewed string `json:"reviewed"` // YYYY-MM-DD de l'última revisió o confirmació
	// Stale: la revisió l'ha marcat com a obsolet. Es guarda fins a la
	// revisió següent però no s'injecta al prompt.
	Stale bool `json:"stale,omitempty"`
	// Conflict és l'id del record que aquest contradiu: és una proposta
	// pendent que l'agent ha de confirmar amb la persona abans de
	// substituir res. No s'injecta com a fet.
	Conflict string `json:"conflict,omitempty"`
}

// Line és la línia de sempre («- <creat>: <text>»): el que veuen els
// clients a /recall, /notes i les APIs que ja existien.
func (r Record) Line() string {
	if r.Created == "" {
		return "- " + r.Text
	}
	return "- " + r.Created + ": " + r.Text
}

// Active diu si el record és un fet vigent (ni obsolet ni pendent).
func (r Record) Active() bool { return !r.Stale && r.Conflict == "" }

// MemoryDoc és un fitxer de memòria sencer.
type MemoryDoc struct {
	// Preamble són les línies de text lliure que no són records (algú les
	// va escriure a mà): es conserven tal qual al principi.
	Preamble []string
	// LastReview és la data de l'última revisió ("" = mai).
	LastReview string
	// NewSince compta els records creats o canviats des de l'última revisió.
	NewSince int
	Records  []Record
}

var (
	memoryCommentRe = regexp.MustCompile(`\s*<!--\s*(.*?)\s*-->\s*$`)
	memoryDateRe    = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}):\s*`)
)

// ParseMemory llegeix un fitxer de memòria en qualsevol dels formats.
func ParseMemory(raw string) MemoryDoc {
	var d MemoryDoc
	ids := map[string]bool{}
	for _, l := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(l)
		switch {
		case t == "":
			continue
		case strings.HasPrefix(t, "<!--") && strings.Contains(t, memoryHeaderTag):
			parseMemoryHeader(t, &d)
			continue
		case strings.HasPrefix(t, "#"):
			// Les seccions es regeneren a partir del tipus de cada record.
			continue
		case strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* "):
			if rec, ok := parseRecordLine(t[2:]); ok {
				rec.ID = uniqueID(rec, ids)
				d.Records = append(d.Records, rec)
			}
			continue
		}
		d.Preamble = append(d.Preamble, strings.TrimRight(l, " \t"))
	}
	return d
}

func parseMemoryHeader(t string, d *MemoryDoc) {
	for _, f := range strings.Fields(strings.TrimSuffix(strings.TrimPrefix(t, "<!--"), "-->")) {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		switch k {
		case "revisio":
			if validDate(v) {
				d.LastReview = v
			}
		case "nous":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				d.NewSince = n
			}
		}
	}
}

func parseRecordLine(s string) (Record, bool) {
	var rec Record
	if m := memoryCommentRe.FindStringSubmatchIndex(s); m != nil {
		meta := s[m[2]:m[3]]
		s = s[:m[0]]
		for _, f := range strings.Fields(meta) {
			k, v, _ := strings.Cut(f, "=")
			switch k {
			case "id":
				rec.ID = v
			case "tipus", "type":
				rec.Type = NormalizeMemoryType(v)
			case "revisat", "reviewed":
				if validDate(v) {
					rec.Reviewed = v
				}
			case "obsolet", "stale":
				rec.Stale = true
			case "conflicte", "conflict":
				rec.Conflict = v
			}
		}
	}
	s = strings.TrimSpace(s)
	if m := memoryDateRe.FindStringSubmatch(s); m != nil && validDate(m[1]) {
		rec.Created = m[1]
		s = strings.TrimSpace(s[len(m[0]):])
	}
	rec.Text = oneLine(s)
	if rec.Text == "" {
		return rec, false
	}
	if rec.Type == "" {
		rec.Type = TipusAltre
	}
	if rec.Reviewed == "" {
		rec.Reviewed = rec.Created
	}
	return rec, true
}

func validDate(s string) bool {
	_, err := time.Parse(memoryDateLayout, s)
	return err == nil
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "<!--", "")), " ")
	if r := []rune(s); len(r) > maxRecordTextRunes {
		s = string(r[:maxRecordTextRunes])
	}
	return s
}

// recordID és estable per a un record vell sense id: depèn de la data i
// del text normalitzat, no de la posició.
func recordID(created, text string) string {
	sum := sha256.Sum256([]byte(created + "\x00" + MemoryKey(text)))
	return hex.EncodeToString(sum[:4])
}

func uniqueID(rec Record, seen map[string]bool) string {
	id := rec.ID
	if id == "" {
		id = recordID(rec.Created, rec.Text)
	}
	base := id
	for i := 2; seen[id]; i++ {
		id = base + "-" + strconv.Itoa(i)
	}
	seen[id] = true
	return id
}

func (d MemoryDoc) grouped() (map[string][]Record, []Record, []Record) {
	groups := map[string][]Record{}
	var pending, stale []Record
	for _, r := range d.Records {
		switch {
		case r.Conflict != "":
			pending = append(pending, r)
		case r.Stale:
			stale = append(stale, r)
		default:
			groups[r.Type] = append(groups[r.Type], r)
		}
	}
	for t := range groups {
		g := groups[t]
		sort.SliceStable(g, func(i, j int) bool {
			if g[i].Reviewed != g[j].Reviewed {
				return g[i].Reviewed > g[j].Reviewed
			}
			return g[i].Created > g[j].Created
		})
	}
	return groups, pending, stale
}

// Ordered torna els records en l'ordre de l'índex (el del fitxer).
func (d MemoryDoc) Ordered() []Record {
	groups, pending, stale := d.grouped()
	var out []Record
	for _, t := range MemoryTypes {
		out = append(out, groups[t]...)
	}
	out = append(out, pending...)
	return append(out, stale...)
}

// PromptText és la forma compacta que s'injecta al system prompt: només
// els records vigents, per seccions, i les contradiccions pendents amb
// l'ordre de preguntar-les.
func (d MemoryDoc) PromptText() string {
	var b strings.Builder
	for _, l := range d.Preamble {
		b.WriteString(l + "\n")
	}
	groups, pending, _ := d.grouped()
	for _, t := range MemoryTypes {
		if len(groups[t]) == 0 {
			continue
		}
		b.WriteString("[" + memoryTypeTitles[t] + "]\n")
		for _, r := range groups[t] {
			b.WriteString("- " + r.Text + "\n")
		}
	}
	if len(pending) > 0 {
		b.WriteString("[Pending: a newer note contradicts a saved one. Do not rely on either; at a natural moment ask the user which is right, then call the memory tool with action resolve]\n")
		for _, r := range pending {
			old := "(record no longer exists)"
			if o, ok := d.Find(r.Conflict); ok {
				old = "«" + o.Text + "» (" + o.ID + ")"
			}
			b.WriteString("- new «" + r.Text + "» (" + r.ID + ") vs saved " + old + "\n")
		}
	}
	return strings.TrimSpace(b.String())
}

// Lines són les línies visibles dels records, en l'ordre de l'índex.
func (d MemoryDoc) Lines() []string {
	out := []string{}
	for _, l := range d.Preamble {
		if t := strings.TrimSpace(l); t != "" {
			out = append(out, t)
		}
	}
	for _, r := range d.Ordered() {
		out = append(out, r.Line())
	}
	return out
}

// Find busca un record per id.
func (d MemoryDoc) Find(id string) (Record, bool) {
	i := d.index(id)
	if i < 0 {
		return Record{}, false
	}
	return d.Records[i], true
}

func (d MemoryDoc) index(id string) int {
	id = strings.TrimSpace(id)
	if id == "" {
		return -1
	}
	for i, r := range d.Records {
		if r.ID == id {
			return i
		}
	}
	return -1
}

// LoadMemoryDoc llegeix el fitxer (document buit si no existeix).
func LoadMemoryDoc(path string) MemoryDoc {
	raw, err := os.ReadFile(path)
	if err != nil {
		return MemoryDoc{}
	}
	return ParseMemory(string(raw))
}

// MemoryKey normalitza un text per comparar-lo: sense data ni prefix de
// llista, minúscules, espais col·lapsats i sense puntuació final.
func MemoryKey(text string) string {
	t := strings.TrimSpace(text)
	t = strings.TrimPrefix(strings.TrimPrefix(t, "- "), "* ")
	if m := memoryCommentRe.FindStringIndex(t); m != nil {
		t = t[:m[0]]
	}
	t = memoryDateRe.ReplaceAllString(strings.TrimSpace(t), "")
	t = strings.ToLower(strings.Join(strings.Fields(t), " "))
	return strings.TrimRight(t, ".!;: ")
}
