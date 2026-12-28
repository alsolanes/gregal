package agent

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

func cridaProva(id, name, args string) llm.ToolCall {
	var c llm.ToolCall
	c.ID = id
	c.Function.Name = name
	c.Function.Arguments = args
	return c
}

func tornProva(mode string, maxSteps int) *Torn {
	cfg := &config.Config{Mode: mode, Agent: config.AgentCfg{MaxSteps: maxSteps}}
	return NouTorn(OpcionsTorn{
		Cfg: cfg, Pol: DefaultPolicy(), Mode: mode, MaxSteps: maxSteps,
		Tasca: "fes una cosa",
		Hist:  []llm.Message{{Role: "user", Content: "fes una cosa"}},
		Rol:   func() (string, string) { return "p", "m" },
	})
}

// claus retorna les claus i18n dels events (per comprovar què s'ha dit).
func claus(evs []Event) string {
	var out []string
	for _, e := range evs {
		if e.Clau != "" {
			out = append(out, e.Clau)
		} else if e.Eina != "" {
			out = append(out, string(rune('0'+int(e.Tipus)))+":"+e.Eina)
		} else {
			out = append(out, e.Text)
		}
	}
	return strings.Join(out, "|")
}

func TestMotorCamiNormal(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 10)

	p := tn.Seguent()
	if p.Ordre != OrdrePasModel {
		t.Fatalf("primer ha de demanar un pas: %v", p.Ordre)
	}
	if p.Passos != 1 {
		t.Fatalf("hauria de ser el pas 1: %d", p.Passos)
	}

	// El model demana una lectura: read és allow, va directe a executar.
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "read", `{"path":"x.go"}`)}, nil)
	p = tn.Seguent()
	if p.Ordre != OrdreExecuta || len(p.Calls) != 1 {
		t.Fatalf("hauria d'executar la lectura: %v", p.Ordre)
	}
	tn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "llegit x.go"}})
	if tn.Execucions() != 1 {
		t.Fatalf("una execució comptada: %d", tn.Execucions())
	}

	p = tn.Seguent()
	if p.Ordre != OrdrePasModel {
		t.Fatalf("després d'executar torna al model: %v", p.Ordre)
	}
	tn.RepPas("ja està fet", nil, nil)
	if !tn.Acabat() || tn.Resposta() != "ja està fet" {
		t.Fatalf("el torn hauria d'acabar amb la resposta: %q", tn.Resposta())
	}
	if p := tn.Seguent(); p.Ordre != OrdreAcaba {
		t.Fatalf("acabat: %v", p.Ordre)
	}
}

func TestMotorDemanaPermisIExecuta(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 10)
	tn.Seguent()
	// write fora de projecte: la política per defecte demana permís.
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"/fora/x.go","content":"hola"}`)}, nil)
	p := tn.Seguent()
	if p.Ordre != OrdreAprova {
		t.Fatalf("hauria de demanar permís: %v", p.Ordre)
	}
	tn.RepAprovacio(true)
	p = tn.Seguent()
	if p.Ordre != OrdreExecuta || len(p.Calls) != 1 {
		t.Fatalf("aprovada, s'ha d'executar: %v", p.Ordre)
	}
}

func TestMotorDenegarRespónAlModel(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 10)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"/fora/x.go","content":"hola"}`)}, nil)
	tn.Seguent()
	tn.RepAprovacio(false)
	darrer := tn.Hist[len(tn.Hist)-1]
	if darrer.Role != "tool" || !strings.Contains(darrer.Content, "REJECTED") {
		t.Fatalf("cap crida pot quedar sense tool_result: %+v", darrer)
	}
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("després de denegar, continua: %v", p.Ordre)
	}
}

