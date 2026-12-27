package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

const persistentYes = `{"verdict":"MET","criteria":[{"id":1,"status":"MET","quote":"El far de Roses","detail":"El nom és correcte."}],"next":""}`
const persistentNo = `{"verdict":"CONTINUE","criteria":[{"id":1,"status":"OPEN","quote":"","detail":"Falta el municipi."}],"next":"Afegeix Roses."}`

func scriptedPersistent(t *testing.T, replies ...string) (*config.Config, PersistentSpec, PersistentOptions, *atomic.Int32) {
	t.Helper()
	calls := new(atomic.Int32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string
			Messages []llm.Message
			Tools    []json.RawMessage
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Errorf("bad request")
			w.WriteHeader(400)
			return
		}
		i := int(calls.Add(1)) - 1
		if i >= len(replies) {
			t.Errorf("unexpected call %d", i)
			w.WriteHeader(400)
			return
		}
		if len(req.Messages) != 2 || len(req.Tools) > 0 || req.Model != "local-writer" {
			t.Errorf("context leak %d %d %q", len(req.Messages), len(req.Tools), req.Model)
		}
		if i == 2 && replies[1] == persistentNo && !strings.Contains(req.Messages[1].Content, "Afegeix Roses.") {
			t.Errorf("missing feedback")
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": replies[i]}, "finish_reason": "stop"}}}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(srv.Close)
	cfg := &config.Config{Providers: map[string]config.Provider{"local": {BaseURL: srv.URL + "/v1"}}}
	spec := PersistentSpec{Task: "Escriu el nom del far i el municipi.", Scope: "draft", Rounds: 4, Minutes: 2}
	opts := PersistentOptions{Worker: config.Role{Provider: "local", Model: "local-writer", FallbackModel: "cloud", FallbackProvider: "elsewhere"}}
	return cfg, spec, opts, calls
}

func TestPersistentCriterionGuideKeepsCompoundQuestionsTogether(t *testing.T) {
	for n, ids := range map[int]string{1: "1", 2: "1, 2", 4: "1, 2, 3, 4"} {
		if got := persistentCriterionGuide(n); !strings.Contains(got, "IDs are "+ids+".") || !strings.Contains(got, "Do not split") {
			t.Error(got)
		}
	}
}

func TestPersistentReviewInputPreservesLiteralHTMLAndJS(t *testing.T) {
	const evidence = "<title>Els sis tresors</title>\nif (hint && locked) return;\n\"},\"scope\":\"draft\""
	payload := persistentReviewInput(PersistentSpec{Scope: "inspect", Task: "Revisa-ho"}, nil, "Bé", evidence)
	var got struct{ Scope, Evidence string }
	if json.Unmarshal([]byte(payload), &got) != nil || got.Scope != "inspect" || got.Evidence != evidence {
		t.Fatal("evidence changed input structure or failed to round-trip")
	}
	if !strings.Contains(payload, "<title>Els sis tresors</title>") || !strings.Contains(payload, "hint && locked") {
		t.Fatal("HTML or operators hidden by HTML escapes")
	}
}

func TestPersistentWorkerThenIndependentReview(t *testing.T) {
	cfg, s, o, n := scriptedPersistent(t, "El far", persistentNo, "El far de Roses", persistentYes)
	var snapshots []PersistentResult
	o.Checkpoint = func(r PersistentResult) error { snapshots = append(snapshots, r); return nil }
	v := RunPersistent(context.Background(), llm.New(), cfg, s, o)
	if v.Status != "done" || v.Rounds != 2 || v.Calls != 4 || n.Load() != 4 || v.Answer != "El far de Roses" || len(snapshots) != 3 || snapshots[0].Answer != "El far" || len(snapshots[0].History) != 0 || snapshots[1].Next != "Afegeix Roses." {
		t.Fatalf("v=%+v checkpoints=%+v", v, snapshots)
	}
}

const persistentBetter = `{"verdict":"MET","criteria":[{"id":1,"status":"MET","quote":"El far de Roses","detail":"El nom és correcte."}],"next":"Digues de quin any és."}`

func TestPersistentKeepsImprovingAfterMeetingTheRequest(t *testing.T) {
	const second, first, same = `{"why":"diu la data","better":"B"}`, `{"why":"diu la data","better":"A"}`, `{"why":"igual","better":"SAME"}`
	cfg, s, o, _ := scriptedPersistent(t, "El far de Roses", persistentBetter, "El far de Roses, de 1864", persistentYes, second, first)
	v := RunPersistent(context.Background(), llm.New(), cfg, s, o)
	if v.Status != "done" || v.Rounds != 2 || v.Answer != "El far de Roses, de 1864" || len(v.Improved) != 1 {
		t.Fatalf("%+v", v)
	}
	// Out of rounds with the request met: finished, not cut short.
	cfg, s, o, _ = scriptedPersistent(t, "El far de Roses", persistentBetter)
	s.Rounds = 1
	if v := RunPersistent(context.Background(), llm.New(), cfg, s, o); v.Status != "done" || v.Answer != "El far de Roses" {
		t.Fatalf("%+v", v)
	}
	// Changes nobody would notice are dropped, and two in a row end the work.
	// Choosing by position (B both times) is not a preference.
	cfg, s, o, _ = scriptedPersistent(t, "El far de Roses", persistentBetter, "El far de Roses!", persistentBetter, second, second, "Vet aquí: El far de Roses", persistentBetter, same)
	if v := RunPersistent(context.Background(), llm.New(), cfg, s, o); v.Status != "done" || v.Rounds != 3 || v.Answer != "El far de Roses" || len(v.Improved) != 0 || len(v.Discarded) != 2 {
		t.Fatalf("%+v", v)
	}
	// An attempt that loses something gives way to the last good version.
	cfg, s, o, _ = scriptedPersistent(t, "El far de Roses", persistentBetter, "El far, de 1864", persistentNo)
	s.Rounds = 2
	if v := RunPersistent(context.Background(), llm.New(), cfg, s, o); v.Status != "done" || v.Answer != "El far de Roses" {
		t.Fatalf("%+v", v)
	}
}

func TestPersistentNeverAcceptsInventedQuoteOrLooseVerdict(t *testing.T) {
	cfg, s, o, n := scriptedPersistent(t, "El far", persistentYes, "All done!")
	v := RunPersistent(context.Background(), llm.New(), cfg, s, o)
	if v.Status != "blocked" || v.Reason != "invalid_review" || n.Load() != 3 || v.Answer != "El far" {
		t.Fatalf("%+v", v)
	}
}
func TestPersistentGuidanceFollowsStaleTextAndRequirements(t *testing.T) {
	s := PersistentSpec{Scope: "inspect", Task: "Comprova la durada", Criteria: []string{"Indica la font"}, Check: "none"}
	out := PersistentResult{Answer: "Resum llarg", Next: "Afegeix codi"}
	notes := []string{"Tres punts curts", "Sense blocs de codi"}
	for _, w := range []int{512, 8192} {
		input := windowedPersistentPrompt(s, out, notes, w)
		var fields map[string]any
		if err := json.Unmarshal([]byte(input), &fields); err != nil || fields["shell"] != "disabled" {
			t.Fatalf("invalid worker input: %q, %v", input, err)
		}
		pos := -1
		for _, field := range []string{out.Answer, out.Next, s.Task, s.Criteria[0], notes[0], notes[1]} {
			i := strings.Index(input, field)
			if i <= pos {
				t.Fatalf("missing or out of order %q: %s", field, input)
			}
			pos = i
		}
	}
}

func TestPersistentLimitResumeStallAndSteer(t *testing.T) {
	cfg, s, o, _ := scriptedPersistent(t, "El far", persistentNo, "El far de Roses", persistentYes)
	s.Rounds = 1
	o.Seed = RunPersistent(context.Background(), llm.New(), cfg, s, o)
	if o.Seed.Status != "limit" || o.Seed.Reason != "rounds" {
		t.Fatalf("%+v", o.Seed)
	}
	resumed := RunPersistent(context.Background(), llm.New(), cfg, s, o)
	if resumed.Status != "done" || resumed.Rounds != 2 {
		t.Fatalf("%+v", resumed)
	}
	cfg, s, o, _ = scriptedPersistent(t, "El far", persistentNo, "El far", persistentNo)
	if v := RunPersistent(context.Background(), llm.New(), cfg, s, o); v.Status != "stalled" || v.Rounds != 2 {
		t.Fatalf("%+v", v)
	}
	cfg, s, o, _ = scriptedPersistent(t, "El far de Roses", persistentYes, "El far de Roses, Girona", persistentYes)
	var notes []string
	o.Notes = func() []string { return notes }
	o.Progress = func(phase string, n, step int, tools []string) {
		if phase == "review" && n == 1 {
			notes = []string{"Digues també la província."}
		}
	}
	if v := RunPersistent(context.Background(), llm.New(), cfg, s, o); v.Status != "done" || v.Rounds != 2 || v.History[0].Review != nil || v.History[0].Reason != "guidance" {
		t.Fatalf("%+v", v)
	}
}

func TestPersistentHTMLReadbackDoesNotPromptForUnavailableScreenshots(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cartell.html")
	if err := os.WriteFile(path, []byte("<p>El far</p>"), 0600); err != nil {
		t.Fatal(err)
	}
	const answer = "He comprovat el nou nom a cartell.html."
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		var req struct{ Messages []llm.Message }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) < 2 {
			t.Error("missing input")
			w.WriteHeader(400)
			return
		}
		n := calls.Add(1)
		msg := map[string]any{"role": "assistant"}
		reason := "stop"
		switch n {
		case 1, 2, 3:
			name, args := "read", `{"path":"cartell.html"}`
			if n == 2 {
				name, args = "edit", `{"path":"cartell.html","old_string":"El far","new_string":"El far de Roses"}`
			}
			msg["tool_calls"] = []any{map[string]any{"id": "call-" + string(rune('0'+n)), "type": "function", "function": map[string]string{"name": name, "arguments": args}}}
			reason = "tool_calls"
		case 4:
			msg["content"] = answer
		case 5:
			var body struct {
				Evidence string
				Claim    string `json:"worker_claim"`
			}
			in := req.Messages[len(req.Messages)-1].Content
			if json.Unmarshal([]byte(in), &body) != nil || body.Claim != answer || !strings.Contains(body.Evidence, "<p>El far de Roses</p>") {
				t.Error("expected a review of the original answer and verified file, got", in)
			}
			msg["content"] = persistentYes
		default:
			t.Error("unexpected request", n)
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": msg, "finish_reason": reason}}}); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	role := config.Role{Provider: "local", Model: "worker", ContextWindow: 32768, MaxTokens: 2000}
	cfg := &config.Config{Roles: map[string]config.Role{"code": role}, Providers: map[string]config.Provider{"local": {BaseURL: srv.URL + "/v1"}}}
	spec := PersistentSpec{Scope: "code", Task: "Canvia el nom a El far de Roses a cartell.html i rellegeix el fitxer.", Check: "none", Rounds: 1, Minutes: 1}
	var approvals atomic.Int32
	got := RunPersistent(t.Context(), llm.New(), cfg, spec, PersistentOptions{Worker: role, Dir: dir,
		Approve: func(_ context.Context, c llm.ToolCall, _ string) bool {
			return c.Function.Name == "edit" && approvals.Add(1) == 1
		},
	})
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "<p>El far de Roses</p>" || got.Status != "done" || got.Answer != answer || got.Calls != 5 || calls.Load() != 5 || approvals.Load() != 1 {
		t.Fatalf("unexpected result %+v, file=%q, err=%v", got, b, err)
	}
}

func TestPersistentAuthorizesExactArgumentsOnlyOnceAndChecksReadback(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := persistentTools{scope: "code", cancel: cancel, opts: PersistentOptions{Dir: dir, Approve: func(context.Context, llm.ToolCall, string) bool { return true }}}
	var c llm.ToolCall
	c.Function.Name = "write"
	c.Function.Arguments = `{"path":"one.txt","content":"El far de Roses"}`
	if _, _, e := p.exec(ctx, "write", c.Function.Arguments); e == nil {
		t.Fatal("write without approval")
	}
	if !p.approve(ctx, c, "test") {
		t.Fatal("prompt")
	}
	if _, _, e := p.exec(ctx, "write", strings.Replace(c.Function.Arguments, "one", "other", 1)); e == nil {
		t.Fatal("changed arguments")
	}
	if _, _, e := p.exec(ctx, "write", c.Function.Arguments); e != nil {
		t.Fatal(e)
	}
	if _, _, e := p.exec(ctx, "write", c.Function.Arguments); e == nil {
		t.Fatal("reused grant")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "one.txt")); string(b) != "El far de Roses" {
		t.Fatal(string(b))
	}
	var out PersistentResult
	if _, gap := p.evidence(&out); gap != "readback" {
		t.Fatal(gap)
	}
	if _, _, e := p.exec(ctx, "read", `{"path":"one.txt"}`); e != nil {
		t.Fatal(e)
	}
	if proof, gap := p.evidence(&out); gap != "" || !strings.Contains(proof, "El far de Roses") {
		t.Fatal(proof, gap)
	}
	p.scope = "inspect"
	for name, args := range map[string]string{"write": c.Function.Arguments, "read": `{"path":"../x"}`, "grep": `{"dir":"..","pattern":"x"}`, "glob": `{"pattern":"../*"}`, "bash": `{"command":"echo 1"}`, "app": "{}"} {
		if _, ok := p.target(name, args); ok {
			t.Errorf("unexpected %s", name)
		}
	}
}

