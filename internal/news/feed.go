// Package news builds small, attributable reading lists from public RSS.
// No search result or URL supplied by a user is ever fetched by the server.
package news

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"io"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
	"golang.org/x/text/unicode/norm"
)

const maxFeed = 3 << 20
const maxAge = 10 * 24 * time.Hour
const maxStories = 32

type Article struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Source      string    `json:"source"`
	URL         string    `json:"url"`
	Image       string    `json:"image,omitempty"`
	Description string    `json:"description,omitempty"`
	Via         string    `json:"via"`
	Published   time.Time `json:"published"`
	Read        bool      `json:"read,omitempty"`
}

type feed struct {
	kind string
	url  string
}

func feeds(topic Section) []feed {
	if topic.Edition == "local" {
		// Only fixed publisher feeds leave this machine. The topic is
		// matched in memory, even for the first subscription.
		return []feed{{"ARA", "https://www.ara.cat/rss/"}, {"VilaWeb", "https://www.vilaweb.cat/feed/"}}
	}
	lang, country, ed := topic.Edition, "ES", "ES:"+topic.Edition
	if topic.Edition == "en" {
		lang, country, ed = "en-GB", "GB", "GB:en"
	}
	googleLang := lang
	if topic.Edition == "ca" {
		googleLang = "ca-ES"
	}
	google := url.Values{"q": {topic.Term}, "hl": {googleLang}, "gl": {country}, "ceid": {ed}}
	bing := url.Values{"q": {topic.Term}, "format": {"rss"}, "setlang": {lang}, "cc": {country}}
	return []feed{{"Google News", "https://news.google.com/rss/search?" + google.Encode()}, {"Bing News", "https://www.bing.com/news/search?" + bing.Encode()}}
}

type rssItem struct {
	Titles []struct {
		XMLName xml.Name
		Value   string `xml:",chardata"`
	} `xml:"title"`
	Link        string `xml:"link"`
	Date        string `xml:"pubDate"`
	Description string `xml:"description"`
	Source      string `xml:"source"`
	BingSource  string `xml:"Source"`
	Image       string `xml:"Image"`
	Media       []struct {
		URL  string `xml:"url,attr"`
		Type string `xml:"type,attr"`
	} `xml:"content"`
}

// Some feeds use the local name "title" both for the story headline and
// for the caption of its photograph. Never replace one with the other.
func (it *rssItem) title() string {
	for _, v := range it.Titles {
		if v.XMLName.Space == "" {
			return v.Value
		}
	}
	return ""
}

func words(s string) []string {
	clean := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, norm.NFD.String(s))
	return strings.Fields(clean)
}

func digest(s string) string {
	v := sha256.Sum256([]byte(s))
	return hex.EncodeToString(v[:12])
}

