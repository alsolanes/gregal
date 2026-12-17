package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"gregal/internal/tools"
)

// fitInput ajusta l'alçada de l'entrada multilínia (1..6 files).
func (m *Model) fitInput() {
	n := 1 + strings.Count(m.input.Value(), "\n")
	if n < 1 {
		n = 1
	}
	if n > 6 {
		n = 6
	}
	m.input.SetHeight(n)
}

// ampleAmbColumna és des de quantes columnes el cockpit va a la dreta;
// ampleColumna és el que ocupa: 32 de contingut, la línia i un espai.
const (
	ampleAmbColumna = 120
	ampleColumna    = 34
)

// margeEsquerre deixa 2 columnes d'aire a banda i banda.
func (m Model) margeEsquerre() int { return 2 }

// cockpitTeDades diu si hi ha activitat real per mostrar a la columna
// dreta (torn en marxa, tasca, fitxers tocats o cua). En repòs sense
// dades no ocupa 34 columnes buides.
func (m Model) cockpitTeDades() bool {
	if !m.turnStart.IsZero() || len(m.queued) > 0 {
		return true
	}
	if _, total := tools.TodoStats(); total > 0 {
		return true
	}
	return len(m.cockpitDades().fitxers) > 0
}

// columnaActiva diu si el cockpit es pinta com a columna ara mateix.
func (m Model) columnaActiva() bool {
	return m.cockpit && m.ample >= ampleAmbColumna && m.cockpitTeDades()
}

// midaViewport és vpSize tenint en compte la columna del cockpit.
func (m Model) midaViewport(w, h int) (int, int) {
	if m.cockpit && w >= ampleAmbColumna && m.cockpitTeDades() {
		w -= ampleColumna
	}
	return vpSize(w, h)
}

// syncColumna ajusta l'amplada del viewport si la columna ha aparegut o
// s'ha amagat des de l'últim càlcul.
func (m *Model) syncColumna() {
	if !m.ready || m.ample == 0 {
		return
	}
	vw, _ := m.midaViewport(m.ample, m.alt)
	if vw != m.vp.Width {
		m.redimensiona()
	}
}

// redimensiona recalcula el viewport i el composer amb la mida coneguda
// del terminal: és el que passa en commutar la columna amb Ctrl+T.
func (m *Model) redimensiona() {
	if !m.ready || m.ample == 0 {
		return
	}
	vw, vh := m.midaViewport(m.ample, m.alt)
	m.vp.Width, m.vp.Height = vw, vh
	m.input.SetWidth(vw - 4)
	m.refresh()
}

func vpSize(w, h int) (int, int) {
	w -= 4
	// Files fixes que View() pinta al voltant del viewport:
	// capçalera(1)+onada(1)+blanc(1)+composer(3) = 6.
	h -= 6
	if w < 20 {
		w = 20
	}
	if h < 3 {
		h = 3
	}
	return w, h
}

// MaxLinies acota la conversa que es té a la pantalla. No és per estalviar
// memòria: el temps se'n va tot a vp.SetContent, que amb 20.000 línies
// costa 6,3 ms cada cop (el strings.Join, per comparar, en costa 0,5). Amb
// el sostre, el pitjor cas queda fix i el terminal no es va tornant espès a
// mesura que avança la sessió.
//
// Retallar no perd res: la conversa sencera es desa a disc i /resume la
// torna. Això només és el que es pot recórrer amb el scroll.
const (
	MaxLinies   = 6000
	ExcesLinies = 600 // es retalla a blocs; moure el slice també costa
)

func (m *Model) push(line string) {
	m.lines = append(m.lines, line)
	m.retallaSiCal()
	m.refresh()
}

