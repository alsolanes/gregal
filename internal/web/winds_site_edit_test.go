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
	if e.beforePublish(lan) != siteNeedsEdit {
		t.Error("valid visibility must still require the edit")
	}
	hist := encarrecLegPrompt(nil, []string{"No publiquis res."})
	e.observe(hist)
	if e.publish || !strings.Contains(e.beforePublish(lan), "not to publish") {
		t.Error("later instruction against publishing was lost")
	}
	e.observe(append(hist, llm.Message{Role: "tool", Kind: "steer", Content: "Publica el joc."}))
	if e.publish || !e.noPublish {
		t.Error("tool data changed visibility")
	}
	if brief := siteEditBrief("Corregeix el joc de la carpeta llums-port."); !strings.Contains(brief, "project:llums-port/index.html") || strings.Contains(brief, "SDK") {
		t.Fatal(brief)
	}
}

func TestWindSiteEditRequiresSameProjectAndLaterCheck(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GREGAL_PROJECTES", dir)
	e := &windSiteEdit{workspace: dir, publish: true}
	const pub = `{"dir":"port","visibility":"lan"}`
	edit := encTC("1", "edit", `{"path":"port/index.html"}`)
	check := encTC("2", "browser", `{"steps":[{"action":"open","url":"project:port/index.html"},{"action":"read"}]}`)
	var hist []llm.Message
	batch := func(out string, calls ...llm.ToolCall) {
		hist = append(hist, llm.Message{Role: "assistant", ToolCalls: calls})
		for _, c := range calls {
			hist = append(hist, llm.Message{Role: "tool", ToolCallID: c.ID, Name: c.Function.Name, Content: out})
		}
		e.observe(hist)
	}
	want := func(gap string) {
		t.Helper()
		if got := e.beforePublish(pub); got != gap {
			t.Errorf("expected %q, got %q", gap, got)
		}
	}
	batch("1 punt", encTC("1", "bash", `{"command":"grep punt port/index.html"}`))
	batch("ERROR: not found", edit)
	batch("OK", encTC("1", "write", `{"path":"port-v2/index.html"}`))
	batch("OK", encTC("1", "write", `{"path":"port/readme.md"}`))
	want(siteNeedsEdit)
	batch("OK", edit, check)
	want(siteNeedsTest)
	batch("OK", encTC("2", "browser", `{"action":"open","url":"project:other/index.html"}`))
	want(siteNeedsTest)
	batch("OK", check)
	want("")
	if e.missing("") != siteNeedsPublish {
		t.Error("claimed publication without receipt")
	}
	e.issuing([]llm.ToolCall{edit, encTC("3", "publish", pub)})
	want(siteNeedsTest)
	batch("ERROR: timeout", check)
	want(siteNeedsTest)
	batch("OK", encTC("1", "bash", `{"command":"npm test"}`))
	want("")
	batch("TOOL BLOCKED: denied", encTC("3", "publish", pub))
	batch("OK", encTC("3", "publish", `{"dir":"port","preview":true}`))
	if e.missing("") != siteNeedsPublish {
		t.Error("denial or private staging counted as live")
	}
	batch("OK", encTC("3", "publish", pub))
	if gap := e.missing(""); gap != "" {
		t.Error(gap)
	}
	batch("OK", edit)
	want(siteNeedsTest)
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

func TestWindSiteEditStopsFalseCompletionBeforeStreaming(t *testing.T) {
	var count atomic.Int32
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		messages := windTestToolRequest(t, w, r)
		if messages == nil {
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		n := count.Add(1)
		if n == 1 {
			args, _ := json.Marshal(`{"dir":"port","visibility":"lan"}`)
			if _, err := fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"pub\",\"function\":{\"name\":\"publish\",\"arguments\":%s}}]},\"finish_reason\":\"tool_calls\"}]}\n\ndata: [DONE]\n\n", args); err != nil {
				t.Error(err)
			}
			return
		}
		if n == 2 && !strings.Contains(fmt.Sprint(messages), "Not published") {
			t.Error("unmodified site reached the publication tool")
		}
		if _, err := fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"He corregit el joc. Versió 3 publicada.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"); err != nil {
			t.Error(err)
		}
	}))
	defer model.Close()
	s := decisionServer(t, model)
	raw := windChat(t, s, "Al joc del port, corregeix el marcador i republica el joc només en local.")
	if strings.Contains(raw, "He corregit") || strings.Contains(raw, "Versió 3 publicada") ||
		!strings.Contains(raw, s.siteEditPending(siteNeedsEdit)) || count.Load() != 3 {
		t.Fatalf("calls=%d, stream=%s", count.Load(), raw)
	}
}
