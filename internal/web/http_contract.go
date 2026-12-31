package web

import (
	"regexp"
	"strings"
)

// Only the user's own task and the authorized, named project brief can
// select this reminder. Never promote arbitrary tool results to the goal.
var jsonDocument = regexp.MustCompile(`(?i)\bjson\b`)
var httpReceiver = regexp.MustCompile(`(?i)\b(?:(?:post|put|patch)\s+/|endpoints?\b|http handlers?\b|request bod(?:y|ies)\b|cos de la petici[oó]|cuerpo de la petici[oó]n)`)
var jsonSequence = regexp.MustCompile(`(?i)\b(?:ndjson|jsonl|json[- ]?lines|json-seq|stream(?:ing)?|esdeveniments en temps real|event-stream)\b`)

func jsonHandlerRequest(task string) bool {
	request, _, _ := strings.Cut(task, "\n\n[")
	return jsonDocument.MatchString(request) && httpReceiver.MatchString(request) && !jsonSequence.MatchString(request)
}

const jsonContract = `[HTTP request handling. Follow the existing API contract for methods, status codes and fields. Validate the entire input before changing shared state. For a single JSON document reject trailing non-whitespace including another value. Streaming decoders often accept valid prefixes: in Go use json.Unmarshal on a bounded body or require io.EOF after decoding on the same decoder. Preserve intentional streams, body limits and concurrency guarantees. Check error paths as well as success.]`
