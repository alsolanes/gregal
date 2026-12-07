package agent

import (
	"context"
	"errors"
	"strings"
	"time"

	"gregal/internal/llm"
)

// reintentsPas compta les fallades SEGUIDES del pas del Loop (es posa a zero
// en un pas bo): una tirada llarga que es recupera d'un tall no ha de morir al
// següent, com al motor.
type reintentsPas struct{ stream, tallada, caiguda int }

// reintentaPas decideix si una fallada del pas es pot reintentar tal qual, com
// fa el motor, en comptes de tancar el torn amb una síntesi parcial. Torna
// l'historial a reenviar i true si cal tornar a demanar el mateix pas.
//
//   - Stream tallat abans del senyal final: res no s'ha executat; fins a 2.
//   - Crida tallada per max_tokens: el model rep la guia de fer-ho per parts
//     (i el seu text parcial, si n'hi ha); fins a 2.
//   - Caiguda del proveïdor amb feina feta (i > 0): s'espera
//     (EsperesCaiguda) i es reintenta. Sense feina feta l'error és de
//     configuració i s'ha de dir de seguida.
//
// Mai amb el torn cancel·lat. Qualsevol altra cosa torna false.
func (l *Loop) reintentaPas(ctx context.Context, hist []llm.Message, content string, err error, i int, r *reintentsPas) ([]llm.Message, bool) {
	if ctx.Err() != nil {
		return hist, false
	}
	var tall *llm.StreamInterruptedError
	if errors.As(err, &tall) && r.stream < 2 {
		r.stream++
		return hist, true
	}
	var tallada *llm.CallTruncatedError
	if errors.As(err, &tallada) && r.tallada < 2 {
		r.tallada++
		if content != "" {
			hist = append(hist, llm.Message{Role: "assistant", Content: content})
		}
		return append(hist, llm.Message{Role: "user", Content: GuiaCridaTallada(tallada.Tool)}), true
	}
	if i > 0 && r.caiguda < len(EsperesCaiguda) && caigudaPasLlarg(err) {
		espera := EsperesCaiguda[r.caiguda]
		r.caiguda++
		select {
		case <-ctx.Done():
			return hist, false
		case <-time.After(espera):
		}
		return hist, true
	}
	return hist, false
}

// caigudaPasLlarg diu si l'error és una caiguda del proveïdor que val la pena
// esperar. Un pas que ha esgotat el seu propi temps (els passos dels vents
// tenen un límit de 15 minuts) NO ho és, encara que el torn continuï viu:
// esperar-hi i repetir-lo sumaria hores a una petició que ja ha trigat massa.
func caigudaPasLlarg(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "deadline exceeded") {
		return false
	}
	return caigudaProveidor(err)
}
