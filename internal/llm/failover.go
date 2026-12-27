package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Target és un endpoint concret (provider + model).
type Target struct {
	BaseURL string
	APIKey  string
	Model   string
}

// IsRetryable diu si l'error justifica provar el fallback: errors de xarxa,
// 429 i 5xx. Els 400/401/403/404 són errors de configuració: reintentar
// amb un altre provider els amagaria, així que fallen directe.

// Buit400 detecta el 400 amb cos buit que torna opencode zen quan
// l'upstream s'ofega ({"model":"..."} i prou): no explica res, però en
// un torn amb històric gran és context excedit gairebé sempre.
func Buit400(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	if !strings.Contains(msg, "HTTP 400") {
		return false
	}
	i := strings.Index(msg, "HTTP 400: ")
	if i < 0 {
		return false
	}
	cos := strings.TrimSpace(msg[i+len("HTTP 400: "):])
	if cos == "" {
		return true
	}
	// {"model":"x"} i prou també és buit (sense error ni message).
	var probe struct {
		Error   *struct{} `json:"error"`
		Message string    `json:"message"`
	}
	if json.Unmarshal([]byte(cos), &probe) == nil {
		return probe.Error == nil && probe.Message == ""
	}
	return false
}
func IsRetryable(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var lengthErr *LengthError
	var streamErr *StreamInterruptedError
	if errors.As(err, &lengthErr) || errors.As(err, &streamErr) {
		return false
	}
	msg := err.Error()
	if strings.Contains(msg, "HTTP 429") || strings.Contains(msg, "HTTP 5") {
		return true
	}
	if strings.Contains(msg, "HTTP 400") || strings.Contains(msg, "HTTP 401") ||
		strings.Contains(msg, "HTTP 403") || strings.Contains(msg, "HTTP 404") {
		return false
	}
	// Error de xarxa (connection refused, timeout, DNS…): el missatge no
	// és "provider %s: HTTP N" sinó l'error cru.
	if strings.HasPrefix(msg, "provider ") && strings.Contains(msg, "HTTP") {
		return false
	}
	return true
}

// fallbackHelps diu si val la pena provar el fallback. Un compte sense saldo
// (402) no es reintenta, però un altre compte sí que pot respondre; el mateix
// compte, no.
func fallbackHelps(err error, prim, fb Target) bool {
	if err != nil && strings.Contains(err.Error(), "HTTP 402") {
		return fb.BaseURL != prim.BaseURL || fb.APIKey != prim.APIKey
	}
	return IsRetryable(err)
}

// ChatWithToolsFO prova prim i, si falla amb error recuperable i hi ha
// fallback, ho torna a provar allà. Torna usedFb=true si ha respost el
// fallback (cal mostrar-ho: la resposta ve d'un altre model); a més crida
// notify(model) en aquell moment perquè cada front-end ho anunciï a la
// seva manera (nil = sense avís).
func (c *Client) ChatWithToolsFO(ctx context.Context, prim Target, fb *Target, msgs []Message, temp float64, maxTokens int, specs []ToolSpec, notify func(model string)) (answer string, tools []ToolCall, usedFallback bool, failure error) {
	if format := answerFormat(msgs); format != JSONDefault {
		defer func() { answer = format.finish(answer, tools, failure) }()
	}
	content, calls, err := c.ChatWithTools(ctx, prim.BaseURL, prim.APIKey, prim.Model, msgs, temp, maxTokens, specs)
	if err == nil || fb == nil || !fallbackHelps(err, prim, *fb) {
		return content, calls, false, err
	}
	content2, calls2, err2 := c.ChatWithTools(ctx, fb.BaseURL, fb.APIKey, fb.Model, msgs, temp, maxTokens, specs)
	if err2 != nil {
		return "", nil, false, fmt.Errorf("primari: %v; fallback %s: %w", err, fb.Model, err2)
	}
	if notify != nil {
		notify(fb.Model)
	}
	return content2, calls2, true, nil
}

// ChatStreamWithToolsFO és ChatWithToolsFO amb streaming. Si el primari
// falla a mig stream, els tokens ja emesos no es poden retirar: el fallback
// només s'intenta quan encara no n'ha sortit cap (els errors recuperables
// —429, 5xx, xarxa— arriben quasi sempre abans del cos), o quan el context
// porta WithStreamRestart i el caller sap retirar el que ha ensenyat.
func (c *Client) ChatStreamWithToolsFO(ctx context.Context, prim Target, fb *Target, msgs []Message, temp float64, maxTokens int, specs []ToolSpec, onToken, onReason func(string), notify func(model string)) (answer string, tools []ToolCall, usedFallback bool, failure error) {
	if format := answerFormat(msgs); format != JSONDefault {
		// Still read the stream for cancellation, heartbeats, retries and
		// usage. Emit one complete document, never a partial JSON fence.
		send := onToken
		onToken = nil
		defer func() {
			answer = format.finish(answer, tools, failure)
			if send != nil && answer != "" && failure == nil {
				send(answer)
			}
		}()
	}
	emitted := false
	wrap := func(t string) {
		emitted = true
		if onToken != nil {
			onToken(t)
		}
	}
	restart := streamRestartFrom(ctx)
	if restart != nil {
		// Un intent refet ja ha retirat el seu text: no compta com a emès.
		ctx = WithStreamRestart(ctx, func() { emitted = false; restart() })
	}
	content, calls, err := c.ChatStreamWithTools(ctx, prim.BaseURL, prim.APIKey, prim.Model, msgs, temp, maxTokens, specs, wrap, onReason)
	if err == nil || fb == nil || !fallbackHelps(err, prim, *fb) {
		return content, calls, false, err
	}
	if emitted {
		// Amb WithStreamRestart el text ja ensenyat es pot retirar.
		if restart == nil {
			return content, calls, false, err
		}
		restart()
	}
	content2, calls2, err2 := c.ChatStreamWithTools(ctx, fb.BaseURL, fb.APIKey, fb.Model, msgs, temp, maxTokens, specs, onToken, onReason)
	if err2 != nil {
		return "", nil, false, fmt.Errorf("primari: %v; fallback %s: %w", err, fb.Model, err2)
	}
	if notify != nil {
		notify(fb.Model)
	}
	return content2, calls2, true, nil
}

// ChatFO és el mateix per a crides sense eines.
func (c *Client) ChatFO(ctx context.Context, prim Target, fb *Target, msgs []Message, temp float64, maxTokens int, notify func(model string)) (answer string, usedFallback bool, failure error) {
	if format := answerFormat(msgs); format != JSONDefault {
		defer func() { answer = format.finish(answer, nil, failure) }()
	}
	out, err := c.Chat(ctx, prim.BaseURL, prim.APIKey, prim.Model, msgs, temp, maxTokens)
	if err == nil || fb == nil || !fallbackHelps(err, prim, *fb) {
		return out, false, err
	}
	out2, err2 := c.Chat(ctx, fb.BaseURL, fb.APIKey, fb.Model, msgs, temp, maxTokens)
	if err2 != nil {
		return "", false, fmt.Errorf("primari: %v; fallback %s: %w", err, fb.Model, err2)
	}
	if notify != nil {
		notify(fb.Model)
	}
	return out2, true, nil
}
