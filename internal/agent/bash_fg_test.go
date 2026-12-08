package agent

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"
)

var bgIDRe = regexp.MustCompile(`moved to the background as (p\d+)`)

func detachedID(t *testing.T, out string) string {
	t.Helper()
	m := bgIDRe.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no ha passat a segon pla: %q", out)
	}
	p := Procs().Get(m[1])
	if p == nil || !p.IsRunning() {
		t.Fatalf("%s havia de seguir corrent", m[1])
	}
	t.Cleanup(func() { Procs().Kill(m[1]) })
	return m[1]
}

// Un servidor engegat amb bash (o uns tests que el deixen obert) no fa
// esperar el torn fins al timeout: quan diu que escolta i calla, passa a
// segon pla i es pot fer servir i aturar.
func TestBashServerMovesToTheBackgroundInsteadOfBlocking(t *testing.T) {
	ctx := WithBashDetach(context.Background())
	t0 := time.Now()
	out, _, err := ExecCtx(ctx, "s-bg", t.TempDir(), "bash", `{"command":"echo 'Server listening on http://127.0.0.1:34567'; sleep 60","timeout":600}`)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if d := time.Since(t0); d > 15*time.Second {
		t.Fatalf("ha esperat %v", d)
	}
	if !strings.Contains(out, "listening on http://127.0.0.1:34567") || !strings.Contains(out, "bash_kill") {
		t.Fatalf("sortida = %q", out)
	}
	id := detachedID(t, out)
	k, _, err := ExecCtx(ctx, "s-bg", "", "bash_kill", `{"id":"`+id+`"}`)
	if err != nil || !strings.Contains(k, id) {
		t.Fatalf("bash_kill: %q %v", k, err)
	}
}

// Una ordre que calla massa estona tampoc bloqueja: segueix corrent.
func TestBashSilentCommandMovesToTheBackground(t *testing.T) {
	old := bashSilence
	bashSilence = time.Second
	defer func() { bashSilence = old }()
	ctx := WithBashDetach(context.Background())
	out, _, err := ExecCtx(ctx, "s-bg", t.TempDir(), "bash", `{"command":"sleep 30"}`)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	detachedID(t, out)
	if !strings.Contains(out, "no output for") || !strings.Contains(out, "bash_output") {
		t.Fatalf("sortida = %q", out)
	}
}

// El timeout de la crida ja no mata l'ordre: la deixa en segon pla.
func TestBashTimeoutKeepsTheCommandRunning(t *testing.T) {
	ctx := WithBashDetach(context.Background())
	out, _, err := ExecCtx(ctx, "s-bg", t.TempDir(), "bash", `{"command":"while true; do echo tic; sleep 0.2; done","timeout":1}`)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	detachedID(t, out)
	if !strings.Contains(out, "tic") || !strings.Contains(out, "wait of this call is over") {
		t.Fatalf("sortida = %q", out)
	}
}

// Una ordre que acaba torna com sempre, amb el codi de sortida, i no queda a
// la llista de processos en segon pla.
func TestBashFinishedCommandIsLikeBefore(t *testing.T) {
	ctx := WithBashDetach(context.Background())
	out, _, err := ExecCtx(ctx, "s-fi", t.TempDir(), "bash", `{"command":"echo hola; echo avis 1>&2; exit 3"}`)
	if err == nil || !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(out, "hola") || !strings.Contains(out, "avis") {
		t.Fatalf("sortida = %q", out)
	}
	if ok, _, err := ExecCtx(ctx, "s-fi", t.TempDir(), "bash", `{"command":"echo be"}`); err != nil || strings.TrimSpace(ok) != "be" {
		t.Fatalf("ordre bona: %q %v", ok, err)
	}
	if l := Procs().List("s-fi"); len(l) != 0 {
		t.Fatalf("les ordres acabades no són processos en segon pla: %+v", l)
	}
}

// Aturar el torn atura l'ordre.
func TestBashStopsWhenTheTurnIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(WithBashDetach(context.Background()))
	go func() {
		time.Sleep(500 * time.Millisecond)
		cancel()
	}()
	_, _, err := ExecCtx(ctx, "s-ca", t.TempDir(), "bash", `{"command":"sleep 30"}`)
	if err == nil || !strings.Contains(err.Error(), "stopped by the user") {
		t.Fatalf("err = %v", err)
	}
	for _, sn := range Procs().List("s-ca") {
		if sn.Running {
			t.Fatalf("ha quedat corrent: %+v", sn)
		}
	}
}
