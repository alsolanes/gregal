package web

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"rsc.io/qr"
)

// L'enllaç d'una invitació porta el servidor i el codi: «https://servidor/invite#<codi>».
// El codi va després del # perquè no surti mai als registres del servidor ni a
// cap Referer: només el llegeix la pàgina (/invite), al navegador. Obert al
// mòbil amb l'app, la pàgina l'obre (gregal://invite?server=…&code=…) i l'app
// queda connectada a aquest servidor, a punt per crear el compte; sense l'app,
// la mateixa pàgina explica com instal·lar-la i permet crear el compte al
// navegador. El QR és el mateix enllaç.

// invitePath és la pàgina de l'enllaç (fora de /api: no demana token).
const invitePath = "/invite"

// invitationBase tria l'adreça del servidor per a l'enllaç: la pública
// (GREGAL_PUBLIC_URL) si n'hi ha, si no la que diu el client que l'ha demanada
// (la que fa servir l'administrador, que és la que coneix) i, sense cap de les
// dues, per on ha entrat la petició.
func invitationBase(r *http.Request, fromClient string) string {
	if b := publicBase(); b != "" {
		return b
	}
	if b := cleanServerOrigin(fromClient); b != "" {
		return b
	}
	return requestBase(r)
}

// cleanServerOrigin accepta només un origen http(s) («https://host[:port]»),
// sense usuari, camí, consulta ni fragment; qualsevol altra cosa és "".
func cleanServerOrigin(raw string) string {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" || len(raw) > 300 {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(u.Host, " \\@") {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// invitationLink: l'enllaç que es comparteix (buit si no se sap l'adreça).
func invitationLink(base, code string) string {
	if base == "" {
		return ""
	}
	return base + invitePath + "#" + code
}

// qrRows codifica el text en un QR (correcció M) i el torna fila a fila: «1»
// un mòdul negre, «0» un de blanc, sense el marge. Els clients el dibuixen
// (Canvas a l'Android, SVG a la web) amb quatre mòduls de marge blanc.
func qrRows(text string) []string {
	if text == "" {
		return nil
	}
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil
	}
	rows := make([]string, c.Size)
	var b strings.Builder
	for y := 0; y < c.Size; y++ {
		b.Reset()
		for x := 0; x < c.Size; x++ {
			if c.Black(x, y) {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
		rows[y] = b.String()
	}
	return rows
}

// decodeInviteRequest llegeix el cos opcional de POST /api/server/invitations:
// {server} és l'adreça per on el client veu el servidor. Un cos buit val.
func decodeInviteRequest(w http.ResponseWriter, r *http.Request) string {
	var req struct {
		Server string `json:"server"`
	}
	if r.Body == nil {
		return ""
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
	return req.Server
}

//go:embed invite.html
var invitePage []byte

// handleInvitePage serveix la pàgina de l'enllaç d'invitació. És la mateixa
// per a tothom i no porta cap dada: el codi és al fragment de l'adreça.
func handleInvitePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; font-src data:; script-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	_, _ = w.Write(calaPage(string(invitePage)))
}
