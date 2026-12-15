package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func posterCall(s *Server, path, method string, body any) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	encoded, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/api/design/"+path, bytes.NewReader(encoded))
	switch path {
	case "layout":
		s.handleDesignLayout(rec, req)
	case "ideas":
		s.handleDesignIdeas(rec, req)
	case "illustration":
		s.handleDesignIllustration(rec, req)
	default:
		s.handleDesignReferences(rec, req)
	}
	return rec
}

const examplePoster = `{"title":"El riu","colors":["#112233","#fefefe","#cc3311"],"marks":["circle 5 5 80 80 1"],"illustration":"Print"}`

func checkPosterPayload(t *testing.T, raw []byte) {
	t.Helper()
	var msg struct{ Messages []struct{ Content string } }
	if json.Unmarshal(raw, &msg) != nil || len(msg.Messages) != 2 {
		t.Error("wrong message count")
		return
	}
	var req posterRequest
	if json.Unmarshal([]byte(msg.Messages[1].Content), &req) != nil || req.Reference == nil || req.Reference.Placement != "right" || req.Width != 1200 || req.Variation != 42 || req.Brief != "El riu" || req.Style != "cubisme" {
		t.Error("missing poster inputs")
	}
}

func testPosterProvider(t *testing.T, chats, pics, other *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		for _, secret := range []string{"private-session", "target", "credential", "tools", "image_url", "local.png", "base64"} {
			if strings.Contains(string(raw), secret) {
				t.Errorf("unexpected context %q", secret)
			}
		}
		switch r.URL.Path {
		case "/v1/chat/completions":
			chats.Add(1)
			checkPosterPayload(t, raw)
			_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, examplePoster)
		case "/v1/images/generations":
			pics.Add(1)
			if !bytes.Contains(raw, []byte("Print")) || bytes.Contains(raw, []byte("El riu")) {
				t.Error("only the chosen illustration prompt should be sent")
			}
			if bytes.Contains(raw, []byte("return link")) {
				_, _ = fmt.Fprintf(w, `{"data":[{"url":"http://%s/unrequested"}]}`, r.Host)
				return
			}
			_, _ = io.WriteString(w, `{"data":[{"b64_json":"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="}]}`)
		default:
			other.Add(1)
			w.WriteHeader(404)
		}
	}))
}

func getPosterTargets(t *testing.T, s *Server, url string) map[string]posterModel {
	t.Helper()
	res := posterCall(s, "ideas", "GET", nil)
	var models map[string]posterModel
	if json.Unmarshal(res.Body.Bytes(), &models) != nil || res.Code != 200 || models["chat"].Target == "" || models["image"].Target == "" || models["chat"].Target == models["image"].Target || strings.Contains(res.Body.String(), url) || strings.Contains(res.Body.String(), "credential") {
		t.Fatal("model information exposure or missing target")
	}
	return models
}

func checkPosterPlan(t *testing.T, s *Server, models map[string]posterModel, pics *atomic.Int32) posterRequest {
	t.Helper()
	q := posterRequest{Target: models["chat"].Target, Language: "ca", Width: 1200, Height: 900, Brief: "El riu", Style: "cubisme", Variation: 42, Reference: &posterReference{
		Colors: []string{"#112233", "#fefefe", "#cc3311"}, Density: "quiet", Placement: "right",
	}}
	if r := posterCall(s, "ideas", "POST", q); r.Code != 200 || !strings.Contains(r.Body.String(), "El riu") {
		t.Fatalf("proposal %d %s", r.Code, r.Body.String())
	}
	if pics.Load() != 0 {
		t.Error("unexpected image charge")
	}
	if r := posterCall(s, "ideas", "POST", map[string]string{"image": "local.png"}); r.Code != 400 {
		t.Errorf("image accepted, %d", r.Code)
	}
	q.Reference.Colors[2] = "rgb(1,2,3)"
	if r := posterCall(s, "ideas", "POST", q); r.Code != 400 {
		t.Errorf("invalid reference, %d", r.Code)
	}
	q.Reference = nil
	q.Target = models["image"].Target
	if r := posterCall(s, "ideas", "POST", q); r.Code != 409 {
		t.Errorf("target substitution, %d", r.Code)
	}
	q.Target = models["chat"].Target
	return q
}

