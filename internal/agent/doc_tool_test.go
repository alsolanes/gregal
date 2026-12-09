package agent

import (
	"encoding/json"

	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gregal/internal/gdocs"
	"gregal/internal/llm"

	"gregal/internal/tools"
)

// tornDocs arrenca un torn de la sessió al projecte dir, el model hi
// respon, i torna el que ha rebut al primer pas i l'historial que es desaria.
func tornDocs(t *testing.T, sessio, dir string) (model string, desat []llm.Message) {
	t.Helper()
	model, tn := primerPasDocs(t, sessio, dir)
	tn.RepPas("fet", nil, nil)
	return model, tn.Hist
}

// primerPasDocs arrenca el torn i torna el que rep el model al primer pas.
func primerPasDocs(t *testing.T, sessio, dir string) (string, *Torn) {
	t.Helper()
	tn := NouTorn(OpcionsTorn{
		Pol: DefaultPolicy(), Mode: ModeCode, MaxSteps: 5, Sessio: sessio, Workspace: dir,
		Hist:      []llm.Message{{Role: "user", Content: "adapt the rest"}},
		SysPrompt: func() string { return "sys" },
	})
	p := tn.Seguent()
	if p.Ordre != OrdrePasModel {
		t.Fatalf("ordre %v", p.Ordre)
	}
	var b strings.Builder
	for _, m := range p.Hist {
		b.WriteString(m.Content + "\n")
	}
	return b.String(), tn
}

