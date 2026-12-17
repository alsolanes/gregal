package gdocs

import "testing"

// Restaurar una versió no ha de llençar el que hi havia: abans es desa com
// una versió més, i una segona restauració del mateix contingut no la duplica.
func TestRestoreKeepsCurrentContent(t *testing.T) {
	st := obre(t)
	first, err := st.Create("Full", "Inici", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := st.SaveRevision(first.ID, "Esborrany", 1)
	if err != nil {
		t.Fatal(err)
	}
	d, err := st.Replace(first.ID, first.Blocks[0].ID, "Text final", AuthorUser, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.RestoreRevision(d.ID, rev.ID, d.Version, "Abans de restaurar"); err != nil {
		t.Fatal(err)
	}
	items, err := st.Revisions(d.ID)
	if err != nil || len(items) != 2 {
		t.Fatalf("versions: %d %v", len(items), err)
	}
	var kept Revision
	for _, it := range items {
		if it.Label == "Abans de restaurar" {
			kept = it
		}
	}
	old, err := st.RevisionDoc(d.ID, kept.ID)
	if err != nil || old.Markdown() != d.Markdown() {
		t.Fatalf("la versió desada no és el contingut d'abans: %v", err)
	}
	now, _ := st.Get(d.ID)
	if _, err = st.RestoreRevision(d.ID, kept.ID, now.Version, "Abans de restaurar"); err != nil {
		t.Fatal(err)
	}
	if items, _ = st.Revisions(d.ID); len(items) != 3 {
		t.Fatalf("versions després de la segona restauració: %d", len(items))
	}
}
