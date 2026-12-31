package tools

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Captura d'una pàgina web d'una sola crida (screenshot target "page"): un
// fitxer HTML del projecte o un servidor local, en un Chrome/Edge sense
// finestra i amb perfil d'un sol ús, a l'amplada que es demani. Hi va
// enganxat el que un humà veuria de seguida: si res desborda en horitzontal
// i els errors de la consola.
//
// Abans, sense l'eina browser (torns sense ningú davant: -p, avaluacions,
// encàrrecs), la porta visual demanava una captura i el model se la feia a
// mà: Chrome amb --screenshot, scripts de CDP, servidors http... Una tasca
// de web de 4 passos en va fer 33.

// pageHost: només llocs d'aquesta màquina. Una web de fora és feina de
// l'eina browser, que en demana permís per lloc.
func pageHost(u *url.URL) bool {
	h := strings.ToLower(u.Hostname())
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// PageShotWidths: si no se'n diu cap, mòbil i escriptori (on es trenquen
// les webs és a l'amplada que no s'ha mirat).
var PageShotWidths = []int{390, 1280}

// launchPageChrome engega el navegador sense finestra amb un perfil
// temporal. Variable perquè els tests no n'engeguin cap de debò.
var launchPageChrome = func() (*Browser, func(), error) {
	exe := BrowserExecutable()
	if exe == "" {
		return nil, nil, errors.New("no trobo Chrome ni Edge per fer la captura (defineix GREGAL_BROWSER amb la ruta de l'executable)")
	}
	dir, err := os.MkdirTemp("", "gregal-pagina-")
	if err != nil {
		return nil, nil, err
	}
	oc, err := startOwnerChrome(exe, dir, true)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, nil, err
	}
	b := &Browser{refs: map[int]string{}, mode: BrowserModeHeadless, port: oc.port}
	var un sync.Once
	tanca := func() {
		un.Do(func() {
			if b.t != nil {
				b.t.Close()
			}
			oc.kill()
			// Windows allibera els fitxers del perfil una mica després.
			for i := 0; i < 10 && os.RemoveAll(dir) != nil; i++ {
				time.Sleep(100 * time.Millisecond)
			}
		})
	}
	if err := b.esperaCDP(); err != nil {
		tanca()
		return nil, nil, err
	}
	if err := b.connectaWS(""); err != nil {
		tanca()
		return nil, nil, err
	}
	return b, tanca, nil
}

