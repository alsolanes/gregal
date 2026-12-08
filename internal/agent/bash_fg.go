package agent

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gregal/internal/procs"
	"gregal/internal/tools"
)

// Un bash que no acaba no bloqueja el torn.
//
// Abans, `node server.js`, uns tests que deixaven el servidor obert o
// `servidor & curl …` feien esperar el torn fins al timeout de la crida, i el
// missatge del timeout deia «torna-hi amb un timeout més gran (fins a 600 s)»:
// en una app de tasques el model va esperar 2, 3, 10 i 2 minuts seguits
// (18 dels 21 minuts de la feina) amb el model aturat. Ara, quan la crida es
// pot llegir després (bash_output a la llista d'eines), l'ordre que encara
// corre quan s'acaba l'espera no es mata ni s'espera: passa a segon pla amb
// tot el que ha escrit, i el model decideix (fer-la servir, esperar-la amb
// bash_output o aturar-la amb bash_kill). L'espera s'acaba al timeout de la
// crida, després de bashSilence sense escriure res, o poc després que digui que
// escolta en un port.

type bashDetachKey struct{}

// WithBashDetach marca que el torn té bash_output i bash_kill: una ordre de
// bash que no acaba pot passar a segon pla en lloc de bloquejar el pas.
func WithBashDetach(ctx context.Context) context.Context {
	return context.WithValue(ctx, bashDetachKey{}, true)
}

func bashDetachOn(ctx context.Context) bool {
	v, _ := ctx.Value(bashDetachKey{}).(bool)
	return v
}

var (
	// bashSilence: una ordre que fa aquesta estona que no escriu res i encara
	// corre passa a segon pla (no es perd res: segueix corrent).
	bashSilence = 30 * time.Second
	// bashServerQuiet: després d'una línia de servidor a punt («listening on»),
	// aquesta estona en silenci ja vol dir que és un servidor esperant.
	bashServerQuiet = 3 * time.Second
	bashTick        = 200 * time.Millisecond
)

var serverReadyRe = regexp.MustCompile(`(?i)\b(listening|escoltant)\b|\bserv(er|ing|idor)\b.{0,40}\b(on|at|running|started|ready|engegat|a punt)\b|\b(running|ready) (on|at)\b|\blocal:\s+https?://|https?://(localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\])(:\d+)?`)

// bashForeground executa una ordre de bash i l'espera com sempre; si
// encara corre quan s'acaba l'espera, la deixa en segon pla.
func bashForeground(ctx context.Context, session, dir, cmd string, timeout time.Duration) (string, error) {
	if timeout <= 0 {
		timeout = tools.DefaultTimeout
	}
	p, err := Procs().StartEnv(ctx, session, procDirOr(dir), cmd, tools.ExtraEnv(ctx))
	if err != nil {
		return "", err
	}
	start := time.Now()
	lastN, lastAt := 0, start
	ready := false
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	tick := time.NewTicker(bashTick)
	defer tick.Stop()
	why := ""
	for why == "" {
		select {
		case <-p.Done():
			return bashFinished(dir, p)
		case <-ctx.Done():
			p.Kill()
			<-p.Done()
			text := tools.TrimBashOutput(dir, p.Text())
			Procs().Forget(p.ID)
			if errors.Is(ctx.Err(), context.Canceled) {
				return text, fmt.Errorf("stopped by the user")
			}
			return text, fmt.Errorf("the turn ran out of time while the command was running")
		case <-deadline.C:
			why = fmt.Sprintf("the %s wait of this call is over", timeout.Round(time.Second))
		case now := <-tick.C:
			if n := p.Total(); n != lastN {
				if !ready && serverReadyRe.MatchString(newLines(p, lastN)) {
					ready = true
				}
				lastN, lastAt = n, now
				continue
			}
			quiet := now.Sub(lastAt)
			switch {
			case ready && quiet >= bashServerQuiet:
				why = "it says it is listening and then waits, like a server"
			case quiet >= bashSilence:
				why = fmt.Sprintf("no output for %d seconds", int(quiet.Seconds()))
			}
		}
	}
	// Pot haver acabat just ara.
	if p.Wait(50 * time.Millisecond) {
		return bashFinished(dir, p)
	}
	secs := int(time.Since(start).Seconds())
	text := tools.TrimBashOutput(dir, p.Text())
	if strings.TrimSpace(text) == "" {
		text = "(no output yet)\n"
	}
	return text + fmt.Sprintf("[Still running after %ds (%s), so it was moved to the background as %s: it keeps running and nothing was lost. "+
		"If it is a server or a watcher it never ends by itself: use it now (curl) and stop it with bash_kill {\"id\":%q} when you are done; to leave an app running for the user, use the app tool instead. "+
		"If it is a build or a test run, get the result with bash_output {\"id\":%q,\"wait\":300}. "+
		"If it should have finished already (tests that leave a server or a handle open), stop it with bash_kill and fix the cause; do not run it again in the foreground with a larger timeout.]",
		secs, why, p.ID, p.ID, p.ID), nil
}

// bashFinished torna el resultat d'una ordre acabada com l'eina bash: la
// sortida retallada i, si el codi no és 0, l'error «exit: …».
func bashFinished(dir string, p *procs.Proc) (string, error) {
	text := tools.TrimBashOutput(dir, p.Text())
	code := 0
	if p.Exit != nil {
		code = *p.Exit
	}
	Procs().Forget(p.ID)
	if code != 0 {
		return text, fmt.Errorf("exit: exit status %d\n%s", code, text)
	}
	return text, nil
}

// newLines és el text de les línies que han arribat després de la from.
func newLines(p *procs.Proc, from int) string {
	lines, _, _ := p.Output(from)
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l.Text)
		b.WriteByte('\n')
	}
	return b.String()
}
