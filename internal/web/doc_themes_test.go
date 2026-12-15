package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/gdocs"
	"gregal/internal/ooxml"
)

func themesCall(t *testing.T, s *Server, h func(*Server, http.ResponseWriter, *http.Request), method, url string, body []byte, vals map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, url, bytes.NewReader(body))
	for k, v := range vals {
		req.SetPathValue(k, v)
	}
	h(s, rec, req)
	return rec
}

// exportTheme torna el tema del fitxer exportat d'un document.
func exportTheme(t *testing.T, s *Server, id, format string) (ooxml.OfficeImport, *ooxml.Package) {
	t.Helper()
	rec := docExportAs(s, id, format)
	if rec.Code != 200 {
		t.Fatalf("export %s: %d %s", format, rec.Code, rec.Body.String())
	}
	pk, err := ooxml.OpenBytes(rec.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if iss := ooxml.NewIssues(pk, nil); len(iss) > 0 {
		t.Fatalf("%s invàlid: %v", format, iss)
	}
	imp, err := ooxml.ImportOffice(rec.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	return imp, pk
}

func TestDocThemesList(t *testing.T) {
	s := backlogServer(t)
	rec := themesCall(t, s, (*Server).handleDocThemes, http.MethodGet, "/api/doc-themes?lang=en", nil, nil)
	var list struct {
		Items   []map[string]any `json:"items"`
		Default string           `json:"default"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Items) < 20 || list.Default != "gregal" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	// Sense marca, el per defecte és el de Gregal Docs, el primer de la llista.
	if list.Items[0]["name"] != "gregal" || list.Items[0]["label"] != "Gregal" || list.Items[0]["default"] != true || list.Items[0]["rules"] != true {
		t.Fatalf("primer tema: %v", list.Items[0])
	}
}

func TestDocThemesChooseAndExport(t *testing.T) {
	s := backlogServer(t)
	st, _ := gdocs.Open(s.cwd)
	d, _ := st.Create("Informe", "# Resultats\n\nText", gdocs.AuthorAgent)
	set := func(theme string, want int) {
		t.Helper()
		rec := themesCall(t, s, (*Server).handleDocSetTheme, http.MethodPut, "/api/docs/"+d.ID+"/theme", []byte(`{"theme":"`+theme+`"}`), map[string]string{"id": d.ID})
		if rec.Code != want {
			t.Fatalf("tema %q: %d %s", theme, rec.Code, rec.Body.String())
		}
	}
	set("ocean", 200)
	set("no-hi-és", 400)
	imp, _ := exportTheme(t, s, d.ID, "docx")
	if imp.Theme.Primary != ooxml.GetTheme("ocean").Primary {
		t.Fatalf("el docx no porta el tema del document: %+v", imp.Theme)
	}

	// La pàgina del web es pinta amb el mateix tema.
	rec := themesCall(t, s, (*Server).handleDocTheme, http.MethodGet, "/api/docs/theme?name=ocean", nil, nil)
	if !strings.Contains(rec.Body.String(), `"--doc-h1-color":"#13315C"`) {
		t.Fatalf("vars: %s", rec.Body.String())
	}
}

func TestDocThemesThmx(t *testing.T) {
	s := backlogServer(t)
	// El tema es baixa per a Office i es torna a llegir igual.
	rec := themesCall(t, s, (*Server).handleDocThemeThmx, http.MethodGet, "/api/doc-themes/ocean/thmx", nil, map[string]string{"name": "ocean"})
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), ".thmx") {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if imp, err := ooxml.ImportOffice(rec.Body.Bytes()); err != nil || imp.Kind != "thmx" || imp.Theme.Primary != "13315C" {
		t.Fatalf("%+v %v", imp, err)
	}
	// Un tema de sèrie no s'esborra.
	rec = themesCall(t, s, (*Server).handleDocThemeItem, http.MethodDelete, "/api/doc-themes/ocean", nil, map[string]string{"name": "ocean"})
	if rec.Code != 400 {
		t.Fatalf("esborrar un de sèrie: %d", rec.Code)
	}
}

// Una plantilla de PowerPoint importada fa de base de l'exportació de la
// presentació: el seu màster i el seu tema, sense les seves diapositives.
// importEmpresa importa com a tema una plantilla de PowerPoint amb el tema
// coral i una diapositiva pròpia, Empresa.potx.
func importEmpresa(t *testing.T, s *Server) {
	t.Helper()
	tpl := ooxml.NewPptx(ooxml.GetTheme("coral"), "Plantilla")
	if _, err := tpl.BuildSlides(ooxml.DeckSpec{Slides: []ooxml.SlideSpec{{Layout: "title", Title: "DIAPOSITIVA DE LA PLANTILLA"}}}); err != nil {
		t.Fatal(err)
	}
	raw, _ := tpl.Pkg.Bytes()
	rec := themesCall(t, s, (*Server).handleDocThemes, http.MethodPost, "/api/doc-themes?filename=Empresa.potx", raw, nil)
	var item map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil || rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if item["name"] != "office-empresa" || item["source"] != "office" || item["template"] != "pptx" || item["label"] != "Empresa" {
		t.Fatalf("%v", item)
	}
}

func TestDocThemesImportPowerPointTemplate(t *testing.T) {
	s := backlogServer(t)
	importEmpresa(t, s)

	st, _ := gdocs.Open(s.cwd)
	d, _ := st.CreateDeck("Llançament")
	if _, err := st.InsertSlide(d.ID, "", ooxml.SlideSpec{Layout: "content", Title: "Fases", Bullets: []string{"Beta"}}, gdocs.AuthorUser); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetTheme(d.ID, "office-empresa", gdocs.AuthorUser); err != nil {
		t.Fatal(err)
	}
	imp, pk := exportTheme(t, s, d.ID, "pptx")
	if imp.Theme.Primary != ooxml.GetTheme("coral").Primary {
		t.Fatalf("no surt de la plantilla: %+v", imp.Theme)
	}
	p, err := ooxml.OpenPptx(pk)
	if err != nil {
		t.Fatal(err)
	}
	text, _ := ooxml.ReadPptx(pk)
	if n := len(p.SlideParts()); n != 1 || strings.Contains(text, "DIAPOSITIVA DE LA PLANTILLA") || !strings.Contains(text, "Fases") {
		t.Fatalf("%d diapositives:\n%s", n, text)
	}

	// Esborrat el tema, el document s'exporta amb el per defecte.
	rec := themesCall(t, s, (*Server).handleDocThemeItem, http.MethodDelete, "/api/doc-themes/office-empresa", nil, map[string]string{"name": "office-empresa"})
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if imp, _ := exportTheme(t, s, d.ID, "pptx"); imp.Theme.Primary != gdocs.ThemeOf("").Primary {
		t.Fatalf("%+v", imp.Theme)
	}
}

// Una plantilla de Word: l'exportació en conserva els estils i el tema,
// però no el text de la plantilla.
func TestDocThemesImportWordTemplate(t *testing.T) {
	s := backlogServer(t)
	tpl := ooxml.NewDocx(ooxml.DocxOptions{Title: "Plantilla", Theme: ooxml.GetTheme("forest")})
	tpl.AppendMarkdown("TEXT DE LA PLANTILLA")
	raw, _ := tpl.Pkg.Bytes()
	rec := themesCall(t, s, (*Server).handleDocThemes, http.MethodPost, "/api/doc-themes?filename=Carta.dotx", raw, nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"template":"docx"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	st, _ := gdocs.Open(s.cwd)
	d, _ := st.Create("Benvinguda", "# Benvinguda\n\nHola", gdocs.AuthorAgent)
	if _, err := st.SetTheme(d.ID, "office-carta", gdocs.AuthorUser); err != nil {
		t.Fatal(err)
	}
	imp, pk := exportTheme(t, s, d.ID, "docx")
	if imp.Theme.HeadingFont != "Georgia" {
		t.Fatalf("%+v", imp.Theme)
	}
	doc, _ := ooxml.OpenDocx(pk)
	text := ooxml.ParaTextAll(doc.Body)
	if strings.Contains(text, "TEXT DE LA PLANTILLA") || strings.Count(text, "Benvinguda") != 1 {
		t.Fatalf("%s", text)
	}

	// Un fitxer que no és d'Office no s'importa.
	rec = themesCall(t, s, (*Server).handleDocThemes, http.MethodPost, "/api/doc-themes?filename=x.txt", []byte("hola"), nil)
	if rec.Code != 400 {
		t.Fatalf("%d", rec.Code)
	}
}
