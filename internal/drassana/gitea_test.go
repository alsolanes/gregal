package drassana

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// --- un Gitea de mentida, en memòria ---

type fgLabel struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description"`
}

type fgIssue struct {
	Number int
	Title  string
	Body   string
	Open   bool
	Labels []int64
	IsPR   bool
}

type fgReq struct {
	Method, Path, Query string
	Body                map[string]any
}

type fakeGitea struct {
	t        *testing.T
	mu       sync.Mutex
	labels   []fgLabel
	issues   map[int]*fgIssue
	pulls    []map[string]any
	statuses map[string][]map[string]any // sha → statuses
	reqs     []fgReq
	auths    []string
	nextID   int64
	nextNum  int
	mergeErr int // si no és 0, el merge torna aquest codi
}

func newFakeGitea(t *testing.T) (*fakeGitea, *Gitea) {
	f := &fakeGitea{t: t, issues: map[int]*fgIssue{}, statuses: map[string][]map[string]any{}, nextID: 100, nextNum: 1}
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	old := GiteaOriginURL
	GiteaOriginURL = func(context.Context, string) (string, error) {
		return "git@git.example.org:acme/widget.git", nil
	}
	t.Cleanup(func() { GiteaOriginURL = old })
	g := NewGitea(srv.URL+"/", "s3cret")
	return f, g
}

func (f *fakeGitea) labelNames(ids []int64) []map[string]any {
	res := []map[string]any{}
	for _, id := range ids {
		for _, l := range f.labels {
			if l.ID == id {
				res = append(res, map[string]any{"id": l.ID, "name": l.Name})
			}
		}
	}
	return res
}

func (f *fakeGitea) has(is *fgIssue, id int64) bool {
	for _, x := range is.Labels {
		if x == id {
			return true
		}
	}
	return false
}

// fgCall és una petició al Gitea de mentida, ja descodificada.
type fgCall struct {
	w    http.ResponseWriter
	r    *http.Request
	body map[string]any
	seg  []string
	q    url.Values
}

func (c *fgCall) write(code int, v any) {
	c.w.Header().Set("Content-Type", "application/json")
	c.w.WriteHeader(code)
	if v != nil {
		_ = json.NewEncoder(c.w).Encode(v)
	}
}

// is diu si la petició és d'aquest mètode i té exactament n segments.
func (c *fgCall) is(method string, n int) bool {
	return c.r.Method == method && len(c.seg) == n
}

// paginate torna el tros [lo, hi) de n elements que demanen page i limit.
func (c *fgCall) paginate(n int) (int, int) {
	page, _ := strconv.Atoi(c.q.Get("page"))
	limit, _ := strconv.Atoi(c.q.Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}
	lo, hi := (page-1)*limit, page*limit
	return min(lo, n), min(hi, n)
}

func (f *fakeGitea) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := &fgCall{w: w, r: r, q: r.URL.Query()}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&c.body)
	}
	f.auths = append(f.auths, r.Header.Get("Authorization"))
	f.reqs = append(f.reqs, fgReq{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Body: c.body})
	const pre = "/api/v1/repos/acme/widget/"
	if !strings.HasPrefix(r.URL.Path, pre) {
		c.write(404, map[string]string{"message": "no such repo"})
		return
	}
	c.seg = strings.Split(strings.TrimPrefix(r.URL.Path, pre), "/")
	handled := false
	switch c.seg[0] {
	case "labels":
		handled = f.serveLabels(c)
	case "issues":
		handled = f.serveIssues(c)
	case "pulls":
		handled = f.servePulls(c)
	case "commits":
		handled = f.serveStatuses(c)
	}
	if !handled {
		f.t.Errorf("fake gitea: unexpected %s %s", r.Method, r.URL.Path)
		c.write(404, map[string]string{"message": "not found"})
	}
}

