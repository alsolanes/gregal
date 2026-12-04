package web

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
)

// testWAV fa un WAV PCM de 16 bits i un canal amb tants segons de silenci.
func testWAV(rate int, seconds float64) []byte {
	return testWAVBits(rate, 16, int(float64(rate)*seconds))
}

func testWAVBits(rate, bits, samples int) []byte {
	align := bits / 8
	data := make([]byte, samples*align)
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+len(data)))
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint32(rate))
	_ = binary.Write(&b, binary.LittleEndian, uint32(rate*align))
	_ = binary.Write(&b, binary.LittleEndian, uint16(align))
	_ = binary.Write(&b, binary.LittleEndian, uint16(bits))
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(data)))
	b.Write(data)
	return b.Bytes()
}

// fakeVoiceUpstream és un servidor de models de mentida: desa cada petició i
// respon el que digui reply.
type fakeVoiceUpstream struct {
	*httptest.Server
	calls []*http.Request
	forms []map[string]string // camps de text del multipart
	files [][]byte            // el fitxer del multipart
	heads []string            // «filename|content-type» del fitxer
	jsons []map[string]any    // cos JSON
	reply func(w http.ResponseWriter, r *http.Request)
}

func newFakeVoiceUpstream(t *testing.T, reply func(w http.ResponseWriter, r *http.Request)) *fakeVoiceUpstream {
	t.Helper()
	f := &fakeVoiceUpstream{reply: reply}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls = append(f.calls, r)
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			if err := r.ParseMultipartForm(64 << 20); err != nil {
				t.Errorf("multipart: %v", err)
			}
			fields := map[string]string{}
			for k, v := range r.MultipartForm.Value {
				fields[k] = strings.Join(v, ",")
			}
			f.forms = append(f.forms, fields)
			for name, hs := range r.MultipartForm.File {
				if name != "file" || len(hs) != 1 {
					t.Errorf("unexpected file field %q (%d)", name, len(hs))
					continue
				}
				fh, _ := hs[0].Open()
				raw, _ := io.ReadAll(fh)
				f.files = append(f.files, raw)
				f.heads = append(f.heads, hs[0].Filename+"|"+hs[0].Header.Get("Content-Type"))
			}
		} else {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.jsons = append(f.jsons, body)
		}
		f.reply(w, r)
	}))
	t.Cleanup(f.Close)
	return f
}

// voiceTestServer: un Gregal amb els rols de veu apuntant al servidor de mentida.
func voiceTestServer(t *testing.T, base string, roles map[string]config.Role) *Server {
	t.Helper()
	s := goalTestServer(t)
	s.cfg.Providers["halogen"] = config.Provider{BaseURL: base + "/v1"}
	for name, r := range roles {
		r.Provider = "halogen"
		s.cfg.Roles[name] = r
	}
	return s
}

