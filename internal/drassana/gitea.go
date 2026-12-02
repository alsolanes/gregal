package drassana

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Gitea és el GitHub del conductor sobre l'API REST v1 de Gitea (també
// Forgejo). El repo de cada root surt del remot origin; el token només va
// a la capçalera i mai als errors.
type Gitea struct {
	BaseURL string
	Token   string
	HTTP    *http.Client

	repos   sync.Map // root → giteaRepo
	ensured sync.Map // root → true quan les etiquetes ja hi són

	mu       sync.Mutex
	labelIDs map[string]map[string]int64 // owner/repo → nom → id
}

// NewGitea prepara l'adaptador per a una instància (p. ex. https://git.exemple.cat).
func NewGitea(baseURL, token string) *Gitea {
	b := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	b = strings.TrimSuffix(b, "/api/v1")
	return &Gitea{
		BaseURL:  b,
		Token:    strings.TrimSpace(token),
		HTTP:     &http.Client{Timeout: 2 * time.Minute},
		labelIDs: map[string]map[string]int64{},
	}
}

var _ GitHub = (*Gitea)(nil)

// GiteaOriginURL torna la URL del remot origin d'un repo local; és
// injectable perquè els tests no necessitin git.
var GiteaOriginURL = func(ctx context.Context, root string) (string, error) {
	return runGit(ctx, root, "remote", "get-url", "origin")
}

type giteaRepo struct{ owner, name string }

func (r giteaRepo) path(rest string) string {
	return "/repos/" + url.PathEscape(r.owner) + "/" + url.PathEscape(r.name) + rest
}

var reSCPRemote = regexp.MustCompile(`^(?:[^@/\s]+@)?([^:/\s]+):(.+)$`)

// GiteaRepoFromRemote treu owner, repo i host d'una URL de remot: https
// (https://host[:port]/[subcamí/]owner/repo[.git]), ssh://git@host[:port]/owner/repo[.git]
// i la forma scp git@host:owner/repo[.git]. En http(s) el host porta el port;
// en ssh no (el port ssh no és el de la web).
func GiteaRepoFromRemote(remote string) (owner, repo, host string, err error) {
	s := strings.TrimSpace(remote)
	if s == "" {
		return "", "", "", errors.New("empty remote URL")
	}
	var p string
	if strings.Contains(s, "://") {
		u, perr := url.Parse(s)
		if perr != nil {
			return "", "", "", errors.New("invalid remote URL")
		}
		switch strings.ToLower(u.Scheme) {
		case "http", "https":
			host = u.Host
		case "ssh", "git+ssh", "ssh+git":
			host = u.Hostname()
		default:
			return "", "", "", fmt.Errorf("unsupported remote URL scheme %q", u.Scheme)
		}
		p = u.Path
	} else {
		m := reSCPRemote.FindStringSubmatch(s)
		// Una lletra sola és una unitat de Windows (C:\...), no un host.
		if m == nil || len(m[1]) == 1 {
			return "", "", "", fmt.Errorf("unsupported remote URL %q", s)
		}
		host, p = m[1], m[2]
	}
	if host == "" {
		return "", "", "", fmt.Errorf("remote URL without a host: %s", redactRemote(s))
	}
	var segs []string
	for _, x := range strings.Split(strings.Trim(p, "/"), "/") {
		if x != "" {
			segs = append(segs, x)
		}
	}
	if len(segs) < 2 {
		return "", "", "", fmt.Errorf("remote URL without owner/repo: %s", redactRemote(s))
	}
	owner = segs[len(segs)-2]
	repo = strings.TrimSuffix(segs[len(segs)-1], ".git")
	if owner == "" || repo == "" {
		return "", "", "", fmt.Errorf("remote URL without owner/repo: %s", redactRemote(s))
	}
	return owner, repo, host, nil
}

// redactRemote treu la contrasenya o el token que una URL https pugui portar.
func redactRemote(s string) string {
	if !strings.Contains(s, "://") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "(unparseable URL)"
	}
	if u.User != nil {
		u.User = url.User("xxxxx")
	}
	return u.String()
}