// serveLabels respon a /labels; torna false si no hi ha cap ruta.
func (f *fakeGitea) serveLabels(c *fgCall) bool {
	switch {
	case c.is("GET", 1):
		lo, hi := c.paginate(len(f.labels))
		c.write(200, f.labels[lo:hi])
	case c.is("POST", 1):
		b := c.body
		l := fgLabel{ID: f.nextID, Name: b["name"].(string), Color: b["color"].(string), Description: b["description"].(string)}
		f.nextID++
		f.labels = append(f.labels, l)
		c.write(201, l)
	default:
		return false
	}
	return true
}

// serveIssues respon a /issues i el que penja de cada issue.
func (f *fakeGitea) serveIssues(c *fgCall) bool {
	switch {
	case c.is("GET", 1):
		f.listIssues(c)
	case c.is("POST", 1):
		f.createIssue(c)
	case c.is("PATCH", 2):
		f.patchIssue(c)
	case c.is("POST", 3) && c.seg[2] == "comments":
		c.write(201, map[string]any{"id": 1, "body": c.body["body"]})
	case len(c.seg) >= 3 && c.seg[2] == "labels":
		f.serveIssueLabels(c)
	default:
		return false
	}
	return true
}

// hasLabelNamed diu si la issue porta l'etiqueta amb aquest nom.
func (f *fakeGitea) hasLabelNamed(is *fgIssue, name string) bool {
	for _, l := range f.labelNames(is.Labels) {
		if l["name"] == name {
			return true
		}
	}
	return false
}

func (f *fakeGitea) listIssues(c *fgCall) {
	var nums []int
	for n := range f.issues {
		nums = append(nums, n)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(nums)))
	res := []map[string]any{}
	for _, n := range nums {
		is := f.issues[n]
		if !is.Open || (c.q.Get("type") == "issues" && is.IsPR) {
			continue
		}
		if want := c.q.Get("labels"); want != "" && !f.hasLabelNamed(is, want) {
			continue
		}
		res = append(res, map[string]any{"number": is.Number, "title": is.Title, "body": is.Body, "labels": f.labelNames(is.Labels)})
	}
	lo, hi := c.paginate(len(res))
	c.write(200, res[lo:hi])
}

func (f *fakeGitea) createIssue(c *fgCall) {
	is := &fgIssue{Number: f.nextNum, Title: c.body["title"].(string), Body: c.body["body"].(string), Open: true}
	f.nextNum++
	if ls, ok := c.body["labels"].([]any); ok {
		for _, x := range ls {
			is.Labels = append(is.Labels, int64(x.(float64)))
		}
	}
	f.issues[is.Number] = is
	c.write(201, map[string]any{"number": is.Number, "labels": f.labelNames(is.Labels)})
}

func (f *fakeGitea) patchIssue(c *fgCall) {
	n, _ := strconv.Atoi(c.seg[1])
	is := f.issues[n]
	if is == nil {
		c.write(404, map[string]string{"message": "issue not found"})
		return
	}
	if c.body["state"] == "closed" {
		is.Open = false
	}
	c.write(201, map[string]any{"number": n})
}

// serveIssueLabels afegeix (POST) o treu (DELETE) etiquetes d'una issue.
func (f *fakeGitea) serveIssueLabels(c *fgCall) {
	n, _ := strconv.Atoi(c.seg[1])
	is := f.issues[n]
	if is == nil {
		c.write(404, map[string]string{"message": "issue not found"})
		return
	}
	switch {
	case c.is("POST", 3):
		for _, x := range c.body["labels"].([]any) {
			if id := int64(x.(float64)); !f.has(is, id) {
				is.Labels = append(is.Labels, id)
			}
		}
		c.write(200, f.labelNames(is.Labels))
	case c.is("DELETE", 4):
		id, _ := strconv.ParseInt(c.seg[3], 10, 64)
		if !f.has(is, id) {
			c.write(404, map[string]string{"message": "label not on the issue"})
			return
		}
		var keep []int64
		for _, x := range is.Labels {
			if x != id {
				keep = append(keep, x)
			}
		}
		is.Labels = keep
		c.w.WriteHeader(204)
	default:
		c.write(405, nil)
	}
}

