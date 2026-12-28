package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHeaderOnlyReadsFrontMatter(t *testing.T) {
	raw := "---\r\nname: SKIP-LARGE\r\ntitle: Títol\r\ndescription: >\r\n  Organitza el\r\n  teu dia\r\n---\r\n\r\n" + strings.Repeat("secret", 1<<20)
	src := strings.NewReader(raw)
	s, ok := readHeader(src, "f", "")
	if !ok || s.Nom != "skip-large" || s.Titol != "Títol" || s.Descripcio != "Organitza el teu dia" || s.Cos != "" || len(raw)-src.Len() > 512 {
		t.Fatal(s, ok, len(raw)-src.Len())
	}
	for _, bad := range []string{"---\nname: fake\ndescription: blank\n---\n \n\t", "---\nname: missing\n" + strings.Repeat(".", 1000000), "An ordinary README."} {
		rd := strings.NewReader(bad)
		if _, ok := readHeader(rd, "f", ""); ok || len(bad)-rd.Len() > 64<<10 {
			t.Fatal("invalid header read", len(bad)-rd.Len())
		}
	}
}

func TestMetadataMatchesCatalogAndOpensOnlyChosenVersion(t *testing.T) {
	d := t.TempDir()
	write := func(rel, k, body string) {
		t.Helper()
		dest := filepath.Join(d, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, []byte("---\nname: tracker\ndescription: "+k+"\n---\n"+body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("alternate.md", "flat", "body1")
	write("tracker/SKILL.md", "folder", "body2")
	write("work/tracker/SKILL.md", "category", "body3")
	write(".archive/tracker/SKILL.md", "archived", "archived")
	got, full := HeadersIn(d), DeDir(d)
	if len(got) != 3 || len(got) != len(full) {
		t.Fatal(got, full)
	}
	for i, s := range got {
		if s.Cos != "" {
			t.Fatal("body leaked into metadata", s)
		}
		opened, ok := OpenHeader(d, s, 4096)
		if !ok || opened != full[i] {
			t.Fatal(opened, full[i])
		}
	}
	assertCatalogHeaders(t, d)
	if s, ok := Per("TRACKER", d); !ok || s.Cos != "body3" {
		t.Fatal(s, ok)
	}
	if _, ok := OpenHeader(d, got[2], 4); ok {
		t.Fatal("size limit ignored")
	}
	write("work/tracker/SKILL.md", "other purpose", "different task")
	if _, ok := OpenHeader(d, got[2], 4096); ok {
		t.Fatal("accepted a different procedure after selection")
	}
	if _, ok := OpenHeader(t.TempDir(), got[0], 0); ok {
		t.Fatal("document escaped the directory")
	}
}

func TestMetadataDoesNotFollowLinks(t *testing.T) {
	// MapFS supports symbolic links on hosts without symlink privileges.
	files := fstest.MapFS{
		"library/file.md":  {Mode: os.ModeSymlink, Data: []byte("../outside/SKILL.md")},
		"library/folder":   {Mode: os.ModeSymlink, Data: []byte("../outside")},
		"library/real.md":  {Data: []byte("---\nname: visible\ndescription: public\n---\nbody")},
		"outside/SKILL.md": {Data: []byte("---\nname: secret\ndescription: private\n---\nbody")},
	}
	root, err := files.Sub("library")
	if err != nil {
		t.Fatal(err)
	}
	for _, headers := range []bool{false, true} {
		got := scanDocuments(root, "library", headers)
		if len(got) != 1 || got[0].Nom != "visible" {
			t.Fatalf("linked document indexed: %+v", got)
		}
	}
}

func BenchmarkSkillHeaders(b *testing.B) {
	dir := b.TempDir()
	for i := range 400 {
		name := fmt.Sprintf("task-%03d", i)
		data := "---\nname: " + name + "\ndescription: prepare a weekly report\n---\n" + strings.Repeat("procediment ", 5000)
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(data), 0600); err != nil {
			b.Fatal(err)
		}
	}
	for _, test := range []struct {
		name string
		read func(string) []Skill
	}{{"full", DeDir}, {"index", HeadersIn}} {
		b.Run(test.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if got := test.read(dir); len(got) != 400 {
					b.Fatal(len(got))
				}
			}
		})
	}
}

func assertCatalogHeaders(t *testing.T, d string) {
	t.Helper()
	cat, docs := Headers(d), Cataleg(d)
	if len(cat) != len(docs) {
		t.Fatal(len(cat), len(docs))
	}
	for i, h := range cat {
		docs[i].Cos = ""
		if docs[i] != h {
			t.Fatal(h, docs[i])
		}
	}
}
