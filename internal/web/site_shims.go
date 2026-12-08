package web

import (
	"bytes"
	"regexp"
	"strings"
)

// Les apps (/apps/<id>/), les webs publicades (/share/<id>/) i les webs amb
// nom servides des de l'origen de Gregal viuen sota un prefix. Una adreça
// que comença per «/» (src="/app.js", fetch('/api/tasks')) en sortia i
// anava a parar al Gregal mateix: la pàgina es quedava sense estil o l'app
// sense dades. El brief demanava adreces relatives, però el model les
// escrivia absolutes igualment i gastava passos (arrencar l'app, curl,
// pedaç, tornar a arrencar) fent que el servidor entengués el prefix. Ara el
// prefix el posa qui serveix la pàgina: als atributs de l'HTML i, per a les
// crides que fa el JavaScript (fetch, XMLHttpRequest, EventSource), amb un
// petit shim. Una adreça que ja porta el prefix, o que és d'un altre lloc
// («//cdn…», «https://…»), no es toca.

var reRootAttr = regexp.MustCompile(`(?i)(\s(?:src|href|action|formaction|poster)\s*=\s*["'])(/(?:[^/"'][^"']*)?)(["'])`)

// prefixRootURLs posa el prefix a les adreces de l'arrel dels atributs.
func prefixRootURLs(page []byte, prefix string) []byte {
	if prefix == "" {
		return page
	}
	return reRootAttr.ReplaceAllFunc(page, func(m []byte) []byte {
		sub := reRootAttr.FindSubmatch(m)
		val := string(sub[2])
		if val == prefix || strings.HasPrefix(val, prefix+"/") {
			return m
		}
		out := make([]byte, 0, len(m)+len(prefix))
		out = append(out, sub[1]...)
		out = append(out, prefix...)
		out = append(out, val...)
		return append(out, sub[3]...)
	})
}

// urlShim fa el mateix per a les crides del JavaScript. El prefix només
// porta lletres, xifres, «/», «-» i «_» (és un camí que Gregal mateix fa).
func urlShim(prefix string) string {
	return `<script>(function(){var P=` + jsString(prefix) + `;function f(u){return typeof u==="string"&&u.charAt(0)==="/"&&u.charAt(1)!=="/"&&u!==P&&u.indexOf(P+"/")!==0?P+u:u}` +
		`var F=window.fetch;if(F){window.fetch=function(i,o){return F.call(this,f(i),o)}}` +
		`var X=window.XMLHttpRequest&&XMLHttpRequest.prototype.open;if(X){XMLHttpRequest.prototype.open=function(m,u){var a=Array.prototype.slice.call(arguments);a[1]=f(u);return X.apply(this,a)}}` +
		`var E=window.EventSource;if(E){var S=function(u,c){return new E(f(u),c)};S.prototype=E.prototype;window.EventSource=S}})();</script>`
}

var reSafePrefix = regexp.MustCompile(`^/[A-Za-z0-9/_\-.]*$`)

func jsString(s string) string {
	if !reSafePrefix.MatchString(s) {
		return `""`
	}
	return `"` + s + `"`
}

// injectSiteShims prepara una pàgina HTML servida sota prefix (buit: a
// l'arrel del seu propi domini): adreces de l'arrel amb el prefix i, si la
// pàgina porta scripts, el shim de l'emmagatzematge i el de les crides.
func injectSiteShims(page []byte, prefix string) []byte {
	prefix = strings.TrimRight(prefix, "/")
	if !reSafePrefix.MatchString(prefix) {
		prefix = ""
	}
	page = prefixRootURLs(page, prefix)
	if !reScript.Match(page) || bytes.Contains(page, []byte(`"localStorage","sessionStorage"`)) {
		return page
	}
	shim := storageShim
	if prefix != "" {
		shim += urlShim(prefix)
	}
	for _, re := range []*regexp.Regexp{reHeadOpen, reHTMLOpen} {
		if loc := re.FindIndex(page); loc != nil {
			out := make([]byte, 0, len(page)+len(shim))
			out = append(out, page[:loc[1]]...)
			out = append(out, shim...)
			return append(out, page[loc[1]:]...)
		}
	}
	return append([]byte(shim), page...)
}