func (g *Gitea) repo(ctx context.Context, root string) (giteaRepo, error) {
	if v, ok := g.repos.Load(root); ok {
		return v.(giteaRepo), nil
	}
	remote, err := GiteaOriginURL(ctx, root)
	if err != nil {
		return giteaRepo{}, err
	}
	owner, name, _, err := GiteaRepoFromRemote(remote)
	if err != nil {
		return giteaRepo{}, err
	}
	r := giteaRepo{owner: owner, name: name}
	g.repos.Store(root, r)
	return r, nil
}

// giteaError és una resposta no 2xx de l'API.
type giteaError struct {
	Method, Path string
	Status       int
	Body         string
}

func (e *giteaError) Error() string {
	msg := fmt.Sprintf("gitea %s %s: %d %s", e.Method, e.Path, e.Status, http.StatusText(e.Status))
	if e.Body != "" {
		msg += ": " + e.Body
	}
	return msg
}

// giteaErrorBody treu el «message» de l'error JSON de Gitea, o el cos tal qual.
func giteaErrorBody(raw []byte) string {
	var e struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &e) == nil && strings.TrimSpace(e.Message) != "" {
		return oneLine(e.Message, 300)
	}
	return oneLine(string(raw), 300)
}

func isGiteaStatus(err error, status int) bool {
	var ge *giteaError
	return errors.As(err, &ge) && ge.Status == status
}

// do fa una crida a /api/v1{path}; in (si n'hi ha) va en JSON i la
// resposta es desa a out (si n'hi ha).
// request munta la petició a l'API v1, amb el cos JSON i el token.
func (g *Gitea) request(ctx context.Context, method, path string, q url.Values, in any) (*http.Request, error) {
	u := g.BaseURL + "/api/v1" + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if g.Token != "" {
		req.Header.Set("Authorization", "token "+g.Token)
	}
	return req, nil
}

func (g *Gitea) do(ctx context.Context, method, path string, q url.Values, in, out any) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
	}
	req, err := g.request(ctx, method, path, q, in)
	if err != nil {
		return fmt.Errorf("gitea %s %s: %w", method, path, err)
	}
	client := g.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("gitea %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("gitea %s %s: reading the response: %w", method, path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &giteaError{Method: method, Path: path, Status: resp.StatusCode, Body: giteaErrorBody(raw)}
	}
	if out != nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("gitea %s %s: %w", method, path, err)
		}
	}
	return nil
}

const (
	giteaPage     = 50
	giteaMaxPages = 20
)

func pageQuery(q url.Values, page int) url.Values {
	c := url.Values{}
	for k, v := range q {
		c[k] = v
	}
	c.Set("limit", strconv.Itoa(giteaPage))
	c.Set("page", strconv.Itoa(page))
	return c
}

// --- etiquetes ---

type giteaLabel struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// loadLabels torna a llegir totes les etiquetes del repo i en desa els ids.
func (g *Gitea) loadLabels(ctx context.Context, r giteaRepo) (map[string]int64, error) {
	ids := map[string]int64{}
	for page := 1; page <= giteaMaxPages; page++ {
		var got []giteaLabel
		if err := g.do(ctx, http.MethodGet, r.path("/labels"), pageQuery(nil, page), nil, &got); err != nil {
			return nil, err
		}
		for _, l := range got {
			ids[l.Name] = l.ID
		}
		if len(got) < giteaPage {
			break
		}
	}
	g.mu.Lock()
	if g.labelIDs == nil {
		g.labelIDs = map[string]map[string]int64{}
	}
	g.labelIDs[r.owner+"/"+r.name] = ids
	g.mu.Unlock()
	return ids, nil
}

func (g *Gitea) cachedLabels(r giteaRepo) (map[string]int64, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	ids, ok := g.labelIDs[r.owner+"/"+r.name]
	return ids, ok
}

func (g *Gitea) storeLabel(r giteaRepo, name string, id int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.labelIDs == nil {
		g.labelIDs = map[string]map[string]int64{}
	}
	k := r.owner + "/" + r.name
	if g.labelIDs[k] == nil {
		g.labelIDs[k] = map[string]int64{}
	}
	g.labelIDs[k][name] = id
}

