package web

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func visualRequest(text string) bool {
	return visualIntent.MatchString(agent.VisualTaskText(text))
}

// Honor direct opt-outs when constructing the menu and again at execution.
// This is an extra safeguard for common requests, not a permission rule.
// Inspect user text and explicitly requested briefs, never other tool data.
const (
	artObject   = `(?:local_art|imatges?|il·lustraci(?:ó|ons)|fotos?|images?|pictures?|illustrations?|artwork|art|imagen(?:es)?|imágenes|ilustraci(?:ón|ones)|gr[aàá]fics?|sprites?|textures?)(?:$|[^\pL\pN_])`
	artAction   = `(?:gener(?:a|i|e)\pL*|cre(?:a|ï|e)\pL*|facis servir|utilitzi\pL*|us(?:e|is|es|ar|ing)|make|draw(?:ing)?)`
	artModifier = `(?:(?:cap|les?|la|una?|nov[ae]s?|nuev[oa]s?|any|more|new|ai|m[eé]s|m[aá]s|d[’']altres)\s+){0,3}`
)

var (
	artOptOut    = regexp.MustCompile(`(?i)\b(?:(?:sense|without|sin|no|cap)\s+(?:` + artAction + `\s+)?|(?:no|don['’]t|do not|never|evita|avoid)\s+(?:(?:vull que|quiero que|cal|vull|quiero|es|em|hi|me)\s+){0,2}` + artAction + `\s+)` + artModifier + artObject)
	artRequested = regexp.MustCompile(`(?i)\b` + artAction + `\s+` + artModifier + artObject)
)

func skipArt(text string, previous bool) bool {
	text, _, _ = strings.Cut(text, "\n\n[")
	if artOptOut.MatchString(text) {
		return true
	}
	return previous && !artRequested.MatchString(text)
}

// A short brief may turn into an entire project. Start a reader only when
// the implementation grows. Tiny styling fixes still skip the extra calls.
func (c *codeReview) scaleReview(a reviewArgs) {
	if !c.visual || c.limit != 0 {
		return
	}
	switch strings.ToLower(filepath.Ext(a.Path)) {
	case ".html", ".htm", ".jsx", ".tsx", ".js", ".css", ".vue", ".svelte", ".kt", ".java", ".cs", ".swift", ".dart", ".gd", ".ts", ".mjs", ".qml", ".scss":
		c.visualEdits++
		if c.visualEdits >= 3 || len(a.Content) >= 4096 {
			c.limit = 1
		}
	}
}

// A user can name a project brief instead of restating it in chat.
// Match the actual authorized read to the exact path in the user's own
// request. Do not fetch a file, search the workspace or use arbitrary
// project instructions to infer a task.
var writtenBrief = regexp.MustCompile(`(?i)(?:^|[[:space:]"'\x60(])((?:[a-z]:)?[\pL\pN._/\\-]+\.(?:md|txt|rst))(?:$|[[:space:]"'\x60),.!?])`)

func namedBrief(request, workspace, path string) bool {
	if workspace == "" || path == "" || !agent.InsideProject(workspace, path) {
		return false
	}
	if filepath.IsAbs(path) {
		rel, err := filepath.Rel(workspace, path)
		if err != nil {
			return false
		}
		path = rel
	}
	for _, part := range writtenBrief.FindAllStringSubmatch(request, 12) {
		named := filepath.FromSlash(part[1])
		if filepath.IsAbs(named) {
			rel, err := filepath.Rel(workspace, named)
			if err != nil {
				continue
			}
			named = rel
		}
		if filepath.IsLocal(named) && filepath.Clean(named) == filepath.Clean(path) {
			return true
		}
	}
	return false
}

// No file contents, excerpts, tool names or permission decisions are carried
// from a document into the turn's instructions.
type briefHints struct {
	visual, game, android, noArt, jsonBody bool
	check                                  checkTarget
}