// servePulls respon a /pulls, a cada PR i a la seva fusió.
func (f *fakeGitea) servePulls(c *fgCall) bool {
	switch {
	case c.is("GET", 1):
		lo, hi := c.paginate(len(f.pulls))
		c.write(200, f.pulls[lo:hi])
	case c.is("POST", 1):
		p := map[string]any{"number": f.nextNum, "html_url": "https://git.example.org/acme/widget/pulls/" + strconv.Itoa(f.nextNum),
			"state": "open", "merged": false, "mergeable": true, "head": map[string]any{"ref": c.body["head"], "sha": "abc123"}}
		f.nextNum++
		f.pulls = append([]map[string]any{p}, f.pulls...)
		c.write(201, p)
	case c.is("GET", 2):
		f.getPull(c)
	case c.is("POST", 3) && c.seg[2] == "merge":
		f.mergePull(c)
	default:
		return false
	}
	return true
}

func (f *fakeGitea) getPull(c *fgCall) {
	n, _ := strconv.Atoi(c.seg[1])
	for _, p := range f.pulls {
		if p["number"] == n {
			c.write(200, p)
			return
		}
	}
	c.write(404, map[string]string{"message": "pull not found"})
}

func (f *fakeGitea) mergePull(c *fgCall) {
	if f.mergeErr != 0 {
		c.write(f.mergeErr, map[string]string{"message": "  head out of\n date  "})
		return
	}
	c.w.WriteHeader(200)
}

// serveStatuses respon a /commits/<sha>/status.
func (f *fakeGitea) serveStatuses(c *fgCall) bool {
	if !c.is("GET", 3) || c.seg[2] != "status" {
		return false
	}
	st := f.statuses[c.seg[1]]
	if st == nil {
		st = []map[string]any{}
	}
	c.write(200, map[string]any{"sha": c.seg[1], "total_count": len(st), "statuses": st})
	return true
}

func (f *fakeGitea) find(method, path string) []fgReq {
	f.mu.Lock()
	defer f.mu.Unlock()
	var res []fgReq
	for _, r := range f.reqs {
		if r.Method == method && r.Path == "/api/v1/repos/acme/widget"+path {
			res = append(res, r)
		}
	}
	return res
}

func (f *fakeGitea) labelID(name string) int64 {
	for _, l := range f.labels {
		if l.Name == name {
			return l.ID
		}
	}
	return 0
}

// --- proves ---

func TestGiteaRepoFromRemote(t *testing.T) {
	ok := []struct{ in, owner, repo, host string }{
		{"https://git.example.org/acme/widget.git", "acme", "widget", "git.example.org"},
		{"https://git.example.org/acme/widget", "acme", "widget", "git.example.org"},
		{"https://git.example.org:3000/acme/widget/", "acme", "widget", "git.example.org:3000"},
		{"https://user:tok@git.example.org/gitea/acme/widget.git", "acme", "widget", "git.example.org"},
		{"http://localhost:3000/acme/widget.git\n", "acme", "widget", "localhost:3000"},
		{"git@git.example.org:acme/widget.git", "acme", "widget", "git.example.org"},
		{"git@git.example.org:acme/widget", "acme", "widget", "git.example.org"},
		{"git.example.org:acme/widget.git", "acme", "widget", "git.example.org"},
		{"ssh://git@git.example.org/acme/widget.git", "acme", "widget", "git.example.org"},
		{"ssh://git@git.example.org:2222/acme/widget.git", "acme", "widget", "git.example.org"},
		{"ssh://git@git.example.org:2222/acme/widget", "acme", "widget", "git.example.org"},
	}
	for _, c := range ok {
		o, r, h, err := GiteaRepoFromRemote(c.in)
		if err != nil || o != c.owner || r != c.repo || h != c.host {
			t.Errorf("%q → %q %q %q %v; want %q %q %q", c.in, o, r, h, err, c.owner, c.repo, c.host)
		}
	}
	bad := []string{"", "   ", "https://git.example.org/widget.git", "https://git.example.org/", "git@git.example.org:widget",
		"ftp://git.example.org/acme/widget", `C:\repos\widget`, "/srv/git/widget.git", "widget"}
	for _, in := range bad {
		if o, r, h, err := GiteaRepoFromRemote(in); err == nil {
			t.Errorf("%q should fail, got %q %q %q", in, o, r, h)
		}
	}
	_, _, _, err := GiteaRepoFromRemote("https://user:tok3n@git.example.org/")
	if err == nil || strings.Contains(err.Error(), "tok3n") {
		t.Errorf("the error must not leak the credentials: %v", err)
	}
}

