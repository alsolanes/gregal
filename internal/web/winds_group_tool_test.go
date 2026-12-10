package web

import (
	"context"
	"strings"
	"testing"
	"time"
)

// «Fes un xat amb en Xaloc i en Llevant i parlem de la Champions»: Gregal obre
// la rotllana i l'app hi porta la persona amb el seu missatge.
func TestWindToolGroupObreUnXatDeGrup(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.cwd = t.TempDir()
	trio := makeRotllanaTrio(t, s)
	t0 := time.Now()

	out, err := s.runWindTool(context.Background(), `{"action":"group","winds":["Xaloc","llevant"],"name":"Champions","message":"Parlem de la Champions"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "«Champions» created") || !strings.Contains(out, "Xaloc") || !strings.Contains(out, "Llevant") {
		t.Fatalf("resposta per al model: %s", out)
	}
	acts := s.turnActionsSince(gregalWindID, t0)
	if len(acts) != 1 || acts[0]["kind"] != "chat" || !strings.HasPrefix(acts[0]["link"], "rot:champions-") ||
		acts[0]["name"] != "Champions" || acts[0]["message"] != "Parlem de la Champions" {
		t.Fatalf("acció per a l'app: %+v", acts)
	}
	rot, ok := s.rotllanaByID(acts[0]["id"])
	if !ok || !sameMembers(rot.Members, []string{"xaloc", "llevant"}) {
		t.Fatalf("rotllana desada: %+v", rot)
	}

	// Demanar-ho un altre cop amb el mateix nom i els mateixos vents no en fa una altra.
	if out, err = s.runWindTool(context.Background(), `{"action":"group","winds":"Llevant i Xaloc","name":"champions"}`); err != nil {
		t.Fatal(err)
	}
	list, _ := s.listRotllanes()
	if len(list) != 2 || !strings.Contains(out, "already existed") {
		t.Fatalf("no s'ha de duplicar: %d rotllanes, %s", len(list), out)
	}

	// Sense nom, es reaprofita la que ja té exactament aquests vents.
	if out, err = s.runWindTool(context.Background(), `{"action":"group","winds":["tramuntana","xaloc","llevant"]}`); err != nil {
		t.Fatal(err)
	}
	acts = s.turnActionsSince(gregalWindID, t0)
	if got := acts[len(acts)-1]["link"]; got != "rot:"+trio || !strings.Contains(out, "already existed") {
		t.Fatalf("havia de tornar a la rotllana del trio: %s · %s", got, out)
	}

	// Un vent que no existeix: el model ho ha de saber, no s'obre res a mitges.
	if _, err = s.runWindTool(context.Background(), `{"action":"group","winds":["Xaloc","Ponent"]}`); err == nil || !strings.Contains(err.Error(), "Ponent") {
		t.Fatalf("un vent desconegut ha de ser un error que el nomeni: %v", err)
	}
}

// «Fes un xat amb un grup de vents»: sense noms, tria els que hi tenen més a dir.
func TestWindToolGroupTriaElsVentsPelTema(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.cwd = t.TempDir()
	makeRotllanaTrio(t, s)
	postJSON(t, s.handleWinds, `{"name":"Garbí","color":"#AA3377","role":"futbol i esports"}`)
	postJSON(t, s.handleWinds, `{"name":"Mestral","color":"#3377AA","role":"viatges"}`)
	t0 := time.Now()

	out, err := s.runWindTool(context.Background(), `{"action":"group","message":"parlem de futbol i de la Champions"}`)
	if err != nil {
		t.Fatal(err)
	}
	acts := s.turnActionsSince(gregalWindID, t0)
	if len(acts) != 1 {
		t.Fatalf("accions: %+v", acts)
	}
	rot, ok := s.rotllanaByID(acts[0]["id"])
	if !ok || len(rot.Members) < 2 || len(rot.Members) > groupMaxAuto {
		t.Fatalf("un grup de 2 a %d vents: %+v", groupMaxAuto, rot)
	}
	if rot.Members[0] != windIDByName(t, s, "Garbí") || !strings.Contains(out, "picked for the topic") {
		t.Fatalf("el del futbol primer, i el model ha de saber que s'han triat sols: %+v · %s", rot.Members, out)
	}
	for _, m := range rot.Members {
		if m == gregalWindID {
			t.Fatal("Gregal obre el grup, no hi entra")
		}
	}
}

// «Afegeix en Garbí al xat de la Tria».
func TestWindToolInviteAfegeixVents(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	s.cwd = t.TempDir()
	trio := makeRotllanaTrio(t, s)
	postJSON(t, s.handleWinds, `{"name":"Garbí","color":"#AA3377","role":"futbol"}`)
	t0 := time.Now()

	out, err := s.runWindTool(context.Background(), `{"action":"invite","group":"tria","winds":["Garbí","Xaloc"]}`)
	if err != nil {
		t.Fatal(err)
	}
	rot, _ := s.rotllanaByID(trio)
	if len(rot.Members) != 4 || rot.Members[3] != windIDByName(t, s, "Garbí") {
		t.Fatalf("membres: %+v", rot.Members)
	}
	if !strings.Contains(out, "Garbí joined") || strings.Contains(out, "Xaloc") {
		t.Fatalf("només diu qui ha entrat de nou: %s", out)
	}
	if acts := s.turnActionsSince(gregalWindID, t0); len(acts) != 1 || acts[0]["link"] != "rot:"+trio {
		t.Fatalf("l'app ha d'obrir el grup: %+v", acts)
	}

	// Mentre el grup treballa no se'n toquen els membres.
	_, release := s.beginWindTurn("rotllana", trio, context.Background())
	postJSON(t, s.handleWinds, `{"name":"Mestral","color":"#3377AA","role":"viatges"}`)
	if _, err = s.runWindTool(context.Background(), `{"action":"invite","group":"Tria","winds":["Mestral"]}`); err == nil || !strings.Contains(err.Error(), "working right now") {
		t.Fatalf("amb el grup ocupat ha de dir que s'esperi: %v", err)
	}
	release()

	if _, err = s.runWindTool(context.Background(), `{"action":"invite","group":"no existeix","winds":["Mestral"]}`); err == nil || !strings.Contains(err.Error(), "«Tria»") {
		t.Fatalf("un grup desconegut ha de dir quins hi ha: %v", err)
	}
}

// «Feu…» dit a un grup, amb alguna cosa per lliurar, és feina de colla
// encara que no sigui codi; una conversa o una pregunta no ho és.
func TestCrewGroupWorkOrdresAlGrup(t *testing.T) {
	s := rutinaTestServer(t)
	for _, msg := range []string{
		"Feu un informe comparant els tres mòbils i digueu-me quin compro",
		"Prepareu-me un pla de viatge de cinc dies a Lisboa",
		"Entre tots, escriu una proposta per al client nou",
		"Work together and write a report on our competitors",
		"Split the work and put together a slides deck for Monday",
		"Feu una web per al restaurant", // ja ho era: codi
	} {
		if !s.crewGroupWork(msg) {
			t.Errorf("%q no engega la colla", msg)
		}
	}
	for _, msg := range []string{
		"Parlem de la Champions",
		"Què en penseu, del pla de viatge?",
		"Feu-me cinc cèntims de com ha anat el partit",
		"No feu cap informe encara",
		"Qui guanyarà la lliga?",
		"Could you write a report together?",
		"Explica'm com es fa un pressupost",
		"Revisa l'informe d'ahir",
	} {
		if s.crewGroupWork(msg) {
			t.Errorf("%q engega la colla i és conversa", msg)
		}
	}
}
