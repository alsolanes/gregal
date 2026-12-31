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
	afterInput                                    string
}

var gameRequest = regexp.MustCompile(`(?i)\b(jocs?|videojocs?|jugable|games?|video ?games?|gameplay|juegos?|playable|character creat(or|ion)|crea(ci[oó]|dor) de personatge[s]?)\b`)
var gameAsset = regexp.MustCompile(`(?i)\.(js|mjs|ts|glb|gltf|blend|gd|tscn|unity|cs)$`)
var gamePackage = regexp.MustCompile(`(?i)\.(zip|apk|aab|html?|exe|tar\.gz|tgz)$`)

// These phrases are about a process or data, even in a project which also
// has a UI. Keep any other visual indication in the same request.
var technicalTerms = regexp.MustCompile(`(?i)\b(?:(?:web|app|game|image) (?:server|proxy|api|hook|hash|codec)s?|(?:servidor|proxy|api)s? (?:de )?(?:web|jocs?|juegos?|imatges?|imágenes)|(?:container|docker|disk|oci) images?|imatges? (?:de )?(?:docker|disc|oci))\b`)

// A named server application is not, on its own, a visual deliverable.
// Require an actual HTTP route and backend context. Leave any separate
// UI, platform, artwork or game request in the same brief intact.
var routeRequest = regexp.MustCompile(`(?i)\b(?:GET|POST|PUT|PATCH|DELETE)\s+/[\pL\pN_{.:/-]`)
var serverAPI = regexp.MustCompile(`(?i)\b(?:endpoints?|handlers?|net/http|router|controlador(?:es)?|servidor|backend|server)\b`)
var serverApplication = regexp.MustCompile(`(?i)\b(?:mini[- ]?)?(?:(?:go|golang|flask|django|express|fastapi|spring|node\.?js)\s+(?:app|application)|(?:app|aplicaci[oó]n?)\s+(?:(?:en|de|amb|in)\s+)?(?:go|golang|flask|django|express|fastapi|spring|node\.?js))\b`)

// VisualTaskText excludes technical uses of visual terms and attached
// metadata when deciding whether to activate visual tools or game checks.
// The actual user request remains unchanged.
func VisualTaskText(task string) string {
	text, _, _ := strings.Cut(task, "\n\n[")
	text = technicalTerms.ReplaceAllString(text, " ")
	if routeRequest.MatchString(text) && serverAPI.MatchString(text) {
		text = serverApplication.ReplaceAllString(text, " ")
	}
	return text
}

const gameBrief = `When building a playable game, follow the user's requested finish level over any prototype wording copied from an earlier draft. Keep a demo scoped as a demo. Define one complete player journey and a visual identity recognizable in one frame. Get the playable world working before secondary menus. In simulations, connect choices: a decision visibly changes the world and what the player can do next. Keep time, costs and progression coherent across all views. Keep cumulative time in integer units with remainders or derive it from a stable origin. Check equal durations in many small steps and one large step late in play. Save at transitions and lifecycle boundaries, keep storage off the frame loop. For a finite resource, include a way to recover or an intentional ending. Use a single state owner. Drive behavior, animation and saves from stable action IDs rather than displayed text. Build the first linked sequence before adding independent actions. Preserve the user's style and assets.
In spatial games give the scene most of the first frame. Compose a clear silhouette, foreground, background, material details and light. Keep the world interactive between actions. Protect the walkable area and actor on small screens. Put actions on the relevant objects with secondary controls on demand. Define each scene object once with its hit region, walk-to point, contact point, facing and action ID. Route both its whole visible surface and its control to the same action. Tap the drawing away from icons and verify which action fired. Draw the actor to match the perspective, light and scale of the environment. Use one transform for the final artwork crop, movement, depth, contact shadows and hit areas. Draw the interpolated position each frame, including during animateTo in Compose. Animate distinct poses or a jointed rig without warping a flat picture. Stage approach, contact and recovery. Turn the torso and gaze toward the target. Bend elbows and knees, keep hands on the usable surface and feet on the floor. Arms stretched sideways, text or particles alone cannot show contact. Check frames before, midway and after with labels ignored. Show the result in place. Move or fade labels before they cover faces or touch targets. Check the full range of poses against captions and screen edges. Make the actor and world belong together, including when using generated artwork. A grid of gauges, an idle loop, a color swap or movement alone cannot stand in for requested simulation, interaction or animation. For exported animation compare sampled transforms or vertices within each clip, then trigger it in play. Clip names, counts and a successful import do not establish movement.
Before marking tests done, packaging, sending or publishing, play from the normal entry through visible controls in sequence. Check paths around obstacles, feedback, actual asset loading and the effect of one choice on the next. If progress is saved, compare the clock, position, balances and next action across a real reload. On a disposable test instance, also interrupt a timed action if present and check that costs and rewards apply exactly once after resuming. On mobile inspect touch controls in supported orientations starting with the requested one. Distinguish emulation from hardware testing. If a browser is unavailable, use an allowed local UI test through public controls and screenshot target page with wait_ms. Never bypass a denial. Teleporting, injecting state, fallback assets or a test page saying PASS do not prove the player journey. Fix and replay failures. Name remaining gaps, label an incomplete build provisional and respect the user's scope and delivery permissions.`

