package agent

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// A common Android build error in animation and simulation loops is
// bounding a Double calculation with Float literals. Only consider
// straight-line, single-line arithmetic in a function, with a known
// Double operand. This is a question for the author, not type checking.
const ktNumberName = `[A-Za-z_][A-Za-z0-9_]*`
const ktFloatBound = `[+-]?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)[Ff]`

var (
	ktFloatClamp   = regexp.MustCompile(`\.coerceIn\s*\(\s*` + ktFloatBound + `\s*,\s*` + ktFloatBound + `\s*\)`)
	ktDoubleArg    = regexp.MustCompile(`\b(` + ktNumberName + `)\s*:\s*Double\s*[,)]`)
	ktCalculation  = regexp.MustCompile(`^\s*(?:(?:val|var)\s+)?(` + ktNumberName + `)(?:\s*:\s*Double)?\s*=\s*\(?\s*([a-zA-Z0-9_ .+*/%-]+?)\s*\)?\s*$`)
	ktArithmeticOp = regexp.MustCompile(`[+*/%-]`)
	ktDecimal      = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)
)

func kotlinBoundsHint(raw []byte, changes []string) string {
	if len(raw) > 128<<10 || len(changes) == 0 || !bytes.Contains(raw, []byte(".coerceIn")) {
		return ""
	}
	src := strings.ReplaceAll(string(raw), "\r\n", "\n")
	spans := changedFragments([]byte(src), changes, "coerceIn")
	if len(spans) == 0 || !ktFloatClamp.MatchString(src) {
		return ""
	}
	clean := ktNumericCode(src)
	var scope map[string]bool
	offset, lineNo := 0, 0
	for line := range strings.SplitSeq(clean, "\n") {
		start := offset
		offset += len(line) + 1
		lineNo++
		scope = ktNumericScope(line, scope)
		if scope == nil {
			continue
		}
		clamp := ktFloatClamp.FindStringIndex(line)
		if clamp == nil {
			if strings.HasPrefix(strings.TrimSpace(line), "val ") {
				if def := ktCalculation.FindStringSubmatch(line); def != nil {
					scope[def[1]] = ktHasDouble(def[2], scope)
				}
			}
			continue
		}
		def := ktCalculation.FindStringSubmatch(line[:clamp[0]])
		if def != nil && ktHasDouble(def[2], scope) && withinEdit(spans, start+clamp[0], start+clamp[1]) {
			return fmt.Sprintf("Kotlin line %d: check numeric types. A Double operand appears to reach coerceIn with Float bounds. Keep calculations and bounds in the same type. Convert at the boundary if needed, then compile and test the change.", lineNo)
		}
	}
	return ""
}

func withinEdit(spans [][2]int, from, to int) bool {
	for _, s := range spans {
		if from >= s[0] && to <= s[1] {
			return true
		}
	}
	return false
}

// Forget local facts at block boundaries. Do not follow arbitrary
// calls, casts, qualified names or member reads across scopes.
func ktNumericScope(line string, known map[string]bool) map[string]bool {
	if strings.ContainsAny(line, "{}") {
		if !strings.HasSuffix(strings.TrimSpace(line), "{") || !strings.Contains(line, "fun ") {
			return nil
		}
		known = map[string]bool{}
		for _, m := range ktDoubleArg.FindAllStringSubmatch(line, 8) {
			known[m[1]] = true
		}
	}
	return known
}

func ktHasDouble(expr string, known map[string]bool) bool {
	for _, term := range ktArithmeticOp.Split(expr, 32) {
		n := strings.TrimSpace(term)
		if known[n] || ktDecimal.MatchString(n) {
			return true
		}
	}
	return false
}

// Retain exact byte offsets but never match syntax inside comments
// or string literals. Leave a non-code marker so a masked span cannot
// accidentally join adjacent operands.
func ktNumericCode(src string) string {
	lexer := lexers.Get("kotlin")
	if lexer == nil {
		return ""
	}
	it, err := lexer.Tokenise(nil, src)
	if err != nil {
		return ""
	}
	code := []byte(src)
	i := 0
	for t := it(); t != chroma.EOF; t = it() {
		end := i + len(t.Value)
		if end > len(src) || src[i:end] != t.Value {
			return ""
		}
		if t.Type.InCategory(chroma.Comment) || t.Type.InSubCategory(chroma.LiteralString) {
			for j := i; j < end; j++ {
				if code[j] != '\n' {
					code[j] = '#'
				}
			}
		}
		i = end
	}
	if i != len(src) {
		return ""
	}
	return string(code)
}
