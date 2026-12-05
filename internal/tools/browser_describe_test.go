package tools

import (
	"strings"
	"testing"
)

// testSessionBrowser registra un navegador de sessió amb una lectura
// d'accessibilitat a la memòria (sense Chrome).
func testSessionBrowser(t *testing.T, scope, url string, refs map[int]axRef) {
	t.Helper()
	b := &Browser{ax: &axState{active: true, refs: refs, url: url}}
	browserMu.Lock()
	browserSessions[scope] = b
	browserMu.Unlock()
	t.Cleanup(func() {
		browserMu.Lock()
		delete(browserSessions, scope)
		browserMu.Unlock()
	})
}

func TestBrowserCallTextRefs(t *testing.T) {
	testSessionBrowser(t, "describe-test", "https://exemple.com/botiga?q=1", map[int]axRef{
		142: {role: "button", name: "Accepta les galetes"},
		7:   {role: "searchbox", name: "Cerca"},
		9:   {role: "combobox", name: "País"},
		11:  {role: "button", name: ""},
	})
	cases := []struct {
		args map[string]any
		en   bool
		want string
	}{
		{map[string]any{"action": "click", "target": "e142"}, false, "Clic a «Accepta les galetes» (botó) a exemple.com"},
		{map[string]any{"action": "click", "ref": "e142"}, true, "Click «Accepta les galetes» (button) on exemple.com"},
		{map[string]any{"action": "click", "target": "e999"}, false, "Clic a un element desconegut de exemple.com"},
		{map[string]any{"action": "click", "target": "e11"}, false, "Clic a un botó sense nom a exemple.com"},
		{map[string]any{"action": "type", "target": "e7", "text": "auriculars", "enter": true}, false, "Escriure «auriculars» a «Cerca» (quadre de cerca) a exemple.com i prémer Enter"},
		{map[string]any{"action": "type", "target": "e8", "text": "auriculars"}, false, "Escriure «auriculars» a un element desconegut de exemple.com"},
		{map[string]any{"action": "select", "target": "e9", "option": "Andorra"}, false, "Triar «Andorra» a «País» (desplegable) a exemple.com"},
		{map[string]any{"action": "select", "target": "e10", "option": "Andorra"}, false, "Triar «Andorra» a un element desconegut de exemple.com"},
		{map[string]any{"action": "eval", "js": "document.title"}, false, "Executar JavaScript a exemple.com: «document.title»"},
		{map[string]any{"action": "click", "x": 120.0, "y": 40.0}, false, "Clic al punt (120, 40) a exemple.com"},
	}
	for _, c := range cases {
		got := BrowserCallText("describe-test", c.args, c.en)
		if got != c.want {
			t.Errorf("%v:\n got %q\nwant %q", c.args, got, c.want)
		}
		if strings.Contains(got, "e999") || strings.Contains(got, "e142") {
			t.Errorf("ensenya la ref crua: %q", got)
		}
	}
}

func TestBrowserCallTextSenseNavegador(t *testing.T) {
	got := BrowserCallText("describe-test-cap", map[string]any{"action": "click", "target": "e142"}, false)
	if got != "Clic a un element desconegut de la pàgina" {
		t.Fatalf("sense navegador: %q", got)
	}
}

// En un lot, després d'obrir una altra pàgina les refs de la lectura
// d'abans ja no valen: l'element és desconegut, del lloc nou.
func TestBrowserCallTextLot(t *testing.T) {
	testSessionBrowser(t, "describe-lot", "https://exemple.com/", map[int]axRef{
		3: {role: "link", name: "Ofertes"},
	})
	got := BrowserCallText("describe-lot", map[string]any{"action": "batch", "steps": []any{
		map[string]any{"action": "click", "target": "e3"},
		map[string]any{"action": "open", "url": "https://botiga.cat/"},
		map[string]any{"action": "click", "target": "e3"},
	}}, false)
	want := "3 passos: clic a «Ofertes» (enllaç) a exemple.com; obrir https://botiga.cat/; clic a un element desconegut de botiga.cat"
	if got != want {
		t.Fatalf("lot:\n got %q\nwant %q", got, want)
	}
}
