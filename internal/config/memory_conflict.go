package config

import "strings"

// Contradiccions pendents: una nota nova que contradiu un record no el
// sobreescriu; queda al costat, marcada amb l'id del vell, fins que la
// persona tria (ResolveConflict, des de l'eina memory de l'agent).

// AddConflict desa rec com a proposta pendent que contradiu el record id.
// No canvia res del record vell.
func (d *MemoryDoc) AddConflict(rec Record, id string) SaveResult {
	old, ok := d.Find(id)
	for _, r := range d.Records {
		if r.Conflict == id && SameRecord(r.Text, rec.Text) {
			return SaveResult{Action: SavePending, Record: r, Previous: &old}
		}
	}
	ids := map[string]bool{}
	for _, r := range d.Records {
		ids[r.ID] = true
	}
	rec.ID = uniqueID(rec, ids)
	rec.Conflict = id
	if rec.Type == "" || rec.Type == TipusAltre {
		if ok {
			rec.Type = old.Type
		}
	}
	d.Records = append(d.Records, rec)
	res := SaveResult{Action: SavePending, Record: rec}
	if ok {
		res.Previous = &old
	}
	return res
}

// Maneres de resoldre una contradicció pendent.
const (
	KeepNew  = "new"  // el nou substitueix el vell
	KeepOld  = "old"  // el vell es queda i la proposta s'esborra
	KeepBoth = "both" // no es contradeien: tots dos es queden
)

// ResolveConflict tanca la proposta pendent id (o la del record vell id).
func (d *MemoryDoc) ResolveConflict(id, keep string) (Record, bool) {
	i := d.index(id)
	if i >= 0 && d.Records[i].Conflict == "" {
		// Ens han donat l'id del record vell: la proposta és la que el cita.
		i = -1
		for j, r := range d.Records {
			if r.Conflict == strings.TrimSpace(id) {
				i = j
				break
			}
		}
	}
	if i < 0 {
		return Record{}, false
	}
	pend := d.Records[i]
	oldIdx := d.index(pend.Conflict)
	t := today()
	switch keep {
	case KeepNew:
		if oldIdx >= 0 {
			old := d.Records[oldIdx]
			old.Text, old.Reviewed, old.Stale = pend.Text, t, false
			d.Records[oldIdx] = old
			d.Records = append(d.Records[:i], d.Records[i+1:]...)
			d.NewSince++
			return old, true
		}
		pend.Conflict, pend.Reviewed = "", t
		d.Records[i] = pend
		return pend, true
	case KeepOld:
		d.Records = append(d.Records[:i], d.Records[i+1:]...)
		if oldIdx > i {
			oldIdx--
		}
		if oldIdx >= 0 {
			d.Records[oldIdx].Reviewed = t
			return d.Records[oldIdx], true
		}
		return Record{}, true
	case KeepBoth:
		pend.Conflict, pend.Reviewed = "", t
		d.Records[i] = pend
		d.NewSince++
		return pend, true
	}
	return Record{}, false
}
