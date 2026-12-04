package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/config"
)

// speechErrorUpstream: el servidor de models que respon el que digui el test,
// amb roles.speech apuntant-hi.
func speechErrorUpstream(t *testing.T) (*errorUpstream, *Server) {
	t.Helper()
	up, s := newErrorUpstream(t)
	s.cfg.Roles["speech"] = config.Role{Provider: "halogen", Model: "qwen3-tts-1.7b-customvoice"}
	return up, s
}

func TestVoiceSpeechCapabilities(t *testing.T) {
	s := voiceTestServer(t, "http://127.0.0.1:1", map[string]config.Role{"speech": {Model: "qwen3-tts-1.7b-customvoice"}})
	got := voiceCaps(t, s)
	for k, v := range map[string]any{"transcribe": false, "speech": true, "speech_model": "qwen3-tts-1.7b-customvoice", "voice": "ryan", "max_speech_chars": float64(4096)} {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
	// Les nou veus del model, i cap més.
	voices, _ := json.Marshal(got["voices"])
	if string(voices) != `["aiden","dylan","eric","ono_anna","ryan","serena","sohee","uncle_fu","vivian"]` {
		t.Fatalf("voices: %s", voices)
	}

	// roles.speech.voice tria la veu per defecte si és de la llista; una que
	// no ho és (alloy) no, i queda la de sempre.
	for voice, expect := range map[string]string{"Serena": "serena", "alloy": "ryan"} {
		s.cfg.Roles["speech"] = config.Role{Provider: "halogen", Model: "qwen3-tts-0.6b-customvoice", Voice: voice}
		if v := voiceCaps(t, s)["voice"]; v != expect {
			t.Errorf("roles.speech.voice %q → %v, want %s", voice, v, expect)
		}
	}
	// Qualsevol altre model compatible: la veu és la del config, i només aquesta.
	s.cfg.Roles["speech"] = config.Role{Provider: "halogen", Model: "other-tts", Voice: "Alloy"}
	other := voiceCaps(t, s)
	voices, _ = json.Marshal(other["voices"])
	if other["speech"] != true || other["voice"] != "alloy" || string(voices) != `["alloy"]` {
		t.Errorf("other model: %v", other)
	}
	// Sense veu no se sap què demanar-li; i «off» apaga el rol, com roles.image.
	for name, role := range map[string]config.Role{"no voice": {Provider: "halogen", Model: "other-tts"}, "off": {Provider: "halogen", Model: "off"}} {
		s.cfg.Roles["speech"] = role
		if off := voiceCaps(t, s); off["speech"] != false || off["voices"] != nil {
			t.Errorf("%s: %v", name, off)
		}
	}
}

func TestVoiceSpeechSendsOfficialJSON(t *testing.T) {
	wav := testWAV(24000, 0.5)
	up := newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		_, _ = w.Write(wav)
	})
	s := voiceTestServer(t, up.URL, nil)
	cases := []struct {
		name string
		role config.Role
		body string
		want map[string]any
	}{
		{"defaults", config.Role{Model: "qwen3-tts-1.7b-customvoice"}, `{"text":"  Bon dia!  "}`,
			map[string]any{"model": "qwen3-tts-1.7b-customvoice", "input": "Bon dia!", "voice": "ryan", "language": "auto", "response_format": "wav"}},
		// La veu que tria la persona (de la llista) i l'idioma i l'estil del config.
		{"chosen voice, config language and style", config.Role{Model: "qwen3-tts-1.7b-customvoice", Voice: "vivian", Language: "Spanish", Instructions: "calm narrator"}, `{"text":"Hola","voice":"Uncle_Fu"}`,
			map[string]any{"model": "qwen3-tts-1.7b-customvoice", "input": "Hola", "voice": "uncle_fu", "language": "spanish", "response_format": "wav", "instructions": "calm narrator"}},
		// El 0.6B rebutja instructions: no se li envien encara que el config en tingui.
		{"0.6b gets no instructions", config.Role{Model: "qwen3-tts-0.6b-customvoice", Voice: "vivian", Instructions: "calm narrator"}, `{"text":"Hola"}`,
			map[string]any{"model": "qwen3-tts-0.6b-customvoice", "input": "Hola", "voice": "vivian", "language": "auto", "response_format": "wav"}},
		// Un altre model compatible amb OpenAI: només els camps d'OpenAI, sense language.
		{"another model gets OpenAI's fields only", config.Role{Model: "other-tts", Voice: "alloy"}, `{"text":"Hola"}`,
			map[string]any{"model": "other-tts", "input": "Hola", "voice": "alloy", "response_format": "wav"}},
		// …i el que el config hi afegeixi expressament.
		{"another model with config language and style", config.Role{Model: "other-tts", Voice: "alloy", Language: "ca", Instructions: "calm narrator"}, `{"text":"Hola","voice":"alloy"}`,
			map[string]any{"model": "other-tts", "input": "Hola", "voice": "alloy", "language": "ca", "response_format": "wav", "instructions": "calm narrator"}},
	}
	for i, c := range cases {
		c.role.Provider = "halogen"
		s.cfg.Roles["speech"] = c.role
		rec := voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", []byte(c.body))
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "audio/wav" || !bytes.Equal(rec.Body.Bytes(), wav) {
			t.Fatalf("%s: %d %q %d bytes: %s", c.name, rec.Code, rec.Header().Get("Content-Type"), rec.Body.Len(), clipTest(rec.Body.String()))
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: Cache-Control = %q", c.name, rec.Header().Get("Cache-Control"))
		}
		call := up.calls[i]
		if call.Method+" "+call.URL.Path != "POST /v1/audio/speech" || !strings.HasPrefix(call.Header.Get("Content-Type"), "application/json") {
			t.Fatalf("%s: upstream route %s %s %q", c.name, call.Method, call.URL.Path, call.Header.Get("Content-Type"))
		}
		// Exactament aquests camps: ni speed, ni stream, ni cap altre.
		if !sameJSON(up.jsons[i], c.want) {
			t.Fatalf("%s: upstream body = %v, want %v", c.name, up.jsons[i], c.want)
		}
	}
}

