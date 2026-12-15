package llm

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ToolCheck deliberately carries no prompt, generated text, tool arguments,
// addresses or response headers. A failure is an observation about this
// particular test, not a permanent capability override.
type ToolCheck struct {
	Model     string `json:"model"`
	Tool      bool   `json:"tool"`
	Followup  bool   `json:"followup"`
	Recovered bool   `json:"recovered,omitempty"`
	Requests  int    `json:"requests"`
	ElapsedMS int64  `json:"elapsed_ms"`
	Problem   string `json:"problem,omitempty"`
	HTTP      int    `json:"http,omitempty"`
}

// CheckToolCycle is called after validating a private, keyless /v1 catalogue.
// Keep it separate from chat: no fallback, metering, trace, model preferences,
// session, repository tools or implicit retries. Only the synthetic result
// below can ever be returned to the model.
func CheckToolCycle(ctx context.Context, client *http.Client, base, model string) (out ToolCheck) {
	started := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	defer func() {
		out.ElapsedMS = time.Since(started).Milliseconds()
		if ctx.Err() != nil {
			out.Problem = "timeout"
		}
	}()
	out.Model = model
	const name = "gregal_probe"
	specs := []ToolSpec{{
		Name: name, Description: "Returns a short code for the supplied integer.",
		Parameters: map[string]any{
			"type": "object", "properties": map[string]any{"value": map[string]string{"type": "integer"}},
			"required": []string{"value"}, "additionalProperties": false,
		},
	}}
	payload := chatRequest{Model: model, Temperature: 0.1, MaxTokens: 384, Tools: toolsWire(specs),
		Messages: []Message{{Role: "user", Content: "Call gregal_probe exactly once with the integer 37 as value. Once the tool returns a code, reply only with that code."}},
	}
	send := func() (chatResponse, bool) {
		var reply chatResponse
		raw, err := encodeChatRequest(payload, false)
		if err != nil {
			out.Problem = "invalid"
			return reply, false
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/chat/completions", bytes.NewReader(raw))
		if err != nil {
			out.Problem = "invalid"
			return reply, false
		}
		req.Header.Set("Content-Type", "application/json")
		out.Requests++
		res, err := client.Do(req)
		if err != nil {
			out.Problem = "network"
			return reply, false
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			out.HTTP = res.StatusCode
			out.Problem = "http"
			return reply, false
		}
		raw, err = io.ReadAll(io.LimitReader(res.Body, (1<<20)+1))
		if err != nil || len(raw) > 1<<20 || json.Unmarshal(raw, &reply) != nil || reply.Error != nil || len(reply.Choices) != 1 || reply.Choices[0].FinishReason == "length" {
			out.Problem = "invalid"
			return reply, false
		}
		return reply, true
	}
	first, ok := send()
	if !ok {
		return out
	}
	message := first.Choices[0].Message
	text, calls := senseThink(message.Content), message.ToolCalls
	if len(calls) == 0 {
		text, calls = RecoverCalls(text, nil, specs)
		out.Recovered = len(calls) > 0
	}
	if len(calls) != 1 || calls[0].Type != "function" || calls[0].Function.Name != name || strings.TrimSpace(calls[0].ID) == "" || len(calls[0].ID) > 256 {
		out.Problem = "tools"
		return out
	}
	// A compact, exact comparison also rejects duplicate or additional keys.
	var args bytes.Buffer
	if json.Compact(&args, []byte(calls[0].Function.Arguments)) != nil || args.String() != `{"value":37}` {
		out.Problem = "arguments"
		return out
	}
	out.Tool = true
	var challenge [3]byte
	rand.Read(challenge[:])
	code := fmt.Sprintf("MAR-%X", challenge[:])
	noteReasoning(context.Background(), base, "", model, calls, message.ReasoningContent)
	payload.Messages = append(payload.Messages, Message{Role: "assistant", Content: text, ToolCalls: calls},
		Message{Role: "tool", ToolCallID: calls[0].ID, Content: `{"code":"` + code + `"}`})
	payload.Messages = reasoningFor(payload.Messages, base, "", model)
	second, ok := send()
	if !ok {
		return out
	}
	result := second.Choices[0].Message
	if len(result.ToolCalls) != 0 || strings.TrimSpace(senseThink(result.Content)) != code {
		out.Problem = "followup"
		return out
	}
	out.Followup = true
	return out
}
