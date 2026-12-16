package web

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// Match an explicit change to a site. Never turn a question, a request to
// inspect, or publication of an existing site into an instruction to edit.
var (
	siteActionClaim = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:fet|llest|acabat|arreglat|corregit|canviat|substitu[iï]t|modificat|actualitzat|afegit|implementat|editat|desat|ara (?:ja |es |hi |s['’])|ja (?:és|es|està|esta|funciona)|comprovat|verificat|provat|(?:re)?publicat|hecho|listo|corregido|cambiado|modificado|actualizado|comprobado|(?:re)?publicado|done|fixed|edited|updated|implemented|changed|corrected|working|verified|tested|deployed|(?:re)?published|now (?:works|shows|says)|https?://|/share/)(?:$|[^\pL])`)
	siteObject      = regexp.MustCompile(`(?i)(?:^|[^\pL])(?:web|website|site|p[aàá]gina|landing|joc|juego|game|html|css|javascript|index\.html)(?:$|[^\pL])`)
	siteChange      = regexp.MustCompile(`(?i)(?:^|[\s,.:;])(?:corregeix|corregiu|arregla|arregleu|edita|editeu|modifica|modifiqueu|canvia|canvieu|substitueix|afegeix|afegiu|actualitza|millora|repara|corrige|sustituye|cambia|añade|fix|edit|modify|change|replace|update|repair|add)(?:$|[\s-])`)
	siteConditional = regexp.MustCompile(`(?i)(?:^|[\s,])(?:si (?:cal|fa falta|hi ha|trobes|es necesario|encuentras)|if |nom[eé]s revisa|no (?:ho )?(?:corregeix|canvi|arregl|actualit|repar|edit|modifi)|sense (?:fer |canvi|tocar|editar|modificar)|without (?:making|changing|editing)|read[ -]only|do not (?:edit|change|fix|modify)|don't (?:edit|change|fix|modify))`)
	sitePublish     = regexp.MustCompile(`(?i)(?:^|[\s,.:;])(?:re)?(?:publica|publiqueu|publish|deploy)(?:$|[\s.,!-])`)
	siteNoPublish   = regexp.MustCompile(`(?i)(?:^|[\s,])(?:no|sense|sin|without|don't|do not|never)\s+(?:(?:ho|la|el|tornis a)\s+)?(?:re)?(?:publi|deploy)`)
)

var siteFolder = regexp.MustCompile(`(?i)(?:^|[\s(])(?:carpeta|folder)\s+["‘“]?([a-z0-9][a-z0-9_-]{0,80})(?:$|[\s,.;)"’”])`)
var siteLocalOnly = regexp.MustCompile(`(?i)(?:nom[eé]s (?:en |a la xarxa |a )?local|nom[eé]s (?:a la )?(?:xarxa local|lan)|en local|local(?:ly)? only|only (?:on (?:the )?lan|local(?:ly)?)|solo (?:en )?local|lan only)`)

func siteEditBrief(goal string) string {
	folder := "<folder>"
	if matches := siteFolder.FindAllStringSubmatch(goal, 2); len(matches) == 1 {
		folder = matches[0][1]
	}
	return "\n\n[TASK MODE] Work on the requested site in the projects folder. Keep going until checked. The source folder is authoritative. Never search the server, its data directory or old published versions. A published copy stays unchanged until you republish." +
		"\n1. Read the source once, edit in place using edit {path,old_string,new_string} or patch, and confirm the tool succeeded. Do not copy or download the site." +
		"\n2. In a separate step, open project:" + folder + "/index.html with browser to see the current files. Test the requested cases after the LAST edit. Fix failures and retest." +
		"\n3. Only publish if requested, once, with the requested visibility. Otherwise leave the change in the project for preview. Answer briefly in the user's language. If blocked, say what remains."
}

func windWantsSiteEdit(goal string) bool {
	m := strings.TrimSpace(goal)
	return siteObject.MatchString(m) && siteChange.MatchString(m) && !strings.ContainsAny(m, "?¿") &&
		!crewQuestion.MatchString(m) && !crewEmbeddedNegation.MatchString(m) && !crewCodeNegation.MatchString(m) &&
		!crewExplanation.MatchString(m) && !siteConditional.MatchString(m) &&
		(!crewReview.MatchString(m) || reviewChange.MatchString(m))
}

const (
	siteNeedsEdit    = "No successful change to this site's files is recorded. Read the actual source and use edit {path,old_string,new_string} for the requested change. A search, a proposed patch or a failed call is not a change."
	siteNeedsTest    = "Check the modified site before publishing or claiming success. Use browser open project:<folder>/index.html and test the requested cases, or run the relevant tests. Do not repeat the edit."
	siteNeedsPublish = "No successful publication of the checked change is recorded. If still requested and authorized, publish once with the requested visibility. Never bypass a denial."
)

// This is evidence from completed batches, never words from the model. A
// live leg and a resumed leg can reconstruct it from the same checkpoint.
type windSiteEdit struct {
	workspace string
	publish   bool
	noPublish bool
	localOnly bool
	outcomes  []agent.ToolOutcome
	batchEdit bool
	retried   bool
}

func siteEditForTask(enc *windEncarrec, workspace string) *windSiteEdit {
	if enc == nil {
		return nil
	}
	enc.mu.Lock()
	goal := enc.r.Goal
	enc.mu.Unlock()
	if !windWantsSiteEdit(goal) {
		return nil
	}
	e := &windSiteEdit{workspace: workspace}
	e.applyRequest(goal)
	return e
}

func (e *windSiteEdit) applyRequest(text string) {
	switch {
	case siteNoPublish.MatchString(text):
		e.publish, e.noPublish = false, true
	case sitePublish.MatchString(text):
		e.publish, e.noPublish = true, false
	}
	if siteLocalOnly.MatchString(text) {
		e.localOnly = true
	}
}

func (e *windSiteEdit) observe(hist []llm.Message) {
	if e == nil {
		return
	}
	e.outcomes = agent.ToolOutcomes(hist)
	for _, m := range hist {
		if m.Role == "user" && m.Kind == "steer" {
			e.applyRequest(m.Content)
		}
	}
	e.batchEdit = false
}

func (e *windSiteEdit) issuing(calls []llm.ToolCall) {
	if e == nil {
		return
	}
	for _, call := range calls {
		if encarrecEdits[call.Function.Name] {
			e.batchEdit = true
		}
	}
}

func (e *windSiteEdit) directory(args string) string {
	var target struct{ Dir string }
	_ = json.Unmarshal([]byte(agent.ResolveArgs(e.workspace, args)), &target)
	if target.Dir == "" {
		return e.workspace
	}
	return target.Dir
}

func siteContains(dir, file string) bool {
	rel, err := filepath.Rel(dir, file)
	return err == nil && filepath.IsLocal(rel) && siteAsset(filepath.ToSlash(rel))
}

// A successful browser operation on a different project cannot check this
// change. An open can be part of a batch of interactions.
func checkedSite(args, file string) bool {
	type action struct{ Action, URL string }
	var a struct {
		action
		Steps []action
	}
	if json.Unmarshal([]byte(args), &a) != nil {
		return false
	}
	for _, step := range append([]action{a.action}, a.Steps...) {
		if u, ok := strings.CutPrefix(step.URL, "project:"); ok && (step.Action == "open" || step.Action == "tab_new") {
			name, _, _ := strings.Cut(strings.TrimPrefix(u, "//"), "#")
			if siteAsset(name) && siteContains(filepath.Dir(filepath.Join(projectesDir(), name)), file) {
				return true
			}
		}
	}
	return false
}

// A check in a concurrent batch could have seen the previous version.
// Unrelated grep commands and successful link checks are never file edits.
func (e *windSiteEdit) missing(dir string) string {
	if e == nil {
		return ""
	}
	var file string
	edit, check, published := -1, -1, -1
	for _, o := range e.outcomes {
		f := o.Call.Function
		switch {
		case encarrecEdits[f.Name] && o.HasResult():
			p := agent.ToolPath(f.Name, agent.ResolveArgs(e.workspace, f.Arguments))
			if siteAsset(filepath.Base(p)) && (dir == "" || siteContains(dir, p)) {
				file, edit = p, o.Batch
			}
		case f.Name == "browser" || o.IsCheck():
			if o.Failed() {
				check = -1
			} else if o.HasResult() && edit >= 0 && (o.IsCheck() || checkedSite(f.Arguments, file)) {
				check = o.Batch
			}
		case f.Name == "publish" && o.HasResult() && file != "" && siteContains(e.directory(f.Arguments), file):
			var a struct{ Preview bool }
			if json.Unmarshal([]byte(f.Arguments), &a) == nil && !a.Preview {
				published = o.Batch
			}
		}
	}
	switch {
	case edit < 0:
		return siteNeedsEdit
	case check <= edit:
		return siteNeedsTest
	case dir == "" && e.publish && published <= edit:
		return siteNeedsPublish
	}
	return ""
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
	if e.batchEdit {
		return siteNeedsTest
	}
	return e.missing(e.directory(args))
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

func unconfirmedSiteClaim(text string) bool {
	text = strings.TrimSpace(text)
	return !strings.HasPrefix(text, "BLOCKED:") && !strings.HasSuffix(text, "?") && siteActionClaim.MatchString(text)
}

func (s *Server) siteEditPending(gap string) string {
	switch gap {
	case siteNeedsEdit:
		return s.tr("No he pogut confirmar cap canvi als fitxers del projecte.", "I could not confirm any changes to the project files.")
	case siteNeedsTest:
		return s.tr("He modificat els fitxers, però encara falta comprovar el canvi.", "I changed the files, but the result still needs checking.")
	default:
		return s.tr("He modificat el projecte, però no he pogut confirmar que s’hagi publicat la versió nova.", "I changed the project but could not confirm publication of the new version.")
	}
}
