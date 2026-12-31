package web

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gregal/internal/agent"
	"gregal/internal/llm"
)

func reviewTool(name, out string, images ...string) agent.Execucio {
	r := agent.Execucio{Sortida: out, Imatges: images}
	r.Call.Function.Name = name
	r.Call.Function.Arguments = `{"path":"ui.js","new_string":"resizeCanvas()"}`
	if name == "screenshot" {
		r.Call.Function.Arguments = `{"target":"page"}`
	}
	return r
}

func TestCodeReviewGoal(t *testing.T) {
	goal := "Crea un joc\n\n[controls]" + strings.Repeat("à", 7000) + "final mòbil"
	if newCodeReview(goal, "chat", true) != nil || newCodeReview("Explica el canvi", agent.ModeCode, true) != nil || newCodeReview("Crea un mòdul", agent.ModeCode, false) != nil {
		t.Fatal("unexpected extra calls")
	}
	c := newCodeReview(goal, agent.ModeCode, true)
	plans := 0
	reader := func(_ context.Context, h []llm.Message) (string, error) {
		plans++
		if !strings.Contains(h[1].Content, "[controls]") || !strings.HasSuffix(h[1].Content, "final mòbil") {
			t.Fatal("lost objective")
		}
		return "test portrait", nil
	}
	c.prepare(context.Background(), reader)
	c.prepare(context.Background(), reader)
	h := []llm.Message{{Role: "user", Content: "summary"}}
	got := c.prompt(h)[0].Content
	if plans != 1 || h[0].Content != "summary" || !strings.Contains(got, "test portrait") || !strings.Contains(got, "final mòbil") {
		t.Fatal("invalid transient reminder")
	}
	c.steer("only landscape")
	got = c.prompt(h)[0].Content
	if strings.Contains(got, "test portrait") || !strings.Contains(got, "only landscape") {
		t.Fatal("outdated reminder")
	}
}

func TestCodeReviewEvidence(t *testing.T) {
	c := newCodeReview("Crea un joc", agent.ModeCode, true)
	for _, r := range []string{"TOOL BLOCKED: no", "ERROR: failed", ""} {
		c.observe(reviewTool("write", r))
	}
	if c.pending() {
		t.Fatal("no changes")
	}
	for range 20 {
		c.observe(reviewTool("read", strings.Repeat("x", 2000)))
	}
	c.observe(reviewTool("screenshot", "ok", "old"))
	c.observe(reviewTool("edit", "ok"))
	if len(c.images) > 0 || !c.pending() {
		t.Fatal("stale capture")
	}
	c.observe(reviewTool("browser", "ok", "fresh"))
	calls := 0
	read := func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		checkEvidence(t, c, h)
		return `{"evidence":"button obscured","fix":"check safe area"}`, nil
	}
	ctx := context.Background()
	short, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	c.critique(short, "DRAFT", nil, read)
	c.critique(ctx, "DRAFT?", nil, read)
	c.critique(ctx, "DRAFT", []llm.ToolCall{reviewTool("read", "").Call}, read)
	if calls != 0 {
		t.Fatal("premature review")
	}
	for i := 0; i < 4; i++ {
		c.observe(reviewTool("edit", "ok"))
		c.observe(reviewTool("browser", "ok", "fresh"))
		msg := c.critique(ctx, "DRAFT", []llm.ToolCall{reviewTool("publish", "").Call}, read)
		if strings.Contains(msg, "check safe area") != (i == 0) || c.pending() {
			t.Fatal("repeated review")
		}
	}
	if calls != 3 {
		t.Fatal(calls)
	}
}

