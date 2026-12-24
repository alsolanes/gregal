package tools

// Eines web: cerca i lectura de pàgines pensades per a un model, no per a
// una persona amb navegador.
//
// web_search pregunta primer a Exa (web_exa.go: API pensada per a agents,
// sense clau) i al SearXNG propi si n'hi ha; només si no troben res, a
// DuckDuckGo i Bing, que es llegeixen raspant HTML i bloquegen si se'ls
// insisteix (web_pausa.go). Els resultats de diversos motors es fusionen: el
// que surt a més d'un puja.
//
// web_fetch baixa la pàgina i en torna el contingut principal en markdown
// (vegeu webread.go): sense menús, peus, imatges ni formularis. Quan la
// via directa falla (JS, WAF, paywall), les alternatives (Exa, Wayback i el
// render de Firecrawl si n'hi ha) corren en paral·lel; archive.today és
// l'últim recurs. Les respostes es guarden uns minuts en memòria perquè
// repetir una cerca o una pàgina dins del mateix torn sigui immediat.

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/htmlindex"
)

// Límit de descàrrega web (anti-bomba) i timeouts.
const (
	WebMaxBodyBytes = 1_500_000
	// WebTimeout és el temps màxim de la via directa d'una pàgina i de
	// cada motor de cerca. 20 s eren massa per a un motor que no respon:
	// bloquejava la resposta de tots els altres.
	WebTimeout = 12 * time.Second
	// SearchEngineTimeout és el que s'espera cada motor. Els bons responen
	// en menys d'un segon; passat això, es fusiona el que hi hagi.
	SearchEngineTimeout = 8 * time.Second
	webCacheTTL         = 10 * time.Minute
)

// webUA és un user-agent de navegador: amb "Gregal/1.0" DuckDuckGo torna
// captcha i força llocs tornen 403.
const webUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"

// allowLocalFetch desbloqueja hosts locals (només per tests amb httptest;
// en producció el guard SSRF sempre rebutja loopback i metadades cloud).
var allowLocalFetch = false

// SearXNGBase retorna el SearXNG configurat (SEARXNG_URL) o buit si no
// n'hi ha: ja no s'assumeix cap servei local.
func SearXNGBase() string {
	if v := strings.TrimSpace(os.Getenv("SEARXNG_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	return ""
}

// ---- cache ----

type webCacheEntry struct {
	at  time.Time
	out string
}

var (
	webCacheMu sync.Mutex
	webCache   = map[string]webCacheEntry{}
)

func webCacheGet(key string) (string, bool) {
	webCacheMu.Lock()
	defer webCacheMu.Unlock()
	e, ok := webCache[key]
	if !ok || time.Since(e.at) > webCacheTTL {
		delete(webCache, key)
		return "", false
	}
	return e.out, true
}

func webCachePut(key, out string) {
	webCacheMu.Lock()
	defer webCacheMu.Unlock()
	if len(webCache) > 128 {
		for k, e := range webCache {
			if time.Since(e.at) > webCacheTTL {
				delete(webCache, k)
			}
		}
		if len(webCache) > 128 {
			webCache = map[string]webCacheEntry{}
		}
	}
	webCache[key] = webCacheEntry{at: time.Now(), out: out}
}

// WebCacheClear buida la cache (tests).
func WebCacheClear() {
	webCacheMu.Lock()
	webCache = map[string]webCacheEntry{}
	webCacheMu.Unlock()
}

// ---- cerca ----

// SearchHit és un resultat d'un motor.
type SearchHit struct {
	Title   string
	URL     string
	Snippet string
	Engine  string
	Date    string // AAAA-MM-DD, si el motor la sap
}

// searchEngine és un motor: nom + funció. La llista és una var perquè els
// tests puguin substituir-la.
type searchEngine struct {
	name string
	run  func(ctx context.Context, query string) ([]SearchHit, error)
	// reserva: només es consulta si els principals no troben res. Són els
	// motors que es llegeixen raspant HTML: com menys se'ls fa servir,
	// menys bloquegen.
	reserva bool
}

func webEngines() []searchEngine {
	var e []searchEngine
	if exaEndpoint != "" && !nomesSearXNG {
		e = append(e, searchEngine{name: "exa", run: searchExa})
	}
	if SearXNGBase() != "" {
		e = append(e, searchEngine{name: "searxng", run: searchSearXNG})
	}
	if !nomesSearXNG {
		e = append(e, searchEngine{name: "duckduckgo", run: searchDuckDuckGo, reserva: true},
			searchEngine{name: "bing", run: searchBing, reserva: true})
	}
	return e
}

// nomesSearXNG limita els motors al SearXNG configurat (tests: cap
// petició a internet).
var nomesSearXNG = false

// WebSearch cerca en paral·lel a tots els motors disponibles i fusiona.
// Torna títol+url+resum per resultat.
func WebSearch(query string, count int) (string, error) {
	return WebSearchCtx(context.Background(), query, count)
}

// WebSearchCtx és WebSearch amb el context del torn: els motors ja
// l'accepten, així que Esc els talla sense esperar els seus timeouts.
// Primer els motors principals; els de reserva, només si aquells no troben
// res. Un motor en pausa (web_pausa.go) ni es toca.
func WebSearchCtx(ctx context.Context, query string, count int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return "", fmt.Errorf("web_search: query buida")
	}
	if count <= 0 || count > 20 {
		count = 8
	}
	key := fmt.Sprintf("s|%d|%s", count, strings.ToLower(query))
	if out, ok := webCacheGet(key); ok {
		return out, nil
	}
	engines := webEngines()
	if len(engines) == 0 {
		return "", fmt.Errorf("web_search: cap motor de cerca disponible")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*SearchEngineTimeout+2*time.Second)
	defer cancel()
	results, merged := searchHits(ctx, engines, query, count)
	if len(merged) == 0 {
		if err := ctx.Err(); err != nil && errors.Is(err, context.Canceled) {
			return "", err
		}
		var why []string
		errs, bloquejats := 0, 0
		for _, r := range results {
			if r.err == nil {
				why = append(why, r.name+": 0 resultats")
				continue
			}
			errs++
			if esBloqueig(r.err) || r.pausa {
				bloquejats++
			}
			why = append(why, r.name+": "+shortErr(r.err))
		}
		if errs == len(results) {
			if bloquejats > 0 {
				return "", fmt.Errorf("web_search: ara mateix cap motor deixa cercar (%s). No ho tornis a provar en aquest torn: respon amb el que saps i digues que la cerca web no està disponible", strings.Join(why, "; "))
			}
			return "", fmt.Errorf("web_search: cap motor ha respost (%s)", strings.Join(why, "; "))
		}
		return "sense resultats (" + strings.Join(why, "; ") + ")", nil
	}
	var b strings.Builder
	var vies []string
	for _, r := range results {
		if r.err == nil && len(r.hits) > 0 {
			vies = append(vies, r.name)
		}
	}
	fmt.Fprintf(&b, "%d resultats per «%s» (via %s). Si falta informació, obre amb web_fetch només les pàgines necessàries en paral·lel.\n", len(merged), truncateInline(query, 80), strings.Join(vies, "+"))
	for i, h := range merged {
		title := strings.TrimSpace(h.Title)
		if title == "" {
			title = h.URL
		}
		lloc := h.URL
		if h.Date != "" {
			lloc += " · " + h.Date
		}
		fmt.Fprintf(&b, "%d. %s\n   %s\n", i+1, truncateInline(title, 160), lloc)
		// Els d'Exa porten el text de la pàgina: se'n deixa prou perquè
		// sovint no calgui obrir-la (i n'hi ha que bloquegen els agents).
		if s := strings.TrimSpace(collapseWS(html.UnescapeString(h.Snippet))); s != "" {
			fmt.Fprintf(&b, "   %s\n", truncateInline(s, 700))
		}
	}
	out := truncate(b.String(), MaxOutputChars)
	webCachePut(key, out)
	return out, nil
}

// resMotor és la resposta d'un motor (pausa: ni s'ha consultat).
func searchHits(ctx context.Context, engines []searchEngine, query string, count int) ([]resMotor, []SearchHit) {
	var principals, reserves []searchEngine
	for _, e := range engines {
		if e.reserva {
			reserves = append(reserves, e)
		} else {
			principals = append(principals, e)
		}
	}
	results := cercaMotors(ctx, principals, query)
	merged := fusiona(llistaHits(results), count)
	if len(merged) == 0 && len(reserves) > 0 && ctx.Err() == nil {
		results = append(results, cercaMotors(ctx, reserves, query)...)
		merged = fusiona(llistaHits(results), count)
	}
	return results, merged
}

// PhotoPages returns structured search results without parsing model-facing text.
func PhotoPages(ctx context.Context, query string) []SearchHit {
	_, pages := searchHits(ctx, webEngines(), query, 6)
	return pages
}

type resMotor struct {
	name  string
	hits  []SearchHit
	err   error
	pausa bool
}

// cercaMotors consulta els motors en paral·lel, saltant els que estan en
// pausa, i anota els que bloquegen.
func cercaMotors(ctx context.Context, engines []searchEngine, query string) []resMotor {
	results := make([]resMotor, len(engines))
	var wg sync.WaitGroup
	for i, e := range engines {
		if motiu, ok := enPausa(e.name); ok {
			results[i] = resMotor{name: e.name, err: errors.New(motiu), pausa: true}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			ectx, ecancel := context.WithTimeout(ctx, SearchEngineTimeout)
			defer ecancel()
			hits, err := e.run(ectx, query)
			if ctx.Err() == nil {
				anotaResultat(e.name, err)
			}
			for k := range hits {
				hits[k].Engine = e.name
			}
			results[i] = resMotor{name: e.name, hits: hits, err: err}
		}()
	}
	wg.Wait()
	return results
}

func llistaHits(results []resMotor) [][]SearchHit {
	var out [][]SearchHit
	for _, r := range results {
		if r.err == nil {
			out = append(out, r.hits)
		}
	}
	return out
}

func fusiona(llistes [][]SearchHit, count int) []SearchHit {
	type acc struct {
		hit   SearchHit
		score float64
		ordre int
	}
	byKey := map[string]*acc{}
	var ordre []string
	for _, hits := range llistes {
		for rank, h := range hits {
			u := strings.TrimSpace(h.URL)
			if u == "" || !strings.HasPrefix(u, "http") {
				continue
			}
			k := normURL(u)
			a, ok := byKey[k]
			if !ok {
				a = &acc{hit: h, ordre: len(ordre)}
				byKey[k] = a
				ordre = append(ordre, k)
			} else {
				// Queda el títol i el resum més llargs (més informatius).
				if len(h.Title) > len(a.hit.Title) {
					a.hit.Title = h.Title
				}
				if len(h.Snippet) > len(a.hit.Snippet) {
					a.hit.Snippet = h.Snippet
				}
				if a.hit.Date == "" {
					a.hit.Date = h.Date
				}
			}
			a.score += 1 / float64(rank+1)
		}
	}
	accs := make([]*acc, 0, len(ordre))
	for _, k := range ordre {
		accs = append(accs, byKey[k])
	}
	sort.SliceStable(accs, func(i, j int) bool {
		if accs[i].score != accs[j].score {
			return accs[i].score > accs[j].score
		}
		return accs[i].ordre < accs[j].ordre
	})
	out := make([]SearchHit, 0, len(accs))
	for _, a := range accs {
		out = append(out, a.hit)
		if count > 0 && len(out) >= count {
			break
		}
	}
	return out
}

// normURL iguala variants de la mateixa pàgina: esquema, www., barra final,
// paràmetres de seguiment i majúscules del host.
func normURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	host := strings.ToLower(strings.TrimPrefix(u.Host, "www."))
	q := u.Query()
	for k := range q {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "utm_") || lk == "fbclid" || lk == "gclid" || lk == "ref" || lk == "source" {
			q.Del(k)
		}
	}
	path := strings.TrimRight(u.Path, "/")
	s := host + path
	if enc := q.Encode(); enc != "" {
		s += "?" + enc
	}
	return s
}

