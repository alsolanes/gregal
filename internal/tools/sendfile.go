package tools

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"gregal/internal/profile"
)

// PublicarFitxer el posa el servidor web: copia el fitxer a un lloc públic i en
// torna l'enllaç, el nom i la mida. És una variable perquè les eines no poden
// importar el paquet web (el web ja importa les eines).
var PublicarFitxer func(ctx context.Context, path string) (enllac string, nom string, mida int64, err error)

// ErrFitxersNo surt quan l'eina existeix però aquest servidor no sap publicar.
var ErrFitxersNo = errors.New("enviar fitxers no està disponible en aquest servidor")

// PublicaFitxer envia un fitxer al xat i en torna l'enllaç perquè el model el
// posi a la resposta.
func PublicaFitxer(ctx context.Context, path string) (string, string, int64, error) {
	if PublicarFitxer == nil {
		return "", "", 0, ErrFitxersNo
	}
	return PublicarFitxer(ctx, path)
}

// ArrelsEnviables la posa el servidor web: carpetes de tot el procés d'on
// send_file pot enviar sense preguntar (la carpeta de projectes dels vents).
// Les del projecte de la sessió i les de l'usuari van a la política.
var ArrelsEnviables func() []string

// CarpetesEnviables són les carpetes d'on send_file envia sense preguntar a
// més del projecte: les que diu el servidor i les sortides que fa el mateix
// Gregal (renderitzats de documents, captures de pantalla).
func CarpetesEnviables() []string {
	tmp := os.TempDir()
	out := []string{filepath.Join(tmp, "gregal-render"), filepath.Join(tmp, "gregal-captures")}
	if ArrelsEnviables != nil {
		for _, d := range ArrelsEnviables() {
			if strings.TrimSpace(d) != "" {
				out = append(out, d)
			}
		}
	}
	return out
}

// ExpandeixCasa canvia el «~/» del principi per la carpeta de l'usuari.
func ExpandeixCasa(path string) string {
	p := strings.TrimSpace(path)
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// FitxerSecret diu si un camí és un fitxer de secrets conegut que send_file
// no publica mai, ni amb permís: claus SSH, config.yaml, .env, clauers i
// credencials, i els fitxers de tokens de les carpetes del Gregal. Es mira el
// camí tal com ve i també on porta si és un enllaç. Torna el motiu.
func FitxerSecret(path string) (string, bool) {
	p := ExpandeixCasa(path)
	if p == "" {
		return "", false
	}
	// A Windows cap nom de fitxer porta «:»: és un flux de dades alternatiu
	// («config.yaml::$DATA» és config.yaml, «.ssh::$INDEX_ALLOCATION» és
	// .ssh). EvalSymlinks hi falla mentre que Stat i ReadFile l'obren, així
	// que ni les regles de noms ni els enllaços resolts el veurien.
	if runtime.GOOS == "windows" && strings.Contains(p[len(filepath.VolumeName(p)):], ":") {
		return "un camí amb «:» és un flux de dades alternatiu de Windows", true
	}
	cands := []string{filepath.Clean(p)}
	if abs, err := filepath.Abs(p); err == nil {
		cands = append(cands, abs)
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			cands = append(cands, real)
		}
	}
	for _, c := range cands {
		if why, ok := camiSecret(c); ok {
			return why, true
		}
	}
	return "", false
}

// carpetesSecretes: carpetes on tot és un secret.
var carpetesSecretes = map[string]bool{
	".ssh": true, ".gnupg": true, ".aws": true, ".azure": true, ".kube": true,
	".password-store": true, "keychains": true,
}

// nomsSecrets: noms de fitxer que són secrets siguin on siguin.
var nomsSecrets = map[string]bool{
	"config.yaml": true, "config.yml": true, "auth.yaml": true, "mcp-oauth.json": true,
	"tokens.json": true, "passwords.json": true,
	".netrc": true, "_netrc": true, ".git-credentials": true, ".pgpass": true,
	".npmrc": true, ".pypirc": true,
	"credentials": true, "credentials.json": true, "credentials.db": true,
	"login.keychain": true,
}

// extensionsSecretes: clauers i magatzems de claus.
var extensionsSecretes = []string{".keychain", ".keychain-db", ".kdbx", ".p12", ".pfx", ".jks", ".keystore"}

