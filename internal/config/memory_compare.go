package config

import (
	"regexp"
	"sort"
	"strings"
)

var memoryWordRe = regexp.MustCompile(`[\p{L}\p{N}_./<>-]+`)

var memoryStopwords = map[string]bool{
	"the": true, "a": true, "an": true, "and": true, "or": true, "of": true, "to": true, "in": true, "on": true, "is": true, "are": true, "with": true, "for": true, "it": true, "be": true, "use": true, "uses": true,
	"el": true, "la": true, "els": true, "les": true, "i": true, "o": true, "de": true, "del": true, "en": true, "amb": true, "per": true, "que": true, "és": true, "es": true, "un": true, "una": true, "no": true, "l": true, "d": true,
}

func memoryWords(text string) map[string]bool {
	out := map[string]bool{}
	for _, w := range memoryWordRe.FindAllString(MemoryKey(text), -1) {
		w = strings.Trim(w, "./-")
		if len([]rune(w)) < 2 || memoryStopwords[w] {
			continue
		}
		out[w] = true
	}
	return out
}

// MemorySimilarity és el Jaccard de les paraules amb contingut (0..1).
func MemorySimilarity(a, b string) float64 {
	j, _, _ := memoryOverlap(a, b)
	return j
}

// memoryOverlap torna el Jaccard, les paraules compartides i la fracció
// del text més curt que és compartida.
func memoryOverlap(a, b string) (float64, int, float64) {
	wa, wb := memoryWords(a), memoryWords(b)
	if len(wa) == 0 || len(wb) == 0 {
		return 0, 0, 0
	}
	inter := 0
	for w := range wa {
		if wb[w] {
			inter++
		}
	}
	short := len(wa)
	if len(wb) < short {
		short = len(wb)
	}
	return float64(inter) / float64(len(wa)+len(wb)-inter), inter, float64(inter) / float64(short)
}

// memoryRelated diu si dos textos parlen del mateix: prou paraules en comú
// (Jaccard) o, en notes curtes, dues paraules o més que són bona part de
// la més curta. És un filtre generós: el que en surt ho acaba de jutjar el
// model o l'agent.
func memoryRelated(a, b string) (bool, float64) {
	j, inter, short := memoryOverlap(a, b)
	return j >= RelatedRecordSimilarity || (inter >= 2 && short >= 0.4), j
}

// Llindars de la comparació determinista.
const (
	// SameRecordSimilarity: per sobre, és el mateix record dit gairebé
	// igual (s'actualitza l'existent, no es crea un duplicat).
	SameRecordSimilarity = 0.8
	// RelatedRecordSimilarity: per sobre, parlen del mateix i cal mirar si
	// l'actualitza o el contradiu (ho decideix el model o l'agent).
	RelatedRecordSimilarity = 0.3
)

// SameRecord diu si dos textos són el mateix record: clau igual, un conté
// l'altre (amb prou llargada) o gairebé les mateixes paraules.
func SameRecord(a, b string) bool {
	ka, kb := MemoryKey(a), MemoryKey(b)
	if ka == "" || kb == "" {
		return false
	}
	if ka == kb {
		return true
	}
	if len(ka) >= 12 && len(kb) >= 12 && (strings.Contains(ka, kb) || strings.Contains(kb, ka)) {
		return true
	}
	return MemorySimilarity(a, b) >= SameRecordSimilarity
}

// SimilarRecords són els records vigents que parlen del mateix que text
// però no són el mateix (candidats a actualització o contradicció), del
// més semblant al menys.
func (d MemoryDoc) SimilarRecords(text string) []Record {
	type scored struct {
		r Record
		s float64
	}
	var c []scored
	for _, r := range d.Records {
		if !r.Active() || SameRecord(r.Text, text) {
			continue
		}
		if ok, s := memoryRelated(r.Text, text); ok {
			c = append(c, scored{r, s})
		}
	}
	sort.SliceStable(c, func(i, j int) bool { return c[i].s > c[j].s })
	out := make([]Record, 0, len(c))
	for _, x := range c {
		out = append(out, x.r)
	}
	return out
}
