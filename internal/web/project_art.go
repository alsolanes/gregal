package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"maps"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"gregal/internal/agent"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Unlike a wind picture, project art is a real workspace file. No public
// link, global tool registration, automatic provider discovery or fallback.
var projectArtSpec = llm.ToolSpec{
	Name:        "local_art",
	Description: "Generate an original image on the configured local image server and create a NEW .png in the project. Give a relative path, shape and an English visual prompt with subject, framing, light, palette and texture. No secrets, private data or interface text. Inspect and use the actual file. Up to four attempts per turn.",
	Parameters: map[string]any{"type": "object", "properties": map[string]any{
		"path":   map[string]any{"type": "string", "description": "New path relative to the project, e.g. assets/dusk.png. Omit the workspace prefix, leading slash and dot directories."},
		"prompt": map[string]any{"type": "string"},
		"cutout": map[string]any{"type": "string", "enum": []string{"green", "magenta"}, "description": "Optional foreground only. Choose a color absent from the subject. Requests an isolated sprite or object and removes the solid background locally for a transparent PNG. Omit for a scene."},
		"shape":  map[string]any{"type": "string", "enum": []string{"square", "landscape", "portrait"}},
	}, "required": []string{"path", "prompt"}},
}

var visualCaptureTools = sync.OnceValue(func() []llm.ToolSpec {
	var capture []llm.ToolSpec
	for _, t := range agent.Specs() {
		if t.Name == "screenshot" || t.Name == "read_image" {
			capture = append(capture, t)
		}
	}
	return capture
})

func (a *projectArt) spec() llm.ToolSpec {
	spec := projectArtSpec
	if a.variations {
		if a.poses.Load() {
			spec.Description += " In this game up to two additional attempts are available only for new cutout poses referencing a cutout generated this turn. Plan different silhouettes for different actions."
		}
		spec.Parameters = maps.Clone(spec.Parameters)
		props := maps.Clone(spec.Parameters["properties"].(map[string]any))
		props["shape"] = map[string]any{"type": "string", "enum": []string{"square", "landscape", "portrait"}, "description": "Match the actual display area. New images are square 1024×1024, landscape 1024×576 or portrait 576×1024. Use square for an approximately square scene on a portrait phone."}
		props["reference"] = map[string]any{"type": "string", "description": "Optional exact path of an image made by local_art earlier this turn, for a related square 512 × 512 variation. Use shape square. For a character pose use the original character cutout as reference. Never use scenery for a pose. No other files."}
		spec.Parameters["properties"] = props
	}
	return spec
}

func visualTools(specs []llm.ToolSpec, art *projectArt) []llm.ToolSpec {
	// Keep the visual loop usable in the small local model profile too.
	// A tool previously loaded on demand may now also be a core tool
	// after a visual follow-up. Some providers reject duplicate names.
	seen := map[string]bool{"image": true, "local_art": true}
	out := slices.DeleteFunc(slices.Clone(specs), func(t llm.ToolSpec) bool {
		if seen[t.Name] {
			return true
		}
		seen[t.Name] = true
		return false
	})
	for _, t := range visualCaptureTools() {
		if !slices.ContainsFunc(out, func(s llm.ToolSpec) bool { return s.Name == t.Name }) {
			out = append(out, t)
		}
	}
	if art != nil {
		out = append(out, art.spec())
	}
	return out
}

type projectArt struct {
	server     *Server
	target     string
	workspace  string
	attempts   atomic.Int32
	poses      atomic.Bool
	variations bool
	references sync.Map // project path to a projectReference from this turn
}

func artServerURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return nil
	}
	return u
}

func localArtURL(raw string) bool {
	u := artServerURL(raw)
	if u == nil {
		return false
	}
	host := u.Hostname()
	ip, _ := netip.ParseAddr(host)
	return (strings.EqualFold(host, "localhost") || ip.IsLoopback() || ip.IsPrivate()) && llm.IsLocalBase(raw)
}

