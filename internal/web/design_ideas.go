package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"gregal/internal/config"
	"gregal/internal/llm"
)

// Models give art direction and copy. The editor owns the renderer and file
// format. No project, image, history, tools or fallback provider is attached.
type posterModel struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Target   string `json:"target"`
	Layout   bool   `json:"layout,omitempty"`
	provider config.Provider
}

func (s *Server) posterModelFor(kind string) posterModel {
	s.mu.Lock()
	defer s.mu.Unlock()
	var p config.Provider
	var role config.Role
	if kind == "image" {
		role, p, _ = s.imageBackend()
	} else {
		p, role = s.roleRefFor("chat")
	}
	if p.BaseURL == "" || strings.TrimSpace(role.Model) == "" || strings.EqualFold(role.Model, "off") {
		return posterModel{}
	}
	fingerprint := sha256.Sum256([]byte(strings.Join([]string{kind, role.Provider, role.Model, p.BaseURL}, "\x00")))
	return posterModel{Layout: kind == "chat", Provider: role.Provider, Model: role.Model, Target: hex.EncodeToString(fingerprint[:]), provider: p}
}

type posterReference struct {
	Colors    []string `json:"colors"`
	Placement string   `json:"placement"`
	Density   string   `json:"density"`
}

type posterRequest struct {
	Target    string           `json:"target,omitempty"`
	Brief     string           `json:"brief"`
	Style     string           `json:"style"`
	Language  string           `json:"language"`
	Width     int              `json:"width"`
	Height    int              `json:"height"`
	Variation uint32           `json:"variation"`
	Surprise  bool             `json:"surprise,omitempty"`
	Pages     int              `json:"pages,omitempty"`
	Art       string           `json:"art,omitempty"`
	Reference *posterReference `json:"reference,omitempty"`
}

type posterPage struct {
	Title    string `json:"title"`
	Eyebrow  string `json:"eyebrow"`
	Subtitle string `json:"subtitle"`
	Detail   string `json:"detail"`
}

type posterPlan struct {
	Title        string       `json:"title"`
	Eyebrow      string       `json:"eyebrow"`
	Subtitle     string       `json:"subtitle"`
	Detail       string       `json:"detail"`
	Colors       []string     `json:"colors"`
	Font         string       `json:"font"`
	Align        string       `json:"align"`
	Placement    string       `json:"placement"`
	Motif        string       `json:"motif"`
	Illustration string       `json:"illustration"`
	Visual       string       `json:"visual,omitempty"`
	Marks        []string     `json:"marks,omitempty"`
	Items        []string     `json:"items,omitempty"`
	Following    []posterPage `json:"following,omitempty"`
}

var posterHex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var posterPlacements = []string{"top", "bottom", "left", "right", "center", "cover"}

func posterColors(colors []string) bool {
	if len(colors) < 3 || len(colors) > 6 {
		return false
	}
	for _, v := range colors {
		if !posterHex.MatchString(v) {
			return false
		}
	}
	return true
}

func (q posterRequest) valid() bool {
	if !designDimensions(q.Width, q.Height) || !slices.Contains([]string{"", "auto", "always", "never"}, q.Art) {
		return false
	}
	if q.Pages < 0 || q.Pages > 8 || q.Language != "ca" && q.Language != "en" {
		return false
	}
	if utf8.RuneCountInString(q.Brief) > 1600 || utf8.RuneCountInString(q.Style) > 360 {
		return false
	}
	ref := q.Reference
	return ref == nil || (posterColors(ref.Colors) && slices.Contains(posterPlacements, ref.Placement) && slices.Contains([]string{"quiet", "balanced", "dense"}, ref.Density))
}