func TestCodeReviewTextOnly(t *testing.T) {
	c := newCodeReview("Build a game "+strings.Repeat("with levels ", 10), agent.ModeCode, false)
	c.observe(reviewTool("write", "done"))
	c.observe(reviewTool("screenshot", "ok", "png"))
	calls := 0
	reader := func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		if len(h[1].Images) > 0 {
			return "", errors.New("unsupported")
		}
		return "not json", nil
	}
	if !strings.Contains(c.critique(context.Background(), "done", nil, reader), "incomplete") || calls != 2 || c.pending() {
		t.Fatal("invalid response handling")
	}
	c.observe(reviewTool("edit", "ok"))
	if c.pending() {
		t.Fatal("normal turn review limit")
	}
}

func TestFollowSixHours(t *testing.T) {
	ctx, cancel := withFollow(context.Background(), 360)
	defer cancel()
	if left := time.Until(followFor(ctx).until); left < 359*time.Minute || left > 6*time.Hour {
		t.Fatal(left)
	}
	parent, end := context.WithTimeout(ctx, time.Minute)
	defer end()
	child, stop := withFollow(parent, 360)
	defer stop()
	if time.Until(followFor(child).until) > time.Minute {
		t.Fatal("extended parent")
	}
}

func checkEvidence(t *testing.T, c *codeReview, h []llm.Message) {
	t.Helper()
	if len(c.logs) > 12 || len(h) != 2 || h[0].Content != independentReview || strings.Contains(h[1].Content, "DRAFT") || !strings.Contains(h[1].Content, "resizeCanvas") || len(h[1].Images) != 1 || h[1].Images[0] != "fresh" {
		t.Fatal("invalid review evidence")
	}
}

func TestCodeReviewTruncated(t *testing.T) {
	c := newCodeReview("Crea un joc", agent.ModeCode, true)
	c.observe(reviewTool("write", "done"))
	c.observe(reviewTool("browser", "ok", "frame"))
	doc := reviewTool("write", "done")
	doc.Call.Function.Arguments = `{"path":"docs/README.md"}`
	c.observe(doc)
	calls := 0
	result := c.critique(context.Background(), "DRAFT", nil, func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		if len(h[1].Images) != 1 || strings.Contains(h[1].Content, "DRAFT") {
			t.Fatal("lost evidence or exposed draft")
		}
		if calls == 1 {
			return `{"evidence":"missing portrait","fix":"verify{}

`, nil
		}
		return `{"evidence":"missing portrait","fix":"verify controls"}`, nil
	})
	if calls != 2 || !strings.Contains(result, "verify controls") || c.rounds != 1 {
		t.Fatal(result, calls, c.rounds)
	}
	for _, response := range []string{"null", "{", "[]", `{"fix":"invalid"}`} {
		if _, ok := parseIssue(response); ok {
			t.Errorf("accepted %q", response)
		}
	}
}

func TestVisualReviewSeparatesArtworkFromRealScreens(t *testing.T) {
	c := newCodeReview("Fes un joc Android amb una ciutat i un parc", agent.ModeCode, true)
	ctx := context.Background()
	c.localArt = true
	c.prepare(ctx, func(_ context.Context, h []llm.Message) (string, error) {
		if !strings.Contains(h[0].Content, visualPlan) {
			t.Fatal("missing visual direction")
		}
		return "Place the park around a tower", nil
	})
	c.observe(reviewTool("local_art", "asset saved", "generated"))
	c.observe(reviewTool("read_image", "file", "generated"))
	if c.pending() || len(c.images) != 0 {
		t.Fatal("asset confused with product")
	}
	c.observe(reviewTool("write", "done"))
	c.observe(reviewTool("read_image", "file", "reference"))
	count := 0
	reader := func(_ context.Context, h []llm.Message) (string, error) {
		count++
		if h[0].Content != artReview || len(h[1].Images) != 1 || h[1].Images[0] != "screen" {
			t.Fatal("wrong review evidence")
		}
		return `{"evidence":"tower cut off","fix":"reduce tower height"}`, nil
	}
	c.checkpoint(ctx, 3, 40, false, reader)
	c.observeResult(reviewTool("read_image", "file", "screen"), "android", "")
	c.checkpoint(ctx, 4, 40, false, reader)
	c.checkpoint(ctx, 5, 40, false, reader)
	c.observe(reviewTool("read_image", "file", "reference"))
	if count != 1 || !c.pending() || len(c.images) != 1 || c.images[0] != "screen" {
		t.Fatal("misplaced visual review")
	}
	got := c.prompt([]llm.Message{{Role: "user", Content: "summary after compaction"}})[0].Content
	for _, s := range []string{"tower height", "local_art", "park around", "joc Android"} {
		if !strings.Contains(got, s) {
			t.Fatal("lost after compact", s)
		}
	}
}