func TestVoiceSpeechRefusesBeforeCallingTheModel(t *testing.T) {
	up := newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(testWAV(24000, 0.1)) })
	s := voiceTestServer(t, up.URL, map[string]config.Role{"speech": {Model: "qwen3-tts-1.7b-customvoice"}})
	long, _ := json.Marshal(map[string]string{"text": strings.Repeat("à", 4097)})
	cases := []struct {
		name, method, body string
		want               int
	}{
		{"GET", http.MethodGet, ``, http.StatusMethodNotAllowed},
		{"not JSON", http.MethodPost, `hola`, http.StatusBadRequest},
		{"empty text", http.MethodPost, `{"text":"   "}`, http.StatusBadRequest},
		{"a voice the model does not have", http.MethodPost, `{"text":"Hola","voice":"alloy"}`, http.StatusBadRequest},
		{"made-up voice", http.MethodPost, `{"text":"Hola","voice":"../ryan"}`, http.StatusBadRequest},
		{"too long", http.MethodPost, string(long), http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		if rec := voiceCall(s.handleVoiceSpeech, c.method, "application/json", []byte(c.body)); rec.Code != c.want {
			t.Errorf("%s: %d, want %d (%s)", c.name, rec.Code, c.want, strings.TrimSpace(rec.Body.String()))
		}
	}
	// 4.096 caràcters (no bytes) sí que passen.
	limit, _ := json.Marshal(map[string]string{"text": strings.Repeat("à", 4096)})
	if rec := voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", limit); rec.Code != 200 {
		t.Errorf("4096 characters: %d %s", rec.Code, clipTest(rec.Body.String()))
	}
	// Un idioma que qwen3-tts no té (el català) és un error del config, i es diu.
	s.cfg.Roles["speech"] = config.Role{Provider: "halogen", Model: "qwen3-tts-1.7b-customvoice", Language: "catalan"}
	rec := voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", []byte(`{"text":"Hola"}`))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "roles.speech.language") {
		t.Errorf("catalan as language: %d %s", rec.Code, rec.Body.String())
	}
	if len(up.calls) != 1 {
		t.Fatalf("the model was called %d times, want 1", len(up.calls))
	}

	// Un altre model només parla amb la veu del config: sense veu, 501; i amb
	// veu, cap altra.
	s.cfg.Roles["speech"] = config.Role{Provider: "halogen", Model: "other-tts"}
	if rec := voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", []byte(`{"text":"Hola","voice":"ryan"}`)); rec.Code != http.StatusNotImplemented {
		t.Errorf("other model without a voice: %d", rec.Code)
	}
	s.cfg.Roles["speech"] = config.Role{Provider: "halogen", Model: "other-tts", Voice: "alloy"}
	if rec := voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", []byte(`{"text":"Hola","voice":"ryan"}`)); rec.Code != http.StatusBadRequest {
		t.Errorf("other model with another voice: %d", rec.Code)
	}
	// Sense el rol, 501.
	if rec := voiceCall(goalTestServer(t).handleVoiceSpeech, http.MethodPost, "application/json", []byte(`{"text":"Hola"}`)); rec.Code != http.StatusNotImplemented {
		t.Errorf("no role: %d", rec.Code)
	}
	if len(up.calls) != 1 {
		t.Fatalf("the model was called %d times, want 1", len(up.calls))
	}
}

