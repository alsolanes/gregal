package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gregal/internal/tools"
)

func TestBashTimeoutParameter(t *testing.T) {
	cases := map[string]time.Duration{
		``:        tools.DefaultTimeout,
		`null`:    tools.DefaultTimeout,
		`600`:     10 * time.Minute,
		`"300"`:   5 * time.Minute,
		`3600`:    MaxBashTimeout,
		`0`:       tools.DefaultTimeout,
		`-5`:      tools.DefaultTimeout,
		`"molts"`: tools.DefaultTimeout,
		`0.2`:     time.Second,
	}
	for raw, want := range cases {
		if got := BashTimeout(json.RawMessage(raw)); got != want {
			t.Errorf("BashTimeout(%s) = %v, vol %v", raw, got, want)
		}
	}
}

// L'eina bash fa servir el timeout de la crida: una ordre de més de dos
// minuts (una primera compilació de Rust) no es talla si el demana, i una de
// curta es talla al que demana.
func TestBashToolHonoursTheTimeoutArgument(t *testing.T) {
	_, _, err := ExecCtx(context.Background(), "", t.TempDir(), "bash", `{"command":"sleep 3","timeout":1}`)
	if err == nil || !strings.Contains(err.Error(), "timeout (1s)") {
		t.Fatalf("havia de tallar a 1 s: %v", err)
	}
	if _, _, err := ExecCtx(context.Background(), "", t.TempDir(), "bash", `{"command":"sleep 2","timeout":5}`); err != nil {
		t.Fatalf("amb 5 s n'hi ha prou: %v", err)
	}
}

// El model ha de saber que pot demanar més temps.
func TestBashSpecOffersTheTimeout(t *testing.T) {
	for _, s := range SpecsAll() {
		if s.Name != "bash" {
			continue
		}
		props, _ := s.Parameters["properties"].(map[string]any)
		if _, ok := props["timeout"]; !ok || !strings.Contains(s.Description, "600") {
			t.Fatalf("l'eina bash ha d'oferir timeout fins a 600 s: %+v", s)
		}
		return
	}
	t.Fatal("no hi ha l'eina bash")
}

// Una cerca recursiva sense temps propi es talla aviat i diu com acotar-la;
// si la crida demana temps, el té.
func TestRecursiveSearchHasAShortDefault(t *testing.T) {
	abans := searchTimeout
	searchTimeout = time.Millisecond
	defer func() { searchTimeout = abans }()
	dir := t.TempDir()
	_, _, err := ExecCtx(context.Background(), "", dir, "bash", `{"command":"find . -name x"}`)
	if err == nil || !strings.Contains(err.Error(), "narrow the directory") {
		t.Fatalf("la cerca s'havia de tallar amb guia: %v", err)
	}
	if _, _, err := ExecCtx(context.Background(), "", dir, "bash", `{"command":"find . -name x","timeout":60}`); err != nil {
		t.Fatalf("amb temps propi no s'ha de tallar: %v", err)
	}
}
