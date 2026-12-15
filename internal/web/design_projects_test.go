package web

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const sampleDesign = `{"version":1,"title":"Una nit de jazz","width":1080,"height":1350,"background":"#234567","layers":[]}`

func designRequest(s *Server, method, id, rev, doc string) *httptest.ResponseRecorder {
	raw := ""
	if doc != "" {
		raw = `{"document":` + doc + "}"
	}
	r := httptest.NewRequest(method, "/api/design/projects?id="+id, strings.NewReader(raw))
	if rev != "" {
		r.Header.Set("If-Match", `"`+rev+`"`)
	}
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.handleDesignProjects(w, r)
	return w
}

func TestDesignProjectsPortablePrivateAndVersioned(t *testing.T) {
	s := goalTestServer(t)
	s.user = &User{Name: "anna maria"}
	if rec := designRequest(s, "GET", "", "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"projects":[]`) {
		t.Fatal(rec.Body.String())
	}
	rec := designRequest(s, "POST", "", "", sampleDesign)
	var created designMeta
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &created) != nil || created.Revision == "" {
		t.Fatal(rec.Code, rec.Body.String())
	}
	id := created.ID
	if rec := designRequest(s, "GET", id, "", ""); rec.Code != 200 || rec.Body.String() != sampleDesign || rec.Header().Get("ETag") != `"`+created.Revision+`"` {
		t.Fatal("failed round-trip")
	}
	if rec := designRequest(s, "GET", "", "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), created.Title) || strings.Contains(rec.Body.String(), "layers") {
		t.Fatal("gallery should return metadata only")
	}
	s.user = &User{Name: "anna-maria"}
	if rec := designRequest(s, "GET", id, "", ""); rec.Code != 404 {
		t.Fatal("read someone else's project")
	}
	if rec := designRequest(s, "DELETE", id, created.Revision, ""); rec.Code != 404 {
		t.Fatal("deleted someone else's project")
	}
	s.user = &User{Name: "anna maria"}
	if rec := designRequest(s, "POST", id, "", sampleDesign); rec.Code != 412 {
		t.Fatal("updated without revision")
	}
	var wg sync.WaitGroup
	answers := make(chan *httptest.ResponseRecorder, 2)
	for _, title := range []string{"Concert", "Festival"} {
		wg.Go(func() {
			answers <- designRequest(s, "POST", id, created.Revision, strings.Replace(sampleDesign, created.Title, title, 1))
		})
	}
	wg.Wait()
	close(answers)
	var updated designMeta
	var conflicts int
	for answer := range answers {
		switch answer.Code {
		case 200:
			if json.Unmarshal(answer.Body.Bytes(), &updated) != nil {
				t.Fatal("missing updated version")
			}
		case 412:
			conflicts++
		default:
			t.Fatal(answer.Code)
		}
	}
	if conflicts != 1 || updated.Revision == "" || updated.Revision == created.Revision {
		t.Fatal("lost concurrent change")
	}
	if rec := designRequest(s, "DELETE", id, created.Revision, ""); rec.Code != 412 {
		t.Fatal("stale deletion")
	}
	if rec := designRequest(s, "DELETE", id, updated.Revision, ""); rec.Code != 204 {
		t.Fatal("delete failed")
	}
	if rec := designRequest(s, "GET", id, "", ""); rec.Code != 404 {
		t.Fatal("delete did not persist")
	}
}

func TestDesignProjectsRejectInvalidFiles(t *testing.T) {
	s := goalTestServer(t)
	for _, doc := range []string{`{}`, strings.Replace(sampleDesign, "1080", "8000", 1), strings.Replace(sampleDesign, "[]", "null", 1),
		strings.Replace(sampleDesign, "[]", `[{"kind":"photo","source":"https://example.com"}]`, 1),
		strings.Replace(sampleDesign, "[]", "["+strings.Repeat(`{"kind":"text"},`, 80)+`{"kind":"text"}]`, 1)} {
		if rec := designRequest(s, "POST", "", "", doc); rec.Code != 400 {
			t.Fatal("unsafe or malformed project accepted", rec.Code)
		}
	}
	if rec := designRequest(s, "GET", "../escape", "", ""); rec.Code != 400 {
		t.Fatal("invalid id")
	}
	if rec := designRequest(s, "DELETE", "", "", ""); rec.Code != 400 {
		t.Fatal("no selection")
	}
	rec := designRequest(s, "POST", "", "", sampleDesign)
	var m designMeta
	if json.Unmarshal(rec.Body.Bytes(), &m) != nil {
		t.Fatal("no id")
	}
	p := filepath.Join(s.designsDir(), m.ID+designSuffix)
	if err := os.Truncate(p, 1); err != nil {
		t.Fatal(err)
	}
	if rec := designRequest(s, "GET", m.ID, "", ""); rec.Code != 422 {
		t.Fatal("corrupt document")
	}
	if rec := designRequest(s, "GET", "", "", ""); rec.Code != 200 || strings.Contains(rec.Body.String(), m.ID) {
		t.Fatal("corrupt record blocks gallery")
	}
}
