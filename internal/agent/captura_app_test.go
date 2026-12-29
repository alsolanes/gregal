package agent

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

func cridaDe(nom, args string) llm.ToolCall {
	var c llm.ToolCall
	c.Function.Name, c.Function.Arguments = nom, args
	return c
}

// Engegar l'app amb capture és mirar el resultat: la porta visual no ha de
// demanar una altra captura. Un bash_background normal no ho és.
func TestPortaVisualComptaLaCapturaDeLApp(t *testing.T) {
	if !miraElResultat(cridaDe("bash_background", `{"command":"target/debug/ide.exe","capture":"IDE"}`)) {
		t.Fatal("bash_background amb capture ha de comptar com a mirar el resultat")
	}
	if miraElResultat(cridaDe("bash_background", `{"command":"npm run dev"}`)) {
		t.Fatal("un bash_background sense capture no mira res")
	}
	if miraElResultat(cridaDe("bash_background", `{"command":"python -m http.server","capture":"stdout"}`)) {
		t.Fatal("capture: stdout no és cap finestra")
	}
	if miraElResultat(cridaDe("bash_background", `{"command":"x","capture":"  "}`)) {
		t.Fatal("un capture buit no mira res")
	}
}

func TestBashBackgroundOfereixCapture(t *testing.T) {
	for _, s := range Specs() {
		if s.Name != "bash_background" {
			continue
		}
		props := s.Parameters["properties"].(map[string]any)
		for _, k := range []string{"command", "capture", "settle", "keep"} {
			if _, ok := props[k]; !ok {
				t.Fatalf("falta el paràmetre %q", k)
			}
		}
		if req := s.Parameters["required"].([]string); !slices.Equal(req, []string{"command"}) {
			t.Fatalf("només command és obligatori: %v", req)
		}
		if _, err := json.Marshal(s.Parameters); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatal("no trobo bash_background")
}

func TestTempsDePintar(t *testing.T) {
	if tempsDePintar(0) != capturaPinta || tempsDePintar(-3) != capturaPinta {
		t.Fatal("sense settle, el valor per defecte")
	}
	if tempsDePintar(4) != 4*time.Second {
		t.Fatalf("4 s: %s", tempsDePintar(4))
	}
	if tempsDePintar(999) != capturaPintaMax {
		t.Fatal("amb sostre")
	}
}

func ordreLlarga() string {
	if runtime.GOOS == "windows" {
		return "ping -n 30 127.0.0.1"
	}
	return "sleep 30"
}

// Un servidor engegat amb capture:"stdout" ha d'arrencar com qualsevol altre:
// ni esperar cap finestra ni quedar tancat.
func TestCaptureDeSortidaNoEsUnaFinestra(t *testing.T) {
	ini := time.Now()
	args, _ := json.Marshal(map[string]any{"command": ordreLlarga(), "capture": "stdout"})
	out, _, err := execCtxEina(context.Background(), t.Name(), t.TempDir(), "bash_background", string(args))
	if err != nil || !strings.Contains(out, "engegat en segon pla amb id ") {
		t.Fatalf("out=%q err=%v", out, err)
	}
	p := Procs().GetForSession(t.Name(), strings.Fields(strings.SplitN(out, "amb id ", 2)[1])[0])
	if p == nil || !p.IsRunning() {
		t.Fatalf("el procés ha de continuar en marxa: %q", out)
	}
	p.Kill()
	p.Wait(5 * time.Second)
	if d := time.Since(ini); d > 20*time.Second {
		t.Fatalf("ha esperat una finestra: %s", d)
	}
}

// Si no surt cap finestra, el procés que encara corre es queda.
func TestSenseFinestraElProcesContinua(t *testing.T) {
	p, err := Procs().StartCtx(context.Background(), t.Name(), t.TempDir(), ordreLlarga())
	if err != nil {
		t.Fatal(err)
	}
	out, err := senseFinestra(context.Background(), p, errors.New("cap finestra"))
	if err != nil || !p.IsRunning() || !strings.Contains(out, p.ID) {
		t.Fatalf("out=%q err=%v viu=%v", out, err, p.IsRunning())
	}
	p.Kill()
	p.Wait(5 * time.Second)
	if _, err := senseFinestra(context.Background(), p, errors.New("cap finestra")); err == nil {
		t.Fatal("un procés tancat ha de tornar l'error")
	}
}