func TestGiteaEnsureLabelsCreatesOnlyMissing(t *testing.T) {
	f, g := newFakeGitea(t)
	f.labels = []fgLabel{{ID: 7, Name: LabelReady, Color: "00ff00"}, {ID: 8, Name: "bug"}}
	ctx := context.Background()
	if err := g.EnsureLabels(ctx, "/r"); err != nil {
		t.Fatal(err)
	}
	posts := f.find("POST", "/labels")
	if len(posts) != len(Labels)-1 {
		t.Fatalf("created %d labels, want %d", len(posts), len(Labels)-1)
	}
	for _, p := range posts {
		if p.Body["name"] == LabelReady {
			t.Errorf("recreated an existing label")
		}
		if c, _ := p.Body["color"].(string); !strings.HasPrefix(c, "#") || len(c) != 7 {
			t.Errorf("bad color %q", c)
		}
	}
	// Una segona crida no torna a l'API.
	n := len(f.reqs)
	if err := g.EnsureLabels(ctx, "/r"); err != nil {
		t.Fatal(err)
	}
	if len(f.reqs) != n {
		t.Errorf("second EnsureLabels hit the API")
	}
	for _, a := range f.auths {
		if a != "token s3cret" {
			t.Fatalf("Authorization header %q", a)
		}
	}
}

func TestGiteaLabelPagination(t *testing.T) {
	f, g := newFakeGitea(t)
	for i := 0; i < 60; i++ {
		f.labels = append(f.labels, fgLabel{ID: int64(i + 1), Name: "l" + strconv.Itoa(i)})
	}
	for i, l := range Labels {
		f.labels = append(f.labels, fgLabel{ID: int64(500 + i), Name: l[0]})
	}
	if err := g.EnsureLabels(context.Background(), "/r"); err != nil {
		t.Fatal(err)
	}
	if p := f.find("POST", "/labels"); len(p) != 0 {
		t.Errorf("labels on the second page were not seen: created %d", len(p))
	}
	if gets := f.find("GET", "/labels"); len(gets) != 2 {
		t.Errorf("label pages read: %d", len(gets))
	}
}

func TestGiteaIssuesCreateAndLabel(t *testing.T) {
	f, g := newFakeGitea(t)
	ctx := context.Background()
	if err := g.EnsureLabels(ctx, "/r"); err != nil {
		t.Fatal(err)
	}
	n, n2 := giteaIssuesCrea(t, f, g)
	f.issues[99] = &fgIssue{Number: 99, Title: "a PR", Open: true, IsPR: true, Labels: []int64{f.labelID(LabelReady)}}
	giteaIssuesLlista(t, f, g, n)
	giteaIssuesEtiqueta(t, f, g, n)
	giteaIssuesTanca(t, f, g, n2)
}

// giteaIssuesCrea crea dues issues i comprova els ids d'etiqueta enviats.
func giteaIssuesCrea(t *testing.T, f *fakeGitea, g *Gitea) (n, n2 int) {
	t.Helper()
	ctx := context.Background()
	n, err := g.CreateIssue(ctx, "/r", "Fix it", "the body", []string{LabelReady, LabelScout})
	if err != nil {
		t.Fatal(err)
	}
	post := f.find("POST", "/issues")
	if len(post) != 1 {
		t.Fatalf("issue POSTs: %d", len(post))
	}
	ids, _ := post[0].Body["labels"].([]any)
	if len(ids) != 2 || int64(ids[0].(float64)) != f.labelID(LabelReady) || int64(ids[1].(float64)) != f.labelID(LabelScout) {
		t.Errorf("label ids sent: %v", post[0].Body["labels"])
	}
	if _, err := g.CreateIssue(ctx, "/r", "x", "y", []string{"nope"}); err == nil {
		t.Errorf("a missing label must fail")
	}
	n2, _ = g.CreateIssue(ctx, "/r", "Other", "", []string{LabelProposed})
	return n, n2
}

