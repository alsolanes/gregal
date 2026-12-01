package tools

import "testing"

// Posar un port local a internet amb la shell és «public»: la persona ho ha
// de dir. Una connexió ssh normal, no.
func TestRiskyPublicTunnels(t *testing.T) {
	proj := t.TempDir()
	for _, cmd := range []string{
		"ssh -o StrictHostKeyChecking=no -R 80:localhost:3000 nokey@localhost.run",
		"autossh -M 0 -R 80:localhost:8080 serveo.net",
		"ngrok http 3000",
		"npx localtunnel --port 3000",
		"npx -y localtunnel@2 --port 3000",
		"cloudflared tunnel --url http://localhost:3000",
		"bore local 3000 --to bore.pub",
		"tailscale funnel 3000",
	} {
		if r, risky := Risky(cmd, proj, ""); !risky || r.Kind != "public" {
			t.Errorf("%q havia de ser «public»: %+v %v", cmd, r, risky)
		}
	}
	for _, cmd := range []string{"ssh deploy@exemple.cat 'ls'", "npx vite build", "cloudflared --version"} {
		if r, risky := Risky(cmd, proj, ""); risky {
			t.Errorf("%q no és posar res a internet: %+v", cmd, r)
		}
	}
}

// Instal·lar un paquet baixat és instal·lar al sistema.
func TestRiskyPackageInstallersAreInstalls(t *testing.T) {
	proj := t.TempDir()
	for _, cmd := range []string{"dpkg -i app.deb", "rpm -Uvh app.rpm", "msiexec /i setup.msi"} {
		if r, risky := Risky(cmd, proj, ""); !risky || r.Kind != "install" {
			t.Errorf("%q instal·la al sistema: %+v %v", cmd, r, risky)
		}
	}
	if _, risky := Risky("dpkg -l | grep ffmpeg", proj, ""); risky {
		t.Error("llistar paquets no és instal·lar")
	}
}