func TestMotorAutoAprovaSaltaElPermis(t *testing.T) {
	tools.TodoClear()
	cfg := &config.Config{Mode: ModeCode}
	tn := NouTorn(OpcionsTorn{
		Cfg: cfg, Pol: DefaultPolicy(), Mode: ModeCode, MaxSteps: 10,
		Hist:       []llm.Message{{Role: "user", Content: "x"}},
		AutoAprova: func() bool { return true },
	})
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"/fora/x.go","content":"hola"}`)}, nil)
	if p := tn.Seguent(); p.Ordre != OrdreExecuta {
		t.Fatalf("amb auto-aprovació no s'ha de demanar res: %v", p.Ordre)
	}
}

// L'autònom no pregunta mai: tampoc per escriure fora del projecte.
func TestMotorAutonomNoPreguntaMai(t *testing.T) {
	tools.TodoClear()
	project := t.TempDir()
	tn := NouTorn(OpcionsTorn{
		Pol:        &Policy{ProjectDir: project},
		Mode:       ModeAutonomous,
		MaxSteps:   10,
		Hist:       []llm.Message{{Role: "user", Content: "x"}},
		AutoAprova: func() bool { return true },
	})
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("outside", "write", `{"path":"../outside.txt","content":"x"}`)}, nil)
	if p := tn.Seguent(); p.Ordre != OrdreExecuta {
		t.Fatalf("autònom no ha de demanar permís ni fora del projecte: %v", p.Ordre)
	}

	tn = NouTorn(OpcionsTorn{
		Pol:        &Policy{ProjectDir: project},
		Mode:       ModeAutonomous,
		MaxSteps:   10,
		Hist:       []llm.Message{{Role: "user", Content: "x"}},
		AutoAprova: func() bool { return true },
	})
	tn.Seguent()
	args := `{"path":` + quoteJSON(filepath.Join(project, "main.go")) + `,"content":"x"}`
	tn.RepPas("", []llm.ToolCall{cridaProva("inside", "write", args)}, nil)
	if p := tn.Seguent(); p.Ordre != OrdreExecuta {
		t.Fatalf("autònom conserva l'escriptura dins del projecte: %v", p.Ordre)
	}
}

func TestMotorAutonomSenseAutoAprovaDemana(t *testing.T) {
	tools.TodoClear()
	// El mode autònom no pregunta: Decide converteix tots els «ask» en
	// «allow» (treballa sol). El que sí que ha de preguntar és el mode
	// interactiu quan ningú no ha activat AutoAprova.
	crida := func(t *testing.T, mode string, auto bool) Ordre {
		t.Helper()
		opts := OpcionsTorn{
			Pol:      &Policy{ProjectDir: t.TempDir()},
			Mode:     mode,
			MaxSteps: 10,
			Hist:     []llm.Message{{Role: "user", Content: "x"}},
		}
		if auto {
			opts.AutoAprova = func() bool { return true }
		}
		tn := NouTorn(opts)
		tn.Seguent()
		tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"../outside.txt","content":"x"}`)}, nil)
		return tn.Seguent().Ordre
	}
	if ordre := crida(t, ModeAutonomous, false); ordre != OrdreExecuta {
		t.Fatalf("l'autònom ha de treballar sol: %v", ordre)
	}
	if ordre := crida(t, ModeCode, false); ordre != OrdreAprova {
		t.Fatalf("en mode code, sense AutoAprova, s'ha de demanar permís: %v", ordre)
	}
	if ordre := crida(t, ModeCode, true); ordre != OrdreExecuta {
		t.Fatalf("amb AutoAprova s'ha d'executar sense preguntar: %v", ordre)
	}
}