// creaDoc fa un document amb l'eina, com l'agent de la sessió.
func creaDoc(t *testing.T, dir, sessio, md string) gdocs.Doc {
	t.Helper()
	raw, _ := json.Marshal(map[string]string{"action": "create", "title": "Plan", "md": md})
	out, err := docExec(dir, sessio, string(raw))
	if err != nil {
		t.Fatal(err)
	}
	s, _ := gdocs.Open(dir)
	d, err := s.Get(regexp.MustCompile(`/api/docs/([a-z0-9]+)/`).FindStringSubmatch(out)[1])
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestTornPortaElsCanvisDeLaPersona(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	d := creaDoc(t, dir, "s1", "# Plan\n\nIntro.\n\nRest.")
	if model, _ := tornDocs(t, "s1", dir); strings.Contains(model, MarcaDocs) {
		t.Fatalf("nota sense canvis de la persona:\n%s", model)
	}
	s, _ := gdocs.Open(dir)
	edit, esborrat := d.Blocks[1].ID, d.Blocks[2].ID
	if _, err := s.Replace(d.ID, edit, "New intro.", gdocs.AuthorUser, d.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Delete(d.ID, esborrat, gdocs.AuthorUser, d.Version+1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Insert(d.ID, edit, "Added by hand.", gdocs.AuthorUser); err != nil {
		t.Fatal(err)
	}
	model, desat := tornDocs(t, "s1", dir)
	for _, want := range []string{MarcaDocs, "Plan", "edited " + edit + ": New intro.", "deleted " + esborrat, "inserted ", "Added by hand."} {
		if !strings.Contains(model, want) {
			t.Fatalf("falta %q a l'entrada del model:\n%s", want, model)
		}
	}
	for _, m := range desat {
		if strings.Contains(m.Content, MarcaDocs) {
			t.Fatalf("la nota ha anat a l'historial: %+v", desat)
		}
	}
	if model, _ := tornDocs(t, "s1", dir); strings.Contains(model, MarcaDocs) {
		t.Fatalf("els mateixos canvis, dos cops:\n%s", model)
	}
}

func TestTornNoReportaDocumentsQueLaSessioNoHaTocat(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	d := creaDoc(t, dir, "s1", "Intro.")
	s, _ := gdocs.Open(dir)
	if _, err := s.Replace(d.ID, d.Blocks[0].ID, "New intro.", gdocs.AuthorUser, d.Version); err != nil {
		t.Fatal(err)
	}
	if model, _ := tornDocs(t, "s2", dir); strings.Contains(model, MarcaDocs) {
		t.Fatalf("una sessió que no l'ha tocat el veu:\n%s", model)
	}
	if model, _ := tornDocs(t, "s1", dir); !strings.Contains(model, "New intro.") {
		t.Fatalf("la sessió que l'ha escrit no el veu:\n%s", model)
	}
}

func TestEinaDoc(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	out, err := docExec(dir, "s1", `{"action":"create","title":"Pla","md":"# Pla\n\nPrimer paràgraf."}`)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`\[Pla\]\(/api/docs/([a-z0-9]+)/export\?format=docx\)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("sense enllaç de baixada:\n%s", out)
	}
	id := m[1]
	s, _ := gdocs.Open(dir)
	d, _ := s.Get(id)
	if len(d.Blocks) != 2 {
		t.Fatalf("%+v", d.Blocks)
	}
	call := func(args map[string]any) string {
		t.Helper()
		args["id"] = id
		raw, _ := json.Marshal(args)
		out, err := docExec(dir, "s1", string(raw))
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		return out
	}
	call(map[string]any{"action": "insert", "after": d.Blocks[1].ID, "md": "Segon."})
	call(map[string]any{"action": "replace", "block": d.Blocks[1].ID, "md": "Primer, reescrit."})
	call(map[string]any{"action": "delete", "block": d.Blocks[0].ID})
	read := call(map[string]any{"action": "read"})
	if strings.Contains(read, "# Pla") || !strings.Contains(read, "Primer, reescrit.") || !strings.Contains(read, "Segon.") ||
		!strings.Contains(read, "["+d.Blocks[1].ID+" v3]") {
		t.Fatalf("read:\n%s", read)
	}
	if strings.Index(read, "Primer, reescrit.") > strings.Index(read, "Segon.") {
		t.Fatalf("ordre:\n%s", read)
	}
	if list, _ := docExec(dir, "s1", `{"action":"list"}`); !strings.Contains(list, id) || !strings.Contains(list, "Pla") {
		t.Fatalf("list:\n%s", list)
	}
	if !tools.EsNativa("doc") {
		t.Fatal("doc no és al registre d'eines")
	}
}

func TestEinaDocNoTrepitjaLaPersona(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	d := creaDoc(t, dir, "s1", "One.\n\nTwo.\n\nThree.")
	b2, b3 := d.Blocks[1].ID, d.Blocks[2].ID
	call := func(args map[string]any) (string, error) {
		args["id"] = d.ID
		raw, _ := json.Marshal(args)
		return docExec(dir, "s1", string(raw))
	}
	if _, err := call(map[string]any{"action": "read"}); err != nil {
		t.Fatal(err)
	}
	s, _ := gdocs.Open(dir)
	if _, err := s.Replace(d.ID, b2, "Two, by hand.", gdocs.AuthorUser, d.Version); err != nil {
		t.Fatal(err)
	}
	for _, args := range []map[string]any{{"action": "replace", "block": b2, "md": "Two, by the agent."}, {"action": "delete", "block": b2}} {
		if _, err := call(args); err == nil || !strings.Contains(err.Error(), "read the document again") {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if _, err := call(map[string]any{"action": "replace", "block": b3, "md": "Three, by the agent."}); err != nil {
		t.Fatalf("un bloc que la persona no ha tocat: %v", err)
	}
	if _, err := call(map[string]any{"action": "read"}); err != nil {
		t.Fatal(err)
	}
	out, err := call(map[string]any{"action": "replace", "block": b2, "md": "Two, after reading."})
	if err != nil || !strings.Contains(out, "Two, after reading.") {
		t.Fatalf("després de llegir: %v\n%s", err, out)
	}
}

// L'agent posa una imatge del projecte a la carpeta del document, i només
// del projecte.
func TestEinaDocPosaUnaImatgeDelProjecte(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	d := creaDoc(t, dir, "s1", "Intro.")
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde\x00\x00\x00\x0cIDATx\x9cc\xf8\x0f\x00\x00\x01\x01\x00\x05\x18\xd8N\x00\x00\x00\x00IEND\xaeB`\x82")
	if err := os.MkdirAll(filepath.Join(dir, "img"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "img", "logo.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := docExec(dir, "s1", `{"action":"image","id":"`+d.ID+`","image":"img/logo.png"}`)
	if err != nil {
		t.Fatal(err)
	}
	src := regexp.MustCompile(`images/[a-z0-9]+\.png`).FindString(out)
	s, _ := gdocs.Open(dir)
	p, err := s.ImagePath(d.ID, src)
	if err != nil {
		t.Fatalf("%s: %v", out, err)
	}
	if got, err := os.ReadFile(p); err != nil || string(got) != string(png) {
		t.Fatalf("la imatge no és a la carpeta del document: %v", err)
	}
	fora := filepath.Join(t.TempDir(), "fora.png")
	if err := os.WriteFile(fora, png, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, img := range []string{fora, "../fora.png", filepath.Join("..", filepath.Base(filepath.Dir(fora)), "fora.png")} {
		raw, _ := json.Marshal(map[string]string{"action": "image", "id": d.ID, "image": img})
		if _, err := docExec(dir, "s1", string(raw)); err == nil {
			t.Fatalf("imatge de fora del projecte acceptada: %s", img)
		}
	}
}

func TestEinaDocEnModes(t *testing.T) {
	p := &Policy{}
	args := `{"action":"replace","id":"x","block":"y","md":"z"}`
	if d, why := p.Decide(ModeCode, "doc", args); d != "allow" {
		t.Fatalf("codi: %s %s", d, why)
	}
	for _, m := range []string{ModeChat, ModePlan} {
		if d, _ := p.Decide(m, "doc", args); d != "deny" {
			t.Fatalf("%s: %s", m, d)
		}
	}
}

func TestDocToolFaUnaPresentacio(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	run := func(args string) string {
		t.Helper()
		out, err := docExec(dir, "s1", args)
		if err != nil {
			t.Fatalf("%s: %v", args, err)
		}
		return out
	}
	out := run(`{"action":"create","kind":"deck","title":"Llançament"}`)
	m := regexp.MustCompile(`^Created document ([a-z0-9]+) .*\(/api/docs/[a-z0-9]+/export\?format=pptx\)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("sortida del create: %s", out)
	}
	id := m[1]
	run(`{"action":"insert","id":"` + id + `","slide":{"layout":"title","title":"Llançament","subtitle":"Pla 2027"}}`)
	out = run(`{"action":"insert","id":"` + id + `","after":"","slide":{"layout":"content","title":"Fases","bullets":["Beta"]}}`)
	block := regexp.MustCompile(`\[([a-z0-9]+) v\d+\]`).FindStringSubmatch(out)[1]
	run(`{"action":"replace","id":"` + id + `","block":"` + block + `","slide":{"layout":"two_columns","title":"Fases","left":"Beta","right":"Llançament"}}`)
	out = run(`{"action":"read","id":"` + id + `"}`)
	fases := strings.Index(out, `"layout":"two_columns","title":"Fases","left":"Beta","right":"Llançament"`)
	portada := strings.Index(out, `"layout":"title","title":"Llançament","subtitle":"Pla 2027"`)
	if fases < 0 || portada < 0 || fases > portada || strings.Contains(out, "bullets") {
		t.Fatalf("lectura:\n%s", out)
	}
	if _, err := docExec(dir, "s1", `{"action":"insert","id":"`+id+`","md":"# text"}`); err == nil {
		t.Fatal("markdown a una presentació")
	}
}

func TestDocToolFaUnFullDeCalcul(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	run := func(args string) string {
		t.Helper()
		out, err := docExec(dir, "s1", args)
		if err != nil {
			t.Fatalf("%s: %v", args, err)
		}
		return out
	}
	out := run(`{"action":"create","kind":"sheet","title":"Pressupost","sheet":"Dades"}`)
	m := regexp.MustCompile(`^Created document ([a-z0-9]+) .*sheet Dades is block ([a-z0-9]+).*\(/api/docs/[a-z0-9]+/export\?format=xlsx\)`).FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("sortida del create: %s", out)
	}
	id, dades := m[1], m[2]
	out = run(`{"action":"insert","id":"` + id + `","after":"` + dades + `","sheet":"Resum"}`)
	resum := regexp.MustCompile(`\[([a-z0-9]+) v\d+\] \(agent\) sheet Resum`).FindStringSubmatch(out)
	if resum == nil {
		t.Fatalf("insert:\n%s", out)
	}
	run(`{"action":"set_cells","id":"` + id + `","block":"` + dades + `","cells":{"A1":"10","A2":"20","B1":"=SUM(A1:A2)","C5":"lluny"}}`)
	run(`{"action":"set_cells","id":"` + id + `","block":"` + resum[1] + `","cells":{"A1":"=Dades!B1/0"}}`)
	out = run(`{"action":"read","id":"` + id + `","range":"A1:B2"}`)
	for _, want := range []string{"A1 = 10\n", "A2 = 20\n", "B1 = =SUM(A1:A2) → 30\n", "A1 = =Dades!B1/0 → #DIV/0!\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("falta %q a la lectura:\n%s", want, out)
		}
	}
	// Per files: B1 abans que A2.
	if strings.Contains(out, "C5") || strings.Index(out, "A2 = 20") < strings.Index(out, "B1 = ") {
		t.Fatalf("fora del rang o desordenat:\n%s", out)
	}
	if _, err := docExec(dir, "s1", `{"action":"insert","id":"`+id+`","md":"# text"}`); err == nil {
		t.Fatal("markdown a un full de càlcul")
	}
}

// L'agent llista els temes, en tria un en crear i el canvia després.
func TestDocToolTemes(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	dir := t.TempDir()
	out, err := docExec(dir, "s1", `{"action":"themes"}`)
	if err != nil || !strings.Contains(out, "- ocean — Ocean · Calibri/Calibri") || !strings.Contains(out, "(default)") {
		t.Fatalf("%s %v", out, err)
	}
	out, err = docExec(dir, "s1", `{"action":"create","title":"Informe","md":"# A","theme":"academic"}`)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Fields(out)[2]
	s, _ := gdocs.Open(dir)
	if d, _ := s.Get(id); d.Theme != "academic" {
		t.Fatalf("tema en crear: %q", d.Theme)
	}
	if out, err = docExec(dir, "s1", `{"action":"theme","id":"`+id+`","theme":"tech"}`); err != nil || !strings.HasPrefix(out, "Document "+id+" ") {
		t.Fatalf("%s %v", out, err)
	}
	if d, _ := s.Get(id); d.Theme != "tech" {
		t.Fatalf("tema canviat: %q", d.Theme)
	}
	if _, err := docExec(dir, "s1", `{"action":"create","title":"X","theme":"inventat"}`); err == nil {
		t.Fatal("un tema que no hi és")
	}
}
