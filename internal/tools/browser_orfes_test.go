package tools

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Aquests tests engeguen processos de debò: el binari de test fa de Gregal
// («gregal»), de navegador («chrome») i de fill del navegador («renderer»).
// Els dos últims obren una connexió amb el test i no la tanquen mai: si es
// tanca, és que el procés ha mort, sense haver de mirar cap pid.
const (
	envPaper = "GREGAL_TEST_ORFES_PAPER"
	envAddr  = "GREGAL_TEST_ORFES_ADDR"
)

// paperDeProcesFals el crida TestMain abans de llegir els flags (els del
// Chrome no són flags de test). Fora d'aquests tests no fa res.
func paperDeProcesFals() {
	switch os.Getenv(envPaper) {
	case "":
		return
	case "gregal":
		_ = os.Setenv(envPaper, "chrome")
		if _, _, err := acquireOwnerChrome(OrdinadorLocal, true); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		in := bufio.NewReader(os.Stdin)
		if _, err := in.ReadString('\n'); err == nil {
			StopOwnedBrowsers()
			fmt.Println("aturats")
		}
		// Continua viu: el tancament net no pot dependre que el procés mori.
		_, _ = io.Copy(io.Discard, in)
	case "chrome":
		_ = os.Setenv(envPaper, "renderer")
		if err := exec.Command(os.Args[0]).Start(); err != nil {
			os.Exit(1)
		}
		connectaIEspera("chrome")
	case "renderer":
		connectaIEspera("renderer")
	}
	os.Exit(0)
}

func connectaIEspera(paper string) {
	c, err := net.Dial("tcp", os.Getenv(envAddr))
	if err != nil {
		os.Exit(1)
	}
	_, _ = fmt.Fprintln(c, paper)
	time.Sleep(time.Minute) // si el test falla, que no quedi per sempre
}

type gregalFals struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
	conns  map[string]net.Conn
}

func engegaGregalFals(t *testing.T) *gregalFals {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	g := &gregalFals{cmd: exec.Command(os.Args[0]), conns: map[string]net.Conn{}}
	g.cmd.Env = append(os.Environ(), envPaper+"=gregal", envAddr+"="+ln.Addr().String(),
		"GREGAL_BROWSER="+os.Args[0], "GREGAL_BROWSER_PROFILE="+t.TempDir())
	g.cmd.Stderr = os.Stderr
	if g.stdin, err = g.cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	out, err := g.cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	g.stdout = bufio.NewReader(out)
	if err := g.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = g.cmd.Process.Kill(); _ = g.cmd.Wait() })
	_ = ln.(*net.TCPListener).SetDeadline(time.Now().Add(20 * time.Second))
	for len(g.conns) < 2 {
		c, err := ln.Accept()
		if err != nil {
			t.Fatalf("el navegador fals no ha arrencat (%d de 2 processos): %v", len(g.conns), err)
		}
		t.Cleanup(func() { _ = c.Close() })
		_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
		var paper string
		if _, err := fmt.Fscanln(c, &paper); err != nil {
			t.Fatal(err)
		}
		g.conns[paper] = c
	}
	for paper, c := range g.conns {
		if haMort(c, 200*time.Millisecond) {
			t.Fatalf("%s ha mort abans d'hora", paper)
		}
	}
	return g
}

func haMort(c net.Conn, espera time.Duration) bool {
	_ = c.SetReadDeadline(time.Now().Add(espera))
	_, err := c.Read(make([]byte, 1))
	ne, ok := err.(net.Error)
	return err != nil && (!ok || !ne.Timeout())
}

func (g *gregalFals) comprovaTotMort(t *testing.T) {
	t.Helper()
	for paper, c := range g.conns {
		if !haMort(c, 10*time.Second) {
			t.Errorf("%s ha sobreviscut", paper)
		}
	}
}

// Si maten el Gregal a la força, el navegador i els seus fills cauen amb ell.
func TestNavegadorNoSobreviuUnKillDelGregal(t *testing.T) {
	g := engegaGregalFals(t)
	if err := g.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	g.comprovaTotMort(t)
}

// El tancament net atura tot l'arbre encara que el Gregal continuï viu.
func TestStopOwnedBrowsersTancaTotLArbre(t *testing.T) {
	g := engegaGregalFals(t)
	_, _ = fmt.Fprintln(g.stdin, "atura")
	if s, err := g.stdout.ReadString('\n'); err != nil {
		t.Fatalf("StopOwnedBrowsers no ha tornat: %q %v", s, err)
	}
	g.comprovaTotMort(t)
}
