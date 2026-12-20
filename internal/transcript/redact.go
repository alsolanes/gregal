// Package transcript re-exports the shared redactor for document users.
package transcript

import (
	"gregal/internal/config"
	"gregal/internal/redaction"
)

type RedactOptions = redaction.RedactOptions
type Redactor = redaction.Redactor

const Redacted = redaction.Redacted

func NewRedactor(o RedactOptions) *Redactor       { return redaction.NewRedactor(o) }
func Redact(s string, o RedactOptions) string     { return redaction.Redact(s, o) }
func SecretsFromConfig(c *config.Config) []string { return redaction.SecretsFromConfig(c) }
func SecretsFromEnv(env []string) []string        { return redaction.SecretsFromEnv(env) }
func DefaultHomeDirs() []string                   { return redaction.DefaultHomeDirs() }
