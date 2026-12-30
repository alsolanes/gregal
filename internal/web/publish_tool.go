package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"gregal/internal/agent"
)

// Eina `publish`: el vent (o l'agent) publica la carpeta d'una web o d'un
// joc estàtic amb el mateix sistema que el botó de publicar (share_site.go)
// i torna l'enllaç /share/<id>/. Tornar a publicar la mateixa carpeta
// actualitza el mateix enllaç (shareMeta.Source), així la persona no rep
// un enllaç nou a cada canvi.

func (s *Server) runPublishTool(ctx context.Context, workspace, argsJSON string) (string, error) {
	var a struct {
		Dir        string `json:"dir"`
		Title      string `json:"title"`
		Name       string `json:"name"`
		Visibility string `json:"visibility"`
		Preview    bool   `json:"preview"`
	}
	if err := json.Unmarshal([]byte(agent.ResolveArgs(workspace, argsJSON)), &a); err != nil {
		return "", errors.New("unreadable arguments")
	}
	dir := strings.TrimSpace(a.Dir)
	if dir == "" {
		dir = workspace
	}
	if dir == "" {
		return "", errors.New("dir is required: the folder with index.html")
	}
	if name := strings.ToLower(strings.TrimSpace(a.Name)); name != "" {
		return s.runPublishNamed(ctx, dir, name, strings.ToLower(strings.TrimSpace(a.Visibility)), a.Title, a.Preview)
	}
	// Per defecte, a la carpeta del domini amb el nom de la carpeta del projecte (webs_share_path.go). Cal
	// que el servidor sàpiga la seva adreça per comprovar-la; si no, l'enllaç aleatori d'abans.
	vis := strings.ToLower(strings.TrimSpace(a.Visibility))
	if vis == "" {
		vis = webPublic
	}
	abs, _ := s.resolveToolPath(dir)
	if name := webNameFromDir(abs); name != "" && s.canPublish() && s.webCheckURL(name, vis, linkBaseOf(ctx)) != "" {
		if other := s.webOtherFolder(name, dir); other != "" {
			return "", fmt.Errorf("the name %q is already the site of another folder (%s): call publish again with a different name", name, other)
		}
		out, err := s.runPublishNamed(ctx, dir, name, vis, a.Title, a.Preview)
		if err != nil {
			return "", err
		}
		return out + s.publishLiveHint(ctx, dir), nil
	}
	if vis == webLAN || vis == webPrivate || a.Preview {
		return "", errors.New("cannot publish with the requested visibility here. Use a valid site name on a configured server. No public copy was created")
	}
	m, err := s.publishDir(dir, a.Title)
	if err != nil {
		return "", err
	}
	link := absLink(linkBaseOf(ctx), "/share/"+m.ID+"/")
	live := s.publishLiveHint(ctx, dir)
	if loopbackURL(link) {
		return fmt.Sprintf("Published %q (%d files).\nLink: %s\n%s%s", m.Title, m.Files, link, localLinkGuidance, live), nil
	}
	if publicBase() == "" && linkIsPrivate(link) {
		// Sense adreça pública (GREGAL_PUBLIC_URL), l'enllaç és el de casa:
		// el vent ho ha de dir, no prometre que s'obre a tot arreu.
		return fmt.Sprintf("Published %q (%d files, %d KB).\nLink: %s\nIt only opens on the same network as the server (home Wi-Fi or the VPN): this server has no public address yet. Tell the user that plainly; to open it from anywhere the server needs a public URL (a Cloudflare tunnel, in Webs i apps).\nFolder: %s\nPublishing this folder again updates the same link.%s", m.Title, m.Files, (m.Bytes+1023)/1024, link, dir, live), nil
	}
	return fmt.Sprintf("Published %q (%d files, %d KB).\nPublic link (opens on any device, also the phone): %s\nFolder: %s\nPublishing this folder again updates the same link.%s", m.Title, m.Files, (m.Bytes+1023)/1024, link, dir, live), nil
}

// publishDir publica (o republica) una carpeta com a web.
func (s *Server) publishDir(dir, title string) (shareMeta, error) {
	files, err := s.siteFilesFromDir(dir)
	if err != nil {
		return shareMeta{}, err
	}
	abs, err := s.resolveToolPath(dir)
	if err != nil {
		return shareMeta{}, err
	}
	abs = filepath.Clean(abs)
	owner := s.usuari()
	now := time.Now().UTC()
	m := shareMeta{Kind: "site", Owner: owner, Created: now}
	n := 0
	for _, x := range listShares(owner) {
		if x.Kind != "site" {
			continue
		}
		n++
		if x.Source != "" && strings.EqualFold(filepath.Clean(x.Source), abs) && !siteExpired(x) {
			m = x
		}
	}
	if m.ID == "" {
		if n >= siteMaxPerOwner {
			return shareMeta{}, fmt.Errorf("at most %d published sites: unpublish one first", siteMaxPerOwner)
		}
		if m.ID, err = newShareID(); err != nil {
			return shareMeta{}, err
		}
	}
	title = strings.TrimSpace(title)
	if len([]rune(title)) > 200 {
		title = string([]rune(title)[:200])
	}
	if title != "" {
		m.Title = title
	}
	if m.Title == "" {
		m.Title = filepath.Base(abs)
	}
	m.Source = abs
	m.Updated = &now
	m.Files, m.Bytes = len(files), 0
	for _, f := range files {
		m.Bytes += len(f.data)
	}
	if err := writeSite(m, files); err != nil {
		return shareMeta{}, err
	}
	return m, nil
}

