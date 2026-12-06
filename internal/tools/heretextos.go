package tools

import (
	"regexp"
	"strings"
)

// Heretextos que només són dades.
//
// `cat > index.html <<'EOF' … EOF` és com el model escriu un fitxer amb la
// shell. Abans, qualsevol `<<` passava tota la comanda a la comprovació per
// subcadena, i el text del fitxer hi comptava: una pàgina que deia «choose a
// format for the file» es denegava per «format », i un awk amb «badd if=»
// per «dd if=». La persona veia «patró bloquejat» sense entendre per què.
//
// Si el cos d'un heretext va a l'entrada d'un programa que no és un
// intèrpret (cat, tee, grep…) i la shell no hi fa cap substitució (el
// delimitador va entre cometes, o el cos no té ni $( ni `), el cos és text:
// es treu i la resta de la comanda es mira paraula per paraula com sempre.
// Si va a un intèrpret (python -, bash, node), o la resta acaba passant a
// una shell (`cat <<EOF | sh`), es manté la subcadena de sempre.

// senseHeretextos torna la comanda sense el cos dels heretextos de dades, i
// ok=false si n'hi ha algun que no es pot treure amb seguretat.
func senseHeretextos(cmd string) (string, bool) {
	if !strings.Contains(cmd, "<<") {
		return cmd, false
	}
	linies := strings.Split(cmd, "\n")
	var out []string
	for i := 0; i < len(linies); i++ {
		l := linies[i]
		j := strings.Index(l, "<<")
		if j < 0 {
			out = append(out, l)
			continue
		}
		h, ok := llegeixHeretext(l[j:])
		if !ok || !programaDeDades(l[:j]) {
			return cmd, false
		}
		k, ok := fiDelCos(linies, i+1, h)
		if !ok {
			return cmd, false
		}
		out = append(out, l[:j]+" "+h.resta)
		i = k
	}
	net := strings.Join(out, "\n")
	if acabaAUnaShell(net) {
		return cmd, false // el text acaba a una shell: és codi
	}
	return net, true
}

// heretext és l'obertura «<<-'FI' resta de la línia».
type heretext struct {
	delim, resta       string
	tabs, entreCometes bool
}

// llegeixHeretext llegeix l'obertura (s comença per «<<»). Un «<<<», un
// delimitador buit o un segon heretext a la mateixa línia: ok=false.
func llegeixHeretext(s string) (heretext, bool) {
	if strings.HasPrefix(s, "<<<") {
		return heretext{}, false
	}
	var h heretext
	resta := s[2:]
	if h.tabs = strings.HasPrefix(resta, "-"); h.tabs {
		resta = resta[1:]
	}
	resta = strings.TrimLeft(resta, " \t")
	if resta != "" && (resta[0] == '\'' || resta[0] == '"') {
		k := strings.IndexByte(resta[1:], resta[0])
		if k < 0 {
			return heretext{}, false
		}
		h.delim, h.resta, h.entreCometes = resta[1:1+k], resta[2+k:], true
	} else {
		k := 0
		for k < len(resta) && esCaracterNom(resta[k]) {
			k++
		}
		h.delim, h.resta = resta[:k], resta[k:]
	}
	return h, h.delim != "" && !strings.Contains(h.resta, "<<")
}

// fiDelCos torna la línia del delimitador que tanca el cos. Sense tancar, o
// amb una substitució ($( o `) en un cos sense cometes: ok=false.
func fiDelCos(linies []string, des int, h heretext) (int, bool) {
	for k := des; k < len(linies); k++ {
		b := strings.TrimRight(linies[k], "\r")
		if h.tabs {
			b = strings.TrimLeft(b, "\t")
		}
		if b == h.delim {
			return k, true
		}
		if !h.entreCometes && (strings.Contains(b, "$(") || strings.Contains(b, "`")) {
			return 0, false
		}
	}
	return 0, false
}

// acabaAUnaShell: alguna etapa és un intèrpret que llegeix codi de l'entrada
// (`cat <<EOF | sh`).
func acabaAUnaShell(cmd string) bool {
	paraules, _ := parteixOrdre(cmd)
	for i, p := range paraules {
		prog := nomPrograma(p.text)
		if p.ordre && interprets[prog] && llegeixCodiDeLEntrada(prog, argumentsEtapa(paraules, i)) {
			return true
		}
	}
	return false
}

// programaDeDades: l'etapa que rep l'heretext comença per un programa que
// no executa el que llegeix. Un prefix (env, xargs, timeout) o res: no se
// sap, i llavors no es treu.
func programaDeDades(abans string) bool {
	if k := strings.LastIndexAny(abans, "|;&("); k >= 0 {
		abans = abans[k+1:]
	}
	for _, w := range strings.Fields(abans) {
		lw := strings.ToLower(w)
		if esAssignacio(lw) {
			continue
		}
		prog := nomPrograma(strings.Trim(w, `"'`))
		return nomNet(w) && !interprets[prog] && !prefixosOrdre[prog] && !paraulesControl[lw] && prog != "eval" && prog != "source" && prog != "."
	}
	return false
}

// Dins de codi en una cadena, un patró només compta com a paraula sencera:
// «badd if=» no és «dd if=», ni «-format » (una opció de magick) és el
// format de Windows. Davant hi ha d'haver l'inici, un espai o un caràcter
// que pot posar una ordre en marxa (; | & ( ` cometes, o el / d'un camí).
var (
	abansDePatro = " \t\r\n;|&(){}`'\"/\\$="
	formatUnitat = regexp.MustCompile(`(^|[\s;|&(){}` + "`" + `'"/\\])format\s+[a-z]:`)
)

func contePatroEnCodi(lower, patro string) bool {
	if patro == "format " {
		// El format de Windows sempre porta una unitat (format D:); sense,
		// «format » és una paraula de qualsevol text.
		return formatUnitat.MatchString(lower)
	}
	for i := 0; ; {
		j := strings.Index(lower[i:], patro)
		if j < 0 {
			return false
		}
		ini, fi := i+j, i+j+len(patro)
		davantBe := ini == 0 || strings.IndexByte(abansDePatro, lower[ini-1]) >= 0
		ultim := patro[len(patro)-1]
		darrereBe := !esCaracterNom(ultim) || fi == len(lower) || (!esCaracterNom(lower[fi]) && lower[fi] != '-')
		if davantBe && darrereBe {
			return true
		}
		i = ini + 1
	}
}
