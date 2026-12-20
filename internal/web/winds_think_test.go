package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWindThinkIsPerTurn(t *testing.T) {
	s := remindTestServer(t)
	old := windLoopStream
	t.Cleanup(func() { waitBackground(); windLoopStream = old })
	var seen []string
	windLoopStream = func(_ *Server, _ context.Context, _ string, _ func(string, string), routed ...*routedRole) (exploracio, error) {
		level := ""
		if len(routed) > 0 && routed[0] != nil {
			level = routed[0].role.Think
		}
		seen = append(seen, level)
		return exploracio{text: "D'acord"}, nil
	}
	for _, level := range []string{"invalid", "high", "default"} {
		w := httptest.NewRecorder()
		s.handleWindChatStream(w, httptest.NewRequest("POST", "/api/winds/chat/stream?think="+level,
			strings.NewReader(`{"wind":"xaloc","message":"Explica com funciona un rellotge"}`)))
		if (level == "invalid" && w.Code != 400) || (level != "invalid" && w.Code != 200) {
			t.Fatalf("%s: %d %s", level, w.Code, w.Body.String())
		}
	}
	if len(seen) != 2 || seen[0] != "high" || seen[1] == "high" {
		t.Fatalf("unexpected levels %v", seen)
	}
}
