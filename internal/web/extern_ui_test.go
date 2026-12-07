package web

import (
	"os"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/tools"
)

// La marca de contingut extern és per al model. En una conversa recarregada
// ve dins del resultat i la targeta la treu: el text de l'index.html ha de
// ser exactament el de agent/extern.go, o la marca quedaria a la vista.
func TestToolCardKnowsTheExternalMark(t *testing.T) {
	const cos = "COS"
	marcat := agent.MarcaExtern("web_fetch", cos)
	cap, peu, ok := strings.Cut(marcat, "\n"+cos+"\n")
	if !ok || cap == "" || peu == "" {
		t.Fatalf("no reconec la marca: %q", marcat)
	}
	src, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(src)
	for _, vol := range []string{
		`const EXTERN_CAP = '` + cap + `\n';`,
		`const EXTERN_PEU = '\n` + peu + `';`,
		`const txt = senseMarcaExterna(String(output == null ? '' : output));`,
	} {
		if !strings.Contains(html, vol) {
			t.Errorf("index.html no porta %q", vol)
		}
	}
	// I el que va en directe (SSE, Android, VS Code) surt net del servidor.
	if got := agent.SenseMarcaExterna(marcat); got != cos {
		t.Fatalf("SenseMarcaExterna = %q", got)
	}
}

// El correu i el calendari són text d'altres: surten marcats del servidor.
func TestMailAndCalendarAreExternal(t *testing.T) {
	for _, name := range []string{"mail", "calendar"} {
		if !agent.EsEinaExterna(name) {
			t.Errorf("%s ha de comptar com a contingut extern", name)
		}
	}
	for _, name := range []string{"notes", "app", "publish", "tunnel", "wind"} {
		if agent.EsEinaExterna(name) {
			t.Errorf("%s és del Gregal, no contingut extern", name)
		}
	}
}

// La targeta d'aprovació d'una credencial diu per què es pregunta, en la
// llengua de la sessió, i va marcada com a forçada (sense «Sempre»).
func TestApprovalExtraForCredentials(t *testing.T) {
	motiu := tools.MotiuSecret(tools.SecretPersonal, "~/.ssh/id_ed25519")
	ca := &Server{cfg: &config.Config{Language: "ca"}}
	en := &Server{cfg: &config.Config{Language: "en"}}

	extra := ca.approvalExtra("read", motiu, true)
	if extra == nil || extra["forced"] != true {
		t.Fatalf("una credencial ha de sortir forçada: %v", extra)
	}
	if r, _ := extra["reason"].(string); !strings.Contains(r, "~/.ssh/id_ed25519") || !strings.Contains(r, "només passa si ho aproves tu") {
		t.Errorf("motiu en català: %q", r)
	}
	if r, _ := en.approvalExtra("bash", motiu, true)["reason"].(string); r != motiu {
		t.Errorf("motiu en anglès: %q", r)
	}
	// Una aprovació normal no porta res de més.
	if extra := ca.approvalExtra("write", "", false); extra != nil {
		t.Errorf("una aprovació normal no porta motiu: %v", extra)
	}
	// El navegador en porta sempre, forçada o no.
	if extra := ca.approvalExtra("browser", "", false); extra == nil || extra["forced"] != false {
		t.Errorf("el navegador sempre porta motiu: %v", extra)
	}
}
