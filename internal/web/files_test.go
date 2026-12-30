package web

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/tools"
)

func fileTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	setHomeTest(t, t.TempDir())
	s := hubTestServer(t)
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	os.MkdirAll(filepath.Join(dir, "node_modules", "x"), 0o755)
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "sub", "b.txt"), []byte("hola\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "node_modules", "x", "junk.js"), []byte("x\n"), 0o644)
	if err := s.setWorkspace(dir); err != nil {
		t.Fatal(err)
	}
	return s, dir
}

// Cap ruta pot sortir del workspace.
func TestSafeJoin(t *testing.T) {
	s, dir := fileTestServer(t)
	if _, err := s.safeJoin("../secret"); err == nil {
		t.Fatal("..  hauria de fallar")
	}
	// Arrels sense unitat: filepath.IsAbs a Windows hi diu que no i abans
	// s'unien al workspace tan tranquil·lament.
	for _, p := range []string{`\Windows\System32\drivers\etc\hosts`, "C:fitxer", `\\servidor\recurs`} {
		if _, err := s.safeJoin(p); err == nil {
			t.Fatalf("%q havia de quedar fora del workspace", p)
		}
	}
	if _, err := s.safeJoin("/etc/passwd"); err == nil {
		t.Fatal("una ruta absoluta hauria de fallar")
	}
	got, err := s.safeJoin("sub/b.txt")
	if err != nil || got != filepath.Join(dir, "sub", "b.txt") {
		t.Fatalf("%q %v", got, err)
	}
}

