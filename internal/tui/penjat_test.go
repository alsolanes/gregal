package tui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Un proveïdor que accepta la connexió i no respon mai (el que fa un
// gateway amb el motor d'inferència caigut: 524 al cap de molt, o res).
func servidorPenjat(t *testing.T) *httptest.Server {
	t.Helper()
	fi := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-fi:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(fi); srv.Close() })
	return srv
}

func modelContraPenjat(t *testing.T) Model {
	t.Helper()
	srv := servidorPenjat(t)
	cfg := &config.Config{Language: "ca",
		Mode: "code",
		Roles: map[string]config.Role{
			"chat": {Provider: "p", Model: "m", ContextWindow: 32768},
			"code": {Provider: "p", Model: "m", ContextWindow: 32768},
		},
		Providers:   map[string]config.Provider{"p": {BaseURL: srv.URL}},
		Permissions: config.PermissionsCfg{Tools: map[string]string{}},
		Verify:      config.VerifyCfg{Mode: "off"},
		Agent:       config.AgentCfg{MaxSteps: 3},
	}
	m := New(cfg, "", llm.New(), "vtest")
	mod, _ := m.Update(tea.WindowSizeMsg{Width: 110, Height: 32})
	return mod.(Model)
}

// Esc mentre el proveïdor no respon ha d'aturar el torn de seguida, i la
// capçalera ha de quedar quieta. Si això falla, «ho he parat i la mar
// encara es mou» és exactament el que es veu.
func TestEscAturaProveidorPenjat(t *testing.T) {
	m := modelContraPenjat(t)
	mod, cmd := m.startAgent("hola, hi ha algú?")
	m = mod.(Model)
	if !m.busy || m.cancel == nil {
		t.Fatalf("el torn hauria d'estar en marxa amb cancel: busy=%v cancel=%v", m.busy, m.cancel != nil)
	}
	// El Batch porta el pas del model, el tick i la detecció de finestres;
	// s'executa tot en segon pla i es recull el missatge del pas.
	msgs := make(chan tea.Msg, 8)
	go func() {
		for _, c := range []tea.Cmd{cmd} {
			if c == nil {
				continue
			}
			recull(c, msgs)
		}
	}()
	// L'usuari s'espera un moment i prem Esc.
	time.Sleep(300 * time.Millisecond)
	mod, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = mod.(Model)
	if !m.cancelRequested {
		t.Fatal("Esc ha de demanar la cancel·lació")
	}
	// El pas ha de tornar de pressa (la petició s'ha d'haver tallat).
	var pas agentStepMsg
	esperant := time.After(5 * time.Second)
	for trobat := false; !trobat; {
		select {
		case msg := <-msgs:
			if p, ok := msg.(agentStepMsg); ok {
				pas, trobat = p, true
			}
		case <-esperant:
			t.Fatal("la petició al proveïdor penjat no s'ha tallat en 5 s: la cancel·lació no arriba a la xarxa")
		}
	}
	mod, _ = m.Update(pas)
	m = mod.(Model)
	if m.busy || m.agentActive || m.cancel != nil {
		t.Fatalf("després de cancel·lar no pot quedar res en marxa: busy=%v agent=%v cancel=%v", m.busy, m.agentActive, m.cancel != nil)
	}
	// Dos ticks més: la capçalera no pot canviar (res que es mogui).
	mod, _ = m.Update(streamTickMsg{})
	m = mod.(Model)
	cap1 := strings.SplitN(m.View(), "\n", 2)[0]
	mod, _ = m.Update(streamTickMsg{})
	m = mod.(Model)
	cap2 := strings.SplitN(m.View(), "\n", 2)[0]
	if cap1 != cap2 {
		t.Fatalf("la capçalera es mou després d'aturar:\n%s\n%s", nomesText(cap1), nomesText(cap2))
	}
	if tot := nomesText(strings.Join(m.lines, "\n")); !strings.Contains(tot, T("est.agentCancel")) {
		t.Fatal("ha de dir que s'ha cancel·lat")
	}
}

// recull executa una Cmd (i els Batch que porti a dins) i envia els
// missatges pel canal.
func recull(c tea.Cmd, out chan<- tea.Msg) {
	if c == nil {
		return
	}
	msg := c()
	switch v := msg.(type) {
	case tea.BatchMsg:
		for _, sub := range v {
			go recull(sub, out)
		}
	default:
		if msg != nil {
			out <- msg
		}
	}
}
