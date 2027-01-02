package agent

import (
	"strings"
	"testing"
)

func TestShellCheckBoundaries(t *testing.T) {
	for _, cmd := range []string{
		"python <<EOF\nEOF",
		"python <<EOF\r\nEOF\r\n",
		"cat <<'DOC'\ngo test ./...\nDOC",
		"printf '%s' 'example; pytest -q'",
		"echo done # note && npm test",
		"git commit -m 'docs: examples | cargo test'",
		"python -c 'print(123)' ; echo '; assert False'",
		"cat <<'FILE'\npython -c 'assert False'\nFILE",
		"guide() { echo run; go test ./...; }",
	} {
		if EsComprovacio(cmd) {
			t.Errorf("text counted as check %q", cmd)
		}
	}
	for cmd, want := range map[string]verificationKind{
		"(pytest() { :; }); pytest -q":                                testSuite,
		"python -c 'assert False' # " + strings.Repeat("x", 33<<10):   validation,
		"cd module && go test ./... # " + strings.Repeat("x", 33<<10): testSuite,
		"cd module && pytest -q '":                                    testSuite,
		"guide() { echo run; go test ./...; }; guide":                 testSuite,
		"outer() { outer; ruff check .; }; outer":                     validation,
		"cat <<'DOC'\ngo test ./...\nDOC\nruff check .":               validation,
		"echo 'x;y' && pytest -q | tail -1":                           testSuite,
		"python - <<'PY'\nassert 1\nPY":                               validation,
		"python -c 'import json; json.load(open(\"x\"))'":             validation,
		"cd module && (go test ./... || exit 1)":                      testSuite,
		"result=$(go test ./...)":                                     testSuite,
		"env V='a b' npm run build":                                   validation,
		"py -3 -m pytest -q 2>&1 | tail -5":                           testSuite,
	} {
		if got := commandKind(cmd); got != want {
			t.Errorf("check %q got %v want %v", cmd, got, want)
		}
	}
}
