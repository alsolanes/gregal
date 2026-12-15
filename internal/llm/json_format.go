package llm

import (
	"bytes"
	"encoding/json"
	"strings"
)

// JSONFormat is local response presentation metadata. It never requests a
// provider-specific JSON mode, which can break native tool calls.
type JSONFormat uint8

const (
	JSONDefault JSONFormat = iota
	JSONPlain
	JSONCompact
)

func answerFormat(h []Message) JSONFormat {
	if len(h) == 0 {
		return JSONDefault
	}
	return h[len(h)-1].JSONFormat
}

// Only unwrap a single, complete JSON document. Never guess at a damaged
// response or discard a warning. Compact preserves number lexemes, key order,
// escaped strings and duplicate keys exactly as received.
func (f JSONFormat) finish(text string, calls []ToolCall, err error) string {
	if err != nil || len(calls) != 0 || f == JSONDefault {
		return text
	}
	doc := strings.TrimSpace(text)
	const fence = "\x60\x60\x60"
	if strings.HasPrefix(doc, fence) && strings.HasSuffix(doc, fence) {
		first, body, ok := strings.Cut(doc, "\n")
		if !ok {
			return text
		}
		if tag := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(first, fence))); tag != "" && tag != "json" {
			return text
		}
		doc = strings.TrimSpace(strings.TrimSuffix(body, fence))
	}
	if f == JSONCompact {
		var out bytes.Buffer
		if json.Compact(&out, []byte(doc)) == nil {
			return out.String()
		}
	} else if json.Valid([]byte(doc)) {
		return doc
	}
	return text
}
