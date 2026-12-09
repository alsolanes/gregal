package web

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"gregal/internal/mcp"
)

// La guarda d'origen tanca l'API a les pàgines d'altres llocs.
//
// El backend d'escriptori escolta a 127.0.0.1 sense token. Sense aquesta
// guarda, qualsevol web oberta al navegador podia enviar-hi un POST «simple»
// (text/plain, sense preflight) a /api/exec i executar ordres a la màquina:
// el navegador no deixa llegir la resposta, però l'ordre ja ha corregut. I
// amb DNS rebinding una pàgina aliena passava a ser «mateix origen» i, a
// més, podia llegir-ho tot.
//
// Dues comprovacions, les dues abans de qualsevol handler:
//
//   - Host (només sense token ni usuaris): s'accepten els noms d'aquesta
//     mateixa màquina, els que l'administrador ha declarat i les webs amb nom
//     del seu domini de publicació. És el que para el rebinding: el navegador
//     hi envia el nom de l'atacant.
//   - Origen a /api/*: una petició que el navegador marca com d'un altre lloc
//     (Sec-Fetch-Site) o que porta un Origin que no és el nostre es rebutja.
//     Els clients que no són navegadors (l'app d'Android, el TUI, el procés
//     principal de l'escriptori, curl) no envien ni l'una ni l'altra i passen
//     com sempre.
//
// No es demana cap Content-Type: hi ha clients propis que envien JSON sense
// dir-ho, i l'origen ja diu qui truca.

// origenExempt són les rutes d'API on és normal arribar des d'un altre lloc:
// el retorn de l'OAuth (ve del proveïdor), el websocket de l'extensió de
// Chrome, que ja comprova pel seu compte que l'origen és una extensió, i el
// webhook de GitHub (servidor a servidor, amb la seva signatura).
func origenExempt(path string) bool {
	return path == mcp.OAuthCallbackPath || path == browserExtensionPath || path == githubWebhookPath
}

// ambGuardaOrigen embolcalla el handler. senseAuth diu si el servidor corre
// sense token ni usuaris (aleshores també es tanca el Host).
func (h *Hub) ambGuardaOrigen(next http.Handler, senseAuth bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if senseAuth && !h.hostPermes(r.Host) {
			http.Error(w, `{"error":"host not allowed: this Gregal has no key, so it only answers to this machine's own names (set GREGAL_PUBLIC_URL or GREGAL_ALLOWED_HOSTS, or protect it with a key)"}`, http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && !origenExempt(r.URL.Path) && !origenPropi(r) {
			http.Error(w, `{"error":"cross-origin request refused"}`, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// nomHost treu el port i els claudàtors: "[::1]:8097" → "::1".
func nomHost(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	if n, _, err := net.SplitHostPort(h); err == nil {
		h = n
	}
	return strings.TrimSuffix(strings.TrimPrefix(h, "["), "]")
}

// hostAmbPort deixa el host comparable: minúscules i sense el port per
// defecte, que uns clients escriuen i altres no.
func hostAmbPort(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	h = strings.TrimSuffix(h, ":80")
	return strings.TrimSuffix(h, ":443")
}

// hostLocal diu si el nom és d'aquesta mateixa màquina.
func hostLocal(h string) bool {
	n := nomHost(h)
	if n == "localhost" || strings.HasSuffix(n, ".localhost") {
		return true
	}
	ip := net.ParseIP(n)
	return ip != nil && ip.IsLoopback()
}

// hostsDeclarats són els noms que l'administrador ha dit que són seus: el
// de GREGAL_PUBLIC_URL i els de GREGAL_ALLOWED_HOSTS (separats per comes).
func hostsDeclarats() []string {
	var out []string
	if b := publicBase(); b != "" {
		if u, err := url.Parse(b); err == nil && u.Host != "" {
			out = append(out, hostAmbPort(u.Host))
		}
	}
	for _, h := range strings.Split(os.Getenv("GREGAL_ALLOWED_HOSTS"), ",") {
		if h = hostAmbPort(h); h != "" {
			out = append(out, h)
		}
	}
	return out
}

// declarat diu si el host és un dels declarats. Una entrada sense port val
// per a qualsevol port d'aquell nom.
func declarat(host string) bool {
	host = hostAmbPort(host)
	if host == "" {
		return false
	}
	for _, d := range hostsDeclarats() {
		if d == host || d == nomHost(host) {
			return true
		}
	}
	return false
}

// hostPermes: el Host d'una petició a un servidor sense clau. Les webs amb nom
// (<nom>.<domini de publicació>) també hi passen: el domini és de
// l'administrador, i webHosts les serveix sense tocar l'API.
func (h *Hub) hostPermes(host string) bool {
	if hostLocal(host) || declarat(host) {
		return true
	}
	if d := h.def.publishDomain(); d != "" {
		if _, _, ok := webHostName(hostOnly(host), d); ok {
			return true
		}
	}
	return false
}

// origenPropi diu si la petició ve de la nostra pròpia web (o d'un client
// que no és un navegador).
func origenPropi(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	// L'extensió de Chrome truca des de chrome-extension://<id>. Una pàgina
	// web no pot fer-se passar per aquest origen.
	if strings.HasPrefix(origin, "chrome-extension://") {
		return true
	}
	// Sec-Fetch-Site el posa el navegador i una pàgina no el pot canviar. No
	// depèn del Host que ens arribi, així que també val darrere d'un proxy
	// que el reescrigui.
	switch strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))) {
	case "same-origin", "none":
		return true
	case "cross-site", "same-site":
		// «same-site» també és d'un altre: localhost:3000 i localhost:8097
		// comparteixen lloc, no origen.
		return origenDeclarat(origin)
	}
	// Sense Sec-Fetch-Site (navegadors vells, http fora de localhost) queda
	// l'Origin. Si tampoc n'hi ha, no és una pàgina web.
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false // «null» (pàgines aïllades, fitxers) i qualsevol cosa estranya
	}
	oh := hostAmbPort(u.Host)
	if oh == hostAmbPort(r.Host) || declarat(oh) {
		return true
	}
	// Darrere d'un proxy el Host pot ser el de dins; el de fora ve aquí. Una
	// pàgina aliena no pot afegir aquesta capçalera sense preflight.
	for _, fh := range strings.Split(r.Header.Get("X-Forwarded-Host"), ",") {
		if fh = hostAmbPort(fh); fh != "" && fh == oh {
			return true
		}
	}
	return false
}

// origenDeclarat: un Origin d'un altre lloc només passa si l'administrador
// l'ha declarat seu.
func origenDeclarat(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	return declarat(u.Host)
}
