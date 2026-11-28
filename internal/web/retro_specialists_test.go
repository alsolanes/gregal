package web

import (
	"reflect"
	"testing"
)

func TestRetroRespondersForMentionsAllAndAuto(t *testing.T) {
	c := &retroChannel{Lang: "ca", Agents: retroWithSpecialists([]retroAgent{
		{ID: "coordinator", Name: "Coordinator"}, {ID: "researcher", Name: "Researcher"},
	}, "ca")}
	all := []string{"coordinator", "researcher", "design", "qa", "product", "code", "security"}
	cases := map[string]struct {
		ids  []string
		auto bool
	}{
		"a nivell estètic estaria bé alguna millora visual?": {all, true},
		"@seguretat mira-ho tu":                              {[]string{"security"}, false},
		"@disseny i @codi, què en penseu?":                   {[]string{"design", "code"}, false},
		"@tots què en penseu?":                               {all, false},
	}
	for text, want := range cases {
		ids, auto := retroRespondersFor(text, c)
		if !reflect.DeepEqual(ids, want.ids) || auto != want.auto {
			t.Errorf("%q: got %v auto=%v, want %v auto=%v", text, ids, auto, want.ids, want.auto)
		}
	}
	if h := retroTopicHints("a nivell estètic estaria bé alguna millora visual?", c); !reflect.DeepEqual(h, []string{"design"}) {
		t.Errorf("design hint expected, got %v", h)
	}
}
