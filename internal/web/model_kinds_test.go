package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gregal/internal/config"
)

// kindsLLM és un /v1/models amb un model de xat (amb metadades), un
// d'imatges i un d'embeddings. Compta les peticions.
func kindsLLM(t *testing.T, calls *int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		w.Write([]byte(`{"data":[
			{"id":"xat-gran","architecture":{"input_modalities":["text","image"],"output_modalities":["text"]},"context_length":122880,"supported_parameters":["reasoning"]},
			{"id":"flux2-klein-4b","task":"image"},
			{"id":"nomic-embed-text"},
			{"id":"xat-petit","name":"Hy4.1 Flash"}]}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestModelsKindsICaps: /api/models manté models com abans i hi afegeix
// kinds i caps per "provider/id", amb una sola petició per provider.
func TestModelsKindsICaps(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	var calls int32
	llm := kindsLLM(t, &calls)
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: llm.URL + "/v1"}}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "xat-gran"}
	s.role = "chat"

	rec := httptest.NewRecorder()
	s.handleModels(rec, httptest.NewRequest(http.MethodGet, "/api/models", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("models: %d %s", rec.Code, rec.Body.String())
	}
	if calls != 1 {
		t.Fatalf("una petició per provider, no %d", calls)
	}
	var got struct {
		Models map[string][]string `json:"models"`
		Names  map[string]string   `json:"names"`
		Kinds  map[string]string   `json:"kinds"`
		Caps   map[string]struct {
			Vision    bool `json:"vision"`
			Reasoning bool `json:"reasoning"`
			Context   int  `json:"context"`
		} `json:"caps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Names["xat-petit"] != "Hy4.1 Flash" {
		t.Fatalf("el camp name del proveidor ha de manar als noms: %v", got.Names)
	}
	if strings.Join(got.Models["local"], ",") != "flux2-klein-4b,nomic-embed-text,xat-gran,xat-petit" {
		t.Fatalf("models ha de quedar igual: %v", got.Models)
	}
	want := map[string]string{"local/xat-gran": "chat", "local/flux2-klein-4b": "image", "local/nomic-embed-text": "embedding", "local/xat-petit": "chat"}
	for k, v := range want {
		if got.Kinds[k] != v {
			t.Fatalf("kinds[%s]=%q, volia %q (%v)", k, got.Kinds[k], v, got.Kinds)
		}
	}
	c, ok := got.Caps["local/xat-gran"]
	if !ok || !c.Vision || !c.Reasoning || c.Context != 122880 {
		t.Fatalf("caps de xat-gran: %+v", got.Caps)
	}
	if _, ok := got.Caps["local/xat-petit"]; ok {
		t.Fatalf("caps sense res no hi ha de ser: %+v", got.Caps)
	}
}

// TestModelRefusaModelNoXat: /api/model no deixa triar un model d'imatges
// com a model de la feina.
func TestModelRefusaModelNoXat(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	var calls int32
	llm := kindsLLM(t, &calls)
	s := goalTestServer(t)
	s.cfg.Providers = map[string]config.Provider{"local": {BaseURL: llm.URL + "/v1"}}
	s.cfg.Roles["chat"] = config.Role{Provider: "local", Model: "xat-gran"}
	s.role = "chat"

	rec := httptest.NewRecorder()
	s.handleModel(rec, httptest.NewRequest(http.MethodPost, "/api/model", bytes.NewBufferString(`{"model":"local/flux2-klein-4b"}`)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "flux2-klein-4b") {
		t.Fatalf("model d'imatges com a xat: %d %s", rec.Code, rec.Body.String())
	}
	if s.modelOverride["chat"] != "" {
		t.Fatalf("no s'ha de desar res: %q", s.modelOverride["chat"])
	}
	rec = httptest.NewRecorder()
	s.handleModel(rec, httptest.NewRequest(http.MethodPost, "/api/model", bytes.NewBufferString(`{"model":"local/xat-petit"}`)))
	if rec.Code != http.StatusOK || s.modelOverride["chat"] != "local/xat-petit" {
		t.Fatalf("model de xat: %d %s", rec.Code, rec.Body.String())
	}
}

// TestPresetNoTocaRolsOpcionals: un preset de provider reescriu els rols de
// text i deixa imatges, visió i veu com eren.
func TestPresetNoTocaRolsOpcionals(t *testing.T) {
	s := goalTestServer(t)
	t.Setenv("ZEN_API_KEY", "synthetic-preset-test-only")
	opt := map[string]config.Role{
		"image":      {Provider: "p", Model: "flux2-klein-4b"},
		"vision":     {Provider: "p", Model: "xat-vl", FallbackProvider: "p", FallbackModel: "altre-vl", Think: "no"},
		"speech":     {Provider: "p", Model: "kokoro", Voice: "af_heart"},
		"transcribe": {Provider: "p", Model: "whisper-large-v3", Language: "ca"},
	}
	for n, r := range opt {
		s.cfg.Roles[n] = r
	}
	if _, err := s.providerAction("preset", "zen", "", "", "", "", "", false, 0, 0); err != nil {
		t.Fatal(err)
	}
	for n, want := range opt {
		if s.cfg.Roles[n] != want {
			t.Fatalf("el preset ha tocat %s: %+v", n, s.cfg.Roles[n])
		}
	}
	for _, n := range []string{"chat", "code", "think", "reviewer"} {
		if s.cfg.Roles[n].Provider != "zen" {
			t.Fatalf("el preset no ha posat %s: %+v", n, s.cfg.Roles[n])
		}
	}
}

// TestRolCreaRolsOpcionalsIValidaClasse: «rol» crea image, vision, speech i
// transcribe; refusa un model que no és de la classe del rol; image accepta
// off i s'esborra amb provider i model buits.
func TestRolCreaRolsOpcionalsIValidaClasse(t *testing.T) {
	var calls int32
	llm := kindsLLM(t, &calls)
	s := goalTestServer(t)
	s.cfg.Providers["local"] = config.Provider{BaseURL: llm.URL + "/v1"}

	if _, err := s.providerAction("rol", "", "", "", "image", "local", "xat-gran", false, 0, 0); err == nil || !strings.Contains(err.Error(), "xat-gran") {
		t.Fatalf("un model de xat no fa imatges: %v", err)
	}
	if _, ok := s.cfg.Roles["image"]; ok {
		t.Fatal("un error no pot crear el rol")
	}
	if _, err := s.providerAction("rol", "", "", "", "image", "local", "flux2-klein-4b", false, 0, 0); err != nil {
		t.Fatal(err)
	}
	if r := s.cfg.Roles["image"]; r.Provider != "local" || r.Model != "flux2-klein-4b" {
		t.Fatalf("rol image: %+v", r)
	}
	if got := s.imagesInfo(); got["mode"] != "model" || got["provider"] != "local" || got["model"] != "flux2-klein-4b" {
		t.Fatalf("images: %v", got)
	}
	if _, err := s.providerAction("rol", "", "", "", "chat", "local", "flux2-klein-4b", false, 0, 0); err == nil || !strings.Contains(err.Error(), "flux2-klein-4b") {
		t.Fatalf("un model d'imatges no és de xat: %v", err)
	}
	if s.cfg.Roles["chat"].Model != "m" {
		t.Fatalf("un error no pot tocar el rol: %+v", s.cfg.Roles["chat"])
	}
	if _, err := s.providerAction("rol", "", "", "", "vision", "local", "nomic-embed-text", false, 0, 0); err == nil {
		t.Fatal("un embedding no és de visió")
	}
	if _, err := s.providerAction("rol", "", "", "", "vision", "local", "xat-gran", false, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.providerAction("rol", "", "", "", "speech", "local", "flux2-klein-4b", false, 0, 0); err == nil {
		t.Fatal("un model d'imatges no parla")
	}
	if _, err := s.providerAction("rol", "", "", "", "inventat", "local", "xat-gran", false, 0, 0); err == nil {
		t.Fatal("un rol desconegut no es crea")
	}

	if _, err := s.providerAction("rol", "", "", "", "image", "", "off", false, 0, 0); err != nil {
		t.Fatal(err)
	}
	if got := s.imagesInfo(); got["mode"] != "off" {
		t.Fatalf("images off: %v", got)
	}
	if _, err := s.providerAction("rol", "", "", "", "image", "", "", false, 0, 0); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.cfg.Roles["image"]; ok {
		t.Fatal("el rol image s'havia d'esborrar")
	}
	if got := s.imagesInfo(); got["mode"] != "auto" {
		t.Fatalf("images auto: %v", got)
	}

	// GET /api/providers ho exposa.
	rec := httptest.NewRecorder()
	s.handleProviders(rec, httptest.NewRequest(http.MethodGet, "/api/providers", nil))
	if !strings.Contains(rec.Body.String(), `"images":{"mode":"auto","model":"","provider":""}`) {
		t.Fatalf("providers sense images: %s", rec.Body.String())
	}
}
