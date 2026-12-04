package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"gregal/internal/config"
)

// Lectura en veu alta amb el model del servidor: roles.speech, cap al
// /audio/speech de qualsevol servidor compatible amb OpenAI. Les regles són
// les de voice_api.go: del client només s'accepta el text i una veu de la
// llista, i una fallada del servidor de models es mostra tal com és.
//
// El que canvia d'un model a un altre es decideix pel nom del model, no pel
// servidor que el serveix: qwen3-tts-*-customvoice té nou veus i un camp
// language propi; de qualsevol altre model només se'n sap la veu que digui
// roles.speech.voice (alloy, per exemple).

const (
	// maxSpeechChars: /audio/speech accepta fins a 4.096 caràcters per petició
	// (uns dos minuts i mig d'àudio); la web parteix els textos més llargs.
	maxSpeechChars = 4096
	// maxSpeechBytes: dos minuts i mig a 24 kHz i 16 bits són uns 7 MB.
	maxSpeechBytes = 64 << 20

	speechTimeout = 5 * time.Minute
)

// qwenVoices: les nou veus de qwen3-tts-*-customvoice. No n'accepta cap altra.
var qwenVoices = []string{"aiden", "dylan", "eric", "ono_anna", "ryan", "serena", "sohee", "uncle_fu", "vivian"}

// qwenSpeechLanguages: els valors de language que accepta qwen3-tts. El català
// no hi és: «auto» deixa que el model el dedueixi del text.
var qwenSpeechLanguages = []string{"auto", "chinese", "english", "french", "german", "italian", "japanese", "korean", "portuguese", "russian", "spanish", "beijing_dialect", "sichuan_dialect"}

// defaultQwenVoice: la veu de qwen3-tts quan roles.speech.voice és buit. No hi
// ha cap veu catalana; quina sona millor en català encara no s'ha mesurat.
const defaultQwenVoice = "ryan"

func qwenTTSModel(model string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(model)), "qwen3-tts")
}

// speechVoices: les veus que el client pot demanar i la que surt per defecte.
// Amb qwen3-tts són les seves nou; amb qualsevol altre model, només la de
// roles.speech.voice.
func speechVoices(role config.Role) (voices []string, def string) {
	def = strings.ToLower(strings.TrimSpace(role.Voice))
	if qwenTTSModel(role.Model) {
		if !containsString(qwenVoices, def) {
			def = defaultQwenVoice
		}
		return qwenVoices, def
	}
	if def == "" {
		return nil, ""
	}
	return []string{def}, def
}

// speechInstructions: qwen3-tts-0.6b rebutja instructions; el d'1,7B l'admet.
func speechInstructions(role config.Role) string {
	text := strings.TrimSpace(role.Instructions)
	if text == "" || (qwenTTSModel(role.Model) && !strings.Contains(strings.ToLower(role.Model), "1.7b")) {
		return ""
	}
	return text
}

// speechLanguage: el camp language de la petició, que no és de l'API d'OpenAI.
// Només s'envia si roles.speech.language el fixa, o a qwen3-tts, que el té
// («auto» per defecte) i només n'accepta els de la seva llista (ok = false si
// el del config no hi és).
func speechLanguage(role config.Role) (language string, ok bool) {
	language = strings.ToLower(strings.TrimSpace(role.Language))
	if !qwenTTSModel(role.Model) {
		return language, true
	}
	if language == "" {
		return "auto", true
	}
	return language, containsString(qwenSpeechLanguages, language)
}

// speechCaps afegeix a GET /api/voice el que aquest servidor pot llegir.
func (s *Server) speechCaps(out map[string]any) {
	out["speech"], out["max_speech_chars"] = false, maxSpeechChars
	role, _, ok := s.voiceBackend("speech")
	if !ok {
		return
	}
	if voices, def := speechVoices(role); len(voices) > 0 {
		out["speech"], out["speech_model"], out["voices"], out["voice"] = true, role.Model, voices, def
	}
}

// handleVoiceSpeech: POST /api/voice/speech {text, voice?} → audio/wav.
func (s *Server) handleVoiceSpeech(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	role, p, ok := s.voiceBackend("speech")
	voices, def := speechVoices(role)
	if !ok || len(voices) == 0 {
		http.Error(w, s.tr("Aquest servidor no té la veu configurada (roles.speech, amb model i veu).", "This server has no speech model configured (roles.speech, with a model and a voice)."), http.StatusNotImplemented)
		return
	}
	var req struct {
		Text  string `json:"text"`
		Voice string `json:"voice"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		http.Error(w, s.tr("petició il·legible", "unreadable request"), http.StatusBadRequest)
		return
	}
	text := strings.TrimSpace(req.Text)
	if text == "" {
		http.Error(w, s.tr("No hi ha text per llegir.", "There is no text to read."), http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(text) > maxSpeechChars {
		http.Error(w, s.tr("El text passa de 4.096 caràcters: envia'l a trossos.", "The text is over 4,096 characters: send it in parts."), http.StatusRequestEntityTooLarge)
		return
	}
	voice := strings.ToLower(strings.TrimSpace(req.Voice))
	if voice == "" {
		voice = def
	}
	if !containsString(voices, voice) {
		http.Error(w, s.tr("Aquesta veu no existeix. Les que hi ha: ", "Unknown voice. Available: ")+strings.Join(voices, ", "), http.StatusBadRequest)
		return
	}
	language, ok := speechLanguage(role)
	if !ok {
		http.Error(w, s.tr("roles.speech.language no és cap dels valors que accepta el model: ", "roles.speech.language is not one of the values the model accepts: ")+strings.Join(qwenSpeechLanguages, ", "), http.StatusInternalServerError)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), speechTimeout)
	defer cancel()
	wav, err := speechWAV(ctx, p, role, text, voice, language)
	if err != nil {
		s.voiceError(w, role, err)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(wav)
}

// speechWAV demana l'àudio amb els camps d'OpenAI (model, input, voice,
// response_format), sempre en WAV i sense speed: tothom el sap fer, i hi ha
// models (qwen3-tts) que rebutgen el MP3 i qualsevol velocitat que no sigui 1.
func speechWAV(ctx context.Context, p config.Provider, role config.Role, text, voice, language string) ([]byte, error) {
	payload := map[string]any{"model": role.Model, "input": text, "voice": voice, "response_format": "wav"}
	if language != "" {
		payload["language"] = language
	}
	if ins := speechInstructions(role); ins != "" {
		payload["instructions"] = ins
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(p.BaseURL, "/")+"/audio/speech", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	wav, err := voiceDo(req, p, maxSpeechBytes)
	if err != nil {
		return nil, err
	}
	if _, err := wavSeconds(wav); err != nil {
		return nil, errors.New("the speech model did not return WAV audio")
	}
	return wav, nil
}
