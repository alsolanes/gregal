package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gregal/internal/llm"
)

// La finestra del fill es resol a cada delegate, no en preparar-lo. El
// headless i la web criden SetupDelegate abans de sondejar el servidor: amb
// la finestra presa a l'arrencada, un servidor de la LAN quedava a 32k per
// defecte i el fill compactava cada pocs passos (un resum de 75 s cada
// vegada a un model local). Aquí la finestra apresa després del setup és
// petita: el fill l'ha de respectar i no deixar créixer el prompt.
func TestDelegateFinestraEsResolACadaCrida(t *testing.T) {
	dir := t.TempDir()
	var gran strings.Builder
	for i := 0; i < 600; i++ {
		fmt.Fprintf(&gran, "line %03d: some text that fills the context window\n", i)
	}
	if err := os.WriteFile(filepath.Join(dir, "big.txt"), []byte(gran.String()), 0o600); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	lectures, maxCos := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(string(raw), "handoff note") {
			_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"GOAL: read big.txt\nDONE: read it"},"finish_reason":"stop"}]}`)
			return
		}
		mu.Lock()
		if len(raw) > maxCos {
			maxCos = len(raw)
		}
		lectures++
		n := lectures
		mu.Unlock()
		if n <= 8 {
			args, _ := json.Marshal(fmt.Sprintf(`{"path":%q}`, filepath.Join(dir, "big.txt")))
			_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":"","tool_calls":[{"id":"c%d","type":"function","function":{"name":"read","arguments":%s}}]},"finish_reason":"tool_calls"}]}`, n, args)
			return
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"done"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()

	cfg := testCfg(srv.URL)
	// A l'arrencada, la finestra que se sap és una altra (aquí, una de
	// gran que no faria compactar mai).
	LearnWindow(srv.URL, "m", 200000)
	previousParallel := delegateParallelDefault.Load()
	SetupDelegate(cfg, llm.New())
	t.Cleanup(func() {
		delegateParallelDefault.Store(previousParallel)
		SetDelegateRunner(nil)
		ResetWindows()
	})
	// El servidor es sondeja després del setup (com fa Run) i té 24k.
	LearnWindow(srv.URL, "m", 24000)

	if _, _, err := ExecCtx(context.Background(), "session", dir, "delegate", `{"tasks":[{"prompt":"read big.txt several times"}]}`); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if lectures < 3 {
		t.Fatalf("el fill havia de fer diverses lectures: %d", lectures)
	}
	// Vuit lectures de ~32k caràcters són més de 250k al prompt si no es
	// compacta; amb la finestra de 24k s'ha de quedar molt per sota.
	if maxCos > 150000 {
		t.Fatalf("el fill ha fet servir la finestra de l'arrencada: prompt de %d bytes amb una finestra de 24k tokens", maxCos)
	}
	t.Logf("prompt màxim: %d bytes", maxCos)
}
