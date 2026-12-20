package web

import (
	"bytes"
	"encoding/json"
	"strings"

	"gregal/internal/connexions"
	"gregal/internal/redaction"
	"gregal/internal/tools"
)

// An account label can be rebound while a card is on screen. Check the
// identity shown on it against the actual connection used at dispatch.
type windAccountApprovalKey struct{}

func connectorActionTitle(tool string, c connexions.Connexio) string {
	return strings.Join([]string{strings.TrimSpace(tool), c.Provider, c.AccountLabel, c.ID}, " · ")
}

func (s *Server) windConnectorTitle(args string) string {
	var a struct{ Tool, Connection string }
	_ = json.Unmarshal([]byte(args), &a)
	if c, ok := s.findConnexio(a.Connection); ok {
		return connectorActionTitle(a.Tool, c)
	}
	return strings.TrimSpace("connector " + a.Tool + " · " + a.Connection)
}

func windStructuredApproval(name string) bool {
	switch name {
	case "connector", "gh_pr_create", "browser", "app", "tunnel", "screenshot":
		return true
	}
	return tools.EsMCP(name)
}

// Never omit the recipient, body, branch, amount, etc. from a structured
// approval. Keep the original JSON numeric precision and argument order.
// The user should not be asked to approve a truncated or hidden payload.
func (s *Server) externalActionDetail(raw string) (string, bool) {
	if !redaction.ForConfig(s.cfg).SafeArguments(raw) {
		return "", false
	}
	var b bytes.Buffer
	if json.Indent(&b, []byte(raw), "", "  ") != nil || b.Len() > 64<<10 {
		return "", false
	}
	detail := b.String()
	return detail, true
}