// Un model que no està carregat: l'error del servidor de models, amb un 502,
// i no es prova res més.
func TestVoiceSpeechErrorsAreShownAsTheyAre(t *testing.T) {
	up, s := speechErrorUpstream(t)
	up.status, up.body = http.StatusNotFound, `{"error":"model qwen3-tts-1.7b-customvoice is not loaded"}`
	rec := voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", []byte(`{"text":"Hola"}`))
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "is not loaded") || !strings.Contains(rec.Body.String(), "HTTP 404") {
		t.Fatalf("404: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "qwen3-tts-1.7b-customvoice (halogen)") {
		t.Errorf("404 message %q does not say who failed", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); strings.HasPrefix(ct, "audio/") {
		t.Errorf("an error answered as audio: %q", ct)
	}
	// Un 200 que no és WAV (un MP3, l'HTML d'un intermediari) no es fa passar per bo.
	up.status, up.body = http.StatusOK, "ID3 not a wav"
	rec = voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", []byte(`{"text":"Hola"}`))
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "the audio is not WAV") {
		t.Fatalf("non-WAV answer: %d %s", rec.Code, rec.Body.String())
	}
	if len(up.calls) != 2 {
		t.Errorf("calls: %d, want one per request", len(up.calls))
	}
	// El servidor de models apagat: 502 i el nom de qui no respon.
	up.Close()
	rec = voiceCall(s.handleVoiceSpeech, http.MethodPost, "application/json", []byte(`{"text":"Hola"}`))
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "(halogen)") {
		t.Errorf("model server down: %d %s", rec.Code, rec.Body.String())
	}
	noUpstreamAddress(t, up.URL, rec.Body.String())
}

// La lectura demana la mateixa clau que la resta de /api.
func TestVoiceSpeechRouteNeedsAuthentication(t *testing.T) {
	up := newFakeVoiceUpstream(t, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(testWAV(24000, 0.1)) })
	s := voiceTestServer(t, up.URL, map[string]config.Role{"speech": {Model: "qwen3-tts-1.7b-customvoice"}})
	s.Token = "secret-for-this-test"
	h := s.Handler()
	do := func(token string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/voice/speech", strings.NewReader(`{"text":"Hola"}`))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for _, token := range []string{"", "wrong"} {
		if code := do(token); code != http.StatusUnauthorized {
			t.Errorf("token %q: %d", token, code)
		}
	}
	if len(up.calls) != 0 {
		t.Fatalf("the model was reached without a token (%d calls)", len(up.calls))
	}
	if code := do("secret-for-this-test"); code != 200 || len(up.calls) != 1 {
		t.Errorf("with the token: %d (%d calls)", code, len(up.calls))
	}
}

func clipTest(s string) string {
	if len(s) > 200 {
		return s[:200] + "…"
	}
	return s
}
