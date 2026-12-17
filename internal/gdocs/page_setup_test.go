package gdocs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/ooxml"
)

func provaPaper() ooxml.PageSetup {
	return ooxml.PageSetup{Size: "A5", Landscape: true, Top: 16, Right: 14, Left: 22, Bottom: 20, Header: "Gregal & Paper", Footer: "Equip <Nord>", Numbered: true, Spacing: 150}
}
func TestDocPageSetup(t *testing.T) {
	s := obre(t)
	d, e := s.Create("Notes", "# Notes\n\nUna prova.", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	ch, stop := s.Watch(d.ID)
	defer stop()
	p := provaPaper()
	d, e = s.SetPageSetup(d.ID, d.Version, &p)
	p.Size = "A3"
	if e != nil || d.Version != 2 || d.Blocks[0].Version != 1 || d.Paper == nil || *d.Paper != provaPaper() {
		t.Fatal(d, e)
	}
	select {
	case c := <-ch:
		if c.Op != "paper" || c.Version != 2 || c.Paper == nil || *c.Paper != provaPaper() {
			t.Fatal(c)
		}
	default:
		t.Fatal("no page event")
	}
	if _, e = s.SetPageSetup(d.ID, 1, nil); !errors.Is(e, ErrNewerVersion) {
		t.Fatal(e)
	}
	for _, change := range []func(*ooxml.PageSetup){
		func(p *ooxml.PageSetup) { p.Size = "invalid" },
		func(p *ooxml.PageSetup) { p.Top = 5 },
		func(p *ooxml.PageSetup) { p.Left = 71 },
		func(p *ooxml.PageSetup) { p.Top, p.Bottom = 65, 67 },
		func(p *ooxml.PageSetup) { p.Spacing = 400 },
		func(p *ooxml.PageSetup) { p.Header = "x\nz" },
		func(p *ooxml.PageSetup) { p.Footer = strings.Repeat("à", 161) },
	} {
		candidate := provaPaper()
		change(&candidate)
		if _, e := s.SetPageSetup(d.ID, 2, &candidate); !errors.Is(e, ErrInvalid) {
			t.Fatal(candidate, e)
		}
	}
	dup, e := s.Duplicate(d.ID, "")
	if e != nil || dup.Paper == nil || *dup.Paper != provaPaper() {
		t.Fatal(dup, e)
	}
	rev, e := s.SaveRevision(d.ID, "Original", 2)
	if e != nil {
		t.Fatal(e)
	}
	d, e = s.SetPageSetup(d.ID, 2, nil)
	if e != nil || d.Paper != nil {
		t.Fatal(d, e)
	}
	if c := <-ch; c.Op != "paper" || c.Paper != nil {
		t.Fatal(c)
	}
	d, e = s.RestoreRevision(d.ID, rev.ID, 3, "")
	if e != nil || d.Paper == nil || *d.Paper != provaPaper() {
		t.Fatal(d, e)
	}
	sheet, e := s.CreateSheet("Dades", "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.SetPageSetup(sheet.ID, 1, &p); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}

func TestDocPageRoundTrip(t *testing.T) {
	s := obre(t)
	d, e := s.Create("Agenda", "# Agenda\n\nPrimera pàgina.\n\n[pagebreak]\n\nSegona pàgina.", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"A3", "A4", "A5", "Letter", "Legal"} {
		p := provaPaper()
		p.Size = name
		if name == "Letter" || name == "A3" {
			p.Landscape = false
			p.Numbered = false
		}
		if name == "A4" {
			p.Header = ""
			p.Footer = ""
		}
		if name == "Legal" {
			p.Footer = ""
			p.Numbered = false
		}
		d.Paper = &p
		word := ooxml.NewDocx(ooxml.DocxOptions{Title: d.Title, Paper: d.Paper, Theme: ooxml.GetTheme("")})
		word.AppendMarkdown(d.Markdown())
		docx, e := word.Pkg.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		odt, _, e := s.ExportPortable(d, "odt", "")
		if e != nil {
			t.Fatal(e)
		}
		for ext, data := range map[string][]byte{"odt": odt, "docx": docx} {
			t.Run(name+"-"+ext, func(t *testing.T) {
				got, e := s.Import("Agenda."+ext, data, "", AuthorUser)
				if e != nil || got.Paper == nil || *got.Paper != p || got.Markdown() != d.Markdown() {
					t.Fatalf("%+v %q %v", got.Paper, got.Markdown(), e)
				}
				if dir := os.Getenv("GREGAL_TEST_OFFICE_DIR"); dir != "" && name == "A5" {
					filename := "gregal-paper-" + ext + "." + ext
					if e := os.WriteFile(filepath.Join(dir, filename), data, 0600); e != nil {
						t.Fatal(e)
					}
					b, e := os.ReadFile(filepath.Join(dir, "returned", filename))
					if os.IsNotExist(e) {
						return
					}
					if e != nil {
						t.Fatal(e)
					}
					got, e = s.Import("Agenda."+ext, b, "", AuthorUser)
					if e != nil || got.Paper == nil || *got.Paper != p || !strings.Contains(got.Markdown(), "Segona pàgina.") || !strings.Contains(got.Markdown(), "[pagebreak]") {
						t.Fatalf("LibreOffice .%s %+v %q %v", ext, got.Paper, got.Markdown(), e)
					}
					t.Logf("LibreOffice .%s %+v", ext, *got.Paper)
				}
			})
		}
	}
}

func TestDocImageLayoutRoundTrip(t *testing.T) {
	s := obre(t)
	file, data := pngFile(t)
	d, e := s.Create("Proposta", "", AuthorUser)
	if e != nil {
		t.Fatal(e)
	}
	src, e := s.AddImage(d.ID, data)
	if e != nil {
		t.Fatal(e)
	}
	for _, a := range []string{"left", "center", "right"} {
		md := ooxml.ImageMarkdown(src, "Camí de mar", 55, a)
		blocks := ooxml.ParseMarkdown(md)
		if len(blocks) != 1 || blocks[0].ImageWidth != 55 || blocks[0].Kind != ooxml.BImage || blocks[0].ParaAlign != a {
			t.Fatalf("%q %+v", md, blocks)
		}
		d.Blocks = []Block{{MD: md, Version: 1, ID: "local"}}
		paper := provaPaper()
		d.Paper = &paper
		doc := ooxml.NewDocx(ooxml.DocxOptions{Paper: d.Paper, Theme: ooxml.GetTheme("")})
		doc.ResolveImage = func(name string) (string, error) {
			if name != src {
				t.Fatal(name)
			}
			return file, nil
		}
		doc.AppendMarkdown(md)
		if jc := doc.Body.Path("w:p", "w:pPr", "w:jc"); jc == nil || jc.Get("w:val") != a {
			t.Fatal("Word alignment", jc)
		}
		docx, e := doc.Pkg.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		odt, _, e := s.ExportPortable(d, "odt", "")
		if e != nil {
			t.Fatal(e)
		}
		for ext, data := range map[string][]byte{"docx": docx, "odt": odt} {
			got, e := s.Import("imatge."+ext, data, "", AuthorUser)
			if e != nil {
				t.Fatal(e)
			}
			list := ooxml.ParseMarkdown(got.Markdown())
			if len(list) != 1 || list[0].ImageWidth != 55 || list[0].Alt != "Camí de mar" || list[0].ParaAlign != a {
				t.Fatalf("%s %q %+v", ext, got.Markdown(), list)
			}
		}
	}
}
