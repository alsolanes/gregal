//go:build live

package news

import (
	"net/http"
	"testing"
	"time"
)

// Live tests use a fixed public topic. Never send local documents or profile
// data. A feed can have no matching coverage on a particular day.
func TestRSSLive(t *testing.T) {
	fetch := Source(&http.Client{Timeout: 14 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }})
	for _, edition := range []string{"ca", "en", "local"} {
		term := "Girona"
		if edition == "en" {
			term = "technology"
		}
		if edition == "local" {
			term = "Catalunya"
		}
		now := time.Now()
		got, failed := fetch(t.Context(), Section{Edition: edition, Term: term}, now)
		counts := map[string]int{}
		photos := 0
		for _, a := range got {
			if a.Source == "" || a.URL == "" || a.Published.IsZero() {
				t.Fatal("unattributed article")
			}
			counts[a.Via]++
			if a.Image != "" {
				photos++
			}
		}
		t.Logf("%s counts=%v photos=%d displayed=%d unavailable=%v", edition, counts, photos, len(merge(got, nil, now)), failed)
		if len(failed) == 2 || (edition != "local" && len(got) == 0) {
			t.Error("no live coverage")
		}
	}
}
