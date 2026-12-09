package gdocs

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"gregal/internal/ooxml"
)

func pngFile(t *testing.T) (string, []byte) {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "foto.png")
	if err := os.WriteFile(p, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p, b.Bytes()
}

// Un Word s'obre com a document de text: el títol de l'exportació no es
// repeteix, i les imatges van a la carpeta del document.
func TestImportDocx(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := obre(t)
	img, raw := pngFile(t)
	x := ooxml.NewDocx(ooxml.DocxOptions{Title: "Informe", Theme: ooxml.GetTheme("")})
	x.AppendMarkdown("## Resum\n\nText amb **negreta**.\n\n![](" + filepath.ToSlash(img) + ")")
	data, err := x.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.Import(`C:\Baixades\Informe.docx`, data, "", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	if d.Kind != KindDoc || d.Title != "Informe" || len(d.Blocks) != 3 {
		t.Fatalf("%+v", d)
	}
	if d.Blocks[0].MD != "## Resum" || d.Blocks[1].MD != "Text amb **negreta**." || d.Blocks[0].Author != AuthorUser || d.Blocks[0].Version != 1 {
		t.Fatalf("blocs: %+v", d.Blocks)
	}
	src := strings.TrimSuffix(strings.TrimPrefix(d.Blocks[2].MD, "![]("), ")")
	p, err := s.ImagePath(d.ID, src)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(p); err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("imatge %s: %v", src, err)
	}
	if l, _ := s.List(); len(l) != 1 || l[0].ID != d.ID {
		t.Fatalf("llista: %+v", l)
	}
}

func TestImportPptx(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := obre(t)
	p := ooxml.NewPptx(ooxml.GetTheme(""), "Pla")
	if _, err := p.BuildSlides(ooxml.DeckSpec{Slides: []ooxml.SlideSpec{
		{Layout: "title", Title: "Pla", Subtitle: "2027"},
		{Layout: "content", Title: "Fases", Bullets: []string{"Pilot", "Migració"}},
	}}); err != nil {
		t.Fatal(err)
	}
	data, err := p.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.Import("pla.pptx", data, "Pla nou", AuthorUser)
	if err != nil {
		t.Fatal(err)
	}
	if d.Kind != KindDeck || d.Title != "Pla nou" || len(d.Blocks) != 2 {
		t.Fatalf("%+v", d)
	}
	if sl := d.Blocks[0].Slide; sl.Layout != "title" || sl.Title != "Pla" || sl.Subtitle != "2027" {
		t.Fatalf("portada: %+v", sl)
	}
	if sl := d.Blocks[1].Slide; sl.Layout != "content" || sl.Body != "- Pilot\n- Migració" {
		t.Fatalf("contingut: %+v", sl)
	}
}

// Un Excel s'obre amb les fórmules, també les que no tenen valor desat, i
// el servidor les calcula.
func TestImportXlsx(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := obre(t)
	f := excelize.NewFile()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(f.SetSheetName("Sheet1", "Dades"))
	must(f.SetCellValue("Dades", "A1", 2))
	must(f.SetCellValue("Dades", "A2", 3))
	must(f.SetCellFormula("Dades", "A3", "A1*A2"))
	_, err := f.NewSheet("Resum")
	must(err)
	must(f.SetCellValue("Resum", "B1", "Total"))
	must(f.SetCellFormula("Resum", "B2", "Dades!A3+1"))
	buf, err := f.WriteToBuffer()
	must(err)
	d, err := s.Import("comptes.xlsx", buf.Bytes(), "", AuthorUser)
	must(err)
	if d.Kind != KindSheet || d.Title != "comptes" || len(d.Blocks) != 2 {
		t.Fatalf("%+v", d)
	}
	a, b := d.Blocks[0], d.Blocks[1]
	if a.Name != "Dades" || a.Cells["A1"] != "2" || a.Cells["A3"] != "=A1*A2" || a.Values["A3"] != "6" {
		t.Fatalf("Dades: %+v", a)
	}
	if b.Name != "Resum" || b.Cells["B1"] != "Total" || b.Cells["B2"] != "=Dades!A3+1" || b.Values["B2"] != "7" {
		t.Fatalf("Resum: %+v", b)
	}
}

