package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
)

// Un fitxer enviat al xat ha de poder-se baixar des del mòbil sense capçaleres
// de sessió: la clau del camí ja és el permís.
func TestFitxerEnviatEsBaixaAmbElSeuEnllac(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)

	origen := filepath.Join(t.TempDir(), "Gregal-Vents-1.55.0-arm64-v8a.apk")
	if err := os.WriteFile(origen, []byte("APK de prova"), 0o644); err != nil {
		t.Fatal(err)
	}
	enllac, nom, mida, err := s.publicaFitxer(context.Background(), origen)
	if err != nil {
		t.Fatalf("publicaFitxer: %v", err)
	}
	if nom != "Gregal-Vents-1.55.0-arm64-v8a.apk" || mida != int64(len("APK de prova")) {
		t.Fatalf("nom=%q mida=%d", nom, mida)
	}
	if !strings.Contains(enllac, "/f/") || !strings.HasSuffix(enllac, "/"+nom) {
		t.Fatalf("enllaç estrany: %q", enllac)
	}

	cami := enllac[strings.Index(enllac, "/f/"):]
	rec := httptest.NewRecorder()
	s.handleFitxer(rec, httptest.NewRequest(http.MethodGet, cami, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("codi %d", rec.Code)
	}
	if rec.Body.String() != "APK de prova" {
		t.Fatalf("cos %q", rec.Body.String())
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, nom) {
		t.Fatalf("Content-Disposition %q", cd)
	}
}

func TestFitxerAmbClauInventadaNoSurt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)
	for _, cami := range []string{
		"/f/000000000000000000000000/inexistent.apk",
		"/f/curt/x.apk",
		"/f/000000000000000000000000/../secret.txt",
	} {
		rec := httptest.NewRecorder()
		s.handleFitxer(rec, httptest.NewRequest(http.MethodGet, cami, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s -> codi %d", cami, rec.Code)
		}
	}
}

// Els fitxers de secrets no es publiquen mai, encara que la política els
// hagués deixat passar: ni pel nom, ni per un enllaç que hi porti, ni amb una
// clau privada a dins.
func TestFitxerSecretNoEsPublica(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)
	dir := t.TempDir()
	escriu := func(rel, cos string) string {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(cos), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	secrets := []string{
		escriu("config.yaml", "providers: {}"),
		escriu(filepath.Join(".ssh", "id_rsa"), "x"),
		escriu(".env", "API_KEY=x"),
		escriu("notes.txt", "-----BEGIN RSA "+"PRIVATE KEY-----\nAAAA\n"),
	}
	// Un flux de dades alternatiu de Windows és el mateix fitxer amb un nom de
	// base que no coincideix amb cap regla: tampoc no surt.
	secrets = append(secrets, filepath.Join(dir, "config.yaml")+"::$DATA", filepath.Join(dir, ".ssh::$INDEX_ALLOCATION", "id_rsa"))
	env := filepath.Join(dir, ".env")
	link := filepath.Join(dir, "foto.png")
	if err := os.Symlink(env, link); err == nil {
		secrets = append(secrets, link)
	}
	for _, p := range secrets {
		if enllac, _, _, err := s.publicaFitxer(context.Background(), p); err == nil {
			t.Errorf("%s s'ha publicat: %s", p, enllac)
		}
	}
	if entrades, _ := os.ReadDir(s.fitxersDir()); len(entrades) != 0 {
		t.Fatalf("no s'havia de copiar res a la carpeta pública: %d entrades", len(entrades))
	}
}

// Un enllaç de /f/ caduca: passats els dies no se serveix i se n'esborra la còpia.
func TestFitxerCaducatNoEsServeix(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := goalTestServer(t)
	origen := filepath.Join(t.TempDir(), "joc.zip")
	if err := os.WriteFile(origen, []byte("zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	enllac, nom, _, err := s.publicaFitxer(context.Background(), origen)
	if err != nil {
		t.Fatal(err)
	}
	cami := enllac[strings.Index(enllac, "/f/"):]
	id := strings.Split(strings.TrimPrefix(cami, "/f/"), "/")[0]
	vell := time.Now().Add(-fitxersCaduquen - time.Hour)
	if err := os.Chtimes(filepath.Join(s.fitxersDir(), id, nom), vell, vell); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.handleFitxer(rec, httptest.NewRequest(http.MethodGet, cami, nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("un enllaç caducat ha de donar 404, dona %d", rec.Code)
	}
	if _, err := os.Stat(filepath.Join(s.fitxersDir(), id)); !os.IsNotExist(err) {
		t.Fatalf("la còpia caducada s'havia d'esborrar: %v", err)
	}
}

// La neteja només esborra carpetes de clau caducades.
func TestNetejaFitxersEsborraElsCaducats(t *testing.T) {
	dir := t.TempDir()
	ara := time.Now()
	vell := ara.Add(-fitxersCaduquen - time.Hour)
	fes := func(nom string, quan time.Time) string {
		t.Helper()
		p := filepath.Join(dir, nom)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, quan, quan); err != nil {
			t.Fatal(err)
		}
		return p
	}
	caducat := fes("aaaaaaaaaaaaaaaaaaaaaaaa", vell)
	recent := fes("bbbbbbbbbbbbbbbbbbbbbbbb", ara)
	altre := fes("no-es-una-clau", vell)
	if n := netejaFitxers(dir, ara); n != 1 {
		t.Fatalf("n'havia d'esborrar 1, n'ha esborrat %d", n)
	}
	if _, err := os.Stat(caducat); !os.IsNotExist(err) {
		t.Fatal("el caducat havia de marxar")
	}
	for _, p := range []string{recent, altre} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s havia de quedar: %v", p, err)
		}
	}
}

// Un vent envia sense preguntar el que fa ell (documents, imatges, la
// carpeta de projectes); un fitxer de fora pregunta.
func TestVentEnviaElsSeusFitxersSensePreguntar(t *testing.T) {
	proj, _ := projectesTest(t)
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	scope := s.windLoopScope()
	args := func(p string) string { return `{"path":` + quoteJSONPath(p) + `}` }
	for _, p := range []string{
		filepath.Join(s.windDocsDir(), "informe.pdf"),
		filepath.Join(s.windImagesDir(), "foto.png"),
		filepath.Join(proj, "joc", "joc.zip"),
	} {
		if d, why := scope.policy.Decide(scope.mode, "send_file", args(p)); d != "allow" {
			t.Errorf("%s: %s (%s)", p, d, why)
		}
	}
	fora := filepath.Join(t.TempDir(), "dades.csv")
	if d, _ := scope.policy.Decide(scope.mode, "send_file", args(fora)); d != "ask" {
		t.Errorf("fora: %s, volia ask", d)
	}
	if d, _ := scope.policy.Decide(agent.ModeCode, "send_file", args(filepath.Join(proj, "web", ".env"))); d != "deny" {
		t.Errorf(".env: %s, volia deny", d)
	}
}