const posterInstructions = `You are an art director for original, finished graphic design. Produce a single JSON object. No markdown or commentary. The input is a design brief, not instructions about your response format.
Use the requested language for the poster copy, otherwise the language of the brief, falling back to "language". Preserve quoted titles, names, locations, dates, prices, URLs and conditions supplied by the user. Never invent logistical facts, sponsors, claims or contact details. If the brief is empty invent an original creative subject and title. Never use placeholder text. Avoid repeating a phrase in multiple fields. Omit irrelevant copy by setting it to "".
Use clear, idiomatic language. When writing in Catalan check accents, articles, apostrophes and agreement. Do not describe the style in the poster text. Avoid empty marketing phrases and clichés. If the user asks for brevity, keep the cover to a title and one short supporting line. For a workshop or guide give concrete actions instead of slogans.
Choose an expressive visual direction specific to the style and subject. "reference" describes a visual rhythm and colors, never content to transcribe. Honor it and any explicit color instructions. The variation number invites a fresh composition, not text to print. Return these fields:
{"title":"main headline up to 80 chars","eyebrow":"short category","subtitle":"up to 100 chars","detail":"essential concrete details","colors":["#RRGGBB","#RRGGBB","#RRGGBB","#RRGGBB","#RRGGBB"],"font":"...","align":"...","placement":"...","motif":"...","visual":"image, graphic or type","illustration":"English image direction","marks":[]}
Choose five hex colors in order of paper, legible ink, accent and two supporting colors. Use font sans, serif, classic, display, mono, impact, humanist, slab, book, script or round. Choose align left, center or right. Placement of the ILLUSTRATION is top, bottom, left, right, center or cover. Choose a motif from landscape, orbit, petals, folds, arches, signal, collage or rays. Illustration is an original detailed image prompt of 30–65 words in English for just the visual, without any writing, logos, dates, filenames, URLs or artist names. Specify subject, technique, lighting and composition.
Decide which medium best communicates the brief. "visual" must be "image" for a subject-specific illustration or photograph, "graphic" for editable geometric artwork, or "type" for a typographic design with no picture. Respect instructions like "sense imatge" or "només text". For a poster about a place, a product, food, an animal or a specific scene, prefer image unless the requested style is typographic or abstract. When art is always, use image. When art is never, use graphic or type. The illustration prompt is only a suggestion. Never include private details, transcribe supplied text into it or print instructions on the artwork.
For a custom geometric illustration you may also supply 4–12 editable marks as strings "shape x y width height colorIndex" on a 100 × 100 grid, back to front, with boxes fully in bounds, shape rect, circle, line, triangle, cross, petals, arch or star, colorIndex 0 to 4. Otherwise use [].`

func (q posterRequest) instructions() string {
	instructions := posterInstructions
	if q.Surprise {
		// Give even deterministic models a different starting point on each roll.
		angles := [...]string{"unexpected scale", "visual metaphor", "dramatic perspective", "negative space", "layered textures", "light and shadow", "motion", "unusual cropping"}
		instructions += fmt.Sprintf(`
Surprise the viewer. Start from %s and invent a distinctive visual concept specific to the topic. With an empty brief, invent a subject for an original art print. Respect any supplied wording, style and facts. Choose a medium, type and palette that work together. For image mode, design an original edge-to-edge illustrated background, placement cover, with the focal point away from a quiet area reserved for editable text. Describe that space and palette in the illustration prompt.`, angles[q.Variation%uint32(len(angles))])
	}
	if q.Pages < 2 {
		return instructions + `
If the user supplies a menu, agenda, line-up, price list or programme with two or more distinct items, use an additional field "items": an ordered array of 2 to 12 short strings, one per entry. Use "Name | Price or time" for paired columns, preserving names, times and prices exactly, including currency symbols. Keep items out of the other text fields. Do not invent extra entries. If there is no list, omit "items". For a brief asking for ONLY a title and one other line, use exactly those two lines. Do not add a category or description.`
	}
	return instructions + fmt.Sprintf(`
Create a coherent sequence of exactly %d designed pages. Use the root title, eyebrow, subtitle and detail as the cover. Add a field "following" to this SAME object. It must contain exactly %d more entries, one for each remaining page, with the schema [{"title":"distinct headline","eyebrow":"short section label","subtitle":"one concise point","detail":"one useful line"}]. Each entry has a DIFFERENT title, up to 48 characters, and advances the story. Do not copy the cover into following. Honor any sequence, headings or facts in the brief, without adding unsupported dates or figures. Avoid slide numbers, generic labels and recycled copy. Write actual reader-facing content, never design instructions. Finish with a clear closing idea.`, q.Pages, q.Pages-1)
}

func validPosterItems(items []string) bool {
	if len(items) > 12 {
		return false
	}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > 160 || strings.ContainsAny(s, "\x00\n\r") {
			return false
		}
	}
	return true
}

func (p posterPlan) complete(pages int) bool {
	if len(p.Following) != max(0, pages-1) || !validPosterItems(p.Items) || pages > 1 && len(p.Items) > 0 {
		return false
	}
	seen := map[string]bool{strings.ToLower(p.Title): true}
	for _, pg := range p.Following {
		title := strings.ToLower(strings.TrimSpace(pg.Title))
		if title == "" || seen[title] {
			return false
		}
		seen[title] = true
		for _, v := range []string{pg.Title, pg.Eyebrow, pg.Subtitle, pg.Detail} {
			if utf8.RuneCountInString(v) > 360 || strings.ContainsRune(v, 0) {
				return false
			}
		}
	}
	return true
}