// runPublishNamed publica una carpeta com a web amb nom (webs.go). El
// primer «public» d'un nom nou només passa si la persona l'ha confirmat
// (decisió del fil, plan.go): sense confirmació queda privada.
func (s *Server) runPublishNamed(ctx context.Context, dir, name, vis, title string, preview bool) (string, error) {
	if err := validWebName(name); err != nil {
		return "", err
	}
	if !s.canPublish() {
		return "", errWebCannot
	}
	active := getWeb(name)
	if active != nil && active.Owner != s.remindOwner() {
		return "", fmt.Errorf("the name %q is taken by another account: choose another name", name)
	}
	files, err := s.siteFilesFromDir(dir)
	if err != nil {
		return "", err
	}
	if !preview && active != nil && siteEditForTask(windEncarrecOf(ctx)) != nil && sameActiveSite(active, files) {
		return "", errors.New("not republished: the files are identical to the live version. Check the original request against the source. Never make a cosmetic change just to publish")
	}
	src, _ := s.resolveToolPath(dir)
	publicOK := false
	if vis == webPublic {
		w := getWeb(name)
		publicOK = (w != nil && w.PublicConfirmed) || consumeWebPublic(s.remindOwner(), name)
	}
	res, err := s.webPublish(webPublishOpts{Name: name, Visibility: vis, Title: strings.TrimSpace(title), Source: src,
		Stage: preview, Base: linkBaseOf(ctx), PublicOK: publicOK}, files)
	if err != nil {
		return "", err
	}
	// A real publication or private draft identifies its originating conversation.
	// Keep an explicit link when the same thread works on another site.
	if spot := windParkOf(ctx); spot != nil && isWindSessionOf(spot.wind, spot.thread) && (preview || (res.Check != nil && res.Check.OK)) {
		_ = s.writeThreadProject(spot.thread, "named:"+name, true)
	}
	out := s.webReceipt(res)
	urls := s.webURLs(res.Site, linkBaseOf(ctx))
	if preview {
		return out + "\nPrivate preview (owner only): " + urls["previewUrl"] +
			"\nGive the owner this in-app Markdown link in their language: [Open preview](" + urls["previewPath"] + "). They can also open it in Webs. " +
			"If they ask how to open it, use this link. Do not republish or change visibility unless they request it.", nil
	}
	if res.Check != nil && !res.Check.OK {
		return "", errors.New(out + "\nFix the problems and publish again. Nothing changed for visitors.")
	}
	out += "\nLink: " + urls["url"]
	if res.Site.Visibility == webPrivate {
		out += "\nPrivate. Use [Open website](" + urls["path"] + ") in chat, in the owner's language. Do not share or change visibility unless requested."
	}
	if loopbackURL(urls["url"]) {
		out += "\n" + localLinkGuidance
	}
	if res.Held {
		out += "\nIt was published PRIVATE: making a name public the first time needs the user's confirmation. Ask them; they can also switch it to public from the Webs list."
	}
	return out, nil
}

// linkIsPrivate: l'enllaç només s'obre des de casa (IP privada, de bucle,
// de Tailscale/CGNAT, o un nom sense domini com «gregal» o «pc.local»).
func linkIsPrivate(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Hostname() == "" {
		return false // relatiu: el client hi posa la seva adreça
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
			return true
		}
		_, cgnat, _ := net.ParseCIDR("100.64.0.0/10")
		return cgnat.Contains(ip)
	}
	h := strings.ToLower(host)
	return !strings.Contains(h, ".") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".lan") || strings.HasSuffix(h, ".home") || strings.HasSuffix(h, ".internal")
}

// livePreviewPath és el camí de la previsualització en directe (preview.go)
// d'una carpeta publicada, si és dins d'una de les carpetes previsualitzades.
// Publicar fa una còpia: el vent comprovava cada arreglament publicant de nou
// (quatre publish en una web); la còpia en directe no ho necessita.
func (s *Server) livePreviewPath(dir string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	for _, root := range s.previewRoots() {
		rootAbs, err := filepath.Abs(root.Dir)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(rootAbs, abs)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			continue
		}
		if root.Slug == "projectes" {
			return "project:" + filepath.ToSlash(rel) + "/index.html"
		}
	}
	return ""
}

// webOtherFolder: si la web name ja és teva però es va publicar d'una altra carpeta, quina; "" si no.
// Un nom tret de la carpeta no pot trepitjar la web d'una altra carpeta que es digui igual.
func (s *Server) webOtherFolder(name, dir string) string {
	w := getWeb(name)
	if w == nil || w.Owner != s.remindOwner() || len(w.Versions) == 0 {
		return ""
	}
	prev := w.Versions[len(w.Versions)-1].Source
	abs, err := s.resolveToolPath(dir)
	if prev == "" || err != nil || filepath.Clean(prev) == filepath.Clean(abs) {
		return ""
	}
	return prev
}

// publishLiveHint és el que es diu després de publicar: on veure els canvis en directe sense tornar a
// publicar, i on queda el que la web desa (stored_page.go).
const localLinkGuidance = "This exact link is loopback only. Tell the user it opens on the server computer or via an existing forwarded port. Even on the same Wi-Fi another device cannot use this link. Do not claim wider access or open a tunnel."

func (s *Server) publishLiveHint(_ context.Context, dir string) string {
	live := "\nOn the published link what the page saves in localStorage stays on each visitor's device and browser; it is not shared between people. Pages run sandboxed inside a frame there: check saving on the project's own files."
	if u := s.livePreviewPath(dir); u != "" {
		live = "\nTo check a fix, open the live copy with the Vents browser instead of publishing again: " + u + " (internal tool only, never share this address)." + live
	}
	return live
}
