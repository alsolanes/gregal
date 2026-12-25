package tools

import "testing"

func TestOnlyOwnPreviewSkipsEffectApproval(t *testing.T) {
	const scope, own = "own-preview", "http://127.0.0.1:4001/site/abc/"
	defer ForgetBrowserSites(scope)
	forget := AllowOwnPreview(own)
	click := browserArgs{"action": "click", "target": "Elimina"}
	asks := func(b *Browser, chrome bool, args browserArgs) bool {
		d, _, force, _ := checkBrowserAction(browserSiteScope{session: scope, chrome: chrome}, b, b.host(), args, false)
		return d == "ask" && force
	}
	page := func(url string) *Browser { return &Browser{lastURL: url} }
	for _, args := range []browserArgs{click, {"action": "click", "target": "Llista de la compra"}, {"action": "dialog", "accept": true}} {
		if asks(page(own+"index.html"), false, args) {
			t.Errorf("own preview asked for %v", args)
		}
	}
	for name, b := range map[string]*Browser{
		"another program":       page("http://127.0.0.1:4002/site/abc/"),
		"same port, other path": page("http://127.0.0.1:4001/admin"),
		"internet":              page("https://example.org/site/abc/"),
		"unknown page":          page(""),
		"moved since last read": {lastURL: own, ax: &axState{url: "http://127.0.0.1:4002/"}},
	} {
		if !asks(b, false, click) {
			t.Errorf("%s: deleted without asking", name)
		}
	}
	signed := page(own)
	signed.mode = BrowserModeChrome
	if !asks(signed, true, click) {
		t.Error("the user's Chrome did not ask")
	}
	leaves := browserArgs{"action": "batch", "steps": []any{
		map[string]any{"action": "open", "url": "http://127.0.0.1:4002/"}, map[string]any(click)}}
	if !asks(page(own), false, leaves) {
		t.Error("a batch that leaves the preview did not ask")
	}
	if d, _, _, _ := checkBrowserAction(browserSiteScope{session: scope}, page(own), "127.0.0.1", browserArgs{"action": "click", "target": "Confirma la transferència"}, false); d != "deny" {
		t.Error("a personal control is no longer the user's")
	}
	forget()
	if !asks(page(own), false, click) {
		t.Error("the permission outlived the preview")
	}
}
