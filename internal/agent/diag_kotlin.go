package agent

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// Kotlin properties often share a name with a domain term (e.g. "fun").
// Report assignments and member accesses too. Renaming only the declaration
// can leave a broken initializer or call site. Never rewrite a serialized key.
const kotlinReserved = "as|break|class|continue|do|else|false|for|fun|if|in|interface|is|null|object|package|return|super|this|throw|true|try|typealias|typeof|val|var|when|while"

var (
	kotlinDeclaration = regexp.MustCompile(`\b(?:val|var|fun)\s+(` + kotlinReserved + `)[ \t]*[:=(]`)
	kotlinAssignment  = regexp.MustCompile(`\b(` + kotlinReserved + `)[ \t]*[+*/%-]?=(?:[^=>]|$)`)
	kotlinMember      = regexp.MustCompile(`[\pL\pN_\x60\])>]\??\.[ \t]*(` + kotlinReserved + `)\b`)
)

func diagKotlin(raw []byte) string {
	if len(raw) > 1<<20 {
		return ""
	}
	src := strings.ReplaceAll(string(raw), "\r\n", "\n")
	candidates := make(map[int]int)
	for _, pattern := range []*regexp.Regexp{kotlinDeclaration, kotlinAssignment, kotlinMember} {
		for _, match := range pattern.FindAllStringSubmatchIndex(src, 32) {
			candidates[match[2]] = match[3]
		}
	}
	lexer := lexers.Get("kotlin")
	if len(candidates) == 0 || lexer == nil {
		return ""
	}
	it, err := lexer.Tokenise(nil, src)
	if err != nil {
		return ""
	}
	offset := 0
	var hits []string
	line, prev := 1, 0
	for token := it(); token != chroma.EOF; token = it() {
		end := offset + len(token.Value)
		if wanted, ok := candidates[offset]; ok && end == wanted && kotlinIdentifierToken(token.Type) {
			line += strings.Count(src[prev:offset], "\n")
			prev = offset
			hits = append(hits, fmt.Sprintf("line %d: %q", line, token.Value))
			if len(hits) >= 6 {
				break
			}
		}
		offset = end
	}
	if len(hits) == 0 {
		return ""
	}
	return "Kotlin " + strings.Join(hits, ", ") + " uses a reserved word as an identifier. Use a valid name or backticks consistently in the declaration, named arguments and references. Keep existing serialized keys unchanged."
}

func kotlinIdentifierToken(t chroma.TokenType) bool {
	return t == chroma.NameProperty || t == chroma.NameFunction || t == chroma.Keyword
}
