package drassana

import "testing"

func TestEvaluate(t *testing.T) {
	tol := []string{"transcript-ui", "indicators"}
	cases := []struct {
		nom  string
		r    CheckResult
		tol  []string
		vol  bool
		quin int
	}{
		{"verd", CheckResult{Code: 0}, nil, true, 0},
		{"vermell sense llista", CheckResult{Code: 1, Output: "not ok 1 - transcript-ui renders"}, nil, false, 0},
		{"només tolerats (TAP)", CheckResult{Code: 1, Output: "FAIL  node --test  (3.0s)\nnot ok 1 - transcript-ui renders\nnot ok 2 - indicators show\n"}, tol, true, 2},
		{"només tolerats (spec)", CheckResult{Code: 1, Output: "✖ transcript-ui renders (12.5ms)\n✖ failing tests:\n✖ transcript-ui renders (12.5ms)\n"}, tol, true, 1},
		{"un de nou", CheckResult{Code: 1, Output: "not ok 1 - transcript-ui renders\nnot ok 2 - nou test\n"}, tol, false, 0},
		{"go test nou", CheckResult{Code: 1, Output: "--- FAIL: TestNou (0.00s)\nFAIL\tgregal/x\n"}, tol, false, 0},
		{"no compila", CheckResult{Code: 1, Output: "not ok 1 - indicators\n# gregal/x [build failed]\n"}, tol, false, 0},
		{"pas de lint", CheckResult{Code: 1, Output: "FAIL  golangci-lint (new issues)  (2.0s)\nnot ok 1 - indicators\n"}, tol, false, 0},
		{"cap test reconegut", CheckResult{Code: 2, Output: "boom"}, tol, false, 0},
		{"comanda sencera", CheckResult{Command: "npm run flaky", Code: 1}, []string{"npm run flaky"}, true, 1},
	}
	for _, c := range cases {
		ok, quins := Evaluate(c.r, c.tol)
		if ok != c.vol || len(quins) != c.quin {
			t.Errorf("%s: ok=%v quins=%v", c.nom, ok, quins)
		}
	}
}