// retallaSiCal treu les línies més velles quan se superi el sostre. L'avís
// no viu a m.lines sinó que es pinta a refresh(): així els índexs (sobretot
// m.streamLine) no s'han de tornar a quadrar cada cop.
func (m *Model) retallaSiCal() {
	if len(m.lines) <= MaxLinies+ExcesLinies {
		return
	}
	tall := len(m.lines) - MaxLinies
	nou := make([]string, MaxLinies, MaxLinies+ExcesLinies+1)
	copy(nou, m.lines[tall:])
	m.lines = nou
	m.retallades += tall
	// L'índex de la línia que creix es desplaça amb la resta, i també el
	// de cada crida d'eina: el seu resultat hi escriu a sobre, i amb
	// l'índex vell hauria anat a parar a una altra fila.
	if m.streamLine -= tall; m.streamLine < 0 {
		m.streamLine = 0
	}
	for i := range m.timeline {
		if m.timeline[i].linia >= 0 {
			if m.timeline[i].linia -= tall; m.timeline[i].linia < 0 {
				m.timeline[i].linia = -1
			}
		}
	}
}

// visual és la conversa tal com va al viewport: cada línia embolcallada
// a l'amplada. El viewport no embolcalla res, talla: un pas del pla o una
// ruta llarga quedaven amagats per la dreta i calia eixamplar la finestra
// per llegir-los. L'embolcall respecta els codis de color.
//
// Cada línia embolcallada es recorda (wrapMemo): abans es tornaven a
// embolcallar totes a cada refresc, i amb una conversa llarga cada
// fotograma del streaming en refeia milers.
func (m Model) visual() string {
	if m.vp.Width <= 0 {
		return strings.Join(m.lines, "\n")
	}
	memo := m.wrapMemo
	if memo != nil && memo.ample != m.vp.Width {
		memo.src, memo.out = nil, nil
	}
	out := make([]string, len(m.lines))
	for i, l := range m.lines {
		if memo != nil && i < len(memo.src) && memo.src[i] == l {
			out[i] = memo.out[i]
			continue
		}
		out[i] = embolcallaFila(l, m.vp.Width)
	}
	if memo != nil {
		memo.ample = m.vp.Width
		memo.src = append(memo.src[:0], m.lines...)
		memo.out = append(memo.out[:0], out...)
	}
	return strings.Join(out, "\n")
}

// wrapMemo recorda l'embolcall de cada línia per a una amplada.
type wrapMemo struct {
	ample int
	src   []string
	out   []string
}

// embolcallaFila embolcalla una línia de la conversa a l'amplada. Una fila
// del rail de feina («│ ✓ web_fetch …») que no hi cap continua dins del
// rail: abans la segona fila començava a la columna 0, sense la vora.
func embolcallaFila(l string, ample int) string {
	// Un \r (sortida de Windows) fa tornar el cursor a la columna 0 i
	// la resta de la fila, columna del cockpit inclosa, es pinta sobre
	// el principi. Un tabulador ocupa el que vol el terminal, no el que
	// compta lipgloss. Cap dels dos pot arribar a la pantalla.
	l = strings.ReplaceAll(l, "\r", "")
	l = strings.ReplaceAll(l, "\t", "    ")
	// Una entrada pot portar diverses files (un diff, un bloc de codi):
	// cadascuna s'embolcalla per separat.
	if strings.Contains(l, "\n") {
		files := strings.Split(l, "\n")
		for i, f := range files {
			files[i] = embolcallaFila(f, ample)
		}
		return strings.Join(files, "\n")
	}
	if ansi.StringWidth(l) <= ample {
		return l
	}
	if ample > 12 && strings.HasPrefix(ansi.Strip(l), "│ ") {
		cos := ansi.Cut(l, 2, ansi.StringWidth(l))
		parts := strings.Split(ansi.Wrap(cos, ample-4, ""), "\n")
		rail := toolRailStyle.Render("│ ")
		for i := range parts {
			if i == 0 {
				parts[i] = rail + parts[i]
			} else {
				parts[i] = rail + "  " + parts[i]
			}
		}
		return strings.Join(parts, "\n")
	}
	return ansi.Wrap(l, ample, "")
}

func (m *Model) refresh() {
	if m.ready {
		// Si l'usuari ha pujat per llegir, no li robem la posició quan arriba
		// sortida nova. Només seguim automàticament quan ja era al final.
		follow := m.vp.AtBottom()
		offset := m.vp.YOffset
		m.vp.SetContent(m.visual())
		if follow {
			m.vp.GotoBottom()
		} else {
			m.vp.SetYOffset(offset)
		}
	}
}
