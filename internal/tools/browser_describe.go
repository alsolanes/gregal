package tools

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// Descripció en paraules d'una crida browser, per a la targeta de permís.
// Abans la targeta deia «navegador: actua sobre la pàgina (click)» i, com a
// ordre, la ref interna (`e142`): la persona no podia saber què aprovava.
// Ara diu l'acció, l'element pel seu nom visible a l'última lectura de la
// pàgina i el lloc: «Clic a «Accepta les galetes» (botó) a exemple.com».
// Una ref que no es pot resoldre es diu així («un element desconegut de
// exemple.com»): mai no s'ensenya l'id cru.

// refLookup torna el rol i el nom visible d'una ref de l'última lectura.
type refLookup func(target string) (role, name string, ok bool)

// BrowserCallText descriu en paraules què farà una crida browser, amb les
// refs resoltes contra el navegador de la sessió (scope). Només fa servir
// la memòria de l'última lectura: no parla amb el navegador.
func BrowserCallText(scope string, args map[string]any, en bool) string {
	var lookup refLookup
	host := ""
	if b := sessionBrowser(scope); b != nil {
		lookup = b.RefInfo
		host = b.hostMemo()
	}
	return describeBrowserCall(args, lookup, host, en)
}

// hostMemo és el lloc de la pàgina segons la memòria (sense CDP).
func (b *Browser) hostMemo() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	u := b.lastURL
	if b.ax != nil && b.ax.url != "" {
		u = b.ax.url
	}
	return hostOf(u)
}

type browserDescriber struct {
	en     bool
	lookup refLookup
	host   string
	stale  bool // un pas anterior del lot ha canviat de pàgina: les refs ja no valen
}

func (d *browserDescriber) t(ca, en string) string {
	if d.en {
		return en
	}
	return ca
}

func describeBrowserCall(args map[string]any, lookup refLookup, host string, en bool) string {
	d := &browserDescriber{en: en, lookup: lookup, host: host}
	a := browserArgs(args)
	if !strings.EqualFold(a.str("action"), "batch") {
		return upperFirst(d.step(a))
	}
	steps := batchSteps(args)
	if len(steps) == 0 {
		return d.t("Un lot de passos buit al navegador", "An empty batch of browser steps")
	}
	var parts []string
	for _, s := range steps {
		parts = append(parts, d.step(browserArgs(s)))
	}
	head := d.t(strconv.Itoa(len(parts))+" passos: ", strconv.Itoa(len(parts))+" steps: ")
	if len(parts) == 1 {
		return upperFirst(parts[0])
	}
	return head + strings.Join(parts, "; ")
}

// on és « a exemple.com» (buit si no se sap el lloc).
func (d *browserDescriber) on() string {
	if d.host == "" {
		return ""
	}
	return d.t(" a ", " on ") + d.host
}

// elem diu l'element d'una crida. unknown: no s'ha pogut resoldre (la frase
// ja porta el lloc, i no cal repetir-lo).
func (d *browserDescriber) elem(target string) (text string, unknown bool) {
	target = strings.TrimSpace(target)
	if _, isRef := axRefOf(target); !isRef {
		return "«" + axClip(target, 60) + "»", false
	}
	if d.lookup != nil && !d.stale {
		if role, name, ok := d.lookup(target); ok {
			r := d.role(role)
			if strings.TrimSpace(name) == "" {
				return d.t("un "+r+" sense nom", "an unnamed "+r), false
			}
			return "«" + axClip(strings.TrimSpace(name), 60) + "» (" + r + ")", false
		}
	}
	if d.host == "" {
		return d.t("un element desconegut de la pàgina", "an unknown element of the page"), true
	}
	return d.t("un element desconegut de ", "an unknown element of ") + d.host, true
}

// target és l'element i el lloc: «Cerca» (quadre de cerca) a exemple.com.
func (d *browserDescriber) target(t string) string {
	e, unknown := d.elem(t)
	if unknown {
		return e
	}
	return e + d.on()
}

