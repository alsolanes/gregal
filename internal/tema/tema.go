// Package tema és la paleta de Gregal com a dades, per als tres fronts.
//
// Fins ara els colors vivien copiats a `internal/tui/theme.go`, al `:root`
// d'`internal/web/index.html` i a `desktop/main.js`, amb dos tests que
// comparaven les còpies amb `docs/identitat.md` perquè no divergissin. Els
// tests feien la seva feina, però tres còpies segueixen sent tres llocs on
// canviar un color, i cap dels tres sabia res dels colors de sintaxi del
// codi: el TUI pintava amb l'estil per defecte de glamour (d'una altra
// marca) i el web no pintava el codi de cap manera.
//
// Aquí hi ha un sol joc de tokens per tema, i els derivats surten d'ell:
// els estils de lipgloss (TUI), el StyleConfig de glamour (markdown al
// terminal), l'estil de chroma (codi als dos fronts) i el bloc :root del
// CSS (web i escriptori).
package tema

import "sync"

// Sintaxi són els colors del codi. Vuit categories i prou: chroma en
// distingeix desenes, però amb més de vuit colors un bloc de codi deixa
// de llegir-se i sembla un arbre de Nadal.
type Sintaxi struct {
	Paraula   string // if, func, return
	Cadena    string // "text"
	Numero    string // 42, 0x1F
	Comentari string // // això
	Funcio    string // nom de funció i de mètode
	Tipus     string // int, string, noms de tipus i classes
	Operador  string // + - = { } ( )
	Nom       string // variables i la resta d'identificadors
}

// Tema és la paleta sencera d'un tema. Els valors són hex "#RRGGBB".
type Tema struct {
	Nom  string
	Clar bool

	// Superfícies, de la més enfonsada a la més elevada.
	Fons           string // fons de tot
	Abisme         string // barra lateral, panells, blocs de codi
	Night          string // superfície: targetes, entrada, menús
	SuperficieAlta string // superfície en hover o seleccionada

	// Text, del més fort al més apagat.
	Ink   string // títols, nom de la marca
	Text  string // text principal
	Slate string // metadades, descripcions
	Faint string // pistes de tecles, versió

	// Marca i accents.
	Escuma      string // primari
	EscumaClara string // primari en hover i crestes
	Arena       string // accent: avisos, mode CODE
	Onada       string // secundari: projecte, rols, hunks
	Algua       string // línies fines, rails, vores
	Lila        string // mode OBJECTIU (text)
	LilaFons    string // mode OBJECTIU (fons)
	Green       string // ok, afegit
	Red         string // error, esborrat

	// Vora del composer en repòs: l'algua aclarida. És l'únic to derivat
	// que es tolera (ve de docs/identitat.md).
	BoxIdle string

	// Vora és el to de les línies fines (--line, --line-hi) al web. Buit
	// vol dir l'escuma, com sempre; els temes de casa hi posen un gris
	// fred perquè l'accent no s'escampi per totes les vores.
	Vora string

	Sintaxi Sintaxi
}

// Fosc és el tema de casa, «Instrument»: el grafit d'un quadre de comandament
// (un gris amb un fil de verd, no el blau-negre fred que pinten per defecte
// totes les eines d'IA), quatre superfícies que pugen de to sense vores ni
// halos i un sol accent blau calmat, el cel net que deixa el gregal, que només surt
// on hi ha acció (enviar, el mode, el focus i la fila activa). Res de blau
// pervinca ni de llum ambiental. L'aigua (onada) és el toc juganer i el
// corall (arena), l'avís. Qui vulgui el negre de debò (AMOLED) el té a
// Negre().
func Fosc() Tema {
	return Tema{
		Nom:            "fosc",
		Fons:           "#0D1417",
		Abisme:         "#10181C",
		Night:          "#151F24",
		SuperficieAlta: "#1C282E",
		Ink:            "#F3F5F4",
		Text:           "#D9DEDF",
		Slate:          "#95A2A8",
		Faint:          "#8A989F",
		Escuma:         "#7FB2E5",
		EscumaClara:    "#A6CBF0",
		Arena:          "#F29A74",
		Onada:          "#7FC9C9",
		Algua:          "#22303A",
		Lila:           "#C3ACF5",
		LilaFons:       "#2A2840",
		Green:          "#7FCF9E",
		Red:            "#F08A8A",
		BoxIdle:        "#55676F",
		Vora:           "#9AA9B0",
		Sintaxi: Sintaxi{
			Paraula:   "#E0A458", // ocre: fa contrast amb el blau de l'accent i de les funcions
			Cadena:    "#7FCF9E", // green
			Numero:    "#F29A74", // arena
			Comentari: "#8A989F",
			Funcio:    "#8FBBD9", // aigua
			Tipus:     "#C3ACF5", // lila
			Operador:  "#95A2A8", // slate
			Nom:       "#D9DEDF", // text
		},
	}
}

// Negre és el fosc amb el negre de debò: a les pantalles AMOLED el negre
// apaga el píxel. Tot és igual que Fosc() llevat de les superfícies, que
// conserven un fil del grafit.
func Negre() Tema {
	t := Fosc()
	t.Nom = "negre"
	t.Fons = "#000000"
	t.Abisme = "#000000"
	t.Night = "#0F171B"
	t.SuperficieAlta = "#182226"
	return t
}

