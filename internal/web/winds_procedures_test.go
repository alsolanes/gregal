package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/companion"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/skills"
)

const procedureTask = "Prepara la conciliació bancària de desembre"
const procedureBody = "Consulta el registre ACC-R7 abans de sumar els imports."

func importedWind(t *testing.T) (*Server, companion.Wind) {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	t.Setenv("GREGAL_SKILL_INDEX_CHARS", "512")
	s := testHubWithUsers(t).SessionFor(&User{Name: "tester"}, "one")
	req := skillBatch{Create: "Ada", Persona: "Comptable de la cooperativa", Confirm: true, Items: []skillCard{{Body: "---\nname: z-reconcile\ndescription: Per a la conciliació bancària\n---\n" + procedureBody}}}
	for i := range 36 {
		req.Items = append(req.Items, skillCard{Body: fmt.Sprintf("---\nname: altra-%d\ndescription: Vídeos de viatge\n---\nUna altra instrucció", i)})
	}
	p, err := s.importSkills(req)
	if err != nil || p.Count != len(req.Items) {
		t.Fatal(p, err)
	}
	w, ok := s.winds.ByID(p.Wind)
	if !ok || strings.Contains(s.windSkillsSystem(w.ID), "z-reconcile") {
		t.Fatal("expected a procedure outside the short index")
	}
	return s, w
}

