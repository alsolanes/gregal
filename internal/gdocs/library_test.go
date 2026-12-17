package gdocs

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEditTextTransaction(t *testing.T) {
	st := obre(t)
	d, err := st.Create("Pla", "Primer\n\nSegon\n\nTercer", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	a, b, c := d.Blocks[0], d.Blocks[1], d.Blocks[2]
	edits := []TextEdit{
		{Op: "replace", Block: a.ID, MD: "A", Base: 1},
		{Op: "insert", After: a.ID, MD: "B", Key: "tmp:1"},
		{Op: "insert", After: a.ID, MD: "C", Key: "tmp:2"},
		{Op: "delete", Block: b.ID, Base: 1},
	}
	if _, err = st.Replace(d.ID, b.ID, "Modificat", AuthorAgent, 1); err != nil {
		t.Fatal(err)
	}
	if _, _, err = st.EditText(d.ID, edits); err == nil {
		t.Fatal("missing conflict")
	}
	got, err := st.Get(d.ID)
	if err != nil || got.Version != 2 || got.Markdown() != "Primer\n\nModificat\n\nTercer" {
		t.Fatalf("partial edit %+v %v", got, err)
	}
	edits[3].Base = 2
	if _, err = st.Replace(d.ID, c.ID, "Final", AuthorAgent, 1); err != nil {
		t.Fatal(err)
	}
	v, ack, err := st.EditText(d.ID, edits)
	if err != nil || v != 4 || len(ack) != 2 || ack[1].Key != "tmp:2" {
		t.Fatalf("%v %v %v", v, ack, err)
	}
	got, err = st.Get(d.ID)
	if err != nil || got.Markdown() != "A\n\nB\n\nC\n\nFinal" || got.Blocks[2].ID != ack[1].ID || got.Blocks[3].Version != 3 || len(got.Deleted) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	if _, _, err = st.EditText(d.ID, []TextEdit{edits[3]}); err == nil {
		t.Fatal("deleted block reappeared")
	}
	for _, op := range []TextEdit{{Op: "bad", Block: a.ID, Base: 4}, {Op: "insert", After: "absent", Key: "new", MD: "ok"}, {Op: "insert", MD: "ok"}, {Op: "replace", Block: a.ID, Base: 4, MD: ""}} {
		if _, _, err = st.EditText(d.ID, []TextEdit{op}); err == nil {
			t.Fatalf("accepted %v", op)
		}
	}
}

func TestLargePasteOneEvent(t *testing.T) {
	st := obre(t)
	initial, e := st.Create("Acta", "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	doc, stream, stop, e := st.ReadAndWatch(initial.ID)
	if e != nil {
		t.Fatal(e)
	}
	defer stop()
	edits := make([]TextEdit, 240)
	for i := range edits {
		edits[i] = TextEdit{Op: "insert", Key: fmt.Sprint(i), MD: fmt.Sprintf("Paràgraf %d", i)}
	}
	_, _, e = st.EditText(doc.ID, edits)
	if e != nil {
		t.Fatal(e)
	}
	select {
	case change := <-stream:
		if change.Op != "batch" || len(change.Batch) != len(edits) || change.Batch[2].After != change.Batch[1].Block.ID {
			t.Fatalf("batch invalid %s %d", change.Op, len(change.Batch))
		}
	case <-time.After(time.Second):
		t.Fatal("missing change")
	}
}

func TestLibrarySummariesAndRevisions(t *testing.T) {
	st := obre(t)
	first, err := st.Create("Full", "Inici\n\n"+strings.Repeat("text", 3000), AuthorUser)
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
	if _, err = st.SaveRevision(d.ID, "stale", 1); !errors.Is(err, ErrNewerVersion) {
		t.Fatalf("save: %v", err)
	}
	if _, err = st.RestoreRevision(d.ID, rev.ID, 1, ""); !errors.Is(err, ErrNewerVersion) {
		t.Fatalf("restore: %v", err)
	}
	saved, err := st.Revisions(d.ID)
	if err != nil || len(saved) != 1 || saved[0] != rev {
		t.Fatal(saved, err)
	}
	restored, err := st.RestoreRevision(d.ID, rev.ID, d.Version, "")
	if err != nil || restored.Version != 3 || restored.Markdown() != first.Markdown() {
		t.Fatalf("restore %d %v", restored.Version, err)
	}
	other, err := st.Duplicate(first.ID, strings.Repeat("x", 7000))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = st.RevisionDoc(other.ID, rev.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-document revision %v", err)
	}
	items, e := st.Summaries()
	if e != nil || len(items) != 2 || items[0].ID != other.ID || items[1].Version != 3 || items[0].Title != other.Title {
		t.Fatalf("summaries %v", e)
	}
	raw, _ := json.MarshalIndent(restored, "", "  ")
	if e = os.WriteFile(filepath.Join(st.Dir, d.ID+".json"), raw, 0600); e != nil {
		t.Fatal(e)
	}
	items, e = st.Summaries()
	if e != nil || len(items) != 2 || items[1].Version != 3 {
		t.Fatalf("legacy summaries %v", e)
	}
	if err = st.DropRevision(d.ID, "../../outside"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revision path %v", err)
	}
	if err = st.DropRevision(d.ID, rev.ID); err != nil {
		t.Fatal(err)
	}
	if items, err := st.Revisions(d.ID); err != nil || len(items) != 0 {
		t.Fatal("failed to remove one revision")
	}
}

func TestCommentsSeparateFromText(t *testing.T) {
	st := obre(t)
	d, e := st.Create("Pla", "Proposta", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = st.Annotate(d.ID, CommentEdit{Op: "add", Block: "other", Text: "bad"}); !errors.Is(e, ErrBlockNotFound) {
		t.Fatal(e)
	}
	if _, e = st.Annotate(d.ID, CommentEdit{Op: "add", Text: " "}); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	items, e := st.Annotate(d.ID, CommentEdit{Op: "add", Text: "  Data?  ", Quote: "Proposta", Block: d.Blocks[0].ID})
	if e != nil || len(items) != 1 || items[0].Text != "Data?" {
		t.Fatal(items, e)
	}
	id := items[0].ID
	for _, op := range []string{"resolve", "reopen"} {
		got, e := st.Annotate(d.ID, CommentEdit{Op: op, ID: id})
		if e != nil || len(got) != 1 || got[0].Resolved != (op == "resolve") {
			t.Fatal(got, e)
		}
	}
	cur, e := st.Get(d.ID)
	if e != nil || cur.Version != 1 {
		t.Fatal("comment rewrote document")
	}
	if _, e = st.Annotate(d.ID, CommentEdit{Op: "delete", ID: id}); e != nil {
		t.Fatal(e)
	}
	if comments, e := st.Comments(d.ID); e != nil || len(comments) > 0 {
		t.Fatal(comments, e)
	}
	if e = st.Remove(d.ID, AuthorUser); e != nil {
		t.Fatal(e)
	}
	if _, e = st.Comments(d.ID); !errors.Is(e, ErrNotFound) {
		t.Fatal("comments visible in trash")
	}
}

func TestMoveVersioned(t *testing.T) {
	st := obre(t)
	d, e := st.CreateSheet("Dades", "Primer", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	b := d.Blocks[0].ID
	d, e = st.InsertSheet(d.ID, b, "Segon", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	stream, stop := st.Watch(d.ID)
	defer stop()
	if _, e = st.MoveBlock(d.ID, b, d.Blocks[1].ID, 1); !errors.Is(e, ErrNewerVersion) {
		t.Fatal("stale move")
	}
	d, e = st.MoveBlock(d.ID, b, d.Blocks[1].ID, 2)
	if e != nil || d.Blocks[1].ID != b {
		t.Fatal(d, e)
	}
	if len(stream) != 2 {
		t.Fatalf("missing permutation %d", len(stream))
	}
	<-stream
	if v := <-stream; v.Op != "order" || len(v.Order) != 2 || v.Order[1] != b {
		t.Fatal(v)
	}
}