func TestPersistentCostWindowAndNewAllowance(t *testing.T) {
	t.Run("unknown price before first call", func(t *testing.T) {
		cfg, s, o, n := scriptedPersistent(t)
		remote := false
		p := cfg.Providers["local"]
		p.Local = &remote
		cfg.Providers["local"] = p
		cfg.Agent.Autonomous.MaxCostUSD = .5
		got := RunPersistent(t.Context(), llm.New(), cfg, s, o)
		if got.Status != "limit" || got.Reason != "cost" || n.Load() != 0 {
			t.Fatal(got)
		}
	})
	t.Run("prior unknown does not prevent local resume", func(t *testing.T) {
		cfg, s, o, n := scriptedPersistent(t, "El far de Roses", persistentYes)
		o.Seed = PersistentResult{Calls: 3, Steps: 3, Status: "paused"}
		cfg.Agent.Autonomous.MaxCostUSD = .1
		got := RunPersistent(t.Context(), llm.New(), cfg, s, o)
		if got.Status != "done" || got.CostUSD != nil || n.Load() != 2 || got.Calls != 5 {
			t.Fatal(got)
		}
	})
	t.Run("tiny context", func(t *testing.T) {
		cfg, s, o, n := scriptedPersistent(t)
		o.Worker.ContextWindow = 320
		got := RunPersistent(t.Context(), llm.New(), cfg, s, o)
		if got.Status != "blocked" || got.Reason != "context" || n.Load() != 0 {
			t.Fatal(got)
		}
	})
	t.Run("role opt out", func(t *testing.T) {
		cfg, s, o, n := scriptedPersistent(t)
		no := false
		other := o.Worker
		other.LongRun = &no
		cfg.Roles = map[string]config.Role{"chat": o.Worker, "reviewer": other}
		for range 10 {
			got := RunPersistent(t.Context(), llm.New(), cfg, s, o)
			if got.Reason != "model" || n.Load() != 0 {
				t.Fatal(got)
			}
		}
	})
}

