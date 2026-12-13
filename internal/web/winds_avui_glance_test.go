package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"testing"
	"time"

	"gregal/internal/companion"
)

func avuiSettingsPost(t *testing.T, s *Server, body string) avuiSettings {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handleWindsAvuiSettings(rec, httptest.NewRequest(http.MethodPost, "/api/winds/avui/settings", strings.NewReader(body)))
	if rec.Code != 200 {
		t.Fatalf("settings %s: %d %s", body, rec.Code, rec.Body.String())
	}
	var st avuiSettings
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

type glanceOut struct {
	Weather *struct {
		Place     string   `json:"place"`
		NowC      float64  `json:"now_c"`
		MinC      float64  `json:"min_c"`
		MaxC      float64  `json:"max_c"`
		RainMM    float64  `json:"rain_mm"`
		RainHours []string `json:"rain_hours"`
		Code      int      `json:"code"`
		Sunrise   string   `json:"sunrise"`
		Sunset    string   `json:"sunset"`
	} `json:"weather"`
	Events []struct {
		Start    string `json:"start"`
		End      string `json:"end"`
		Title    string `json:"title"`
		Calendar string `json:"calendar"`
	} `json:"events"`
	Follows []struct {
		ID      string `json:"id"`
		Kind    string `json:"kind"`
		Name    string `json:"name"`
		Wind    string `json:"wind"`
		Title   string `json:"title"`
		When    string `json:"when"`
		Detail  string `json:"detail"`
		URL     string `json:"url"`
		Updated int64  `json:"updated"`
	} `json:"follows"`
}

func TestAvuiFollowsArePerAccountAndAWindCanAddOne(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	hub := testHubWithUsers(t, "anna", "bert")
	anna := hub.SessionFor(&User{Name: "anna"}, "s1")
	bert := hub.SessionFor(&User{Name: "bert"}, "s1")

	show := func(st avuiSettings) string { return fmt.Sprintf("%s %v", st.Place, st.Follows) }
	if got := show(avuiSettingsPost(t, anna, `{"place":"Girona","follow":{"kind":"team","name":"Barça"}}`)); got != "Girona [{barca team Barça }]" {
		t.Fatalf("anna: %s", got)
	}
	if got := show(avuiSettingsPost(t, anna, `{"follow":{"kind":"concerts","name":"Rosalía"}}`)); got != "Girona [{barca team Barça } {rosalia other Rosalía }]" {
		t.Fatalf("an unknown kind is other, and the place stays: %s", got)
	}
	if got := show(bert.avuiSettings()); got != " []" {
		t.Fatalf("bert must not see anna's place or follows: %s", got)
	}
	avuiSettingsPost(t, bert, `{"follow":{"kind":"team","name":"Girona FC"}}`)
	if got := show(avuiSettingsPost(t, anna, `{"unfollow":"barca"}`)); got != "Girona [{rosalia other Rosalía }]" {
		t.Fatalf("unfollow: %s", got)
	}
	if got := show(bert.avuiSettings()); got != " [{girona-fc team Girona FC }]" {
		t.Fatalf("anna's unfollow must not touch bert: %s", got)
	}

	// «Segueix el Barça» al xat: el vent ho fa amb l'eina routine.
	w, err := anna.winds.Save(companion.Wind{Name: "Garbí", Color: "#29ADFF", Role: "esports"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := anna.routineTool(routineArgs{Wind: w.ID, Action: "follow", Name: "Barça", Kind: "team"}, time.Now())
	if err != nil || !strings.Contains(out, "Barça") {
		t.Fatalf("follow from chat: %v %s", err, out)
	}
	if got := show(anna.avuiSettings()); got != "Girona [{rosalia other Rosalía } {barca team Barça "+w.ID+"}]" {
		t.Fatalf("the wind that follows it keeps it fresh: %s", got)
	}
	if _, err := anna.routineTool(routineArgs{Wind: w.ID, Action: "unfollow", Name: "Barça"}, time.Now()); err != nil || len(anna.avuiSettings().Follows) != 1 {
		t.Fatalf("unfollow from chat: %v %+v", err, anna.avuiSettings().Follows)
	}
}

func TestAvuiLocalFollows(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	hub := testHubWithUsers(t, "anna", "bert")
	s := hub.SessionFor(&User{Name: "anna"}, "s1")
	add := func(kind, label string) avuiSettings {
		return avuiSettingsPost(t, s, fmt.Sprintf(`{"follow":{"kind":%q,"name":%q}}`, kind, label+" · Girona"))
	}
	add("local_news", "Notícies locals")
	add("local_news", "Notícies locals")
	st := add("local_events", "Activitats")
	if len(st.Follows) != 2 || st.Follows[0].Kind != "local_news" || st.Follows[1].Kind != "local_events" {
		t.Fatal(st.Follows)
	}
	now := time.Now().Truncate(time.Second)
	n := followNews{Title: "Exemple", URL: "https://example.org/agenda"}
	for _, tc := range []struct {
		kind  string
		hours int
		good  bool
	}{
		{"local_news", -72, true}, {"local_news", -73, false}, {"local_news", 1, false},
		{"local_events", 1, true}, {"local_events", -1, false}, {"local_events", 361, false},
	} {
		n.When = now.Add(time.Duration(tc.hours) * time.Hour).Format(time.RFC3339)
		if freshLocalFollow(tc.kind, n, now) != tc.good {
			t.Errorf("%+v", tc)
		}
	}
	if err := s.saveFollowNews(st.Follows[1].ID, n); err != nil {
		t.Fatal(err)
	}
	if got := s.glanceFollows(st)[1]; !got.None || got.Title != "" {
		t.Fatal(got)
	}
	n.When = now.Format(time.RFC3339)
	for _, bad := range []string{"", "https://", "javascript:x", "https://fake@example.org"} {
		n.URL = bad
		if freshLocalFollow("local_news", n, now) {
			t.Error(bad)
		}
	}
}
