package agent

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Revisió periòdica i comprovació de contradiccions de la memòria
// persistent (format a internal/config/memory_records.go).
//
// Revisió: després de cada torn que pot haver desat memòria, si
// config.MemoryReviewDue ho diu (mai revisada, N records nous o massa dies
// amb canvis), el model rep els records numerats i torna la llista
// revisada citant d'on surt cada record. Es fusionen duplicats, es
// classifiquen, es marquen obsolets (i els que ja ho eren s'esborren) i
// l'índex es reescriu. Mai no s'hi afegeix res que no surti d'un record.
//
// Contradiccions: abans de desar una nota automàtica, si hi ha records
// que parlen del mateix, el model diu si és el mateix (es renova), una
// actualització (es reescriu l'existent) o una contradicció (queda pendent
// i l'agent ho pregunta a la persona amb l'eina memory).

const memoryReviewSystem = `You review the persistent memory of a coding agent. Input: numbered records "N. [type] (created, reviewed) text"; records marked STALE were already flagged as stale in the previous review.
Return the reviewed list. Rules:
- Merge duplicates and near-duplicates into one record whose "from" lists all their numbers; when two records disagree, keep the newer one's content.
- Mark "stale": true for a record that is clearly outdated or contradicted by a newer record and that you are not merging; omit a record entirely only if it is empty, meaningless or a pure duplicate.
- Every other record must appear with its wording unchanged (you may shorten it to one line under 200 characters).
- Classify each record with one type: preferencia (how the user likes things done), context (who the user is, environment, project facts), decisio (decisions taken), convencio (code or project conventions), ordre (commands that work), parany (gotchas and pitfalls), altre.
- Never invent facts and never add a record that does not come from the input; every record cites at least one input number in "from", and each input number appears at most once.
Reply with exactly one JSON object: {"records":[{"from":[1,3],"type":"ordre","text":"...","stale":false}]}`

// ReviewedRecord és un record de la resposta de la revisió.
type ReviewedRecord struct {
	From  []int  `json:"from"`
	Type  string `json:"type"`
	Text  string `json:"text"`
	Stale bool   `json:"stale"`
}

// ReviewReport resumeix una revisió.
type ReviewReport struct {
	Path    string `json:"path"`
	Before  int    `json:"before"`
	After   int    `json:"after"`
	Merged  int    `json:"merged"`  // records absorbits per una fusió
	Stale   int    `json:"stale"`   // marcats com a obsolets ara
	Dropped int    `json:"dropped"` // esborrats (obsolets per segon cop o omesos)
}

func (r ReviewReport) String() string {
	return fmt.Sprintf("%d → %d records (merged %d, stale %d, dropped %d)", r.Before, r.After, r.Merged, r.Stale, r.Dropped)
}

// reviewInput són els records que entren a la revisió (no els pendents de
// confirmar: aquests només els resol la persona).
func reviewInput(d config.MemoryDoc) []config.Record {
	var in []config.Record
	for _, r := range d.Records {
		if r.Conflict == "" {
			in = append(in, r)
		}
	}
	return in
}

func reviewPrompt(in []config.Record) string {
	var b strings.Builder
	for i, r := range in {
		created := r.Created
		if created == "" {
			created = "?"
		}
		stale := ""
		if r.Stale {
			stale = " STALE"
		}
		fmt.Fprintf(&b, "%d. [%s] (%s, %s)%s %s\n", i+1, r.Type, created, r.Reviewed, stale, r.Text)
	}
	return b.String()
}

var errReviewTooDestructive = errors.New("memory review rejected: it would drop more than half of the records")

// reviewBuild és l'estat de construir el document revisat.
type reviewBuild struct {
	in         []config.Record
	used       []bool
	mergedInto map[string]string // id absorbit o esborrat → id que el conté ("" = esborrat)
	records    []config.Record
	rep        ReviewReport
	today      string
}

// sources són els números vàlids i encara no usats d'una entrada.
func (b *reviewBuild) sources(from []int) []int {
	var src []int
	for _, n := range from {
		if n >= 1 && n <= len(b.in) && !b.used[n-1] {
			b.used[n-1] = true
			src = append(src, n-1)
		}
	}
	return src
}

// add afegeix el record que surt d'una entrada de la revisió.
func (b *reviewBuild) add(o ReviewedRecord, src []int) {
	first := b.in[src[0]]
	rec := first
	if text := strings.Join(strings.Fields(o.Text), " "); text != "" && len([]rune(text)) <= 400 {
		rec.Text = text
	}
	if strings.TrimSpace(o.Type) != "" {
		rec.Type = config.NormalizeMemoryType(o.Type)
	}
	wasStale := true
	for _, i := range src {
		s := b.in[i]
		wasStale = wasStale && s.Stale
		if s.Created != "" && (rec.Created == "" || s.Created < rec.Created) {
			rec.Created = s.Created
		}
	}
	if o.Stale && wasStale {
		// Ja era obsolet a la revisió anterior: fora.
		for _, i := range src {
			b.mergedInto[b.in[i].ID] = ""
		}
		b.rep.Dropped += len(src)
		return
	}
	for _, i := range src[1:] {
		b.mergedInto[b.in[i].ID] = rec.ID
	}
	b.rep.Merged += len(src) - 1
	if o.Stale {
		b.rep.Stale++
	}
	rec.Stale, rec.Reviewed = o.Stale, b.today
	b.records = append(b.records, rec)
}