func TestPosterModelBoundaries(t *testing.T) {
	var chats, pics, other atomic.Int32
	backend := testPosterProvider(t, &chats, &pics, &other)
	defer backend.Close()
	s, _ := companionTestServer(t)
	s.cfg.Providers["local"] = config.Provider{BaseURL: backend.URL + "/v1", APIKey: "credential"}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "my-local-model"}
	s.cfg.Roles["image"] = config.Role{Provider: "local", Model: "illustrator"}
	s.convo = []llm.Message{{Role: "user", Content: "private-session"}}
	models := getPosterTargets(t, s, backend.URL)
	q := checkPosterPlan(t, s, models, &pics)
	art := map[string]string{"target": models["image"].Target, "prompt": "Print", "shape": "landscape"}
	if r := posterCall(s, "illustration", "POST", art); r.Code != 200 || r.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("illustration %d", r.Code)
	}
	art["prompt"] = "Print return link"
	if r := posterCall(s, "illustration", "POST", art); r.Code != 502 {
		t.Error("model URL should not be fetched")
	}
	s.cfg.Providers["local"] = config.Provider{BaseURL: backend.URL + "/moved"}
	if r := posterCall(s, "ideas", "POST", q); r.Code != 409 {
		t.Error("chat endpoint changed")
	}
	if r := posterCall(s, "illustration", "POST", art); r.Code != 409 {
		t.Error("image endpoint changed")
	}
	if chats.Load() != 1 || pics.Load() != 2 || other.Load() != 0 || len(s.convo) != 1 {
		t.Error("unexpected model calls or history change")
	}
}

func TestPosterValidation(t *testing.T) {
	for _, valid := range []string{examplePoster, "\x60\x60\x60json\n" + examplePoster + "\n\x60\x60\x60"} {
		if plan, ok := parsePosterPlan(valid); !ok || plan.Title != "El riu" || len(plan.Marks) != 1 {
			t.Error("missing parsed plan")
		}
	}
	for _, invalid := range []string{"", examplePoster + examplePoster, strings.Replace(examplePoster, "El riu", " ", 1), strings.Replace(examplePoster, "#cc3311", "url()", 1), strings.Replace(examplePoster, "Print", strings.Repeat("x", 721), 1)} {
		if _, ok := parsePosterPlan(invalid); ok {
			t.Error("bad output accepted")
		}
	}
	s, _ := companionTestServer(t)
	for _, q := range []string{"", "?q=travel&page=-1", "?q=m&page=bad", "?q=m&page=101", "?img=https://example.invalid/any.png", "?img=https://upload.wikimedia.org/not-commons/test.jpg"} {
		if r := posterCall(s, "references"+q, "GET", nil); r.Code/100 == 2 {
			t.Errorf("unexpected reference query %s", q)
		}
	}
	if r := posterCall(s, "illustration", "GET", nil); r.Code != 405 {
		t.Error("wrong method accepted")
	}
}

func TestDesignCarousel(t *testing.T) {
	q := posterRequest{Width: 1080, Height: 1080, Language: "ca", Pages: 3}
	if !q.valid() || !strings.Contains(q.instructions(), "exactly 2 more entries") {
		t.Fatal("missing instructions")
	}
	q.Pages = 9
	if q.valid() {
		t.Fatal("oversized carousel")
	}
	p := posterPlan{Title: "Sorra", Following: []posterPage{{Title: "Mar"}, {Title: "Cel"}}}
	if !p.complete(3) || p.complete(1) || p.complete(4) {
		t.Fatal("incorrect page count")
	}
	for _, bad := range []string{" sorra ", "MAR", "", strings.Repeat("X", 361), "a\x00"} {
		p.Following[1].Title = bad
		if p.complete(3) {
			t.Fatalf("bad carousel title %q", bad)
		}
	}
}

func TestDesignProjectPages(t *testing.T) {
	surface := `{"background":"#fefefe","layers":[{"kind":"photo","source":"@0"}]}`
	project := `{"document":{"title":"El riu","version":2,"width":1200,"height":1200,"pageIndex":1,"images":["data:image/png;base64,AAAA"],"pages":[` + surface + "," + surface + `]}}`
	m, _, ok := parseDesignUpload([]byte(project))
	if !ok || m.Pages != 2 {
		t.Fatal("shared picture was rejected")
	}
	for _, invalid := range []string{
		strings.Replace(project, "@0", "@1", 1), strings.Replace(project, "@0", "https://example.invalid/image", 1),
		strings.Replace(project, `"pageIndex":1`, `"pageIndex":2`, 1),
		strings.Replace(project, `"pageIndex":1,`, "", 1), strings.Replace(project, "data:image/png;", "data:image/svg+xml;", 1),
		strings.Replace(project, surface, strings.Repeat(surface+",", 63)+surface, 1),
	} {
		if _, _, ok := parseDesignUpload([]byte(invalid)); ok {
			t.Error("invalid page accepted")
		}
	}
}
