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
	if !strings.HasPrefix(out, "page "+dir) || strings.Contains(out, "http://127.0.0.1:") || !strings.Contains(out, "server closes") {
		t.Fatal("temporary URL advertised after close")
	}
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

func TestScreenshotPageResponsiveTextAndCrop(t *testing.T) {
	dir := t.TempDir()
	const html = `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1">
 <style>body{margin:0}img{width:100%;height:100vh;object-fit:cover;position:absolute;inset:0;z-index:-1}
 @media(max-width:600px){br{display:none}}</style>
 <img src="scene.svg"><h2>ExampleOne<br>ExampleTwo</h2><p>Space <br>after</p>
 <p>Also<br> fine</p><p hidden>Skip<br>this</p><p contenteditable>Private<br>editable</p>
 <aside style="position:absolute;inset:66% 0 0;background:rgba(0,0,20,.93)"></aside>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0600); err != nil {
		t.Fatal(err)
	}
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="1600" height="900"><rect width="100%" height="100%" fill="navy"/></svg>`
	if err := os.WriteFile(filepath.Join(dir, "scene.svg"), []byte(svg), 0600); err != nil {
		t.Fatal(err)
	}
	out, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir})
	if err != nil {
		t.Fatal(err)
	}
	phone, wide, ok := strings.Cut(out, "1280 px wide")
	if len(imgs) != 2 || !ok || !strings.Contains(phone, "1 hidden line break") || !strings.Contains(phone, "26% of its source width") || !strings.Contains(phone, "lower third") || strings.Contains(wide, "lower third") || strings.Contains(wide, "hidden line break") || strings.Contains(wide, "of its source") || strings.Contains(out, "ExampleOne") || strings.Contains(out, "Private") {
		t.Fatal(out)
	}
}

func TestScreenshotPageReportsOnlyExposedItems(t *testing.T) {
	dir := t.TempDir()
	const body = `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1">
 <style>body{margin:0}article,li{height:80px}main{padding-top:120px}aside{position:fixed;top:200px;height:80px;width:100%;background:#fff;z-index:4}</style>
 <main><article>PRIVATE_PRODUCT_NAME</article><article>obscured</article><article hidden>hidden</article>
 <section style="opacity:0"><article>hidden by parent</article></section>
 <article><span>another</span><article>nested</article></article>
 <nav><ul><li>navigation</li></ul></nav>
 <div style="height:1100px"></div><article>later</article></main><aside>fixed</aside>`
	if e := os.WriteFile(filepath.Join(dir, "index.html"), []byte(body), 0600); e != nil {
		t.Fatal(e)
	}
	out, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir, Width: 390, Height: 844})
	if err != nil || len(imgs) != 1 || !strings.Contains(out, "2 article/list item box(es)") || !strings.Contains(out, "y=120 CSS px") || strings.Contains(out, "PRIVATE_PRODUCT_NAME") {
		t.Fatal(out, err)
	}
}

