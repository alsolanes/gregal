package tui

import (
	"fmt"
	"strings"
	"time"
)

// Animacions de la marea. La identitat del TUI és el mar (escuma, onada,
// arena), així que el que es mou són onades i no pas spinners genèrics.
//
// Tot són funcions pures de (frame, amplada): View no hi guarda estat ni fa
// I/O, i es poden provar sense arrencar el programa. El frame és m.spin, que
// avança un tick cada 60 ms amb feina i cada 500 ms en repòs: per això les
// animacions vistoses només s'encenen quan hi ha alguna cosa a dir. En repòs
// el TUI es queda quiet a posta, que és una eina de treball i no una demo.

// windSpinnerFrames és el pols del vent quan l'agent treballa.
var windSpinnerFrames = []string{"·", "~", "≈", "≋", "≈", "~"}

// windWaveLine pinta la línia d'horitzó animada: la cresta de vent
// (·~≈≋≋≋≈~·) llisca suaument de dreta a esquerra (vent de gregal, NE)
// mentre hi ha feina en marxa. Sempre fa exactament width cel·les.
func windWaveLine(width, frame int) string {
	if width < 4 {
		return ""
	}
	period := width + len(waveCrest)
	// De dreta a esquerra: el vent bufa del nord-est.
	start := width - (frame % period)
	out := make([]rune, width)
	for i := range out {
		out[i] = '─'
	}
	var b strings.Builder
	crestStart, crestEnd := width, -1
	for i, r := range waveCrest {
		if idx := start + i; idx >= 0 && idx < width {
			out[idx] = r
			if idx < crestStart {
				crestStart = idx
			}
			if idx+1 > crestEnd {
				crestEnd = idx + 1
			}
		}
	}
	if crestStart < crestEnd {
		if crestStart > 0 {
			b.WriteString(waveStyle.Render(string(out[:crestStart])))
		}
		b.WriteString(projectStyle.Render(string(out[crestStart:crestEnd])))
		if crestEnd < width {
			b.WriteString(waveStyle.Render(string(out[crestEnd:])))
		}
		return b.String()
	}
	return waveStyle.Render(string(out))
}

// gaugeCells són els vuitens de bloc: donen resolució sub-cel·la al mesurador
// perquè el context es vegi pujar de mica en mica i no a salts d'una columna.
var gaugeCells = []rune("▏▎▍▌▋▊▉█")

// tideGauge pinta pct (0–100) en width columnes. Torna el text sense estil:
// el color del llindar ja el decideix qui el crida, que és on viuen els
// llindars de context. Per sobre del 80% l'última cel·la plena batega, que
// és l'avís que de seguida caldrà compactar.
func tideGauge(pct, width, frame int) string {
	if width <= 0 {
		return ""
	}
	pct = min(max(pct, 0), 100)
	eighths := pct * width * 8 / 100
	full := eighths / 8
	rest := eighths % 8
	var b strings.Builder
	for range full {
		b.WriteRune('█')
	}
	if full < width {
		if rest > 0 {
			b.WriteRune(gaugeCells[rest-1])
		} else {
			b.WriteRune('·')
		}
		for range width - full - 1 {
			b.WriteRune('·')
		}
	}
	out := []rune(b.String())
	if pct >= 80 && full > 0 && frame%2 == 1 {
		out[full-1] = '▓' // batec: ple → mig ple → ple
	}
	return string(out)
}

// elapsedShort dona la durada del torn en curt: "7s", "2m04s", "1h05m". Que
// es vegi quant fa que l'agent hi és treballant treu l'angoixa de no saber
// si s'ha penjat.
func elapsedShort(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Seconds())
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm%02ds", s/60, s%60)
	default:
		return fmt.Sprintf("%dh%02dm", s/3600, (s%3600)/60)
	}
}

// shorten retalla s a n runes posant "…" al final. Per a noms de projecte i
// branques que no caben a la capçalera.
func shorten(s string, n int) string {
	r := []rune(s)
	if n <= 1 || len(r) <= n {
		if len(r) <= n {
			return s
		}
		return "…"
	}
	return string(r[:n-1]) + "…"
}