func TestMotorEinaBloquejadaEnModeXat(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeChat, 10)
	tn.Seguent()
	evs := tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"x.go","content":"hola"}`)}, nil)
	if !strings.Contains(claus(evs), "write") {
		t.Fatalf("hauria de pintar la crida i el resultat: %s", claus(evs))
	}
	darrer := tn.Hist[len(tn.Hist)-1]
	if !strings.Contains(darrer.Content, "TOOL BLOCKED") {
		t.Fatalf("el model ha de saber que s'ha bloquejat: %q", darrer.Content)
	}
}

func TestMotorRepeticioAcabaEnSintesi(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 50)
	c := cridaProva("1", "read", `{"path":"x.go"}`)
	// El doom salta a la tercera crida idèntica; a partir d'aquí els
	// passos no aporten res i dos seguits així tanquen el torn.
	for i := 0; i < 14; i++ {
		p := tn.Seguent()
		switch p.Ordre {
		case OrdreSintesi:
			return
		case OrdreExecuta:
			tn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "igual"}})
		case OrdrePasModel:
			tn.RepPas("", []llm.ToolCall{c}, nil)
		default:
			t.Fatalf("ordre inesperada: %v", p.Ordre)
		}
	}
	t.Fatal("repetir sense avançar hauria d'acabar en síntesi")
}

func TestMotorPressupostDemanaAmpliacio(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 1)
	tn.Seguent() // pas 1
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "read", `{"path":"x.go"}`)}, nil)
	p := tn.Seguent()
	tn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "ERROR: no hi és"}})
	p = tn.Seguent()
	if p.Ordre != OrdreAmplia {
		t.Fatalf("esgotat el pressupost sense resultats, ha de preguntar si continuar: %v", p.Ordre)
	}
	tn.RepAmpliacio("CONTINUA 5", nil)
	if tn.Limit() != 6 {
		t.Fatalf("el límit hauria de créixer: %d", tn.Limit())
	}
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("amb pressupost nou, continua: %v", p.Ordre)
	}
}

func TestMotorReintentaErrorDeServidor(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 10)
	tn.Seguent()
	evs := tn.RepPas("", nil, errors.New("provider x: HTTP 502"))
	if tn.Acabat() {
		t.Fatal("un 502 no pot matar el torn al primer intent")
	}
	if !strings.Contains(claus(evs), "app.serverReintentCurt") {
		t.Fatalf("hauria de dir que reintenta: %s", claus(evs))
	}
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("ha de tornar a provar: %v", p.Ordre)
	}
	tn.RepPas("", nil, errors.New("provider x: HTTP 502"))
	tn.Seguent()
	tn.RepPas("", nil, errors.New("provider x: HTTP 502"))
	if !tn.Acabat() {
		t.Fatal("al tercer error el torn es dona per perdut")
	}
}

func TestMotorPreguntaBloquejaIAjornaLaResta(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 10)
	tn.Seguent()
	q := cridaProva("1", "question", `{"query":"quin?","options":[{"label":"a"},{"label":"b"}]}`)
	altra := cridaProva("2", "read", `{"path":"x.go"}`)
	tn.RepPas("", []llm.ToolCall{q, altra}, nil)
	p := tn.Seguent()
	if p.Ordre != OrdrePregunta {
		t.Fatalf("ha de preguntar: %v", p.Ordre)
	}
	// La lectura del mateix pas queda ajornada, amb el seu tool_result.
	trobat := false
	for _, m := range tn.Hist {
		if m.Role == "tool" && m.ToolCallID == "2" && strings.Contains(m.Content, "DEFERRED") {
			trobat = true
		}
	}
	if !trobat {
		t.Fatal("cap crida pot quedar sense tool_result")
	}
	tn.RepPregunta("L'usuari ha triat: a")
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("un cop responem, continua: %v", p.Ordre)
	}
}

func TestMotorTopallCridesPerPasAjornaLaResta(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 30)
	tn.Seguent()
	calls := make([]llm.ToolCall, 0, MaxCridesPerPas+2)
	for i := 0; i < MaxCridesPerPas+2; i++ {
		calls = append(calls, cridaProva(fmt.Sprintf("%d", i+1), "read", fmt.Sprintf(`{"path":"f%d.go"}`, i+1)))
	}
	tn.RepPas("", calls, nil)
	p := tn.Seguent()
	if p.Ordre != OrdreExecuta {
		t.Fatalf("ha d'executar: %v", p.Ordre)
	}
	if len(p.Calls) != MaxCridesPerPas {
		t.Fatalf("executables=%d, topall=%d", len(p.Calls), MaxCridesPerPas)
	}
	ajornades := 0
	for _, m := range tn.Hist {
		if m.Role == "tool" && strings.Contains(m.Content, "DEFERRED: too many calls") {
			ajornades++
		}
	}
	if ajornades != 2 {
		t.Fatalf("ajornades=%d, esperava 2 amb el seu tool_result", ajornades)
	}
}

func TestMotorTopallCountsPendingApprovalsOnce(t *testing.T) {
	tn := tornProva(ModeCode, 30)
	tn.o.Pol.AskEdits = true
	tn.Seguent()
	calls := []llm.ToolCall{cridaProva("read", "read", `{"path":"input.go"}`)}
	for i := 1; i <= MaxCridesPerPas+1; i++ {
		calls = append(calls, cridaProva(fmt.Sprint(i), "write", fmt.Sprintf(`{"path":"f%d.go","content":"package test"}`, i)))
	}
	events := tn.RepPas("", calls, nil)
	announced, deferred := 0, 0
	for _, ev := range events {
		switch ev.Tipus {
		case EvCrida:
			announced++
		case EvResultat:
			if strings.HasPrefix(ev.Text, "DEFERRED:") {
				deferred++
			}
		}
	}
	if len(tn.perExecutar) != 1 || len(tn.pendents) != MaxCridesPerPas-1 || announced != len(calls) || deferred != 2 {
		t.Fatalf("ready=%d pending=%d announced=%d deferred=%d", len(tn.perExecutar), len(tn.pendents), announced, deferred)
	}
}

func TestMotorTopallAutonomAturaElTorn(t *testing.T) {
	tools.TodoClear()
	cfg := &config.Config{Mode: ModeAutonomous, Agent: config.AgentCfg{
		Autonomous: config.AutonomousCfg{MaxToolSteps: 1, CheckpointEvery: 100},
	}}
	tn := NouTorn(OpcionsTorn{
		Cfg: cfg, Pol: DefaultPolicy(), Mode: ModeAutonomous, MaxSteps: 10,
		Hist: []llm.Message{{Role: "user", Content: "x"}},
		Rol:  func() (string, string) { return "p", "m" },
	})
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "read", `{"path":"x.go"}`)}, nil)
	p := tn.Seguent()
	tn.RepExecucions([]Execucio{{Call: p.Calls[0], Sortida: "ok"}})
	// S'atura, però amb resum: abans s'aturava en sec i el client es
	// quedava sense cap resposta.
	if p := tn.Seguent(); p.Ordre != OrdreSintesi {
		t.Fatalf("passat max_tool_steps, el torn autònom va a la síntesi: %v", p.Ordre)
	}
	if !tn.Esgotat() {
		t.Fatal("i és una síntesi forçada pel motor")
	}
	tn.RepSintesi("resum", nil)
	if !tn.Acabat() || tn.Resposta() != "resum" {
		t.Fatalf("després del resum, acabat: %v %q", tn.Acabat(), tn.Resposta())
	}
}

func TestMotorCancellar(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 10)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"/fora/x","content":"a"}`)}, nil)
	tn.Seguent() // aprovació pendent
	tn.Cancella()
	if !tn.Acabat() {
		t.Fatal("cancel·lar tanca el torn")
	}
	if p := tn.Seguent(); p.Ordre != OrdreAcaba {
		t.Fatalf("i no demana res més: %v", p.Ordre)
	}
}

