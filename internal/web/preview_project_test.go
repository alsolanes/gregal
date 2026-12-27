package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

func TestProjectBrowserChecksStayLocalAndClose(t *testing.T) {
	proj, repo := projectesTest(t)
	s, _ := exportTestServer(t)
	s.mu.Lock()
	s.cwd = repo
	s.mu.Unlock()
	ctx := s.interactiveWindCtx(context.Background())
	d := filepath.Join(proj, "test-page")
	if err := os.MkdirAll(d, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "index.html"), []byte("<title>ok</title>"), 0644); err != nil {
		t.Fatal(err)
	}
	var session windSiteChecks
	defer session.close()
	for _, bad := range []string{"../index.html", "test-page/../index.html", "/etc/private.html", "test-page/.env", "test-page/private.yaml", "test-page/missing.html"} {
		if _, err := session.prepare(ctx, s, `{"action":"open","url":"project:`+bad+`"}`); err == nil {
			t.Fatalf("allowed %s", bad)
		}
	}
	out, err := session.prepare(ctx, s, `{"action":"open","url":"project:test-page/index.html#menu"}`)
	if err != nil {
		t.Fatal(err)
	}
	var req struct{ URL string }
	if json.Unmarshal([]byte(out), &req) != nil || !loopbackURL(req.URL) || !strings.HasSuffix(req.URL, "#menu") || strings.Contains(out, s.previewBase()) {
		t.Fatalf("invalid check: %s", out)
	}
	c := http.Client{Timeout: 2 * time.Second}
	for _, want := range []struct {
		url  string
		code int
	}{{req.URL, 200}, {strings.Replace(req.URL, "index.html", ".env", 1), 404}, {strings.Replace(req.URL, "/site/", "/x/", 1), 404}} {
		res, err := c.Get(want.url)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		if err := res.Body.Close(); err != nil {
			t.Error(err)
		}
		if res.StatusCode != want.code || (want.code == 200 && !strings.Contains(string(body), "ok")) {
			t.Fatalf("HTTP %d %q", res.StatusCode, body)
		}
	}
	session.close()
	if res, err := c.Get(req.URL); err == nil {
		if err := res.Body.Close(); err != nil {
			t.Error(err)
		}
		t.Fatal("check server still listening")
	}
}

func TestSitePreviewIsolationAndReviewedCopy(t *testing.T) {
	proj, _ := projectesTest(t)
	s, h := exportTestServer(t)
	t.Setenv("GREGAL_PUBLIC_URL", "")
	put := func(p, body string) {
		t.Helper()
		dest := filepath.Join(proj, p)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	put("project-one/index.html", "<h1>Test site</h1>")
	put("project-one/.env", "ignored")
	put("project-one/.git/index.html", "ignored")
	put("project-one/private.txt", "ignored")
	put("project-one/node_modules/a.js", "ignored")
	put("project-one/css/portal.css", "body{}")
	put("project-two/index.html", "other")
	put("index.html", "standalone")
	root := s.previewRoots()[0]
	link := s.sitePreviewURL(root, "project-one/index.html")
	if link == "" || strings.HasPrefix(link, s.previewBase()) {
		t.Fatalf("unscoped link")
	}
	for _, p := range []string{link, strings.TrimSuffix(link, "index.html") + "css/portal.css"} {
		if rec := exportDo(h, "GET", p, ""); rec.Code != 200 {
			t.Fatalf("%s HTTP %d: %s", p, rec.Code, rec.Body)
		}
	}
	for _, p := range []string{
		strings.Replace(link, "project-one", "project-two", 1), strings.TrimSuffix(link, "index.html"),
		strings.Replace(link, "index.html", ".env", 1), strings.Replace(link, "index.html", "private.txt", 1),
		strings.Replace(link, "index.html", "..%2fproject-two%2findex.html", 1), strings.Replace(link, "index.html", "..%5cproject-two%5cindex.html", 1),
		strings.Replace(link, "index.html", "node_modules/a.js", 1), strings.Replace(link, "index.html", ".git/index.html", 1),
		strings.Replace(link, "project-one/", "", 1), strings.Replace(link, "projectes/", "carpeta/", 1),
	} {
		if rec := exportDo(h, "GET", p, ""); rec.Code == 200 {
			t.Fatalf("preview escaped: %s", p)
		}
	}
	body := func(p, digest string) string {
		raw, _ := json.Marshal(map[string]string{"kind": "preview", "preview_path": p, "confirm": digest, "title": "Test"})
		return string(raw)
	}
	if rec := exportDo(h, "POST", "/api/shares/site", body(s.previewBase()+"projectes/project-one/index.html", "")); rec.Code == 200 {
		t.Fatal("root capability accepted")
	}
	review := func(link string) siteCopyManifest {
		rec := exportDo(h, "POST", "/api/shares/site", body(link, ""))
		var m siteCopyManifest
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &m) != nil || m.Confirm == "" || m.Days != 7 {
			t.Fatalf("manifest %d: %s", rec.Code, rec.Body)
		}
		return m
	}
	if m := review(s.sitePreviewURL(root, "index.html")); len(m.Paths) != 1 {
		t.Fatal("single file included other sites")
	}
	manifest := review(link)
	if strings.Join(manifest.Paths, ",") != "css/portal.css,index.html" || len(listShares(s.usuari())) != 0 {
		t.Fatal("invalid review or premature sharing")
	}
	put("project-one/index.html", "new")
	publishSite(t, h, body(link, manifest.Confirm), 409)
	m := review(link)
	resp := publishSite(t, h, body(link, m.Confirm), 200)
	if resp.Expires == nil || resp.Files != 2 || resp.Public {
		t.Fatalf("unexpected receipt: %#v", resp)
	}
	put("project-one/index.html", "newer")
	if got := exportDo(h, "GET", resp.Path, ""); got.Code != 200 || !strings.Contains(got.Body.String(), "new") || strings.Contains(got.Body.String(), "newer") {
		t.Fatal("copy followed private changes")
	}
	if got := exportDo(h, "GET", resp.Path+"private.txt", ""); got.Code == 200 {
		t.Fatal("private file shared")
	}
}

