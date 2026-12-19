//go:build jupyterlive

// La prova contra un Jupyter Server de debò: go test -tags jupyterlive
// ./internal/jupyter. Necessita uv i, la primera vegada, xarxa.

package jupyter

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestLiveServer engega un Jupyter Server de debò amb uv i hi executa codi.
// La primera vegada uv baixa jupyter-server i ipykernel.
func TestLiveServer(t *testing.T) {
	dir := t.TempDir()
	// Sense el matplotlibrc de qui prova: el kernel ha de rebre el de la casa.
	t.Setenv("MATPLOTLIBRC", "")
	t.Setenv("MPLCONFIGDIR", t.TempDir())
	m := &Manager{servers: map[string]*server{}, starting: map[string]chan struct{}{}}
	defer m.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	conn := liveConn(ctx, t, m, dir)
	s, err := conn.Client.Session(ctx, conn.Rel, "python3")
	if err != nil {
		t.Fatal(err)
	}
	k, err := conn.Client.Connect(ctx, s.Kernel.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = k.Close() }()
	run := func(code string, timeout time.Duration) (string, string) {
		t.Helper()
		r, err := k.Execute(ctx, code, timeout)
		if err != nil {
			t.Fatal(err)
		}
		text, _ := OutputsSummary("c", r.Outputs)
		return r.Status, text
	}
	if st, text := run("x = 6 * 7\nprint('hola')\nx", time.Minute); st != "ok" || !strings.Contains(text, "hola") || !strings.Contains(text, "42") {
		t.Fatalf("status %s:\n%s", st, text)
	}
	if st, text := run("while True:\n    pass", 2*time.Second); st != "timeout" || !strings.Contains(text, "KeyboardInterrupt") {
		t.Fatalf("status %s:\n%s", st, text)
	}
	// Després de l'interrupt el kernel continua viu amb el seu estat.
	if _, text := run("x + 1", 30*time.Second); !strings.Contains(text, "43") {
		t.Fatalf("state lost:\n%s", text)
	}
	// L'estil de la casa arriba al kernel, també amb el backend inline.
	style := "%matplotlib inline\nimport matplotlib.pyplot as plt\nfig, ax = plt.subplots()\nax.plot([1, 2])\n" +
		"print(plt.rcParams['axes.prop_cycle'].by_key()['color'][0], tuple(float(v) for v in fig.get_size_inches()), plt.rcParams['axes.spines.top'], fig.dpi)"
	if st, text := run(style, 2*time.Minute); st != "ok" || !strings.Contains(text, "#257de0 (8.0, 4.5) False 110.0") {
		t.Fatalf("house style not applied (%s):\n%s", st, text)
	}
	if st, text := run("1/0", 30*time.Second); st != "error" || !strings.Contains(text, "ZeroDivisionError") || strings.Contains(text, "\x1b[") {
		t.Fatalf("status %s:\n%s", st, text)
	}
}

// liveConn engega el servidor i comprova que n'hi ha un per projecte, que
// només escolta a 127.0.0.1 i que el fitxer per a VS Code porta el token.
func liveConn(ctx context.Context, t *testing.T, m *Manager, dir string) Conn {
	t.Helper()
	nbPath := filepath.Join(dir, "sub", "prova.ipynb")
	conn, err := m.For(ctx, dir, nbPath)
	if err != nil {
		t.Fatal(err)
	}
	if conn.Rel != "sub/prova.ipynb" || !strings.HasPrefix(conn.URL, "http://127.0.0.1:") {
		t.Fatalf("conn = %+v", conn)
	}
	if raw, _ := os.ReadFile(conn.Info); conn.Info != "" && !strings.Contains(string(raw), "?token=") {
		t.Fatalf("info file: %s", raw)
	}
	if again, err := m.For(ctx, dir, nbPath); err != nil || again.Client != conn.Client {
		t.Fatal("one server per project")
	}
	return conn
}
