package web

import (
	"context"
	"regexp"
	"strings"

	"gregal/internal/companion"
	"gregal/internal/llm"
)

// Only direct conversation uses this menu. Builds, reviews and scheduled
// work keep their specialist instructions and full task menus.
type windChatMenuKey struct{}
type windChatMenu struct {
	project string
	simple  bool
}

var chatCore = map[string]bool{
	"web_search": true, "web_fetch": true, "read": true, "question": true, "skill": true, "remind": true,
}

func chatToolSpecs(all []llm.ToolSpec) ([]llm.ToolSpec, map[string]llm.ToolSpec) {
	return splitToolMenu(all, func(n string) bool { return chatCore[n] }, true)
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

const chatLayout = "\nLead with the result. Plain text for short answers. For longer answers use short headings, numbered steps for procedures, a small table for matching attributes, or a fenced block for code. Use only what helps. Never repeat a table as prose. Respect exact output constraints. Prefer short, idiomatic sentences in the requested language. Check spelling, verb forms and agreement. Avoid literal translations and invented terms. Check dates, names and quantities before sending a draft. State a recommendation once, then give the deciding condition. In Catalan use standard first-person conditionals ending in -ia (e.g. recomanaria). When comparing costs, include ties."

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

// Keep stable instructions in front. Account-specific context, safety
// rules, history, stored facts and user-authored instructions stay intact.
func windChatBlocks(blocks []promptBlock, msg string, prev []llm.Message) ([]promptBlock, windChatMenu) {
	menu := windChatMenu{simple: simpleChat(msg)}
	cards := chatCardRequest.MatchString(msg)
	for i := len(prev) - 1; i >= 0 && i >= len(prev)-4 && !cards; i-- {
		cards = prev[i].Role == "user" && chatCardRequest.MatchString(prev[i].Content) || strings.Contains(prev[i].Content, "```gregal-")
	}
	var extra []promptBlock
	out := make([]promptBlock, 0, len(blocks))
	for _, b := range blocks {
		switch b.Name {
		case "base":
			b.Text = strings.TrimSuffix(b.Text, companion.CardsGuide) + chatLayout
			if cards {
				extra = append(extra, promptBlock{"formats", companion.CardsGuide})
			}
		case "docs", "product":
			if b.Text != "" {
				extra = append(extra, b)
			}
			continue
		case "code":
			menu.project = b.Text
			b.Text = windProjectScope + " Use load_tool before changing files. Respect the project's rules and verify changes. No commit, install, publication or sharing without permission."
			if _, sites, ok := strings.Cut(menu.project, "\nSERVER PROJECTS:"); ok {
				b.Text += "\nSERVER PROJECTS:" + sites
			}
		}
		out = append(out, b)
	}
	return append(out, extra...), menu
}