func voiceCall(h http.HandlerFunc, method, contentType string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/", bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

func voiceCaps(t *testing.T, s *Server) map[string]any {
	t.Helper()
	rec := voiceCall(s.handleVoice, http.MethodGet, "", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /api/voice: %d", rec.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// Sense rols, res: la web continua amb la veu del navegador.
func TestVoiceCapabilitiesWithoutRoles(t *testing.T) {
	none := voiceCaps(t, goalTestServer(t))
	want := map[string]any{"transcribe": false, "speech": false, "max_wav_bytes": float64(25 << 20), "max_wav_seconds": float64(1200), "max_speech_chars": float64(4096)}
	if !sameJSON(none, want) {
		t.Fatalf("no roles: %v", none)
	}
}

func TestVoiceCapabilitiesWithRoles(t *testing.T) {
	s := voiceTestServer(t, "http://127.0.0.1:1", map[string]config.Role{"transcribe": {Model: "qwen3-asr-0.6b"}})
	got := voiceCaps(t, s)
	if got["transcribe"] != true || got["transcribe_model"] != "qwen3-asr-0.6b" {
		t.Fatalf("with the role: %v", got)
	}
	// «off» apaga el rol, com roles.image; un provider que no existeix, també.
	for name, role := range map[string]config.Role{"off": {Provider: "halogen", Model: "off"}, "missing provider": {Provider: "missing", Model: "qwen3-asr-0.6b"}} {
		s.cfg.Roles["transcribe"] = role
		if off := voiceCaps(t, s); off["transcribe"] != false || off["transcribe_model"] != nil {
			t.Errorf("%s: %v", name, off)
		}
	}
}

func TestVoiceTranscribeSendsOfficialMultipart(t *testing.T) {
	up := newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"text":"  Bon dia, com va això?  "}`))
	})
	s := voiceTestServer(t, up.URL, map[string]config.Role{"transcribe": {Model: "qwen3-asr-0.6b"}})
	wav := testWAV(16000, 1.5)

	rec := voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", wav)
	if rec.Code != 200 {
		t.Fatalf("transcribe: %d %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !sameJSON(out, map[string]any{"text": "Bon dia, com va això?", "model": "qwen3-asr-0.6b", "seconds": 1.5}) {
		t.Fatalf("answer: %v", out)
	}
	if len(up.calls) != 1 {
		t.Fatalf("upstream calls: %d", len(up.calls))
	}
	call := up.calls[0]
	if call.Method+" "+call.URL.Path != "POST /v1/audio/transcriptions" {
		t.Fatalf("upstream route: %s %s", call.Method, call.URL.Path)
	}
	if call.Header.Get("Authorization") != "" {
		t.Errorf("no key configured, but Authorization sent")
	}
	// Només model i file: l'idioma no s'envia si el config no el fixa.
	if !sameStrings(up.forms[0], map[string]string{"model": "qwen3-asr-0.6b"}) {
		t.Fatalf("multipart fields: %v", up.forms[0])
	}
	if len(up.files) != 1 || !bytes.Equal(up.files[0], wav) || up.heads[0] != "audio.wav|audio/wav" {
		t.Fatalf("multipart file: %d files, %q", len(up.files), up.heads)
	}
}

// roles.transcribe.language fixa l'idioma, i la clau del provider hi va.
func TestVoiceTranscribeLanguageAndKey(t *testing.T) {
	up := newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"text":"hola"}`)) })
	s := voiceTestServer(t, up.URL, map[string]config.Role{"transcribe": {Model: "qwen3-asr-0.6b", Language: "ca"}})
	s.cfg.Providers["halogen"] = config.Provider{BaseURL: up.URL + "/v1/", APIKey: "test-key"}
	if rec := voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", testWAV(16000, 1)); rec.Code != 200 {
		t.Fatalf("transcribe with language: %d %s", rec.Code, rec.Body.String())
	}
	if !sameStrings(up.forms[0], map[string]string{"model": "qwen3-asr-0.6b", "language": "ca"}) {
		t.Fatalf("multipart fields with language: %v", up.forms[0])
	}
	if up.calls[0].URL.Path != "/v1/audio/transcriptions" || up.calls[0].Header.Get("Authorization") != "Bearer test-key" {
		t.Fatalf("call: %s %q", up.calls[0].URL.Path, up.calls[0].Header.Get("Authorization"))
	}
}