var browserRolesCa = map[string][2]string{
	"button":     {"botó", "button"},
	"link":       {"enllaç", "link"},
	"textbox":    {"quadre de text", "text box"},
	"searchbox":  {"quadre de cerca", "search box"},
	"combobox":   {"desplegable", "drop-down"},
	"listbox":    {"llista", "list"},
	"checkbox":   {"casella", "checkbox"},
	"radio":      {"opció", "radio button"},
	"menuitem":   {"opció de menú", "menu item"},
	"tab":        {"pestanya", "tab"},
	"option":     {"opció", "option"},
	"switch":     {"interruptor", "switch"},
	"slider":     {"control lliscant", "slider"},
	"img":        {"imatge", "image"},
	"image":      {"imatge", "image"},
	"heading":    {"títol", "heading"},
	"spinbutton": {"camp numèric", "number field"},
}

func (d *browserDescriber) role(role string) string {
	role = strings.ToLower(strings.TrimSpace(role))
	if r, ok := browserRolesCa[role]; ok {
		return d.t(r[0], r[1])
	}
	if role == "" || role == "generic" || role == "none" {
		return d.t("element", "element")
	}
	return role
}

func quoteText(s string, n int) string {
	return "«" + axClip(strings.TrimSpace(s), n) + "»"
}

// step descriu un pas (o una crida sola), en minúscula.
func (d *browserDescriber) step(a browserArgs) string {
	act := strings.ToLower(a.str("action"))
	if f, ok := browserStepTexts[act]; ok {
		return f(d, a)
	}
	if s := d.simpleStep(act); s != "" {
		return s
	}
	if act == "" {
		return d.t("una acció al navegador", "a browser action") + d.on()
	}
	return d.t("acció «", "action «") + act + "»" + d.on()
}

// browserStepTexts són les accions que porten element, text o lloc nou.
var browserStepTexts = map[string]func(*browserDescriber, browserArgs) string{
	"click":    (*browserDescriber).click,
	"type":     (*browserDescriber).typeText,
	"fill":     (*browserDescriber).typeText,
	"select":   (*browserDescriber).selectOpt,
	"eval":     (*browserDescriber).eval,
	"js":       (*browserDescriber).eval,
	"upload":   (*browserDescriber).upload,
	"drag":     (*browserDescriber).drag,
	"press":    (*browserDescriber).press,
	"key":      (*browserDescriber).press,
	"dialog":   (*browserDescriber).dialog,
	"hover":    (*browserDescriber).hover,
	"open":     (*browserDescriber).open,
	"goto":     (*browserDescriber).open,
	"navigate": (*browserDescriber).open,
	"tab_new":  (*browserDescriber).open,
}

func (d *browserDescriber) click(a browserArgs) string {
	verb := d.t("clic a ", "click ")
	switch {
	case clickCount(a) >= 2:
		verb = d.t("doble clic a ", "double-click ")
	case strings.EqualFold(a.str("button"), "right"):
		verb = d.t("clic dret a ", "right-click ")
	}
	if t := a.target(); t != "" {
		return verb + d.target(t)
	}
	if !a.has("x") && !a.has("y") {
		return verb + d.t("la pàgina", "the page") + d.on()
	}
	if d.en {
		verb += "the point "
	} else {
		verb = strings.TrimSuffix(verb, "a ") + "al punt "
	}
	return verb + fmt.Sprintf("(%g, %g)", a.num("x"), a.num("y")) + d.on()
}

func (d *browserDescriber) typeText(a browserArgs) string {
	s := d.t("escriure ", "type ") + quoteText(a.str("text"), 80)
	if t := a.target(); t != "" {
		s += d.t(" a ", " into ") + d.target(t)
	} else {
		s += d.t(" on hi ha el focus", " where the focus is") + d.on()
	}
	if a.boolean("enter") || a.boolean("submit") {
		s += d.t(" i prémer Enter", " and press Enter")
	}
	return s
}

