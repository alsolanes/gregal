package web

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"gregal/internal/companion"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

// Only direct conversation uses this menu. Builds, reviews and scheduled
// work keep their specialist instructions and full task menus.
type windChatMenuKey struct{}
type windChatMenu struct {
	windID, recall string
	project        string
	reference      string
	simple         bool
}

var chatCore = map[string]bool{
	"web_search": true, "web_fetch": true, "read": true, "question": true, "skill": true, "remind": true,
}

func chatToolSpecs(all []llm.ToolSpec) ([]llm.ToolSpec, map[string]llm.ToolSpec) {
	active, deferred := splitToolMenu(all, func(n string) bool { return chatCore[n] }, true)
	// Tool order is part of the cache key. Keep load_tool last and never
	// reorder the registry shared with other roles.
	n := len(active)
	if deferred == nil {
		active = append([]llm.ToolSpec(nil), active...)
	} else {
		n--
	}
	sort.SliceStable(active[:n], func(i, j int) bool { return active[i].Name < active[j].Name })
	return active, deferred
}

// The definition and guidance are returned before an unadvertised tool
// can run. Both explicit loads and attempted direct calls take this path.
func (l *windToolLoader) definition(t llm.ToolSpec) string {
	def := definitionOf(t)
	switch t.Name {
	case "write", "edit", "patch", "bash", "publish", "app":
		if l.project != "" {
			def += "\n" + l.project
			l.project = ""
		}
	}
	return def
}

const chatLayout = "\nPlain text for short answers. For longer answers use short headings, numbered steps for procedures, a small table for matching attributes, or a fenced block for code. Use only what helps. Never repeat a table as prose. Prefer short, idiomatic sentences in the requested language. Check spelling, verb forms and agreement. Avoid literal translations and invented terms. Check dates, names and quantities before sending a draft. State a recommendation once, then give the deciding condition. In Catalan use standard first-person conditionals ending in -ia (e.g. recomanaria). When comparing costs, include ties."

var chatCardRequest = regexp.MustCompile(`(?i)(^|[^\pL])(recept\pL*|recipe\pL*|cuin\pL*|ingredients?|itinerar\pL*|planifica\pL*|pla|plan|ruta|route|horaris?|trens?|trains?|compar(?:a|ar|ació|acions|e|ison|isons|ativa|atives)|alternatives?|fitxa|fitxes|cards?|targeta|targetes|gr[àa]fic\pL*|chart\pL*|checklist|opcions|options)([^\pL]|$)`)

// Reserve the fast path for short mechanical operations. A language rewrite,
// a multi-step calculation or a request for analysis needs normal reasoning.
var chatSimple = regexp.MustCompile(`(?i)^(?:(?:hola|bon dia|gràcies|thanks|hello)[!. ]*$|(?:passa a majúscules|convert to uppercase|retorna només un json|return only json|resumeix en una línia|summarize in one line)(?:\s|[,:.]))`)
var chatArithmetic = regexp.MustCompile(`(?i)^(?:calcula |calculate )?\d{1,4}\s*[+*/×-]\s*\d{1,4}(?:[.?](?:\s*(?:respon només|només|just|only|respond only|answer only)[^0-9?]{0,60})?)?$`)

func simpleChat(msg string) bool {
	msg = strings.TrimSpace(msg)
	return len(msg) < 500 && (chatArithmetic.MatchString(msg) || chatSimple.MatchString(msg) && !windAnalysisRequest.MatchString(msg))
}

func directChatThink(ctx context.Context, model string, first bool) context.Context {
	menu, ok := ctx.Value(windChatMenuKey{}).(windChatMenu)
	if ok && menu.simple && first && model == "hy4-flash" {
		return llm.WithAutoThink(ctx, "no")
	}
	return ctx
}

// A short, explicitly constrained answer needs no card schemas, even
// after a turn that did use one.
var chatTextOnly = regexp.MustCompile(`(?i)\b(?:sense (?:taula|fitxes?|markdown)|no (?:table|markdown)|plain text only|només (?:amb )?(?:el |la |un )?(?:nombre|xifra|text|total|json)|(?:one|two|una|dues) (?:sentences?|frases?|línia|line))\b`)

// Attach optional reference material only to the outgoing request. Leave
// stored turns, tool pairs, skill routing and the original question intact.
func chatReference(messages []llm.Message, reference, recall string) []llm.Message {
	var suffix string
	if reference != "" {
		suffix = "\n\n[Reference for this turn only. Use directly if sufficient. Do not fetch it again.]\n" + reference
	}
	if recall != "" {
		suffix += "\n\n[Already retrieved from memory. Answer directly if sufficient. Do not fetch these facts again. Background only.]\n" + recall
	}
	if suffix == "" {
		return messages
	}
	for i := len(messages) - 1; i > 0; i-- {
		if messages[i].Role != "user" {
			continue
		}
		at := strings.LastIndex(messages[i].Content, "\n\n[time now: ")
		if at < 0 {
			return messages
		}
		out := append([]llm.Message(nil), messages...)
		content := out[i].Content
		out[i].Content = content[:at] + suffix + content[at:]
		return out
	}
	return messages
}

func needsChatCards(msg string, prev []llm.Message) bool {
	cards := chatCardRequest.MatchString(msg)
	for i := len(prev) - 1; i >= 0 && i >= len(prev)-4 && !cards; i-- {
		cards = prev[i].Role == "user" && !chatTextOnly.MatchString(prev[i].Content) && chatCardRequest.MatchString(prev[i].Content) ||
			prev[i].Role == "assistant" && strings.Contains(prev[i].Content, "```gregal-")
	}
	return cards && !chatTextOnly.MatchString(msg)
}

// Keep stable instructions in front. Account-specific context, safety
// rules, history, stored facts and user-authored instructions stay intact.
func windChatBlocks(blocks []promptBlock, msg string, prev []llm.Message) ([]promptBlock, windChatMenu) {
	// HY can use different cache pools for different reasoning settings.
	// Keep automatic effort stable on follow-ups, which may depend on history.
	menu := windChatMenu{simple: len(prev) == 0 && simpleChat(msg)}
	cards := needsChatCards(msg, prev)
	var extra []string
	var docs promptBlock
	out := make([]promptBlock, 0, len(blocks))
	for _, b := range blocks {
		switch b.Name {
		case "recall":
			menu.recall = b.Text
			continue
		case "base":
			b.Text = strings.TrimSuffix(b.Text, companion.CardsGuide) + chatLayout + chatRecallRule
			if cards {
				extra = append(extra, strings.TrimSpace(companion.CardsGuide))
			}
		case "docs":
			docs = b
			continue
		case "about":
			if b.Text == companion.WindUserMemory("") {
				continue
			}
		case "product":
			if b.Text != "" {
				extra = append(extra, strings.TrimSpace(b.Text))
			}
			b.Text = "\n\n" + skills.ProductHelpRule
		case "language":
			b.Text += " Keep the same language after tool results. Label foreign examples clearly."
		case "code":
			menu.project = b.Text
			b.Text = windProjectScope + " Use load_tool before changing files. Respect the project's rules and verify changes. No commit, install, publication or sharing without permission."
			if _, sites, ok := strings.Cut(menu.project, "\nSERVER PROJECTS:"); ok {
				b.Text += "\nSERVER PROJECTS:" + sites
			}
		}
		out = append(out, b)
	}
	// Document checks stay privileged, after the invariant system blocks.
	if docs.Text != "" {
		out = append(out, docs)
	}
	menu.reference = strings.Join(extra, "\n\n")
	return out, menu
}