func short(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

func plain(raw string, n int) string {
	if len(raw) > 32000 {
		raw = raw[:32000]
	}
	z := html.NewTokenizer(strings.NewReader(raw))
	var text strings.Builder
	var skip string
	for text.Len() < n*5 {
		tok := z.Next()
		if tok == html.ErrorToken {
			break
		}
		if tok == html.TextToken && skip == "" {
			text.Write(z.Text())
			text.WriteByte(' ')
		} else if tok == html.StartTagToken {
			k, _ := z.TagName()
			switch string(k) {
			case "style", "script", "noscript":
				skip = string(k)
			}
		} else if tok == html.EndTagToken && skip != "" {
			k, _ := z.TagName()
			if string(k) == skip {
				skip = ""
			}
		}
	}
	return short(text.String(), n)
}

var domain = regexp.MustCompile(`(?i)^(?:[a-z0-9][a-z0-9-]*\.)+[a-z][a-z0-9-]*$`)

func storyLink(raw string) string {
	if len(raw) > 4096 || strings.ContainsAny(raw, "\\\r\n\t") {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.User != nil || u.Opaque != "" || u.Port() != "" || u.Scheme != "https" && u.Scheme != "http" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if !domain.MatchString(host) || net.ParseIP(host) != nil || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".lan") {
		return ""
	}
	u.Host = host
	u.Fragment = ""
	return u.String()
}

func photo(s string) string {
	u, err := url.Parse(storyLink(s))
	if err != nil {
		return ""
	}
	switch u.Host {
	case "www.bing.com":
		if u.Path != "/th" || !strings.HasPrefix(u.Query().Get("id"), "ONUT.") {
			return ""
		}
		u.RawQuery = url.Values{"id": {u.Query().Get("id")}, "pid": {"News"}}.Encode()
	case "static1.ara.cat", "static2.ara.cat", "static3.ara.cat", "static.ara.cat":
		if !strings.HasPrefix(u.Path, "/clip/") {
			return ""
		}
	default:
		return ""
	}
	u.Scheme = "https"
	return u.String()
}

func relevant(topic, text string) bool {
	tokens := words(topic)
	if len(tokens) == 0 {
		return false
	}
	corpus := " " + strings.Join(words(text), " ") + " "
	if strings.Contains(corpus, " "+strings.Join(tokens, " ")+" ") {
		return true
	}
	important, found := 0, 0
	for _, x := range tokens {
		if len(x) < 3 || strings.Contains(" els les del dels les las los una per des the and for amb que sobre ", " "+x+" ") {
			continue
		}
		important++
		if strings.Contains(corpus, " "+x+" ") {
			found++
		}
	}
	return important > 0 && found == important
}

func article(it rssItem, kind, term string, now time.Time) (Article, bool) {
	var a Article
	date, err := mail.ParseDate(strings.TrimSpace(it.Date))
	if err != nil || date.After(now.Add(5*time.Minute)) || now.Sub(date) > maxAge {
		return a, false
	}
	a.Published = date.UTC()
	a.Title = plain(it.title(), 280)
	a.Via = kind
	a.URL = storyLink(it.Link)
	if a.URL == "" || len(a.Title) < 5 {
		return a, false
	}
	switch kind {
	case "Bing News":
		a.Source = plain(it.BingSource, 86)
		u, _ := url.Parse(a.URL)
		if u.Host == "www.bing.com" && u.Path == "/news/apiclick.aspx" {
			a.URL = storyLink(u.Query().Get("url"))
		}
		a.Image = photo(it.Image)
	case "Google News":
		a.Source = plain(it.Source, 86)
		a.Title = strings.TrimSpace(strings.TrimSuffix(a.Title, " - "+a.Source))
	case "ARA", "VilaWeb":
		a.Source = kind
		for _, pic := range it.Media {
			if strings.HasPrefix(pic.Type, "image/") {
				a.Image = photo(pic.URL)
				if a.Image != "" {
					break
				}
			}
		}
	default:
		return a, false
	}
	if a.URL == "" || a.Source == "" || a.Title == "" {
		return a, false
	}
	// Aggregator descriptions can be a whole list of unrelated links.
	// Keep at most a short, plain-text lead from a publisher feed instead.
	if kind != "Google News" {
		lead := plain(it.Description, 260)
		if lead != "" && !strings.Contains(strings.ToLower(a.Title), strings.ToLower(lead)) {
			a.Description = lead
		}
	}
	// A publisher's town is not necessarily the subject of its articles.
	if !relevant(term, a.Title+" "+a.Description) && !strings.EqualFold(strings.TrimSpace(term), a.Source) {
		return a, false
	}
	a.ID = digest(strings.Join(words(a.Title), " "))
	return a, true
}

func parseFeed(body []byte, kind, term string, now time.Time) ([]Article, error) {
	var rss struct {
		XMLName xml.Name `xml:"rss"`
		Channel *struct {
			Items []rssItem `xml:"item"`
		} `xml:"channel"`
	}
	dec := xml.NewDecoder(bytes.NewReader(body))
	dec.CharsetReader = charset.NewReaderLabel
	if err := dec.Decode(&rss); err != nil || rss.Channel == nil {
		return nil, errors.New("invalid RSS")
	}
	result := []Article{}
	for _, it := range rss.Channel.Items {
		if a, ok := article(it, kind, term, now); ok {
			result = append(result, a)
		}
	}
	return result, nil
}

type Fetcher func(ctx context.Context, s Section, now time.Time) (items []Article, unavailable []string)

func Source(client *http.Client) Fetcher {
	return func(ctx context.Context, s Section, now time.Time) ([]Article, []string) {
		sources := feeds(s)
		type result struct {
			items []Article
			kind  string
			ok    bool
		}
		updates := make(chan result, len(sources))
		for _, f := range sources {
			go func() {
				res := result{kind: f.kind}
				defer func() { updates <- res }()
				req, err := http.NewRequestWithContext(ctx, "GET", f.url, nil)
				if err != nil {
					return
				}
				req.Header.Set("Accept", "application/rss+xml, application/xml, text/xml;q=0.9")
				req.Header.Set("User-Agent", "GregalRSS/1.0")
				r, err := client.Do(req)
				if err != nil {
					return
				}
				defer func() { _ = r.Body.Close() }()
				if r.StatusCode != http.StatusOK {
					return
				}
				body, err := io.ReadAll(io.LimitReader(r.Body, maxFeed+1))
				if err != nil || len(body) > maxFeed {
					return
				}
				res.items, err = parseFeed(body, f.kind, s.Term, now)
				res.ok = err == nil
			}()
		}
		var articles []Article
		var failed []string
		for range sources {
			r := <-updates
			if !r.ok {
				failed = append(failed, r.kind)
			}
			articles = append(articles, r.items...)
		}
		sort.Strings(failed)
		return articles, failed
	}
}

// Merge repeated headlines across syndication channels. Keep a direct link
// and excerpt in preference to the aggregator when the story is identical.
func merge(items, old []Article, now time.Time) []Article {
	byID := make(map[string]Article)
	seen := make(map[string]bool)
	for _, a := range old {
		if a.Read {
			seen[a.ID] = true
		}
	}
	for _, a := range append(items, old...) {
		if now.Sub(a.Published) > maxAge {
			continue
		}
		if prev, ok := byID[a.ID]; ok {
			if prev.Via != "Google News" && a.Via == "Google News" || prev.Via == a.Via && !a.Published.After(prev.Published) {
				continue
			}
		}
		a.Read = seen[a.ID]
		byID[a.ID] = a
	}
	out := make([]Article, 0, len(byID))
	for _, a := range byID {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Published.Equal(out[j].Published) {
			return out[i].ID < out[j].ID
		}
		return out[i].Published.After(out[j].Published)
	})
	links := map[string]bool{}
	keep := out[:0]
	for _, a := range out {
		if !links[a.URL] {
			links[a.URL] = true
			keep = append(keep, a)
		}
		if len(keep) == maxStories {
			break
		}
	}
	return keep
}