func TestReviewSteerDiscardsOldDesign(t *testing.T) {
	c := newCodeReview("Crea un joc", agent.ModeCode, true)
	c.artNote = "old"
	c.plan = "plan"
	c.observe(reviewTool("edit", "ok"))
	c.observe(reviewTool("screenshot", "ok", "old"))
	c.steer("Change the setting")
	if c.artNote != "" || c.captured || len(c.images) != 0 || c.plan != "" {
		t.Fatal("kept obsolete critique")
	}
}

func TestFinalChunkReservesIndependentReview(t *testing.T) {
	ctx := context.Background()
	c := newCodeReview("Build a game", agent.ModeCode, true)
	c.observe(reviewTool("edit", "done"))
	c.observe(reviewTool("read_image", "attached", "portrait"))
	n := 0
	read := func(_ context.Context, h []llm.Message) (string, error) {
		n++
		if len(h[1].Images) != 1 || h[1].Images[0] != "portrait" || !strings.Contains(h[1].Content, "read_image") {
			t.Fatal("missing file evidence")
		}
		return `{"evidence":"obscured","fix":"move toolbar"}`, nil
	}
	c.checkpoint(ctx, 110, 120, false, read)
	c.checkpoint(ctx, 169, 180, true, read)
	if n != 0 {
		t.Fatal("too soon")
	}
	c.checkpoint(ctx, 170, 180, true, read)
	c.checkpoint(ctx, 171, 180, true, read)
	if n != 1 || !strings.Contains(c.prompt([]llm.Message{{Role: "user"}})[0].Content, "move toolbar") {
		t.Fatal("failed to reserve time")
	}
	h := []llm.Message{{Role: "user", Content: "summary"}}
	if !strings.Contains(c.summary(ctx, h, read)[0].Content, "move toolbar") || n != 1 || h[0].Content != "summary" {
		t.Fatal("missing final finding")
	}
	c.observe(reviewTool("edit", "done"))
	c.observe(reviewTool("read_image", "attached", "portrait"))
	_ = c.summary(ctx, h, read)
	if n != 2 {
		t.Fatal("late edits skipped")
	}
}

func TestVisualReviewEvidenceBounded(t *testing.T) {
	c := newCodeReview("Fes una web", agent.ModeCode, true)
	c.observe(reviewTool("write", "done"))
	c.observe(reviewTool("screenshot", "ok", "one", "two", "three"))
	c.observe(reviewTool("browser", "ok", "three"))
	c.observe(reviewTool("read_image", "ERROR: failed", "four"))
	if len(c.images) != 2 || c.images[0] != "two" || c.images[1] != "three" || len(c.sources) != 2 {
		t.Fatal(c.sources)
	}
	b := reviewTool("bash", "")
	b.Call.Function.Arguments = `{"command":"adb shell input text PRIVATE && adb shell am force-stop package"}`
	c.observeResult(b, "", "0")
	if strings.Contains(c.evidence(), "PRIVATE") || !strings.Contains(c.evidence(), "am force-stop") {
		t.Fatal("unexpected shell trace")
	}
	c.observe(reviewTool("edit", "done"))
	if c.captured || len(c.images)+len(c.sources) > 0 {
		t.Fatal("stale images")
	}
}

