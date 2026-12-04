package web

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"

	"gregal/internal/config"
)

// Veu amb el model del servidor: el dictat i la conversa per veu de la web
// poden transcriure amb el /audio/transcriptions de qualsevol servidor
// compatible amb OpenAI, en comptes de la Web Speech API del navegador.
//
// Es configura com roles.image: roles.transcribe, amb provider i model. Sense
// el rol, la ruta respon 501 i la web no l'ofereix.
//
// El navegador no parla mai amb el servidor de models: les rutes de veu
// demanen la mateixa autenticació que la resta de /api, i el camí, el model i
// els camps que s'envien es decideixen aquí. No és cap passarel·la: del
// client només s'accepta l'àudio, en WAV (el format que tots els servidors
// saben llegir; n'hi ha que no accepten WebM ni Opus). Si el servidor de
// models falla, l'error torna tal com és: no hi ha cap segon servei ni cap
// reconeixement extern de recanvi.

// Límits d'una gravació: 25 MiB (el d'OpenAI) i 20 minuts (el de Halogen,
// https://peonist.ai/halogen/docs/NPU/#speech-to-text), el que arribi abans.
const (
	maxTranscribeBytes   = 25 << 20
	maxTranscribeSeconds = 20 * 60

	transcribeTimeout = 10 * time.Minute
)

// voiceHTTP no té termini propi: el posa cada petició amb el seu context.
var voiceHTTP = &http.Client{}

// voiceBackend: el rol de veu (transcribe o speech) i el seu provider.
func (s *Server) voiceBackend(name string) (config.Role, config.Provider, bool) {
	if s.cfg == nil {
		return config.Role{}, config.Provider{}, false
	}
	role, ok := s.cfg.Roles[name]
	model := strings.TrimSpace(role.Model)
	if !ok || model == "" || strings.EqualFold(model, "off") {
		return role, config.Provider{}, false
	}
	p, ok := s.cfg.Providers[role.Provider]
	if !ok || strings.TrimSpace(p.BaseURL) == "" {
		return role, config.Provider{}, false
	}
	role.Model = model
	return role, p, true
}

// handleVoice: GET /api/voice diu què pot fer aquest servidor amb la veu.
func (s *Server) handleVoice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
		return
	}
	out := map[string]any{"transcribe": false, "max_wav_bytes": maxTranscribeBytes, "max_wav_seconds": maxTranscribeSeconds}
	if role, _, ok := s.voiceBackend("transcribe"); ok {
		out["transcribe"], out["transcribe_model"] = true, role.Model
	}
	s.speechCaps(out)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, out)
}

// handleVoiceTranscribe: POST /api/voice/transcribe, el cos és un WAV.
func (s *Server) handleVoiceTranscribe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	role, p, ok := s.voiceBackend("transcribe")
	if !ok {
		http.Error(w, s.tr("Aquest servidor no té el dictat configurat (roles.transcribe).", "This server has no dictation model configured (roles.transcribe)."), http.StatusNotImplemented)
		return
	}
	wav, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxTranscribeBytes))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, s.tr("La gravació passa de 25 MiB: fes-la més curta.", "The recording is over 25 MiB: make it shorter."), http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, s.tr("No s'ha pogut llegir la gravació.", "Could not read the recording."), http.StatusBadRequest)
		return
	}
	secs, err := wavSeconds(wav)
	if err != nil {
		http.Error(w, s.tr("La gravació no és un WAV vàlid: ", "The recording is not a valid WAV: ")+err.Error(), http.StatusUnsupportedMediaType)
		return
	}
	if secs > maxTranscribeSeconds {
		http.Error(w, s.tr("La gravació passa de 20 minuts: fes-la més curta.", "The recording is over 20 minutes: make it shorter."), http.StatusRequestEntityTooLarge)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), transcribeTimeout)
	defer cancel()
	text, err := transcribeWAV(ctx, p, role, wav)
	if err != nil {
		s.voiceError(w, role, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]any{"text": text, "model": role.Model, "seconds": secs})
}

// transcribeWAV envia el WAV en multipart, la forma d'OpenAI:
// model, file i, només si el config ho fixa, language.
func transcribeWAV(ctx context.Context, p config.Provider, role config.Role, wav []byte) (string, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.WriteField("model", role.Model)
	if lang := strings.TrimSpace(role.Language); lang != "" {
		_ = form.WriteField("language", lang)
	}
	head := textproto.MIMEHeader{}
	head.Set("Content-Disposition", `form-data; name="file"; filename="audio.wav"`)
	head.Set("Content-Type", "audio/wav")
	part, err := form.CreatePart(head)
	if err != nil {
		return "", err
	}
	_, _ = part.Write(wav)
	if err := form.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(p.BaseURL, "/")+"/audio/transcriptions", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	data, err := voiceDo(req, p, 1<<20)
	if err != nil {
		return "", err
	}
	var out struct {
		Text *string `json:"text"`
	}
	if err := json.Unmarshal(data, &out); err != nil || out.Text == nil {
		return "", voiceAnswerError("no text in the answer")
	}
	return strings.TrimSpace(*out.Text), nil
}

// voiceUpstreamError: el servidor de models ha respost amb un error.
type voiceUpstreamError struct {
	Status     int
	Message    string
	RetryAfter string
}

func (e *voiceUpstreamError) Error() string { return fmt.Sprintf("HTTP %d: %s", e.Status, e.Message) }

