package config

import "testing"

func TestForPutsTheChosenModelInEveryTextRole(t *testing.T) {
	c := &Config{Roles: map[string]Role{
		"code":     {Provider: "cloud", Model: "big", Temperature: 0.4, FallbackProvider: "cloud", FallbackModel: "small"},
		"reviewer": {Provider: "cloud", Model: "judge", MaxTokens: 4096, Think: "no"},
		"vision":   {Provider: "cloud", Model: "eyes"},
		"image":    {Provider: "cloud", Model: "painter"},
	}, Router: RouterCfg{EscalateAfter: 2}}
	if c.For(c.Roles["code"]) != c {
		t.Fatal("sense tria, el config és el mateix")
	}
	r := c.Roles["code"].UseModel("local", "mine")
	if c.FallbackTarget(r) != nil {
		t.Fatal("el model triat no té reserva")
	}
	got := c.For(r)
	for _, name := range []string{"code", "reviewer", "vision"} {
		if x := got.Roles[name]; x.Provider != "local" || x.Model != "mine" || x.FallbackModel != "" || !x.Chosen {
			t.Errorf("%s: %+v", name, x)
		}
	}
	if x := got.Roles["reviewer"]; x.MaxTokens != 4096 || x.Think != "no" {
		t.Errorf("el rol conserva els seus límits: %+v", x)
	}
	if got.Roles["image"].Model != "painter" {
		t.Error("les imatges no són feina d'un model de text")
	}
	if rol, _ := got.Route("què fa això?", true, "code"); rol != "code" {
		t.Errorf("el router ha triat %s", rol)
	}
	if _, ok := got.EscalateTarget(5, false, "chat"); ok {
		t.Error("no s'escala a un altre rol")
	}
	if c.Roles["reviewer"].Model != "judge" || c.Router.EscalateAfter != 2 {
		t.Error("el config original ha canviat")
	}
}
