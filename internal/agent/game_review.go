package agent

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Keep the visual state in the turn itself. Chat compression can discard
// images and entire tool exchanges. A request without an actual result is
// never evidence. These are review prompts, not a score or an approval.
type visualReview struct {
	pending                                       []string
	game, changed, viewed, input, selfTest, asked bool
	unresolved, browserTest, assetFailure         bool
}

var gameRequest = regexp.MustCompile(`(?i)\b(jocs?|videojocs?|jugable|games?|video ?games?|gameplay|juegos?|playable|character creat(or|ion)|crea(ci[oó]|dor) de personatge[s]?)\b`)
var gameAsset = regexp.MustCompile(`(?i)\.(js|mjs|ts|glb|gltf|blend|gd|tscn|unity|cs)$`)
var gamePackage = regexp.MustCompile(`(?i)\.(zip|apk|aab|html?|exe|tar\.gz|tgz)$`)

const gameBrief = `When building a playable game, follow the user's requested finish level over any prototype wording copied from an earlier draft. Keep a demo scoped as a demo. For a finished version define testable player outcomes, including the requested visual style, then build, inspect and refine before delivery. Check the real character, camera scale, motion, feedback, controls and asset loading in the running product. A placeholder, an idle loop or a color swap cannot stand in for requested animations or customization. For exported animation, compare sampled transforms or vertices within each clip, then trigger it in the running game and compare frames. Clip names, counts and a successful import do not establish movement.
Before marking tests done, packaging, sending or publishing, play from the normal entry through the visible controls in sequence. Check paths around obstacles, effects on the relevant state and what survives a real reload. On mobile inspect portrait and landscape with touch controls. Distinguish emulation from hardware testing. If a browser is unavailable, use an allowed local UI test through public controls and screenshot target page with wait_ms. Never bypass a denial. Teleporting, injecting state, fallback assets or a test page saying PASS do not prove the player journey. Fix and replay failures. State gaps honestly and label an incomplete build provisional. Respect any narrower request and the existing delivery permissions.`

func (v *visualReview) observe(r Execucio) {
	c := r.Call
	name := c.Function.Name
	switch name {
	case "write", "edit", "patch", "screenshot", "read_image", "office_render", "browser", "bash_background":
	default:
		return
	}
	if !r.Outcome().HasResult() {
		return
	}
	switch name {
	case "write", "edit", "patch":
		v.edit(name, c.Function.Arguments)
		return
	case "browser":
		if v.game {
			v.browserActions(c.Function.Arguments)
		}
	}
	if len(r.Imatges) > 0 && (name == "browser" || miraElResultat(c)) {
		v.capture(name, c.Function.Arguments, r.Sortida)
	}
}

func (v *visualReview) edit(name, args string) {
	p := filepath.ToSlash(toolPath(name, args))
	if p == "" || !fitxerVisual.MatchString(p) && (!v.game || !gameAsset.MatchString(p)) {
		return
	}
	if v.game && tools.IsPageTest(filepath.Base(p)) {
		return
	}
	if !slices.Contains(v.pending, p) {
		v.pending = append(v.pending, p)
	}
	v.changed = true
	v.viewed, v.input, v.selfTest = false, false, false
}

func (v *visualReview) capture(name, args, out string) {
	if v.game && v.changed {
		if name == "read_image" || name == "office_render" {
			return
		}
		if name == "screenshot" && strings.Contains(out, tools.PageAssetFailure) {
			v.assetFailure = true
			v.viewed, v.input = false, false
			return
		}
		if name == "browser" && v.browserTest {
			v.selfTest = true
			return
		}
		if name == "screenshot" && isTestCapture(args) {
			v.selfTest = true
			v.unresolved = strings.Contains(out, "Self-test unfinished or failed")
			return
		}
		v.viewed, v.assetFailure = true, false
	}
	v.pending = nil
}

func (v *visualReview) browserActions(args string) {
	type step struct{ Action, URL string }
	var a struct {
		step
		Steps []step
	}
	if json.Unmarshal([]byte(args), &a) != nil {
		return
	}
	if !strings.EqualFold(a.Action, "batch") {
		a.Steps = []step{a.step}
	}
	for _, s := range a.Steps {
		switch strings.ToLower(s.Action) {
		case "open", "goto", "navigate", "tab_new":
			v.browserTest = tools.IsPageTest(s.URL)
		case "click", "click_xy", "tap", "press", "type", "drag", "select", "key":
			if v.changed && !v.browserTest {
				v.input = true
			}
		}
	}
}

func isTestCapture(args string) bool {
	var a struct{ Target, Path, URL string }
	if json.Unmarshal([]byte(args), &a) != nil || a.Target != "page" {
		return false
	}
	if a.URL != "" {
		return tools.IsPageTest(a.URL)
	}
	return tools.IsPageTest(filepath.Base(filepath.ToSlash(a.Path)))
}

func isGameDelivery(c llm.ToolCall) bool {
	if c.Function.Name == "publish" {
		return true
	}
	if c.Function.Name != "send_file" {
		return false
	}
	var a struct{ Path string }
	return json.Unmarshal([]byte(c.Function.Arguments), &a) == nil && gamePackage.MatchString(a.Path)
}

// An edit and a delivery requested together cannot have been tested in
// between. Simulate only the proposed edits, without recording them as done.
func (v visualReview) deliveryGap(calls []llm.ToolCall) string {
	if !v.game || v.asked || !slices.ContainsFunc(calls, isGameDelivery) {
		return ""
	}
	v.pending = nil
	for _, c := range calls {
		switch c.Function.Name {
		case "write", "edit", "patch":
			v.edit(c.Function.Name, c.Function.Arguments)
		}
	}
	if len(v.pending) > 0 {
		return "An edit and delivery were requested together. Check the result of the edit first. "
	}
	return v.gap()
}

func (v visualReview) gap() string {
	if !v.game || !v.changed || (v.viewed && v.input && !v.unresolved) {
		return ""
	}
	var s strings.Builder
	if v.assetFailure {
		s.WriteString("The page reported missing assets. Check fallback content and verify the real assets load. ")
	}
	if v.unresolved {
		s.WriteString("The latest test page was still running or failed. Check the actual outcome before claiming success. ")
	}
	if v.selfTest {
		s.WriteString("A self-test page was captured. A title like Testing or PASS alone cannot show whether a player can complete the actions. ")
	}
	if !v.viewed {
		s.WriteString("No screenshot of the running game itself was confirmed after the latest edit. ")
	}
	if !v.input {
		s.WriteString("No direct browser input was confirmed by this tool loop. If another UI test ran, check which controls it actually exercised. ")
	}
	return s.String()
}

const reviewPlayerPath = `Compare the result with the original goal before delivery. Verify the player path from the real entry, through the controls, without teleporting or injecting state. Check visible effects, missing assets and reload where requested. Fix real failures and retest, or name the exact gap. If already verified by another route, use that evidence. Do not repeat external actions.`
