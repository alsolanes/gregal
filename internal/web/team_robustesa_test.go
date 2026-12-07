package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/config"
)

// Un run que no dona senyals de vida s'ha de tallar: si el proveïdor penja,
// no podem esperar els 45 minuts.
func TestVigilaEstancTallaaSenseProgres(t *testing.T) {
	ctx, _, atura := vigilaEstanc(context.Background(), 80*time.Millisecond)
	defer atura()
	select {
	case <-ctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("el gos guardià no ha tallat un run sense progrés")
	}
	if !errors.Is(context.Cause(ctx), errTeamEstancat) {
		t.Fatalf("el motiu hauria de ser estancament, i és %v", context.Cause(ctx))
	}
}

// Mentre arribin senyals de progrés, el run ha de poder durar molt més que el
// llindar d'estancament: una feina llarga i productiva no mor pel rellotge.
func TestVigilaEstancDeixaViureUnaFeinaLlarga(t *testing.T) {
	ctx, toc, atura := vigilaEstanc(context.Background(), 120*time.Millisecond)
	defer atura()
	fi := time.Now().Add(600 * time.Millisecond)
	for time.Now().Before(fi) {
		toc()
		time.Sleep(20 * time.Millisecond)
	}
	if ctx.Err() != nil {
		t.Fatalf("no havia de tallar-se mentre hi ha progrés: %v", context.Cause(ctx))
	}
}

// Un model lent però viu (deltes petits durant més que el límit
// d'estancament) no és un model penjat: el run ha d'acabar, no encallar-se.
func TestVigilaEstancModelDeixaViureUnModelLentQueStreamaDeltes(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		for i := 0; i < 10; i++ {
			_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n\n")
			fl.Flush()
			time.Sleep(250 * time.Millisecond)
		}
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
		fl.Flush()
	}))
	defer provider.Close()
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	// 2,5 s de stream amb un límit d'1,2 s: només viu si els deltes compten.
	ctx, _, atura := vigilaEstancModel(context.Background(), 1200*time.Millisecond)
	defer atura()
	out, _, err := s.runTeamSeat(ctx, s.cfg, role, teamSeat{Agentic: true, Mode: agent.ModeInspect, Tools: []string{"read"}, MaxSteps: 2}, t.TempDir(), "English", "researcher", "x", false, func(string, any) {}, nil)
	if err != nil || !strings.Contains(out, "x") {
		t.Fatalf("un model que streama no s'ha de donar per encallat: out=%q err=%v cause=%v", out, err, context.Cause(ctx))
	}
}

// El contrari: un proveïdor que no envia res continua encallant el run.
func TestVigilaEstancModelTallaUnModelQueNoEnviaRes(t *testing.T) {
	acabat := make(chan struct{})
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-acabat:
		}
	}))
	defer provider.Close()
	defer close(acabat)
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"p": {BaseURL: provider.URL}}
	role := config.Role{Provider: "p", Model: "m", MaxTokens: 4096, ContextWindow: 32768}
	ctx, _, atura := vigilaEstancModel(context.Background(), 1200*time.Millisecond)
	defer atura()
	_, _, err := s.runTeamSeat(ctx, s.cfg, role, teamSeat{Agentic: true, Mode: agent.ModeInspect, Tools: []string{"read"}, MaxSteps: 2}, t.TempDir(), "English", "researcher", "x", false, func(string, any) {}, nil)
	if err == nil || !errors.Is(context.Cause(ctx), errTeamEstancat) {
		t.Fatalf("un proveïdor mut s'ha de tallar: err=%v cause=%v", err, context.Cause(ctx))
	}
}
