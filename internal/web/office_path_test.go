package web

import (
	"encoding/base64"
	"encoding/json"
	"net/http/httptest"
	"os"

	"strings"
	"testing"
)

// Un .xlsx anomenat «EWEC EDH Project Plan.xlsx» es desava a tmp amb els
// espais a dins. La ruta es dona a l'agent com a «@ruta» i el lector de
// mencions talla al primer espai: el model rebia mitja ruta i responia, amb
// raó, que el fitxer no existia. Al disc no hi pot haver espais.
func TestOfficePujatSenseEspaisALaRuta(t *testing.T) {
	s := goalTestServer(t)
	cos, _ := json.Marshal(map[string]string{
		"name": "EWEC EDH Project Plan.docx",
		"data": base64.StdEncoding.EncodeToString(testOfficeDocxBytes()),
	})
	w := httptest.NewRecorder()
	s.handleOfficeUpload(w, httptest.NewRequest("POST", "/api/office/upload", strings.NewReader(string(cos))))
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var res struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	json.Unmarshal(w.Body.Bytes(), &res)
	defer os.Remove(res.Path)
	if strings.Contains(res.Path, " ") {
		t.Fatalf("la ruta al disc no pot dur espais: %q", res.Path)
	}
	// El nom bonic es conserva per ensenyar-lo i per baixar-lo.
	if res.Name != "EWEC EDH Project Plan.docx" {
		t.Fatalf("el nom que es veu ha de ser l'original: %q", res.Name)
	}
	// I la ruta que es dona a l'agent ha de sobreviure sencera al lector.
	sortida := s.expandMentions("Revisa @"+res.Path, s.cwd)
	if strings.Contains(sortida, "no such file") || strings.Contains(sortida, "cannot find") {
		t.Fatalf("l'agent no pot llegir el que li hem passat:\n%s", sortida)
	}
}