func TestWebCardReceiptAndHistory(t *testing.T) {
	proj, _ := projectesTest(t)
	s, _ := exportTestServer(t)
	d := filepath.Join(proj, "test-page")
	_ = os.MkdirAll(d, 0755)
	_ = os.WriteFile(filepath.Join(d, "index.html"), []byte("ok"), 0644)
	var c llm.ToolCall
	c.ID = "1"
	c.Function.Name = "write"
	c.Function.Arguments = `{"path":"test-page/index.html"}`
	hist := []llm.Message{{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, {Role: "tool", ToolCallID: "1", Content: "ok"}}
	fake := "Fet.\n\n```gregal-web\n{\"url\":\"/p/deadbeef/projectes/no/index.html\"}\n```"
	card := s.windWebReply(time.Now().Add(-time.Second), fake, hist)
	if !strings.Contains(card, "projectes/test-page/index.html") || strings.Contains(card, "deadbeef") || strings.Contains(card, s.previewBase()) {
		t.Fatalf("bad preview: %s", card)
	}
	turns := windChatTurns([]llm.Message{{Role: "user", Content: "fes una web"}, {Role: "assistant", Content: card}}, 0)
	if len(turns) != 2 || strings.Contains(turns[1].Content, "/p/") || strings.Contains(turns[1].Content, "gregal-web") {
		t.Fatal("model received a private preview")
	}
	c.Function.Name = "publish"
	c.Function.Arguments = `{"dir":"test-page","visibility":"lan"}`
	hist = append(hist, llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}, llm.Message{Role: "tool", ToolCallID: "1", Content: "Publicat · lan\nLink: http://localhost/share/test-page/"})
	got := s.windWebReply(time.Now().Add(-time.Second), fake, hist)
	if strings.Count(got, "```gregal-web") != 1 || !strings.Contains(got, "/share/test-page/") || !strings.Contains(got, `"access":"lan"`) || strings.Contains(got, "/p/") {
		t.Fatalf("bad site card: %s", got)
	}
	hist[1].Content = "ERROR: no edits"
	hist[3].Content = "ERROR: not published"
	if got := s.windWebReply(time.Now().Add(-time.Second), fake, hist); got != "Fet." {
		t.Fatalf("card after failed action: %s", got)
	}
}
