package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"gregal/internal/llm"
)

// El flux passa els trossos del reply i acaba amb el mateix done que el POST.
func TestCapStreamEmetTokensIDone(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := goalTestServer(t)
	old := capDeciderActual()
	t.Cleanup(func() { setCapDecider(old) })
	setCapDecider(func(_ *Server, ctx context.Context, _ []llm.Message) (string, error) {
		raw := `{"action":"self","reply":"Un motor gira perquè els imants s'empenyen."}`
		if tok := capTokenOf(ctx); tok != nil {
			for i := 0; i < len(raw); i += 9 {
				end := min(i+9, len(raw))
				tok(raw[i:end])
			}
		}
		return raw, nil
	})
	rec := httptest.NewRecorder()
	s.handleCapStream(rec, httptest.NewRequest("POST", "/api/winds/cap/stream", strings.NewReader(`{"message":"com va un motor?","lang":"ca"}`)))
	body := rec.Body.String()
	if strings.Count(body, "event: token") < 3 || !strings.Contains(body, "event: done") || !strings.Contains(body, `"action":"self"`) {
		t.Fatalf("flux:\n%s", body)
	}
	if strings.Contains(body, `"token":"{`) {
		t.Fatalf("el JSON cru ha sortit al flux:\n%s", body)
	}
}