// giteaIssuesLlista comprova el llistat, amb filtre d'etiqueta i sense PR.
func giteaIssuesLlista(t *testing.T, f *fakeGitea, g *Gitea, n int) {
	t.Helper()
	ctx := context.Background()
	all, err := g.Issues(ctx, "/r", "")
	if err != nil || len(all) != 2 {
		t.Fatalf("all issues: %v %v", all, err)
	}
	ready, err := g.Issues(ctx, "/r", LabelReady)
	if err != nil || len(ready) != 1 || ready[0].Number != n || ready[0].Title != "Fix it" || ready[0].Body != "the body" {
		t.Fatalf("ready issues: %+v %v", ready, err)
	}
	if got := strings.Join(ready[0].Labels, ","); got != LabelReady+","+LabelScout {
		t.Errorf("labels %q", got)
	}
	if q := f.find("GET", "/issues"); !strings.Contains(q[len(q)-1].Query, "type=issues") || !strings.Contains(q[len(q)-1].Query, "state=open") {
		t.Errorf("query %q", q[len(q)-1].Query)
	}
}

// giteaIssuesEtiqueta afegeix una etiqueta, en treu una que hi és i una que no.
func giteaIssuesEtiqueta(t *testing.T, f *fakeGitea, g *Gitea, n int) {
	t.Helper()
	ctx := context.Background()
	if err := g.Label(ctx, "/r", n, []string{LabelInProgress}, []string{LabelReady, LabelBlocked, "unknown"}); err != nil {
		t.Fatal(err)
	}
	is := f.issues[n]
	if !f.has(is, f.labelID(LabelInProgress)) || f.has(is, f.labelID(LabelReady)) || !f.has(is, f.labelID(LabelScout)) {
		t.Errorf("labels after edit: %v", f.labelNames(is.Labels))
	}
	if d := f.find("DELETE", "/issues/"+strconv.Itoa(n)+"/labels/"+strconv.FormatInt(f.labelID(LabelBlocked), 10)); len(d) != 1 {
		t.Errorf("the absent label should have been tried (and its 404 ignored)")
	}
	if err := g.Label(ctx, "/r", n, []string{"nope"}, nil); err == nil {
		t.Errorf("adding a missing label must fail")
	}
}

// giteaIssuesTanca tanca una issue amb comentari i una d'inexistent.
func giteaIssuesTanca(t *testing.T, f *fakeGitea, g *Gitea, n2 int) {
	t.Helper()
	ctx := context.Background()
	if err := g.CloseIssue(ctx, "/r", n2, "done"); err != nil {
		t.Fatal(err)
	}
	if c := f.find("POST", "/issues/"+strconv.Itoa(n2)+"/comments"); len(c) != 1 || c[0].Body["body"] != "done" {
		t.Errorf("close comment: %+v", c)
	}
	if f.issues[n2].Open {
		t.Errorf("issue not closed")
	}
	if err := g.CloseIssue(ctx, "/r", 12345, ""); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("closing a missing issue: %v", err)
	}
}

func TestGiteaPRs(t *testing.T) {
	f, g := newFakeGitea(t)
	sembraPRs(f)
	giteaFindPR(t, g)
	giteaPRPerNumero(t, g)
	giteaCreatePR(t, f, g)
}

