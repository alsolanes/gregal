package tools

import (
	"path/filepath"
	"strings"
	"testing"
)

// Els vents no tenen finestra d'aprovació pròpia: Risky decideix quan
// s'ha de preguntar. La feina normal del projecte no ha de molestar.
func TestRiskyAsksForInstallsDownloadsDeletesAndSystem(t *testing.T) {
	proj := t.TempDir()
	home := filepath.Dir(proj)
	outside := filepath.Join(home, "altra-cosa")
	cases := []struct {
		cmd, kind string
	}{
		// Instal·lar programari.
		{"sdkmanager --licenses", "install"},
		{"yes | sdkmanager --licenses", "install"},
		{`sdkmanager "platforms;android-34" "build-tools;34.0.0"`, "install"},
		{"apt-get install -y openjdk-21-jdk", "install"},
		{"brew install gradle", "install"},
		{"npm install -g typescript", "install"},
		{"pip install --user requests", "install"},
		{"pipx install poetry", "install"},
		{"cargo install ripgrep", "install"},
		{"sh -c 'apt-get install -y unzip'", "install"},
		// Baixar paquets i binaris.
		{"curl -fsSL -o cmdline-tools.zip https://dl.google.com/android/repository/commandlinetools-linux.zip", "download"},
		{"wget https://download.oracle.com/java/21/jdk-21_linux-x64_bin.tar.gz", "download"},
		{"curl -L -O https://example.com/app.apk", "download"},
		// Esborrar fora del projecte.
		{"rm -rf " + outside, "delete"},
		{"rm -rf ~/Android", "delete"},
		{"rm -rf /var/www/blog", "delete"},
		{"rm -rf " + proj, "delete"}, // el projecte sencer
		{"find /srv/old -name '*.log' -delete", "delete"},
		// Sistema.
		{"systemctl restart caddy", "system"},
		{"docker run -d nginx", "system"},
		{"crontab -e", "system"},
		{"chmod -R 777 /srv/www", "system"},
	}
	for _, c := range cases {
		r, ok := Risky(c.cmd, proj, home)
		if !ok || r.Kind != c.kind {
			t.Errorf("%q → %+v ok=%v, volia %s", c.cmd, r, ok, c.kind)
		}
	}
}

func TestRiskyLeavesNormalProjectWorkAlone(t *testing.T) {
	proj := t.TempDir()
	home := filepath.Dir(proj)
	for _, cmd := range []string{
		"./gradlew assembleDebug",
		"export ANDROID_HOME=$HOME/Android/Sdk && ./gradlew assembleDebug",
		"npm install",
		"npm install express",
		"pip install requests",
		"go build ./...",
		"python -m py_compile app.py",
		"node --check server.js",
		"git status",
		"curl -s http://127.0.0.1:8097/api/health",
		"curl -fsSL https://api.example.com/data.json",
		"curl -I https://example.com/",
		"sdkmanager --list",
		"rm -rf dist node_modules",
		"rm -rf " + filepath.Join(proj, "build"),
		"rm -f notes.txt",
		"find . -name '*.pyc' -delete",
		"systemctl status caddy",
		"docker ps",
		"crontab -l",
		"cat > index.html <<'EOF'\nrm -rf /important\nEOF",
		"mkdir -p site && cp -r public/* site/",
		"unzip app.zip -d app",
	} {
		if r, ok := Risky(cmd, proj, home); ok {
			t.Errorf("%q no havia de demanar permís: %+v", cmd, r)
		}
	}
}