// searchSearXNG consulta un SearXNG (format=json).
func searchSearXNG(ctx context.Context, query string) ([]SearchHit, error) {
	base := SearXNGBase()
	if base == "" {
		return nil, fmt.Errorf("SearXNG no configurat")
	}
	reqURL := base + "/search?q=" + url.QueryEscape(query) + "&format=json"
	body, err := webGet(ctx, reqURL, "application/json", 2_000_000)
	if err != nil {
		return nil, err
	}
	var data struct {
		Results []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("resposta no JSON: %v", err)
	}
	out := make([]SearchHit, 0, len(data.Results))
	for _, r := range data.Results {
		if strings.TrimSpace(r.URL) == "" {
			continue
		}
		out = append(out, SearchHit{Title: r.Title, URL: strings.TrimSpace(r.URL), Snippet: r.Content})
	}
	return out, nil
}

// duckduckgoBase i bingBase són vars per redirigir-los a servidors de prova.
var (
	duckduckgoBase = "https://html.duckduckgo.com/html/"
	bingBase       = "https://www.bing.com/search"
)

// searchDuckDuckGo llegeix la versió HTML (sense JS) de DuckDuckGo.
func searchDuckDuckGo(ctx context.Context, query string) ([]SearchHit, error) {
	body, err := webGet(ctx, duckduckgoBase+"?q="+url.QueryEscape(query)+"&kl=wt-wt", "text/html", 1_000_000)
	if err != nil {
		return nil, err
	}
	hits, err := parseDuckDuckGo(string(body))
	return rellevants(query, hits), err
}