// sembraPRs omple el Gitea de mentida amb PR de diversos estats, alguna a la segona pàgina.
func sembraPRs(f *fakeGitea) {
	tr, fa := true, false
	mk := func(n int, ref, state string, merged bool, mergeable *bool) map[string]any {
		p := map[string]any{"number": n, "html_url": "u/" + strconv.Itoa(n), "state": state, "merged": merged,
			"head": map[string]any{"ref": ref, "sha": "sha" + strconv.Itoa(n)}}
		if mergeable != nil {
			p["mergeable"] = *mergeable
		}
		return p
	}
	f.pulls = []map[string]any{
		mk(12, "gregal/drassana-b", "open", false, &fa),
		mk(11, "gregal/drassana-a", "closed", true, &tr),
		mk(10, "gregal/drassana-c", "open", false, nil),
		mk(9, "gregal/drassana-a", "closed", false, &tr),
	}
	for i := 0; i < 55; i++ {
		f.pulls = append(f.pulls, mk(i+200, "other", "open", false, &tr))
	}
	f.pulls = append(f.pulls, mk(3, "gregal/drassana-old", "closed", false, &tr))
	f.nextNum = 300
}

func giteaFindPR(t *testing.T, g *Gitea) {
	t.Helper()
	ctx := context.Background()
	pr, ok, err := g.FindPR(ctx, "/r", "gregal/drassana-a")
	if err != nil || !ok || pr.Number != 11 || pr.State != "MERGED" || pr.HeadSHA != "sha11" || pr.URL != "u/11" {
		t.Fatalf("FindPR a: %+v %v %v", pr, ok, err)
	}
	if pr, ok, _ := g.FindPR(ctx, "/r", "gregal/drassana-old"); !ok || pr.Number != 3 || pr.State != "CLOSED" {
		t.Errorf("FindPR on the second page: %+v %v", pr, ok)
	}
	if _, ok, err := g.FindPR(ctx, "/r", "gregal/drassana-none"); ok || err != nil {
		t.Errorf("FindPR none: %v %v", ok, err)
	}
}

func giteaPRPerNumero(t *testing.T, g *Gitea) {
	t.Helper()
	ctx := context.Background()
	cases := []struct {
		n                int
		state, mergeable string
	}{{12, "OPEN", "UNKNOWN"}, {11, "MERGED", "MERGEABLE"}, {10, "OPEN", "UNKNOWN"}, {9, "CLOSED", "MERGEABLE"}}
	for _, c := range cases {
		pr, err := g.PR(ctx, "/r", c.n)
		if err != nil || pr.State != c.state || pr.Mergeable != c.mergeable || pr.Number != c.n {
			t.Errorf("PR %d: %+v %v; want %s %s", c.n, pr, err, c.state, c.mergeable)
		}
	}
	if _, err := g.PR(ctx, "/r", 4040); err == nil || !strings.Contains(err.Error(), "GET /repos/acme/widget/pulls/4040: 404") ||
		!strings.Contains(err.Error(), "pull not found") || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("PR error: %v", err)
	}
}

func giteaCreatePR(t *testing.T, f *fakeGitea, g *Gitea) {
	t.Helper()
	pr, err := g.CreatePR(context.Background(), "/r", "gregal/drassana-new", "main", "T", "B")
	if err != nil || pr.Number != 300 || pr.State != "OPEN" || pr.Mergeable != "MERGEABLE" || pr.HeadSHA != "abc123" {
		t.Fatalf("CreatePR: %+v %v", pr, err)
	}
	post := f.find("POST", "/pulls")
	if b := post[0].Body; b["head"] != "gregal/drassana-new" || b["base"] != "main" || b["title"] != "T" || b["body"] != "B" {
		t.Errorf("CreatePR body: %v", b)
	}
}

