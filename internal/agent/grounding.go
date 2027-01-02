package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func localQwen(base, model string) bool {
	if !llm.IsLocalBase(base) && !llm.SelfHosted(base) {
		return false
	}
	switch llm.ProfileFor(model).Family {
	case "qwen4", "qwen3.8":
		return true
	}
	return false
}

const groundingRules = "Rely on evidence, not on assumptions in the question. Say that something is done, running or published only when a tool result in this conversation shows it: a plan or an older note never proves it. If a fact is missing, say what you could not find. When asked for just a value, output only that value. Label estimates. Search current or obscure public facts when allowed, without private data."

// GroundQwen prepares a disposable request. Never change the saved transcript.
func GroundQwen(base, model string, h []llm.Message) []llm.Message {
	if len(h) == 0 || h[0].Role != "system" || !localQwen(base, model) {
		return h
	}
	return prepareEvidence(h)
}

// Narrow cues for an explicit answer constraint. A file extension,
// "only edit this file" or a source line number is not an output format.
var strictReply = regexp.MustCompile(`(?i)\b(?:sense markdown|no markdown|without markdown|(?:[0-9]+|una|dues|tres|one|two|three) (?:lines?|línies|línia|paraules?|words?)|(?:respon|retorna|answer|reply|output|return|give me|format|en|as)(?:[^\n.]{0,70}\b)?(?:json|csv|tsv|només|sols|only|exactament|exactly|schema)|(?:only|només|just) (?:amb |with )?(?:el |la |the )?(?:valor|value|resultat|result|codi|code|nom|name|text|number|número|traducció|translation))\b`)

// Require an answer directive. A filename, input sample or request for a
// Markdown example is not permission to change a reply's presentation.
// An exclusive format can carry a type qualifier. Never bridge the qualifier
// across punctuation (including file extensions) or separate lines.
var rawJSONReply = regexp.MustCompile(`(?i)\b(?:(?:(?:reply|respond|answer|return|give me|output|respon|responde|retorna|devuelve|format)\s+(?:(?:with|in|as|en|amb|com a|como|a)\s+)?(?:(?:only|just|només|sols|solo|exclusivament)\s+)?(?:(?:a|un|una|valid|raw|plain|strict|vàlid|válido)\s+){0,3}|(?:only|just|només|sols|solo|raw)[ \t]+(?:(?:a|an|un|una)[ \t]+)?(?:(?:valid|scalar|array|objecte?|objeto|enter|integer|number|string|boolean|null)[ \t]+)?)json\b|json\s+(?:only|sense markdown|without markdown)\b)`)
var oneLineReply = regexp.MustCompile(`(?i)\b(?:(?:1|one|a single|single) line|(?:1|una)(?: sola| única)? l[íi]nia|una (?:sola )?línea|compact json|json compact[eo]?)\b`)

var replyLabels = regexp.MustCompile(`\b[A-Z][A-Z_]{1,23}\b`)

func exactSummary(request string) string {
	s := strictSummary
	// Copy only short literal labels, never repeat the user's full text,
	// examples, tool data or earlier instructions in the final prompt.
	if labels := replyLabels.FindAllString(request, 9); len(labels) >= 2 && len(labels) <= 8 {
		s += " Keep these literal spellings if used: " + strings.Join(labels, ", ") + "."
	}
	return s
}

const strictSummary = "Tool use is over. Answer the user's request from the observed results, in their language. Match their requested format exactly. Copy any required labels verbatim, preserving UPPERCASE at the start of every line. No introduction or extra sections."

// Keep the stable prefix identical across tool steps. Other providers with
// their own specialized prompts retain the unmodified request.
var flashModel = regexp.MustCompile(`(?i)(?:^|/)deepseek[-_]?(?:v4(?:\.1)?[-_])?flash(?:$|[-_:./])`)

func usesEvidence(base, model string) bool {
	return flashModel.MatchString(model) || llm.IsLocalBase(base) || llm.SelfHosted(base)
}

// PrepareModelMessages is the common Code / Vents / Plan request path.
// Rebuild references after each prune; never put references in saved history.
func PrepareModelMessages(base, model string, h []llm.Message) []llm.Message {
	if len(h) == 0 || !usesEvidence(base, model) {
		return h
	}
	return prepareEvidence(h)
}

