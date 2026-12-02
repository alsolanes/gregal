package drassana

import (
	"regexp"
	"strings"
)

// CheckResult és el resultat d'una comprovació.
type CheckResult struct {
	Command string `json:"command"`
	Code    int    `json:"code"`
	Output  string `json:"output,omitempty"`
}

// Els vermells que ja hi eren abans (a la base) només es toleren si la
// persona els ha posat a la llista `tolerate`. La regla és conservadora a
// posta: una comprovació vermella passa només si totes les fallades que
// s'hi reconeixen són tests de la llista i no hi ha res més que falli
// (compilació, format, lint, un pànic). Si no s'hi reconeix cap test, no
// es tolera: millor aturar-se que fusionar una regressió amagada.
var (
	reFallades = []*regexp.Regexp{
		regexp.MustCompile(`(?m)^\s*--- FAIL: (\S+)`),                        // go test
		regexp.MustCompile(`(?m)^\s*not ok \d+ - (.+?)\s*$`),                 // node --test (TAP)
		regexp.MustCompile(`(?m)^\s*✖ (.+?)(?: \([\d.]+m?s\))?\s*$`),         // node --test (spec)
		regexp.MustCompile(`(?m)^FAILED (\S+)`),                              // pytest
		regexp.MustCompile(`(?m)^(?:FAIL|ERROR): (\S+(?: \([\w.]+\))?)\s*$`), // unittest
	}
	// Línies de pas de scripts/check.py: «FAIL  go test  (3.1s)».
	rePasFallat  = regexp.MustCompile(`(?m)^FAIL  (.+?)  \(`)
	marquesDures = []string{
		"[build failed]", "[setup failed]", "panic:", "not gofmt-formatted",
		"syntaxerror", "cannot find module", "undefined:", "compilation failed",
	}
)

// FailedTests torna els noms dels tests que fallen a la sortida.
func FailedTests(output string) []string {
	seen := map[string]bool{}
	var out []string
	for _, re := range reFallades {
		for _, m := range re.FindAllStringSubmatch(output, -1) {
			n := strings.TrimSpace(m[1])
			// La línia resum de node spec («✖ failing tests:») no és un test.
			if n == "" || strings.HasSuffix(n, ":") || seen[n] {
				continue
			}
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// Evaluate diu si una comprovació deixa continuar i, si és per tolerància,
// quines fallades s'han tolerat.
func Evaluate(r CheckResult, tolerate []string) (ok bool, tolerated []string) {
	if r.Code == 0 {
		return true, nil
	}
	for _, t := range tolerate {
		if strings.TrimSpace(t) != "" && strings.TrimSpace(t) == strings.TrimSpace(r.Command) {
			return true, []string{r.Command}
		}
	}
	if len(tolerate) == 0 {
		return false, nil
	}
	low := strings.ToLower(r.Output)
	for _, m := range marquesDures {
		if strings.Contains(low, m) {
			return false, nil
		}
	}
	for _, m := range rePasFallat.FindAllStringSubmatch(r.Output, -1) {
		if !strings.Contains(strings.ToLower(m[1]), "test") {
			return false, nil // falla un pas que no és de tests (vet, lint, guard)
		}
	}
	fails := FailedTests(r.Output)
	if len(fails) == 0 {
		return false, nil
	}
	for _, f := range fails {
		if !toleratedName(f, tolerate) {
			return false, nil
		}
	}
	return true, fails
}

func toleratedName(name string, tolerate []string) bool {
	for _, t := range tolerate {
		t = strings.TrimSpace(t)
		if t != "" && (name == t || strings.Contains(name, t)) {
			return true
		}
	}
	return false
}