func TestVoiceTranscribeRefusesBeforeCallingTheModel(t *testing.T) {
	up := newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"text":"no"}`))
	})
	s := voiceTestServer(t, up.URL, map[string]config.Role{"transcribe": {Model: "qwen3-asr-0.6b"}})

	webm := append([]byte{0x1A, 0x45, 0xDF, 0xA3}, bytes.Repeat([]byte{1}, 400)...)
	// 20 minuts i un segon, a 8 kHz i 8 bits per no passar dels 25 MiB.
	long := testWAVBits(8000, 8, 8000*(20*60+1))
	// 25 MiB i un tros: massa gran encara que duri poc (48 kHz).
	big := testWAVBits(48000, 16, (25<<20)/2+1024)
	cases := []struct {
		name   string
		method string
		body   []byte
		want   int
	}{
		{"GET", http.MethodGet, nil, http.StatusMethodNotAllowed},
		{"webm", http.MethodPost, webm, http.StatusUnsupportedMediaType},
		{"empty", http.MethodPost, nil, http.StatusUnsupportedMediaType},
		{"wav without audio", http.MethodPost, testWAV(16000, 0), http.StatusUnsupportedMediaType},
		{"over 20 minutes", http.MethodPost, long, http.StatusRequestEntityTooLarge},
		{"over 25 MiB", http.MethodPost, big, http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		if rec := voiceCall(s.handleVoiceTranscribe, c.method, "audio/wav", c.body); rec.Code != c.want {
			t.Errorf("%s: %d, want %d (%s)", c.name, rec.Code, c.want, strings.TrimSpace(rec.Body.String()))
		}
	}
	// Just al límit sí que passa: 20 minuts clavats.
	if rec := voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", testWAVBits(8000, 8, 8000*20*60)); rec.Code != 200 {
		t.Errorf("exactly 20 minutes: %d %s", rec.Code, rec.Body.String())
	}
	if len(up.calls) != 1 {
		t.Fatalf("the model was called %d times, want 1 (only the valid recording)", len(up.calls))
	}

	// Sense el rol, 501 i cap crida.
	bare := goalTestServer(t)
	if rec := voiceCall(bare.handleVoiceTranscribe, http.MethodPost, "audio/wav", testWAV(16000, 1)); rec.Code != http.StatusNotImplemented {
		t.Errorf("no role: %d", rec.Code)
	}
}

// errorUpstream: un servidor de models que respon el que digui el test.
type errorUpstream struct {
	*fakeVoiceUpstream
	status int
	body   string
	retry  string
}

func newErrorUpstream(t *testing.T) (*errorUpstream, *Server) {
	t.Helper()
	e := &errorUpstream{status: http.StatusOK}
	e.fakeVoiceUpstream = newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		if e.retry != "" {
			w.Header().Set("Retry-After", e.retry)
		}
		w.WriteHeader(e.status)
		_, _ = w.Write([]byte(e.body))
	})
	return e, voiceTestServer(t, e.URL, map[string]config.Role{"transcribe": {Model: "qwen3-asr-0.6b"}})
}

// El que diu el servidor de models quan falla arriba a la persona, i no es
// prova res més: ni un altre camí ni un altre servei.
func TestVoiceErrorsAreShownAsTheyAre(t *testing.T) {
	up, s := newErrorUpstream(t)
	up.status, up.body, up.retry = http.StatusServiceUnavailable, `{"error":{"message":"not enough host memory for qwen3-asr-0.6b","code":"host_memory"}}`, "30"
	rec := voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", testWAV(16000, 1))
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") != "30" {
		t.Fatalf("503: %d Retry-After=%q", rec.Code, rec.Header().Get("Retry-After"))
	}
	for _, part := range []string{"qwen3-asr-0.6b (halogen)", "HTTP 503", "not enough host memory", "host_memory"} {
		if !strings.Contains(rec.Body.String(), part) {
			t.Errorf("503 message %q lacks %q", rec.Body.String(), part)
		}
	}
	// Un model que no està carregat: l'error del servidor de models, amb un 502.
	up.status, up.body, up.retry = http.StatusNotFound, `{"error":"model qwen3-asr-0.6b is not loaded"}`, ""
	rec = voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", testWAV(16000, 1))
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "is not loaded") || !strings.Contains(rec.Body.String(), "HTTP 404") {
		t.Fatalf("404: %d %s", rec.Code, rec.Body.String())
	}
	if len(up.calls) != 2 {
		t.Errorf("calls: %d, want one per request", len(up.calls))
	}
}

// Un 200 que no és el que havia de ser no es fa passar per bo.
func TestVoiceWrongAnswersAreErrors(t *testing.T) {
	up, s := newErrorUpstream(t)
	wav := testWAV(16000, 1)
	// Una transcripció sense el camp text, o que no és JSON (l'HTML d'un intermediari).
	for _, body := range []string{`{"ok":true}`, `<html>502</html>`} {
		up.body = body
		rec := voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", wav)
		if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "no text in the answer") {
			t.Fatalf("answer %q: %d %s", body, rec.Code, rec.Body.String())
		}
	}
	// Una gravació sense veu sí: text buit, 200.
	up.body = `{"text":""}`
	if rec := voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", wav); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"text":""`) {
		t.Fatalf("empty transcription: %d %s", rec.Code, rec.Body.String())
	}
}

// El servidor de models apagat: 502 i el nom de qui no respon.
func TestVoiceModelServerDown(t *testing.T) {
	up, s := newErrorUpstream(t)
	up.Close()
	rec := voiceCall(s.handleVoiceTranscribe, http.MethodPost, "audio/wav", testWAV(16000, 1))
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "qwen3-asr-0.6b (halogen)") {
		t.Errorf("model server down: %d %s", rec.Code, rec.Body.String())
	}
	noUpstreamAddress(t, up.URL, rec.Body.String())
	if len(up.calls) != 0 {
		t.Errorf("calls after close: %d", len(up.calls))
	}
}