// A named server can also be the user's own Halogen behind HTTPS.
// Require the configured image role, authentication and a local declaration
// or a registered llama.cpp server. Never infer ownership from a DNS prefix.
func projectArtEndpoint(m posterModel) bool {
	p := m.provider
	if p.Local != nil && !*p.Local {
		return false
	}
	if localArtURL(p.BaseURL) {
		return true
	}
	u := artServerURL(p.BaseURL)
	if u == nil || u.Scheme != "https" || !p.HasAPIKey() || !halogenImageModel(m.Model) {
		return false
	}
	return p.Local != nil || (strings.EqualFold(p.Type, llm.ProviderLlamaCpp) && llm.SelfHosted(p.BaseURL) && !llm.IsLocalBase(p.BaseURL))
}

func (s *Server) projectArt(workspace string) *projectArt {
	m := s.posterModelFor("image")
	if workspace == "" || m.Target == "" || !projectArtEndpoint(m) {
		return nil
	}
	return &projectArt{server: s, target: m.Target, workspace: workspace, variations: halogenImageModel(m.Model)}
}

type artRequest struct{ Path, Prompt, Shape, Reference, Cutout string }

func parseArtRequest(workspace, args string) (artRequest, string) {
	var q artRequest
	if json.Unmarshal([]byte(args), &q) != nil || strings.TrimSpace(q.Prompt) == "" || utf8.RuneCountInString(q.Prompt) > 1500 ||
		!slices.Contains([]string{"", "square", "landscape", "portrait"}, q.Shape) {
		return q, "ERROR: provide a prompt up to 1500 characters and shape square, portrait or landscape"
	}
	if !slices.Contains([]string{"", "green", "magenta"}, q.Cutout) {
		return q, "ERROR: choose green or magenta for a cutout, or omit cutout for a scene"
	}
	path := filepath.FromSlash(q.Path)
	if strings.TrimSpace(path) != path || !filepath.IsLocal(path) || path != filepath.Clean(path) || strings.ContainsAny(q.Path, ":\\\r\n\x00") ||
		strings.HasPrefix(q.Path, ".") || strings.Contains(q.Path, "/.") || !strings.EqualFold(filepath.Ext(path), ".png") ||
		!agent.InsideProject(workspace, path) {
		return q, "ERROR: use a new relative .png path under the project"
	}
	q.Path = path
	return q, ""
}

func (a *projectArt) generate(ctx context.Context, args string) (string, []string) {
	if a == nil || a.server == nil || ctx.Err() != nil {
		return "ERROR: local project art unavailable. Use existing assets or draw in code.", nil
	}
	q, problem := parseArtRequest(a.workspace, args)
	if problem != "" {
		return problem, nil
	}
	path := q.Path
	root, err := os.OpenRoot(a.workspace)
	if err != nil {
		return "ERROR: cannot open project", nil
	}
	defer func() { _ = root.Close() }()
	if _, err := root.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return "ERROR: path already exists or is inaccessible, choose a new name", nil
	}
	img, problem := a.render(ctx, q)
	if problem != "" {
		return problem, nil
	}
	var cutoutNote string
	if q.Cutout != "" {
		img, cutoutNote = transparentAsset(img, q.Cutout)
		if img == nil {
			return "ERROR: could not isolate the subject on a solid background. No file was created. Keep usable existing assets or draw the foreground in code.", nil
		}
	}
	if problem = saveProjectPNG(ctx, root, path, img); problem != "" {
		return problem, nil
	}
	tools.Active.RecordCreation(filepath.Join(a.workspace, path))
	msg := fmt.Sprintf("Local artwork saved to %s (%d × %d).", filepath.ToSlash(q.Path), img.Bounds().Dx(), img.Bounds().Dy()) + cutoutNote
	if preview := visualJPEG(img); preview != "" {
		msg += a.rememberReference(q, preview)
		return msg + " Preview attached. Use it now to integrate the file without another read_image." + framingHint(img), []string{preview}
	}
	return msg, nil
}

func (a *projectArt) rememberReference(q artRequest, preview string) string {
	if !a.variations {
		return ""
	}
	data, err := decodeImageB64(strings.TrimPrefix(preview, "data:image/jpeg;base64,"))
	if err != nil {
		return ""
	}
	a.references.Store(filepath.ToSlash(q.Path), projectReference{preview: data, cutout: q.Cutout != ""})
	if q.Cutout == "" {
		return ""
	}
	msg := " For another pose of this subject, use this exact cutout path as reference and shape square. Keep the surroundings out of the pose."
	if a.poses.Load() {
		if left := gameArtAttempts - a.attempts.Load(); left > 0 {
			msg += fmt.Sprintf(" Up to %d further attempts for poses, counting retries. Return to the original character cutout for each. Prioritize a specific physical action over a generic gesture.", left)
		} else {
			msg += " Pose budget used. Map each pose to an appropriate action. Use distinct drawn movement for missing actions."
		}
	}
	return msg
}

