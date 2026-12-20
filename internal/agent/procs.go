package agent

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"gregal/internal/procs"
)

// H3/G8 — processos en segon pla per a l'agent. El bash normal té 30
// segons; això és el que fa possible `npm run dev`, un build sencer o una
// suite de tests llarga sense bloquejar el torn.

var (
	procOnce  sync.Once
	procStore *procs.Store
	// procSession és l'etiqueta de sessió que porten els processos que
	// engega l'agent des del TUI o el headless. El servidor web hi posa
	// l'id de la seva sessió amb StartProc.
	procSession = "agent"
)

// Procs retorna el magatzem de processos en segon pla del procés.
func Procs() *procs.Store {
	procOnce.Do(func() { procStore = procs.New() })
	return procStore
}

// procDir és on s'engeguen: el directori de treball actual.
func procDir() string {
	d, err := os.Getwd()
	if err != nil {
		return "."
	}
	return d
}

// procDirOr és el directori on s'engega un procés de segon pla: el de la
// sessió si en sap, i si no el del procés. Abans sempre el del procés, o
// sigui que un `npm run dev` d'una pestanya que havia canviat de projecte
// arrencava a l'altre.
func procDirOr(dir string) string {
	if strings.TrimSpace(dir) != "" {
		return dir
	}
	return procDir()
}

// maxEsperaProces és el màxim que bash_output pot esperar en una crida: el
// mateix ordre que un test llarg, i prou curt perquè un procés penjat no
// deixi el torn quiet massa estona.
const maxEsperaProces = 300

// esperaProces és el wait/until de bash_output. Torna una línia que diu
// com ha acabat l'espera, perquè el model no torni a esperar a cegues.
func esperaProces(ctx context.Context, p *procs.Proc, segons float64, until string) string {
	if segons <= 0 {
		segons = 60
	}
	if segons > maxEsperaProces {
		segons = maxEsperaProces
	}
	t0 := time.Now()
	motiu := waitBackground(ctx, p, time.Duration(segons*float64(time.Second)), until)
	fet := time.Since(t0).Round(100 * time.Millisecond)
	switch motiu {
	case "matched":
		return fmt.Sprintf("(waited %s: the output contains %q)\n", fet, until)
	case "exited":
		return fmt.Sprintf("(waited %s: the process finished)\n", fet)
	case "listening":
		return fmt.Sprintf("(waited %s: still running. The output suggests a listening server. Test the endpoint now. This does not confirm success. If you need a later marker, specify until.)\n", fet)
	case "cancelled":
		return fmt.Sprintf("(wait interrupted after %s. The process was not stopped.)\n", fet)
	case "timeout":
		return fmt.Sprintf("(waited %s: still running. Check the output for progress or a ready server before waiting again. For a server, test the endpoint now instead of waiting for exit. If stalled, diagnose the blocker.)\n", fet)
	}
	return ""
}

// Require a service announcement, not just a localhost URL printed by a
// test or an HTTP client. Explicit markers always take precedence.
var listeningRe = regexp.MustCompile(`(?i)\b(listening|escoltant)\b.{0,50}(\d{2,5}|https?://)|\b(local:|(?:running|serving|ready) (?:on|at))\s+https?://|\b(?:server|servidor)\b.{0,35}\b(?:started|running|engegat)\b.{0,40}(:\d+|port \d+)`)

func waitBackground(ctx context.Context, p *procs.Proc, d time.Duration, until string) string {
	if until != "" || d <= bashServerQuiet {
		return p.WaitFor(ctx, d, until)
	}
	limit := time.NewTimer(d)
	defer limit.Stop()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	count, lastChange := p.Total(), time.Now()
	checked := false
	for {
		select {
		case <-ctx.Done():
			return "cancelled"
		case <-p.Done():
			return "exited"
		case <-limit.C:
			return "timeout"
		case now := <-tick.C:
			if n := p.Total(); n != count {
				count, lastChange, checked = n, now, false
			}
			if !checked && count > 0 && now.Sub(lastChange) >= bashServerQuiet {
				checked = true
				if listeningRe.MatchString(p.Tail(8)) && p.Total() == count && p.IsRunning() {
					return "listening"
				}
			}
		}
	}
}
