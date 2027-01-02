package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"gregal/internal/llm"
	"gregal/internal/pdfdoc"
)

func TestReadOnlyRequestIdentity(t *testing.T) {
	for name := range readOnlyParallel {
		if name == "web_fetch" || name == "web_search" {
			continue
		} // compare their effective defaults separately
		t.Run(name, func(t *testing.T) {
			var d DoomTracker
			for i := 0; i < 8; i++ {
				if d.Note(DoomSig(name, fmt.Sprintf(`{"target":900719925474099%d,"filter":"a"}`, i))) {
					t.Fatalf("blocked distinct target %d", i)
				}
			}
			if d.Note(DoomSig(name, `{ "filter": "a", "target": 9007199254740997 }`)) || !d.Note(DoomSig(name, `{"target":9007199254740997,"filter":"a"}`)) {
				t.Fatal("key order must not evade the third-call stop")
			}
		})
	}
}

func TestSequentialDocumentReads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.pdf")
	pages := []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot"}
	if err := pdfdoc.Create(context.Background(), path, pdfdoc.CreateOpts{Content: strings.Join(pages, "\n\\pagebreak\n")}); err != nil {
		t.Fatal(err)
	}
	call := func(n int) llm.ToolCall {
		id := fmt.Sprint(n)
		args, _ := json.Marshal(map[string]string{"path": path, "pages": id})
		return cridaProva(id, "pdf_read", string(args))
	}
	read := func(t *testing.T, n int, name, args string) string {
		t.Helper()
		out, _, err := Exec(name, args)
		if err != nil || !strings.Contains(out, pages[n-1]) {
			t.Fatalf("page %d: %q, %v", n, out, err)
		}
		return out
	}
	t.Run("Codi", func(t *testing.T) {
		tn := tornProva(ModeCode, 12)
		tn.Seguent()
		for i := range pages {
			c := call(i + 1)
			tn.RepPas("", []llm.ToolCall{c}, nil)
			p := tn.Seguent()
			if p.Ordre != OrdreExecuta || len(p.Calls) != 1 {
				t.Fatalf("page %d: expected execution, got %v", i+1, p.Ordre)
			}
			f := p.Calls[0].Function
			tn.RepExecucions([]Execucio{{Call: c, Sortida: read(t, i+1, f.Name, f.Arguments)}})
			tn.Seguent()
		}
	})
	t.Run("Vents", func(t *testing.T) {
		l, _, _ := robustLoop(12, func(n int, _ []llm.Message) (string, []llm.ToolCall, error) {
			if n > len(pages) {
				return "done", nil, nil
			}
			return "", []llm.ToolCall{call(n)}, nil
		})
		count := 0
		l.RunTool = func(_ context.Context, name, args string) (string, []string, error) {
			count++
			return read(t, count, name, args), nil, nil
		}
		out, _, err := l.Run(context.Background(), "read report")
		if count != len(pages) || out != "done" || err != nil || l.Parcial {
			t.Fatalf("read %d pages, out=%q err=%v partial=%v", count, out, err, l.Parcial)
		}
	})
}