func TestGiteaChecks(t *testing.T) {
	f, g := newFakeGitea(t)
	ctx := context.Background()
	f.pulls = []map[string]any{
		{"number": 5, "state": "open", "head": map[string]any{"ref": "b", "sha": "s5"}},
		{"number": 6, "state": "open", "head": map[string]any{"ref": "c", "sha": "s6"}},
	}
	f.statuses["s5"] = []map[string]any{
		{"context": "build", "state": "success", "target_url": "https://ci/1"},
		{"context": "lint", "state": "warning"},
		{"context": "test", "state": "failure", "target_url": "https://ci/3"},
		{"context": "e2e", "state": "error", "target_url": "https://ci/4"},
		{"context": "deploy", "state": "pending"},
		{"context": "docs", "state": "skipped"},
	}
	got, err := g.Checks(ctx, "/r", 5)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"build": "pass", "lint": "pass", "test": "fail", "e2e": "fail", "deploy": "pending", "docs": "skipping"}
	if len(got) != len(want) {
		t.Fatalf("checks: %+v", got)
	}
	for _, c := range got {
		if want[c.Name] != c.Bucket {
			t.Errorf("%s: bucket %q, want %q", c.Name, c.Bucket, want[c.Name])
		}
	}
	if got[2].Link != "https://ci/3" {
		t.Errorf("link %q", got[2].Link)
	}
	none, err := g.Checks(ctx, "/r", 6)
	if err != nil || none == nil || len(none) != 0 {
		t.Errorf("no statuses: %#v %v", none, err)
	}

	logs := g.FailedLogs(ctx, "/r", got)
	if !strings.Contains(logs, "test: https://ci/3") || !strings.Contains(logs, "e2e: https://ci/4") || strings.Contains(logs, "build") {
		t.Errorf("FailedLogs: %q", logs)
	}
	if l := g.FailedLogs(ctx, "/r", nil); !strings.Contains(l, "no logs") {
		t.Errorf("FailedLogs empty: %q", l)
	}
}

func TestGiteaMerge(t *testing.T) {
	f, g := newFakeGitea(t)
	ctx := context.Background()
	giteaMergeRefusat(t, f, g)
	if err := g.Merge(ctx, "/r", 5, "rebase", true, "abc"); err != nil {
		t.Fatal(err)
	}
	m := f.find("POST", "/pulls/5/merge")
	if len(m) != 1 || m[0].Body["Do"] != "rebase" || m[0].Body["head_commit_id"] != "abc" || m[0].Body["force_merge"] != true {
		t.Fatalf("merge body: %+v", m)
	}
	if err := g.Merge(ctx, "/r", 5, "merge", false, "abc"); err != nil {
		t.Fatal(err)
	}
	if m := f.find("POST", "/pulls/5/merge"); m[1].Body["force_merge"] != false || m[1].Body["Do"] != "merge" {
		t.Errorf("merge body: %v", m[1].Body)
	}
	f.mergeErr = 409
	err := g.Merge(ctx, "/r", 5, "squash", false, "abc")
	if err == nil || !strings.Contains(err.Error(), "POST /repos/acme/widget/pulls/5/merge: 409") ||
		!strings.Contains(err.Error(), "head out of date") {
		t.Errorf("merge error: %v", err)
	}
	if f.auths[len(f.auths)-1] != "token s3cret" {
		t.Errorf("Authorization header missing")
	}
}

// giteaMergeRefusat comprova que les fusions invàlides fallen sense tocar l'API.
func giteaMergeRefusat(t *testing.T, f *fakeGitea, g *Gitea) {
	t.Helper()
	ctx := context.Background()
	if err := g.Merge(ctx, "/r", 5, "squash", false, ""); err == nil {
		t.Errorf("merging without a sha must fail")
	}
	if err := g.Merge(ctx, "/r", 5, "fast-forward", false, "abc"); err == nil {
		t.Errorf("an unknown method must fail")
	}
	if len(f.reqs) != 0 {
		t.Fatalf("refused merges must not call the API")
	}
}

func TestGiteaRepoResolvedOncePerRoot(t *testing.T) {
	_, g := newFakeGitea(t)
	calls := 0
	GiteaOriginURL = func(context.Context, string) (string, error) {
		calls++
		return "https://git.example.org/acme/widget.git", nil
	}
	for i := 0; i < 3; i++ {
		if _, err := g.Issues(context.Background(), "/r", ""); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Errorf("origin resolved %d times", calls)
	}
}