func (v *visualReview) observe(r Execucio) {
	c := r.Call
	name := c.Function.Name
	if v.deviceAction(r) {
		return
	}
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
		if v.game && !v.browserActions(c.Function.Arguments) {
			return
		}
	}
	if len(r.Imatges) > 0 && (name == "browser" || miraElResultat(c)) {
		v.capture(name, c.Function.Arguments, r.Sortida)
	}
}

func (v *visualReview) deviceAction(r Execucio) bool {
	if !v.game || !v.changed {
		return false
	}
	name := r.Call.Function.Name
	// A successful standalone input often has no stdout. DeviceInput
	// is set only for a recognised adb command with an observed zero exit.
	if r.DeviceInput && name == "bash" && (r.Sortida == "" || r.Sortida == "(sense sortida)" || r.Outcome().HasResult()) {
		v.recordInput("android")
	}
	if !r.DeviceCapture || (name != "read_image" && name != "bash") || len(r.Imatges) == 0 || !r.Outcome().HasResult() {
		return false
	}
	v.capture("screenshot", `{"target":"android"}`, r.Sortida)
	return true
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
	v.afterInput = ""
}

func (v *visualReview) capture(name, args, out string) {
	if v.game && v.changed {
		if name == "read_image" || name == "office_render" {
			return
		}
		if name == "screenshot" && strings.Contains(out, tools.PageAssetFailure) {
			v.assetFailure = true
			v.viewed, v.input = false, false
			v.afterInput = ""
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
		if v.afterInput != "" {
			surface := name
			if name == "screenshot" {
				var a struct{ Target string }
				_ = json.Unmarshal([]byte(args), &a)
				surface = a.Target
			}
			if surface != v.afterInput {
				return
			}
			v.afterInput = ""
		}
		v.viewed, v.assetFailure = true, false
	}
	v.pending = nil
}

// A title screen followed by a tap with no resulting frame is not a
// demonstrated interaction. Require at least one post-input observation.
func (v *visualReview) recordInput(surface string) {
	if !v.input || !v.viewed {
		v.input, v.viewed, v.afterInput = true, false, surface
	}
}

// A batch may have taken all its pictures before clicking a control.
func (v *visualReview) browserActions(args string) bool {
	type step struct{ Action, URL string }
	var a struct {
		step
		Steps []step
	}
	if json.Unmarshal([]byte(args), &a) != nil {
		return false
	}
	batch := strings.EqualFold(a.Action, "batch")
	usable := true
	if !batch {
		a.Steps = []step{a.step}
	}
	for _, s := range a.Steps {
		switch strings.ToLower(s.Action) {
		case "open", "goto", "navigate", "tab_new":
			v.browserTest = tools.IsPageTest(s.URL)
		case "click", "click_xy", "tap", "press", "type", "drag", "select", "key":
			if v.changed && !v.browserTest {
				v.recordInput("browser")
				usable = !batch
			}
		case "screenshot":
			usable = true
		}
	}
	return usable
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
	if !v.viewed && v.input {
		s.WriteString("No screenshot of the running game after the interaction was confirmed. Inspect the resulting screen without repeating a completed action. ")
	} else if !v.viewed {
		s.WriteString("No screenshot of the running game itself was confirmed after the latest edit. ")
	}
	if !v.input {
		s.WriteString("No direct browser input or device interaction was confirmed by this tool loop. If another UI test ran, check which controls it actually exercised. ")
	}
	return s.String()
}

const reviewPlayerPath = `Compare the result with the original goal before delivery. Verify the player path from the real entry, through the controls, without teleporting or injecting state. Check visible effects, missing assets and reload where requested. Fix real failures and retest, or name the exact gap. If already verified by another route, use that evidence. Do not repeat external actions.`

// EnableVisualWork applies the same checks to a brief or user correction
// understood after the first step. It never changes execution permissions.
func (t *Torn) EnableVisualWork(local, game bool) {
	if t.o.SenseCaptura || t.o.Mode != ModeCode && t.o.Mode != ModeAutonomous {
		return
	}
	t.o.LocalVisual = local
	t.visual.game = t.visual.game || game
}
