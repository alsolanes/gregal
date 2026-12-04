package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/config"
	cridapkg "gregal/internal/crida"
	"gregal/internal/llm"
	"gregal/internal/ownership"
	"gregal/internal/tools"
)

const argsDecide = `{"question":"Quina cua fem servir?","context":"Pics de 10x.","options":[{"label":"Canal en memòria","tradeoff":"simple, es perd en reiniciar"},{"label":"Redis","tradeoff":"durable, un servei més"}],"recommended":"Redis","files":["app/queue.go"]}`

func tornDecisio(t *testing.T, mode string) (*Torn, string) {
	t.Helper()
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	tools.TodoClear()
	tn := tornProva(mode, 10)
	tn.o.Workspace = t.TempDir()
	tn.o.Rol = nil
	return tn, tn.o.Workspace
}

func toolResult(tn *Torn, id string) string {
	for _, m := range tn.Hist {
		if m.Role == "tool" && m.ToolCallID == id {
			return m.Content
		}
	}
	return ""
}

func TestDecideAmbRaoEscriuADR(t *testing.T) {
	tn, dir := tornDecisio(t, ModeCode)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("d1", "decide", argsDecide)}, nil)
	p := tn.Seguent()
	if p.Ordre != OrdrePregunta || p.Call.Function.Name != "decide" {
		t.Fatalf("decide ha d'arribar a la persona com una pregunta: %v", p.Ordre)
	}
	// Les interfícies la poden pintar amb el seu ParseQuestion.
	q, opts, err := tools.ParseQuestion(p.Call.Function.Arguments)
	if err != nil || q == "" || len(opts) != 2 || opts[1].Description == "" {
		t.Fatalf("ParseQuestion: %q %+v %v", q, opts, err)
	}
	tn.RepPregunta("Resposta lliure de l'usuari: 2 perquè no podem perdre feines")
	res := toolResult(tn, "d1")
	if !strings.Contains(res, "DECISION RECORDED") || !strings.Contains(res, "«Redis»") || !strings.Contains(res, "no podem perdre feines") {
		t.Fatalf("resultat: %s", res)
	}
	adrs, _ := ownership.ListADRs(dir)
	if len(adrs) != 1 || adrs[0].Chosen != "Redis" || adrs[0].Reason != "perquè no podem perdre feines" || adrs[0].Provisional {
		t.Fatalf("adr: %+v", adrs)
	}
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("un cop decidit, continua: %v", p.Ordre)
	}
}

func TestDecideSenseRaoLaDemana(t *testing.T) {
	tn, dir := tornDecisio(t, ModeCode)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("d1", "decide", argsDecide)}, nil)
	tn.Seguent()
	tn.RepPregunta("L'usuari ha triat: Canal en memòria (simple, es perd en reiniciar)")
	if toolResult(tn, "d1") != "" {
		t.Fatal("sense raó encara no hi ha resultat")
	}
	p := tn.Seguent()
	if p.Ordre != OrdrePregunta || !strings.Contains(p.Call.Function.Arguments, "Per què") {
		t.Fatalf("ha de demanar el per què: %v %s", p.Ordre, p.Call.Function.Arguments)
	}
	tn.RepPregunta("Resposta lliure de l'usuari: només és un prototip")
	res := toolResult(tn, "d1")
	if !strings.Contains(res, "«Canal en memòria»") || !strings.Contains(res, "només és un prototip") {
		t.Fatalf("resultat: %s", res)
	}
	if toolResult(tn, "d1-rao") != "" {
		t.Fatal("la pregunta del per què no és una crida del model")
	}
	adrs, _ := ownership.ListADRs(dir)
	if len(adrs) != 1 || adrs[0].Reason != "només és un prototip" {
		t.Fatalf("adr: %+v", adrs)
	}
}

func TestDecideSenseNinguQuedaProvisional(t *testing.T) {
	tn, dir := tornDecisio(t, ModeCode)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("d1", "decide", argsDecide)}, nil)
	tn.Seguent()
	tn.RepPregunta(NoUIQuestionReply) // headless
	res := toolResult(tn, "d1")
	if !strings.Contains(res, "PROVISIONAL") || !strings.Contains(res, "«Redis»") {
		t.Fatalf("resultat: %s", res)
	}
	adrs, _ := ownership.ListADRs(dir)
	if len(adrs) != 1 || !adrs[0].Provisional || adrs[0].Chosen != "Redis" {
		t.Fatalf("adr: %+v", adrs)
	}
	calls, _ := cridapkg.Open(os.Getenv("GREGAL_DATA_DIR")).List(cridapkg.StateOpen, "")
	if len(calls) != 1 || calls[0].Kind != cridapkg.KindDecision || calls[0].ID != adrs[0].PendingCall {
		t.Fatalf("crides: %+v", calls)
	}
}

func TestDecideAutonomNoPreguntaIContinua(t *testing.T) {
	tn, dir := tornDecisio(t, ModeAutonomous)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("d1", "decide", argsDecide), cridaProva("r1", "read", `{"path":"x.go"}`)}, nil)
	p := tn.Seguent()
	if p.Ordre == OrdrePregunta {
		t.Fatal("en autònom no es pregunta")
	}
	if !strings.Contains(toolResult(tn, "d1"), "PROVISIONAL") {
		t.Fatalf("resultat: %s", toolResult(tn, "d1"))
	}
	if _, err := os.Stat(filepath.Join(dir, ".gregal", "decisions")); err != nil {
		t.Fatal("l'ADR provisional s'ha d'escriure")
	}
}

func TestDecideMalformadaICancel(t *testing.T) {
	tn, _ := tornDecisio(t, ModeCode)
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("d1", "decide", `{"question":"x","options":[{"label":"només"}]}`)}, nil)
	if !strings.Contains(toolResult(tn, "d1"), "MALFORMED DECISION") {
		t.Fatalf("resultat: %s", toolResult(tn, "d1"))
	}
	// Cancel·lar mentre es demana el per què tanca la crida original.
	tn2, _ := tornDecisio(t, ModeCode)
	tn2.Seguent()
	tn2.RepPas("", []llm.ToolCall{cridaProva("d2", "decide", argsDecide)}, nil)
	tn2.Seguent()
	tn2.RepPregunta("L'usuari ha triat: Redis")
	tn2.Cancella()
	if toolResult(tn2, "d2") != NotExecutedResult {
		t.Fatalf("la crida original necessita resultat: %q", toolResult(tn2, "d2"))
	}
}

func TestOwnershipRulesAlPrompt(t *testing.T) {
	cfg := &config.Config{}
	if !strings.Contains(AmbOwnership(PromptFor("base", ModeCode), cfg, ModeCode), "decide tool") {
		t.Fatal("light (per defecte) porta les regles")
	}
	cfg.Team.Ownership.Level = "off"
	if strings.Contains(AmbOwnership(PromptFor("base", ModeCode), cfg, ModeCode), "decide tool") {
		t.Fatal("off no porta regles")
	}
	if OwnershipRules("full", ModeChat) != "" {
		t.Fatal("el xat no escriu codi")
	}
	found := false
	for _, s := range Specs() {
		if s.Name == "decide" {
			found = true
		}
	}
	if !found {
		t.Fatal("decide ha de ser a Specs")
	}
	if d, _ := DefaultPolicy().Decide(ModeCode, "decide", argsDecide); d != "allow" {
		t.Fatalf("decide no demana permís: %s", d)
	}
}