// Clar és el mateix instrument de dia: gris clar amb superfícies blanques,
// tinta de grafit i el blau enfosquit fins que el text clar s'hi llegeix a
// sobre (≥4,5:1) i ell es llegeix sobre el fons.
func Clar() Tema {
	return Tema{
		Nom:            "clar",
		Clar:           true,
		Fons:           "#F5F7F7",
		Abisme:         "#ECEFF0",
		Night:          "#FFFFFF",
		SuperficieAlta: "#E3E8EA",
		Ink:            "#0D1417",
		Text:           "#1B2428",
		Slate:          "#4A575D",
		// Faint passa AA (≥4,5:1) fins i tot sobre la superfície alta.
		Faint:       "#4E5B61",
		Escuma:      "#245C9E",
		EscumaClara: "#1B4A82",
		Arena:       "#A3461C",
		Onada:       "#0E6670",
		Algua:       "#D5DCDF",
		Lila:        "#6B3FC7",
		LilaFons:    "#EEE8FD",
		Green:       "#2D6A3F",
		Red:         "#B0283F",
		BoxIdle:     "#7D8A90",
		Vora:        "#0D1417",
		Sintaxi: Sintaxi{
			Paraula:   "#855614", // ocre fosc (contrasta amb l'aigua fosca)
			Cadena:    "#2D6A3F", // green clar
			Numero:    "#A3461C", // arena clar
			Comentari: "#4E5B61", // faint clar
			Funcio:    "#1F5A85", // aigua fosca
			Tipus:     "#6B3FC7", // lila clar
			Operador:  "#4A575D", // slate clar
			Nom:       "#1B2428", // text clar
		},
	}
}

// Descripcio és la línia d'un tema al menú del TUI.
func Descripcio(nom string) string {
	switch nom {
	case "fosc":
		return "fosc  (el gregal: instrument, grafit i blau)"
	case "negre":
		return "negre  (el fosc amb negre pur, per a pantalles AMOLED)"
	case "clar":
		return "clar  (l'instrument de dia: gris clar i blau)"
	}
	return nom
}

// Tots són els temes en l'ordre en què es generen al CSS i es mostren
// als menús. Només els de casa: Gregal té una sola cara (el to es tria amb
// l'accent, no canviant de marca). Abans n'hi havia sis més amb el nom i
// l'aire d'altres productes; Antic() en recorda els noms per a qui els
// tenia desats.
func Tots() []Tema {
	return []Tema{Fosc(), Negre(), Clar()}
}

// Antic tradueix el nom d'un tema retirat al de casa que més s'hi assembla
// (clar o fosc). Torna "" si el nom no és d'un tema retirat.
func Antic(nom string) string {
	switch nom {
	case "gpt", "claude", "mistral", "gemini":
		return "clar"
	case "opencode":
		return "fosc"
	case "grok":
		return "negre"
	}
	return ""
}

// PrefixBrand és el prefix del nom de tema d'un paquet de branding
// («brand-<id>»): és també el valor de data-theme al web.
const PrefixBrand = "brand-"

// extres són els temes que no són de casa: els paquets de branding
// instal·lats (internal/brand els registra en arrencar i en instal·lar-ne).
var (
	extresMu sync.RWMutex
	extres   []Tema
)

// Registra afegeix (o substitueix, pel nom) un tema extra.
func Registra(t Tema) {
	extresMu.Lock()
	defer extresMu.Unlock()
	for i := range extres {
		if extres[i].Nom == t.Nom {
			extres[i] = t
			return
		}
	}
	extres = append(extres, t)
}

// Treu esborra un tema extra pel nom.
func Treu(nom string) {
	extresMu.Lock()
	defer extresMu.Unlock()
	for i := range extres {
		if extres[i].Nom == nom {
			extres = append(extres[:i], extres[i+1:]...)
			return
		}
	}
}

// Extres són els temes registrats, en ordre d'alta.
func Extres() []Tema {
	extresMu.RLock()
	defer extresMu.RUnlock()
	return append([]Tema(nil), extres...)
}

func extra(nom string) (Tema, bool) {
	extresMu.RLock()
	defer extresMu.RUnlock()
	for _, t := range extres {
		if t.Nom == nom {
			return t, true
		}
	}
	return Tema{}, false
}

// Existeix diu si el nom és un tema de casa o un extra registrat.
func Existeix(nom string) bool {
	for _, n := range Noms() {
		if n == nom {
			return true
		}
	}
	_, ok := extra(nom)
	return ok
}

// Per retorna el tema amb aquest nom (fosc si no el coneix).
func Per(nom string) Tema {
	if t, ok := extra(nom); ok {
		return t
	}
	if vell := Antic(nom); vell != "" {
		nom = vell
	}
	switch nom {
	case "clar", "light":
		return Clar()
	case "negre":
		return Negre()
	}
	return Fosc()
}

// Noms són els temes disponibles.
func Noms() []string {
	noms := make([]string, 0, 8)
	for _, t := range Tots() {
		noms = append(noms, t.Nom)
	}
	return noms
}