func TestVisualPlanFallbackAfterTimeout(t *testing.T) {
	c := newCodeReview("Crea un joc", agent.ModeCode, true)
	read := func(_ context.Context, _ []llm.Message) (string, error) { return "", context.DeadlineExceeded }
	ctx := context.Background()
	if !c.prepare(ctx, read) || !strings.Contains(c.plan, "playable loop") || !strings.Contains(c.plan, "linked player choices") || c.prepare(ctx, read) {
		t.Fatal(c.plan)
	}
	short, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	c.steer("fes-lo vertical")
	c.prepare(short, func(context.Context, []llm.Message) (string, error) { t.Fatal("stole remaining time"); return "", nil })
	if c.planned {
		t.Fatal("unavailable budget")
	}
}

func TestShortVisualTasksKeepToolsWithoutExtraCalls(t *testing.T) {
	for _, task := range []string{"Fes una il·lustració", "Fes una aplicació", "Crea un joc", "Refine the UI", "Crea un sitio web", "Modernitza la tipografia", "Retoca el botó", "Revamp the hero", "Rediseña los iconos"} {
		c := newCodeReview(task, agent.ModeCode, false)
		if c == nil || !c.visual || !c.planned || c.limit != 0 {
			t.Error(task)
		}
	}
	if newCodeReview("Afegeix un camp\n\n[fitxers actuals: /jocs/]", agent.ModeCode, true) != nil {
		t.Error("filename triggered visual review")
	}
}

func TestReviewTracksDirectShellChanges(t *testing.T) {
	c := newCodeReview("Fes una web", agent.ModeCode, true)
	tool := reviewTool("bash", "")
	tool.Call.Function.Arguments = `{"command":"cat > index.html <<'EOF'\n<h1>Hi</h1>\nEOF"}`
	c.observeResult(tool, "", "1")
	if c.pending() {
		t.Fatal("failed command")
	}
	c.observeResult(tool, "", "0")
	if !c.pending() {
		t.Fatal("shell edit ignored")
	}
	c.observe(reviewTool("browser", "ok", "screen"))
	tool.Call.Function.Arguments = `{"command":"cat index.html"}`
	c.observeResult(tool, "", "0")
	if !c.captured {
		t.Fatal("read invalidated screen")
	}
	c.observe(reviewTool("edit", "changed"))
	if c.captured || c.finalNote != "" {
		t.Fatal("stale review")
	}
}

func TestVisualRefinementUsesOnlyPreviousUserScope(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "Crea una web amb un far al Pirineu"}, {Role: "assistant", Content: "D'acord"}, {Role: "user", Content: "Endavant"}}
	for _, request := range []string{"Endavant", "Fesho", "Fes-la més moderna", "Make it more polished", "Adelante"} {
		c := turnReview(request, agent.ModeCode, true, h)
		if c == nil || !c.visual || !c.planned || c.goal != request {
			t.Fatal(request, c)
		}
	}
	for _, test := range []struct {
		task, mode string
		prior      []llm.Message
	}{
		{"Endavant", agent.ModeChat, h}, {"Endavant", agent.ModePlan, h}, {"Endavant", agent.ModeCode, nil},
		{"Arregla el compilador", agent.ModeCode, h}, {"Per què és més elegant?", agent.ModeCode, h}, {"Endavant", agent.ModeCode, append(h, llm.Message{Role: "user", Content: "Fes les proves del motor"})},
		{"Endavant", agent.ModeCode, []llm.Message{{Role: "assistant", Content: "Fes una web"}}},
		{"Endavant", agent.ModeCode, []llm.Message{{Role: "user", Content: "Fes el canvi\n\n[fitxers actuals: /web/]"}}},
	} {
		if c := turnReview(test.task, test.mode, true, test.prior); c != nil {
			t.Errorf("inherited visual task from %v", test)
		}
	}
}