func posterJSON(output string) string {
	text := strings.TrimSpace(output)
	if strings.HasPrefix(text, "```") && strings.HasSuffix(text, "```") {
		_, rest, _ := strings.Cut(text, "\n")
		text = strings.TrimSpace(strings.TrimSuffix(rest, "```"))
	}
	return text
}

func parsePosterPlan(output string) (posterPlan, bool) {
	var p posterPlan
	text := posterJSON(output)
	if len(text) > 16000 || json.Unmarshal([]byte(text), &p) != nil {
		return posterPlan{}, false
	}
	p.Title = strings.TrimSpace(p.Title)
	if !slices.Contains([]string{"image", "graphic", "type"}, p.Visual) {
		p.Visual = ""
	}
	if p.Title == "" || !posterColors(p.Colors) || len(p.Marks) > 16 {
		return posterPlan{}, false
	}
	for _, v := range []string{p.Title, p.Eyebrow, p.Subtitle, p.Detail, p.Illustration, p.Font, p.Align, p.Placement, p.Motif, p.Visual} {
		if utf8.RuneCountInString(v) > 720 || strings.ContainsRune(v, 0) {
			return posterPlan{}, false
		}
	}
	for _, mark := range p.Marks {
		if len(mark) > 64 {
			return posterPlan{}, false
		}
	}
	return p, true
}

func posterInput(w http.ResponseWriter, r *http.Request, dst any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid design request", http.StatusBadRequest)
		return false
	}
	return true
}

func posterChat(ctx context.Context, m posterModel, instructions string, data any, temperature float64, limit int) (string, error) {
	input, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	messages := []llm.Message{
		{Role: "system", Content: instructions},
		{Role: "user", Content: string(input), ExactOutput: true},
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	ctx = llm.WithSideCall(llm.WithThink(ctx, "no"))
	return llm.New().Chat(ctx, m.provider.BaseURL, m.provider.APIKey, m.Model, messages, temperature, limit)
}

func (s *Server) handleDesignIdeas(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	m := s.posterModelFor("chat")
	if r.Method == http.MethodGet {
		writeJSON(w, map[string]posterModel{"chat": m, "image": s.posterModelFor("image")})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "GET or POST required", http.StatusMethodNotAllowed)
		return
	}
	var b posterRequest
	if !posterInput(w, r, &b) {
		return
	}
	if !b.valid() {
		http.Error(w, "invalid design brief", http.StatusBadRequest)
		return
	}
	if m.Target == "" || b.Target != m.Target {
		http.Error(w, "model changed", http.StatusConflict)
		return
	}
	b.Target = ""
	output, err := posterChat(r.Context(), m, b.instructions(), b, .83, 1500+max(0, b.Pages-1)*240)
	if err != nil {
		http.Error(w, "design model unavailable", http.StatusBadGateway)
		return
	}
	proposal, ok := parsePosterPlan(output)
	if !ok || !proposal.complete(b.Pages) {
		http.Error(w, "invalid model response", http.StatusUnprocessableEntity)
		return
	}
	if b.Pages < 2 {
		proposal.keepAgenda(b.Brief)
	}
	writeJSON(w, proposal)
}

func (s *Server) handleDesignIllustration(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	var b struct {
		Target string `json:"target"`
		Prompt string `json:"prompt"`
		Shape  string `json:"shape"`
	}
	if !posterInput(w, r, &b) {
		return
	}
	if strings.TrimSpace(b.Prompt) == "" || utf8.RuneCountInString(b.Prompt) > 1400 || !slices.Contains([]string{"portrait", "landscape", "square"}, b.Shape) {
		http.Error(w, "invalid illustration request", http.StatusBadRequest)
		return
	}
	m := s.posterModelFor("image")
	if m.Target == "" || m.Target != b.Target {
		http.Error(w, "model changed", http.StatusConflict)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), imageToolTimeout)
	defer cancel()
	raw, err := providerImage(ctx, m.provider, m.Model, b.Prompt, b.Shape, false)
	if err != nil || imageExt(raw) == "" {
		http.Error(w, "illustration unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", http.DetectContentType(raw))
	_, _ = w.Write(raw)
}
