package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gregal/internal/procs"
	"gregal/internal/tools"
)

// Engegar una app d'escriptori i mirar-la en una sola crida.
//
// Mesurat el 2026-12-04 amb una tasca llarga (un IDE en Rust amb egui): de
// 334 crides, 45 eren captures i 29 llançaments, i cada mirada en costava
// tres o quatre (matar la instància vella, engegar, sleep, screenshot):
// gairebé la meitat dels 70 minuts. bash_background amb capture fa tota la
// volta: engega, espera la finestra, la captura i tanca l'app.
//
// Va a bash_background i no a screenshot perquè executa una ordre: així hi
// passen tots els permisos de les ordres sense tocar-ne cap.

// titolDeFinestra neteja capture. Un model que el pren per la redirecció de
// la sortida («stdout», «both») no parla de cap finestra: el servidor que
// volia engegar esperava 45 segons i després es tancava.
func titolDeFinestra(capture string) string {
	t := strings.TrimSpace(capture)
	switch strings.ToLower(t) {
	case "stdout", "stderr", "both", "output", "true", "false", "none":
		return ""
	}
	return t
}

const (
	// capturaEspera és el que s'espera que l'app obri la finestra.
	capturaEspera = 45 * time.Second
	// capturaPinta és el que es deixa perquè la finestra es pinti.
	capturaPinta    = 1500 * time.Millisecond
	capturaPintaMax = 30 * time.Second
)

// tempsDePintar llegeix settle (segons): per defecte capturaPinta.
func tempsDePintar(settle float64) time.Duration {
	if settle <= 0 {
		return capturaPinta
	}
	return min(time.Duration(settle*float64(time.Second)), capturaPintaMax)
}

// engegaICaptura engega cmd en segon pla, espera una finestra nova amb
// title al títol, n'adjunta la captura i tanca el procés (o no, amb keep).
func engegaICaptura(ctx context.Context, session, dir, cmd, title string, settle float64, keep bool) (string, []string, error) {
	jaHiEren, err := tools.WindowIDs(ctx, title)
	if err != nil {
		return "", nil, err
	}
	p, err := Procs().StartCtx(ctx, session, dir, cmd)
	if err != nil {
		return "", nil, err
	}
	path, err := tools.ShotNewWindow(ctx, title, jaHiEren, capturaEspera, tempsDePintar(settle), p.IsRunning)
	if err != nil {
		out, err := senseFinestra(ctx, p, err)
		return out, nil, err
	}
	dataURL, err := tools.ReadImageDataURL(path)
	if err != nil {
		p.Kill()
		return "", nil, err
	}
	if keep && p.IsRunning() {
		return "captura adjunta: " + path + " · l'app continua en marxa amb id " + p.ID + " (tanca-la amb bash_kill)", []string{dataURL}, nil
	}
	p.Kill()
	return "captura adjunta: " + path + " · app tancada", []string{dataURL}, nil
}

// senseFinestra decideix què se'n fa, d'un procés que no ha obert cap
// finestra. Si encara corre pot ser bo (un servidor engegat amb capture per
// error): es deixa viu i es diu. Si ha petat, la seva sortida en sol ser el
// perquè.
func senseFinestra(ctx context.Context, p *procs.Proc, motiu error) (string, error) {
	if ctx.Err() == nil && p.IsRunning() {
		return fmt.Sprintf("engegat en segon pla amb id %s, sense captura (%v). Continua en marxa: llegeix-ne la sortida amb bash_output i tanca'l amb bash_kill si no el necessites.\n%s",
			p.ID, motiu, strings.TrimSpace(p.Tail(40))), nil
	}
	p.Kill()
	p.Wait(2 * time.Second)
	return "", fmt.Errorf("capture: %v\n%s\n%s", motiu, p.Describe(), strings.TrimSpace(p.Tail(40)))
}