// Les rutes de veu demanen la mateixa clau que la resta de /api.
func TestVoiceRoutesNeedAuthentication(t *testing.T) {
	up := newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"text":"hola"}`)) })
	s := voiceTestServer(t, up.URL, map[string]config.Role{"transcribe": {Model: "qwen3-asr-0.6b"}})
	s.Token = "secret-for-this-test"
	h := s.Handler()
	do := func(method, path, token string, body []byte) int {
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	wav := testWAV(16000, 1)
	for _, c := range []struct {
		method, path string
		body         []byte
	}{
		{http.MethodGet, "/api/voice", nil},
		{http.MethodPost, "/api/voice/transcribe", wav},
	} {
		if code := do(c.method, c.path, "", c.body); code != http.StatusUnauthorized {
			t.Errorf("%s without a token: %d", c.path, code)
		}
		if code := do(c.method, c.path, "wrong", c.body); code != http.StatusUnauthorized {
			t.Errorf("%s with a wrong token: %d", c.path, code)
		}
	}
	if len(up.calls) != 0 {
		t.Fatalf("the model was reached without a token (%d calls)", len(up.calls))
	}
	if code := do(http.MethodGet, "/api/voice", "secret-for-this-test", nil); code != 200 {
		t.Errorf("GET /api/voice with the token: %d", code)
	}
	if code := do(http.MethodPost, "/api/voice/transcribe", "secret-for-this-test", wav); code != 200 || len(up.calls) != 1 {
		t.Errorf("transcribe with the token: %d (%d calls)", code, len(up.calls))
	}
	// Cap ruta de veu deixa triar el camí del servidor de models.
	for _, path := range []string{"/api/voice/models", "/api/voice/v1/chat/completions"} {
		if code := do(http.MethodPost, path, "secret-for-this-test", []byte(`{}`)); code == 200 {
			t.Errorf("%s answered 200", path)
		}
	}
	if len(up.calls) != 1 {
		t.Errorf("an unknown voice path reached the model server (%d calls)", len(up.calls))
	}
}

func TestWavSeconds(t *testing.T) {
	if secs, err := wavSeconds(testWAV(16000, 2.25)); err != nil || secs != 2.25 {
		t.Errorf("16 kHz: %v %v", secs, err)
	}
	if secs, err := wavSeconds(testWAVBits(48000, 8, 24000)); err != nil || secs != 0.5 {
		t.Errorf("8 bits: %v %v", secs, err)
	}
	// Un tros LIST abans de fmt/data, i una mida de data que no es coneixia en gravar.
	wav := testWAV(8000, 1)
	withList := append(append(append([]byte{}, wav[:12]...), []byte("LIST\x05\x00\x00\x00abcde\x00")...), wav[12:]...)
	if secs, err := wavSeconds(withList); err != nil || secs != 1 {
		t.Errorf("LIST chunk: %v %v", secs, err)
	}
	streamed := append([]byte{}, wav...)
	binary.LittleEndian.PutUint32(streamed[40:44], 0xFFFFFFFF)
	if secs, err := wavSeconds(streamed); err != nil || secs != 1 {
		t.Errorf("streamed size: %v %v", secs, err)
	}
	mp3ish := append([]byte{}, wav...)
	binary.LittleEndian.PutUint16(mp3ish[20:22], 0x55) // MPEG Layer 3 dins d'un RIFF
	for name, bad := range map[string][]byte{"empty": nil, "text": []byte("RIFFxxxxWAVE"), "ogg": []byte("OggS\x00\x02 some opus"), "compressed": mp3ish, "truncated": wav[:30]} {
		if _, err := wavSeconds(bad); err == nil {
			t.Errorf("%s accepted as WAV", name)
		}
	}
}

// noUpstreamAddress: el que es respon al navegador no diu on és el servidor de
// models (ni l'URL, ni l'amfitrió, ni el port).
func noUpstreamAddress(t *testing.T, upstream, body string) {
	t.Helper()
	host := strings.TrimPrefix(upstream, "http://")
	_, port, _ := strings.Cut(host, ":")
	for _, part := range []string{"http://", host, port, "dial", "/v1/"} {
		if part != "" && strings.Contains(body, part) {
			t.Errorf("the answer %q gives away %q", strings.TrimSpace(body), part)
		}
	}
}

func sameStrings(got, want map[string]string) bool {
	if len(got) != len(want) {
		return false
	}
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}
