package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"gregal/internal/gdocs"
	"gregal/internal/ooxml"
)

func docOf(t *testing.T, code int, body string) gdocs.Doc {
	t.Helper()
	var d gdocs.Doc
	if code != 200 || json.Unmarshal([]byte(body), &d) != nil {
		t.Fatalf("%d %s", code, body)
	}
	return d
}

// El menú «Fitxer» de Gregal Docs: obrir un Word com a document de «Els
// meus documents», canviar-ne el nom, duplicar-lo i esborrar-lo, tot amb
// ?scope=mine.
func TestDocFileMenuRoutes(t *testing.T) {
	s := backlogServer(t)
	x := ooxml.NewDocx(ooxml.DocxOptions{Theme: ooxml.GetTheme("")})
	x.AppendMarkdown("# Pressupost\n\nPrimer **esborrany**.")
	data, err := x.Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	rec := docReq(s, (*Server).handleDocImport, "POST", "/api/docs/import?scope=mine&filename=Pressupost%202027.docx", string(data))
	d := docOf(t, rec.Code, rec.Body.String())
	if d.Kind != gdocs.KindDoc || d.Title != "Pressupost 2027" || len(d.Blocks) != 2 || d.Blocks[1].MD != "Primer **esborrany**." {
		t.Fatalf("importat: %+v", d)
	}
	if rec := docReq(s, (*Server).handleDocs, "GET", "/api/docs?scope=mine", ""); !strings.Contains(rec.Body.String(), d.ID) {
		t.Fatalf("no és a «Els meus documents»: %s", rec.Body.String())
	}
	if rec := docReq(s, (*Server).handleDocs, "GET", "/api/docs", ""); strings.Contains(rec.Body.String(), d.ID) {
		t.Fatalf("ha anat al projecte: %s", rec.Body.String())
	}

	rec = docReq(s, (*Server).handleDoc, "PATCH", "/api/docs/x?scope=mine", `{"title":"Pressupost final"}`, d.ID)
	if r := docOf(t, rec.Code, rec.Body.String()); r.Title != "Pressupost final" || r.Version != d.Version+1 {
		t.Fatalf("nom nou: %+v", r)
	}
	if rec := docReq(s, (*Server).handleDoc, "PATCH", "/api/docs/x?scope=mine", `{"title":"  "}`, d.ID); rec.Code != http.StatusBadRequest {
		t.Fatalf("títol buit: %d", rec.Code)
	}

	rec = docReq(s, (*Server).handleDocDuplicate, "POST", "/api/docs/x/duplicate?scope=mine", `{"title":"Còpia de Pressupost final"}`, d.ID)
	c := docOf(t, rec.Code, rec.Body.String())
	if c.ID == d.ID || c.Title != "Còpia de Pressupost final" || len(c.Blocks) != 2 {
		t.Fatalf("còpia: %+v", c)
	}
	// Sense cos, el títol per defecte.
	rec = docReq(s, (*Server).handleDocDuplicate, "POST", "/api/docs/x/duplicate?scope=mine", "", d.ID)
	if c2 := docOf(t, rec.Code, rec.Body.String()); c2.Title != "Pressupost final (copy)" {
		t.Fatalf("còpia sense títol: %+v", c2)
	}

	if rec := docReq(s, (*Server).handleDoc, "DELETE", "/api/docs/x?scope=mine", "", d.ID); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("esborrar: %d %s", rec.Code, rec.Body.String())
	}
	if rec := docGet(s, (*Server).handleDoc, d.ID); rec.Code != http.StatusNotFound {
		t.Fatalf("després d'esborrar: %d", rec.Code)
	}
	if rec := docReq(s, (*Server).handleDoc, "GET", "/api/docs/x?scope=mine", "", c.ID); rec.Code != 200 {
		t.Fatalf("la còpia ha de quedar: %d", rec.Code)
	}
	for _, h := range []struct {
		fn     func(*Server, http.ResponseWriter, *http.Request)
		method string
	}{{(*Server).handleDoc, "DELETE"}, {(*Server).handleDoc, "PATCH"}, {(*Server).handleDocDuplicate, "POST"}} {
		if rec := docReq(s, h.fn, h.method, "/api/docs/x?scope=mine", `{"title":"x"}`, d.ID); rec.Code != http.StatusNotFound {
			t.Fatalf("%s d'un document esborrat: %d", h.method, rec.Code)
		}
	}
}

func TestDocImportRefusesOtherFiles(t *testing.T) {
	s := backlogServer(t)
	for _, target := range []string{"/api/docs/import?filename=notes.txt", "/api/docs/import?filename=fals.pptx", "/api/docs/import"} {
		if rec := docReq(s, (*Server).handleDocImport, "POST", target, "no és un fitxer d'Office"); rec.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", target, rec.Code, rec.Body.String())
		}
	}
	if rec := docReq(s, (*Server).handleDocImport, "GET", "/api/docs/import", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET: %d", rec.Code)
	}
}
