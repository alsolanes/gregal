package gdocs

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestRecoverFullDocument(t *testing.T) {
	st := obre(t)
	d, e := st.Create("Agenda", "Pla anterior", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	_, img := pngFile(t)
	src, e := st.AddImage(d.ID, img)
	if e != nil {
		t.Fatal(e)
	}
	rev, e := st.SaveRevision(d.ID, "Primera", 1)
	if e != nil {
		t.Fatal(e)
	}
	old := d.Blocks[0]
	if _, e = st.Annotate(d.ID, CommentEdit{Op: "add", Text: "Confirmem?", Block: old.ID}); e != nil {
		t.Fatal(e)
	}
	if e = st.RemoveAt(d.ID, AuthorUser, 2); !errors.Is(e, ErrNewerVersion) {
		t.Fatal(e)
	}
	if e = st.RemoveAt(d.ID, AuthorUser, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = st.Get(d.ID); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	bin, e := st.Trash()
	if e != nil || len(bin) != 1 || bin[0].ID != d.ID || bin[0].Removed.IsZero() {
		t.Fatal(bin, e)
	}
	key := bin[0].Key
	for _, unsafe := range []string{"", d.ID, "../" + key, key + ".json", key + "/../" + key, strings.ToUpper(key)} {
		if _, e = st.RestoreRemoved(unsafe); !errors.Is(e, ErrNotFound) {
			t.Errorf("accepted %q", unsafe)
		}
	}
	// A different project can neither list nor recover this entry.
	other := obre(t)
	if files, e := other.Trash(); e != nil || len(files) != 0 {
		t.Fatal(files, e)
	}
	if _, e = other.RestoreRemoved(key); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	restored, e := st.RestoreRemoved(key)
	if e != nil || restored.ID != d.ID || restored.Version != 3 || restored.Updated.Before(d.Updated) {
		t.Fatal(restored, e)
	}
	again, e := st.Get(d.ID)
	if e != nil || again.Markdown() != d.Markdown() || again.Blocks[0].ID != old.ID || again.Blocks[0].Version != 3 {
		t.Fatal(again, e)
	}
	if _, e = st.RestoreRemoved(key); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	if _, e = st.Replace(d.ID, old.ID, "stale", AuthorUser, old.Version); e == nil {
		t.Fatal("expected a stale block conflict")
	}
	if c, e := st.Comments(d.ID); e != nil || len(c) != 1 || c[0].Text != "Confirmem?" || c[0].Block != old.ID {
		t.Fatal(c, e)
	}
	if versions, e := st.Revisions(d.ID); e != nil || len(versions) != 1 || versions[0] != rev {
		t.Fatal(versions, e)
	}
	image, e := st.ImagePath(d.ID, src)
	if e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(image)
	if e != nil || !bytes.Equal(img, data) {
		t.Fatal("lost attachment", e)
	}
	if e = st.Remove(d.ID, AuthorUser); e != nil {
		t.Fatal(e)
	}
	bin, e = st.Trash()
	if e != nil || len(bin) != 1 || bin[0].Key == key {
		t.Fatal(bin, e)
	}
}

func TestTrashExistingNamesAndLegacyKey(t *testing.T) {
	st := obre(t)
	d, _ := st.Create("Mar", "Text", AuthorUser)
	if e := st.Remove(d.ID, AuthorUser); e != nil {
		t.Fatal(e)
	}
	bin, e := st.Trash()
	if e != nil || len(bin) != 1 {
		t.Fatal(bin, e)
	}
	key := bin[0].Key
	legacy := key[:len(key)-9]
	dir := filepath.Join(st.Dir, "trash")
	if e = os.Rename(filepath.Join(dir, key), filepath.Join(dir, legacy)); e != nil {
		t.Fatal(e)
	}
	if e = os.Mkdir(filepath.Join(st.Dir, d.ID), 0700); e != nil {
		t.Fatal(e)
	}
	if _, e = st.RestoreRemoved(legacy); !errors.Is(e, ErrNewerVersion) {
		t.Fatal("existing directory replaced", e)
	}
	if e = os.Remove(filepath.Join(st.Dir, d.ID)); e != nil {
		t.Fatal(e)
	}
	if e = st.write(d); e != nil {
		t.Fatal(e)
	}
	if _, e = st.RestoreRemoved(legacy); !errors.Is(e, ErrNewerVersion) {
		t.Fatal("existing file replaced", e)
	}
	path, _ := st.path(d.ID)
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if _, e = st.RestoreRemoved(legacy); e != nil {
		t.Fatal("older entry", e)
	}
}

func TestTrashRejectsLinks(t *testing.T) {
	st := obre(t)
	d, _ := st.Create("Nou", "Text", AuthorUser)
	link := filepath.Join(st.Dir, "trash")
	if e := os.Symlink(t.TempDir(), link); e != nil {
		t.Fatal("cannot create trash symlink", e)
	}
	if e := st.Remove(d.ID, AuthorUser); e == nil {
		t.Fatal("trash linked elsewhere")
	}
	if _, e := st.Get(d.ID); e != nil {
		t.Fatal("document lost", e)
	}
	if e := os.Remove(link); e != nil {
		t.Fatal(e)
	}
	if e := st.Remove(d.ID, AuthorUser); e != nil {
		t.Fatal(e)
	}
	bin, _ := st.Trash()
	if e := os.Symlink(t.TempDir(), filepath.Join(link, bin[0].Key, d.ID)); e != nil {
		t.Fatal(e)
	}
	if _, e := st.RestoreRemoved(bin[0].Key); e == nil {
		t.Fatal("restored a symlink")
	}
}

func TestLibraryFoldersAndFavorites(t *testing.T) {
	st := obre(t)
	a, _ := st.Create("Text", "Test", AuthorUser)
	b, _ := st.CreateDeck("Demo")
	ids := []string{a.ID, b.ID}
	base := 0
	c, e := st.Organize("a", OrganizeRequest{Op: "create", Base: &base, Name: " Mercats ", IDs: ids})
	if e != nil || c.Revision != 1 || len(c.Folders) != 1 || c.Folders[0].Name != "Mercats" {
		t.Fatal(c, e)
	}
	if other, e := st.Catalog("b"); e != nil || len(other.Folders) != 0 || len(other.Files) != 0 {
		t.Fatal(other, e)
	}
	star := true
	if _, e = st.Organize("a", OrganizeRequest{Op: "star", Base: &base, Starred: &star, IDs: ids}); !errors.Is(e, ErrNewerVersion) {
		t.Fatal("stale edit", e)
	}
	base = 1
	id := c.Folders[0].ID
	for _, q := range []OrganizeRequest{{Op: "create", Name: "mercats"}, {Op: "create", Name: strings.Repeat("x", 73)}, {Op: "create", Name: "a\nb"}, {Op: "star", IDs: ids}, {Op: "star", IDs: []string{a.ID, "bad"}, Starred: &star}, {Op: "move", Folder: "missing", IDs: ids}, {Op: "move", Folder: id, IDs: []string{"../bad"}}, {Op: "remove", Folder: id, IDs: ids}} {
		q.Base = &base
		if _, e = st.Organize("a", q); e == nil {
			t.Fatal("invalid request", q)
		}
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := st.Organize("a", OrganizeRequest{Op: "star", Base: &base, Starred: &star, IDs: ids})
			results <- e
		}()
	}
	wg.Wait()
	close(results)
	ok := 0
	for e := range results {
		if e == nil {
			ok++
		} else if !errors.Is(e, ErrNewerVersion) {
			t.Error(e)
		}
	}
	if ok != 1 {
		t.Fatal(ok)
	}
	base = 2
	c, e = st.Organize("a", OrganizeRequest{Op: "move", Base: &base, IDs: []string{a.ID}})
	if e != nil || !c.Files[a.ID].Starred || c.Files[a.ID].Folder != "" || c.Files[b.ID].Folder != id {
		t.Fatal(c, e)
	}
	base = 3
	c, e = st.Organize("a", OrganizeRequest{Op: "remove", Base: &base, Folder: id})
	if e != nil || len(c.Folders) != 0 || !c.Files[b.ID].Starred || c.Files[b.ID].Folder != "" {
		t.Fatal(c, e)
	}
	if d, e := st.Get(a.ID); e != nil || d.Version != a.Version || d.Markdown() != a.Markdown() {
		t.Fatal(d, e)
	}
	if rows, e := st.Summaries(); e != nil || len(rows) != 2 {
		t.Fatal(rows, e)
	}
}
