package web

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/gdocs"
)

func TestDocWorkspaceRoutes(t *testing.T) {
	s := backlogServer(t)
	create := docReq(s, (*Server).handleDocs, "POST", "/api/docs?scope=mine", `{"kind":"doc","title":"Segona versió","md":"# Pla\n\nText inicial"}`)
	d := docOf(t, create.Code, create.Body.String())
	if len(d.Blocks) != 2 || d.Blocks[1].MD != "Text inicial" {
		t.Fatal(d)
	}
	const url = "/api/docs/x/"
	revisions := (*Server).handleDocVersions
	v := docReq(s, revisions, "POST", url+"versions?scope=mine", `{"label":"Original","base_version":1}`, d.ID)
	var rev gdocs.Revision
	if v.Code != 200 || json.Unmarshal(v.Body.Bytes(), &rev) != nil || rev.ID == "" {
		t.Fatal(v.Body.String())
	}
	if rec := docReq(s, revisions, "GET", url+"versions", "", d.ID); rec.Code != 404 {
		t.Errorf("different scope %d", rec.Code)
	}
	text := fmt.Sprintf(`{"edits":[{"op":"replace","block":%q,"md":"Nou","base_version":1},{"op":"insert","after":%q,"md":"Final","key":"tmp"}]}`, d.Blocks[1].ID, d.Blocks[1].ID)
	for _, want := range []int{200, 409} {
		rec := docReq(s, (*Server).handleDocText, "POST", url+"text?scope=mine", text, d.ID)
		if rec.Code != want {
			t.Fatal(rec.Body.String())
		}
	}
	annotate := docReq(s, (*Server).handleDocComments, "POST", url+"comments?scope=mine", `{"op":"add","text":"Mantenim el títol?"}`, d.ID)
	if annotate.Code != 200 || !strings.Contains(annotate.Body.String(), "Mantenim") {
		t.Fatal(annotate.Code, annotate.Body.String())
	}
	for _, base := range []int{1, 2} {
		rec := docReq(s, revisions, "POST", url+"versions?scope=mine", fmt.Sprintf(`{"restore":%q,"base_version":%d}`, rev.ID, base), d.ID)
		if base == 1 {
			if rec.Code != 409 {
				t.Fatalf("expected 409: %d", rec.Code)
			}
			continue
		}
		restored := docOf(t, rec.Code, rec.Body.String())
		if restored.Markdown() != d.Markdown() || restored.Version != 3 {
			t.Fatal(restored)
		}
	}
	for _, ext := range []string{"docx", "odt", "txt"} {
		rec := docReq(s, (*Server).handleDocExport, "GET", url+"export?scope=mine&version=1&format="+ext, "", d.ID)
		if rec.Code != 409 || rec.Header().Get("Content-Disposition") != "" || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected stale export %s: %d %v", ext, rec.Code, rec.Header())
		}
	}
	for ext, mt := range map[string]string{"odt": "application/vnd.oasis.opendocument.text", "txt": "text/plain", "md": "text/markdown"} {
		rec := docReq(s, (*Server).handleDocExport, "GET", url+"export?scope=mine&version=3&format="+ext, "", d.ID)
		if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), mt) {
			t.Fatal(rec.Code, rec.Header())
		}
		imported := docReq(s, (*Server).handleDocImport, "POST", "/api/docs/import?scope=mine&filename=copy."+ext, rec.Body.String())
		other := docOf(t, imported.Code, imported.Body.String())
		if other.ID == d.ID || !strings.Contains(other.Markdown(), "Text inicial") {
			t.Fatal(other)
		}
	}
	csv := docReq(s, (*Server).handleDocImport, "POST", "/api/docs/import?filename=costs.csv", "Nom;Preu\nA;12")
	sheet := docOf(t, csv.Code, csv.Body.String())
	file := docReq(s, (*Server).handleDocExport, "GET", url+"export?format=csv&sheet="+sheet.Blocks[0].ID, "", sheet.ID)
	if file.Code != 200 || file.Body.String() != "Nom,Preu\nA,12\n" {
		t.Fatal(file.Body.String())
	}
}

