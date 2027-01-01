package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/tools"
)

// Proves de regressió de la revisió del bucle (v2): cada una reprodueix un
// torn que abans acabava malament sense dir-ho.

func tornRobust(t *testing.T, tasca string) *Torn {
	t.Helper()
	tools.TodoClear()
	return NouTorn(OpcionsTorn{
		Pol:        &Policy{ProjectDir: t.TempDir()},
		Mode:       "code",
		Tasca:      tasca,
		Hist:       []llm.Message{{Role: "user", Content: tasca}},
		AutoAprova: func() bool { return true },
	})
}

// lot fa un pas de model amb aquestes crides i en lliura les sortides.
func lot(t *testing.T, tn *Torn, calls []llm.ToolCall, outs ...string) {
	t.Helper()
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("esperava un pas de model, tinc %v", p.Ordre)
	}
	tn.RepPas("", calls, nil)
	for i := 0; i < len(outs); {
		p := tn.Seguent()
		if p.Ordre != OrdreExecuta {
			t.Fatalf("esperava executar, tinc %v", p.Ordre)
		}
		var ex []Execucio
		for _, c := range p.Calls {
			ex = append(ex, Execucio{Call: c, Sortida: outs[i]})
			i++
		}
		tn.RepExecucions(ex)
	}
}

func teGuia(h []llm.Message, guia string) bool {
	for _, m := range h {
		if m.Role == "user" && strings.Contains(m.Content, guia) {
			return true
		}
	}
	return false
}

// Retallar fins a zero missatges de cua no pot petar: és l'últim graó de la
// recuperació quan el proveïdor diu que el prompt no hi cap.
func TestSafeCutAmbCuaBuida(t *testing.T) {
	h := []llm.Message{{Role: "user", Content: "fix the bug"}, {Role: "assistant", Content: "ok"}}
	got := TrimKeepSafe(h, 0)
	if len(got) != 1 || got[0].Role != "user" || !strings.Contains(got[0].Content, "fix the bug") {
		t.Fatalf("amb cua buida ha de quedar la tasca: %+v", got)
	}
	if cut := SafeCut(h, 0); cut != len(h) {
		t.Fatalf("SafeCut(h, 0) = %d, volia %d", cut, len(h))
	}
}

// Un prompt de sistema més gran que la finestra: no hi ha res a retallar.
// El torn ha de morir amb l'error del proveïdor, no amb un pànic.
func TestContextExcedirSenseResARetallarNoPeta(t *testing.T) {
	sys := strings.Repeat("system prompt text ", 2000)
	tn := NouTorn(OpcionsTorn{
		Pol:       &Policy{ProjectDir: t.TempDir()},
		Mode:      "code",
		Hist:      []llm.Message{{Role: "user", Content: "fix the bug"}},
		SysPrompt: func() string { return sys },
	})
	tn.Seguent()
	tn.RepPas("", nil, errors.New(`provider http://localhost:8080/v1: HTTP 400: {"error":{"code":400,"message":"the request exceeds the available context size, try increasing it","type":"exceed_context_size_error","n_prompt_tokens":12000,"n_ctx":8192}}`))
	if !tn.Fallit() {
		t.Fatalf("el torn ha de quedar fallit amb l'error del proveïdor")
	}
}

// Test vermell, una edició que s'aplica i «fet»: abans l'última eina era
// verda i el torn es tancava afirmant un èxit que ningú havia comprovat.
func TestFetSenseTornarAComprovarEsGuia(t *testing.T) {
	tn := tornRobust(t, "look at pkg/x and tidy it")
	lot(t, tn, []llm.ToolCall{cridaProva("1", "bash", `{"command":"go test ./pkg/x"}`)}, "--- FAIL: TestX (0.00s)\nFAIL\tpkg/x\t0.1s\n")
	lot(t, tn, []llm.ToolCall{cridaProva("2", "edit", `{"path":"pkg/x/x.go","old_string":"a","new_string":"b"}`)}, "edited pkg/x/x.go (1 replacement)")
	tn.Seguent()
	tn.RepPas("Fixed: the test now passes.", nil, nil)
	if tn.Acabat() {
		t.Fatalf("el torn s'ha tancat dient «fet» sense tornar a córrer el test")
	}
	if !teGuia(tn.Hist, GuiaCanviSenseComprovar) {
		t.Fatalf("falta la guia de tornar a comprovar")
	}
	// Torna a córrer el test, ara verd: ja pot tancar.
	lot(t, tn, []llm.ToolCall{cridaProva("3", "bash", `{"command":"go test ./pkg/x"}`)}, "ok  \tpkg/x\t0.1s\n")
	tn.Seguent()
	tn.RepPas("Fixed: the test passes now.", nil, nil)
	if !tn.Acabat() || tn.Resposta() != "Fixed: the test passes now." {
		t.Fatalf("amb el test en verd el torn ha d'acabar: acabat=%v resposta=%q", tn.Acabat(), tn.Resposta())
	}
}

