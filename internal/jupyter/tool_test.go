package jupyter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeHooks struct {
	writes []string
	known  map[string]bool
	stale  bool
}

func (f *fakeHooks) hooks(project string) Hooks {
	f.known = map[string]bool{}
	return Hooks{
		Project: project,
		GuardWrite: func(p string) error {
			if f.stale {
				return errors.New("stale")
			}
			return nil
		},
		Write: func(p string, data []byte) error {
			f.writes = append(f.writes, p)
			return os.WriteFile(p, data, 0o644)
		},
		Known: func(p string) { f.known[p] = true },
	}
}

func useFake(t *testing.T, root string) *fakeServer {
	f, c := newFake(t)
	t.Setenv("JUPYTER_TOKEN", "secret")
	Configure(Config{URL: c.Base.String(), Root: root})
	t.Cleanup(func() { Configure(Config{}) })
	return f
}

func src(s string) *string { return &s }

func TestToolAddRunAndRead(t *testing.T) {
	dir := t.TempDir()
	useFake(t, dir)
	m := &Manager{servers: map[string]*server{}, starting: map[string]chan struct{}{}}
	fh := &fakeHooks{}
	h := fh.hooks(dir)
	nb := filepath.Join(dir, "anàlisi.ipynb")
	ctx := context.Background()

	r, err := m.Run(ctx, Request{Op: "add", Path: nb, CellType: "markdown", Source: src("# Vendes")}, h)
	if err != nil || !strings.Contains(r.Text, "created the notebook") {
		t.Fatalf("%q %v", r.Text, err)
	}
	r, err = m.Run(ctx, Request{Op: "add", Path: nb, Source: src("print('hola')"), Run: true}, h)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Text, "hola") || !strings.Contains(r.Text, "42") || len(r.Images) != 1 {
		t.Fatalf("run reply:\n%s", r.Text)
	}
	r, err = m.Run(ctx, Request{Op: "read", Path: nb}, h)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Text, "# Vendes") || !strings.Contains(r.Text, "print('hola')") || !strings.Contains(r.Text, "#1") {
		t.Fatalf("read:\n%s", r.Text)
	}
	if !fh.known[nb] || len(fh.writes) < 2 {
		t.Fatalf("hooks: %+v", fh)
	}
	raw, _ := os.ReadFile(nb)
	if _, err := Parse(raw); err != nil || !strings.Contains(string(raw), `"output_type": "stream"`) {
		t.Fatalf("saved notebook:\n%s", raw)
	}
}

func TestToolRunAllStopsAtTheFailingCell(t *testing.T) {
	dir := t.TempDir()
	f := useFake(t, dir)
	m := &Manager{servers: map[string]*server{}, starting: map[string]chan struct{}{}}
	fh := &fakeHooks{}
	h := fh.hooks(dir)
	path := filepath.Join(dir, "n.ipynb")
	nb := New()
	_, _ = nb.Insert("", "", "x = 1")
	_, _ = nb.Insert("", "", "sleep")
	last, _ := nb.Insert("", "", "never")
	raw, _ := nb.Marshal()
	mustWrite(t, path, raw, 0o644)
	go func() { f.interrupted <- struct{}{} }() // la cel·la «sleep» acaba en error
	r, err := m.Run(context.Background(), Request{Op: "run", Path: path, All: true}, h)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Text, "KeyboardInterrupt") || !strings.Contains(r.Text, "1 later cell(s) were not run") {
		t.Fatalf("reply:\n%s", r.Text)
	}
	back, _ := os.ReadFile(path)
	saved, _ := Parse(back)
	c, _ := saved.Cell(last.ID)
	if c.ExecCount != nil {
		t.Fatal("the cell after the failure must not run")
	}
}

func TestToolRefusesStaleAndBadInput(t *testing.T) {
	dir := t.TempDir()
	useFake(t, dir)
	m := &Manager{servers: map[string]*server{}, starting: map[string]chan struct{}{}}
	fh := &fakeHooks{}
	h := fh.hooks(dir)
	path := filepath.Join(dir, "n.ipynb")
	raw, _ := New().Marshal()
	mustWrite(t, path, raw, 0o644)
	fh.stale = true
	if _, err := m.Run(context.Background(), Request{Op: "add", Path: path, Source: src("x")}, h); err == nil {
		t.Fatal("stale notebook edited")
	}
	fh.stale = false
	for _, req := range []Request{
		{Op: "add", Path: filepath.Join(dir, "x.py"), Source: src("x")},
		{Op: "replace", Path: path, Source: src("x")},
		{Op: "run", Path: path},
		{Op: "bogus", Path: path},
		{Op: "read", Path: filepath.Join(dir, "missing.ipynb")},
	} {
		if _, err := m.Run(context.Background(), req, h); err == nil {
			t.Fatalf("%+v accepted", req)
		}
	}
	if len(fh.writes) != 0 {
		t.Fatalf("writes: %v", fh.writes)
	}
}

func TestToolRefusesNotebookOutsideRoot(t *testing.T) {
	dir := t.TempDir()
	useFake(t, filepath.Join(dir, "proj"))
	m := &Manager{servers: map[string]*server{}, starting: map[string]chan struct{}{}}
	fh := &fakeHooks{}
	path := filepath.Join(dir, "fora.ipynb")
	if _, err := m.Run(context.Background(), Request{Op: "add", Path: path, Source: src("x"), Run: true}, fh.hooks(dir)); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatalf("err = %v", err)
	}
}

func TestSaveMergedKeepsTheirEdits(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "n.ipynb")
	nb := New()
	a, _ := nb.Insert("", "", "a = 1")
	b, _ := nb.Insert("", "", "b = 2")
	orig, _ := nb.Marshal()
	mustWrite(t, path, orig, 0o644)
	// Mentre corre, VS Code canvia el codi de b i afegeix una cel·la.
	theirs, _ := Parse(orig)
	_, _ = theirs.Replace(b.ID, "", "b = 3")
	extra, _ := theirs.Insert("", CellMarkdown, "nota de la persona")
	raw, _ := theirs.Marshal()
	mustWrite(t, path, raw, 0o644)
	one, two := 1, 2
	a.ExecCount, b.ExecCount = &one, &two
	fh := &fakeHooks{}
	if err := saveMerged(path, nb, orig, map[string]bool{a.ID: true, b.ID: true}, fh.hooks(dir)); err != nil {
		t.Fatal(err)
	}
	back, _ := os.ReadFile(path)
	got, _ := Parse(back)
	ca, _ := got.Cell(a.ID)
	cb, _ := got.Cell(b.ID)
	if ca.ExecCount == nil || cb.ExecCount != nil || cb.Source != "b = 3" || got.Index(extra.ID) < 0 {
		t.Fatalf("merge lost their edits:\n%s", back)
	}
}

func TestDescribeForRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "n.ipynb")
	nb := New()
	_, _ = nb.Insert("", "", "import pandas")
	raw, _ := nb.Marshal()
	mustWrite(t, path, raw, 0o644)
	text, _, err := DescribeForRead(path)
	if err != nil || !strings.Contains(text, "notebook tool") || !strings.Contains(text, "import pandas") {
		t.Fatalf("%q %v", text, err)
	}
}