func TestDocSnapshotStream(t *testing.T) {
	s := backlogServer(t)
	create := docReq(s, (*Server).handleDocs, "POST", "/api/docs", `{"title":"Pla","kind":"doc","md":"Contingut"}`)
	d := docOf(t, create.Code, create.Body.String())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("id", d.ID)
		s.handleDocStream(w, r)
	}))
	defer srv.Close()
	response, e := http.Get(srv.URL + "?snapshot=1")
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	r := bufio.NewScanner(response.Body)
	if !r.Scan() || r.Text() != "event: snapshot" || !r.Scan() || !strings.Contains(r.Text(), "Contingut") {
		t.Fatalf("snapshot: %s", r.Text())
	}
	body := fmt.Sprintf(`{"edits":[{"op":"replace","block":%q,"md":"Canvi","base_version":1}]}`, d.Blocks[0].ID)
	rec := docReq(s, (*Server).handleDocText, "POST", "/api/docs/x/text", body, d.ID)
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	change := nextBlockEvent(t, r)
	if change.Op != "replace" || change.Version != 2 || change.Block.MD != "Canvi" {
		t.Fatal(change)
	}
}

func TestDocGridActions(t *testing.T) {
	s := backlogServer(t)
	upload := docReq(s, (*Server).handleDocImport, "POST", "/api/docs/import?filename=costs.csv&scope=mine", "Nom;Cost\nA;12")
	d := docOf(t, upload.Code, upload.Body.String())
	payload := fmt.Sprintf(`{"base_version":%d,"shift":{"block":%q,"axis":"row","index":2,"count":3}}`, d.Version, d.Blocks[0].ID)
	call := func(scope, body string, want int) map[string]any {
		t.Helper()
		rec := docReq(s, (*Server).handleDocGrid, "POST", "/api/docs/x/grid"+scope, body, d.ID)
		if rec.Code != want {
			t.Fatalf("%d: %s", rec.Code, rec.Body.String())
		}
		var response map[string]any
		if want == 200 && json.Unmarshal(rec.Body.Bytes(), &response) != nil {
			t.Fatal(rec.Body.String())
		}
		return response
	}
	call("", payload, 404)
	call("?scope=mine", `{"unknown":"property"}`, 400)
	result := call("?scope=mine", payload, 200)
	call("?scope=mine", payload, 409)
	before := gdocs.GridEdit{Base: d.Version + 1}
	b, _ := json.Marshal(result["inverse"])
	if e := json.Unmarshal(b, &before.Patches); e != nil {
		t.Fatal(e)
	}
	if p := before.Patches[d.Blocks[0].ID]; p.Cells["A2"] != "A" || p.Cells["B2"] != "12" {
		t.Fatal(p)
	}
	b, _ = json.Marshal(before)
	call("?scope=mine", string(b), 200)
}

