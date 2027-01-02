package web

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gregal/internal/llm"
)

// Match an explicit change to a site. Never turn a question, a request to
// inspect, or publication of an existing site into an instruction to edit.
var (
	siteObject      = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:web|website|site|p[aàá]gina|landing|joc|juego|game|html|css|javascript|index\.html)(?:$|[^\pL])`)
	siteChange      = regexp.MustCompile(`(?i)(?:^|[\s,.:;])(?:corregeix|corregiu|arregla|arregleu|edita|editeu|modifica|modifiqueu|canvia|canvieu|substitueix|afegeix|afegiu|actualitza|millora|repara|corrige|sustituye|cambia|añade|fix|edit|modify|change|replace|update|repair|add)(?:$|[\s-])`)
	siteConditional = regexp.MustCompile(`(?i)(?:^|[\s,])(?:si (?:cal|fa falta|hi ha|trobes|es necesario|encuentras)|if |nom[eé]s revisa|no (?:ho )?(?:corregeix|canvi|arregl|actualit|repar|edit|modifi)|sense (?:fer |canvi|tocar|editar|modificar)|without (?:making|changing|editing)|read[ -]only|do not (?:edit|change|fix|modify)|don't (?:edit|change|fix|modify))`)
	sitePublish     = regexp.MustCompile(`(?i)(?:^|[\s,.:;])(?:re)?(?:publica|publiqueu|publish|deploy)(?:$|[\s.,!-])`)
	siteNoPublish   = regexp.MustCompile(`(?i)(?:^|[\s,])(?:no|sense|sin|without|don't|do not|never)\s+(?:(?:ho|la|el|tornis a)\s+)?(?:re)?(?:publi|deploy)`)
)

var siteLocalOnly = regexp.MustCompile(`(?i)(?:nom[eé]s (?:en |a la xarxa |a )?local|nom[eé]s (?:a la )?(?:xarxa local|lan)|en local|local(?:ly)? only|only (?:on (?:the )?lan|local(?:ly)?)|solo (?:en )?local|lan only)`)

func windWantsSiteEdit(goal string) bool {
	m := strings.TrimSpace(goal)
	return siteObject.MatchString(m) && siteChange.MatchString(actionProse(m)) && !strings.ContainsAny(m, "?¿") &&
		!crewQuestion.MatchString(m) && !crewEmbeddedNegation.MatchString(m) && !crewCodeNegation.MatchString(m) &&
		!crewExplanation.MatchString(m) && !siteConditional.MatchString(m) &&
		(!crewReview.MatchString(m) || reviewChange.MatchString(actionProse(m)))
}

// What the person said about publishing a site while they asked to change it.
type windSiteEdit struct {
	noPublish bool
	localOnly bool
}

func siteEditForTask(enc *windEncarrec) *windSiteEdit {
	if enc == nil {
		return nil
	}
	enc.mu.Lock()
	goal := enc.r.Goal
	enc.mu.Unlock()
	if !windWantsSiteEdit(goal) {
		return nil
	}
	e := &windSiteEdit{}
	e.applyRequest(goal)
	return e
}

func (e *windSiteEdit) applyRequest(text string) {
	switch {
	case siteNoPublish.MatchString(text):
		e.noPublish = true
	case sitePublish.MatchString(text) && sitePublish.MatchString(actionProse(text)):
		e.noPublish = false
	}
	if siteLocalOnly.MatchString(text) {
		e.localOnly = true
	}
}

func (e *windSiteEdit) observe(hist []llm.Message) {
	if e == nil {
		return
	}
	for _, m := range hist {
		if m.Role == "user" && m.Kind == "steer" {
			e.applyRequest(m.Content)
		}
	}
}

func (e *windSiteEdit) beforePublish(args string) string {
	if e == nil {
		return ""
	}
	if e.noPublish {
		return "The user said not to publish. Keep the changes in the source folder."
	}
	if e.localOnly {
		var target struct{ Visibility string }
		if json.Unmarshal([]byte(args), &target) != nil || !strings.EqualFold(strings.TrimSpace(target.Visibility), webLAN) {
			return "The user asked for local access only. Use visibility lan. Never create a public link."
		}
	}
	return ""
}

// For a named site, compare the actual publishable bytes to the active
// version. A successful write can still have reproduced the original.
func sameActiveSite(w *webSite, files []siteFile) bool {
	if w == nil || w.Current == 0 {
		return false
	}
	v := w.version(w.Current)
	if v == nil || v.Files != len(files) {
		return false
	}
	root, err := os.OpenRoot(webVersionDir(w.Name, w.Current))
	if err != nil {
		return false
	}
	defer func() { _ = root.Close() }()
	for _, file := range files {
		old, err := root.ReadFile(filepath.FromSlash(file.rel))
		if err != nil || !bytes.Equal(old, file.data) {
			return false
		}
	}
	return true
}
