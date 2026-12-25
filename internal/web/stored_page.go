package web

import (
	"bytes"
	"crypto/rand"
	"html"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Una web publicada corre en un origen opac i no pot desar res: una app de
// receptes o de torns ho perdia tot en tancar la pestanya. Quan algú obre una
// web que fa servir localStorage, el que rep és storedPage: una pàgina de
// Gregal que l'encasta, li passa el que va desar (al nom del marc, que
// storageShim llegeix abans de cap script de la web) i guarda el que hi
// canvia al dispositiu de qui la visita. La web continua aïllada: només pot
// enviar un text, que es desa sota la clau del seu enllaç i mai s'executa.

const storedMax = "1000000" // caràcters per web: l'origen és compartit amb Gregal

const storedPage = `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover"><title>{TITLE}</title>
<style nonce="{NONCE}">html,body{margin:0;height:100%;overflow:hidden}iframe{display:block;border:0;width:100%;height:100%}</style></head><body><script nonce="{NONCE}">(function(){
var K="gregal_site:{PREFIX}",f=document.createElement("iframe"),d="{}";
try{d=localStorage.getItem(K)||d}catch(e){}
f.name='gregal-store:{"localStorage":'+d+'}';f.title=document.title;f.allow="fullscreen; clipboard-write; geolocation; camera; microphone";f.src=location.href;
addEventListener("message",function(e){var s=e.source===f.contentWindow&&e.data&&e.data.gregalStore;if(typeof s!=="string"||s.length>{MAX})return;
try{var o=JSON.parse(s);if(o&&typeof o==="object")localStorage.setItem(K,JSON.stringify(o))}catch(x){}});
document.body.append(f)})();</script></body></html>`

var rePageTitle = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// servedStored respon amb storedPage si algú obre (no encasta) una pàgina
// d'una web que desa dades. Sense la capçalera del navegador (cercadors,
// http sense xifrar) es serveix la pàgina tal qual.
func servedStored(w http.ResponseWriter, r *http.Request, dir, prefix string, page []byte) bool {
	prefix = strings.TrimRight(prefix, "/")
	w.Header().Add("Vary", "Sec-Fetch-Dest")
	if r.Method != http.MethodGet || r.Header.Get("Sec-Fetch-Dest") != "document" || !reSafePrefix.MatchString(prefix) || !usesStorage(dir) {
		return false
	}
	title := ""
	if m := rePageTitle.FindSubmatch(page); m != nil {
		title = html.EscapeString(html.UnescapeString(strings.TrimSpace(string(m[1]))))
	}
	nonce := rand.Text()
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; style-src 'nonce-"+nonce+"'; frame-src 'self'; frame-ancestors 'none'; base-uri 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(strings.NewReplacer("{TITLE}", title, "{NONCE}", nonce, "{PREFIX}", prefix, "{MAX}", storedMax).Replace(storedPage)))
	return true
}

// usesStorage mira si alguna pàgina o script de la web fa servir localStorage.
func usesStorage(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".html", ".htm", ".js", ".mjs":
			raw, err := os.ReadFile(p)
			if err == nil && bytes.Contains(raw, []byte("localStorage")) {
				found = true
				return fs.SkipAll
			}
		}
		return nil
	})
	return found
}
