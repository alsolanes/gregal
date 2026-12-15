package web

import (
	"encoding/json"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gregal/internal/llm"
)

// La web que un vent acaba de fer, dins del xat.
//
// Abans el vent deia «ja el tens a la vista» i al xat només hi havia la ruta
// del fitxer: per veure-la calia anar a una altra pantalla. Ara, si el torn ha
// creat o canviat una web (un .html a les carpetes que ja es previsualitzen,
// preview.go), la resposta porta una targeta ```gregal-web amb el nom i
// l'adreça /p/<clau>/…: l'escriptori la pinta funcionant en un iframe aïllat i
// l'Android en un WebView, com els artefactes de Claude o el canvas de Grok.
//
// També les apps que el torn ha engegat amb l'eina app (/apps/<id>/) i les
// webs amb nom que ha publicat (/w/<nom>/): un joc amb servidor propi o una
// web publicada es veuen funcionant al xat, no només com un enllaç.

const webCardMax = 2

type webCard struct {
	Title  string `json:"title"`
	Path   string `json:"path"`
	URL    string `json:"url"`
	Access string `json:"access,omitempty"`
	dir    string
}

// Only the server mints these blocks. Never resend a capability to a model
// or trust a guessed/copied block in its reply, including a partial fence.
var modelWebFence = regexp.MustCompile("(?is)```[ \\t]*gregal-web\\b.*?(?:```|$)")
var privatePreviewURL = regexp.MustCompile("(?i)(?:https?://[^/\\s<>\"']+)?/p/[a-f0-9]{8,}/[^\\s)<>\"'`]*")

func withoutWebCapabilities(text string) string {
	if !strings.Contains(text, "/p/") && !strings.Contains(text, "```") {
		return text
	}
	return strings.TrimSpace(privatePreviewURL.ReplaceAllString(modelWebFence.ReplaceAllString(text, ""), "[preview]"))
}

func (s *Server) windWebReply(since time.Time, reply string, hist []llm.Message) string {
	reply = withoutWebCapabilities(reply)
	return strings.TrimSpace(reply + s.windWebCards(since, reply, hist))
}

// windWebCards torna les targetes de les webs tocades des de [since] que la
// resposta encara no esmenta i que aquest torn ha escrit (hist): amb dos
// torns alhora, la web de l'altre vent també és nova i no és d'aquesta resposta.
func (s *Server) windWebCards(since time.Time, reply string, hist []llm.Message) string {
	if strings.Contains(reply, "```gregal-web") {
		return ""
	}
	cards := turnLiveWebs(hist)
	written := turnWrittenFiles(hist)
	if len(written) == 0 {
		return webCardsMarkdown(cards)
	}
	since = since.Add(-time.Second)
	seenDir := map[string]bool{}
	for _, root := range s.previewRoots() {
		if len(cards) >= webCardMax {
			break
		}
		for _, w := range previewWebs(root.Dir) {
			mt, err := time.Parse(time.RFC3339, w.Mtime)
			if err != nil || mt.Before(since) || !wroteInDir(written, filepath.ToSlash(filepath.Join(root.Dir, path.Dir(w.Path)))) {
				continue
			}
			rel := root.Slug + "/" + w.Path
			dir := path.Dir(rel)
			// Una web per carpeta: index.html primer (previewWebs ja l'ordena així).
			alreadyLive := false
			for _, live := range cards {
				if live.dir != "" && wroteInDir([]string{filepath.Join(live.dir, "index.html")}, filepath.ToSlash(filepath.Join(root.Dir, path.Dir(w.Path)))) {
					alreadyLive = true
					break
				}
			}
			if seenDir[dir] || alreadyLive {
				continue
			}
			seenDir[dir] = true
			u := s.sitePreviewURL(root, w.Path)
			if u == "" || strings.Contains(reply, u) {
				continue
			}
			title := path.Base(dir)
			if title == root.Slug || title == "." {
				title = strings.TrimSuffix(path.Base(rel), path.Ext(rel))
			}
			cards = append(cards, webCard{Title: webCardTitle(title), Path: rel, URL: u, Access: "preview"})
			if len(cards) >= webCardMax {
				break
			}
		}
	}
	return webCardsMarkdown(cards)
}

func webCardsMarkdown(cards []webCard) string {
	var b strings.Builder
	for _, c := range cards {
		raw, _ := json.Marshal(c)
		b.WriteString("\n\n```gregal-web\n")
		b.Write(raw)
		b.WriteString("\n```")
	}
	return b.String()
}

var (
	reAppLink  = regexp.MustCompile(`/apps/([0-9a-f]{40})/`)
	reAppTitle = regexp.MustCompile(`^App "([^"]+)" (?:is running|restarted: running)`)
)