// Un vermell que el model explica sense haver tocat res no és cap «fet»
// per comprovar: la resposta surt tal qual.
func TestVermellExplicatSenseCanvisNoEsGuia(t *testing.T) {
	tn := tornRobust(t, "run the tests and tell me what you see")
	lot(t, tn, []llm.ToolCall{cridaProva("1", "bash", `{"command":"go test ./..."}`)}, "--- FAIL: TestX (0.00s)\nFAIL\tpkg/x\t0.1s\n")
	tn.Seguent()
	tn.RepPas("TestX fails because of a nil map in x.go.", nil, nil)
	if !tn.Acabat() {
		t.Fatalf("explicar un vermell sense haver canviat res ha de tancar el torn")
	}
}

// «Now I will add the flag:» i prou: és un anunci, no la feina.
func TestAnunciSenseAccioEsGuiaUnCop(t *testing.T) {
	tn := tornRobust(t, "put a --verbose flag in the CLI")
	lot(t, tn, []llm.ToolCall{cridaProva("1", "read", `{"path":"main.go"}`)}, "1|package main\n")
	tn.Seguent()
	tn.RepPas("Now I will add the flag to main.go and then update the tests:", nil, nil)
	if tn.Acabat() || !teGuia(tn.Hist, GuiaAnunciSenseFer) {
		t.Fatalf("un anunci sense acció ha de rebre la guia: acabat=%v", tn.Acabat())
	}
	// Si hi torna, no es guia un altre cop: surt el que ha dit.
	tn.Seguent()
	tn.RepPas("I will now add the flag.", nil, nil)
	if !tn.Acabat() {
		t.Fatalf("la guia de l'anunci només es dona un cop")
	}
}

func TestSemblaAnunci(t *testing.T) {
	for _, s := range []string{
		"Now I will add the flag to main.go and then update the tests:",
		"I read the file. Let me add the flag now.",
		"He llegit el fitxer.\nAra afegiré el flag a main.go.",
		"Vaig a canviar la funció.",
	} {
		if !SemblaAnunci(s) {
			t.Errorf("%q és un anunci", s)
		}
	}
	for _, s := range []string{
		"Done: the flag is in main.go and the tests pass.",
		"The flag already exists. Let me know if you want another name.",
		"Which file should hold the flag?",
		"Fet. Ara el programa accepta --verbose.",
		"",
		strings.Repeat("A long and complete answer. ", 40) + "Now I will stop.",
	} {
		if SemblaAnunci(s) {
			t.Errorf("%q no és un anunci", s)
		}
	}
}

// En un mode de només lectura, o quan el torn ja ha canviat fitxers, el
// mateix text és una resposta.
func TestAnunciNomesSiNoShaFetRes(t *testing.T) {
	tn := tornRobust(t, "put a --verbose flag in the CLI")
	lot(t, tn, []llm.ToolCall{cridaProva("1", "edit", `{"path":"main.go","old_string":"a","new_string":"b"}`)}, "edited main.go (1 replacement)")
	tn.Seguent()
	tn.RepPas("The flag is in. Next I will update the docs if you want:", nil, nil)
	if !tn.Acabat() {
		t.Fatalf("amb canvis fets, el torn es pot tancar")
	}
}

