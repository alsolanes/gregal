package web

import (
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

const conversionTable = `<html><body><h1>Test</h1><table>
<tr><th>Origen</th><th>Visites</th><th>Reserves</th><th>Despesa €</th></tr>
<tr><td>Directe</td><td>1200</td><td>36</td><td>72</td></tr>
<tr><td>Cercadors</td><td>500</td><td>40</td><td>120</td></tr>
<tr><td>Cartells</td><td>300</td><td>0</td><td>45</td></tr>
</table></body></html>`

func TestWindMetricEvidenceIsExactAndTemporary(t *testing.T) {
	h := []llm.Message{
		{Role: "user", Content: "Analitza les dades" + windTurnTag(time.Now(), "Analitza les dades")},
		{Role: "tool", Content: conversionTable},
	}
	out, sheet := windMetricEvidence(h)
	if sheet == nil || h[1].Content != conversionTable || out[0].Content != h[0].Content {
		t.Fatal("absent or modified source")
	}
	for _, want := range []string{"rate(%)=8.00 cost/action(€)=3.00", "rate(%)=0.00 cost/action(€)=N/A", "visits=2000 actions=76 spend(€)=237.00 rate(%)=3.80 cost/action(€)=3.12"} {
		if !strings.Contains(out[1].Content, want) {
			t.Errorf("missing %q in %s", want, out[1].Content)
		}
	}
	for _, other := range [][]llm.Message{h[1:], append(h, h[1]), append(h, llm.Message{Role: "user", Content: "Parlem d'una altra cosa"})} {
		if _, s := windMetricEvidence(other); s != nil {
			t.Error("applied to ambiguous input")
		}
	}
}

func TestWindMetricsConservativeParsing(t *testing.T) {
	raw := "| Spend (£) | Bookings | Channel | Visits |\n|---|---|---|---|\n| 2,05 | 2 | Weekend | 3 |\n| 0.50 | 0 | Offers | 0 |"
	sheet, proof := windMetricTable(raw)
	if sheet == nil || sheet.rows["weekend"].cost() != "1.03" || sheet.rows["offers"].rate() != "N/A" || !strings.Contains(proof, "rate(%)=66.67") {
		t.Fatalf("%v %q", sheet, proof)
	}
	for _, pair := range [][2]string{{"2,05", "2.050"}, {"2,05", "2.05€"}, {"Offers", "Weekend"}, {"Offers", "Total"}, {"Visits", "Years"}, {"2,05", "2.05 | Other"}, {"0.50", "-5"}, {"£", ""}, {"0.50", "50%"}} {
		if s, _ := windMetricTable(strings.ReplaceAll(raw, pair[0], pair[1])); s != nil {
			t.Errorf("accepted ambiguous table after %v", pair)
		}
	}
}

func TestWindMetricsLiveAndFinalUnitsMatch(t *testing.T) {
	sheet, _ := windMetricTable(conversionTable)
	if sheet == nil {
		t.Fatal("no table")
	}
	head := "Una prova.\n| Canal | Cost per reserva |\n|---|---|\n"
	row := "| Cercadors | 3,00 % → **3,00 €** |"
	input := head + row
	render := func(raw string, n int) string {
		var out strings.Builder
		s := windMetricStream{sheet: sheet, send: func(p string) { out.WriteString(p) }}
		for len(raw) > 0 {
			step := min(len(raw), n)
			s.write(raw[:step])
			raw = raw[step:]
		}
		s.flush(false)
		return out.String()
	}
	for n := 1; n <= len(input); n++ {
		if got := render(input, n); got != head+"| Cercadors | **3,00 €** |" {
			t.Errorf("chunk %d %q", n, got)
		}
		for _, other := range []string{
			strings.Replace(input, "Cercadors", "Directe", 1), strings.Replace(input, "Cercadors", "Cartells", 1),
			strings.Replace(input, "3,00 %", "4,00 %", 1), strings.Replace(input, "€", "£", 1),
			strings.Replace(input, "Cost per reserva", "Comparativa", 1), "```md\n" + input + "\n```", "~~~~\n" + input + "\n~~~~", row,
		} {
			if got := render(other, n); got != other {
				t.Errorf("changed %q", other)
			}
		}
	}
}

func TestWindMetricsStreamProseWithoutWaiting(t *testing.T) {
	sheet, _ := windMetricTable(conversionTable)
	var out strings.Builder
	s := windMetricStream{sheet: sheet, send: func(p string) { out.WriteString(p) }}
	s.write("Això")
	s.write(" és text.")
	if out.String() != "Això és text." {
		t.Fatal("buffered normal text")
	}
	s.write("\n| " + strings.Repeat("x", 2048))
	if !strings.HasSuffix(out.String(), "xxx") {
		t.Fatal("buffered oversized line")
	}
	for _, invalid := range []string{
		strings.Replace(conversionTable, "<th>", "<th colspan=\"2\">", 1),
		conversionTable + conversionTable,
		"|Channel|Visits|Orders|Cost $|\n|-|-|-|-|\n|A|1|1|1|\n|B|2|2|2",
	} {
		if m, _ := windMetricTable(invalid); m != nil {
			t.Error("accepted a partial or ambiguous source")
		}
	}
}