func (h *briefHints) consider(request, workspace, path, text string) {
	if !buildIntent.MatchString(request) || !writtenBrief.MatchString(request) || !namedBrief(request, workspace, path) {
		return
	}
	if requestedStop(request, agent.ModeCode) {
		h.check.consider(text)
	}
	h.noArt = h.noArt || skipArt(text, false)
	h.jsonBody = h.jsonBody || jsonHandlerRequest(text)
	if !visualRequest(text) || !buildIntent.MatchString(text) {
		return
	}
	h.visual = true
	h.game = h.game || gameVisualIntent.MatchString(agent.VisualTaskText(text))
	h.android = h.android || strings.Contains(strings.ToLower(text), "android")
}

// Bind these hints only to the caller's turn, like the deadline and
// workshop generation. Nested turns with a different task or workspace
// must not inherit them. The file contents never enter the context.
type briefKey struct{ workspace, task, mode string }

func (h briefHints) bind(ctx context.Context, workspace, task, mode string) context.Context {
	if h == (briefHints{}) {
		return ctx
	}
	return context.WithValue(ctx, briefKey{workspace, task, mode}, h)
}

func reviewForTurn(ctx context.Context, task, mode, workspace string, hist []llm.Message) *codeReview {
	h, _ := ctx.Value(briefKey{workspace, task, mode}).(briefHints)
	c, _ := h.apply(turnReview(task, mode, followFor(ctx) != nil, hist), task)
	if c != nil && (h.visual || h.jsonBody || h.check != (checkTarget{})) {
		c.briefAttached = true
	}
	return c
}

// A named file can already be in the first prompt. Observe the actual
// attachment before it is formatted, without a second read or a parser
// that another document could trick with a fake filename or delimiter.
func mapForTurn(workspace, task, mode string, hist []llm.Message, pol *agent.Policy) (string, briefHints) {
	var hints briefHints
	opts := agent.AdjuntsMapa{Policy: pol, Mode: mode}
	if mode == agent.ModeCode || mode == agent.ModeAutonomous {
		request, _, _ := strings.Cut(task, "\n\n[")
		opts.EnAdjuntar = func(path, text string) {
			hints.consider(request, workspace, path, text)
		}
	}
	mapa := agent.MapaProjecteAmbAdjunts(workspace, task, hist, opts)
	return mapa, hints
}

func (h briefHints) apply(c *codeReview, task string) (*codeReview, bool) {
	api := h.jsonBody && (c == nil || !c.jsonBody)
	disable := c != nil && c.visual && h.noArt && !c.noArt
	if !h.visual && !disable && !api {
		return c, false
	}
	if c == nil {
		request, _, _ := strings.Cut(task, "\n\n[")
		c = &codeReview{goal: reviewExcerpt(request, 6000), planned: true, noArt: skipArt(request, false)}
	}
	c.jsonBody = c.jsonBody || api
	if h.visual || disable {
		c.applyVisualHints(h)
	}
	return c, true
}

func (c *codeReview) applyVisualHints(h briefHints) {
	if !c.visual && c.limit == 0 {
		c.limit = 1
	}
	c.noArt = c.noArt || h.noArt
	c.gameFollowup = c.gameFollowup || h.game
	c.androidFollowup = c.androidFollowup || h.android
	c.visual = true
}

func reviewFromBrief(c *codeReview, task, mode, workspace string, r agent.Execucio) (*codeReview, bool) {
	if r.Call.Function.Name != "read" || !r.Outcome().HasResult() || mode != agent.ModeCode && mode != agent.ModeAutonomous {
		return c, false
	}
	var args struct{ Path string }
	if json.Unmarshal([]byte(r.Call.Function.Arguments), &args) != nil {
		return c, false
	}
	request, _, _ := strings.Cut(task, "\n\n[")
	var hints briefHints
	hints.consider(request, workspace, args.Path, agent.SenseMarcaExterna(r.Sortida))
	return hints.apply(c, task)
}
