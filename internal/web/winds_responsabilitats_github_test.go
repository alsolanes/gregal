package web

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

const sampleRepo = "example/forge-runtime"
const releasePage = "https://github.com/" + sampleRepo + "/releases"

func releaseFixture(tag string, day int) string {
	return fmt.Sprintf(`{"tag_name":%q,"published_at":"2026-03-%02dT12:05:00Z","html_url":%q,"draft":false,"prerelease":false,"body":"Faster loading","download_count":45}`, tag, day, releasePage+"/tag/"+tag)
}

func TestRespReleaseURLs(t *testing.T) {
	for _, address := range []string{releasePage, releasePage + "/", releasePage + "/latest", "https://api.github.com/repos/" + sampleRepo + "/releases/latest"} {
		if got := respReleaseRepo("web:" + address); got != sampleRepo {
			t.Errorf("%s = %s", address, got)
		}
	}
	for _, key := range []string{"page:" + releasePage, "web:" + releasePage + "?page=2", "web:" + releasePage + "/tag/v1", "web:" + releasePage + ".atom", "web:https://github.com.evil.example/a/b/releases", "web:https://a@github.com/a/b/releases", "web:https://github.com/a/../releases", "web:https://api.github.com/repos/a/b/releases"} {
		if got := respReleaseRepo(key); got != "" {
			t.Errorf("rewrote %q to %q", key, got)
		}
	}
}

func TestRespReleaseProgress(t *testing.T) {
	observe := func(c respCursor, body string) respObservation {
		t.Helper()
		o, e := respObserveRelease(sampleRepo, c, []byte(body))
		if e != nil {
			t.Fatal(e)
		}
		return o
	}
	base := releaseFixture("v0.63.0", 12)
	start := observe(respCursor{}, base)
	if start.Changed || start.Excerpt != "" || start.Cursor.Release == nil {
		t.Fatal("baseline was not silent")
	}
	for _, next := range []string{
		strings.Replace(base, "45", "46", 1),
		strings.Replace(base, "Faster", "Slower", 1),
		releaseFixture("v0.63.0", 15), releaseFixture("v0.62.0", 11),
		releaseFixture("v0.60.0", 18), releaseFixture("v1.0.0", 8),
	} {
		got := observe(start.Cursor, next)
		if got.Changed || got.Cursor.Hash != start.Cursor.Hash || got.Cursor.Release.Published != start.Cursor.Release.Published {
			t.Errorf("spurious change: %+v", got)
		}
	}
	change := observe(start.Cursor, releaseFixture("v0.64.0", 14))
	if !change.Changed || !strings.Contains(change.Excerpt, releasePage+"/tag/v0.64.0") || !strings.Contains(change.Excerpt, "Faster loading") || strings.Contains(change.Excerpt, "download_count") {
		t.Fatalf("bad release: %+v", change)
	}
	for _, bad := range []string{"<html>", `{}`,
		strings.Replace(base, "draft\":false", "draft\":true", 1), strings.Replace(base, "prerelease\":false", "prerelease\":true", 1),
		strings.Replace(base, "github.com", "example.org", 1), strings.Replace(base, "/tag/v0.63", "/tag/v0.60", 1), strings.Replace(base, sampleRepo, "other/runtime", 1),
	} {
		if _, e := respObserveRelease(sampleRepo, start.Cursor, []byte(bad)); e == nil {
			t.Errorf("bad release accepted: %s", bad)
		}
	}
}

type releaseHTTP func(*http.Request) (*http.Response, error)

func (f releaseHTTP) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func checkReleaseRequest(t *testing.T, req *http.Request, etag string) {
	t.Helper()
	if req.URL.String() != "https://api.github.com/repos/"+sampleRepo+"/releases/latest" || req.Header.Get("If-None-Match") != etag || req.Header.Get("Authorization") != "" || req.Header.Get("Accept") != "application/vnd.github+json" {
		t.Errorf("bad request %v %v", req.URL, req.Header)
	}
}

