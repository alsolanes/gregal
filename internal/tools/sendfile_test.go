package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Els fitxers de secrets coneguts no surten mai per send_file, siguin on siguin.
func TestFitxerSecretConeguts(t *testing.T) {
	data := t.TempDir()
	t.Setenv("GREGAL_DATA_DIR", data)
	proj := t.TempDir()
	secrets := []string{
		"~/.ssh/id_rsa",
		filepath.Join(proj, ".ssh", "config"),
		filepath.Join(proj, "keys", "id_ed25519"),
		filepath.Join(proj, "config.yaml"),
		filepath.Join(proj, ".env"),
		filepath.Join(proj, "web", ".env.production"),
		filepath.Join(proj, "app", "release.jks"),
		filepath.Join(proj, "Library", "Keychains", "login.keychain-db"),
		filepath.Join(proj, ".aws", "credentials"),
		filepath.Join(proj, ".git-credentials"),
		filepath.Join(proj, "AppData", "Roaming", "Microsoft", "Credentials", "ABCD"),
		filepath.Join(data, "tokens.json"),
		filepath.Join(data, "vapid-secret.txt"),
		filepath.Join(data, "server.key"),
		// Fluxos de dades alternatius de Windows: el mateix fitxer amb un
		// altre nom de base.
		filepath.Join(proj, "config.yaml") + "::$DATA",
		filepath.Join(proj, ".env") + "::$DATA",
		filepath.Join(proj, "keys", "id_ed25519") + ":$DATA",
		filepath.Join(proj, ".ssh::$INDEX_ALLOCATION", "config"),
		filepath.Join(data, "tokens.json") + "::$DATA",
	}
	for _, p := range secrets {
		if why, ok := FitxerSecret(p); !ok {
			t.Errorf("%s hauria de ser un secret", p)
		} else if why == "" {
			t.Errorf("%s: falta el motiu", p)
		}
	}
	normals := []string{
		filepath.Join(proj, "dist", "app-release.apk"),
		filepath.Join(proj, "README.md"),
		filepath.Join(proj, ".ssh-guide.md"),
		filepath.Join(proj, "id_rsa.pub"),
		filepath.Join(proj, "environment.md"),
		filepath.Join(proj, "tokenizer.py"),
		filepath.Join(data, "users", "wind-documents", "auth-guide.pdf"),
		"",
	}
	for _, p := range normals {
		if why, ok := FitxerSecret(p); ok {
			t.Errorf("%s no és un secret (%s)", p, why)
		}
	}
}

// A Windows cap nom de fitxer porta «:»: un camí que en porta després de la
// unitat és un flux alternatiu i no s'envia, es digui com es digui.
func TestFitxerSecretFluxAlternatiuDeWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("els fluxos de dades alternatius són de Windows")
	}
	dir := t.TempDir()
	notes := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(notes, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{notes + "::$DATA", notes + ":amagat", `dist\app.apk::$DATA`} {
		if _, ok := FitxerSecret(p); !ok {
			t.Errorf("%s és un flux alternatiu i no s'ha d'enviar", p)
		}
	}
	if why, ok := FitxerSecret(notes); ok {
		t.Errorf("%s no és cap secret (%s)", notes, why)
	}
}

// Una clau privada amb un nom innocent tampoc no es publica.
func TestContingutSecretClauPrivada(t *testing.T) {
	dir := t.TempDir()
	clau := filepath.Join(dir, "notes.txt")
	// Partida perquè els detectors de secrets del repo no la prenguin per real.
	capcalera := "-----BEGIN OPENSSH " + "PRIVATE KEY-----\nAAAA\n"
	if err := os.WriteFile(clau, []byte(capcalera), 0o600); err != nil {
		t.Fatal(err)
	}
	if !ContingutSecret(clau) {
		t.Fatal("una clau privada s'hauria de detectar pel contingut")
	}
	normal := filepath.Join(dir, "cert.txt")
	if err := os.WriteFile(normal, []byte("-----BEGIN CERTIFICATE-----\nAAAA\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if ContingutSecret(normal) {
		t.Fatal("un certificat públic no és cap secret")
	}
}

// Les sortides del Gregal i les arrels que dona el servidor passen soles.
func TestCarpetesEnviables(t *testing.T) {
	vell := ArrelsEnviables
	t.Cleanup(func() { ArrelsEnviables = vell })
	ArrelsEnviables = func() []string { return []string{"/srv/projectes", " "} }
	got := CarpetesEnviables()
	want := map[string]bool{
		filepath.Join(os.TempDir(), "gregal-render"):   false,
		filepath.Join(os.TempDir(), "gregal-captures"): false,
		"/srv/projectes": false,
	}
	for _, d := range got {
		if _, ok := want[d]; !ok {
			t.Fatalf("carpeta inesperada %q a %v", d, got)
		}
		want[d] = true
	}
	for d, vist := range want {
		if !vist {
			t.Fatalf("falta %q a %v", d, got)
		}
	}
}