func TestVisualReferenceOnlyIncludedWithFirstRunningScreen(t *testing.T) {
	c := newCodeReview("Fes un joc Android", agent.ModeCode, true)
	addSceneAndSprite(t, c)
	c.observe(reviewTool("write", "done"))
	c.observe(reviewTool("read_image", "file", "background"))
	calls := 0
	reader := func(_ context.Context, h []llm.Message) (string, error) {
		calls++
		if h[1].Images[0] != "screen" {
			t.Fatal("wrong primary image")
		}
		if calls == 1 {
			if len(h[1].Images) != 2 || h[1].Images[1] != "room" || !strings.Contains(h[1].Content, "local_art reference only: assets/room.png") {
				t.Fatal("missing visual comparison")
			}
			return "", errors.New("only one image allowed")
		}
		if len(h[1].Images) != 1 || !strings.Contains(h[0].Content, "only the first running view") {
			t.Fatal("invalid single image retry")
		}
		return `{"evidence":"clipped title","fix":"apply top inset"}`, nil
	}
	c.checkpoint(t.Context(), 4, 60, false, reader)
	if calls > 0 {
		t.Fatal("treated artwork as a running screenshot")
	}
	c.observe(reviewTool("screenshot", "ok", "screen"))
	c.checkpoint(t.Context(), 5, 60, false, reader)
	if calls != 2 || c.artReference != "" || len(c.images) != 1 || strings.Contains(c.evidence(), "local_art reference only") {
		t.Fatal("stale comparison")
	}
	s := c.prompt([]llm.Message{{Role: "user", Content: "original"}})[0].Content
	if !strings.Contains(s, "apply top inset") || !strings.Contains(s, "WindowInsets") {
		t.Fatal("missing responsive guidance")
	}
}

func TestVisualReviewerRetainsEarlierInteractionsForSameRevision(t *testing.T) {
	c := newCodeReview("Fes una web", agent.ModeCode, true)
	c.observe(reviewTool("edit", "done"))
	for i := range 10 {
		o := reviewTool("browser", "clicked +, total 54 €"+strings.Repeat("x", i))
		o.Call.Function.Arguments = `{"action":"click","target":"e3","text":"UNSENT"}`
		c.observe(o)
	}
	for _, args := range []string{`{"action":"batch","steps":[{"action":"type"},{"action":"click"}]}`, `{"action":"click","chrome":true}`, `{"action":"eval"}`} {
		o := reviewTool("browser", "private interaction")
		o.Call.Function.Arguments = args
		c.observe(o)
	}
	for range 15 {
		c.observe(reviewTool("read", "latest"))
	}
	c.recordEdit("README.md")
	if len(c.interactions) != 6 || c.interactions[0] != "clicked +, total 54 €" || !strings.Contains(c.evidence(), "54 €") || strings.Contains(c.evidence(), "UNSENT") || strings.Contains(c.evidence(), "private interaction") {
		t.Fatal(c.interactions)
	}
	c.recordEdit("form.js")
	if strings.Contains(c.evidence(), "54 €") {
		t.Fatal("retained stale interactions")
	}
}

func TestVisualReviewerSkipsFullDesktop(t *testing.T) {
	c := newCodeReview("Fes un joc", agent.ModeCode, true)
	c.observe(reviewTool("edit", "edited"))
	for _, args := range []string{`{"target":"screen"}`, `{}`} {
		r := reviewTool("screenshot", "attached", "private")
		r.Call.Function.Arguments = args
		c.observe(r)
	}
	if c.captured || len(c.images) != 0 {
		t.Fatal("unscoped desktop capture reached independent review")
	}
}

func TestVisualTimeoutRetryKeepsRunningScreen(t *testing.T) {
	for _, tc := range []struct{ rule, want string }{
		{independentReview, "latest"}, {artReview, "first"},
	} {
		count := 0
		_, ok := readIssue(t.Context(), func(_ context.Context, h []llm.Message) (string, error) {
			count++
			if count == 1 {
				return "", context.DeadlineExceeded
			}
			if len(h[1].Images) != 1 || h[1].Images[0] != tc.want || !strings.Contains(h[0].Content, "Only image") {
				t.Fatal("timed out and dropped all images")
			}
			return "{}", nil
		}, tc.rule, "{}", []string{"first", "latest"})
		if !ok || count != 2 {
			t.Fatal("review retry", count, ok)
		}
	}
}

