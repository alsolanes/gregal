package tema

import (
	"fmt"
	"strconv"
	"strings"
)

// El :root del web, generat des de la mateixa paleta que el TUI.
//
// Els tokens CSS eren una tercera còpia dels colors, escrita a mà a
// index.html. Un test els comparava amb docs/identitat.md perquè no
// divergissin, i feia la seva feina: en pujar el contrast del gris més
// apagat del tema clar, el test va saltar de seguida. Però vigilar tres
// còpies no és el mateix que tenir-ne una: ara el bloc es genera aquí i
// el test només comprova que el fitxer el porti al dia.

// rgb parteix un hex "#RRGGBB" en els seus components decimals.
func rgb(hex string) (int, int, int) {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) != 6 {
		return 0, 0, 0
	}
	v := func(s string) int {
		n, _ := strconv.ParseInt(s, 16, 32)
		return int(n)
	}
	return v(h[0:2]), v(h[2:4]), v(h[4:6])
}

// vel és un color de la paleta amb transparència, en el format curt que
// fa servir el CSS del web: rgba(201,209,230,.10).
func vel(hex string, alfa string) string {
	r, g, b := rgb(hex)
	return fmt.Sprintf("rgba(%d,%d,%d,%s)", r, g, b, alfa)
}

// tint és el color amb què es fan els vels d'una superfície: blanc sobre
// el fosc, i el text fort sobre el clar. Escrits a mà amb blanc, al tema
// clar eren invisibles.
func tint(t Tema) string {
	if t.Clar {
		return t.Ink
	}
	return "#FFFFFF"
}

// vora és el to de les línies fines: el Vora del tema, o l'escuma si no
// en porta (els temes inspirats tenen les vores del color de la marca).
func vora(t Tema) string {
	if t.Vora != "" {
		return t.Vora
	}
	return t.Escuma
}

// CSSColors són els tokens de color d'un tema, en l'ordre en què
// s'escriuen al full.
func CSSColors(t Tema) []string {
	lineA, lineB := ".10", ".20"
	if t.Clar {
		// Sobre blanc, el 10% del fosc no es veu.
		lineA, lineB = ".14", ".28"
	}
	velA, velB := ".05", ".08"
	return append([]string{
		"--bg:" + t.Fons,
		"--sidebar:" + t.Abisme,
		"--panel:" + t.Abisme,
		"--surface:" + t.Night,
		"--surface-hi:" + t.SuperficieAlta,
		"--line:" + vel(vora(t), lineA),
		"--line-hi:" + vel(vora(t), lineB),
		"--ink:" + t.Ink,
		"--text:" + t.Text,
		"--muted:" + t.Slate,
		"--faint:" + t.Faint,
		"--accent:" + t.Escuma,
		"--accent-hi:" + t.EscumaClara,
		"--green:" + t.Green,
		"--amber:" + t.Arena,
		"--red:" + t.Red,
		"--onada:" + t.Onada,
		"--lila:" + t.Lila,
		"--lila-fons:" + t.LilaFons,
		"--hover:" + vel(tint(t), velA),
		"--hover-alt:" + vel(tint(t), velB),
		"--raised:" + vel(tint(t), ".02"),
		"--edge:" + vel(tint(t), ".12"),
		"--accent-soft:" + soft(t, ".10"),
		"--accent-soft-hi:" + soft(t, ".20"),
		"--ok-soft:" + vel(t.Green, ".12"),
		"--ombra:" + ombra(t),
		"--amber-soft:" + vel(t.Arena, ".14"),
		"--red-soft:" + vel(t.Red, ".12"),
		// Colors del codi: els mateixos que pinta chroma al TUI, perquè
		// el CSS en pugui fer servir algun (vores, fons dels blocs).
		"--codi-fons:" + t.Abisme,
		"--codi-vora:" + vel(vora(t), lineB),
	}, chartColors(t)...)
}