func prepareEvidence(h []llm.Message) []llm.Message {
	out := append([]llm.Message(nil), h...)
	if h[0].Role == "system" {
		body, lang := config.SplitLanguageDirective(strings.TrimRight(h[0].Content, " \n"))
		out[0].Content = body + "\n" + groundingRules
		if lang != "" {
			out[0].Content += "\n\n" + lang
		}
	} else {
		out = append([]llm.Message{{Role: "system", Content: groundingRules}}, h...)
	}
	// The final synthetic prompt must not bury strict user output formats
	// under a second, unrelated request for optional skill suggestions.
	last := &out[len(out)-1]
	user := len(out) - 1
	summary := last.Role == "user" && strings.Contains(last.Content, FinalPrompt) && user > 1
	if summary {
		user--
	}
	for user > 0 && out[user].Role != "user" {
		user--
	}
	rawJSON := user > 0 && rawJSONReply.MatchString(out[user].Content)
	if rawJSON || (user > 0 && strictReply.MatchString(out[user].Content)) {
		last.ExactOutput = true
		if rawJSON {
			out[user].Content += "\n[Response format: after checking the relevant sources, return a single JSON value of the requested type and shape. No extra wrapper or prose.]"
			last.JSONFormat = llm.JSONPlain
			if oneLineReply.MatchString(out[user].Content) {
				last.JSONFormat = llm.JSONCompact
			}
		}
		if summary {
			last.Content = strings.Replace(last.Content, FinalPrompt, exactSummary(out[user].Content), 1)
		}
	}
	// A repeated read must not rewrite a prefix already cached by the server.
	// Rebuild references on every request so compaction never leaves a dangling one.
	seen := map[string]int{}
	for i := 1; i < len(out); i++ {
		m := &out[i]
		if m.Role == "user" {
			clear(seen)
		}
		if m.Role != "tool" || len(m.Content) < 2048 || len(m.Images) > 0 {
			continue
		}
		if first, ok := seen[m.Content]; ok {
			m.Content = fmt.Sprintf("[Output identical to tool result %d messages earlier.]", i-first)
		} else {
			seen[m.Content] = i
		}
	}
	return out
}

var (
	deliveredFile = regexp.MustCompile("(?im)^(?:he (?:creat|desat|generat)|i (?:created|saved|generated)|saved to|created) +[\x60]([^\x60\\r\\n]+)[\x60]")
	allPassed     = regexp.MustCompile(`(?im)^(?:totes les proves (?:han passat|passen)|all tests pass(?:ed)?|tests passed|les proves han passat)\b`)
)

// Only check the current turn. No network lookups of generated URLs and no
// reads outside the workspace. Notes are also sent to the live stream.
func CheckQwenAnswer(ctx context.Context, c *llm.Client, cfg *config.Config, base, model, dir string, h []llm.Message, text string, emit func(string)) string {
	if !localQwen(base, model) {
		return text
	}
	return CheckModelAnswer(ctx, c, cfg, base, model, dir, h, text, emit)
}

// CheckModelAnswer uses original results. Check claims about observed
// tool runs across providers without changing their prompts.
func CheckModelAnswer(ctx context.Context, c *llm.Client, cfg *config.Config, base, model, dir string, h []llm.Message, text string, emit func(string)) string {
	if text == "" || cfg == nil {
		return text
	}
	profile := usesEvidence(base, model)
	if !profile && !allPassed.MatchString(text) {
		return text
	}
	ca := cfg.Lang() == "ca"
	var notes []string
	note := func(cat, en string) {
		if ca {
			notes = append(notes, cat)
		} else {
			notes = append(notes, en)
		}
	}
	turn := turnMessages(h)
	if profile || slices.ContainsFunc(turn, func(m llm.Message) bool { return m.Role == "assistant" && len(m.ToolCalls) > 0 }) {
		checkTestClaim(turn, text, note)
	}
	if profile {
		checkDeliveredFiles(dir, text, note)
	}
	if len(notes) == 0 {
		return text
	}
	suffix := "\n\n> " + strings.Join(notes, " ")
	if emit != nil {
		emit(suffix)
	}
	return text + suffix
}

func checkTestClaim(turn []llm.Message, text string, note func(string, string)) {
	if allPassed.MatchString(text) && !testsConfirmed(ToolOutcomes(turn)) {
		note("No consta que totes les proves hagin passat.", "The available results do not confirm that all tests passed.")
	}
}

// A later batch can resolve an earlier attempt of the same command.
// A different suite cannot vouch for it, nor can a pre-edit success.
func testsConfirmed(outcomes []ToolOutcome) bool {
	latest := map[string]int{}
	failed := map[string]int{}
	lastEdit := -1
	for _, o := range outcomes {
		switch o.Call.Function.Name {
		case "edit", "write", "patch":
			if o.HasResult() {
				lastEdit = o.Batch
			}
		}
		if !o.IsCheck() {
			continue
		}
		if o.AwaitingProcess() {
			return false
		}
		recordTestEvidence(o, latest, failed)
	}
	for _, batch := range latest {
		if batch <= lastEdit {
			return false
		}
	}
	return len(latest) > 0 && len(failed) == 0
}

func recordTestEvidence(o ToolOutcome, latest, failed map[string]int) {
	cmd := checkCommand(o.Call)
	test := commandKind(cmd) == testSuite
	passed := o.HasResult() && !o.quiet && !o.emptySuite
	if o.Failed() || test && !passed {
		failed[cmd] = o.Batch
	} else if passed && failed[cmd] < o.Batch {
		delete(failed, cmd)
	}
	if !test {
		return
	}
	latest[cmd] = -1
	if passed && requiresTestSuccess(cmd) {
		latest[cmd] = o.Batch
	}
}

func checkDeliveredFiles(dir, text string, note func(string, string)) {
	if dir != "" {
		for _, m := range deliveredFile.FindAllStringSubmatch(text, 8) {
			path := m[1]
			if filepath.IsAbs(path) {
				path, _ = filepath.Rel(dir, path)
			}
			if !filepath.IsLocal(path) {
				continue
			}
			root, err := os.OpenRoot(dir)
			if err != nil {
				break
			}
			info, err := root.Stat(path)
			_ = root.Close()
			if err != nil || info.IsDir() {
				note("No he pogut confirmar el fitxer indicat al projecte.", "The reported file could not be verified in the project.")
				break
			}
		}
	}
}
