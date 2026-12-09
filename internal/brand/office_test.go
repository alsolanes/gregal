package brand

import (
	"os"
	"testing"

	"gregal/internal/ooxml"
)

// Un PowerPoint importat dona un tema que es registra, porta la
// plantilla, sobreviu a una arrencada nova i s'esborra amb la plantilla.
// importCoral importa el tema coral com a plantilla de PowerPoint amb el nom file.
func importCoral(t *testing.T, file string) OfficeTheme {
	t.Helper()
	raw, err := ooxml.NewPptx(ooxml.GetTheme("coral"), "x").Pkg.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	ot, err := ImportOfficeTheme(raw, file)
	if err != nil {
		t.Fatal(err)
	}
	return ot
}

func TestImportOfficeTheme(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	ot := importCoral(t, "Informe Trimestral.potx")
	defer func() { _ = RemoveOfficeTheme(ot.Name) }()
	if ot.Name != "office-informe-trimestral" || ot.Label != "Informe Trimestral" || ot.Kind != "pptx" {
		t.Fatalf("%+v", ot)
	}
	if got := ooxml.GetTheme(ot.Name); got.Primary != ooxml.GetTheme("coral").Primary || got.Label != "Informe Trimestral" {
		t.Fatalf("no registrat: %+v", got)
	}
	if tpl := OfficeTemplate(ot.Name, "pptx"); tpl == "" || OfficeTemplate(ot.Name, "docx") != "" {
		t.Fatalf("plantilla: %q", tpl)
	}
	// Un segon amb el mateix nom no trepitja el primer.
	ot2 := importCoral(t, "Informe Trimestral.pptx")
	defer func() { _ = RemoveOfficeTheme(ot2.Name) }()
	if ot2.Name != "office-informe-trimestral-2" {
		t.Fatalf("%+v", ot2)
	}
	ooxml.UnregisterTheme(ot.Name)
	Setup("")
	if !ooxml.HasTheme(ot.Name) {
		t.Fatal("Setup no torna a registrar els temes importats")
	}
}

func TestRemoveOfficeTheme(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	ot := importCoral(t, "Informe.potx")
	tpl := OfficeTemplate(ot.Name, "pptx")
	if err := RemoveOfficeTheme(ot.Name); err != nil {
		t.Fatal(err)
	}
	if ooxml.HasTheme(ot.Name) {
		t.Fatal("encara registrat")
	}
	if _, err := os.Stat(tpl); !os.IsNotExist(err) {
		t.Fatalf("la plantilla hi és: %v", err)
	}
	if err := RemoveOfficeTheme("default"); err != ErrNotImported {
		t.Fatalf("un tema de sèrie no s'esborra: %v", err)
	}
	if err := RemoveOfficeTheme("office-../../x"); err != ErrNotImported {
		t.Fatalf("un nom amb ruta: %v", err)
	}
}