func (g *Gitea) forgetLabels(r giteaRepo) {
	g.mu.Lock()
	delete(g.labelIDs, r.owner+"/"+r.name)
	g.mu.Unlock()
}

// labelIDsFor tradueix noms a ids; si en falta algun torna a llegir la
// llista un cop. Torna els noms que no existeixen al repo.
func (g *Gitea) labelIDsFor(ctx context.Context, r giteaRepo, names []string) ([]int64, []string, error) {
	ids, ok := g.cachedLabels(r)
	resolve := func(ids map[string]int64) ([]int64, []string) {
		var res []int64
		var missing []string
		for _, n := range names {
			if id, ok := ids[n]; ok {
				res = append(res, id)
			} else {
				missing = append(missing, n)
			}
		}
		return res, missing
	}
	if ok {
		if res, missing := resolve(ids); len(missing) == 0 {
			return res, nil, nil
		}
	}
	ids, err := g.loadLabels(ctx, r)
	if err != nil {
		return nil, nil, err
	}
	res, missing := resolve(ids)
	return res, missing, nil
}

func (g *Gitea) EnsureLabels(ctx context.Context, root string) error {
	if _, ok := g.ensured.Load(root); ok {
		return nil
	}
	r, err := g.repo(ctx, root)
	if err != nil {
		return err
	}
	ids, err := g.loadLabels(ctx, r)
	if err != nil {
		return err
	}
	for _, l := range Labels {
		if _, ok := ids[l[0]]; ok {
			continue
		}
		var created giteaLabel
		in := map[string]string{"name": l[0], "color": "#" + l[1], "description": l[2]}
		if err := g.do(ctx, http.MethodPost, r.path("/labels"), nil, in, &created); err != nil {
			return err
		}
		g.storeLabel(r, l[0], created.ID)
	}
	g.ensured.Store(root, true)
	return nil
}

// --- issues ---

type giteaIssue struct {
	Number int          `json:"number"`
	Title  string       `json:"title"`
	Body   string       `json:"body"`
	Labels []giteaLabel `json:"labels"`
}

func (g *Gitea) Issues(ctx context.Context, root, label string) ([]Issue, error) {
	r, err := g.repo(ctx, root)
	if err != nil {
		return nil, err
	}
	q := url.Values{"state": {"open"}, "type": {"issues"}}
	if label != "" {
		q.Set("labels", label)
	}
	res := []Issue{}
	for page := 1; page <= giteaMaxPages; page++ {
		var raw []giteaIssue
		if err := g.do(ctx, http.MethodGet, r.path("/issues"), pageQuery(q, page), nil, &raw); err != nil {
			return nil, err
		}
		for _, x := range raw {
			is := Issue{Number: x.Number, Title: x.Title, Body: x.Body, Labels: []string{}}
			for _, l := range x.Labels {
				is.Labels = append(is.Labels, l.Name)
			}
			res = append(res, is)
		}
		if len(raw) < giteaPage {
			break
		}
	}
	return res, nil
}

func (g *Gitea) CreateIssue(ctx context.Context, root, title, body string, labels []string) (int, error) {
	r, err := g.repo(ctx, root)
	if err != nil {
		return 0, err
	}
	in := map[string]any{"title": title, "body": body}
	if len(labels) > 0 {
		ids, missing, err := g.labelIDsFor(ctx, r, labels)
		if err != nil {
			return 0, err
		}
		if len(missing) > 0 {
			return 0, fmt.Errorf("gitea: labels not found in %s/%s: %s", r.owner, r.name, strings.Join(missing, ", "))
		}
		in["labels"] = ids
	}
	var out giteaIssue
	if err := g.do(ctx, http.MethodPost, r.path("/issues"), nil, in, &out); err != nil {
		return 0, err
	}
	if out.Number <= 0 {
		return 0, errors.New("gitea did not return the number of the new issue")
	}
	return out.Number, nil
}

