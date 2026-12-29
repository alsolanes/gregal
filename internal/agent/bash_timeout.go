package agent

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"gregal/internal/tools"
)

// MaxBashTimeout és el màxim que una crida a bash pot esperar. Abans bash
// tallava sempre als 2 minuts (tools.DefaultTimeout): una primera compilació
// de Rust, Gradle o un npm install gran no hi cabia, es tallava a mitges i el
// model la tornava a llançar a trossos de dos minuts. Com Claude Code: dos
// minuts per defecte i fins a deu si la crida ho demana.
const MaxBashTimeout = 10 * time.Minute

// searchTimeout és el d'una cerca recursiva que no demana temps: tres
// grep/find sobre un repositori ple de worktrees es van menjar dos minuts
// cadascun sense tornar res (variable perquè els tests no l'esperin sencer).
var searchTimeout = 15 * time.Second

// BashTimeout llegeix el paràmetre timeout d'una crida a bash (segons, com a
// número o com a text: els models no sempre respecten el tipus). Sense, o amb
// un valor que no s'entén, el de sempre; mai més de MaxBashTimeout.
func BashTimeout(raw json.RawMessage) time.Duration {
	s := strings.Trim(strings.TrimSpace(string(raw)), `"`)
	if s == "" || s == "null" {
		return tools.DefaultTimeout
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f <= 0 {
		return tools.DefaultTimeout
	}
	d := time.Duration(f * float64(time.Second))
	if d > MaxBashTimeout {
		return MaxBashTimeout
	}
	if d < time.Second {
		return time.Second
	}
	return d
}