// Una crida escrita com a text tres cops: el preàmbul no és la resposta d'un
// torn acabat bé. Síntesi honesta i torn no acabat.
func TestCridaEscritaTresCopsNoAcabaBe(t *testing.T) {
	tn := tornRobust(t, "put a --verbose flag in the CLI")
	lot(t, tn, []llm.ToolCall{cridaProva("1", "read", `{"path":"main.go"}`)}, "1|package main\n")
	txt := "Let me edit it.\n<tool_call>{\"name\": \"no_such_tool\", \"arguments\": {\"path\": \"main.go\"}}</tool_call>"
	for i := 0; i < 3; i++ {
		if p := tn.Seguent(); p.Ordre != OrdrePasModel {
			t.Fatalf("volta %d: ordre %v", i, p.Ordre)
		}
		tn.RepPas(txt, nil, nil)
	}
	if tn.Acabat() && tn.Resposta() == "Let me edit it." {
		t.Fatalf("el preàmbul ha sortit com a resposta final")
	}
	if !tn.Esgotat() {
		t.Fatalf("el torn ha de quedar com a no acabat")
	}
	if p := tn.Seguent(); p.Ordre != OrdreSintesi {
		t.Fatalf("toca la síntesi, tinc %v", p.Ordre)
	}
}

// (read, grep) amb les mateixes sortides pas rere pas: el detector d'una
// sola crida no ho veia perquè dins del lot cada crida és diferent.
func TestLotRepetitEsGuiaIAcabaAturantSe(t *testing.T) {
	// En una investigació sense edició es conserva el detector per resultats.
	// TestFocusLoopStops cobreix el tall anticipat de les tasques d’edició.
	tn := tornRobust(t, "investigate the bug")
	passos := 0
	for i := 0; i < 12 && !tn.Esgotat(); i++ {
		lot(t, tn, []llm.ToolCall{
			cridaProva(fmt.Sprint("r", i), "read", `{"path":"main.go"}`),
			cridaProva(fmt.Sprint("g", i), "grep", `{"pattern":"foo"}`),
		}, "1|package main\n", "no matches")
		passos++
		if passos == 3 && !teGuia(tn.Hist, GuiaLotRepetit) {
			t.Fatalf("al tercer lot idèntic toca la guia")
		}
	}
	if !tn.Esgotat() || passos > 6 {
		t.Fatalf("sis lots idèntics han d'aturar el torn: esgotat=%v passos=%d", tn.Esgotat(), passos)
	}
}

// Lots que canvien (fitxers diferents) no són cap repetició.
func TestLotsDiferentsNoSonRepeticio(t *testing.T) {
	tn := tornRobust(t, "fix the bug")
	for i := 0; i < 6; i++ {
		lot(t, tn, []llm.ToolCall{
			cridaProva(fmt.Sprint("r", i), "read", fmt.Sprintf(`{"path":"f%d.go"}`, i)),
			cridaProva(fmt.Sprint("g", i), "grep", fmt.Sprintf(`{"pattern":"foo%d"}`, i)),
		}, fmt.Sprintf("1|package f%d\n", i), "no matches")
	}
	if tn.Esgotat() || teGuia(tn.Hist, GuiaLotRepetit) {
		t.Fatalf("lots diferents no s'han de guiar ni aturar")
	}
}

// Edicions que fallen amb un old_string diferent cada cop: tres, guia; nou,
// prou.
func TestEdicionsQueFallenSeguides(t *testing.T) {
	tn := tornRobust(t, "fix the bug")
	n := 0
	for i := 0; i < 12 && !tn.Esgotat(); i++ {
		lot(t, tn, []llm.ToolCall{
			cridaProva(fmt.Sprint("e", i), "edit", fmt.Sprintf(`{"path":"main.go","old_string":"variant %c of text","new_string":"x"}`, 'a'+i)),
		}, "ERROR: old_string not found in main.go")
		n++
		if n == 3 && !teGuia(tn.Hist, GuiaEdicioFallida) {
			t.Fatalf("a la tercera edició fallida toca la guia")
		}
	}
	if !tn.Esgotat() || n != 9 {
		t.Fatalf("nou edicions fallides seguides han d'aturar el torn: esgotat=%v n=%d", tn.Esgotat(), n)
	}
}

// Una edició que s'aplica posa el comptador a zero.
func TestEdicioAplicadaTrencaLaRatxa(t *testing.T) {
	tn := tornRobust(t, "fix the bug")
	for i := 0; i < 8; i++ {
		out := "ERROR: old_string not found in main.go"
		if i%3 == 2 {
			out = "edited main.go (1 replacement)"
		}
		lot(t, tn, []llm.ToolCall{
			cridaProva(fmt.Sprint("e", i), "edit", fmt.Sprintf(`{"path":"main.go","old_string":"variant %c","new_string":"x"}`, 'a'+i)),
		}, out)
	}
	if tn.Esgotat() || teGuia(tn.Hist, GuiaEdicioFallida) {
		t.Fatalf("amb edicions que s'apliquen entremig no hi ha ratxa")
	}
}

