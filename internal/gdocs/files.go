package gdocs

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"gregal/internal/ooxml"
)

// Les operacions del menú «Fitxer» de Gregal Docs: obrir un fitxer
// d'Office com a document viu, duplicar, canviar el nom i esborrar.

// MaxImport és la mida més gran d'un fitxer d'Office que s'importa.
const MaxImport = 50 << 20

// importKinds és el tipus de document viu de cada extensió que s'importa.
var importKinds = map[string]string{
	".docx": KindDoc, ".docm": KindDoc, ".dotx": KindDoc, ".dotm": KindDoc,
	".pptx": KindDeck, ".pptm": KindDeck, ".potx": KindDeck, ".potm": KindDeck,
	".xlsx": KindSheet, ".xlsm": KindSheet, ".xltx": KindSheet, ".xltm": KindSheet,
}

// Import fa un document viu d'un fitxer d'Office: un Word es torna un
// document de text (els seus blocs de markdown), un PowerPoint una
// presentació (una diapositiva per bloc) i un Excel un full de càlcul (un
// bloc per full, amb les fórmules). Les imatges van a la carpeta del
// document. title buit = el nom del fitxer sense l'extensió. Tot el
// document és de author.
func (s *Store) Import(filename string, data []byte, title, author string) (Doc, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	kind, ok := importKinds[ext]
	if !ok {
		return Doc{}, invalid{fmt.Errorf("file %q: only Word (.docx), PowerPoint (.pptx) or Excel (.xlsx) files can be opened", filename)}
	}
	if strings.TrimSpace(title) == "" {
		title = strings.TrimSuffix(filepath.Base(strings.ReplaceAll(filename, `\`, "/")), filepath.Ext(filename))
	}
	if strings.TrimSpace(title) == "" {
		title = "Imported"
	}
	id := newID(12)
	// Les imatges entren a la carpeta del document abans que el document:
	// si no se'n pot fer el document, la carpeta se'n va.
	images := func(raw []byte) string {
		p, err := s.saveImage(id, raw)
		if err != nil {
			return ""
		}
		return p
	}
	var mk func(at time.Time) []Block
	switch kind {
	case KindSheet:
		sheets, err := readWorkbook(data)
		if err != nil {
			return Doc{}, err
		}
		mk = func(at time.Time) []Block {
			for i := range sheets {
				sheets[i].ID, sheets[i].Version, sheets[i].Since, sheets[i].Author, sheets[i].Updated = newID(8), 1, 1, author, at
			}
			return sheets
		}
	default:
		pk, err := ooxml.OpenBytes(data)
		if err != nil {
			return Doc{}, invalid{fmt.Errorf("file %q is not a valid Office file: %v", filename, err)}
		}
		if kind == KindDoc {
			md, err := ooxml.DocxMarkdown(pk, images)
			if err != nil {
				return Doc{}, invalid{fmt.Errorf("file %q: %v", filename, err)}
			}
			// El títol que l'exportació posa al principi del Word és el
			// del document: no es repeteix com a primer bloc.
			if first, rest, _ := strings.Cut(md, "\n\n"); strings.TrimSpace(strings.TrimPrefix(first, "# ")) == strings.TrimSpace(title) && strings.HasPrefix(first, "# ") {
				md = rest
			}
			mk = func(at time.Time) []Block { return blocks(md, author, 1, at) }
			break
		}
		slides, err := ooxml.PptxSlides(pk, images)
		if err != nil {
			return Doc{}, invalid{fmt.Errorf("file %q: %v", filename, err)}
		}
		for i := range slides {
			// Un layout de plantilla que el constructor no coneix es torna
			// contingut, i una caixa o un gràfic que no passen, fora.
			if !ooxml.SlideLayout(slides[i].Layout) {
				slides[i].Layout = "content"
			}
			if checkSlide(slides[i]) != nil {
				slides[i].Chart, slides[i].Boxes = nil, nil
			}
		}
		mk = func(at time.Time) []Block {
			out := []Block{}
			for i := range slides {
				out = append(out, Block{ID: newID(8), Slide: &slides[i], Version: 1, Since: 1, Author: author, Updated: at})
			}
			return out
		}
	}
	d, err := s.createWithID(id, title, kind, "", mk)
	if err != nil {
		_ = os.RemoveAll(filepath.Join(s.Dir, id))
	}
	return d, err
}

// saveImage desa una imatge a la carpeta del document id, que encara pot
// no existir (un document que s'importa). Només PNG, JPEG o GIF.
func (s *Store) saveImage(id string, data []byte) (string, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", invalid{errors.New("image: only PNG, JPEG or GIF images")}
	}
	dir := filepath.Join(s.Dir, id, "images")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := newID(16) + "." + format
	return "images/" + name, os.WriteFile(filepath.Join(dir, name), data, 0o600)
}

// readWorkbook llegeix els fulls d'un Excel: l'entrada de cada cel·la (la
// fórmula amb =, o el valor tal com és desat, sense format) i el nom.
func readWorkbook(data []byte) ([]Block, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, invalid{fmt.Errorf("not a valid Excel file: %v", err)}
	}
	defer func() { _ = f.Close() }()
	var out []Block
	raw := excelize.Options{RawCellValue: true}
	for _, name := range f.GetSheetList() {
		rows, err := f.GetRows(name, raw)
		if err != nil {
			continue // un full de gràfic no té cel·les
		}
		cells := map[string]string{}
		put := func(cell, in string) error {
			if strings.TrimSpace(in) == "" {
				return nil
			}
			if len(cells) >= maxSheetCells {
				return invalid{fmt.Errorf("sheet %q has more than %d cells", name, maxSheetCells)}
			}
			if len(in) > maxValue {
				in = strings.ToValidUTF8(in[:maxValue], "")
			}
			cells[cell] = in
			return nil
		}
		for r, row := range rows {
			for c, v := range row {
				cell, err := excelize.CoordinatesToCellName(c+1, r+1)
				if err != nil {
					return nil, err
				}
				if err := put(cell, v); err != nil {
					return nil, err
				}
			}
		}
		// Les fórmules, també les que no tenen valor desat (GetRows en dona
		// la cel·la buida). L'àrea: la de les files i columnes que excelize
		// llegeix i la dimensió desada, que no sempre està al dia.
		r1, c1 := len(rows), 0
		for _, row := range rows {
			c1 = max(c1, len(row))
		}
		if cols, err := f.GetCols(name); err == nil {
			c1 = max(c1, len(cols))
		}
		dim, _ := f.GetSheetDimension(name)
		if _, _, dc, dr, ok := dimension(dim); ok {
			c1, r1 = max(c1, dc), max(r1, dr)
		}
		if c1*r1 <= 20*maxSheetCells {
			for r := 1; r <= r1; r++ {
				for c := 1; c <= c1; c++ {
					cell, _ := excelize.CoordinatesToCellName(c, r)
					fm, err := f.GetCellFormula(name, cell)
					if err != nil || strings.TrimSpace(fm) == "" {
						continue
					}
					in := "=" + strings.TrimPrefix(fm, "=")
					if checkFormula(in) != nil {
						continue // un rang massa gran per calcular: es queda el valor
					}
					delete(cells, cell)
					if err := put(cell, in); err != nil {
						return nil, err
					}
				}
			}
		}
		out = append(out, Block{Name: name, Cells: cells})
	}
	if len(out) == 0 {
		return nil, invalid{errors.New("the Excel file has no worksheets")}
	}
	return out, nil
}

// dimension llegeix una àrea com A1:D20 (o una sola cel·la).
func dimension(ref string) (c0, r0, c1, r1 int, ok bool) {
	a, b, found := strings.Cut(ref, ":")
	if !found {
		b = a
	}
	c0, r0, err0 := excelize.CellNameToCoordinates(a)
	c1, r1, err1 := excelize.CellNameToCoordinates(b)
	if err0 != nil || err1 != nil {
		return 0, 0, 0, 0, false
	}
	return min(c0, c1), min(r0, r1), max(c0, c1), max(r0, r1), true
}

// Rename canvia el títol del document. Qui el mira rep un canvi «title»
// sense bloc.
func (s *Store) Rename(id, title, author string) (Doc, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Doc{}, invalid{errors.New("title required")}
	}
	defer s.lock()()
	d, err := s.read(id)
	if err != nil {
		return d, err
	}
	if d.Title == title {
		return d, nil
	}
	d.Title = title
	d.Version++
	d.Updated = time.Now().UTC()
	if err := s.write(d); err != nil {
		return d, err
	}
	s.notify(id, []Change{{Op: "title", Title: title, Version: d.Version, Author: author}})
	return d, nil
}

// Duplicate fa una còpia del document amb un altre id i el títol title
// (buit = «<títol> (copy)»): els mateixos blocs, el tema i les imatges, i
// la història comença de nou (versió 1, sense làpides).
func (s *Store) Duplicate(id, title string) (Doc, error) {
	src, err := s.Get(id)
	if err != nil {
		return src, err
	}
	if strings.TrimSpace(title) == "" {
		title = src.Title + " (copy)"
	}
	nou := newID(12)
	if err := copyDir(filepath.Join(s.Dir, id, "images"), filepath.Join(s.Dir, nou, "images")); err != nil {
		_ = os.RemoveAll(filepath.Join(s.Dir, nou))
		return Doc{}, err
	}
	d, err := s.createWithID(nou, title, src.Kind, src.Theme, func(at time.Time) []Block {
		out := make([]Block, len(src.Blocks))
		for i, b := range src.Blocks {
			b.Version, b.Since, b.Updated = 1, 1, at
			out[i] = b
		}
		return out
	})
	if err != nil {
		_ = os.RemoveAll(filepath.Join(s.Dir, nou))
	}
	return d, err
}

// copyDir copia els fitxers d'una carpeta (no les subcarpetes); una
// carpeta que no hi és no té res a copiar.
func copyDir(from, to string) error {
	ents, err := os.ReadDir(from)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := os.MkdirAll(to, 0o700); err != nil {
		return err
	}
	for _, e := range ents {
		if !e.Type().IsRegular() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(from, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(to, e.Name()), raw, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// Remove treu el document de la llista: el document i les seves imatges
// van a la paperera de la carpeta (trash/), que List no llegeix, per si de
// cas. Qui el mira rep un canvi «remove» i el seu stream es tanca.
func (s *Store) Remove(id, author string) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	defer s.lock()()
	d, err := s.read(id)
	if err != nil {
		return err
	}
	trash := filepath.Join(s.Dir, "trash", id+"-"+time.Now().UTC().Format("20060102T150405"))
	if err := os.MkdirAll(trash, 0o700); err != nil {
		return err
	}
	if err := os.Rename(p, filepath.Join(trash, id+".json")); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(s.Dir, id), filepath.Join(trash, id)); err != nil && !os.IsNotExist(err) {
		return err
	}
	s.notify(id, []Change{{Op: "remove", Version: d.Version + 1, Author: author}})
	s.closeWatchers(id)
	return nil
}

// closeWatchers tanca els streams d'un document que ja no hi és.
func (s *Store) closeWatchers(id string) {
	k := filepath.Join(s.Dir, id)
	watchMu.Lock()
	defer watchMu.Unlock()
	for ch := range watchers[k] {
		close(ch)
	}
	delete(watchers, k)
}
