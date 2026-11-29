package web

import "testing"

// La targeta «Explorant» ensenya què llegeix: ruta, patró o consulta, curt.
func TestPlanTarget(t *testing.T) {
	cases := []struct{ name, args, want string }{
		{"read", `{"path":"internal/web/plan.go"}`, "internal/web/plan.go"},
		{"grep", `{"pattern":"planCard","path":"internal/web"}`, "planCard · internal/web"},
		{"web_search", `{"query":"  bubble   tea\nviewport "}`, "bubble tea viewport"},
		{"edit", `{"path":"x.go"}`, ""},
		{"read", `no json`, ""},
	}
	for _, c := range cases {
		if got := planTarget(c.name, c.args); got != c.want {
			t.Errorf("planTarget(%s, %s) = %q, vull %q", c.name, c.args, got, c.want)
		}
	}
	p := &planProgress{}
	for i := 0; i < planStepsMax+5; i++ {
		p.add("read", "")
	}
	if n := len(p.snapshot()); n != planStepsMax {
		t.Errorf("%d passos guardats, vull %d", n, planStepsMax)
	}
}
