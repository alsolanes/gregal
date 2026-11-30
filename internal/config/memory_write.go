package config

import (
	"strings"
	"time"
)

// Accions possibles en desar un record.
const (
	SaveAdded     = "added"     // record nou
	SaveRefreshed = "refreshed" // ja hi era igual: només es renova la data de revisió
	SaveUpdated   = "updated"   // substitueix el text d'un record existent
	SavePending   = "pending"   // contradiu un record: queda pendent de confirmar
)

// SaveResult diu què ha passat en desar.
type SaveResult struct {
	Action string `json:"action"`
	Record Record `json:"record"`
	// Previous és el record que s'ha renovat, actualitzat o contradit.
	Previous *Record `json:"previous,omitempty"`
}

func today() string { return time.Now().Format(memoryDateLayout) }

// NewRecord prepara un record nou d'avui.
func NewRecord(typ, text string) Record {
	t := today()
	text = oneLine(text)
	return Record{ID: recordID(t, text), Type: NormalizeMemoryType(typ), Text: text, Created: t, Reviewed: t}
}

// AddRecord desa un record nou amb la comprovació determinista: si ja hi ha
// el mateix record (dit igual o gairebé), en renova la data de revisió i
// torna SaveRefreshed; si el nou el conté i el detalla, n'actualitza el text
// (SaveUpdated). Altrament l'afegeix. Els semblants però diferents no es
// toquen aquí: la decisió d'actualitzar o preguntar és de qui crida.
func (d *MemoryDoc) AddRecord(rec Record) SaveResult {
	if rec.Type == "" {
		rec.Type = TipusAltre
	}
	for i, r := range d.Records {
		if !r.Active() || !SameRecord(r.Text, rec.Text) {
			continue
		}
		prev := r
		r.Reviewed = today()
		action := SaveRefreshed
		// El nou diu més (és més llarg i no és només la mateixa clau): el
		// text nou substitueix el vell.
		if MemoryKey(rec.Text) != MemoryKey(r.Text) && len([]rune(rec.Text)) > len([]rune(r.Text)) {
			r.Text = rec.Text
			action = SaveUpdated
			d.NewSince++
		}
		if r.Type == TipusAltre && rec.Type != TipusAltre {
			r.Type = rec.Type
		}
		d.Records[i] = r
		return SaveResult{Action: action, Record: r, Previous: &prev}
	}
	ids := map[string]bool{}
	for _, r := range d.Records {
		ids[r.ID] = true
	}
	rec.ID = uniqueID(rec, ids)
	d.Records = append(d.Records, rec)
	d.NewSince++
	return SaveResult{Action: SaveAdded, Record: rec}
}

// UpdateRecord substitueix el text (i, si n'hi ha, el tipus) d'un record
// existent: el record és el mateix, amb la data de creació de sempre i la
// de revisió d'avui.
func (d *MemoryDoc) UpdateRecord(id, typ, text string) (SaveResult, bool) {
	i := d.index(id)
	text = oneLine(text)
	if i < 0 || text == "" {
		return SaveResult{}, false
	}
	prev := d.Records[i]
	r := prev
	r.Text = text
	if typ != "" {
		r.Type = NormalizeMemoryType(typ)
	}
	r.Reviewed = today()
	r.Stale = false
	d.Records[i] = r
	d.NewSince++
	return SaveResult{Action: SaveUpdated, Record: r, Previous: &prev}, true
}

// RemoveRecord esborra el record amb aquest id. Una proposta pendent que
// el contradeia ja no té res a contradir: passa a ser un fet.
func (d *MemoryDoc) RemoveRecord(id string) bool {
	i := d.index(id)
	if i < 0 {
		return false
	}
	keep := d.Records[:0]
	for _, r := range d.Records {
		if r.ID == id {
			continue
		}
		if r.Conflict == id {
			r.Conflict, r.Reviewed = "", today()
		}
		keep = append(keep, r)
	}
	d.Records = keep
	return true
}

// RemoveRecords esborra els records el text dels quals conté term (mai les
// línies lliures del principi) i torna quants.
func (d *MemoryDoc) RemoveRecords(term string) int {
	term = strings.ToLower(strings.TrimSpace(term))
	if term == "" {
		return 0
	}
	keep := d.Records[:0]
	n := 0
	for _, r := range d.Records {
		if strings.Contains(strings.ToLower(r.Line()), term) {
			n++
			continue
		}
		keep = append(keep, r)
	}
	d.Records = keep
	return n
}

// Refresh renova la data de revisió d'un record (s'ha confirmat que
// continua sent cert).
func (d *MemoryDoc) Refresh(id string) (Record, bool) {
	i := d.index(id)
	if i < 0 {
		return Record{}, false
	}
	d.Records[i].Reviewed = today()
	return d.Records[i], true
}