func (g *Gitea) Label(ctx context.Context, root string, n int, add, remove []string) error {
	r, err := g.repo(ctx, root)
	if err != nil {
		return err
	}
	issue := r.path("/issues/" + strconv.Itoa(n) + "/labels")
	if len(add) > 0 {
		ids, missing, err := g.labelIDsFor(ctx, r, add)
		if err != nil {
			return err
		}
		if len(missing) > 0 {
			return fmt.Errorf("gitea: labels not found in %s/%s: %s", r.owner, r.name, strings.Join(missing, ", "))
		}
		if err := g.do(ctx, http.MethodPost, issue, nil, map[string]any{"labels": ids}, nil); err != nil {
			g.forgetLabels(r) // potser algú n'ha esborrat alguna: la propera vegada es rellegeixen
			return err
		}
	}
	if len(remove) > 0 {
		// Les que no existeixen al repo no poden ser a la issue: res a treure.
		ids, _, err := g.labelIDsFor(ctx, r, remove)
		if err != nil {
			return err
		}
		for _, id := range ids {
			err := g.do(ctx, http.MethodDelete, issue+"/"+strconv.FormatInt(id, 10), nil, nil, nil)
			if err != nil && !isGiteaStatus(err, http.StatusNotFound) {
				return err
			}
		}
	}
	return nil
}

func (g *Gitea) Comment(ctx context.Context, root string, n int, body string) error {
	r, err := g.repo(ctx, root)
	if err != nil {
		return err
	}
	return g.do(ctx, http.MethodPost, r.path("/issues/"+strconv.Itoa(n)+"/comments"), nil, map[string]string{"body": body}, nil)
}

func (g *Gitea) CloseIssue(ctx context.Context, root string, n int, comment string) error {
	r, err := g.repo(ctx, root)
	if err != nil {
		return err
	}
	if strings.TrimSpace(comment) != "" {
		if err := g.Comment(ctx, root, n, comment); err != nil {
			return err
		}
	}
	return g.do(ctx, http.MethodPatch, r.path("/issues/"+strconv.Itoa(n)), nil, map[string]string{"state": "closed"}, nil)
}

// --- pull requests ---

type giteaPR struct {
	Number    int    `json:"number"`
	HTMLURL   string `json:"html_url"`
	State     string `json:"state"`
	Merged    bool   `json:"merged"`
	Mergeable *bool  `json:"mergeable"`
	Head      struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
}

func (p giteaPR) pr() PR {
	res := PR{Number: p.Number, URL: p.HTMLURL, HeadSHA: p.Head.SHA, State: "OPEN", Mergeable: "UNKNOWN"}
	switch {
	case p.Merged:
		res.State = "MERGED"
	case strings.EqualFold(p.State, "closed"):
		res.State = "CLOSED"
	}
	if p.Mergeable != nil {
		// false també vol dir «encara ho calcula», un esborrany o un error
		// del càlcul: no és prova de conflicte. UNKNOWN fa que el conductor
		// esperi i, si no es resol, provi la fusió amb la base en local, que
		// sí que ho diu de debò.
		if *p.Mergeable {
			res.Mergeable = "MERGEABLE"
		}
	}
	return res
}

// giteaPRPages limita quantes pàgines de PRs mira FindPR.
const giteaPRPages = 4

func (g *Gitea) FindPR(ctx context.Context, root, branch string) (PR, bool, error) {
	r, err := g.repo(ctx, root)
	if err != nil {
		return PR{}, false, err
	}
	q := url.Values{"state": {"all"}, "sort": {"recentupdate"}}
	var best *giteaPR
	for page := 1; page <= giteaPRPages; page++ {
		var raw []giteaPR
		if err := g.do(ctx, http.MethodGet, r.path("/pulls"), pageQuery(q, page), nil, &raw); err != nil {
			return PR{}, false, err
		}
		for i := range raw {
			if raw[i].Head.Ref == branch && (best == nil || raw[i].Number > best.Number) {
				best = &raw[i]
			}
		}
		if len(raw) < giteaPage {
			break
		}
	}
	if best == nil {
		return PR{}, false, nil
	}
	return best.pr(), true, nil
}