func parseDuckDuckGo(src string) ([]SearchHit, error) {
	root, err := xhtml.Parse(strings.NewReader(src))
	if err != nil {
		return nil, err
	}
	var hits []SearchHit
	var cur *SearchHit
	var walk func(n *xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode {
			cls := attr(n, "class")
			switch {
			case n.DataAtom == atom.A && strings.Contains(cls, "result__a"):
				hits = append(hits, SearchHit{Title: collapseWS(textDe(n)), URL: ddgURL(attr(n, "href"))})
				cur = &hits[len(hits)-1]
				return
			case strings.Contains(cls, "result__snippet"):
				if cur != nil && cur.Snippet == "" {
					cur.Snippet = collapseWS(textDe(n))
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	if len(hits) == 0 {
		if t := strings.ToLower(htmlTitle(src)); strings.Contains(t, "anomaly") || strings.Contains(src, "anomaly-modal") {
			return nil, &bloqueig{motiu: "DuckDuckGo demana captcha"}
		}
	}
	out := hits[:0]
	for _, h := range hits {
		if h.URL != "" && !strings.Contains(h.URL, "duckduckgo.com/y.js") {
			out = append(out, h)
		}
	}
	return out, nil
}

// ddgURL desfà el redirector //duckduckgo.com/l/?uddg=<url>.
func ddgURL(href string) string {
	href = strings.TrimSpace(href)
	if strings.HasPrefix(href, "//") {
		href = "https:" + href
	}
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	if strings.Contains(u.Host, "duckduckgo.com") {
		if d := u.Query().Get("uddg"); d != "" {
			return d
		}
		return ""
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		return u.String()
	}
	return ""
}

// searchBing llegeix el canal RSS de Bing (XML net, sense scraping).
func searchBing(ctx context.Context, query string) ([]SearchHit, error) {
	// setlang/cc fixos: amb l'Accept-Language en català el canal RSS de
	// Bing tornava resultats d'una altra cerca (vist en viu: fòrums de
	// correu per a una consulta sobre una biblioteca Go).
	body, err := webGet(ctx, bingBase+"?format=rss&setlang=en&cc=US&q="+url.QueryEscape(query), "application/rss+xml, application/xml, text/xml", 1_000_000)
	if err != nil {
		return nil, err
	}
	hits, err := parseBingRSS(body)
	return rellevants(query, hits), err
}

func parseBingRSS(body []byte) ([]SearchHit, error) {
	var rss struct {
		Items []struct {
			Title string `xml:"title"`
			Link  string `xml:"link"`
			Desc  string `xml:"description"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(body, &rss); err != nil {
		return nil, fmt.Errorf("RSS il·legible: %v", err)
	}
	out := make([]SearchHit, 0, len(rss.Items))
	for _, it := range rss.Items {
		link := strings.TrimSpace(it.Link)
		if link == "" {
			continue
		}
		out = append(out, SearchHit{
			Title:   collapseWS(html.UnescapeString(reTag.ReplaceAllString(it.Title, ""))),
			URL:     link,
			Snippet: collapseWS(html.UnescapeString(reTag.ReplaceAllString(it.Desc, ""))),
		})
	}
	return out, nil
}

// apiUA: les API obertes que demanen identificar-se (MusicBrainz ho exigeix i
// bloqueja els navegadors anònims) reben el nom de l'app en lloc del navegador.
const apiUA = "Gregal/1.0 (+https://github.com/alsolanes/gregal)"

// La Viquipèdia i Commons també: a un navegador fals li tornen 429 (la seva
// política d'agents ho demana), i sense ells no hi havia foto principal de
// l'article i les cerques de fotos sortien buides o amb una foto qualsevol.
func uaFor(host string) string {
	h := strings.TrimPrefix(strings.ToLower(host), "www.")
	switch h {
	case "musicbrainz.org", "api.open-meteo.com", "geocoding-api.open-meteo.com", "openlibrary.org", "photon.komoot.io", "wger.de":
		return apiUA
	}
	if h = strings.Split(h, ":")[0]; h == "wikipedia.org" || h == "wikimedia.org" || strings.HasSuffix(h, ".wikipedia.org") || strings.HasSuffix(h, ".wikimedia.org") {
		return apiUA
	}
	return webUA
}

// webGet fa un GET amb capçaleres de navegador i cos limitat.
func webGet(ctx context.Context, target, accept string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", uaFor(req.URL.Host))
	req.Header.Set("Accept", accept+";q=0.9,*/*;q=0.5")
	req.Header.Set("Accept-Language", "ca,es;q=0.8,en;q=0.7")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, bloqueigHTTP(resp.StatusCode, resp.Header.Get("Retry-After"))
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

// WebEnginesDisponibles prova cada motor amb una cerca curta i diu quins
// responen (per al --doctor).
func WebEnginesDisponibles(ctx context.Context) (ok []string, ko []string) {
	for _, e := range webEngines() {
		ectx, cancel := context.WithTimeout(ctx, 6*time.Second)
		hits, err := e.run(ectx, "gregal agent")
		cancel()
		if err != nil || len(hits) == 0 {
			ko = append(ko, e.name)
			continue
		}
		ok = append(ok, e.name)
	}
	return ok, ko
}

// ---- lectura de pàgines ----

// WebBlockedHost és webBlockedHost per a qui llegeix fonts fora d'aquest
// paquet (les responsabilitats, B6): el mateix criteri que web_fetch.
func WebBlockedHost(host string) bool { return webBlockedHost(host) }

// HTMLToText és htmlToText exportat (pàgina sencera en text pla).
func HTMLToText(src string) string { return htmlToText(src) }

// webBlockedHost rebutja loopback, 0.0.0.0, metadades cloud i noms locals.
// El DNS rebinding queda fora d'abast (agent monousuari a xarxa domèstica).
func webBlockedHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return true
	}
	if hn, _, err := net.SplitHostPort(h); err == nil {
		h = hn
	}
	h = strings.Trim(h, "[]")
	if h == "localhost" || h == "localhost.localdomain" || h == "0.0.0.0" ||
		h == "169.254.169.254" || h == "::" || h == "::1" {
		return true
	}
	if strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".lan") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
			ip.IsMulticast() || ip.IsUnspecified()
	}
	return false
}

// Firecrawl (render amb navegador), només si FIRECRAWL_URL el diu: abans
// s'assumia a 127.0.0.1:3002, gairebé mai hi era i cada lectura fallida
// sumava «render local no disponible» als motius.
const FirecrawlTimeout = 60 * time.Second

// waybackAPIBase i archiveTodayDomains són vars per poder-les redirigir a
// servidors de prova en els tests.
var waybackAPIBase = "https://archive.org"

var archiveTodayDomains = []string{"archive.ph", "archive.md", "archive.li", "archive.is"}

// FirecrawlBase retorna el Firecrawl configurat (FIRECRAWL_URL) o buit.
func FirecrawlBase() string {
	return strings.TrimRight(strings.TrimSpace(os.Getenv("FIRECRAWL_URL")), "/")
}

// WebFetchOpts són les opcions de lectura d'una pàgina.
type WebFetchOpts struct {
	MaxChars int
	// Find, si no és buit, torna només els paràgrafs que contenen el text
	// (o les seves paraules), amb el seu número: per a pàgines llargues.
	Find string
	// Raw torna la pàgina sencera en text pla (sense extreure el bloc
	// principal): per quan el lector deixa fora el que buscaves.
	Raw bool
}

// WebFetch baixa una URL i en torna el contingut principal en markdown.
// Manté la signatura antiga; les opcions noves són a WebFetchOpts.
func WebFetch(rawURL string, maxChars int) (string, error) {
	return WebFetchOpts_(rawURL, WebFetchOpts{MaxChars: maxChars})
}

// WebFetchOpts_ és WebFetch amb opcions: cadena de recuperació directe →
// (Exa ‖ còpia arxivada ‖ render, en paral·lel) → archive.today. Cada via
// que no és en viu porta etiqueta de procedència.
// WebFetchOpts_Ctx afegeix el context del torn: si Esc arriba a mitja
// descàrrega, el torn avorta de seguida (la descàrrega de fons mor amb el
// seu timeout propi; el canal amb buffer evita que deixi goroutines
// clavades). Best-effort honest: la pila de fetch encara no porta ctx.
func WebFetchOpts_Ctx(ctx context.Context, rawURL string, o WebFetchOpts) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	type res struct {
		out string
		err error
	}
	ch := make(chan res, 1)
	go func() {
		out, err := WebFetchOpts_(rawURL, o)
		ch <- res{out, err}
	}()
	select {
	case r := <-ch:
		return r.out, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

var pageLoads sync.Map // cache key → shared page load, only while in flight

func WebFetchOpts_(rawURL string, o WebFetchOpts) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("web_fetch: cal una URL http(s) completa")
	}
	if !allowLocalFetch && webBlockedHost(u.Host) {
		return "", fmt.Errorf("web_fetch: host local o reservat bloquejat")
	}
	if o.MaxChars <= 0 || o.MaxChars > 30000 {
		o.MaxChars = MaxOutputChars
	}
	// A fragment never reaches the HTTP server. Keep client-side routes
	// distinct for renderers, but share ordinary section links.
	if !strings.ContainsAny(u.Fragment, "/!?") {
		u.Fragment, u.RawFragment = "", ""
	}
	key := fmt.Sprintf("f|%t|%s", o.Raw, u.String())
	load, shared := pageLoads.LoadOrStore(key, sync.OnceValues(func() (*pagina, error) {
		return cachedPage(key, u, o.Raw)
	}))
	if !shared {
		defer pageLoads.Delete(key)
	}
	pg, err := load.(func() (*pagina, error))()
	if err != nil {
		return "", err
	}
	// Filtering and truncation belong to the caller, never the shared result.
	return pg.render(o), nil
}

func cachedPage(key string, u *url.URL, rawPage bool) (*pagina, error) {
	var pg *pagina
	if cached, ok := webCacheGet(key); ok {
		pg = &pagina{}
		_ = json.Unmarshal([]byte(cached), pg)
	}
	if pg == nil {
		var attempts []string
		p, err := webFetchDirectPage(u.String(), WebTimeout, rawPage)
		if err == nil {
			pg = p
		} else {
			attempts = append(attempts, "directe: "+shortErr(err))
			p, why := webFetchFallbacks(u.String(), rawPage, !webBlockedHost(u.Host))
			attempts = append(attempts, why...)
			if p == nil {
				if errorDeBloqueig(err) {
					return nil, fmt.Errorf("web_fetch: %s (%s)", avisBloqueig(u.Hostname()), strings.Join(attempts, "; "))
				}
				return nil, fmt.Errorf("web_fetch: pàgina il·legible (%s)", strings.Join(attempts, "; "))
			}
			pg = p
		}
		if raw, err := json.Marshal(pg); err == nil {
			webCachePut(key, string(raw))
		}
	}
	return pg, nil
}

// pagina és el resultat llegit (es desa a la cache com a JSON).
type pagina struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Byline    string `json:"byline"`
	Published string `json:"published"`
	Words     int    `json:"words"`
	Whole     bool   `json:"whole"`
	Body      string `json:"body"`
	Origen    string `json:"origen"` // "" en viu; si no, etiqueta de procedència
}

// render munta la sortida per al model: capçalera curta + cos, amb find i
// retall.
func (p *pagina) render(o WebFetchOpts) string {
	var h strings.Builder
	if p.Origen != "" {
		h.WriteString(p.Origen + "\n")
	}
	if t := strings.TrimSpace(p.Title); t != "" {
		h.WriteString("# " + t + "\n")
	}
	meta := []string{p.URL}
	if p.Published != "" {
		meta = append(meta, "data "+p.Published)
	}
	if p.Byline != "" {
		meta = append(meta, "autor "+p.Byline)
	}
	meta = append(meta, fmt.Sprintf("%d paraules", p.Words))
	if p.Whole {
		meta = append(meta, "pàgina sencera")
	} else {
		meta = append(meta, "contingut principal")
	}
	h.WriteString(strings.Join(meta, " · ") + "\n\n")
	body := p.Body
	if f := strings.TrimSpace(o.Find); f != "" {
		body = cercaParagrafs(body, f)
	}
	out := h.String() + body
	if len(out) > o.MaxChars {
		tall := o.MaxChars
		for tall > 0 && tall < len(out) && (out[tall]&0xC0) == 0x80 {
			tall--
		}
		nota := fmt.Sprintf("\n…(retallat: %d de %d caràcters; demana max_chars més gran, o find:\"text\" per veure només els paràgrafs que el contenen)", tall, len(out))
		out = out[:tall] + nota
	}
	return out
}

// cercaParagrafs torna els paràgrafs que contenen el text (o, si cap no el
// conté sencer, els que contenen alguna de les seves paraules de 4+ lletres).
func cercaParagrafs(body, find string) string {
	pars := strings.Split(body, "\n\n")
	lf := strings.ToLower(find)
	match := func(p string, terms []string) bool {
		lp := strings.ToLower(p)
		for _, t := range terms {
			if strings.Contains(lp, t) {
				return true
			}
		}
		return false
	}
	var idx []int
	for i, p := range pars {
		if match(p, []string{lf}) {
			idx = append(idx, i)
		}
	}
	if len(idx) == 0 {
		var terms []string
		for _, w := range strings.Fields(lf) {
			if len([]rune(w)) >= 4 {
				terms = append(terms, w)
			}
		}
		if len(terms) > 0 {
			for i, p := range pars {
				if match(p, terms) {
					idx = append(idx, i)
				}
			}
		}
	}
	if len(idx) == 0 {
		return fmt.Sprintf("(cap paràgraf conté «%s»; la pàgina té %d paràgrafs)", find, len(pars))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d de %d paràgrafs contenen «%s»:\n\n", len(idx), len(pars), find)
	for _, i := range idx {
		fmt.Fprintf(&b, "[¶%d] %s\n\n", i+1, strings.TrimSpace(pars[i]))
	}
	return strings.TrimSpace(b.String())
}

// webFetchFallbacks corre alhora el render (si n'hi ha), Exa i el Wayback:
// el render o Exa guanyen en quant responen (són la pàgina d'ara o gairebé);
// la còpia arxivada, només si cap dels dos no en té. Si tampoc, archive.today.
// Torna la pàgina i les raons de cada via que ha fallat.
// public=false (hosts locals: només tests) no consulta cap servei de fora:
// ni Exa ni cap arxiu públic tenen pàgines d'una xarxa privada.
func webFetchFallbacks(target string, raw bool, public bool) (*pagina, []string) {
	type r struct {
		p   *pagina
		via string
		err error
	}
	vies := 0
	ch := make(chan r, 3)
	if FirecrawlBase() != "" {
		vies++
		go func() {
			md, err := webFetchFirecrawl(target)
			if err != nil {
				ch <- r{nil, "render", err}
				return
			}
			ch <- r{&pagina{URL: target, Title: firstLineTitle(md), Body: md, Words: comptaParaules(md),
				Origen: "〔render en viu via navegador local〕"}, "render", nil}
		}()
	}
	if public {
		vies += 2
		go func() {
			if motiu, ok := enPausa("exa"); ok {
				ch <- r{nil, "exa", errors.New(motiu)}
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			p, err := webFetchExa(ctx, target)
			anotaResultat("exa", err)
			if err != nil {
				ch <- r{nil, "exa", err}
				return
			}
			p.Origen = "〔llegida via Exa: còpia del seu índex, pot no ser la versió d'avui〕"
			ch <- r{p, "exa", nil}
		}()
		go func() {
			if motiu, ok := enPausa("arxiu"); ok {
				ch <- r{nil, "arxiu", errors.New(motiu)}
				return
			}
			p, when, err := webFetchWaybackPage(target, raw)
			anotaResultat("arxiu", err)
			if err != nil {
				ch <- r{nil, "arxiu", err}
				return
			}
			p.Origen = fmt.Sprintf("〔còpia arxivada del %s — pot estar desactualitzada〕", when)
			ch <- r{p, "arxiu", nil}
		}()
	}
	var why []string
	var arxiu *pagina
	for i := 0; i < vies; i++ {
		got := <-ch
		if got.err != nil {
			why = append(why, got.via+": "+shortErr(got.err))
			continue
		}
		if got.via != "arxiu" {
			return got.p, why
		}
		arxiu = got.p
	}
	if arxiu != nil {
		return arxiu, why
	}
	if !public {
		return nil, why
	}
	if motiu, ok := enPausa("archive.today"); ok {
		return nil, append(why, "archive.today: "+motiu)
	}
	if text, err := webFetchArchiveToday(target); err == nil {
		return &pagina{URL: target, Body: text, Words: comptaParaules(text), Whole: true,
			Origen: "〔còpia d'arxiu (archive.today) — verifica la data a la capçalera〕"}, why
	} else {
		why = append(why, "archive.today: "+shortErr(err))
	}
	return nil, why
}

func firstLineTitle(md string) string {
	l := strings.TrimSpace(firstLine(md))
	return strings.TrimSpace(strings.TrimLeft(l, "# "))
}

func shortErr(err error) string {
	s := strings.TrimSpace(err.Error())
	s = strings.TrimPrefix(s, "web_fetch: ")
	return truncateInline(s, 90)
}

// webFetchDirectPage baixa una URL http/https i en fa la lectura. Rebutja
// també els 200-trampa (intersticials WAF/captcha amb cos fals).
func webFetchDirectPage(target string, timeout time.Duration, raw bool) (*pagina, error) {
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("massa redireccions")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return fmt.Errorf("redirecció a esquema no suportat")
			}
			if !allowLocalFetch && webBlockedHost(req.URL.Host) {
				return fmt.Errorf("redirecció a host bloquejat")
			}
			return nil
		},
	}
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", uaFor(req.URL.Host))
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,text/plain;q=0.8,application/json;q=0.8,*/*;q=0.5")
	req.Header.Set("Accept-Language", "ca,es;q=0.8,en;q=0.7")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("web_fetch: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("web_fetch: HTTP %d", resp.StatusCode)
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "text") && !strings.Contains(ct, "json") &&
		!strings.Contains(ct, "xml") {
		return nil, fmt.Errorf("web_fetch: contingut no textual (%s)", ct)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, WebMaxBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > WebMaxBodyBytes {
		return nil, fmt.Errorf("web_fetch: pàgina massa gran (>1.5MB)")
	}
	final := target
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	return llegeixCos(final, ct, cosUTF8(ct, body), raw)
}

// cosUTF8 torna el cos de la pàgina en UTF-8. Si ja ho és, tal qual. Si no,
// amb la codificació que declara el Content-Type o el <meta charset> de la
// pàgina, i si no en declara cap, windows-1252, com fan els navegadors.
// Abans es llegia sempre com a UTF-8: les webs en ISO-8859-1 (marca.com,
// molts diaris i webs antigues) arribaven com «F�tbol» al model i a la
// targeta de l'eina.
func cosUTF8(ct string, body []byte) string {
	if utf8.Valid(body) {
		return string(body)
	}
	nom := charsetDe(ct)
	if nom == "" {
		nom = metaCharset(body[:min(len(body), 4096)])
	}
	if enc, err := htmlindex.Get(nom); nom != "" && err == nil {
		if out, err := enc.NewDecoder().Bytes(body); err == nil {
			return string(out)
		}
	}
	if out, err := charmap.Windows1252.NewDecoder().Bytes(body); err == nil {
		return string(out)
	}
	return string(body)
}

var reMetaCharset = regexp.MustCompile(`(?i)<meta[^>]+charset\s*=\s*["']?\s*([a-z0-9_\-:.]+)`)

// charsetDe treu el charset=… d'un Content-Type («text/html; charset=iso-8859-1»).
func charsetDe(ct string) string {
	i := strings.Index(strings.ToLower(ct), "charset=")
	if i < 0 {
		return ""
	}
	v := strings.TrimSpace(ct[i+len("charset="):])
	if j := strings.IndexAny(v, "; "); j >= 0 {
		v = v[:j]
	}
	return strings.Trim(v, `"'`)
}

// metaCharset busca <meta charset="…"> o <meta http-equiv … content="…; charset=…">.
func metaCharset(head []byte) string {
	if m := reMetaCharset.FindSubmatch(head); m != nil {
		return string(m[1])
	}
	return ""
}

// llegeixCos converteix el cos segons el tipus: HTML → lector; JSON/text →
// tal qual (compactat).
func llegeixCos(final, ct, body string, raw bool) (*pagina, error) {
	s := strings.TrimSpace(body)
	esHTML := strings.Contains(ct, "html") || (ct == "" && (strings.HasPrefix(strings.ToLower(s), "<!doctype") || strings.HasPrefix(strings.ToLower(s), "<html"))) ||
		(strings.Contains(ct, "xml") && strings.Contains(strings.ToLower(s[:min(len(s), 300)]), "<html"))
	if !esHTML {
		if strings.Contains(ct, "json") {
			var v any
			if json.Unmarshal([]byte(s), &v) == nil {
				if pretty, err := json.MarshalIndent(v, "", " "); err == nil {
					s = string(pretty)
				}
			}
		}
		if s == "" {
			return nil, fmt.Errorf("web_fetch: la pàgina no té text llegible")
		}
		return &pagina{URL: final, Body: s, Words: comptaParaules(s), Whole: true}, nil
	}
	if title := htmlTitle(body); isInterstitialTitle(title) {
		return nil, fmt.Errorf("web_fetch: intersticial de bot (%s)", truncateInline(title, 60))
	}
	if raw {
		text := htmlToText(body)
		if strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("web_fetch: la pàgina no té text llegible")
		}
		return &pagina{URL: final, Title: netejaTitol(htmlTitle(body)), Body: text, Words: comptaParaules(text), Whole: true}, nil
	}
	base, _ := url.Parse(final)
	doc := ReadableHTML(body, base)
	if strings.TrimSpace(doc.Markdown) == "" {
		return nil, fmt.Errorf("web_fetch: la pàgina no té text llegible")
	}
	if doc.Canonical != "" && strings.HasPrefix(doc.Canonical, "http") {
		final = doc.Canonical
	}
	return &pagina{URL: final, Title: doc.Title, Byline: doc.Byline, Published: doc.Published,
		Words: doc.Words, Whole: doc.Whole, Body: doc.Markdown}, nil
}

var (
	reScript  = regexp.MustCompile(`(?is)<(script|style|noscript|template|svg)[^>]*>.*?</(script|style|noscript|template|svg)>`)
	reComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	reTag     = regexp.MustCompile(`<[^>]+>`)
	reWS      = regexp.MustCompile(`[ \t\f\v]+`)
)

// htmlToText converteix HTML en text pla (pàgina sencera, sense lector).
func htmlToText(src string) string {
	s := reScript.ReplaceAllString(src, "\n")
	s = reComment.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "</p>", "\n")
	s = strings.ReplaceAll(s, "<br", "\n<br")
	s = strings.ReplaceAll(s, "</li>", "\n")
	s = strings.ReplaceAll(s, "</h1>", "\n")
	s = strings.ReplaceAll(s, "</h2>", "\n")
	s = strings.ReplaceAll(s, "</h3>", "\n")
	s = strings.ReplaceAll(s, "</h4>", "\n")
	s = strings.ReplaceAll(s, "</tr>", "\n")
	s = reTag.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	var lines []string
	for _, ln := range strings.Split(s, "\n") {
		ln = strings.TrimSpace(reWS.ReplaceAllString(ln, " "))
		if ln != "" {
			lines = append(lines, ln)
		}
	}
	return strings.Join(lines, "\n")
}

func collapseWS(s string) string {
	return strings.TrimSpace(reWS.ReplaceAllString(strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), " ", " "), " "))
}

func truncateInline(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	tall := n
	for tall > 0 && (s[tall]&0xC0) == 0x80 {
		tall--
	}
	return s[:tall] + "…"
}

var reTitle = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// htmlTitle extreu el <title> (per detectar intersticials abans de netejar).
func htmlTitle(body string) string {
	m := reTitle.FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(collapseWS(html.UnescapeString(reTag.ReplaceAllString(m[1], ""))))
}

// isInterstitialTitle detecta 200-trampa: Cloudflare, captchas i WAF.
func isInterstitialTitle(title string) bool {
	lower := strings.ToLower(title)
	markers := []string{
		"just a moment", "attention required", "verify you are human",
		"verifying you are", "are you a robot", "captcha", "access denied",
		"403 forbidden", "406 waf", "waf forbidden", "redirecting",
		"prove your humanity", "pardon our interruption", "you have been blocked",
		"request unsuccessful",
	}
	for _, m := range markers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

// firecrawlDisponible diu si hi ha un render local escoltant (comprovació
// de port, 300 ms, recordada un minut): sense ell no s'espera cap timeout.
func firecrawlDisponible() bool {
	base := FirecrawlBase()
	if v, ok := webCacheGet("fc|" + base); ok {
		return v == "1"
	}
	u, err := url.Parse(base)
	ok := false
	if err == nil {
		host := u.Host
		if !strings.Contains(host, ":") {
			host += ":80"
		}
		if c, err := net.DialTimeout("tcp", host, 300*time.Millisecond); err == nil {
			c.Close()
			ok = true
		}
	}
	if ok {
		webCachePut("fc|"+base, "1")
	} else {
		webCachePut("fc|"+base, "0")
	}
	return ok
}

// webFetchFirecrawl renderitza amb el navegador local (JS, SPA i WAF lleugers).
func webFetchFirecrawl(target string) (string, error) {
	if !firecrawlDisponible() {
		return "", fmt.Errorf("web_fetch: render local no disponible (%s)", FirecrawlBase())
	}
	payload, _ := json.Marshal(map[string]any{
		"url": target, "formats": []string{"markdown"}, "onlyMainContent": true,
	})
	client := &http.Client{Timeout: FirecrawlTimeout}
	req, err := http.NewRequest("POST", FirecrawlBase()+"/v1/scrape", strings.NewReader(string(payload)))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("web_fetch: render no respon: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2_000_000))
	if err != nil {
		return "", err
	}
	var data struct {
		Success bool `json:"success"`
		Data    struct {
			Markdown string `json:"markdown"`
			Title    string `json:"title"`
		} `json:"data"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &data); err != nil || !data.Success {
		msg := data.Error
		if msg == "" {
			msg = "resposta no vàlida"
		}
		return "", fmt.Errorf("web_fetch: render fallit (%s)", truncateInline(msg, 80))
	}
	md := strings.TrimSpace(data.Data.Markdown)
	if md == "" || isInterstitialTitle(data.Data.Title) || isInterstitialTitle(firstLine(md)) {
		return "", fmt.Errorf("web_fetch: el render ha tornat un intersticial")
	}
	return md, nil
}

func firstLine(s string) string {
	if i := strings.Index(s, "\n"); i >= 0 {
		return s[:i]
	}
	return s
}

// webFetchWayback recupera la snapshot més propera (text, data).
func webFetchWayback(target string) (string, string, error) {
	p, when, err := webFetchWaybackPage(target, false)
	if err != nil {
		return "", "", err
	}
	return p.Body, when, nil
}

func webFetchWaybackPage(target string, raw bool) (*pagina, string, error) {
	client := &http.Client{Timeout: 12 * time.Second}
	api := waybackAPIBase + "/wayback/available?url=" + url.QueryEscape(target)
	resp, err := client.Get(api)
	if err != nil {
		return nil, "", fmt.Errorf("web_fetch: arxiu no respon: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, "", &bloqueig{motiu: "l'arxiu (Wayback) limita les consultes", espera: retryAfter(resp.Header.Get("Retry-After"))}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("web_fetch: arxiu HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 200_000))
	if err != nil {
		return nil, "", err
	}
	var data struct {
		Snapshots struct {
			Closest struct {
				URL       string `json:"url"`
				Timestamp string `json:"timestamp"`
			} `json:"closest"`
		} `json:"archived_snapshots"`
	}
	if err := json.Unmarshal(body, &data); err != nil || data.Snapshots.Closest.URL == "" {
		return nil, "", fmt.Errorf("web_fetch: sense còpia arxivada")
	}
	p, err := webFetchDirectPage(data.Snapshots.Closest.URL, 20*time.Second, raw)
	if err != nil {
		return nil, "", err
	}
	// D'una pàgina que només es pinta amb JavaScript (Reddit) l'arxiu en
	// guarda la carcassa: sense la línia de la barra de Wayback, no queda res.
	var resta []string
	for _, ln := range strings.Split(p.Body, "\n") {
		if !strings.Contains(ln, "Wayback Machine") {
			resta = append(resta, ln)
		}
	}
	if comptaParaules(strings.Join(resta, "\n")) == 0 {
		return nil, "", fmt.Errorf("web_fetch: la còpia arxivada és buida")
	}
	p.URL = target
	ts := data.Snapshots.Closest.Timestamp
	when := ts
	if len(ts) >= 8 {
		when = ts[0:4] + "-" + ts[4:6] + "-" + ts[6:8]
	}
	return p, when, nil
}

// webFetchArchiveToday prova els dominis rotatius (paywalls i esborrats).
func webFetchArchiveToday(target string) (string, error) {
	client := &http.Client{Timeout: 12 * time.Second}
	for _, d := range archiveTodayDomains {
		req, err := http.NewRequest("GET", "https://"+d+"/newest/"+target, nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", webUA)
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, WebMaxBodyBytes+1))
		resp.Body.Close()
		if err != nil || resp.StatusCode == http.StatusTooManyRequests {
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			continue
		}
		s := string(body)
		if !archiveBodyOK(s) {
			continue
		}
		base, _ := url.Parse(target)
		doc := ReadableHTML(s, base)
		text := doc.Markdown
		if strings.TrimSpace(text) == "" {
			continue
		}
		return text, nil
	}
	return "", fmt.Errorf("web_fetch: archive.today sense còpia útil")
}

// archiveBodyOK rebutja els 429/intersticials amb cos gros (èxits falsos).
func archiveBodyOK(body string) bool {
	if len(body) < 3000 {
		return false
	}
	lower := strings.ToLower(body)
	for _, m := range []string{
		"too many requests", "retry later", "rate limit", "rate-limit",
		"just a moment", "attention required", "are you a robot",
	} {
		if strings.Contains(lower, m) {
			return false
		}
	}
	return !isInterstitialTitle(htmlTitle(body))
}

// ImageHit és un resultat d'imatge: títol, URL de la pàgina d'on surt i URL
// de la pròpia imatge (inline img_src).
type ImageHit struct {
	Title string
	Page  string
	Img   string
}

type imageSearchKey struct{}
type ImageSearch func(context.Context, string, int) ([]ImageHit, error)

func WithImageSearch(ctx context.Context, search ImageSearch) context.Context {
	return context.WithValue(ctx, imageSearchKey{}, search)
}

// ErrImagesUnavailable: the photo sources did not answer, which is not the same
// as having no photo of the subject.
var ErrImagesUnavailable = errors.New("image search is temporarily unavailable (this says nothing about the subject): do not repeat it with other words")

// PhotoLibrary is the search a model asks for itself, for a site or an answer:
// without an own engine, stock-like photos first. The few daily searches
// Openverse allows are not spent on the small photos the app adds to cards.
func PhotoLibrary(ctx context.Context, query string, count int) ([]ImageHit, error) {
	if SearXNGBase() == "" {
		if hits, err := openverseImages(ctx, openverseAPI, query, count); err == nil && len(hits) > 0 {
			return hits, nil
		}
	}
	return ImageCandidates(ctx, query, count)
}

// ImageCandidates collects the configured image engine and encyclopedic options.
func ImageCandidates(ctx context.Context, query string, count int) ([]ImageHit, error) {
	var hits []ImageHit
	var searxErr error
	lead, leadOK := wikiLeadImage(ctx, wikiLeadAPI, query)
	if base := SearXNGBase(); base != "" {
		hits, searxErr = searxImages(ctx, base, query)
	}
	if len(hits) == 0 {
		var commonsErr error
		hits, commonsErr = commonsImages(ctx, commonsAPI, query, count)
		if commonsErr != nil && !leadOK {
			return nil, fmt.Errorf("%w (%v)", ErrImagesUnavailable, errors.Join(searxErr, commonsErr))
		}
	}
	if leadOK {
		rest := []ImageHit{lead}
		for _, h := range hits {
			if h.Img != lead.Img {
				rest = append(rest, h)
			}
		}
		hits = rest
	}
	return hits, nil
}

// WebImages busca imatges i en torna les primeres en text per al model: títol,
// pàgina d'origen i URL de la imatge, a punt per incrustar com a ![títol](img).
// Amb SearXNG configurat cerca a tot el web (categories=images); sense, o si no
// en troba cap, cau a Openverse i a Wikimedia Commons, que no demanen clau i
// tenen llicències lliures: el vent pot ensenyar fotos de llocs, persones, obres o objectes
// també en un mòbil sense cap servei propi.
func WebImages(ctx context.Context, query string, count int) (string, error) {
	if count <= 0 || count > 12 {
		count = 6
	}
	var hits []ImageHit
	var err error
	if search, _ := ctx.Value(imageSearchKey{}).(ImageSearch); search != nil {
		hits, err = search(ctx, query, count)
	} else {
		hits, err = PhotoLibrary(ctx, query, count)
	}
	if len(hits) == 0 {
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf("cap imatge per a %q", query)
	}
	var b strings.Builder
	for i, h := range hits {
		if i >= count {
			break
		}
		fmt.Fprintf(&b, "%d. %s\n   image: %s\n   page: %s\n", i+1, h.Title, h.Img, h.Page)
	}
	return b.String(), nil
}

func searxImages(ctx context.Context, base, query string) ([]ImageHit, error) {
	body, err := webGet(ctx, base+"/search?q="+url.QueryEscape(query)+"&categories=images&format=json", "application/json", 2_000_000)
	if err != nil {
		return nil, err
	}
	var data struct {
		Results []struct {
			Title  string `json:"title"`
			URL    string `json:"url"`
			ImgSrc string `json:"img_src"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("resposta no JSON: %v", err)
	}
	var hits []ImageHit
	for _, r := range data.Results {
		img := strings.TrimSpace(r.ImgSrc)
		if img == "" || !strings.HasPrefix(img, "http") {
			continue
		}
		hits = append(hits, ImageHit{Title: strings.TrimSpace(r.Title), Page: strings.TrimSpace(r.URL), Img: img})
	}
	return hits, nil
}

// wikiLeadAPI és l'API de la Viquipèdia en anglès (les consultes d'imatge
// són en anglès); buida, no es fa servir. Els tests la substitueixen.
var wikiLeadAPI = "https://en.wikipedia.org/w/api.php"

// wikiLeadImage: la imatge principal del primer article que surt per a la
// consulta, en miniatura de 960 px. Si l'article no en té, res.
func wikiLeadImage(ctx context.Context, api, query string) (ImageHit, bool) {
	if api == "" || strings.TrimSpace(query) == "" {
		return ImageHit{}, false
	}
	q := url.Values{}
	q.Set("action", "query")
	q.Set("format", "json")
	q.Set("generator", "search")
	q.Set("gsrsearch", query)
	q.Set("gsrlimit", "1")
	q.Set("prop", "pageimages")
	q.Set("piprop", "thumbnail")
	q.Set("pithumbsize", "960")
	body, err := webGet(ctx, api+"?"+q.Encode(), "application/json", 500_000)
	if err != nil {
		return ImageHit{}, false
	}
	var data struct {
		Query struct {
			Pages map[string]struct {
				Title     string `json:"title"`
				Thumbnail struct {
					Source string `json:"source"`
				} `json:"thumbnail"`
			} `json:"pages"`
		} `json:"query"`
	}
	if json.Unmarshal(body, &data) != nil {
		return ImageHit{}, false
	}
	for _, p := range data.Query.Pages {
		src := p.Thumbnail.Source
		if !strings.HasPrefix(src, "https://") || strings.Contains(strings.ToLower(src), ".svg") {
			continue
		}
		page := strings.TrimSuffix(api, "/w/api.php") + "/wiki/" + url.PathEscape(strings.ReplaceAll(p.Title, " ", "_"))
		return ImageHit{Title: p.Title, Page: page, Img: src}, true
	}
	return ImageHit{}, false
}

// openverseAPI és el cercador de fotos de llicència lliure (StockSnap, Flickr,
// rawpixel, museus…); els tests la substitueixen. Sense clau admet poques
// cerques al dia per adreça: quan s'acaben contesta 429 i es passa a Commons.
var openverseAPI = "https://api.openverse.org/v1/images/"

func openverseImages(ctx context.Context, api, query string, count int) ([]ImageHit, error) {
	q := url.Values{"q": {query}, "page_size": {fmt.Sprint(count)}, "license_type": {"commercial"}, "category": {"photograph"}}
	body, err := webGet(ctx, api+"?"+q.Encode(), "application/json", 2_000_000)
	if err != nil {
		return nil, err
	}
	var data struct {
		Results []struct {
			Title   string `json:"title"`
			Creator string `json:"creator"`
			License string `json:"license"`
			URL     string `json:"url"`
			Page    string `json:"foreign_landing_url"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("resposta no JSON: %v", err)
	}
	var hits []ImageHit
	for _, r := range data.Results {
		if !strings.HasPrefix(r.URL, "https://") {
			continue
		}
		title := strings.TrimSpace(r.Title)
		// CC0 and public domain need no credit; the rest must name the author.
		if r.License != "cc0" && r.License != "pdm" {
			title += " (CC " + strings.ToUpper(r.License) + ", " + strings.TrimSpace(r.Creator) + ")"
		}
		hits = append(hits, ImageHit{Title: title, Page: r.Page, Img: r.URL})
	}
	return hits, nil
}

// commonsAPI és l'API de Wikimedia Commons; els tests la substitueixen.
var commonsAPI = "https://commons.wikimedia.org/w/api.php"

// commonsImages cerca fitxers d'imatge a Wikimedia Commons i en dona una
// miniatura de 960 px (lleugera per al mòbil) i la pàgina del fitxer, on hi ha
// l'autor i la llicència.
func commonsImages(ctx context.Context, api, query string, count int) ([]ImageHit, error) {
	return commonsImagePage(ctx, api, query, count, count*2, 0)
}

// CommonsPhotoPage returns a separate group of results for the design gallery.
// The offset counts search results, including images skipped by the decoder.
func CommonsPhotoPage(ctx context.Context, query string, page int) ([]ImageHit, error) {
	if page < 0 || page > 100 {
		return nil, errors.New("invalid photo page")
	}
	return commonsImagePage(ctx, commonsAPI, query, 8, 8, page*8)
}

func commonsImagePage(ctx context.Context, api, query string, count, limit, offset int) ([]ImageHit, error) {
	q := url.Values{}
	q.Set("action", "query")
	q.Set("format", "json")
	q.Set("generator", "search")
	q.Set("gsrnamespace", "6")
	q.Set("gsrsearch", query)
	q.Set("gsrlimit", fmt.Sprint(limit))
	if offset > 0 {
		q.Set("gsroffset", fmt.Sprint(offset))
	}
	return wikiImageInfo(ctx, api, q)
}

var errCommonsBusy = errors.New("search unavailable on Wikimedia")

func wikiImageInfo(ctx context.Context, api string, q url.Values) ([]ImageHit, error) {
	q.Set("prop", "imageinfo")
	q.Set("iiprop", "url|mime")
	q.Set("iiurlwidth", "960")
	body, err := webGet(ctx, api+"?"+q.Encode(), "application/json", 2_000_000)
	if err != nil {
		return nil, err
	}
	var data struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
		Query struct {
			Pages map[string]struct {
				Title     string `json:"title"`
				Index     int    `json:"index"`
				ImageInfo []struct {
					URL      string `json:"url"`
					ThumbURL string `json:"thumburl"`
					DescURL  string `json:"descriptionurl"`
					Mime     string `json:"mime"`
				} `json:"imageinfo"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("resposta no JSON: %v", err)
	}
	if data.Error.Code == "cirrussearch-too-busy-error" {
		return nil, errCommonsBusy
	}
	if data.Error.Code != "" {
		return nil, fmt.Errorf("error from Wikimedia: %s", data.Error.Code)
	}
	type ranked struct {
		hit   ImageHit
		index int
	}
	var found []ranked
	topic := strings.ToLower(q.Get("titles"))
	for _, p := range data.Query.Pages {
		if len(p.ImageInfo) == 0 {
			continue
		}
		info := p.ImageInfo[0]
		if !strings.HasPrefix(info.Mime, "image/") || info.Mime == "image/svg+xml" {
			continue
		}
		img := info.ThumbURL
		if img == "" {
			img = info.URL
		}
		if !strings.HasPrefix(img, "https://") {
			continue
		}
		name := p.Title[strings.IndexByte(p.Title, ':')+1:]
		title := strings.ReplaceAll(strings.TrimSuffix(name, filepath.Ext(name)), "_", " ")
		// Articles also include icons and navigation graphics unrelated to the subject.
		if !strings.Contains(strings.ToLower(title), topic) {
			continue
		}
		found = append(found, ranked{ImageHit{Title: title, Page: info.DescURL, Img: img}, p.Index})
	}
	// L'API torna les pàgines en un mapa: l'ordre de rellevància és a `index`.
	sort.Slice(found, func(i, j int) bool {
		if found[i].index == found[j].index {
			return found[i].hit.Title < found[j].hit.Title
		}
		return found[i].index < found[j].index
	})
	hits := make([]ImageHit, 0, len(found))
	for _, f := range found {
		hits = append(hits, f.hit)
	}
	return hits, nil
}

// CommonsPhotos retorna metadades i l'enllaç a la fitxa de la imatge.
func CommonsPhotos(ctx context.Context, query string) ([]ImageHit, error) {
	return commonsPhotos(ctx, commonsAPI, "https://ca.wikipedia.org/w/api.php", query)
}

func commonsPhotos(ctx context.Context, search, articles, query string) ([]ImageHit, error) {
	hits, err := commonsImages(ctx, search, query, 6)
	if !errors.Is(err, errCommonsBusy) || strings.Contains(query, "|") {
		return hits, err
	}
	// The article's file list does not use the search index. Keep the same
	// deadline, thumbnail filters and link to each original file on Commons.
	return wikiImageInfo(ctx, articles, url.Values{
		"action": {"query"}, "format": {"json"}, "titles": {query},
		"generator": {"images"}, "gimlimit": {"40"},
	})
}
