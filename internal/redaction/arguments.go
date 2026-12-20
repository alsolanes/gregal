package redaction

import (
	"encoding/json"
	"gregal/internal/config"
	"strings"
)

// ForConfig includes local keys that don't follow a recognizable format.
func ForConfig(cfg *config.Config) *Redactor {
	return NewRedactor(RedactOptions{Secrets: SecretsFromConfig(cfg)})
}

func (r *Redactor) ContainsCredential(raw string) bool {
	s := r.Redact(raw)
	return strings.Contains(s, Redacted) || strings.Contains(s, "[REDACTED PRIVATE KEY]")
}

var normalizeCredentialKey = strings.NewReplacer("-", "", "_", "", " ", "")

// SafeArguments rejects credentials in nested fields, even if the key
// or value used JSON escapes. Limit depth before formatting the action.
func (r *Redactor) SafeArguments(raw string) bool {
	if len(raw) > 32<<10 || !json.Valid([]byte(raw)) {
		return false
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return false
	}
	return readObject(dec, 0, r)
}

// ValidObject applies the same unambiguous JSON contract to ordinary
// tool calls, without inspecting the contents for disclosure.
func ValidObject(raw string) bool {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	t, err := dec.Token()
	return err == nil && t == json.Delim('{') && readObject(dec, 0, nil) && strings.TrimSpace(raw[dec.InputOffset():]) == ""
}

func readObject(dec *json.Decoder, depth int, r *Redactor) bool {
	if depth > 64 || (r != nil && depth > 32) {
		return false
	}
	seen := map[string]bool{}
	for dec.More() {
		tok, err := dec.Token()
		key, ok := tok.(string)
		if err != nil || !ok {
			return false
		}
		folded := strings.ToLower(key)
		if seen[folded] {
			return false
		}
		seen[folded] = true
		if r != nil {
			switch normalizeCredentialKey.Replace(folded) {
			case "password", "passwd", "token", "refreshtoken", "accesstoken", "apikey", "privatekey", "clientsecret", "secret", "authorization", "cookie", "setcookie":
				return false
			}
			if r.ContainsCredential(key) {
				return false
			}
		}
		if !readValue(dec, depth+1, r) {
			return false
		}
	}
	end, err := dec.Token()
	return err == nil && end == json.Delim('}')
}

func readValue(dec *json.Decoder, depth int, r *Redactor) bool {
	if depth > 64 || (r != nil && depth > 32) {
		return false
	}
	t, err := dec.Token()
	if err != nil {
		return false
	}
	switch t := t.(type) {
	case json.Delim:
		if t == '{' {
			return readObject(dec, depth, r)
		}
		if t != '[' {
			return false
		}
		for dec.More() {
			if !readValue(dec, depth+1, r) {
				return false
			}
		}
		end, err := dec.Token()
		return err == nil && end == json.Delim(']')
	case string:
		return r == nil || !r.ContainsCredential(t)
	}
	return true
}
