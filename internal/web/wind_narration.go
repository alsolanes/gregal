package web

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Només text de seguiment que el model ha dit públicament abans d'una
// eina. Mai raonament intern, preguntes de permís o la resposta final.
const windProgressKind = "progress"

// An acknowledgement is visible in the conversation but cannot complete a
// detached turn. Clients can recognize it even if the SSE done event was lost.
const windPendingKind = "pending"

// tornText recull el que un vent escriu abans de cada fita del torn (una eina,
// un canvi de fase) i en treu les narracions que no formen part de la resposta
// final. Serveix perquè, quan l'app recarrega la conversa de l'historial, el
// que ja s'havia llegit no desaparegui: abans només es desava la resposta final
// i la narració es perdia.
type tornText struct {
	segs []string
	cur  strings.Builder
}

func (t *tornText) token(s string) { t.cur.WriteString(s) }

// fita tanca el tram obert. Es crida a cada canvi de fase del torn.
func (t *tornText) fita() {
	if s := strings.TrimSpace(t.cur.String()); s != "" {
		t.segs = append(t.segs, s)
	}
	t.cur.Reset()
}

// narracions retorna els trams que queden fora de la resposta final. Els que ja
// hi són (el darrer tram sol ser la mateixa resposta) no es repeteixen.
func (t *tornText) narracions(reply string) []string {
	t.fita()
	r := strings.TrimSpace(reply)
	out := make([]string, 0, len(t.segs))
	for _, s := range t.segs {
		if r != "" && strings.Contains(r, s) {
			continue
		}
		// «Ho busco.» i tot seguit «Miro els números abans de dir res»: el
		// model s'anuncia dues vegades quan se li recorda que faci el que ha
		// dit. Dels anuncis seguits només en queda l'últim, que és el que
		// va acabar fent.
		if n := len(out); n > 0 && anunciCurt(out[n-1]) && anunciCurt(s) {
			out[n-1] = embedImageLinks(s)
			continue
		}
		out = append(out, embedImageLinks(s))
	}
	return out
}

// anunciCurt: una frase de «ara ho miro», no contingut. Un sol paràgraf curt,
// sense llistes, taules, blocs ni enllaços.
func anunciCurt(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && len([]rune(s)) <= 220 && !strings.ContainsAny(s, "\n|`") && !strings.Contains(s, "](")
}

// ambNarracions posa la narració davant del text final d'una veu (rotllana: el
// missatge és d'un sol vent, així que hi cap tot el que ha dit).
func ambNarracions(narracions []string, reply string) string {
	if len(narracions) == 0 {
		return reply
	}
	parts := append(append([]string(nil), narracions...), strings.TrimSpace(reply))
	out := make([]string, 0, len(parts))
	for i, p := range parts {
		// Els anuncis («Ho busco.») ja han fet la seva feina mentre es veia
		// treballar el vent: desats davant de la resposta, cada missatge
		// començava amb una o dues frases que no deien res.
		if i < len(parts)-1 && anunciCurt(p) {
			continue
		}
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n\n")
}

// capitalized treu els espais i posa en majúscula la primera lletra: el que
// queda després de tallar «BLOCKED:» començava en minúscula («el joc està fet…»).
func capitalized(s string) string {
	s = strings.TrimSpace(s)
	first, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(first)) + s[n:]
}