// turnLiveWebs són les apps que el torn ha engegat (o reengegat) i les webs
// amb nom que ha publicat de debò (ni la prèvia privada ni una publicació que
// no ha passat la comprovació), en l'ordre del torn i sense repetir-ne cap.
// La resposta de l'eina diu si ha anat bé; per això es busca pel ToolCallID.
func turnLiveWebs(hist []llm.Message) []webCard {
	var cards []webCard
	seen := map[string]bool{}
	add := func(c webCard) {
		if !seen[c.URL] && len(cards) < webCardMax {
			seen[c.URL] = true
			cards = append(cards, c)
		}
	}
	for i, m := range hist {
		if m.Role != "assistant" || len(m.ToolCalls) == 0 {
			continue
		}
		results := turnBatchResults(hist[i+1:])
		for _, c := range m.ToolCalls {
			out := results[c.ID]
			if out == "" || strings.HasPrefix(out, "ERROR:") || strings.HasPrefix(out, "TOOL BLOCKED") {
				continue
			}
			switch c.Function.Name {
			case "app":
				t := reAppTitle.FindStringSubmatch(out)
				id := reAppLink.FindStringSubmatch(out)
				if t == nil || id == nil {
					continue
				}
				u := appPrefix + id[1] + "/"
				add(webCard{Title: webCardTitle(t[1]), Path: u, URL: u})
			case "publish":
				var a struct {
					Name, Title, Dir, Visibility string
					Preview                      bool
				}
				_ = json.Unmarshal([]byte(c.Function.Arguments), &a)
				name := strings.ToLower(strings.TrimSpace(a.Name))
				_, receipt, found := strings.Cut(out, "\nLink: ")
				if !found || a.Preview {
					continue
				}
				link, _, _ := strings.Cut(receipt, "\n")
				u, err := url.Parse(strings.TrimSpace(link))
				if err != nil || (u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
					continue
				}
				// Without an explicit name the server derives it from the
				// folder. Use the actual receipt instead of guessing its slug.
				if actual, ok := strings.CutPrefix(u.Path, "/share/"); ok {
					if name != "" && name != strings.TrimSuffix(actual, "/") {
						continue
					}
					name = strings.TrimSuffix(actual, "/")
				}
				if validWebName(name) != nil {
					continue
				}
				title := strings.TrimSpace(a.Title)
				if title == "" {
					title = webCardTitle(name)
				}
				access := strings.ToLower(a.Visibility)
				if strings.Contains(out, "published PRIVATE") || strings.Contains(out, " · private") {
					access = webPrivate
				}
				if access == webPrivate {
					continue
				}
				if access == "" {
					access = webPublic
				}
				target := "/w/" + name + "/"
				if u.Path == webSharePath(name) {
					target = u.Path
				}
				add(webCard{Title: title, Path: target, URL: target, dir: a.Dir, Access: access})
			}
		}
	}
	return cards
}

func turnBatchResults(after []llm.Message) map[string]string {
	results := map[string]string{}
	for _, m := range after {
		if m.Role != "tool" {
			break
		}
		if m.ToolCallID != "" {
			results[m.ToolCallID] = strings.TrimSpace(m.Content)
		}
	}
	return results
}

// htmlInCommand treu les rutes .html d'una ordre de shell (cat > x.html, cp …).
var htmlInCommand = regexp.MustCompile(`[^\s"'<>|;&]+\.html?\b`)

// turnWrittenFiles són les rutes que han escrit les eines d'un torn: write,
// edit i patch pel camp path, i les .html que esmenta una ordre de shell.
func turnWrittenFiles(hist []llm.Message) []string {
	var out []string
	for i, m := range hist {
		if m.Role != "assistant" || len(m.ToolCalls) == 0 {
			continue
		}
		results := turnBatchResults(hist[i+1:])
		for _, c := range m.ToolCalls {
			if out := results[c.ID]; c.ID != "" && (out == "" || strings.HasPrefix(out, "ERROR:") || strings.HasPrefix(out, "TOOL BLOCKED") || strings.HasPrefix(out, "NOT EXECUTED")) {
				continue
			}
			switch c.Function.Name {
			case "write", "edit", "patch":
				var a struct{ Path string }
				if json.Unmarshal([]byte(c.Function.Arguments), &a) == nil && a.Path != "" {
					out = append(out, a.Path)
				}
			case "bash", "bash_background":
				var a struct{ Command string }
				if json.Unmarshal([]byte(c.Function.Arguments), &a) == nil {
					out = append(out, htmlInCommand.FindAllString(a.Command, -1)...)
				}
			}
		}
	}
	return out
}

// wroteInDir diu si alguna ruta escrita és dins de la carpeta dir (absoluta,
// amb /). Una ruta relativa compta si la carpeta acaba igual («rius/index.html»
// és de …/projectes/rius); una de sola («index.html»), si el nom de la carpeta
// no hi diu res, no compta: no se sap de quina és.
func wroteInDir(written []string, dir string) bool {
	dir = strings.ToLower(strings.TrimSuffix(dir, "/"))
	for _, p := range written {
		d := strings.ToLower(path.Dir(path.Clean(filepath.ToSlash(p))))
		if d == dir || (d != "." && !filepath.IsAbs(p) && !strings.HasPrefix(d, "/") && strings.HasSuffix(dir, "/"+strings.TrimPrefix(d, "./"))) {
			return true
		}
	}
	return false
}

// webCardTitle: «calculadora-propines» → «Calculadora propines».
func webCardTitle(slug string) string {
	t := strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(slug))
	if t == "" {
		return slug
	}
	first, n := utf8.DecodeRuneInString(t)
	return string(unicode.ToUpper(first)) + t[n:]
}