// Recreate an existing watch with a stale pending HTML excerpt and old ETag,
// then drive the same job path as a real check, including the actual history.
func TestRespReleaseJob(t *testing.T) {
	s := respTestServer(t)
	model := &respModel{}
	model.install(t)
	id := respCreateWeb(t, s, releasePage)
	const key = "web:" + releasePage
	_, err := s.respUpdate(id, func(r *responsabilitat) error {
		r.Cursors = map[string]respCursor{key: {Hash: "old", Snapshot: "Issues 12\nv0.60.0", ETag: "oldHTML"}}
		r.Pending = []respChange{{Source: key, Hash: "stale", Excerpt: "v0.60.0"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	prev := respHTTP
	t.Cleanup(func() { respHTTP = prev })
	body, status, etag := releaseFixture("v0.63.0", 12), 200, ""
	respHTTP = &http.Client{Transport: releaseHTTP(func(req *http.Request) (*http.Response, error) {
		checkReleaseRequest(t, req, etag)
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{"Etag": {"json-tag"}}}, nil
	})}
	tick := func() string {
		t.Helper()
		run, e := s.runJob(id, false)
		if e != nil {
			t.Fatal(e)
		}
		return run.Output
	}
	if tick() != "" || model.count() != 0 || len(respLoad(t, s, id).Pending) != 0 {
		t.Fatal("old notice leaked")
	}
	etag = "json-tag"
	status = 304
	tick()
	status = 429
	tick()
	cur := respLoad(t, s, id).Cursors[key]
	if cur.Error == "" || cur.Release.Tag != "v0.63.0" {
		t.Fatalf("failed fetch lost known version: %+v", cur)
	}
	status = 200
	body = strings.Replace(body, "45", "57", 1)
	tick()
	if model.count() != 0 {
		t.Fatal("mutable metadata caused a notification")
	}
	body = releaseFixture("v0.64.0", 15)
	model.say("**Forge v0.60.0** ja és aquí. [Notes](" + releasePage + "/tag/v0.60.0)")
	msg := tick()
	if model.count() != 1 || !strings.Contains(model.lastBrief(), "NEW STABLE RELEASE "+sampleRepo+" v0.64.0") || strings.Contains(model.lastBrief(), "v0.60.0") || !strings.Contains(msg, releasePage+"/tag/v0.64.0") || strings.Contains(msg, "v0.60.0") {
		t.Fatalf("wrong release: %q, calls %d", msg, model.count())
	}
	tick()
	if model.count() != 1 {
		t.Fatal("published twice")
	}
}

func releaseWithBlog(t *testing.T) (*responsabilitat, respChange) {
	t.Helper()
	src := respSource{Kind: "web", URL: releasePage}
	key := src.key()
	base, e := respObserveRelease(sampleRepo, respCursor{}, []byte(releaseFixture("v0.63.0", 12)))
	if e != nil {
		t.Fatal(e)
	}
	c := base.Cursor
	other := respChange{Source: "web:https://example.com/blog", Hash: "blog"}
	latest := respChange{Source: key, Hash: respHash(key, c.Hash)}
	r := &responsabilitat{Sources: []respSource{src}, Cursors: map[string]respCursor{key: c}, Pending: []respChange{{Source: key, Hash: "older"}, other, latest}}
	r.dropSupersededReleases(key, c)
	if len(r.Pending) != 2 || r.Pending[1] != latest || r.Pending[0] != other {
		t.Fatal("failed to supersede only stale versions")
	}
	return r, other
}

func TestRespReleaseDeferred(t *testing.T) {
	r, other := releaseWithBlog(t)
	key := r.Sources[0].key()
	c := r.Cursors[key]
	failed := c
	failed.Error = "rate limited"
	r.Cursors[key] = failed
	if ready := r.readyChanges(); len(ready) != 1 || ready[0] != other || len(r.Pending) != 2 {
		t.Fatal("failed recheck must hold only its own pending notice")
	}
	r.Cursors[key] = c
	if len(r.readyChanges()) != 2 {
		t.Fatal("lost notice after retry")
	}
	back, err := respObserveRelease(sampleRepo, c, []byte(releaseFixture("v0.60.0", 18)))
	if err != nil {
		t.Fatal(err)
	}
	r.Cursors[key] = back.Cursor
	if got := r.readyChanges(); len(got) != 1 || got[0] != other {
		t.Fatal("queued release is no longer the official latest")
	}
	again, err := respObserveRelease(sampleRepo, back.Cursor, []byte(releaseFixture("v0.63.0", 12)))
	if err != nil || again.Changed || again.Cursor.ReleaseBehind {
		t.Fatal("re-pinning the known release should only lift the hold")
	}
}

func TestRespReleaseMixed(t *testing.T) {
	r, other := releaseWithBlog(t)
	c := r.Cursors[r.Sources[0].key()]
	blog := "- A new unrelated post."
	for _, line := range []string{"Forge v0.60 ja és aquí", "Nova versió de Forge!", "**Forge**\n\nAra hi ha la v0.60.0", "## Forge\nTens la versió local."} {
		if got, _ := r.groundReleaseOutput(line+"\n"+blog, "", []respChange{other}); got != blog {
			t.Errorf("unsupported claim: %q", got)
		}
	}
	if out, _ := r.groundReleaseOutput("Forge ja està instal·lat", "", nil); out != "" {
		t.Error(out)
	}
	out, proposal := r.groundReleaseOutput(blog+"\n- **Forge v0.60.0** released", "Update Forge to v0.60.0", []respChange{other})
	if out != blog || proposal != "" {
		t.Fatal(out, proposal)
	}
	good := "- [Forge v0.63.0](" + c.Release.Link + ") Faster loading."
	if got, _ := r.groundReleaseOutput(good, "", r.Pending); got != good {
		t.Fatal(got)
	}
	for _, line := range []string{"Forge v0.63.0 ja està instal·lat. " + c.Release.Link, "Forge v0.63.0 installed " + c.Release.Link, "Forge v0.60.0 is here, later v0.63.0 " + c.Release.Link, "Forge v0.63.0-rc1 " + c.Release.Link} {
		got, _ := r.groundReleaseOutput(blog+"\n"+line, "", r.Pending)
		if got != blog+"\n- ["+sampleRepo+" v0.63.0]("+c.Release.Link+")" {
			t.Error(got)
		}
	}
}

func TestRespLongPage(t *testing.T) {
	middle := strings.Repeat("Un altre paràgraf de les notes completes.\n", 630)
	news := "Això sí que és nou."
	old := "Issues 11\n" + middle + "Vella versió 0.60.0"
	fresh := strings.Replace(old, "Issues 11", "Issues 12", 1)
	base := respTextObservation(respCursor{}, old, false)
	for _, prev := range []respCursor{base.Cursor, {Hash: respHash(old), Snapshot: trimRunes(old, respSnapshot)}} {
		got := respTextObservation(prev, fresh, false)
		if !got.Changed || got.Excerpt != "New or changed:\nIssues 12\n\nNo longer there:\nIssues 11" {
			t.Errorf("old lines resurfaced: %.200s", got.Excerpt)
		}
		got = respTextObservation(got.Cursor, fresh+"\n"+news, false)
		if !got.Changed || got.Excerpt != "New or changed:\n"+news {
			t.Errorf("lost tail: %.200s", got.Excerpt)
		}
	}
}
