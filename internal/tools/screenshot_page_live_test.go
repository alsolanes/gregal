//go:build live

// Prova de debò: engega Chrome/Edge. go test -tags live ./internal/tools -run ScreenshotPageDeDebo
package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScreenshotPageDeDebo(t *testing.T) {
	dir := t.TempDir()
	html := `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><title>Prova</title><style>.ample{width:900px;background:red}</style><div class="ample">hola</div><script src="app.js"></script>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "app.js"), []byte(`console.error("trencat"); noExisteix();`), 0o644)
	out, imgs, err := ScreenshotPage(context.Background(), ScreenshotArgs{Target: "page", Path: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(out)
	if len(imgs) != 2 || !strings.Contains(out, "OVERFLOW") || strings.Contains(out, "no <meta") || !strings.Contains(out, "trencat") || !strings.Contains(out, "noExisteix") {
		t.Fatalf("%d imatges, sortida:\n%s", len(imgs), out)
	}
}

func TestScreenshotPageAsyncLandscape(t *testing.T) {
	dir := t.TempDir()
	html := `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><title>Loading</title>
	<div style="overflow:auto;height:64px"><div style="height:120px"></div><button>Start</button></div>
	<script>
	const startedOnPhone = innerWidth === 844 && innerHeight === 390 && navigator.maxTouchPoints > 0
	setTimeout(() => {
		if (startedOnPhone && innerWidth === 844 && innerHeight === 390) document.title = 'Ready 844'
	}, 600)
	</script>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o600); err != nil {
		t.Fatal(err)
	}
	out, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir, Width: 844, Height: 390, WaitMS: 950})
	if err != nil || len(imgs) != 1 || !strings.Contains(out, "Ready 844") || !strings.Contains(out, "844 px wide × 390 px high (phone emulation)") || !strings.Contains(out, "controls outside panel view: 1") {
		t.Fatalf("%v: %s (%d images)", err, out, len(imgs))
	}
}

func TestScreenshotPageSelfTestActivity(t *testing.T) {
	dir := t.TempDir()
	html := `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><title>Provant el joc…</title>
	<iframe srcdoc="<button>Secret text</button><input value=secret>"></iframe>
	<script>
	addEventListener('load',()=>setTimeout(async ()=>{
		const d=frames[0].document
		await frames[0].fetch('/secret.glb?signature=secret')
		frames[0].console.warn('private frame text')
		const b=d.querySelector('button')
		b.click()
		b.click()
		d.querySelector('input').dispatchEvent(new Event('input',{bubbles:true}))
		document.title = 'PASS · Final'
	}, 1075))
	</script>`
	p := filepath.Join(dir, "creator_test.html")
	if err := os.WriteFile(p, []byte(html), 0600); err != nil {
		t.Fatal(err)
	}
	out, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: p, Width: 390})
	if err != nil || len(imgs) != 1 || !strings.Contains(out, "PASS · Final") || !strings.Contains(out, "Distinct controls clicked: 1, clicks: 2 (2 scripted), input events: 1") || strings.Contains(out, "secret") {
		t.Fatalf("bad test receipt: %v %s", err, out)
	}
	if !strings.Contains(out, PageAssetFailure+"GLB 404") || !strings.Contains(out, "Same-origin frame console: errors 0, warnings 1") || strings.Contains(out, "private frame text") {
		t.Fatal(out)
	}
}

func TestScreenshotPageBlockedPort(t *testing.T) {
	const target = "http://127.0.0.1:1723/test.html"
	out, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", URL: target, Width: 390})
	if err == nil || !strings.Contains(err.Error(), "ERR_UNSAFE_PORT") || len(imgs) != 0 || out != "" {
		t.Fatalf("browser network error counted as a real capture: %q, %d images, %v", out, len(imgs), err)
	}
}