// Una eina que no existeix no és una eina prohibida: el model ha de saber
// que el nom és el problema i quines té.
func TestEinaDesconegudaDiuQuinesHiHa(t *testing.T) {
	tn := tornRobust(t, "fix the bug")
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "open_document", `{"path":"main.go"}`)}, nil)
	ult := tn.Hist[len(tn.Hist)-1]
	if ult.Role != "tool" || !strings.HasPrefix(ult.Content, "UNKNOWN TOOL:") || !strings.Contains(ult.Content, "open_document") || !strings.Contains(ult.Content, "read (a file)") {
		t.Fatalf("resultat d'una eina desconeguda: %q", ult.Content)
	}
	if strings.Contains(ult.Content, "BLOCKED") {
		t.Fatalf("una eina que no existeix no està «blocked»: %q", ult.Content)
	}
}

// Tres lectures grosses al primer pas no caben en una finestra de 16k: es
// retallen abans d'enviar-les, no quan el proveïdor ja les ha rebutjat.
func TestHistorialCurtIPesantEsRetallaAbansDEnviar(t *testing.T) {
	tools.TodoClear()
	gros := strings.Repeat("line of code here\n", 1700)
	tn := NouTorn(OpcionsTorn{
		Pol:      &Policy{ProjectDir: t.TempDir()},
		Mode:     "code",
		Hist:     []llm.Message{{Role: "user", Content: "fix the bug"}},
		Finestra: func() (int, int) { return 16384, 16384 },
	})
	lot(t, tn, []llm.ToolCall{
		cridaProva("a", "read", `{"path":"a.go"}`), cridaProva("b", "read", `{"path":"b.go"}`),
		cridaProva("c", "read", `{"path":"c.go"}`), cridaProva("d", "read", `{"path":"d.go"}`),
	}, gros, gros, gros, gros)
	abans := llm.EstimateTokens(tn.Hist)
	p := tn.Seguent()
	if p.Ordre != OrdrePasModel {
		t.Fatalf("esperava un pas de model, tinc %v", p.Ordre)
	}
	despres := llm.EstimateTokens(tn.Hist)
	if despres >= abans {
		t.Fatalf("no s'ha retallat res: %d → %d tokens", abans, despres)
	}
	// L'última lectura, la que el model acaba de demanar, continua sencera.
	if ult := tn.Hist[len(tn.Hist)-1]; ult.Role != "tool" || !strings.Contains(ult.Content, "line of code here") {
		t.Fatalf("l'última sortida s'ha perdut: %q", ult.Content[:min(80, len(ult.Content))])
	}
}

// Un historial curt que hi cap no es toca.
func TestHistorialCurtQueHiCapNoEsToca(t *testing.T) {
	tools.TodoClear()
	tn := NouTorn(OpcionsTorn{
		Pol:      &Policy{ProjectDir: t.TempDir()},
		Mode:     "code",
		Hist:     []llm.Message{{Role: "user", Content: "fix the bug"}},
		Finestra: func() (int, int) { return 16384, 16384 },
	})
	lot(t, tn, []llm.ToolCall{cridaProva("a", "read", `{"path":"a.go"}`)}, "1|package main\n")
	abans := llm.EstimateTokens(tn.Hist)
	tn.Seguent()
	if llm.EstimateTokens(tn.Hist) != abans {
		t.Fatalf("un historial que hi cap no s'ha de tocar")
	}
}

// Arguments que no són JSON: no s'executa res i el model sap per què.
func TestArgumentsTrencatsNoSExecuten(t *testing.T) {
	tn := tornRobust(t, "fix the bug")
	tn.Seguent()
	tn.RepPas("", []llm.ToolCall{cridaProva("1", "write", `{"path":"a.py","content":"print('a`)}, nil)
	ult := tn.Hist[len(tn.Hist)-1]
	if ult.Role != "tool" || !strings.HasPrefix(ult.Content, "INVALID ARGUMENTS:") {
		t.Fatalf("resultat: %q", ult.Content)
	}
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("no s'ha d'executar res: ordre %v", p.Ordre)
	}
}

// --- El bucle dels vents (Loop) té les mateixes xarxes ---