func (g *Gitea) CreatePR(ctx context.Context, root, branch, base, title, body string) (PR, error) {
	r, err := g.repo(ctx, root)
	if err != nil {
		return PR{}, err
	}
	in := map[string]string{"head": branch, "base": base, "title": title, "body": body}
	var out giteaPR
	if err := g.do(ctx, http.MethodPost, r.path("/pulls"), nil, in, &out); err != nil {
		return PR{}, err
	}
	if out.Number <= 0 {
		return PR{}, errors.New("gitea did not return the number of the new pull request")
	}
	return out.pr(), nil
}

func (g *Gitea) PR(ctx context.Context, root string, n int) (PR, error) {
	r, err := g.repo(ctx, root)
	if err != nil {
		return PR{}, err
	}
	var out giteaPR
	if err := g.do(ctx, http.MethodGet, r.path("/pulls/"+strconv.Itoa(n)), nil, nil, &out); err != nil {
		return PR{}, err
	}
	return out.pr(), nil
}

// --- CI ---

type giteaStatus struct {
	Context   string `json:"context"`
	State     string `json:"state"`
	TargetURL string `json:"target_url"`
}

type giteaCombined struct {
	TotalCount int           `json:"total_count"`
	Statuses   []giteaStatus `json:"statuses"`
}

// giteaBucket porta l'estat d'un commit status als buckets de gh pr checks.
func giteaBucket(state string) string {
	switch strings.ToLower(state) {
	case "success", "warning":
		return "pass"
	case "failure", "error":
		return "fail"
	case "skipped":
		return "skipping"
	default: // pending i qualsevol estat nou: cal esperar
		return "pending"
	}
}

func (g *Gitea) Checks(ctx context.Context, root string, n int) ([]CICheck, error) {
	pr, err := g.PR(ctx, root, n)
	if err != nil {
		return nil, err
	}
	if pr.HeadSHA == "" {
		return nil, fmt.Errorf("gitea did not return the head commit of PR #%d", n)
	}
	r, err := g.repo(ctx, root)
	if err != nil {
		return nil, err
	}
	res := []CICheck{}
	for page := 1; page <= giteaMaxPages; page++ {
		var c giteaCombined
		if err := g.do(ctx, http.MethodGet, r.path("/commits/"+url.PathEscape(pr.HeadSHA)+"/status"), pageQuery(nil, page), nil, &c); err != nil {
			return nil, err
		}
		for _, s := range c.Statuses {
			res = append(res, CICheck{Name: s.Context, Bucket: giteaBucket(s.State), Link: s.TargetURL})
		}
		if len(c.Statuses) < giteaPage || len(res) >= c.TotalCount {
			break
		}
	}
	return res, nil
}

// FailedLogs: Gitea no té una API senzilla per als logs d'un check fallit,
// així que torna on mirar-los.
func (g *Gitea) FailedLogs(ctx context.Context, root string, checks []CICheck) string {
	var b strings.Builder
	for _, c := range checks {
		if c.Bucket != "fail" && c.Bucket != "cancel" {
			continue
		}
		link := c.Link
		if link == "" {
			link = "(no link)"
		}
		fmt.Fprintf(&b, "=== %s: %s\n", c.Name, link)
	}
	if b.Len() == 0 {
		return "(no logs available: Gitea does not expose the logs of the failing checks)"
	}
	return "(Gitea does not expose the logs of the failing checks; see them at)\n" + b.String()
}

func (g *Gitea) Merge(ctx context.Context, root string, n int, method string, admin bool, sha string) error {
	switch method {
	case "rebase", "squash", "merge":
	default:
		return fmt.Errorf("unknown merge method %q", method)
	}
	if strings.TrimSpace(sha) == "" {
		return errors.New("refusing to merge without the checked head commit")
	}
	r, err := g.repo(ctx, root)
	if err != nil {
		return err
	}
	in := map[string]any{"Do": method, "head_commit_id": sha, "force_merge": admin}
	return g.do(ctx, http.MethodPost, r.path("/pulls/"+strconv.Itoa(n)+"/merge"), nil, in, nil)
}