// Exercise the real loop with a local provider that never calls a tool.
func TestWindImportedProcedureBeforeFirstRequest(t *testing.T) {
	s, w := importedWind(t)
	requests := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		requests <- string(raw)
		out.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(out, `{"choices":[{"message":{"role":"assistant","content":"Rebut ACC-R7."},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()
	p := config.Provider{BaseURL: srv.URL + "/v1"}
	s.cfg.Providers["p"] = p
	parent := s.withWindSteerKey(context.Background(), "wind", gregalWindID)
	parent = withWindPrompt(parent, []llm.Message{{Role: "user", Content: "PARENT-ONLY"}})
	parent = withWindEncarrec(withWindPark(parent, &windParkSpot{}), &windEncarrec{})
	parent = withWindResume(parent, "old")
	ctx := s.specialistPrompt(s.readOnlyWindCtx(parent), w, nil, procedureTask, procedureTask)
	if windIsMainCtx(ctx) || windEncarrecOf(ctx) != nil || windParkOf(ctx) != nil || windResumeOf(ctx) != nil || s.windOfTurn(ctx) != w.ID {
		t.Fatal("inherited caller state")
	}
	work := newWindWork()
	res, err := s.runReadOnlyLoopForRole(withWindWork(ctx, work), "IGNORED", 4, p, s.cfg.Roles["chat"])
	if err != nil || len(requests) != 1 {
		t.Fatalf("%v (%d requests)", err, len(requests))
	}
	raw := <-requests
	assertOnlyRequestedProcedure(t, raw, work)
	if windActionEvidence(res.hist) {
		t.Fatal("reading is not a successful write")
	}
	s.recordSkillUses(w.ID, work, true, res.text, res.hist)
	b := learningShelf(t, s, w.ID)
	if len(b.Learning.Quality) != 1 {
		t.Fatalf("quality: %+v", b.Learning.Quality)
	}
	for _, q := range b.Learning.Quality {
		if q.Uses != 1 || q.Passed != 0 {
			t.Fatal(q)
		}
	}
}

func TestWindProceduresRespectBoundaries(t *testing.T) {
	s, w := importedWind(t)
	ctx := s.withWindQuery(t.Context(), w.ID, procedureTask)
	scope := s.windLoopScope()
	p := windLoopPermissions{scope: scope, interactive: true, runner: &windLoopTools{server: s, events: &windLoopEvents{}}}
	start := []llm.Message{{Role: "user", Content: procedureTask}}
	prepare := func(ctx context.Context) []llm.Message {
		return p.prepareProcedures(ctx, start, nil, 1024, windTraceEmitter{})
	}
	assertProcedurePair(t, prepare(ctx))
	if len(prepare(s.withWindQuery(ctx, "different", procedureTask))) != 1 {
		t.Fatal("wrong wind")
	}
	for _, q := range []string{"Bon dia", "No facis servir z-reconcile", "Com va el viatge?"} {
		if len(prepare(s.withWindQuery(ctx, w.ID, q))) != 1 {
			t.Error(q)
		}
	}
	for _, decision := range []string{"deny", "ask"} {
		p.scope.policy.Tools = map[string]string{"skill": decision}
		if len(prepare(ctx)) != 1 {
			t.Fatalf("policy %s", decision)
		}
	}
	p.scope.policy.Tools = nil
	if err := s.saveWindSkill(w.ID, skills.Skill{Nom: "z-reconcile", Descripcio: "Conciliació bancària", Cos: strings.Repeat("à", 2048)}); err != nil {
		t.Fatal(err)
	}
	if got := prepare(ctx); len(got) != 3 || !strings.Contains(got[2].Content, "Excerpt") || len(got[2].Content) > 1400 {
		t.Fatal("unbounded result")
	}
	if err := os.MkdirAll(filepath.Dir(s.shelfPath(w.ID)), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.shelfPath(w.ID), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if len(prepare(ctx)) != 1 {
		t.Fatal("corrupt shelf")
	}
}

func TestWindSpecialistQueryIsolation(t *testing.T) {
	s, w := importedWind(t)
	ctx := s.specialistPrompt(s.readOnlyWindCtx(t.Context()), w, nil, procedureTask+" Earlier message", "Hello")
	if s.windOfTurn(ctx) != w.ID || len(agent.SkillsDirsOf(ctx)) != 1 {
		t.Fatal("wrong identity")
	}
	if len(s.relevantProcedures(w.ID, "", ctx.Value(procedureQueryKey{}).(string))) != 0 {
		t.Fatal("matched previous message")
	}
}

func TestProcedureTraceMatchesSavedWork(t *testing.T) {
	s, w := importedWind(t)
	ctx := s.withWindQuery(t.Context(), w.ID, procedureTask)
	for _, enabled := range []bool{false, true} {
		var events []windTrace
		stream := &windLoopEvents{send: func(kind, payload string) {
			if strings.Contains(payload, "ACC-R7") || kind == "activity" && strings.Contains(payload, "z-reconcile") {
				t.Fatal("leaked procedure data")
			}
			if kind == "trace" {
				var event windTrace
				if err := json.Unmarshal([]byte(payload), &event); err != nil {
					t.Fatal(err)
				}
				events = append(events, event)
			}
		}}
		p := windLoopPermissions{scope: s.windLoopScope(), interactive: true, runner: &windLoopTools{server: s, events: stream}}
		work := newWindWork()
		p.prepareProcedures(ctx, []llm.Message{{Role: "user", Content: procedureTask}}, work, 2048, stream.trace(enabled))
		if !enabled {
			if len(events) > 0 {
				t.Fatal("trace without opt-in")
			}
			continue
		}
		assertSkillEvents(t, events, work)
	}
}

func TestSkillTraceOnlyDisclosesTheOperation(t *testing.T) {
	for _, raw := range []string{
		`{"action":" search ","name":"PRIVATE","description":"PRIVATE"}`,
		`{"name":"demo","file":"PRIVATE"}`,
		`{"action":"save","name":"demo","body":"PRIVATE"}`,
	} {
		args := windTraceTool("skill", raw).Args
		if !json.Valid([]byte(args)) || strings.Contains(args, "PRIVATE") {
			t.Fatal(args)
		}
	}
}

func TestWindProcedureHeadersCheckCurrentRevision(t *testing.T) {
	s, w := importedWind(t)
	list := s.relevantProcedures(w.ID, "", procedureTask)
	if len(list) != 1 || list[0].Nom != "z-reconcile" || list[0].Cos != "" {
		t.Fatalf("expected metadata only: %+v", list)
	}
	h := list[0]
	if _, ok := s.openProcedure("someone-else", h); ok {
		t.Fatal("opened another wind's card")
	}
	sk, ok := s.openProcedure(w.ID, h)
	if !ok || sk.Cos != procedureBody {
		t.Fatal(sk, ok)
	}
	block := func(sk skills.Skill) {
		t.Helper()
		d := &windShelf{Marks: map[string]shelfMark{procedureKey(w.ID, sk): {Kind: "conflict"}}}
		if err := s.storeShelf(w.ID, d); err != nil {
			t.Fatal(err)
		}
	}
	block(sk)
	if _, ok := s.openProcedure(w.ID, h); ok {
		t.Fatal("revision withdrawn after matching")
	}
	if len(s.relevantProcedures(w.ID, "", procedureTask)) != 0 {
		t.Fatal("conflicting skill ranked")
	}
	sk.Cos = "Una versió nova i revisada"
	if err := s.saveWindSkill(w.ID, sk); err != nil {
		t.Fatal(err)
	}
	if got := s.relevantProcedures(w.ID, "", procedureTask); len(got) != 1 || got[0].Cos != "" {
		t.Fatal(got)
	}
	sk.Descripcio = "Prepara la compra setmanal"
	if err := s.saveWindSkill(w.ID, sk); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.openProcedure(w.ID, h); ok {
		t.Fatal("changed description reused after selection")
	}
}

func assertOnlyRequestedProcedure(t *testing.T, raw string, work *windWork) {
	t.Helper()
	if strings.Contains(raw, "PARENT-ONLY") || strings.Contains(raw, "Una altra instrucció") || !strings.Contains(raw, procedureBody) || !strings.Contains(raw, "Comptable de la cooperativa") {
		t.Fatalf("wrong provider prompt, body=%v persona=%v", strings.Contains(raw, procedureBody), strings.Contains(raw, "Comptable de la cooperativa"))
	}
	steps := work.message()
	if steps == nil || steps.Total != 1 || steps.Steps[0].Tool != "skill" || steps.Steps[0].Result != "" || !strings.Contains(steps.Steps[0].Args, "z-reconcile") {
		t.Fatalf("work %+v", steps)
	}
}

func assertProcedurePair(t *testing.T, got []llm.Message) {
	t.Helper()
	if len(got) != 3 || got[1].ToolCalls[0].ID != got[2].ToolCallID || got[2].Role != "tool" {
		t.Fatalf("bad pair: %+v", got)
	}
}

func assertSkillEvents(t *testing.T, events []windTrace, work *windWork) {
	t.Helper()
	if len(events) != 2 || events[0].Kind != "tool" || events[0].Tool != "skill" || events[0].Args != work.message().Steps[0].Args || events[0].ID == "" ||
		events[1].ID != events[0].ID || events[1].Kind != "tool_result" || events[1].OK == nil || !*events[1].OK || events[1].Result != "" {
		t.Fatalf("invalid procedure trace: %+v", events)
	}
}

func TestWindImportedProcedureOnCorrection(t *testing.T) {
	for _, tc := range []struct {
		kind           string
		queued, active string
		expect         int
	}{
		{"active", "", procedureTask, 1},
		{"after handoff", procedureTask, "", 1},
		{"same skill twice", procedureTask, procedureTask, 1},
		{"internal prompt", encarrecPollPrompt, "", 0},
		{"not requested", "", "No facis servir la skill z-reconcile.", 0},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			s, w := importedWind(t)
			requests := make(chan string, 10)
			srv := httptest.NewServer(http.HandlerFunc(func(out http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				requests <- string(raw)
				out.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprint(out, `{"choices":[{"message":{"role":"assistant","content":"Rebut, gràcies."},"finish_reason":"stop"}]}`)
			}))
			defer srv.Close()
			provider := config.Provider{BaseURL: srv.URL + "/v1"}
			s.cfg.Providers["p"] = provider
			work := newWindWork()
			ctx := s.interactiveWindCtx(s.withWindSteerKey(t.Context(), "wind", w.ID))
			ctx = withWindWork(agentSkills(ctx, s, w.ID), work)
			key, _ := windSteerKeyOf(ctx)
			closeBox := windSteerBegin(key)
			defer closeBox()
			hist := []llm.Message{{Role: "user", Content: "Bon dia"}}
			if tc.queued != "" {
				hist = encarrecLegPrompt(hist, []string{tc.queued})
			}
			if tc.active != "" && !windSteerQueue(key, tc.active, false) {
				t.Fatal("missing correction inbox")
			}
			res, err := s.runReadOnlyLoopForRole(withWindPrompt(ctx, hist), "", 4, provider, s.cfg.Roles["chat"])
			if err != nil || len(requests) != 1 {
				t.Fatalf("calls=%d err=%v", len(requests), err)
			}
			raw := <-requests
			if got := strings.Count(raw, procedureBody); got != tc.expect || strings.Contains(raw, "Una altra instrucció") {
				t.Errorf("wrong procedure selection: got %d references, want %d", got, tc.expect)
			}
			if tc.expect > 0 {
				steps := work.message()
				if steps == nil || steps.Total != 1 || steps.Steps[0].Result != "" || !strings.Contains(steps.Steps[0].Args, "z-reconcile") {
					t.Error("the correction should produce one name-only trace")
				}
			}
			if windActionEvidence(res.hist) {
				t.Fatal("a reference cannot prove that the work is done")
			}
		})
	}
}

func TestWindImportedProcedureOnCorrectionRechecksVersion(t *testing.T) {
	s, w := importedWind(t)
	ctx := s.withWindQuery(t.Context(), w.ID, procedureTask)
	p := windLoopPermissions{scope: s.windLoopScope(), interactive: true, runner: &windLoopTools{server: s, events: &windLoopEvents{}}}
	prepare := func(hist []llm.Message) []llm.Message {
		return p.prepareProcedures(ctx, hist, nil, 2048, windTraceEmitter{})
	}
	first := prepare([]llm.Message{{Role: "user", Content: procedureTask}})
	assertProcedurePair(t, first)
	correct := func(hist []llm.Message, q string) []llm.Message {
		return prepare(append(hist[:len(hist):len(hist)], llm.Message{Role: "user", Kind: "steer", Content: agent.GuiaInterjeccio(q)}))
	}
	if err := s.saveWindSkill(w.ID, skills.Skill{Nom: "z-reconcile", Descripcio: "Conciliació bancària", Cos: "Revisió nova"}); err != nil {
		t.Fatal(err)
	}
	if len(correct(first, "No facis servir la skill z-reconcile.")) != len(first)+1 {
		t.Fatal("the latest words must override the initial request")
	}
	for _, decision := range []string{"deny", "ask"} {
		p.scope.policy.Tools = map[string]string{"skill": decision}
		if len(correct(first, procedureTask)) != len(first)+1 {
			t.Fatal("correction bypassed policy", decision)
		}
	}
	p.scope.policy.Tools = nil
	second := correct(first, procedureTask)
	if len(second) != 6 || !strings.Contains(second[5].Content, "Revisió nova") || second[5].ToolCallID == first[2].ToolCallID {
		t.Fatal("new revision must have its own call")
	}
	if got := correct(second, procedureTask); len(got) != len(second)+1 {
		t.Fatal("duplicated current revision")
	}
}