func (a *projectArt) render(ctx context.Context, q artRequest) (image.Image, string) {
	// Never read a reference from disk. A renamed or replaced file cannot
	// turn a request for a variation into a file upload.
	var reference projectReference
	if q.Reference != "" {
		data, ok := a.references.Load(q.Reference)
		if !a.variations || !ok || (q.Shape != "" && q.Shape != "square") {
			return nil, "ERROR: variations need shape square and the exact path of a local_art output from this turn"
		}
		reference = data.(projectReference)
	}
	raw, problem := a.requestImage(ctx, q, reference)
	if problem != "" {
		return nil, problem
	}
	img, err := projectRaster(raw)
	if err != nil {
		return nil, "ERROR: local model returned an invalid or oversized image"
	}
	return img, ""
}

// Games may reuse the remaining allowance only for poses of a confirmed
// cutout from this turn. A scene, a missing reference or a fresh image
// still has the original limit. A failed request counts, a rejection
// before contacting the service does not.
const (
	artAttempts     = 4
	gameArtAttempts = artAttempts + 2
)

func (a *projectArt) attemptLimit(q artRequest, ref projectReference) int32 {
	if a.poses.Load() && a.variations && q.Cutout != "" && q.Reference != "" && ref.cutout && len(ref.preview) != 0 {
		return gameArtAttempts
	}
	return artAttempts
}

func (a *projectArt) takeAttempt(limit int32) bool {
	for {
		used := a.attempts.Load()
		if used >= limit {
			return false
		}
		if a.attempts.CompareAndSwap(used, used+1) {
			return true
		}
	}
}

func (a *projectArt) requestImage(ctx context.Context, q artRequest, reference projectReference) ([]byte, string) {
	ctx, cancel := context.WithTimeout(ctx, imageToolTimeout)
	defer cancel()
	limit := a.attemptLimit(q, reference)
	for attempt := 0; ; attempt++ {
		// Recheck before each use, including a retry after a busy response.
		m := a.server.posterModelFor("image")
		if m.Target == "" || m.Target != a.target || !projectArtEndpoint(m) {
			return nil, "ERROR: local image settings have changed. No image was requested."
		}
		if !a.takeAttempt(limit) {
			return nil, "ERROR: local art budget reached. Use the available assets."
		}
		var raw []byte
		var err error
		if reference.preview == nil {
			raw, err = providerImage(ctx, m.provider, m.Model, q.artPrompt(false), q.Shape, false)
		} else {
			raw, err = providerFluxEdit(ctx, m.provider, m.Model, q.artPrompt(reference.cutout), [][]byte{reference.preview}, false)
		}
		if errors.Is(err, errImageTextBusy) && halogenImageModel(m.Model) {
			if attempt > 0 || a.attempts.Load() >= limit {
				return nil, "ERROR: the local image server is still busy. No file was created. Continue with the available assets."
			}
			select {
			case <-ctx.Done():
				return nil, "ERROR: local generation cancelled. No file created."
			case <-time.After(2 * time.Second):
				continue
			}
		}
		if err != nil || ctx.Err() != nil {
			return nil, "ERROR: local generation failed. No file created. Use existing assets or draw in code."
		}
		return raw, ""
	}
}

func saveProjectPNG(ctx context.Context, root *os.Root, path string, img image.Image) string {
	var clean bytes.Buffer
	if png.Encode(&clean, img) != nil || clean.Len() > tools.MaxImageBytes || ctx.Err() != nil {
		return "ERROR: unable to encode project image within size limit"
	}
	if root.MkdirAll(filepath.Dir(path), 0755) != nil {
		return "ERROR: project folder inaccessible"
	}
	f, err := root.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return "ERROR: could not create a new asset"
	}
	_, err = f.Write(clean.Bytes())
	if closeErr := f.Close(); err != nil || closeErr != nil {
		_ = root.Remove(path)
		return "ERROR: could not finish writing the asset"
	}
	return ""
}