func TestDocPaperRoute(t *testing.T) {
	s := backlogServer(t)
	create := docReq(s, (*Server).handleDocs, "POST", "/api/docs?scope=mine", `{"kind":"doc","title":"Notes","md":"# Notes\n\nPrimer punt."}`)
	d := docOf(t, create.Code, create.Body.String())
	const url = "/api/docs/x/"
	apply := func(body string, status int) {
		t.Helper()
		rec := docReq(s, (*Server).handleDocPaper, "POST", url+"paper?scope=mine", body, d.ID)
		if rec.Code != status {
			t.Fatal(rec.Code, rec.Body.String())
		}
	}
	apply(`{"base_version":1}`, 400)
	apply(`{"base_version":1,"paper":{"size":"bad"}}`, 400)
	const setup = `{"base_version":1,"paper":{"size":"Letter","landscape":true,"top":16,"left":18,"right":17,"bottom":14,"spacing":175,"header":"Acta","footer":"Grup","numbered":true}}`
	apply(setup, 200)
	apply(setup, 409)
	for _, ext := range []string{"docx", "odt"} {
		rec := docReq(s, (*Server).handleDocExport, "GET", url+"export?scope=mine&format="+ext, "", d.ID)
		if rec.Code != 200 {
			t.Fatal(rec.Code, rec.Body.String())
		}
		imported := docReq(s, (*Server).handleDocImport, "POST", "/api/docs/import?scope=mine&filename=Notes."+ext, rec.Body.String())
		other := docOf(t, imported.Code, imported.Body.String())
		p := other.Paper
		if p == nil || p.Header != "Acta" || p.Footer != "Grup" || p.Size != "Letter" || !p.Landscape || !p.Numbered || p.Spacing != 175 || other.Markdown() != d.Markdown() {
			t.Fatalf("%s %+v %q", ext, p, other.Markdown())
		}
	}
	apply(`{"base_version":2,"reset":true}`, 200)
}

func TestDocLibraryRoutes(t *testing.T) {
	s := backlogServer(t)
	d := docReq(s, (*Server).handleDocs, "POST", "/api/docs?scope=mine", `{"kind":"doc","title":"Cala"}`)
	id := docOf(t, d.Code, d.Body.String()).ID
	uri := "/api/docs/" + id + "?scope=mine"
	catalog := "/api/docs/library?scope=mine"
	bin := "/api/docs/trash"
	type endpoint = func(*Server, http.ResponseWriter, *http.Request)
	run := func(code int, fn endpoint, method, url, payload string) string {
		t.Helper()
		r := docReq(s, fn, method, url, payload, id)
		if r.Code != code {
			t.Fatalf("%s %s expected %d, got %d: %s", method, url, code, r.Code, r.Body.String())
		}
		return r.Body.String()
	}
	lib, trash, doc := (*Server).handleDocLibrary, (*Server).handleDocTrash, (*Server).handleDoc
	post := fmt.Sprintf(`{"base_revision":0,"op":"create","name":"Agenda","ids":[%q]}`, id)
	run(400, lib, "POST", catalog, `{"op":"create","name":"B"}`)
	run(404, lib, "POST", "/api/docs/library", post)
	run(200, lib, "POST", catalog, post)
	run(409, lib, "POST", catalog, post)
	if data := run(200, lib, "GET", catalog, ""); !strings.Contains(data, "Agenda") || !strings.Contains(data, id) {
		t.Fatal(data)
	}
	if data := run(200, doc, "GET", uri, ""); !strings.Contains(data, `"version":1`) {
		t.Fatal("filing changed document", data)
	}
	run(400, doc, "DELETE", uri+"&version=0", "")
	run(409, doc, "DELETE", uri+"&version=2", "")
	run(200, doc, "DELETE", uri+"&version=1", "")
	run(404, doc, "GET", uri, "")
	run(404, trash, "POST", bin+"?scope=mine", `{"key":"../comments"}`)
	run(405, trash, "DELETE", bin+"?scope=mine", "")
	var resp struct {
		Items []gdocs.RemovedDoc `json:"items"`
	}
	data := run(200, trash, "GET", bin+"?scope=mine", "")
	if json.Unmarshal([]byte(data), &resp) != nil || len(resp.Items) != 1 || resp.Items[0].ID != id {
		t.Fatal(data)
	}
	key := fmt.Sprintf(`{"key":%q}`, resp.Items[0].Key)
	run(404, trash, "POST", bin, key)
	run(200, trash, "POST", bin+"?scope=mine", key)
	run(404, trash, "POST", bin+"?scope=mine", key)
	run(200, doc, "GET", uri, "")
	if data := run(200, trash, "GET", bin+"?scope=mine", ""); !strings.Contains(data, `"items":[]`) {
		t.Fatal(data)
	}
}