// chartColors: les sèries dels gràfics surten de la paleta (com a Android,
// GregalPalette.chart); sense això Chart.js posava el blau de sempre al
// costat de la llima.
func chartColors(t Tema) []string {
	cs := []string{t.Escuma, t.Onada, t.Arena, t.Lila, t.Green, t.Red}
	if t.Clar {
		// En clar l'escuma és gairebé negra: primer els tons vius.
		cs = []string{t.Onada, t.Arena, t.Green, t.Lila, t.Red, t.Escuma}
	}
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = fmt.Sprintf("--chart-%d:%s", i+1, c)
	}
	return out
}

// soft és el fons dels estats seleccionats. Al tema de casa és neutre
// (l'accent al 10% sobre el grafit feia fang); l'accent queda per a la icona o
// el text. Els altres temes el tenyeixen amb la seva marca, com sempre.
func soft(t Tema, alfa string) string {
	if t.Nom == "fosc" || t.Nom == "negre" {
		if alfa == ".10" {
			return vel(t.Ink, ".07")
		}
		return vel(t.Ink, ".12")
	}
	return vel(t.Escuma, alfa)
}

func ombra(t Tema) string {
	if t.Clar {
		return vel(t.Ink, ".16")
	}
	return "rgba(0,0,0,.45)"
}

// CSSRoot escriu els blocs :root (el fosc de base i un per tema amb
// data-theme) tal com van a index.html. La tipografia i la densitat no
// hi són: les governa la persona des de Preferències.
func CSSRoot() string {
	var b strings.Builder
	b.WriteString("/* GENERAT des d'internal/tema (go test ./internal/web -run TestCSSAlDia -update).\n")
	b.WriteString("   No l'editis a mà: canvia la paleta a internal/tema/tema.go. */\n")
	for i, t := range Tots() {
		attr := t.Nom
		if t.Nom == "fosc" {
			attr = ""
		} else if t.Nom == "clar" {
			attr = "light"
		}
		if attr == "" {
			b.WriteString(":root {\n")
		} else {
			b.WriteString(":root[data-theme=\"" + attr + "\"] {\n")
		}
		b.WriteString(fileta(CSSColors(t)))
		if i == 0 {
			b.WriteString("  --mono:\"IBM Plex Mono\",ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,\"Liberation Mono\",monospace;\n")
			b.WriteString("  /* L'única capa de tokens: colors (a dalt), lletra, espais i radis.\n")
			b.WriteString("     Lletra: t1 peus i etiquetes · t2 la interfície · t3 text destacat ·\n")
			b.WriteString("     t4 títols de targeta · t5 títols de pantalla · t6 portades. --fs és el\n")
			b.WriteString("     cos de lectura i la mou Preferències. Cap font-size en px fora d'aquí. */\n")
			b.WriteString("  --t1:12px; --t2:13.5px; --t3:15px; --t4:17px; --t5:21px; --t6:28px;\n")
			b.WriteString("  --lh:1.6; --lh-titol:1.3; --llegible:760px;\n")
			b.WriteString("  --fs:15px; --gap:20px; --pad:24px;\n")
			b.WriteString("  /* Espais: separen les coses en lloc de vores i ombres. */\n")
			b.WriteString("  --s1:4px; --s2:8px; --s3:12px; --s4:16px; --s5:24px; --s6:32px;\n")
			b.WriteString("  /* Dos radis, d'instrument: 6 px als controls i 8 px a les\n")
			b.WriteString("     superfícies. --r-pill és la forma rodona (avatars, punts d'estat). */\n")
			b.WriteString("  --r-sm:6px; --r-lg:8px; --r-pill:999px;\n")
		}
		b.WriteString("}\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// fileta reparteix els tokens en línies de tres, que és com estaven
// escrits a mà i com es llegeix millor un diff.
func fileta(toks []string) string {
	var b strings.Builder
	for i := 0; i < len(toks); i += 3 {
		fi := i + 3
		if fi > len(toks) {
			fi = len(toks)
		}
		b.WriteString("  " + strings.Join(toks[i:fi], "; ") + ";\n")
	}
	return b.String()
}
