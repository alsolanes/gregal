package web

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

// A user can explicitly end a small edit at a named acceptance check.
// This only scopes the optional second opinions for the next draft. It
// never returns a verdict, authorizes a tool or ends the turn.
var stopAtTests = regexp.MustCompile("(?i)" +
	`(?:^|[.!]\s+|\n\s*)(?:(?:acaba|atura't|para|termina)\s+(?:només |solo )?(?:quan|cuando|en cuanto)\s+(?:[^\n?!;]{1,125}\s+(?:surti b[eé]|surti verd[ae]?|sigui verd[ae]?|passin|passi|pasen|pase|salga bien)|(?:passin|passi|pasen|pase)\s+(?:els |les |los |las )?(?:tests?|proves|pruebas))|(?:stop|finish)\s+(?:once|as soon as|when)\s+[^!?\n;]{1,125}\s+(?:passes|pass|succeeds?|turns? green|are green))[.!]?$`)
var testNoun = regexp.MustCompile(`(?i)(?:\b(?:tests?|checks?|proves|prova|pruebas?|verificaci[oó]n?|comprovaci[oó]|verification)(?:[^\pL\pN]|$)|verify\.)`)
var extraConditions = regexp.MustCompile(`(?i)(?:\b(?:no|not|don.t|never|unless|and|or|but|i|o|si|però|y|pero|després|then)\b|[,;])`)
var checkRef = regexp.MustCompile("`([a-zA-Z0-9_./ -]{1,140})`")
var plainCheck = regexp.MustCompile(`^[a-zA-Z0-9_./ -]{1,140}$`)

func requestedStop(task, mode string) bool {
	if mode != agent.ModeCode || len(task) > 768 || strings.Contains(task, "```") || strings.Contains(task, "\n\n[") {
		return false
	}
	last := stopAtTests.FindString(strings.TrimSpace(task))
	return last != "" && testNoun.MatchString(last) && !extraConditions.MatchString(last)
}

// Store only a fingerprint and the length of the requesting text. A brief is not an instruction to run anything.
// Multiple checks or an unfamiliar syntax keep the ordinary review path.
type checkTarget struct {
	digest   [sha256.Size]byte
	multiple bool
	bytes    int
}

func canonicalTest(s string) string {
	if !plainCheck.MatchString(s) {
		return ""
	}
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return ""
	}
	if fields[0] == "python3" {
		fields[0] = "python"
	}
	if len(fields) == 1 {
		switch {
		case strings.HasSuffix(fields[0], ".py"):
			fields = append([]string{"python"}, fields...)
		case strings.HasSuffix(fields[0], ".js"):
			fields = append([]string{"node"}, fields...)
		}
	}
	cmd := strings.Join(fields, " ")
	if !agent.EsComprovacio(cmd) {
		return ""
	}
	return cmd
}

func (a *checkTarget) consider(text string) {
	size := len(text)
	for _, v := range checkRef.FindAllStringSubmatch(text, -1) {
		cmd := canonicalTest(v[1])
		if cmd == "" {
			continue
		}
		a.bytes += size
		size = 0 // count this request only once, including repeated mentions
		sum := sha256.Sum256([]byte(cmd))
		if a.digest != ([sha256.Size]byte{}) && a.digest != sum {
			a.multiple = true
		}
		a.digest = sum
	}
}

type checkDelivery struct {
	target          checkTarget
	edited, current bool
	inspected       int
	inspectionOver  bool
}

func scopedDelivery(ctx context.Context, task, mode, workspace string) *checkDelivery {
	if !requestedStop(task, mode) {
		return nil
	}
	hints, _ := ctx.Value(briefKey{workspace, task, mode}).(briefHints)
	target := hints.check
	target.consider(task)
	if target.multiple || target.digest == ([sha256.Size]byte{}) {
		return nil
	}
	return &checkDelivery{target: target}
}

func (a checkTarget) matches(r agent.Execucio) bool {
	result := r.Outcome()
	var arg struct{ Command string }
	text := strings.TrimSpace(agent.SenseMarcaExterna(r.Sortida))
	if !result.IsCheck() || !result.HasResult() || text == "" || text == "(sense sortida)" ||
		strings.Contains(text, "[no test files]") || strings.Contains(text, "[no tests to run]") {
		return false
	}
	return json.Unmarshal([]byte(r.Call.Function.Arguments), &arg) == nil &&
		sha256.Sum256([]byte(canonicalTest(arg.Command))) == a.digest
}

func (d *checkDelivery) observe(batch []agent.Execucio, exits []string) {
	if d == nil {
		return
	}
	// An edit and a check in the same parallel batch have no reliable order.
	dirty := false
	for i, r := range batch {
		switch r.Call.Function.Name {
		case "edit", "patch", "write":
			dirty = true
			d.edited = d.edited || r.Outcome().HasResult()
		case "bash":
			d.inspectionOver = true
			if i >= len(exits) || exits[i] != "0" || !d.target.matches(r) {
				dirty = true
			} else {
				d.current = d.edited
			}
		case "read", "grep", "glob":
			d.inspected++
			dirty = dirty || !r.Outcome().HasResult()
		case "screenshot", "read_image", "todowrite", "todoread":
			d.inspectionOver = true
			if !r.Outcome().HasResult() {
				dirty = true
			}
		default:
			dirty = true
		}
	}
	if dirty {
		d.inspectionOver = true
		d.current = false
	}
}