func TestScreenshotPageOpenPanelMeasuresControls(t *testing.T) {
	dir := t.TempDir()
	const body = `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1">
 <style>body{margin:0}form{width:calc(100% - 40px);margin:0 20px;position:relative}
 [role=dialog]{position:absolute;top:80px;left:20px;width:280px;height:200px;background:white}
 button{position:absolute;top:10px;width:68px;height:40px}
 aside{position:absolute;top:90px;left:140px;width:70px;height:60px;background:#888}</style>
 <form><input value="underneath"><section role=dialog>
 <button style="left:0">PRIVATE_OPTION</button><button style="left:100px">second</button>
 <button disabled style="left:192px">disabled</button></section>
 <div role=dialog hidden><button>hidden</button></div></form><aside></aside>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	for w, expect := range map[int]string{390: "within the form width", 320: "20 px beyond the form"} {
		out, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir, Width: w, Height: 844})
		if err != nil || len(imgs) != 1 || !strings.Contains(out, "open dialog x=40..320") || !strings.Contains(out, expect) || !strings.Contains(out, "1/2 sampled") || strings.Contains(out, "PRIVATE_OPTION") {
			t.Fatalf("%d: %s %v", w, out, err)
		}
	}
}

func TestScreenshotPageStackedFieldSpacing(t *testing.T) {
	dir := t.TempDir()
	const body = `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1">
 <style>body{margin:0}section,div{display:flex}div{flex:1 1 190px;flex-direction:column}input,select{width:100%;height:40px;box-sizing:border-box}
 label{height:20px}@media (max-width:700px){section{flex-direction:column}}%s</style>
 <section><div><label>Name</label><input value="PRIVATE_SAMPLE"></div>
 <div><label>Group</label><select><option>PRIVATE_OPTION</option></select></div></section>`
	for _, tc := range []struct {
		width    int
		css      string
		measured bool
	}{
		{390, "", true},
		{1280, "", false},
		{320, "div{flex-basis:auto}", false},
		{390, "div+div{visibility:hidden}", false},
		{390, "div+div::after{content:'Helper text';display:block;height:120px}", false},
		{390, "section{display:block}", false},
		{390, "div{flex-basis:110px}", false},
	} {
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(strings.Replace(body, "%s", tc.css, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		s, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir, Width: tc.width, Height: 844})
		if err != nil || len(imgs) != 1 || strings.Contains(s, "PRIVATE_") || strings.Contains(s, "flex-basis") != tc.measured {
			t.Fatal(tc, s, err)
		}
		if tc.measured && !strings.Contains(s, "130 CSS px") {
			t.Error(s)
		}
	}
}

func TestScreenshotPageCoverFraming(t *testing.T) {
	dir := t.TempDir()
	const body = `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1">
 <style>body{margin:0}img{width:100%;height:500px;object-fit:cover;display:block}
 aside{position:absolute;left:62%;top:20%;width:30%;height:60%;background:rgba(15,35,86,.86)}%s</style>
 <img alt="PRIVATE_SAMPLE" src="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='1000' height='500'%3E%3Crect width='1000' height='500' fill='blue'/%3E%3C/svg%3E">
 <aside><input value=PRIVATE_INPUT></aside>`
	for _, tc := range []struct {
		width     int
		css, want string
	}{
		{1000, "", "sampled over x=62–92% y=20–80%"},
		{1000, "aside{opacity:.5}", ""},
		{1000, "aside{pointer-events:none}", ""},
		{1000, "img{transform:rotate(180deg)}", ""},
		{1000, "img{transform:translateX(-25%) scale(1.5)}", "sampled over x=75–95% y=30–70%"},
		{1000, "body{transform:scaleX(-1)}", ""},
		{400, "aside{display:none} img{object-position:70% 50%}", "x=42–82% y=0–100%"},
		{400, "aside{display:none} img{object-position:right center}", "x=60–100% y=0–100%"},
		{400, "img{object-position:2px 50%}", ""},
		{400, "img{padding-left:12px}", ""},
	} {
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(strings.Replace(body, "%s", tc.css, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		s, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir, Width: tc.width, Height: 500})
		if err != nil || len(imgs) != 1 || strings.Contains(s, "PRIVATE_") || (tc.want == "" && strings.Contains(s, "original source in viewport")) || !strings.Contains(s, tc.want) {
			t.Fatalf("css=%s want=%q err=%v got=%s", tc.css, tc.want, err, s)
		}
	}
}

func TestScreenshotPageMobileControlHints(t *testing.T) {
	dir := t.TempDir()
	const body = `<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1">
 <style>body{margin:0}label{display:block;width:60px;height:20px;margin-left:260px}input,select{display:block;height:19px;width:100px;box-sizing:border-box}%s</style>
 <label for=a>Group</label><select id=a><option>PRIVATE_CONTENT</option></select>
 <input value="PRIVATE_TEXT"></input><input hidden type=radio><button disabled>x</button>`
	for _, tc := range []struct {
		width           int
		css             string
		small, detached bool
	}{
		{390, "", true, true},
		{1440, "", false, false},
		{390, "label{margin-left:0}", true, false},
		{390, "select,input{height:44px}", false, true},
		{390, "label{height:1px;clip-path:inset(50%)}", true, false},
		{390, "label,select{visibility:hidden}", false, false},
		{390, "select,input{opacity:0}", false, false},
		{390, "body::after{content:'';position:fixed;inset:0;background:white}", false, false},
	} {
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(strings.Replace(body, "%s", tc.css, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		s, imgs, err := ScreenshotPage(t.Context(), ScreenshotArgs{Target: "page", Path: dir, Width: tc.width, Height: 844})
		if err != nil || len(imgs) != 1 || strings.Contains(s, "PRIVATE_") || strings.Contains(s, "smallest 19 px") != tc.small || strings.Contains(s, "keep each pair together") != tc.detached {
			t.Fatalf("css=%s width=%d err=%v got=%s", tc.css, tc.width, err, s)
		}
	}
}