func TestPersistentMeteredWorkerStopsBeforeMoreTools(t *testing.T) {
	for _, report := range []bool{false, true} {
		var requests atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if requests.Add(1) > 1 {
				http.Error(w, "extra call", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			extra := ""
			if report {
				extra = `,"usage":{"prompt_tokens":300,"completion_tokens":12}`
			}
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"c1","type":"function","function":{"name":"write","arguments":"{\"path\":\"late.txt\",\"content\":\"changed\"}"}}]},"finish_reason":"tool_calls"}]` + extra + "}"))
		}))
		t.Cleanup(srv.Close)
		role := config.Role{Provider: "meter", Model: "paid", ContextWindow: 32768, MaxTokens: 2000}
		remote := false
		cfg := &config.Config{Roles: map[string]config.Role{"code": role}, Providers: map[string]config.Provider{"meter": {BaseURL: srv.URL + "/v1", Local: &remote}}}
		cfg.Agent.Autonomous.MaxCostUSD = .000001
		SetPrices(map[string]Price{"meter/paid": {In: 1, Out: 1}})
		defer SetPrices(nil)
		dir := t.TempDir()
		o := PersistentOptions{Worker: role, Dir: dir, Approve: func(context.Context, llm.ToolCall, string) bool { t.Error("approval after cap"); return true }}
		result := RunPersistent(t.Context(), llm.New(), cfg, PersistentSpec{Scope: "code", Minutes: 1, Rounds: 2, Task: "Write late.txt."}, o)
		if result.Status != "limit" || result.Reason != "cost" || requests.Load() != 1 {
			t.Fatalf("usage declared %v, got %+v and %d requests", report, result, requests.Load())
		}
		if _, e := os.Stat(filepath.Join(dir, "late.txt")); !os.IsNotExist(e) {
			t.Fatal("unreviewed late action")
		}
	}
}

func TestPersistentMutationIntentDurableBeforeWrite(t *testing.T) {
	for _, diskFull := range []bool{false, true} {
		dir := t.TempDir()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		p := persistentTools{scope: "code", cancel: cancel, limit: 1, opts: PersistentOptions{Dir: dir, Approve: func(context.Context, llm.ToolCall, string) bool { return true }}}
		var checkpoint []string
		p.record = func(files, checks []string) error {
			if _, err := os.Stat(filepath.Join(dir, "one.txt")); !os.IsNotExist(err) {
				t.Fatal("saved too late")
			}
			checkpoint = files
			if diskFull {
				return os.ErrPermission
			}
			return nil
		}
		var c llm.ToolCall
		c.Function.Name, c.Function.Arguments = "write", `{"path":"one.txt","content":"El far de Roses"}`
		if !p.approve(ctx, c, "test") {
			t.Fatal("approval missing")
		}
		_, _, e := p.exec(ctx, "write", c.Function.Arguments)
		if len(checkpoint) != 1 || checkpoint[0] != "one.txt" || p.failedSave != diskFull {
			t.Fatal(e, checkpoint)
		}
		_, statErr := os.Stat(filepath.Join(dir, "one.txt"))
		if diskFull && (e == nil || !os.IsNotExist(statErr) || ctx.Err() == nil) {
			t.Fatal("unrecorded edit")
		}
		if !diskFull {
			if e != nil || statErr != nil {
				t.Fatal(e, statErr)
			}
			if _, _, e = p.exec(ctx, "read", `{"path":"one.txt"}`); e == nil || !p.exhausted {
				t.Fatal("tool batch overran limit")
			}
			var out PersistentResult
			if _, gap := p.evidence(&out); gap != "readback" {
				t.Fatal("missing confirmation")
			}
			if !strings.Contains(persistentPrompt(PersistentSpec{}, out, nil), "one.txt") {
				t.Fatal("resume lacks file")
			}
		}
	}
}

func TestPersistentReviewUsesObservedSourceLast(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "temps.go")
	if err := os.WriteFile(path, []byte("func Celsi(f float64) float64 { return (f-32)*5/9 }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p := &persistentTools{scope: "inspect", session: t.Name(), opts: PersistentOptions{Dir: dir}}
	const request = `{"path":"temps.go"}`
	for i := 0; i < 2; i++ {
		if _, _, err := p.exec(t.Context(), "read", request); err != nil {
			t.Fatal(err)
		}
	}
	proof, gap := p.evidence(&PersistentResult{})
	if gap != "" || strings.Contains(proof, dir) || !strings.Contains(proof, "[read temps.go]") || strings.Contains(proof, "unchanged:") || !strings.Contains(proof, "(f-32)*5/9") {
		t.Fatalf("bad evidence %q (%s)", proof, gap)
	}
	spec := PersistentSpec{Scope: "inspect", Task: "Què calcula?", Criteria: []string{"Nom i fórmula."}}
	claim := strings.Repeat("x", 9100) + "END"
	data := persistentReviewInput(spec, []string{"En català"}, claim, proof)
	quoted, _ := json.Marshal(proof)
	if !strings.HasSuffix(data, string(quoted)+"}") || strings.Index(data, `"worker_claim":`) > strings.Index(data, `"evidence":`) || !strings.Contains(data, claim) {
		t.Fatal("wrong field order or truncated answer")
	}
	spec.Scope = "draft"
	data = persistentReviewInput(spec, nil, claim, claim)
	if strings.Count(data, claim) != 1 || strings.Contains(data, "worker_claim") {
		t.Fatal("duplicate deliverable")
	}
}

func TestPersistentWaitsForAServerThatRestarts(t *testing.T) {
	shortWaits(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Add(1)
		if n == 2 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		text := "El far de Roses"
		if n > 2 {
			text = persistentYes
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": text}, "finish_reason": "stop"}}})
	}))
	t.Cleanup(srv.Close)
	_, s, o, _ := scriptedPersistent(t)
	cfg := &config.Config{Providers: map[string]config.Provider{"local": {BaseURL: srv.URL + "/v1"}}}
	if v := RunPersistent(context.Background(), llm.New(), cfg, s, o); v.Status != "done" {
		t.Fatalf("%+v", v)
	}
}
