package web

import (
	"strings"
	"testing"

	"gregal/internal/llm"
)

func todoCall(args string) llm.Message {
	var c llm.ToolCall
	c.Function.Name = "todowrite"
	c.Function.Arguments = args
	return llm.Message{Role: "assistant", ToolCalls: []llm.ToolCall{c}}
}

// En passar a segon pla, el vent diu què farà (el pas en marxa i els
// següents del seu checklist), no només «pots tancar l'app».
func TestEncarrecHandoffSaysWhatComesNext(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s, _ := companionTestServer(t)
	hist := []llm.Message{
		todoCall(`{"items":[{"title":"Esquelet de l'app","status":"pending"}]}`),
		{Role: "tool", Content: "ok"},
		todoCall(`{"items":[
			{"title":"Esquelet de l'app","status":"done"},
			{"title":"Compilar l'APK","status":"in_progress"},
			{"title":"Provar-la a l'emulador","status":"pending"},
			{"title":"Enviar-te l'APK.","status":"pending"}]}`),
		{Role: "tool", Content: "ok"},
	}
	got := s.encarrecHandoffText(false, "Fes-me una app per comptar passos", hist)
	for _, want := range []string{"Compilar l'APK", "Provar-la a l'emulador" + s.tr(" i ", " and ") + "Enviar-te l'APK."} {
		if !strings.Contains(got, want) {
			t.Fatalf("falta %q a:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Esquelet") || strings.Contains(got, "passos") {
		t.Fatalf("ni els passos fets ni l'encàrrec, si hi ha checklist:\n%s", got)
	}
	if !encarrecStatusReply(got) {
		t.Fatalf("ha de continuar sent un avís d'encàrrec (no fa de títol):\n%s", got)
	}

	// Sense checklist: l'encàrrec tal com es va demanar.
	got = s.encarrecHandoffText(true, "Fes-me una app\nper comptar passos", nil)
	if !strings.Contains(got, "Fes-me una app per comptar passos") || !strings.HasPrefix(got, s.tr("Encara falla una prova", "A test is still failing")) {
		t.Fatalf("sense checklist ha de citar l'encàrrec:\n%s", got)
	}
	if !encarrecStatusReply(got) {
		t.Fatalf("avís sense marca:\n%s", got)
	}

	// Sense checklist però amb el que deia que feia: això.
	call := todoCall(`{}`)
	call.ToolCalls[0].Function.Name = "bash"
	call.Content = "Ara compilo l'APK i la provo a l'emulador"
	asked := []llm.Message{{Role: "user", Content: "Fes-me una app per comptar passos\n\n[TASK MODE] …"}, call, {Role: "tool", Content: "ok"}}
	got = s.encarrecHandoffText(false, "Fes-me una app per comptar passos", asked)
	if !strings.Contains(got, "Ara compilo l'APK i la provo a l'emulador.") || strings.Contains(got, "comptar passos") {
		t.Fatalf("ha de dir què fa, sense repetir l'encàrrec:\n%s", got)
	}

	// Ni checklist ni intenció, i l'encàrrec és el missatge que surt just a sobre: no el repeteix.
	got = s.encarrecHandoffText(false, "Fes-me una app per comptar passos", asked[:1])
	if strings.Contains(got, "comptar passos") || !encarrecStatusReply(got) {
		t.Fatalf("no ha de repetir el missatge de la persona:\n%s", got)
	}
}

func TestEncarrecStepList(t *testing.T) {
	cases := map[string][]string{
		"a":               {"a"},
		"a i b":           {"a", "b"},
		"a, b i c":        {"a", "b", "c"},
		"a, b, c i 2 més": {"a", "b", "c", "d", "e"},
	}
	for want, steps := range cases {
		if got := encarrecStepList(steps, " i ", "%d més"); got != want {
			t.Errorf("%v: %q, vull %q", steps, got, want)
		}
	}
}