func TestImportRefusaElQueNoEsOffice(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := obre(t)
	for _, c := range []struct{ name, data string }{{"notes.txt", "hola"}, {"fals.docx", "no és un zip"}, {"fals.xlsx", "tampoc"}} {
		if _, err := s.Import(c.name, []byte(c.data), "", AuthorUser); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if l, _ := s.List(); len(l) != 0 {
		t.Fatalf("ha quedat un document: %+v", l)
	}
}

// waitChange espera el següent canvi d'un document.
func waitChange(t *testing.T, ch <-chan Change) (Change, bool) {
	t.Helper()
	select {
	case c, ok := <-ch:
		return c, ok
	case <-time.After(2 * time.Second):
		t.Fatal("cap canvi")
		return Change{}, false
	}
}

func TestRename(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := obre(t)
	d, _ := s.Create("Pla", "# Pla\n\nText.", AuthorAgent)
	ch, stop := s.Watch(d.ID)
	defer stop()
	d2, err := s.Rename(d.ID, "  Pla definitiu ", AuthorUser)
	if err != nil || d2.Title != "Pla definitiu" || d2.Version != d.Version+1 {
		t.Fatalf("%+v %v", d2, err)
	}
	if c, _ := waitChange(t, ch); c.Op != "title" || c.Title != "Pla definitiu" || c.Version != d2.Version || c.Author != AuthorUser {
		t.Fatalf("canvi: %+v", c)
	}
	if _, err := s.Rename(d.ID, " ", AuthorUser); !errors.Is(err, ErrInvalid) {
		t.Fatalf("títol buit: %v", err)
	}
	if _, err := s.Rename("noexist", "x", AuthorUser); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no existeix: %v", err)
	}
}

// Una còpia té els mateixos blocs, el tema i les imatges, i és un document
// a part: canviar-la no toca l'original.
func TestDuplicate(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := obre(t)
	_, raw := pngFile(t)
	d, _ := s.Create("Pla", "# Pla\n\nText.", AuthorAgent)
	src, err := s.AddImage(d.ID, raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetTheme(d.ID, "Ocean", AuthorUser); err != nil {
		t.Fatal(err)
	}
	d, _ = s.Insert(d.ID, d.Blocks[1].ID, "![]("+src+")", AuthorUser)
	c, err := s.Duplicate(d.ID, "Còpia de Pla")
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == d.ID || c.Title != "Còpia de Pla" || c.Theme != "ocean" || c.Version != 1 || len(c.Blocks) != 3 || c.Blocks[2].MD != "![]("+src+")" || c.Blocks[2].Version != 1 {
		t.Fatalf("còpia: %+v", c)
	}
	p, _ := s.ImagePath(c.ID, src)
	if got, err := os.ReadFile(p); err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("la imatge no s'ha copiat: %v", err)
	}
	if _, err := s.Replace(c.ID, c.Blocks[1].ID, "Canviat.", AuthorUser, c.Version); err != nil {
		t.Fatal(err)
	}
	if o, _ := s.Get(d.ID); o.Blocks[1].MD != "Text." {
		t.Fatalf("l'original ha canviat: %+v", o.Blocks[1])
	}
	if c2, _ := s.Duplicate(d.ID, ""); c2.Title != "Pla (copy)" {
		t.Fatalf("títol per defecte: %q", c2.Title)
	}
	if _, err := s.Duplicate("noexist", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("no existeix: %v", err)
	}
}

// Esborrar treu el document de la llista i el deixa a la paperera; qui el
// mirava ho sap i el seu stream es tanca.
func TestRemove(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := obre(t)
	_, raw := pngFile(t)
	d, _ := s.Create("Pla", "Text.", AuthorAgent)
	if _, err := s.AddImage(d.ID, raw); err != nil {
		t.Fatal(err)
	}
	ch, stop := s.Watch(d.ID)
	defer stop()
	if err := s.Remove(d.ID, AuthorUser); err != nil {
		t.Fatal(err)
	}
	if c, ok := waitChange(t, ch); !ok || c.Op != "remove" || c.Author != AuthorUser {
		t.Fatalf("canvi: %+v %v", c, ok)
	}
	if _, ok := waitChange(t, ch); ok {
		t.Fatal("el stream no s'ha tancat")
	}
	if _, err := s.Get(d.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("encara hi és: %v", err)
	}
	if l, err := s.List(); err != nil || len(l) != 0 {
		t.Fatalf("llista: %+v %v", l, err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, d.ID)); !os.IsNotExist(err) {
		t.Fatalf("la carpeta d'imatges hi és: %v", err)
	}
	kept, _ := filepath.Glob(filepath.Join(s.Dir, "trash", d.ID+"-*", d.ID+".json"))
	if len(kept) != 1 {
		t.Fatalf("no és a la paperera: %v", kept)
	}
	if err := s.Remove(d.ID, AuthorUser); !errors.Is(err, ErrNotFound) {
		t.Fatalf("dos cops: %v", err)
	}
}