// paraulesSecretes: dins de les carpetes del Gregal, un nom amb aquestes
// paraules és un fitxer de tokens o de contrasenyes.
var paraulesSecretes = []string{"token", "secret", "password", "oauth", "credential", "auth"}

func camiSecret(p string) (string, bool) {
	p = filepath.Clean(p)
	vol := filepath.VolumeName(p)
	parts := strings.Split(strings.ToLower(filepath.ToSlash(p[len(vol):])), "/")
	// El flux alternatiu de Windows («nom:flux», «nom::$DATA») no canvia de
	// quin fitxer o carpeta es parla: es compara el nom sense.
	for i, part := range parts {
		if j := strings.IndexByte(part, ':'); j > 0 {
			parts[i] = part[:j]
		}
	}
	slash := strings.ToLower(filepath.ToSlash(vol)) + strings.Join(parts, "/")
	base := parts[len(parts)-1]
	for _, d := range parts[:len(parts)-1] {
		if carpetesSecretes[d] {
			return "és dins de " + d, true
		}
	}
	if why, ok := carpetaCredencials(slash); ok {
		return why, true
	}
	if why, ok := nomSecret(base); ok {
		return why, true
	}
	return fitxerDeTokensGregal(slash, base)
}

// carpetaCredencials: les credencials del sistema i dels núvols.
func carpetaCredencials(slash string) (string, bool) {
	for _, sub := range []string{"/microsoft/credentials/", "/microsoft/protect/", "/microsoft/vault/", "/.config/gcloud/"} {
		if strings.Contains(slash, sub) {
			return "és una carpeta de credencials", true
		}
	}
	if strings.HasSuffix(slash, "/.docker/config.json") {
		return "porta les credencials de Docker", true
	}
	return "", false
}

// nomSecret: noms de fitxer que són secrets siguin on siguin.
func nomSecret(base string) (string, bool) {
	if nomsSecrets[base] {
		return base + " porta claus o tokens", true
	}
	if strings.HasPrefix(base, ".env") {
		return "els .env porten secrets", true
	}
	for _, k := range []string{"id_rsa", "id_dsa", "id_ecdsa", "id_ed25519"} {
		if strings.HasPrefix(base, k) && !strings.HasSuffix(base, ".pub") {
			return "és una clau SSH privada", true
		}
	}
	for _, ext := range extensionsSecretes {
		if strings.HasSuffix(base, ext) {
			return "és un clauer o un magatzem de claus", true
		}
	}
	return "", false
}

// fitxerDeTokensGregal: dins de les carpetes del Gregal, els tokens i les claus.
func fitxerDeTokensGregal(slash, base string) (string, bool) {
	// Els documents i les imatges que fan els vents viuen dins de la carpeta
	// del Gregal però són obra seva: un «auth-guide.pdf» s'ha de poder enviar.
	obra := strings.Contains(slash, "/wind-documents/") || strings.Contains(slash, "/wind-images/")
	for _, dir := range carpetesGregal() {
		if !obra && dintreDe(dir, slash) {
			for _, w := range paraulesSecretes {
				if strings.Contains(base, w) {
					return "és un fitxer de tokens del Gregal", true
				}
			}
			if strings.HasSuffix(base, ".key") || strings.HasSuffix(base, ".pem") {
				return "és una clau del Gregal", true
			}
		}
	}
	return "", false
}

// carpetesGregal són les carpetes de configuració i de dades del Gregal.
func carpetesGregal() []string {
	out := []string{profile.ConfigDir(), profile.DataDir()}
	if d := profile.UserConfigSubdir(); d != "" {
		out = append(out, d)
	}
	return out
}

// dintreDe compara en minúscules i amb barres: slash ja ve així.
func dintreDe(dir, slash string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	d := strings.ToLower(filepath.ToSlash(filepath.Clean(dir)))
	return slash == d || strings.HasPrefix(slash, strings.TrimSuffix(d, "/")+"/")
}

// clauPrivada: la capçalera PEM d'una clau privada (RSA, EC, OpenSSH, PGP…).
var clauPrivada = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY`)

// ContingutSecret mira el principi del fitxer: una clau privada amb un altre
// nom tampoc no es publica.
func ContingutSecret(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, 256<<10)
	n, _ := io.ReadFull(f, buf)
	return clauPrivada.Match(buf[:n])
}
