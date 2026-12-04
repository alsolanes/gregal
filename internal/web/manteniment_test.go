package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func signGH(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func ghPost(s *Server, event, body, sig string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", githubWebhookPath, strings.NewReader(body))
	req.Header.Set("X-GitHub-Event", event)
	if sig != "" {
		req.Header.Set("X-Hub-Signature-256", sig)
	}
	s.handleGitHubWebhook(rec, req)
	return rec
}

func TestGitHubWebhook(t *testing.T) {
	s := cridesServer(t)
	t.Cleanup(waitBackground)
	body := `{"action":"created","comment":{"id":5,"body":"@asolanes mira això","html_url":"https://github.com/o/r/issues/1#c5"},"sender":{"login":"x"}}`
	if rec := ghPost(s, "issue_comment", body, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("without a secret the webhook must be closed: %d", rec.Code)
	}
	s.cfg.Team.Maintenance.WebhookSecret = "s3cret"
	if rec := ghPost(s, "issue_comment", body, signGH("altre", body)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature: %d", rec.Code)
	}
	if rec := ghPost(s, "issue_comment", body, signGH("s3cret", body)); rec.Code != 200 {
		t.Fatalf("good signature: %d %s", rec.Code, rec.Body)
	}
	open, _ := cridaStore().List("open", "aleix")
	if len(open) != 1 || open[0].Link != "https://github.com/o/r/issues/1#c5" {
		t.Fatalf("mention call = %+v", open)
	}
	lab := `{"action":"labeled","label":{"name":"gregal"},"issue":{"number":3}}`
	rec := ghPost(s, "issues", lab, signGH("s3cret", lab))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"maintenance"`) {
		t.Fatalf("labelled issue must start a maintenance pass: %d %s", rec.Code, rec.Body)
	}
}

func TestGitHubWebhookSkipsGregalToken(t *testing.T) {
	s := cridesServer(t)
	s.Token = "tok"
	s.cfg.Team.Maintenance.WebhookSecret = "s3cret"
	body := `{"zen":"hi"}`
	req := httptest.NewRequest("POST", githubWebhookPath, strings.NewReader(body))
	req.Header.Set("X-GitHub-Event", "ping")
	req.Header.Set("X-Hub-Signature-256", signGH("s3cret", body))
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("GitHub cannot send Gregal's token; HMAC guards the route: %d %s", rec.Code, rec.Body)
	}
	req = httptest.NewRequest("GET", "/api/v2/equip/status", nil)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("the rest of the team API still needs the token: %d", rec.Code)
	}
}