// Un anunci sense crides, amb GuiaAnunci: es guia un cop i el bucle continua.
func TestLoopAnunciSenseAccio(t *testing.T) {
	n, guiat := 0, 0
	l := &Loop{
		MaxSteps: 6, Decide: allowAll, GuiaAnunci: true,
		EnGuia: func() { guiat++ },
		Step: func(_ context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			n++
			switch n {
			case 1:
				return "Now I will write the report:", nil, nil
			case 2:
				if h[len(h)-1].Content != GuiaAnunciSenseFer {
					t.Errorf("el segon pas ha de rebre la guia, rep %q", h[len(h)-1].Content)
				}
				return "", []llm.ToolCall{mkCall("w", "write", `{"path":"r.md","content":"x"}`)}, nil
			}
			return "Done: r.md is written.", nil, nil
		},
		RunTool: func(context.Context, string, string) (string, []string, error) { return "written r.md", nil, nil },
	}
	out, _, err := l.Run(context.Background(), "write a report")
	if err != nil || out != "Done: r.md is written." || guiat != 1 || l.Parcial {
		t.Fatalf("out=%q err=%v guiat=%d parcial=%v", out, err, guiat, l.Parcial)
	}
}

// Sense GuiaAnunci (mode Pla, només lectura) el mateix text és la resposta.
func TestLoopAnunciNomesSiEsDemana(t *testing.T) {
	l := &Loop{
		MaxSteps: 3, Decide: allowAll,
		Step: func(context.Context, []llm.Message) (string, []llm.ToolCall, error) {
			return "Now I will write the report:", nil, nil
		},
	}
	out, _, _ := l.Run(context.Background(), "plan a report")
	if out != "Now I will write the report:" {
		t.Fatalf("sense GuiaAnunci no s'ha de guiar: %q", out)
	}
}

// Edicions que fallen seguides: guia a la tercera, síntesi a la novena.
func TestLoopEdicionsQueFallen(t *testing.T) {
	n := 0
	var vist bool
	l := &Loop{
		MaxSteps: 30, Decide: allowAll,
		Step: func(_ context.Context, h []llm.Message) (string, []llm.ToolCall, error) {
			n++
			if n == 4 && h[len(h)-1].Content == GuiaEdicioFallida {
				vist = true
			}
			return "", []llm.ToolCall{mkCall(fmt.Sprint("e", n), "edit", fmt.Sprintf(`{"path":"a.go","old_string":"v%d","new_string":"x"}`, n))}, nil
		},
		RunTool: func(context.Context, string, string) (string, []string, error) {
			return "", nil, errors.New("old_string not found in a.go")
		},
		Finalize: func(context.Context, []llm.Message) (string, error) { return "I could not apply the edit.", nil },
	}
	out, _, err := l.Run(context.Background(), "fix a.go")
	if err != nil || !vist {
		t.Fatalf("err=%v guia vista=%v", err, vist)
	}
	if !l.Parcial || l.Motiu != MotiuEncallat || out != "I could not apply the edit." || n != 9 {
		t.Fatalf("nou edicions fallides han de tancar amb síntesi: parcial=%v motiu=%q out=%q passos=%d", l.Parcial, l.Motiu, out, n)
	}
}

// El mateix lot amb les mateixes sortides: guia al tercer, síntesi al sisè.
func TestLoopLotRepetit(t *testing.T) {
	n := 0
	l := &Loop{
		MaxSteps: 30, Decide: allowAll,
		Step: func(context.Context, []llm.Message) (string, []llm.ToolCall, error) {
			n++
			return "", []llm.ToolCall{
				mkCall(fmt.Sprint("r", n), "read", fmt.Sprintf(`{"path":"a%d.go"}`, n%2)),
				mkCall(fmt.Sprint("g", n), "grep", fmt.Sprintf(`{"pattern":"foo%d"}`, n%2)),
			}, nil
		},
		RunTool:  func(context.Context, string, string) (string, []string, error) { return "same", nil, nil },
		Finalize: func(context.Context, []llm.Message) (string, error) { return "summary", nil },
	}
	// Dos lots que s'alternen no són el mateix lot: arriba al topall de passos.
	l.MaxSteps = 8
	if _, _, err := l.Run(context.Background(), "look"); err != nil || l.Motiu != MotiuPassos {
		t.Fatalf("lots alterns: motiu=%q err=%v", l.Motiu, err)
	}
	n = 0
	l2 := &Loop{
		MaxSteps: 30, Decide: allowAll,
		Step: func(context.Context, []llm.Message) (string, []llm.ToolCall, error) {
			n++
			// Arguments que canvien de forma (un espai) perquè el detector d'una
			// sola crida no els talli abans: el que es repeteix és el lot.
			return "", []llm.ToolCall{
				mkCall(fmt.Sprint("r", n), "read", `{"path":"a.go"}`),
				mkCall(fmt.Sprint("g", n), "grep", `{"pattern":"foo"}`),
			}, nil
		},
		RunTool:  func(context.Context, string, string) (string, []string, error) { return "same", nil, nil },
		Finalize: func(context.Context, []llm.Message) (string, error) { return "summary", nil },
	}
	out, _, err := l2.Run(context.Background(), "look")
	if err != nil || !l2.Parcial || out != "summary" || n > 6 {
		t.Fatalf("el mateix lot repetit ha de tancar aviat: parcial=%v out=%q passos=%d err=%v", l2.Parcial, out, n, err)
	}
}