// Si el model no diu ni CONTINUA ni FINAL (o la crida peta) però la
// checklist és a mitges, el torn continua: tancar a mig fer perquè falta
// una paraula exacta és el que passava amb els models pensadors.
func TestAmpliacioContinuaSiLaChecklistEsAMitges(t *testing.T) {
	tools.TodoSet([]tools.TodoItem{{Title: "a", Status: "done"}, {Title: "b", Status: "pending"}})
	t.Cleanup(tools.TodoClear)
	torn := tornProva(ModeCode, 2)
	limit := torn.Limit()
	evs := torn.RepAmpliacio("Hmm, crec que encara queda feina per fer.", nil)
	if torn.Limit() != limit+ChunkAmpliacio || torn.sintesiDemanada {
		t.Fatalf("amb checklist a mitges s'ha de continuar: límit %d→%d, síntesi=%v", limit, torn.Limit(), torn.sintesiDemanada)
	}
	if len(evs) != 1 || evs[0].Clau != "app.ampliaPerChecklist" {
		t.Fatalf("event inesperat: %+v", evs)
	}
	// Amb error de la crida, igual.
	torn.execs++ // hi ha hagut feina nova des de l'última ampliació
	limit = torn.Limit()
	torn.RepAmpliacio("", errors.New("context deadline exceeded"))
	if torn.Limit() != limit+ChunkAmpliacio {
		t.Fatal("amb error i checklist a mitges també s'ha de continuar")
	}
	// Sense checklist pendent, el de sempre: síntesi.
	tools.TodoClear()
	torn.RepAmpliacio("potser", nil)
	if !torn.sintesiDemanada {
		t.Fatal("sense checklist pendent i sense CONTINUA, síntesi")
	}
}

// En interactiu, amb resultats nous tampoc no es pregunta, i un «CONTINUE 1»
// deixa marge per acabar.
func TestInteractiuAmpliaAmbAvencos(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeCode, 1)
	tn.Seguent()
	c := cridaProva("r1", "read", `{"path":"a.go"}`)
	tn.RepPas("", []llm.ToolCall{c}, nil)
	finsAExecuta(t, tn, []Execucio{{Call: c, Sortida: "x"}})
	if p := tn.Seguent(); p.Ordre != OrdrePasModel || p.Limit != 1+ChunkAmpliacio {
		t.Fatalf("esperava un pas més, no l'ordre %d (límit %d)", p.Ordre, p.Limit)
	}
	abans := tn.Limit()
	tn.RepAmpliacio("CONTINUE 1", nil)
	if tn.Limit() != abans+minAmpliacio {
		t.Fatalf("límit %d, volia %d", tn.Limit(), abans+minAmpliacio)
	}
}

// En autònom, el tros següent s'obre sense preguntar-ho al model, i sense
// feina nova no se n'obre cap més.
func TestAutonomAmpliaSensePreguntar(t *testing.T) {
	tools.TodoClear()
	tn := tornProva(ModeAutonomous, 1)
	tn.Seguent()
	c := cridaProva("r1", "read", `{"path":"a.go"}`)
	tn.RepPas("", []llm.ToolCall{c}, nil)
	finsAExecuta(t, tn, []Execucio{{Call: c, Sortida: "x"}})
	if p := tn.Seguent(); p.Ordre != OrdrePasModel || p.Limit != 1+ChunkAmpliacio {
		t.Fatalf("esperava un pas més, no l'ordre %d (límit %d)", p.Ordre, p.Limit)
	}
	tn.passos = tn.Limit()
	if p := tn.Seguent(); p.Ordre != OrdreSintesi {
		t.Fatalf("sense execucions noves toca tancar, no l'ordre %d", p.Ordre)
	}
}
