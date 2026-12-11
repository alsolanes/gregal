package web

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
)

func gabinetPlanJSON(t *testing.T, js string) gabinetPlan {
	t.Helper()
	var p gabinetPlan
	if err := json.Unmarshal([]byte(js), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGabinetRosterPicksRolesKeepsMembersAndLinksDependencies(t *testing.T) {
	s := gabinetTestServer(t)
	st := &gabinetState{Lang: "ca"}
	plan := gabinetPlanJSON(t, `{"mode":"team","workers":[
		{"role":"Recerca","task":"Busca tres opcions"},
		{"role":"Redacció","task":"Escriu el resum","after":["recerca","ningú"]},
		{"role":"recerca","task":"Una segona cerca"},
		{"role":"Cuina","task":"Proposa el menú","wind":"llevantada"},
		{"role":"","task":"sense ofici"}]}`)
	ids := s.gabinetRoster(mustWinds(s), st, plan, "encàrrec")
	// L'ofici repetit és una segona persona, no una part que es perd.
	if len(ids) != 4 || len(st.Workers) != 4 {
		t.Fatalf("ids=%v workers=%+v", ids, st.Workers)
	}
	research, writer, research2, cook := st.Workers[0], st.Workers[1], st.Workers[2], st.Workers[3]
	if research2.Task != "Una segona cerca" || research2.Name == research.Name {
		t.Errorf("la segona part de recerca ha de ser d'una altra persona: %+v", research2)
	}
	if research.Name == "" || research.Color == "" || research.Style == "" || research.State != "waiting" {
		t.Errorf("treballador nou sense cara o estat: %+v", research)
	}
	if research.Name == writer.Name || research.Color == writer.Color {
		t.Errorf("dos treballadors amb el mateix nom o color: %+v %+v", research, writer)
	}
	if len(writer.After) != 2 || writer.After[0] != research.ID || writer.After[1] != research2.ID {
		t.Errorf("la redacció ha d'esperar les dues parts de recerca: %v", writer.After)
	}
	if cook.Wind != "llevantada" || cook.Name != "Llevantada" || cook.Color != "#F6C7A1" {
		t.Errorf("el vent que ja en sap hauria de fer la seva part: %+v", cook)
	}
}

func TestGabinetRosterKeepsTheSameWorkerNextRound(t *testing.T) {
	s := gabinetTestServer(t)
	st := &gabinetState{Lang: "ca"}
	s.gabinetRoster(mustWinds(s), st, gabinetPlanJSON(t, `{"workers":[{"role":"Recerca","task":"Busca"},{"role":"Redacció","task":"Escriu"}]}`), "encàrrec")
	research := st.Workers[0]
	// Segona volta: la recerca torna amb el mateix nom; qui no hi és queda en repòs.
	ids := s.gabinetRoster(mustWinds(s), st, gabinetPlanJSON(t, `{"workers":[{"role":"RECERCA","task":"Una altra cerca"}]}`), "més")
	if len(ids) != 1 || ids[0] != research.ID || st.Workers[0].Name != research.Name || st.Workers[0].Task != "Una altra cerca" {
		t.Errorf("hauria de reaprofitar la recerca: ids=%v %+v", ids, st.Workers[0])
	}
	if st.Workers[1].State != "idle" || st.Workers[1].Task != "" {
		t.Errorf("qui no treballa aquesta volta queda en repòs: %+v", st.Workers[1])
	}
}

func TestGabinetRosterFallsBackToOneHelper(t *testing.T) {
	s := gabinetTestServer(t)
	st := &gabinetState{Lang: "en"}
	ids := s.gabinetRoster(mustWinds(s), st, gabinetPlan{}, "write a poem")
	if len(ids) != 1 || st.Workers[0].Role != "Assistant" || st.Workers[0].Task != "write a poem" {
		t.Fatalf("fallback: %v %+v", ids, st.Workers)
	}
}

func TestGabinetPlanReadsModelJSON(t *testing.T) {
	s := gabinetTestServer(t)
	saved := petChatter
	t.Cleanup(func() { petChatter = saved })
	var system string
	petChatter = func(_ context.Context, _ *llm.Client, _ *config.Config, _ config.Provider, _ config.Role, msgs []llm.Message) (string, error) {
		system = msgs[0].Content + msgs[1].Content
		return "Aquí va:\n```json\n{\"mode\":\"team\",\"say\":\"Ho reparteixo.\",\"workers\":[{\"role\":\"Anàlisi\",\"task\":\"Mira les xifres\"}]}\n```", nil
	}
	plan := s.gabinetPlanFor(context.Background(), s.gabinetOn(Rotllana{}), gabinetState{}, nil, "analitza les vendes")
	if plan.Mode != "team" || len(plan.Workers) != 1 || plan.Say != "Ho reparteixo." {
		t.Fatalf("pla: %+v", plan)
	}
	for _, want := range []string{"chief of staff", "llevantada: cuina", "analitza les vendes"} {
		if !strings.Contains(system, want) {
			t.Errorf("la consigna no porta %q", want)
		}
	}
}

func TestGabinetKit(t *testing.T) {
	for role, want := range map[string]string{"Revisor": "review", "Developer": "backend", "Analista de dades": "regression", "Redacció": "books", "Poeta": ""} {
		if got := gabinetKit(role); got != want {
			t.Errorf("%s → %q, want %q", role, got, want)
		}
	}
}

// Qui ha d'executar els tests els pot executar, encara que el cap no li hagi
// posat acts: abans «revisava a mà» uns tests que ningú no havia passat.
func TestGabinetRosterLetsTheTesterRunTheTests(t *testing.T) {
	s := gabinetTestServer(t)
	st := &gabinetState{Lang: "ca"}
	s.gabinetRoster(mustWinds(s), st, gabinetPlanJSON(t, `{"workers":[
		{"role":"Tester","task":"Executa els tests de calc.test.js amb node --test i revisa que passin"},
		{"role":"Revisor","task":"Llegeix el text i digues si és clar"}]}`), "x")
	if !st.Workers[0].Acts || st.Workers[1].Acts {
		t.Fatalf("només qui executa tests actua: %+v", st.Workers)
	}
	for _, task := range []string{"Run the tests and report", "Executa les proves", "Revisa que passin els tests amb pytest"} {
		if !gabinetRunsChecks(task) {
			t.Errorf("%q hauria d'executar comprovacions", task)
		}
	}
	if gabinetRunsChecks("Escriu un resum del test de personalitat") {
		t.Error("un text sobre un test no és executar-ne")
	}
}
