package agent

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/llm"
)

func projecteDe(t *testing.T, n int) string {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i < n; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%d.go", i)), []byte("package x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// El -p passa per RunAmbVerificacio: la suma de rondes no ha de perdre ni
// els temps ni l'explorador (abans timings sortia a zero al JSON).
func TestSumaRondaConservaTimingsIExplorador(t *testing.T) {
	r1 := RunResult{Explorer: true, ExplorerReport: "a.go:1", Interrupted: "x", DoomHits: 1,
		Timings: RunTimings{Total: 100, Explore: 40, Model: 50, ModelMax: 30, ModelCalls: 2}}
	acum := sumaRonda(RunResult{}, r1, 1, false)
	if !acum.Explorer || acum.ExplorerReport != "a.go:1" || acum.Interrupted != "x" || acum.DoomHits != 1 {
		t.Fatalf("camps perduts: %+v", acum)
	}
	acum = sumaRonda(acum, RunResult{Timings: RunTimings{Total: 10, Model: 5, ModelMax: 45, ModelCalls: 1}}, 2, true)
	tm := acum.Timings
	if tm.Total != 110 || tm.Explore != 40 || tm.Model != 55 || tm.ModelMax != 45 || tm.ModelCalls != 3 {
		t.Fatalf("timings: %+v", tm)
	}
	if acum.Interrupted != "" || !acum.Explorer {
		t.Fatalf("interrupted és el de l'última ronda; l'explorador es conserva: %+v", acum)
	}
}

// Una pregunta en mode inspect al -p: l'explorador corre abans del primer
// pas i el coordinador rep l'informe dins de la tasca. En mode code, no.
func TestRunNonInteractiveInspectComencaAmbExplorador(t *testing.T) {
	dir := projecteDe(t, scoutMinFitxers+5)
	var cridesFill atomic.Int32
	stubRunner(t, func(ctx context.Context, prompt string) (string, error) {
		cridesFill.Add(1)
		return "Run is at f3.go:1", nil
	})
	var primer atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		body, _ := io.ReadAll(r.Body)
		primer.CompareAndSwap(nil, string(body))
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"f3.go:1"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()
	cfg := testCfg(srv.URL)
	q := "Where is the Run function defined and who calls it?"
	res, err := RunNonInteractiveOpts(context.Background(), llm.New(), cfg, RunOpts{Task: q, Mode: ModeInspect, MaxSteps: 5, Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Explorer || res.ExplorerReport != "Run is at f3.go:1" || cridesFill.Load() != 1 {
		t.Fatalf("explorador: %+v (fills %d)", res, cridesFill.Load())
	}
	if b, _ := primer.Load().(string); !strings.Contains(b, "EXPLORER REPORT") || !strings.Contains(b, "Run is at f3.go:1") {
		t.Fatalf("el coordinador no ha rebut l'informe: %s", b)
	}
	if res.Steps != 1 {
		t.Fatalf("amb l'informe, una resposta directa: %d passos", res.Steps)
	}
	res, err = RunNonInteractiveOpts(context.Background(), llm.New(), cfg, RunOpts{Task: q, Mode: ModeCode, MaxSteps: 5, Dir: dir})
	if err != nil || res.Explorer || cridesFill.Load() != 1 {
		t.Fatalf("en mode code no hi ha explorador: %+v %v", res, err)
	}
}
