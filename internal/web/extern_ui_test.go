package web

import (
	"strings"
	"testing"

	"gregal/internal/agent"
	"gregal/internal/config"
	"gregal/internal/llm"
	"gregal/internal/tools"
)

// La marca de contingut extern és per al model: la conversa que tornen la web,
// l'escriptori i Android en recarregar-la surt neta, i el model la continua
// tenint.
func TestReloadedTranscriptHidesTheExternalMark(t *testing.T) {
	marcat := agent.MarcaExtern("web_fetch", "Example Domain")
	c := llm.ToolCall{ID: "1", Type: "function"}
	c.Function.Name, c.Function.Arguments = "web_fetch", `{"url":"https://example.com"}`
	convo := []llm.Message{
		{Role: "user", Content: "mira example.com"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{c}},
		{Role: "tool", ToolCallID: "1", Name: "web_fetch", Content: marcat},
	}
	vista := transcriptView(convo, 0)
	if got := vista[len(vista)-1]["content"]; got != "Example Domain" {
		t.Errorf("la vista porta la marca: %q", got)
	}
	reprès := resumeTranscript(convo)
	if got := reprès[len(reprès)-1].Content; got != "Example Domain" {
		t.Errorf("la conversa represa porta la marca: %q", got)
	}
	if convo[2].Content != marcat {
		t.Fatal("la conversa desada (la del model) no s'ha de tocar")
	}
}

// El correu, el calendari i els connectors són text d'altres: surten marcats
// del servidor.
func TestMailCalendarAndConnectorsAreExternal(t *testing.T) {
	for _, name := range []string{"mail", "calendar", "connector"} {
		if !agent.EsEinaExterna(name) {
			t.Errorf("%s ha de comptar com a contingut extern", name)
		}
	}
	for _, name := range []string{"notes", "app", "publish", "tunnel", "wind"} {
		if agent.EsEinaExterna(name) {
			t.Errorf("%s és del Gregal, no contingut extern", name)
		}
	}
}

// El system dels vents explica la marca, un sol cop.
func TestWindSystemExplainsExternalContent(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	postJSON(t, s.handleWinds, `{"name":"Marinada","role":"cuina"}`)
	wind, ok := s.winds.ByID("marinada")
	if !ok {
		t.Fatal("no s'ha creat el vent")
	}
	sys := windChatSystemPrompt(s, wind, "mira aquesta web", nil)
	if n := strings.Count(sys, agent.ExternalContentRules); n != 1 {
		t.Fatalf("la regla del contingut extern hi ha de ser un cop, no %d", n)
	}
}

// La targeta d'aprovació d'una credencial diu per què es pregunta, en la
// llengua de la sessió, i va marcada com a forçada (sense «Sempre»).
func TestApprovalExtraForCredentials(t *testing.T) {
	motiu := tools.MotiuSecret(tools.SecretPersonal, "~/.ssh/id_ed25519")
	ca := &Server{cfg: &config.Config{Language: "ca"}}
	en := &Server{cfg: &config.Config{Language: "en"}}
	crida := func(name string) llm.ToolCall {
		c := llm.ToolCall{ID: "1"}
		c.Function.Name, c.Function.Arguments = name, "{}"
		return c
	}

	extra := ca.approvalExtra(crida("read"), motiu, true)
	if extra == nil || extra["forced"] != true {
		t.Fatalf("una credencial ha de sortir forçada: %v", extra)
	}
	if r, _ := extra["reason"].(string); !strings.Contains(r, "~/.ssh/id_ed25519") || !strings.Contains(r, "només passa si ho aproves tu") {
		t.Errorf("motiu en català: %q", r)
	}
	if r, _ := en.approvalExtra(crida("bash"), motiu, true)["reason"].(string); r != motiu {
		t.Errorf("motiu en anglès: %q", r)
	}
	// Una aprovació normal no porta res de més.
	if extra := ca.approvalExtra(crida("write"), "", false); extra != nil {
		t.Errorf("una aprovació normal no porta motiu: %v", extra)
	}
	// El navegador en porta sempre, forçada o no.
	if extra := ca.approvalExtra(crida("browser"), "", false); extra == nil || extra["forced"] != false {
		t.Errorf("el navegador sempre porta motiu: %v", extra)
	}
}