func TestVisualDeviceReviewKeepsBeforeActionAndReload(t *testing.T) {
	c := newCodeReview("Fes un joc Android", agent.ModeCode, true)
	c.observe(reviewTool("edit", "edited"))
	shot := func(image string) {
		r := reviewTool("screenshot", "attached", image)
		r.Call.Function.Arguments = `{"target":"android"}`
		c.observe(r)
	}
	shot("initial")
	c.commandEvidence("adb shell input tap 100 200", "0")
	shot("after")
	c.commandEvidence("adb shell am force-stop xyz.test && adb shell am start xyz.test/.MainActivity", "0")
	shot("reloaded")
	c.inspect(t.Context(), func(_ context.Context, h []llm.Message) (string, error) {
		if strings.Join(h[1].Images, ",") != "initial,after,reloaded" || !strings.Contains(h[1].Content, "after input tap") || !strings.Contains(h[1].Content, "after am force-stop") || strings.Contains(h[1].Content, "xyz.test") {
			t.Fatal("wrong order or included raw command")
		}
		return "{}", nil
	})
	if len(c.images) != 2 || len(c.sources) != 2 {
		t.Fatal("mutated working set")
	}
	c.observe(reviewTool("edit", "edited"))
	shot("new")
	if c.device.first != "new" {
		t.Fatal("baseline survived an edit")
	}
	c.steer("Ara la part web")
	if c.device.first != "" {
		t.Fatal("baseline survived steering")
	}
}

func TestVisualGameFollowupInheritsChecksOnly(t *testing.T) {
	c := turnReview("Endavant", agent.ModeCode, true, []llm.Message{{Role: "user", Content: "Fes un joc Android amb el personatge B. Envia el projecte."}})
	if c == nil || !c.gameFollowup || !c.androidFollowup {
		t.Fatal("lost game and platform")
	}
	h := c.prompt([]llm.Message{{Role: "user", Content: "Endavant"}})
	if strings.Contains(h[0].Content, "Envia el projecte") || !strings.Contains(h[0].Content, androidVisualWorkflow) {
		t.Fatal("goal or mobile scope inaccurate")
	}
}

func TestVisualRepeatedChecksCueIsRevisionScoped(t *testing.T) {
	const task = "Fes una web de rutes"
	c := newCodeReview(task, agent.ModeCode, true)
	msgs := []llm.Message{{Role: "user", Content: task}}
	cue := func() bool { return strings.Contains(c.prompt(msgs)[0].Content, "Reuse the evidence") }
	c.observe(reviewTool("edit", "edited"))
	for range 24 {
		c.observe(reviewTool("read_image", "file", "a"))
	}
	if cue() {
		t.Fatal("files alone don't establish a running screen")
	}
	c.observe(reviewTool("screenshot", "attached", "a"))
	for range 10 {
		c.observe(reviewTool("browser", "button", "a"))
	}
	if cue() {
		t.Fatal("too early")
	}
	c.observe(reviewTool("browser", "button", "a"))
	if !cue() || msgs[0].Content != task {
		t.Fatal("missing or persisted check reminder")
	}
	c.observe(reviewTool("patch", "edited"))
	c.observe(reviewTool("screenshot", "attached", "b"))
	if cue() {
		t.Fatal("previous revision")
	}
	c.steer("Canvia el disseny")
	if c.observations != 0 || cue() {
		t.Fatal("previous request")
	}
}