// Les ordres de test amb opcions de l'intèrpret o un embolcall compten com a
// comprovació: abans un pytest verd amb «py -3 -m» no treia la porta de
// «has canviat fitxers després d'un vermell» (t1 dels evals, 13 passos).
func TestEsComprovacioAmbOpcionsIEmbolcalls(t *testing.T) {
	si := []string{
		"py -3 -m pytest -q 2>&1 | tail -5", "py -3 -B -m pytest -q -p no:cacheprovider",
		"python -u -m unittest", "uv run pytest -q", "poetry run pytest", "npx jest", "npx vitest run",
		"bun test", "deno test", "python -m pytest", "go test ./...", "timeout 60 npm test",
	}
	no := []string{"py -3 script.py", "python -c 'import pytest'", "uv run python app.py", "npx serve .", "ls -la", "py -3 --version"}
	for _, c := range si {
		if !EsComprovacio(c) {
			t.Errorf("%q hauria de ser una comprovació", c)
		}
	}
	for _, c := range no {
		if EsComprovacio(c) {
			t.Errorf("%q no és una comprovació", c)
		}
	}
}

// La seqüència de la t1: un vermell amb python -m, l'edició i un verd amb
// py -3 -m. Acabar no ha de demanar tornar a comprovar.
func TestVerdAmbPy3TreuLaPortaDeCanviSenseComprovar(t *testing.T) {
	tn := tornRobust(t, "Corregeix mean() a calc.py i verifica amb pytest.")
	lot(t, tn, []llm.ToolCall{mkCall("a", "bash", `{"command":"python -m pytest -q"}`)}, "ERROR: exit status 1\nFAILED test_calc.py::test_mean - assert 1.5 == 2\n2 failed, 1 passed")
	lot(t, tn, []llm.ToolCall{mkCall("b", "edit", `{"path":"calc.py","old_string":"x","new_string":"y"}`)}, "edit aplicat a calc.py")
	lot(t, tn, []llm.ToolCall{mkCall("c", "bash", `{"command":"py -3 -m pytest -q 2>&1 | tail -5"}`)}, "...  [100%]\n3 passed in 0.01s")
	if p := tn.Seguent(); p.Ordre != OrdrePasModel {
		t.Fatalf("%v", p.Ordre)
	}
	tn.RepPas("Fet: 3 passed.", nil, nil)
	if teGuia(tn.Hist, GuiaCanviSenseComprovar) {
		t.Fatal("amb el verd de py -3 -m pytest no s'ha de demanar tornar a comprovar")
	}
}

// Mirar una pàgina (screenshot target page) és com llegir-la: sense permís.
// Abans un treballador de l'equip es quedava esperant una aprovació que
// ningú no veia. La pantalla sencera sí que es pregunta.
func TestScreenshotDePaginaNoDemanaPermis(t *testing.T) {
	p := &Policy{}
	for _, mode := range []string{ModeCode, ModeInspect} {
		if d, why := p.Decide(mode, "screenshot", `{"target":"page","path":"web/index.html"}`); d != "allow" {
			t.Fatalf("%s: pàgina = %s (%s)", mode, d, why)
		}
	}
	if d, _ := p.Decide(ModeCode, "screenshot", `{"target":"screen"}`); d != "ask" {
		t.Fatalf("pantalla sencera = %s", d)
	}
}
