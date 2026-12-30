package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"gregal/internal/brand"
)

// Keep the original URL as the source key, including across restarts. Never
// rewrite a filtered list, an individual tag, an enterprise host or a page
// explicitly watched via the user's browser.
var respReleaseURL = regexp.MustCompile(`^web:https://(github\.com/|api\.github\.com/repos/)([a-zA-Z0-9][a-zA-Z0-9-]*/[a-zA-Z0-9_.-]+)/releases(/latest)?/?$`)

func respReleaseRepo(key string) string {
	m := respReleaseURL.FindStringSubmatch(key)
	if m == nil || m[1] != "github.com/" && m[3] == "" || strings.HasSuffix(m[2], "/.") || strings.HasSuffix(m[2], "/..") {
		return ""
	}
	return m[2]
}

type respRelease struct {
	Tag       string    `json:"tag_name"`
	Link      string    `json:"html_url"`
	Published time.Time `json:"published_at"`
}

var respNumericTag = regexp.MustCompile(`^[vV]?[0-9]+(?:\.[0-9]+){1,3}$`)

func (rel respRelease) newerThan(old *respRelease) bool {
	if rel.Tag == old.Tag || !rel.Published.After(old.Published) {
		return false
	}
	if !respNumericTag.MatchString(rel.Tag) || !respNumericTag.MatchString(old.Tag) {
		return true
	}
	return brand.CompareVersions(strings.TrimLeft(rel.Tag, "vV"), strings.TrimLeft(old.Tag, "vV")) > 0
}

func (rel respRelease) matches(repo string) bool {
	if rel.Published.IsZero() || strings.TrimSpace(rel.Tag) == "" || len(rel.Tag) > 256 || strings.ContainsAny(rel.Tag, "\r\n\t[]()<>") {
		return false
	}
	u, err := url.Parse(rel.Link)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(rel.Link, " \r\n\t()<>") {
		return false
	}
	base := "/" + repo + "/releases/tag/"
	return len(u.Path) > len(base) && strings.EqualFold(u.Path[:len(base)], base) && u.Path[len(base):] == rel.Tag
}

func respObserveRelease(repo string, prev respCursor, body []byte) (respObservation, error) {
	var item struct {
		respRelease
		Draft   *bool  `json:"draft"`
		Preview *bool  `json:"prerelease"`
		Notes   string `json:"body"`
	}
	if json.Unmarshal(body, &item) != nil || item.Draft == nil || *item.Draft ||
		item.Preview == nil || *item.Preview || !item.matches(repo) {
		return respObservation{}, errors.New("GitHub no ha retornat una versió estable verificable")
	}
	rel := item.respRelease
	// A maintainer can re-pin an older tag, or edit notes and assets.
	if prev.Release != nil && !rel.newerThan(prev.Release) {
		prev.ReleaseBehind = rel.Tag != prev.Release.Tag
		return respObservation{Cursor: prev}, nil
	}
	c := respCursor{Hash: respHash("github-release", repo, rel.Tag), Release: &rel, ChangedAt: prev.ChangedAt}
	if prev.Release == nil {
		return respObservation{Cursor: c}, nil
	}
	excerpt := fmt.Sprintf("NEW STABLE RELEASE %s %s\n%s\nPublished %s\n%s", repo, rel.Tag, rel.Link, rel.Published.UTC().Format(time.RFC3339), trimRunes(item.Notes, respMaxExcerpt))
	return respObservation{Cursor: c, Changed: true, Excerpt: trimRunes(excerpt, respMaxExcerpt)}, nil
}

// Discard unsent HTML deltas on migration, even if the API is down. If the
// budget delayed several releases, only the latest can be reported as new.
func (r *responsabilitat) dropSupersededReleases(key string, c respCursor) {
	current := respHash(key, c.Hash)
	r.Pending = slices.DeleteFunc(r.Pending, func(p respChange) bool {
		return p.Source == key && (c.Release == nil || p.Hash != current)
	})
}