func TestDocRecoverHTTP(t *testing.T) {
	s := backlogServer(t)
	rec := docReq(s, (*Server).handleDocs, "POST", "/api/docs?scope=mine", `{"kind":"doc","title":"Recupera","md":"Primer\n\nSegon"}`)
	d := docOf(t, rec.Code, rec.Body.String())
	saved := docReq(s, (*Server).handleDocVersions, "POST", "/api/docs/x/versions?scope=mine", `{"label":"Abans","base_version":1}`, d.ID)
	var rev gdocs.Revision
	if json.Unmarshal(saved.Body.Bytes(), &rev) != nil || rev.ID == "" {
		t.Fatal(saved.Body.String())
	}
	first := d.Blocks[0].ID
	edited := docReq(s, (*Server).handleDocText, "POST", "/api/docs/x/text?scope=mine", fmt.Sprintf(`{"edits":[{"op":"replace","block":%q,"md":"Nou","base_version":1},{"op":"replace","block":%q,"md":"Últim","base_version":1}]}`, first, d.Blocks[1].ID), d.ID)
	if edited.Code != 200 {
		t.Fatal(edited.Body.String())
	}
	const url = "/api/docs/x/recover"
	payload := fmt.Sprintf(`{"version":%q,"base_version":2,"parts":[{"block":%q}]}`, rev.ID, first)
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", url + "?scope=mine", "", 405},
		{"POST", url, payload, 404},
		{"POST", url + "?scope=mine", strings.Replace(payload, "}]", `,"md":"cannot inject"}]`, 1), 400},
		{"POST", url + "?scope=mine", payload, 200},
		{"POST", url + "?scope=mine", payload, 409},
	} {
		r := docReq(s, (*Server).handleDocRecover, tc.method, tc.path, tc.body, d.ID)
		if r.Code != tc.status {
			t.Fatalf("%v: %d %s", tc, r.Code, r.Body.String())
		}
	}
	now := docReq(s, (*Server).handleDoc, "GET", "/api/docs/x?scope=mine", "", d.ID)
	after := docOf(t, now.Code, now.Body.String())
	if after.Markdown() != "Primer\n\nÚltim" {
		t.Fatal(after)
	}
}

func TestDocSuggestionsHTTP(t *testing.T) {
	s := backlogServer(t)
	create := docReq(s, (*Server).handleDocs, "POST", "/api/docs?scope=mine", `{"kind":"doc","title":"Ruta","md":"Anem al mar"}`)
	d := docOf(t, create.Code, create.Body.String())
	const url = "/api/docs/x/suggestions"
	act := func(method, path, body string, want int) string {
		t.Helper()
		r := docReq(s, (*Server).handleDocSuggestions, method, path, body, d.ID)
		if r.Code != want {
			t.Fatalf("%d: %s", r.Code, r.Body.String())
		}
		return r.Body.String()
	}
	mine := url + "?scope=mine"
	act("GET", url, "", 404)
	act("POST", mine, `{"op":"accept","md":"Nou"}`, 400)
	data := act("POST", mine, fmt.Sprintf(`{"op":"propose","base_version":1,"block":%q,"quote":"mar","text":"far","start":8,"position":9}`, d.Blocks[0].ID), 200)
	var v struct {
		Items []gdocs.Suggestion `json:"items"`
	}
	if json.Unmarshal([]byte(data), &v) != nil || len(v.Items) != 1 || v.Items[0].ID == "" {
		t.Fatal(data)
	}
	body := fmt.Sprintf(`{"op":"accept","id":%q}`, v.Items[0].ID)
	act("POST", mine, body, 200)
	act("POST", mine, body, 409)
	if !strings.Contains(act("GET", mine, "", 200), `"state":"accepted"`) {
		t.Fatal("missing acceptance")
	}
}
