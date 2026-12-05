package tema

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// docs/identitat.md és on es decideix la paleta; tema.go és d'on surten
// els fronts. Aquests tests vigilen que diguin el mateix i que el que
// diuen es llegeixi: tot el text passa WCAG AA (4,5:1) sobre cada
// superfície del tema, i el text de sobre l'accent i les insígnies també.

func doc(t *testing.T) string {
	t.Helper()
	_, aquest, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(aquest), "..", "..", "docs", "identitat.md"))
	if err != nil {
		t.Fatal(err)
	}
	const bom = "\xef\xbb\xbf"
	return strings.ReplaceAll(strings.TrimPrefix(string(raw), bom), "\r\n", "\n")
}

// seccio és el tros del document entre l'encapçalament que comença per
// titol i el següent "## ".
func seccio(t *testing.T, d, titol string) string {
	t.Helper()
	i := strings.Index(d, "\n"+titol)
	if i < 0 {
		t.Fatalf("identitat.md no té %q", titol)
	}
	resta := d[i+1:]
	if j := strings.Index(resta[3:], "\n## "); j >= 0 {
		return resta[:j+3]
	}
	return resta
}

var filaPaleta = regexp.MustCompile("(?m)^\\| `([A-Za-z]+)` \\| `(#[0-9A-Fa-f]{6})` \\|")

func taula(t *testing.T, sec string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, m := range filaPaleta.FindAllStringSubmatch(sec, -1) {
		out[m[1]] = strings.ToUpper(m[2])
	}
	if len(out) < 15 {
		t.Fatalf("la taula de la paleta ha canviat de format (%d files)", len(out))
	}
	return out
}

func camps(t Tema) map[string]string {
	return map[string]string{
		"escuma": t.Escuma, "escumaClara": t.EscumaClara, "arena": t.Arena,
		"onada": t.Onada, "algua": t.Algua, "fons": t.Fons, "abisme": t.Abisme,
		"night": t.Night, "superficieAlta": t.SuperficieAlta, "text": t.Text,
		"ink": t.Ink, "slate": t.Slate, "faint": t.Faint, "green": t.Green,
		"red": t.Red, "lila": t.Lila, "lilaFons": t.LilaFons,
	}
}

func TestPaletaComLaDoc(t *testing.T) {
	d := doc(t)
	for _, cas := range []struct {
		titol, sufix string
		tema         Tema
	}{
		{"## Paleta (Palette)", "", Fosc()},
		{"## Paleta clara", "Clar", Clar()},
	} {
		te := taula(t, seccio(t, d, cas.titol))
		for nom, vol := range camps(cas.tema) {
			got, ok := te[nom+cas.sufix]
			if !ok {
				t.Errorf("%s: falta %s%s", cas.titol, nom, cas.sufix)
				continue
			}
			if got != strings.ToUpper(vol) {
				t.Errorf("%s: %s%s és %s a la doc i %s a tema.go", cas.titol, nom, cas.sufix, got, vol)
			}
		}
	}
}

var filaCodi = regexp.MustCompile("(?m)^\\| [a-zà-ú ]+ \\| `(#[0-9A-Fa-f]{6})` \\| `(#[0-9A-Fa-f]{6})` \\|")

func TestSintaxiComLaDoc(t *testing.T) {
	files := filaCodi.FindAllStringSubmatch(seccio(t, doc(t), "## Colors del codi"), -1)
	if len(files) != 8 {
		t.Fatalf("la taula dels colors del codi hauria de tenir 8 files, en té %d", len(files))
	}
	ordre := func(s Sintaxi) []string {
		return []string{s.Paraula, s.Cadena, s.Numero, s.Comentari, s.Funcio, s.Tipus, s.Operador, s.Nom}
	}
	f, c := ordre(Fosc().Sintaxi), ordre(Clar().Sintaxi)
	for i, m := range files {
		if !strings.EqualFold(m[1], f[i]) || !strings.EqualFold(m[2], c[i]) {
			t.Errorf("fila %d: la doc diu %s/%s i tema.go %s/%s", i+1, m[1], m[2], f[i], c[i])
		}
	}
}

func lluminancia(hex string) float64 {
	r, g, b := rgb(hex)
	lin := func(v int) float64 {
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func contrast(a, b string) float64 {
	x, y := lluminancia(a), lluminancia(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// Els temes de casa: cap text per sota d'AA sobre cap superfície, i el
// codi tampoc sobre el fons dels blocs.
func TestTemesDeCasaPassenAA(t *testing.T) {
	for _, tm := range []Tema{Fosc(), Negre(), Clar()} {
		sups := map[string]string{"fons": tm.Fons, "abisme": tm.Abisme, "night": tm.Night, "superficieAlta": tm.SuperficieAlta}
		textos := map[string]string{
			"ink": tm.Ink, "text": tm.Text, "slate": tm.Slate, "faint": tm.Faint,
			"escuma": tm.Escuma, "escumaClara": tm.EscumaClara, "arena": tm.Arena, "onada": tm.Onada,
			"lila": tm.Lila, "green": tm.Green, "red": tm.Red,
		}
		for tn, tc := range textos {
			for sn, sc := range sups {
				if c := contrast(tc, sc); c < 4.5 {
					t.Errorf("%s: %s sobre %s fa %.2f:1", tm.Nom, tn, sn, c)
				}
			}
		}
		s := tm.Sintaxi
		for i, c := range []string{s.Paraula, s.Cadena, s.Numero, s.Comentari, s.Funcio, s.Tipus, s.Operador, s.Nom} {
			if r := contrast(c, tm.Abisme); r < 4.5 {
				t.Errorf("%s: el color de codi %d sobre abisme fa %.2f:1", tm.Nom, i, r)
			}
		}
		// Sobre l'accent i les insígnies: el fons al fosc, la superfície al clar.
		sobre := tm.Fons
		if tm.Clar {
			sobre = tm.Night
		}
		for nom, c := range map[string]string{"escuma": tm.Escuma, "arena": tm.Arena, "onada": tm.Onada} {
			if r := contrast(sobre, c); r < 4.5 {
				t.Errorf("%s: text sobre %s fa %.2f:1", tm.Nom, nom, r)
			}
		}
		if r := contrast(tm.Lila, tm.LilaFons); r < 4.5 {
			t.Errorf("%s: la insígnia d'objectiu fa %.2f:1", tm.Nom, r)
		}
		if r := contrast(tm.BoxIdle, tm.Fons); r < 3 {
			t.Errorf("%s: boxIdle fa %.2f:1 sobre el fons (cal 3:1)", tm.Nom, r)
		}
	}
}