func addSceneAndSprite(t *testing.T, c *codeReview) {
	t.Helper()
	sprite := reviewTool("local_art", "sprite saved", "figure")
	sprite.Call.Function.Arguments = `{"path":"assets/player.png","cutout":"green"}`
	c.observeResult(sprite, "art", "")
	if c.artReference != "figure" || !c.artCutout {
		t.Fatal("missing foreground")
	}
	asset := reviewTool("local_art", "asset saved", "room")
	asset.Call.Function.Arguments = `{"path":"assets/room.png"}`
	c.observeResult(asset, "art", "")
	c.observeResult(sprite, "art", "")
	if c.artCutout {
		t.Fatal("foreground displaced the scene")
	}
}

func TestVisualWorkflowFitsSurface(t *testing.T) {
	for _, tc := range []struct {
		task               string
		art, android, game bool
	}{
		{"Crea una web per al meu restaurant", true, false, false},
		{"Fes un joc Android en vertical", true, true, true},
		{"Fes un joc Android sense generar imatges", false, true, true},
		{"Crea un joc per al navegador", true, false, true},
	} {
		c := newCodeReview(tc.task, agent.ModeCode, true)
		if c == nil {
			t.Fatal(tc.task)
		}
		c.localArt = true
		content := c.prompt([]llm.Message{{Role: "user", Content: tc.task}})[0].Content
		for note, want := range map[string]bool{androidVisualWorkflow: tc.android, browserVisualWorkflow: !tc.android, assetWorkflow: tc.art, gameArtWorkflow: tc.art && tc.game} {
			if strings.Contains(content, note) != want {
				t.Errorf("%s: wrong note %.22s", tc.task, note)
			}
		}
	}
}

func TestCodeReviewKeepsPrefixOnInternalRevision(t *testing.T) {
	const task = "Crea un joc per al mòbil"
	c := newCodeReview(task, agent.ModeCode, true)
	c.plan = "Fix the layout first."
	history := []llm.Message{{Role: "system", Content: "rules"}, {Role: "user", Content: task}, {Role: "assistant", Content: "working"}, {Role: "tool", Content: "result"}}
	before := c.prompt(history)
	turn := agent.NouTorn(agent.OpcionsTorn{Tasca: task, Mode: agent.ModeCode})
	turn.RequestRevision("Check the player position.")
	revision := turn.Hist[len(turn.Hist)-1]
	after := c.prompt(append(history, revision))
	if len(after) != len(before)+1 || after[len(before)].Content != revision.Content || history[1].Content != task {
		t.Fatal("changed the revision or transcript")
	}
	for i, m := range before {
		if m.Content != after[i].Content {
			t.Fatal("invalidated the prompt prefix at", i)
		}
	}
	correction := llm.Message{Role: "user", Content: "Fes-lo en horitzontal"}
	c.steer(correction.Content)
	updated := c.prompt(append(after[:len(before):len(before)], correction, revision))
	if !strings.Contains(updated[len(before)].Content, visualWorkflow) || updated[len(updated)-1].Content != revision.Content {
		t.Fatal("steering lost")
	}
	if briefIndex([]llm.Message{revision}) != 0 || briefIndex(nil) != -1 {
		t.Fatal("compaction fallback")
	}
}

func TestAdvisoryExplicitlyNoRepair(t *testing.T) {
	for _, body := range []string{`{"evidence":"Price checked against the tariff.","fix":""}`, `{"evidence":"","fix":"  "}`, "{}"} {
		calls := 0
		got, ok := readIssue(t.Context(), func(_ context.Context, _ []llm.Message) (string, error) {
			calls++
			return body, nil
		}, independentReview, "input", nil)
		if !ok || calls != 1 || got != (reviewIssue{}) {
			t.Fatal(body, calls, got)
		}
	}
	for _, raw := range []string{`{"evidence":"Something missing"}`, `{"evidence":"Something missing","fix":null}`, `{"evidence":"","fix":"invented"}`, `{"fix":""}`, `{"approval":true,"fix":"","evidence":"good"}`, `{"evidence":"clipped","fix":""`} {
		if _, ok := parseIssue(raw); ok {
			t.Errorf("accepted %q", raw)
		}
	}
}