// A deferred release could already be stale when the budget resets. Leave
// it pending until a successful recheck. Other sources can still proceed.
func (r *responsabilitat) readyChanges() []respChange {
	return slices.DeleteFunc(slices.Clone(r.Pending), func(p respChange) bool {
		c := r.Cursors[p.Source]
		return (c.Error != "" || c.ReleaseBehind) && respReleaseRepo(p.Source) != ""
	})
}

var respMentionedVersion = regexp.MustCompile(`(?i)\bv?\d+(?:\.\d+){1,3}(?:[-+][\w.-]+)?\b`)
var respInstalledClaim = regexp.MustCompile(`(?i)\b(instal[·.]?l?(at|ada|ed|ado)|actualitz(at|ada)|running locally|local version|versió local)\b`)
var respReleaseClaim = regexp.MustCompile(`(?i)(?:nova|darrera|última|nueva|new|latest|stable)\s+(?:versión?|version|release|actualitzaci[oó])|/releases/tag/`)

// A nil release means that this source has no new publication.
func (rel *respRelease) supportsLine(repo string, mention *regexp.Regexp, line string) bool {
	if !mention.MatchString(line) && !strings.Contains(strings.ToLower(line), strings.ToLower(repo)+"/releases") {
		return true
	}
	versions := respMentionedVersion.FindAllString(line, -1)
	if respInstalledClaim.MatchString(line) {
		return false
	}
	if len(versions) == 0 && !respReleaseClaim.MatchString(line) {
		return true
	}
	if rel == nil || !strings.Contains(line, rel.Link) {
		return false
	}
	for _, v := range versions {
		if respNumericTag.MatchString(rel.Tag) && strings.TrimLeft(v, "vV") != strings.TrimLeft(rel.Tag, "vV") {
			return false
		}
	}
	return true
}

// Keep a stand-alone heading together with its claims, e.g.
// "**Forge**\nAra hi ha la v0.60". Never let the number lose its subject.
func respReleaseLines(out, short, name string) []string {
	lines := strings.Split(out, "\n")
	for i := 0; i+1 < len(lines); i++ {
		h := strings.Trim(lines[i], " \t\r#*_-:•")
		if !strings.EqualFold(h, short) && !strings.EqualFold(h, name) {
			continue
		}
		j := i + 1
		for j+1 < len(lines) && strings.TrimSpace(lines[j]) == "" {
			j++
		}
		lines[j] = strings.Join(lines[i:j+1], "\n")
		lines = slices.Delete(lines, i, j)
	}
	return lines
}

// Source checks are authoritative even when another feed wakes up the wind.
// Reject a stale release claim in a mixed digest without silencing other news.
func (r *responsabilitat) groundReleaseOutput(out, proposal string, pending []respChange) (string, string) {
	if windIsSilence(out) {
		return out, proposal
	}
	for _, src := range r.Sources {
		key := src.key()
		repo := respReleaseRepo(key)
		if repo == "" {
			continue
		}
		_, name, _ := strings.Cut(repo, "/")
		short, _, _ := strings.Cut(name, "-")
		if len(short) < 4 {
			short = name
		}
		mention := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(short) + `\b`)
		c := r.Cursors[key]
		fresh := c.Release != nil && respPendingHas(pending, respHash(key, c.Hash))
		var release *respRelease
		if fresh {
			release = c.Release
		}
		guard := func(line string) bool { return release.supportsLine(repo, mention, line) }
		if !guard(proposal) {
			proposal = ""
		}
		lines := respReleaseLines(out, short, name)
		rejected := false
		lines = slices.DeleteFunc(lines, func(l string) bool {
			if guard(l) {
				return false
			}
			rejected = true
			return true
		})
		out = strings.TrimSpace(strings.Join(lines, "\n"))
		if rejected && fresh && !strings.Contains(out, c.Release.Link) {
			out = strings.TrimSpace(out + "\n- [" + repo + " " + c.Release.Tag + "](" + c.Release.Link + ")")
		}
	}
	return out, proposal
}
