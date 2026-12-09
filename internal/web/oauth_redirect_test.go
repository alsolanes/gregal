package web

import (
	"net/http/httptest"
	"testing"

	"gregal/internal/mcp"
)

// Des del mòbil a casa (http://192.168.1.20:8080) Google rebutjaria la
// tornada: amb GREGAL_PUBLIC_URL, va al domini públic del mateix servidor.
func TestOAuthRedirectUsesThePublicURLWhenGoogleWouldRefuseTheHost(t *testing.T) {
	cases := []struct {
		name, url, proto, public, want string
	}{
		{"LAN IP over http, with a public URL", "http://192.168.1.20:8080/api/connexions/connect", "", "https://gregal.example.org/", "https://gregal.example.org"},
		{"LAN IP behind an https proxy", "http://10.0.0.5/api/connexions/connect", "https", "https://gregal.example.org", "https://gregal.example.org"},
		{"plain http to a name", "http://server.lan:8080/api/connexions/connect", "", "https://gregal.example.org", "https://gregal.example.org"},
		{"the public name itself", "http://gregal.example.org/api/connexions/connect", "https", "https://gregal.example.org", "https://gregal.example.org"},
		{"another https name stays", "http://gregal.other.example/api/connexions/connect", "https", "https://gregal.example.org", "https://gregal.other.example"},
		{"loopback stays (desktop app)", "http://127.0.0.1:8097/api/connexions/connect", "", "https://gregal.example.org", "http://127.0.0.1:8097"},
		{"localhost stays", "http://localhost:8097/api/connexions/connect", "", "https://gregal.example.org", "http://localhost:8097"},
		{"no public URL: as before", "http://192.168.1.20:8080/api/connexions/connect", "", "", "http://192.168.1.20:8080"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("GREGAL_PUBLIC_URL", c.public)
			r := httptest.NewRequest("POST", c.url, nil)
			if c.proto != "" {
				r.Header.Set("X-Forwarded-Proto", c.proto)
			}
			if got := oauthRedirect(r); got != c.want+mcp.OAuthCallbackPath {
				t.Fatalf("oauthRedirect = %q, want %q", got, c.want+mcp.OAuthCallbackPath)
			}
		})
	}
}