// Un «cd» canvia on actuen els camins relatius: «cd fora && rm -f x» esborra
// fora del projecte. Abans es resolia contra el projecte i passava per «dins»
// (així va sortir una targeta de permís genèrica per a un esborrat real).
func TestRiskyFollowsCdBeforeADelete(t *testing.T) {
	proj := t.TempDir()
	home := filepath.Dir(proj)
	outside := filepath.ToSlash(filepath.Join(home, "vell"))
	for _, cmd := range []string{
		`cd "` + outside + `" && ls -la && rm -f caducat.txt && ls -la`,
		`cd ` + outside + `; rm -rf build`,
		`cd .. && rm -f notes.txt`,
		`cd $TMPDIR && rm -f x`,
	} {
		r, ok := Risky(cmd, proj, home)
		if !ok || r.Kind != "delete" {
			t.Errorf("%q: volia delete, ha tornat %+v %v", cmd, r, ok)
		}
	}
	// La part perillosa porta el camí resolt (la targeta diu on és).
	if r, _ := Risky(`cd "`+outside+`" && rm -f caducat.txt`, proj, home); r.What != `rm "`+outside+`/caducat.txt"` {
		t.Errorf("What = %q", r.What)
	}
	// Dins del projecte, encara que hi hagi cd, és feina normal.
	for _, cmd := range []string{
		`mkdir -p sub && cd sub && rm -f vell.txt`,
		`cd ` + filepath.ToSlash(proj) + ` && rm -rf dist`,
	} {
		if r, ok := Risky(cmd, proj, home); ok {
			t.Errorf("%q: no havia de preguntar, ha tornat %+v", cmd, r)
		}
	}
}

// Comprovar que una web o un túnel respon no és baixar res: la sortida va a
// /dev/null. Abans cada comprovació demanava un permís de «download» nou.
func TestRiskyChecksThatDiscardOutputAreNotDownloads(t *testing.T) {
	proj := t.TempDir()
	home := filepath.Dir(proj)
	for _, cmd := range []string{
		`curl -s -o /dev/null -w "%{http_code}" https://abc.trycloudflare.com/gregal-vents.apk`,
		`curl -sS -o /dev/null -w '%{http_code} %{size_download}\n' https://abc.trycloudflare.com/app-release.apk`,
		`curl -sSo /dev/null https://abc.trycloudflare.com/x.zip`,
		`curl -s --output=/dev/null https://abc.trycloudflare.com/x.zip`,
		`curl.exe -s -o NUL https://abc.trycloudflare.com/x.zip`,
		`curl -s -r 0-0 -o /dev/null https://abc.trycloudflare.com/run.sh`,
		`wget --spider https://abc.trycloudflare.com/x.apk`,
	} {
		if r, ok := Risky(cmd, proj, home); ok {
			t.Errorf("%q → %+v, no és una baixada", cmd, r)
		}
	}
	for _, cmd := range []string{
		`curl -s -o /dev/null -O https://e.com/x.zip`,
		`curl -o /dev/null -o app.apk https://e.com/a https://e.com/app.apk`,
		`curl -sSLO https://e.com/x.zip`,
		`curl -o app.apk https://e.com/app.apk`,
	} {
		if r, ok := Risky(cmd, proj, home); !ok || r.Kind != "download" {
			t.Errorf("%q → %+v ok=%v, volia download", cmd, r, ok)
		}
	}
}

// RiskyAll veu tots els trossos d'una ordre composta, no només el primer:
// l'aprovació d'un encàrrec («instal·lar») no ha de cobrir la resta.
func TestRiskyAllSeesEveryRiskyPart(t *testing.T) {
	kinds := func(cmd string) []string {
		var out []string
		for _, r := range RiskyAll(cmd, "", "") {
			out = append(out, r.Kind)
		}
		return out
	}
	cases := []struct {
		cmd  string
		want []string
	}{
		{"npm install -g vite", []string{"install"}},
		{"npm install -g vite && sudo systemctl restart nginx", []string{"install", "system"}},
		{"apt-get install -y unzip; ngrok http 3000", []string{"install", "public"}},
		{`sh -c "cargo install ripgrep; shred -u /etc/hosts"`, []string{"install", "delete"}},
		{"npm run build", nil},
	}
	for _, c := range cases {
		if got := kinds(c.cmd); strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("RiskyAll(%q) = %v, vull %v", c.cmd, got, c.want)
		}
	}
	if r, ok := Risky("npm install -g vite && sudo systemctl restart nginx", "", ""); !ok || r.Kind != "install" {
		t.Fatalf("Risky continua tornant el primer tros: %+v %v", r, ok)
	}
}