func (d *browserDescriber) selectOpt(a browserArgs) string {
	opt := firstNonEmpty(a.str("option"), a.str("value"), a.str("text"))
	return d.t("triar ", "choose ") + quoteText(opt, 60) + d.t(" a ", " in ") + d.target(a.target())
}

func (d *browserDescriber) eval(a browserArgs) string {
	js := strings.Join(strings.Fields(a.str("js")), " ")
	return d.t("executar JavaScript", "run JavaScript") + d.on() + ": " + quoteText(js, 120)
}

func (d *browserDescriber) upload(a browserArgs) string {
	var names []string
	if p := firstNonEmpty(a.str("path"), a.str("file")); p != "" {
		names = append(names, filepath.Base(p))
	}
	ps, _ := a["paths"].([]any)
	for _, p := range ps {
		if s, ok := p.(string); ok && strings.TrimSpace(s) != "" {
			names = append(names, filepath.Base(strings.TrimSpace(s)))
		}
	}
	files := d.t("un fitxer", "a file")
	if len(names) > 0 {
		files = quoteText(strings.Join(names, ", "), 80)
	}
	return d.t("pujar ", "upload ") + files + d.t(" a ", " to ") + d.target(a.target())
}

func (d *browserDescriber) drag(a browserArgs) string {
	from, _ := d.elem(firstNonEmpty(a.str("from"), a.target()))
	to, _ := d.elem(a.str("to"))
	return d.t("arrossegar ", "drag ") + from + d.t(" fins a ", " onto ") + to + d.on()
}

func (d *browserDescriber) press(a browserArgs) string {
	return d.t("prémer ", "press ") + quoteText(firstNonEmpty(a.str("key"), a.str("text")), 30) + d.on()
}

func (d *browserDescriber) dialog(a browserArgs) string {
	t := a.str("text")
	if !a.boolean("accept") && t == "" {
		return d.t("tancar el diàleg de la pàgina", "dismiss the page dialog") + d.on()
	}
	s := d.t("acceptar el diàleg de la pàgina", "accept the page dialog") + d.on()
	if t != "" {
		s += d.t(" amb el text ", " with the text ") + quoteText(t, 60)
	}
	return s
}

func (d *browserDescriber) hover(a browserArgs) string {
	return d.t("passar el ratolí per ", "hover over ") + d.target(a.target())
}

// open canvia de pàgina: les refs de la lectura d'abans ja no valen.
func (d *browserDescriber) open(a browserArgs) string {
	u := a.str("url")
	d.stale = true
	if h := hostOf(u); h != "" {
		d.host = h
	}
	if u == "" {
		return d.t("obrir una pestanya nova", "open a new tab")
	}
	return d.t("obrir ", "open ") + axClip(u, 120)
}

// simpleStep són les accions sense element (buit si no n'és cap).
func (d *browserDescriber) simpleStep(act string) string {
	switch act {
	case "back", "forward", "reload", "tab_select", "tab_close":
		d.stale, d.host = true, ""
		return map[string]string{
			"back": d.t("tornar enrere", "go back"), "forward": d.t("anar endavant", "go forward"),
			"reload": d.t("tornar a carregar la pàgina", "reload the page"), "tab_select": d.t("canviar de pestanya", "switch tab"),
			"tab_close": d.t("tancar una pestanya", "close a tab"),
		}[act]
	case "read", "snapshot", "text":
		return d.t("llegir la pàgina", "read the page") + d.on()
	case "screenshot":
		return d.t("fer una captura", "take a screenshot") + d.on()
	case "scroll":
		return d.t("desplaçar la pàgina", "scroll the page") + d.on()
	case "wait":
		return d.t("esperar", "wait")
	}
	return ""
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}