// Give the independent reader the identity *match*, without copying any
// command, user data or tool arguments into its evidence.
func (d *checkDelivery) record(c *codeReview, batch []agent.Execucio, exits []string) {
	d.observe(batch, exits)
	if c != nil {
		c.checkRan = d.active(c) && d.current
	}
}

func (d *checkDelivery) active(c *codeReview) bool {
	return d != nil && (c == nil || !c.gameFollowup && !c.androidProject() && !gameVisualIntent.MatchString(agent.VisualTaskText(c.goal)))
}

func (d *checkDelivery) observed(c *codeReview) bool {
	return d.active(c) && d.current && (c == nil || !c.visual || c.captured)
}

func (d *checkDelivery) readers(f *followTurn, c *codeReview) (*followTurn, *codeReview) {
	if d.observed(c) {
		return nil, nil
	}
	return f, c
}

// A bounded request should not also instruct the model to start an open
// ended interaction audit. Keep the requested behavior, screens and checks.
const scopedVisualWorkflow = `[Focused visual edit. Respect the user's style, existing assets, scope and restrictions. Keep data, names and units faithful to the source. Keep the first useful content in view on a phone. Keep each label and its control together when wrapping. Make fields comfortable to tap with deliberate spacing and visible focus. Use local conventions for prices and clear labels in the requested language. Check that switching responsive layouts does not turn field widths into tall blank gaps. Use the existing palette and type to distinguish actions, selection and important values at a glance. Support keyboard use and give empty results a direct way to clear the filters and return focus. Check behavior against the brief. If interaction tests are required, run them before the final command. Use screenshot target page with path for a static local file. Interactive browser.open requires a live http(s) URL. Stay within project permissions.]`

// When asked to stop at a single acceptance test, try the initial
// small edit directly on an automatic local model. Resume ordinary
// effort on any failure, including the first failed attempt.
func (d *checkDelivery) directAttempt(p *agent.Pas, c *codeReview) bool {
	if !d.active(c) || d.target.bytes < 1 || d.inspectionOver || d.edited || d.target.bytes > 2048 || p.Passos > 3 {
		return false
	}
	if (c != nil && (c.visual || c.limit != 0)) || len(p.Hist) > 14 {
		return false
	}
	return inspectionOnly(p.Hist, d.inspected)
}

// A fresh request followed only by the reads accounted for in this turn.
func inspectionOnly(h []llm.Message, inspected int) bool {
	users, size, results := 0, 0, 0
	for _, m := range h {
		if len(m.Images) > 0 {
			return false
		}
		switch m.Role {
		case "system":
			continue
		case "user":
			users++
		case "tool":
			results++
		}
		size += len(m.Content)
	}
	return users == 1 && size <= 16<<10 && results == inspected
}

func (d *checkDelivery) prepare(p *agent.Pas, c *codeReview, local bool) {
	// The conductor preserves explicit reasoning and long histories.
	if local && (d.observed(c) || d.directAttempt(p, c)) {
		p.Mecanic = true
	}
	p.Hist = d.prompt(c.promptFor(p.Hist, d), c)
}

func (d *checkDelivery) prompt(h []llm.Message, c *codeReview) []llm.Message {
	if !d.active(c) {
		return h
	}
	i := briefIndex(h)
	if i < 0 {
		return h
	}
	out := slices.Clone(h)
	out[i].Content += "\n[User specified a stopping condition. Keep the edit focused. Check the requested behavior, including malformed inputs. For a web change inspect the phone and desktop together before or with the requested test. Run the exact requested check after edits. Compare its actual output with the success criteria. Once all required work and checks pass on the current files, finish immediately and state the result. No extra review rounds. Report any gaps or failures honestly. Follow project rules and permissions.]"
	// Attach a temporary reminder to the observation. Keep the system and
	// user prefix stable. This is neither a success verdict nor a new turn.
	if last := len(out) - 1; d.current && out[last].Role == "tool" {
		if !d.observed(c) {
			out[last].Content += "\n[The requested command exited 0 after the changes. Check its actual output. A running view of the current UI is still missing. For a web page use screenshot target page without a width to see desktop and phone together. No need to rerun an already satisfied check for a screenshot alone. Recheck after further edits. If blocked, report the gap.]"
			return out
		}
		out[last].Content += "\n[The requested command exited 0 after the changes. Check its output against the user's actual condition. If satisfied and no concrete defect or required work remains, answer now. Do not start optional checks. Report which behaviors you inferred from code, inspected on screen or tested directly.]"
	}
	return out
}