// La contenció lèxica no és suficient: un symlink dins del workspace no pot
// convertir /api/file en un lector de fitxers arbitraris del disc.
func TestSafeJoinRejectsSymlinkOutsideWorkspace(t *testing.T) {
	s, dir := fileTestServer(t)
	external := t.TempDir()
	secret := filepath.Join(external, "secret.txt")
	if err := os.WriteFile(secret, []byte("TOP-SECRET-CONTENT\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "external")
	if err := os.Symlink(external, link); err != nil {
		t.Skipf("el sistema no permet crear symlinks: %v", err)
	}
	if _, err := s.safeJoin(filepath.Join("external", "secret.txt")); err == nil {
		t.Fatal("safeJoin ha acceptat un symlink que surt del workspace")
	}
	w := httptest.NewRecorder()
	s.handleFile(w, httptest.NewRequest("GET", "/api/file?path=external/secret.txt", nil))
	if w.Code == 200 || strings.Contains(w.Body.String(), "TOP-SECRET-CONTENT") {
		t.Fatalf("/api/file ha travessat el symlink: status=%d body=%s", w.Code, w.Body.String())
	}
}

// /api/file retorna el contingut, i marca binaris i fitxers massa grossos.
func TestHandleFile(t *testing.T) {
	s, dir := fileTestServer(t)
	w := httptest.NewRecorder()
	s.handleFile(w, httptest.NewRequest("GET", "/api/file?path=a.go", nil))
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	if out["content"] != "package a\n" {
		t.Fatalf("%v", out)
	}
	os.WriteFile(filepath.Join(dir, "bin.dat"), []byte{0x00, 0x01, 0x02}, 0o644)
	w2 := httptest.NewRecorder()
	s.handleFile(w2, httptest.NewRequest("GET", "/api/file?path=bin.dat", nil))
	json.Unmarshal(w2.Body.Bytes(), &out)
	if out["binary"] != true {
		t.Fatalf("binari: %v", out)
	}
	w3 := httptest.NewRecorder()
	s.handleFile(w3, httptest.NewRequest("GET", "/api/file?path=no.txt", nil))
	if w3.Code != 404 {
		t.Fatalf("inexistent: %d", w3.Code)
	}
	w4 := httptest.NewRecorder()
	s.handleFile(w4, httptest.NewRequest("GET", "/api/file?path=../fora.txt", nil))
	if w4.Code != 400 {
		t.Fatalf("fora del projecte: %d", w4.Code)
	}
}

func gitInit(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"},
		{"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-qm", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
}

// /api/diff dona els canvis amb hunks i /api/diff/discard els desfà.
func TestHandleDiffIDescarta(t *testing.T) {
	s, dir := fileTestServer(t)
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\nfunc A() {}\n"), 0o644)
	gitInit(t, dir)
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\nfunc A() { println(1) }\n"), 0o644)

	w := httptest.NewRecorder()
	s.handleDiff(w, httptest.NewRequest("GET", "/api/diff", nil))
	var out struct {
		Files   []tools.DiffFile `json:"files"`
		Added   int              `json:"added"`
		Removed int              `json:"removed"`
	}
	json.Unmarshal(w.Body.Bytes(), &out)
	if len(out.Files) != 1 || out.Added != 1 || out.Removed != 1 {
		t.Fatalf("%+v", out)
	}
	if len(out.Files[0].Hunks) == 0 || !strings.Contains(out.Files[0].Hunks[0].Patch, "println") {
		t.Fatalf("hunk: %+v", out.Files[0])
	}

	w2 := httptest.NewRecorder()
	s.handleDiffDiscard(w2, httptest.NewRequest("POST", "/api/diff/discard", strings.NewReader(`{"path":"a.go","hunk":0}`)))
	if w2.Code != 200 {
		t.Fatalf("descarta: %d %s", w2.Code, w2.Body.String())
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "a.go"))
	if strings.Contains(string(raw), "println") {
		t.Fatalf("el canvi no s'ha descartat: %s", raw)
	}
}

// resolveFilePath ha de permetre carpetes externes i expansió de ~.
func TestResolveFilePath_ExternalAndHome(t *testing.T) {
	s, dir := fileTestServer(t)
	extDir := t.TempDir()
	extFile := filepath.Join(extDir, "extern.txt")
	os.WriteFile(extFile, []byte("contingut extern\n"), 0o644)

	// Ruta absoluta directa
	resolved, err := s.resolveFilePath(extFile)
	if err != nil || resolved != extFile {
		t.Fatalf("esperava %q, obtingut %q (err: %v)", extFile, resolved, err)
	}

	// Arbre d'una carpeta externa
	w := httptest.NewRecorder()
	s.handleTree(w, httptest.NewRequest("GET", "/api/tree?depth=2&path="+extDir, nil))
	if w.Code != 200 {
		t.Fatalf("tree extDir: %d %s", w.Code, w.Body.String())
	}
	var out struct {
		Entries []treeNode `json:"entries"`
	}
	json.Unmarshal(w.Body.Bytes(), &out)
	if len(out.Entries) != 1 || out.Entries[0].Name != "extern.txt" {
		t.Fatalf("arbre extern incorrecte: %+v", out.Entries)
	}

	// Lectura de fitxer extern
	wFile := httptest.NewRecorder()
	s.handleFile(wFile, httptest.NewRequest("GET", "/api/file?path="+extFile, nil))
	if wFile.Code != 200 {
		t.Fatalf("file ext: %d %s", wFile.Code, wFile.Body.String())
	}
	var fileRes struct {
		Content string `json:"content"`
	}
	json.Unmarshal(wFile.Body.Bytes(), &fileRes)
	if fileRes.Content != "contingut extern\n" {
		t.Fatalf("contingut no coincideix: %q", fileRes.Content)
	}

	// Dins del workspace relatiu continua funcionant
	rel, err := s.resolveFilePath("sub/b.txt")
	if err != nil || rel != filepath.Join(dir, "sub", "b.txt") {
		t.Fatalf("relatiu workspace ha fallat: %q %v", rel, err)
	}
}

// ?raw=1 dona els bytes d'un document del projecte (per previsualitzar-lo a la
// subfinestra) sempre com a adjunt opac, i no surt del projecte.
func TestHandleFileRaw(t *testing.T) {
	s, dir := fileTestServer(t)
	if err := os.WriteFile(filepath.Join(dir, "doc.docx"), []byte{'P', 'K', 0x03, 0x04, 0x00}, 0o644); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	s.handleFile(w, httptest.NewRequest("GET", "/api/file?path=doc.docx&raw=1", nil))
	if w.Code != 200 || w.Body.Len() != 5 || w.Body.Bytes()[0] != 'P' {
		t.Fatalf("raw: %d %q", w.Code, w.Body.Bytes())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Fatalf("content-type: %q", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("capçaleres: %v", w.Header())
	}
	w2 := httptest.NewRecorder()
	s.handleFile(w2, httptest.NewRequest("GET", "/api/file?path=../fora.txt&raw=1", nil))
	if w2.Code != 400 {
		t.Fatalf("fora del projecte: %d", w2.Code)
	}
}

func TestDiffReviewRefusesStaleDiscard(t *testing.T) {
	s, dir := fileTestServer(t)
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("el vent àgil.go", "package a")
	gitInit(t, dir)
	write("el vent àgil.go", "package b")
	write("draft.txt", "first")
	load := func() []tools.DiffFile {
		t.Helper()
		w := httptest.NewRecorder()
		s.handleDiff(w, httptest.NewRequest("GET", "/api/diff", nil))
		var dto struct{ Files []tools.DiffFile }
		if err := json.Unmarshal(w.Body.Bytes(), &dto); err != nil {
			t.Fatal(err)
		}
		return dto.Files
	}
	discard := func(f tools.DiffFile, status int) {
		t.Helper()
		data, _ := json.Marshal(map[string]any{"path": f.Path, "hunk": 0, "revision": f.Revision})
		w := httptest.NewRecorder()
		s.handleDiffDiscard(w, httptest.NewRequest("POST", "/api/diff/discard", strings.NewReader(string(data))))
		if w.Code != status {
			t.Fatalf("discard %+v: %d %s", f, w.Code, w.Body.String())
		}
	}
	files := load()
	if len(files) != 2 {
		t.Fatalf("files: %+v", files)
	}
	for _, f := range files {
		if f.Revision == "" || (f.Path != "el vent àgil.go" && f.Path != "draft.txt") {
			t.Fatalf("missing revision or wrong path: %+v", f)
		}
		write(f.Path, "a newer unreviewed change")
		discard(f, 409)
		body, err := os.ReadFile(filepath.Join(dir, f.Path))
		if err != nil || string(body) != "a newer unreviewed change" {
			t.Fatalf("newer edit lost: %q, %v", body, err)
		}
	}
	for _, f := range load() {
		discard(f, 200)
	}
	if files := load(); len(files) != 0 {
		t.Fatalf("still changed: %+v", files)
	}
}

func TestDiffListDefersLargeChangesAndLoadsAnExactPath(t *testing.T) {
	s, dir := fileTestServer(t)
	gitInit(t, dir)
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 10; i++ {
		write(fmt.Sprintf("test %d.go", i), "private draft\n")
	}
	const selected = "vent + [1].go"
	write(selected, "target\n")
	write("a.go", strings.Repeat("changed\n", 200))
	get := func(query string) []tools.DiffFile {
		t.Helper()
		w := httptest.NewRecorder()
		s.handleDiff(w, httptest.NewRequest("GET", "/api/diff?"+query, nil))
		var view struct{ Files []tools.DiffFile }
		if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(w.Body.String(), "private draft") {
			t.Fatal("unrelated preview loaded")
		}
		return view.Files
	}
	checkDeferredList(t, get)
	full := get("path=" + url.QueryEscape(selected))
	if len(full) != 1 || full[0].Path != selected || full[0].Deferred || full[0].Revision == "" {
		t.Fatal("wrong preview")
	}
	if hunks := full[0].Hunks; len(hunks) != 1 || len(hunks[0].Lines) != 1 || hunks[0].Lines[0].Text != "target" {
		t.Fatal("wrong preview content")
	}
	write(selected, "newer\n")
	if _, ok := s.reviewedFiles(httptest.NewRecorder(), dir, []string{selected}, map[string]string{selected: full[0].Revision}); ok {
		t.Fatal("a deferred preview must still protect against stale commits")
	}
}

func checkDeferredList(t *testing.T, get func(string) []tools.DiffFile) {
	t.Helper()
	entries := get("list=1")
	if len(entries) != 12 {
		t.Fatalf("got %d entries", len(entries))
	}
	var revision string
	for _, f := range entries {
		if !f.Deferred || len(f.Hunks) != 0 || f.Untracked && f.Revision != "" {
			t.Fatalf("invalid deferred entry: %q", f.Path)
		}
		if f.Path == "a.go" {
			revision = f.Revision
		}
	}
	if got := get("path=a.go"); len(got) != 1 || got[0].Revision != revision || revision == "" || len(got[0].Hunks) == 0 {
		t.Fatal("tracked preview revision changed")
	}
	if len(get("path=../outside")) != 0 || len(get("path=*.go")) != 0 {
		t.Fatal("path must match a literal Git entry")
	}
}

func TestDurableShellResultIncludesProcessExit(t *testing.T) {
	payload := interactiveEventPayload("tool_result", map[string]string{
		"id": "call-1", "name": "bash", "output": strings.Repeat("x", 4500), "exit_code": "3", "unrelated": "no",
	})
	var result map[string]string
	if err := json.Unmarshal(payload, &result); err != nil {
		t.Fatal(err)
	}
	if result["id"] != "call-1" || result["exit_code"] != "3" || result["unrelated"] != "" || len(result["output"]) >= 4500 {
		t.Fatal("tool status was truncated or unapproved data leaked")
	}
}
