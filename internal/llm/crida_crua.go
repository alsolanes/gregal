package llm

import "strings"

// marcaCrida és el token amb què Mistral comença una crida d'eina. Quan el
// límit de sortida talla la crida, llama.cpp no la pot interpretar i l'envia
// crua com a text: [TOOL_CALLS]write[ARGS]{"path": …
const marcaCrida = "[TOOL_CALLS]"

// cridesCrues separa del text d'una resposta tallada les crides que hi han
// quedat crues. Preses per text, es demanava al model que continués on era i
// el fitxer es quedava sense el principi.
func cridesCrues(text string, calls []ToolCall) (string, []ToolCall) {
	net, crues, hiEs := strings.Cut(text, marcaCrida)
	if !hiEs || len(calls) > 0 {
		return text, calls
	}
	for _, c := range strings.Split(crues, marcaCrida) {
		nom, args, _ := strings.Cut(c, "[ARGS]")
		tc := ToolCall{ID: idSintetic("mistral"), Type: "function"}
		tc.Function.Name, tc.Function.Arguments = strings.TrimSpace(nom), args
		calls = append(calls, tc)
	}
	return strings.TrimSpace(net), calls
}

// senseCridaCrua deixa passar el text fins que comença una crida crua.
func senseCridaCrua(onToken func(string)) func(string) {
	if onToken == nil {
		return nil
	}
	tallat := false
	return func(s string) {
		if tallat {
			return
		}
		s, _, tallat = strings.Cut(s, marcaCrida)
		if s != "" {
			onToken(s)
		}
	}
}
