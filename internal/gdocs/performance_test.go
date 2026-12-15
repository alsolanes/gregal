package gdocs

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func benchmarkGrid(formulas bool) Doc {
	b := Block{ID: "tab", Name: "Dades", Cells: map[string]string{}}
	for r := 1; r <= 1000; r++ {
		for _, c := range "ABCDEFGHIJ" {
			b.Cells[fmt.Sprintf("%c%d", c, r)] = fmt.Sprint(r)
		}
		if formulas {
			b.Cells[fmt.Sprintf("K%d", r)] = fmt.Sprintf("=A%d+B%d", r, r)
		}
	}
	return Doc{Kind: KindSheet, ID: "book", Blocks: []Block{b}}
}
func BenchmarkLiveSheets(b *testing.B) {
	for _, formulas := range []bool{false, true} {
		b.Run(fmt.Sprintf("rows-1000-formulas-%t", formulas), func(b *testing.B) {
			d := benchmarkGrid(formulas)
			b.ReportAllocs()
			for b.Loop() {
				if e := calc(&d); e != nil {
					b.Fatal(e)
				}
				if formulas && d.Blocks[0].Values["K1000"] != "2000" {
					b.Fatalf("calculation: %q", d.Blocks[0].Values["K1000"])
				}
			}
		})
	}
}
func BenchmarkDocLibrary(b *testing.B) {
	dir := b.TempDir()
	st := &Store{Dir: dir, Root: dir}
	data := strings.Repeat("Una secció de l'informe. ", 4000)
	for i := range 40 {
		now := time.Now()
		if e := st.write(Doc{Kind: KindDoc, ID: fmt.Sprint("file", i), Title: "Proposta", Version: 1, Updated: now, Created: now, Blocks: []Block{{ID: "a", MD: data}}}); e != nil {
			b.Fatal(e)
		}
	}
	b.Run("complete-files", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, e := st.List(); e != nil {
				b.Fatal(e)
			}
		}
	})
	b.Run("metadata", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, e := st.Summaries(); e != nil {
				b.Fatal(e)
			}
		}
	})
}
