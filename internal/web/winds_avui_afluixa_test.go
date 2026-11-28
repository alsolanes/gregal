package web

import (
	"testing"
)

func avuiPost(t *testing.T, s *Server, id, action string) {
	t.Helper()
	if rec := b8Post(t, s.handleWindsAvui, map[string]string{"id": id, "action": action}); rec.Code != 200 {
		t.Fatalf("%s %s: %d %s", action, id, rec.Code, rec.Body)
	}
}
