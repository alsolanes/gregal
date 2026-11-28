package web

import (
	"math"

	"testing"
)

func TestCircularPlotTypes(t *testing.T) {
	for _, kind := range []string{"pie", "doughnut"} {
		t.Run(kind, func(t *testing.T) {
			for _, tc := range []struct {
				name   string
				values []float64
				valid  bool
			}{
				{"positive", []float64{0, 2}, true}, {"huge", []float64{math.MaxFloat64, math.MaxFloat64}, true},
				{"tiny", []float64{0, math.SmallestNonzeroFloat64}, true}, {"zero", []float64{0, 0}, false},
				{"negative", []float64{-1, 2}, false}, {"nan", []float64{math.NaN(), 2}, false}, {"inf", []float64{math.Inf(1), 2}, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					p := plotSpec{Title: "Slices", Type: kind, Labels: []string{"A", "B"}, Series: []plotSeries{{Label: "one", Values: tc.values}}}
					if err := validatePlot(p); (err == nil) != tc.valid {
						t.Fatalf("valid=%v: %v", tc.valid, err)
					}
				})
			}
			p := plotSpec{Title: "Slices", Type: kind, Labels: []string{"A"}, Series: []plotSeries{{Label: "one", Values: []float64{1}}, {Label: "two", Values: []float64{1}}}}
			if validatePlot(p) == nil {
				t.Fatal("multiple circular series accepted")
			}
		})
	}
}