// pageTarget torna la URL a obrir. Un fitxer (o una carpeta amb index.html)
// se serveix per http des de la seva carpeta, perquè els camins relatius,
// els mòduls i fetch funcionin com al web de debò; atura tanca el servidor.
func pageTarget(a ScreenshotArgs) (string, func(), error) {
	if u := strings.TrimSpace(a.URL); u != "" {
		pu, err := url.Parse(u)
		if err != nil || (pu.Scheme != "http" && pu.Scheme != "https") {
			return "", nil, fmt.Errorf("url: cal una URL http(s) completa (http://localhost:3000)")
		}
		if !pageHost(pu) {
			return "", nil, fmt.Errorf("url: target page només obre llocs d'aquesta màquina (localhost); per a %s fes servir l'eina browser", pu.Host)
		}
		return pu.String(), func() {}, nil
	}
	p := strings.TrimSpace(a.Path)
	if p == "" {
		return "", nil, errors.New("target page: digues path (un .html del projecte) o url (http://localhost:…)")
	}
	fi, err := os.Stat(p)
	if err != nil {
		return "", nil, err
	}
	dir, file := filepath.Dir(p), filepath.Base(p)
	if fi.IsDir() {
		dir, file = p, "index.html"
		if _, err := os.Stat(filepath.Join(dir, file)); err != nil {
			return "", nil, fmt.Errorf("%s és una carpeta sense index.html: digues quin fitxer", p)
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: http.FileServer(http.Dir(dir)), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(l) }()
	return "http://" + l.Addr().String() + "/" + url.PathEscape(file), func() { _ = srv.Close() }, nil
}

// ScreenshotPage fa les captures de la pàgina i torna les imatges (data URL)
// i el text que les acompanya.
func ScreenshotPage(ctx context.Context, a ScreenshotArgs) (string, []string, error) {
	// The OS may assign our temporary file server a port Chrome refuses.
	// Never change an explicit URL or relax the browser's port policy.
	for attempt := 1; ; attempt++ {
		out, imgs, err := screenshotPageOnce(ctx, a)
		if attempt == 3 || a.URL != "" || ctx.Err() != nil || !errors.Is(err, pageLoadError("net::ERR_UNSAFE_PORT")) {
			return out, imgs, err
		}
	}
}

func screenshotPageOnce(ctx context.Context, a ScreenshotArgs) (string, []string, error) {
	target, atura, err := pageTarget(a)
	if err != nil {
		return "", nil, err
	}
	defer atura()
	widths := PageShotWidths
	if a.Width > 0 {
		widths = []int{a.Width}
	}
	b, tanca, err := launchPageChrome()
	if err != nil {
		return "", nil, err
	}
	defer tanca()
	fet := make(chan struct{})
	defer close(fet)
	go func() {
		// Cancel·lar el torn tanca el navegador: les crides CDP pendents fallen.
		select {
		case <-ctx.Done():
			tanca()
		case <-fet:
		}
	}()
	// Apps can choose their controls and canvas at startup. Resizing only
	// for the screenshot exercises the desktop path on a phone-sized image.
	w, h, mobile := viewportSize(float64(widths[0]), float64(a.Height))
	if err := b.emulateViewport(w, h, mobile); err != nil {
		return "", nil, err
	}
	probe := IsPageTest(target)
	if probe {
		_, _ = b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": pageTestCounters})
	}
	if err := b.Navigate(target); err != nil {
		return "", nil, fmt.Errorf("no s'ha pogut obrir %s: %w", target, err)
	}
	if err := waitForShot(ctx, a.WaitMS); err != nil {
		return "", nil, err
	}
	if probe {
		if err := b.waitForPageTest(ctx); err != nil {
			return "", nil, err
		}
	}
	return pageReport(b, a, target, widths)
}

func (b *Browser) waitForPageTest(ctx context.Context) error {
	// The HTML load event often precedes the final assertion.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		title, err := b.evalString("document.title")
		if err != nil || !pageTestPending.MatchString(strings.TrimSpace(title)) {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return ctx.Err()
}

// A local dev server can redirect after navigation or a responsive resize.
// Recheck the top-level document before and after each screenshot so the
// local page tool never publishes a remote view as project evidence.
func (b *Browser) localPageDocument() bool {
	raw, err := b.evalString("location.href")
	if err != nil {
		return false
	}
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && pageHost(u)
}

// pageReport fa les captures d'una pàgina ja oberta i hi enganxa el que es veu
// de seguida: el títol, el viewport, els desbordaments i la consola.
func pageReport(b *Browser, a ScreenshotArgs, target string, widths []int) (string, []string, error) {
	var out strings.Builder
	// A file gets a private temporary origin for this capture only.
	// Advertising it invites a doomed browser.open after the server exits.
	if strings.TrimSpace(a.URL) == "" {
		fmt.Fprintf(&out, "page %s (temporary file preview, server closes after capture)", a.Path)
	} else {
		fmt.Fprintf(&out, "page %s", target)
	}
	// The page can finish loading (and change its title) during layout.
	changed := errors.New("target page: no s’ha pogut confirmar que la pàgina encara sigui local. Fes servir browser per a un lloc extern")
	var captures strings.Builder
	var imgs []string
	for i, width := range widths {
		w, h, mobile := viewportSize(float64(width), float64(a.Height))
		if i > 0 {
			// A resize of the original page, without replaying a navigation.
			if err := b.emulateViewport(w, h, mobile); err != nil {
				return "", nil, err
			}
		}
		if !b.localPageDocument() {
			return "", nil, changed
		}
		img, note, err := b.captureViewport(w, h, mobile, -1)
		if err != nil {
			return "", nil, err
		}
		if !b.localPageDocument() {
			return "", nil, changed
		}
		imgs = append(imgs, img)
		captures.WriteString("\n- capture" + strings.TrimSuffix(note, " · the browser is back to its normal size; do not click x/y from this image"))
	}
	title, _ := b.evalString("document.title")
	if t := strings.TrimSpace(title); t != "" {
		fmt.Fprintf(&out, " · title «%s»", t)
	}
	if IsPageTest(target) {
		out.WriteString(b.pageTestReport(strings.TrimSpace(title)))
		if len(widths) > 1 {
			out.WriteString("\n- One page load. Later widths are resizes of the same run, not separate test runs.")
		}
	}
	if v, err := b.evalString(`String(!!document.querySelector('meta[name="viewport"]'))`); err == nil && v == "false" {
		out.WriteString("\n- no <meta name=\"viewport\">: phones lay it out as a 980 px desktop page shrunk to fit, so text is tiny; " +
			"add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"> if it should work on a phone")
	}
	out.WriteString(captures.String())
	out.WriteString(b.pageResourceReport())
	if c, err := b.Console(true); err == nil {
		if strings.HasPrefix(c, "No console messages") {
			out.WriteString("\n- main frame console: no errors or warnings")
		} else {
			out.WriteString("\n- main frame console errors and warnings:\n" + c)
		}
	}
	out.WriteString("\nThe images are attached in that order.")
	return pagePreviewReport(a, target, out.String()), imgs, nil
}

// Preserve resource paths in console errors and reports. The user may
// supply a running server instead, in which case its URL stays intact.
func pagePreviewReport(a ScreenshotArgs, target, report string) string {
	if strings.TrimSpace(a.URL) != "" {
		return report
	}
	u, err := url.Parse(target)
	if err != nil || u.Host == "" || !pageHost(u) {
		return report
	}
	return strings.ReplaceAll(report, u.Scheme+"://"+u.Host+"/", "./")
}
