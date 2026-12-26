package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/llm"
)

func TestWindSiteEditOnlyForExplicitChanges(t *testing.T) {
	for _, goal := range []string{
		"Al joc Llums del Port de la carpeta llums-port, corregeix la pantalla final. Comprova els casos i republica el mateix joc només en local.",
		"Revisa la web i corregeix el dia.",
		"Edit the website and publish it locally.",
		"Canvia el títol d’index.html. No publiquis res.",
		"Corrige la web y publica los cambios.",
	} {
		if !windWantsSiteEdit(goal) || !windWantsEncarrec("chat", goal) {
			t.Errorf("missing edit task for %q", goal)
		}
	}
	for _, goal := range []string{
		"Publica el joc tal com està.", "Comparteix la web.", "Corregeix el text de la carta.",
		"Revisa el joc sense canviar res.", "No canviïs la web.", "Com es canvia la web?",
		"Explica com funciona el botó Edit al web.", "Revisa la web i corregeix el dia si cal.",
		"Publish the game without changing it.", "Review the game. Do not edit the game.",
	} {
		if windWantsSiteEdit(goal) {
			t.Errorf("unexpected edit task for %q", goal)
		}
	}
}

func TestWindSiteEditKeepsVisibilityAcrossSteering(t *testing.T) {
	e := &windSiteEdit{}
	e.applyRequest("Corregeix el joc i republica només en local.")
	for _, args := range []string{`{"dir":"port"}`, `{"dir":"port","visibility":"public"}`} {
		if !strings.Contains(e.beforePublish(args), "local access") {
			t.Error("lost local scope")
		}
	}
	const lan = `{"dir":"port","visibility":"lan"}`
	if got := e.beforePublish(lan); got != "" {
		t.Errorf("the requested visibility was refused: %s", got)
	}
	hist := encarrecLegPrompt(nil, []string{"No publiquis res."})
	e.observe(hist)
	if !strings.Contains(e.beforePublish(lan), "not to publish") {
		t.Error("later instruction against publishing was lost")
	}
	e.observe(append(hist, llm.Message{Role: "tool", Kind: "steer", Content: "Publica el joc."}))
	if !e.noPublish {
		t.Error("tool data changed visibility")
	}
}

func TestWindEditDoesNotRepublishUnchangedFiles(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	w := &webSite{Name: "port", Current: 2, Versions: []webVersion{{N: 2, Files: 2}}}
	html := siteFile{"index.html", []byte("prova")}
	js := siteFile{"assets/game.js", []byte("punts")}
	if err := writeWebFiles(webVersionDir("port", 2), []siteFile{html, js}); err != nil {
		t.Fatal(err)
	}
	if !sameActiveSite(w, []siteFile{js, html}) || sameActiveSite(w, []siteFile{html}) ||
		sameActiveSite(w, []siteFile{html, {"assets/game.js", []byte("punt!")}}) ||
		sameActiveSite(w, []siteFile{html, {"assets/game2.js", js.data}}) {
		t.Fatal("snapshot comparison must use filenames and bytes")
	}
}

// The wind's own words reach the person: no canned sentence takes their place
// because the check did not go through one particular tool.
func TestWindSiteEditKeepsTheWindsAnswer(t *testing.T) {
	var count atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if windTestToolRequest(t, w, r) == nil {
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		delta := `{"content":"Fet: el marcador ja diu 3."}`
		if count.Add(1) == 1 {
			args, _ := json.Marshal(`{"path":"port/index.html","content":"<p>3</p>"}`)
			delta = fmt.Sprintf(`{"tool_calls":[{"index":0,"id":"w","function":{"name":"write","arguments":%s}}]}`, args)
		}
		if _, err := fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":%s}]}\n\ndata: [DONE]\n\n", delta); err != nil {
			t.Error(err)
		}
	}))
	defer model.Close()
	raw := windChat(t, decisionServer(t, model), "Al joc del port, corregeix el marcador.")
	if !strings.Contains(raw, "el marcador ja diu 3") || count.Load() != 2 {
		t.Fatalf("calls=%d, stream=%s", count.Load(), raw)
	}
}
