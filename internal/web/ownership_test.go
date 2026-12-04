package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/ownership"
)

func ownershipServer(t *testing.T, reply string) *Server {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	s.cwd = t.TempDir()
	ownershipChatTest = func(_ context.Context, system, user string) (string, error) { return reply, nil }
	t.Cleanup(func() { ownershipChatTest = nil })
	return s
}

func ownershipDo(t *testing.T, h http.HandlerFunc, method, body string) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(method, "/x?due=1", strings.NewReader(body)))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func gitRepo(t *testing.T, dir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	for _, args := range [][]string{
		{"init", "-q"}, {"config", "user.email", "me@example.com"}, {"config", "user.name", "Me"},
		{"config", "commit.gpgsign", "false"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	_ = os.MkdirAll(filepath.Join(dir, "app"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "app", "queue.go"), []byte("package app\n"), 0o644)
	for _, args := range [][]string{{"add", "."}, {"commit", "-q", "-m", "inici"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "app", "queue.go"), []byte("package app\n\nvar q = make(chan int, 100)\n"), 0o644)
}

func TestOwnershipExplainEndpoint(t *testing.T) {
	s := ownershipServer(t, `[{"file":"app/queue.go","line":3,"why":"Absorbeix pics.","concept":"cua"}]`)
	gitRepo(t, s.cwd)
	code, out := ownershipDo(t, s.handleOwnershipExplain, "POST", "")
	if code != 200 {
		t.Fatalf("explain %d %v", code, out)
	}
	notes := out["notes"].([]any)
	if len(notes) != 1 || notes[0].(map[string]any)["why"] != "Absorbeix pics." {
		t.Fatalf("notes %v", notes)
	}
	if code, _ := ownershipDo(t, s.handleOwnershipExplain, "POST", `{"base":"--output=/tmp/x"}`); code != 400 {
		t.Fatalf("a dangerous ref must be refused, got %d", code)
	}
	if code, _ := ownershipDo(t, s.handleOwnershipExplain, "GET", ""); code != 405 {
		t.Fatalf("GET %d", code)
	}
}

func TestOwnershipQuestionsAnswerAndMap(t *testing.T) {
	s := ownershipServer(t, `[{"text":"Per què una cua aquí?","kind":"why","file":"app/queue.go","expected":"absorbir pics"}]`)
	gitRepo(t, s.cwd)
	code, out := ownershipDo(t, s.handleOwnershipQuestions, "POST", `{}`)
	if code != 200 {
		t.Fatalf("generate %d %v", code, out)
	}
	qs := out["questions"].([]any)
	if len(qs) != 1 {
		t.Fatalf("questions %v", qs)
	}
	q := qs[0].(map[string]any)
	if _, leaked := q["expected"]; leaked {
		t.Fatal("the expected answer must not be shown before answering")
	}
	_, out = ownershipDo(t, s.handleOwnershipQuestions, "GET", "")
	if len(out["questions"].([]any)) != 1 {
		t.Fatalf("due %v", out)
	}

	ownershipChatTest = func(context.Context, string, string) (string, error) {
		return `{"correct":true,"feedback":"Exacte."}`, nil
	}
	code, out = ownershipDo(t, s.handleOwnershipAnswer, "POST", `{"id":"`+q["id"].(string)+`","answer":"per absorbir pics"}`)
	if code != 200 || out["correct"] != true || out["box"].(float64) != 2 {
		t.Fatalf("answer %d %v", code, out)
	}
	if code, _ := ownershipDo(t, s.handleOwnershipAnswer, "POST", `{"id":"q-nope","answer":"x"}`); code != 404 {
		t.Fatalf("unknown id %d", code)
	}
	if code, _ := ownershipDo(t, s.handleOwnershipAnswer, "POST", `{"id":"x"}`); code != 400 {
		t.Fatalf("missing answer %d", code)
	}
	checkOwnershipMap(t, s)
}

// checkOwnershipMap desa una decisió i comprova que el mapa l'apunta al
// mòdul, amb la defensa i les línies.
func checkOwnershipMap(t *testing.T, s *Server) {
	t.Helper()
	d, _ := ownership.ParseDecision(`{"question":"Quina cua?","options":[{"label":"Canal"},{"label":"Redis"}],"files":["app/queue.go"]}`)
	d.Chosen, d.Reason = "Canal", "prototip"
	if _, err := ownership.WriteADR(s.cwd, d); err != nil {
		t.Fatal(err)
	}
	code, out := ownershipDo(t, s.handleOwnershipMap, "GET", "")
	if code != 200 {
		t.Fatalf("map %d %v", code, out)
	}
	mods := out["map"].(map[string]any)["modules"].([]any)
	app := mods[0].(map[string]any)
	if app["name"] != "app" || len(app["adrs"].([]any)) != 1 || app["last_defended"] == nil || app["lines"].(float64) == 0 {
		t.Fatalf("module %v", app)
	}
	if len(out["decisions"].([]any)) != 1 {
		t.Fatalf("decisions %v", out["decisions"])
	}
}
