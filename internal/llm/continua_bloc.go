package llm

import "strings"

// Continuació a dins d'un bloc de codi. Quan una resposta es talla per
// max_tokens a mig bloc (el JSON d'una targeta ```gregal-compare, un fitxer),
// alguns models (GLM) obren la continuació amb una tanca nova: «```\nmica
// més…». Enganxat al tros d'abans, aquell ``` tanca el bloc a mitja paraula i
// la resta del contingut queda com a text: la targeta sortia com un bloc de
// codi amb mig JSON i la resta com a paràgraf. Aquí es treu la tanca d'obertura
// de la continuació perquè el bloc continuï sencer.

// llargadaInfoMax és fins on s'espera el salt de línia d'una tanca d'obertura
// («```gregal-compare»): més enllà, la línia no és una tanca.
const llargadaInfoMax = 40

// blocObert diu si el text acaba amb un bloc de codi obert (una tanca a
// principi de línia sense la seva parella).
func blocObert(text string) bool {
	obert := false
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimLeft(l, " \t"), "```") {
			obert = !obert
		}
	}
	return obert
}

// talladaObertura decideix quant s'ha de treure del principi d'una
// continuació (tros) que segueix acc, que té un bloc obert. Torna el nombre
// de bytes a treure i si ja es pot decidir amb el que ha arribat; final diu
// que no n'arribarà més.
//
// Es treu una línia «```info» al començament (i l'espai d'abans) si és una
// obertura: porta llengua, o el tall era a mitja línia i la tanca no va en
// una línia pròpia. Un «```» sol després d'un salt de línia és el tancament
// del bloc i es queda.
func talladaObertura(acc, tros string, final bool) (int, bool) {
	i := 0
	for i < len(tros) && strings.IndexByte(" \t\r\n", tros[i]) >= 0 {
		i++
	}
	resta := tros[i:]
	// Encara pot ser el començament d'una tanca: s'espera.
	if !final && strings.HasPrefix("```", resta) && len(resta) < 3 {
		return 0, false
	}
	if !strings.HasPrefix(resta, "```") {
		return 0, true
	}
	return liniaObertura(acc, tros, i, final)
}

// liniaObertura acaba la decisió de talladaObertura quan tros, a partir de
// i, comença per «```».
func liniaObertura(acc, tros string, i int, final bool) (int, bool) {
	resta := tros[i:]
	nl := strings.IndexByte(resta, '\n')
	if nl < 0 {
		if len(resta) > 3+llargadaInfoMax || final {
			return 0, true
		}
		return 0, false
	}
	info := strings.TrimSpace(resta[3:nl])
	if strings.Contains(info, "`") || len(info) > llargadaInfoMax {
		return 0, true
	}
	aMitjaLinia := !strings.HasSuffix(acc, "\n") && !strings.Contains(tros[:i], "\n")
	if info == "" && !aMitjaLinia {
		return 0, true
	}
	return i + nl + 1, true
}

// juntaTros és la continuació tros tal com s'ha d'afegir a acc.
func juntaTros(acc, tros string) string {
	n, _ := talladaObertura(acc, tros, true)
	return tros[n:]
}

// filtreTros fa el mateix que juntaTros amb el text que arriba en directe:
// guarda el començament fins que es pot decidir i després ho deixa passar.
type filtreTros struct {
	acc     string
	out     func(string)
	pendent strings.Builder
	decidit bool
}

func (f *filtreTros) token(s string) {
	if f.decidit {
		f.out(s)
		return
	}
	f.pendent.WriteString(s)
	n, ok := talladaObertura(f.acc, f.pendent.String(), false)
	if !ok {
		return
	}
	f.decidit = true
	if r := f.pendent.String()[n:]; r != "" {
		f.out(r)
	}
}

// buida deixa anar el que quedi guardat quan la crida s'acaba.
func (f *filtreTros) buida() {
	if f.decidit {
		return
	}
	f.decidit = true
	if r := juntaTros(f.acc, f.pendent.String()); r != "" {
		f.out(r)
	}
}