// ApplyReview construeix el document revisat a partir de la resposta del
// model. Valida-ho tot: números vàlids i usats un sol cop, textos d'una
// línia, cap record inventat. Una revisió que esborraria més de la meitat
// dels records (amb sis o més) es rebutja.
func ApplyReview(d config.MemoryDoc, out []ReviewedRecord) (config.MemoryDoc, ReviewReport, error) {
	in := reviewInput(d)
	b := &reviewBuild{in: in, used: make([]bool, len(in)), mergedInto: map[string]string{},
		rep: ReviewReport{Before: len(in)}, today: time.Now().Format("2006-01-02")}
	if len(in) == 0 {
		return d, b.rep, nil
	}
	if len(out) == 0 {
		return d, b.rep, errors.New("memory review returned no records")
	}
	for _, o := range out {
		if src := b.sources(o.From); len(src) > 0 {
			b.add(o, src)
		}
	}
	for i, u := range b.used {
		if !u {
			b.mergedInto[in[i].ID] = ""
			b.rep.Dropped++
		}
	}
	if len(in) >= 6 && b.rep.Dropped*2 > len(in) {
		return d, b.rep, errReviewTooDestructive
	}
	// Les propostes pendents segueixen el record que contradeien.
	for _, r := range d.Records {
		if r.Conflict == "" {
			continue
		}
		if to, ok := b.mergedInto[r.Conflict]; ok {
			r.Conflict = to // "" si el record vell ja no hi és: queda com a fet
		}
		b.records = append(b.records, r)
	}
	b.rep.After = len(b.records)
	return config.MemoryDoc{Preamble: d.Preamble, LastReview: b.today, Records: b.records}, b.rep, nil
}

// ReviewMemoryDoc demana la revisió al model i en torna el resultat. No
// escriu res.
func ReviewMemoryDoc(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, r config.Role, d config.MemoryDoc) (config.MemoryDoc, ReviewReport, error) {
	in := reviewInput(d)
	if len(in) == 0 {
		return d, ReviewReport{}, nil
	}
	msgs := []llm.Message{
		{Role: "system", Content: memoryReviewSystem},
		{Role: "user", Content: reviewPrompt(in)},
	}
	out, err := sideCallLateral(ctx, client, cfg, p, r, msgs)
	if err != nil {
		return d, ReviewReport{}, err
	}
	var parsed struct {
		Records []ReviewedRecord `json:"records"`
	}
	if err := sideJSON(out, &parsed); err != nil {
		return d, ReviewReport{}, err
	}
	return ApplyReview(d, parsed.Records)
}

var errMemoryChanged = errors.New("the memory changed during the review; it will be reviewed next time")

// ReviewMemoryFile revisa el fitxer si toca (o sempre, amb force) i
// l'escriu. Abans d'escriure en deixa una còpia a <fitxer>.bak, i no
// escriu res si el fitxer ha canviat mentre el model hi pensava.
func ReviewMemoryFile(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, r config.Role, path string, force bool) (ReviewReport, bool, error) {
	if strings.TrimSpace(path) == "" {
		return ReviewReport{}, false, nil
	}
	var mc config.MemoryCfg
	if cfg != nil {
		mc = cfg.Memory
	}
	hash := config.MemoryFileHash(path)
	d := config.LoadMemoryDoc(path)
	if !force && !config.MemoryReviewDue(d, mc, time.Now()) {
		return ReviewReport{}, false, nil
	}
	next, rep, err := ReviewMemoryDoc(ctx, client, cfg, p, r, d)
	rep.Path = path
	if err != nil {
		return rep, false, err
	}
	err = config.UpdateMemoryFile(path, func(cur *config.MemoryDoc) error {
		if config.MemoryFileHash(path) != hash {
			return errMemoryChanged
		}
		if raw, err := os.ReadFile(path); err == nil {
			_ = os.WriteFile(path+".bak", raw, 0o600)
		}
		*cur = next
		return nil
	})
	if err != nil {
		return rep, false, err
	}
	return rep, true, nil
}

// MaybeReviewMemory és el disparador de després d'un torn: revisa cada
// fitxer que ho necessiti i ho registra al log. Mai no falla cap torn.
func MaybeReviewMemory(ctx context.Context, client *llm.Client, cfg *config.Config, p config.Provider, r config.Role, paths ...string) []ReviewReport {
	var done []ReviewReport
	for _, path := range paths {
		rep, ok, err := ReviewMemoryFile(ctx, client, cfg, p, r, path, false)
		switch {
		case err != nil:
			log.Printf("memory review %s: %s", path, err)
		case ok:
			log.Printf("memory review %s: %s", path, rep)
			done = append(done, rep)
		}
	}
	return done
}