// voiceAnswerError: el servidor de models ha respost, però no el que havia de
// respondre. El text és nostre i es pot ensenyar.
type voiceAnswerError string

func (e voiceAnswerError) Error() string { return string(e) }

func voiceDo(req *http.Request, p config.Provider, limit int64) ([]byte, error) {
	if p.HasAPIKey() {
		req.Header.Set("Authorization", "Bearer "+p.APIKey)
	}
	resp, err := voiceHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		return nil, &voiceUpstreamError{Status: resp.StatusCode, Message: upstreamMessage(raw), RetryAfter: resp.Header.Get("Retry-After")}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, voiceAnswerError("the answer is too large")
	}
	return data, nil
}

// upstreamMessage treu el missatge d'un error amb forma d'OpenAI
// ({"error":{"message":…}} o {"error":"…"}); si no ho és, el cos retallat.
func upstreamMessage(raw []byte) string {
	var shaped struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(raw, &shaped) == nil && len(shaped.Error) > 0 {
		var obj struct {
			Message string `json:"message"`
			Code    any    `json:"code"`
		}
		if json.Unmarshal(shaped.Error, &obj) == nil && obj.Message != "" {
			if code, ok := obj.Code.(string); ok && code != "" {
				return imgClip(obj.Message + " (" + code + ")")
			}
			return imgClip(obj.Message)
		}
		var text string
		if json.Unmarshal(shaped.Error, &text) == nil && text != "" {
			return imgClip(text)
		}
	}
	return imgClip(string(raw))
}

// voiceError explica la fallada sense amagar-la: qui ha fallat (model i
// provider) i què ha dit. Un 503 del servidor de models (memòria, cua plena)
// es conserva amb el seu Retry-After; la resta és un 502. Un error de
// transport (no s'hi arriba, es talla) porta l'adreça del servidor de models:
// va al registre i al client només se li diu que no respon.
func (s *Server) voiceError(w http.ResponseWriter, role config.Role, err error) {
	who := role.Model + " (" + role.Provider + ")"
	var up *voiceUpstreamError
	var answer voiceAnswerError
	switch {
	case errors.As(err, &up):
		status := http.StatusBadGateway
		if up.Status == http.StatusServiceUnavailable {
			status = http.StatusServiceUnavailable
			if up.RetryAfter != "" {
				w.Header().Set("Retry-After", up.RetryAfter)
			}
		}
		http.Error(w, s.tr("El model de veu ", "The voice model ")+who+s.tr(" ha rebutjat la petició: ", " refused the request: ")+up.Error(), status)
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, s.tr("El model de veu ", "The voice model ")+who+s.tr(" ha trigat massa a respondre.", " took too long to answer."), http.StatusGatewayTimeout)
	case errors.Is(err, context.Canceled):
		// Qui ho ha demanat ja no hi és (ha aturat la conversa).
		http.Error(w, "cancelled", http.StatusBadGateway)
	case errors.As(err, &answer):
		http.Error(w, s.tr("El model de veu ", "The voice model ")+who+s.tr(" ha respost malament: ", " gave a wrong answer: ")+string(answer), http.StatusBadGateway)
	default:
		log.Printf("voice: %s is not answering: %s", who, redactError(err))
		http.Error(w, s.tr("El model de veu ", "The voice model ")+who+s.tr(" no respon. El detall és al registre del servidor.", " is not answering. The detail is in the server log."), http.StatusBadGateway)
	}
}

// wavSeconds llegeix la capçalera d'un WAV (RIFF/WAVE, PCM o float) i en
// torna la durada. Només mira els trossos fmt i data.
func wavSeconds(b []byte) (float64, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return 0, errors.New("no RIFF/WAVE header")
	}
	var byteRate uint32
	for off := 12; off+8 <= len(b); {
		id, size := string(b[off:off+4]), int(binary.LittleEndian.Uint32(b[off+4:off+8]))
		off += 8
		rest := len(b) - off
		switch id {
		case "fmt ":
			if size < 16 || rest < 16 {
				return 0, errors.New("short fmt chunk")
			}
			rate, err := wavByteRate(b[off : off+16])
			if err != nil {
				return 0, err
			}
			byteRate = rate
		case "data":
			return wavDataSeconds(size, rest, byteRate)
		}
		if size < 0 || size > rest {
			break
		}
		off += size + size%2
	}
	return 0, errors.New("no audio")
}

// wavDataSeconds: la durada del tros data, que ha de venir després de fmt.
func wavDataSeconds(size, rest int, byteRate uint32) (float64, error) {
	if byteRate == 0 {
		return 0, errors.New("data before fmt")
	}
	// Un WAV fet en directe pot dur la mida a 0 o a 0xFFFFFFFF.
	if size <= 0 || size > rest {
		size = rest
	}
	if size == 0 {
		return 0, errors.New("no audio")
	}
	return float64(size) / float64(byteRate), nil
}

// wavByteRate: els bytes per segon que diu el tros fmt, si és PCM o float.
func wavByteRate(f []byte) (uint32, error) {
	format := binary.LittleEndian.Uint16(f[0:2])
	channels := binary.LittleEndian.Uint16(f[2:4])
	rate := binary.LittleEndian.Uint32(f[4:8])
	align := binary.LittleEndian.Uint16(f[12:14])
	if format != 1 && format != 3 && format != 0xFFFE {
		return 0, errors.New("not PCM or float")
	}
	if channels == 0 || rate == 0 || align == 0 {
		return 0, errors.New("empty format")
	}
	return rate * uint32(align), nil
}
