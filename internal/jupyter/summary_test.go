package jupyter

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestOutputsSummary(t *testing.T) {
	png := base64.StdEncoding.EncodeToString([]byte("\x89PNG fake"))
	outs := []json.RawMessage{
		json.RawMessage(`{"output_type":"stream","name":"stdout","text":["epoch 1\r","epoch 2\r","epoch 3\n"]}`),
		json.RawMessage(`{"output_type":"execute_result","execution_count":2,"data":{"text/plain":["   a  b\n","0  1  2"],"text/html":["<table>…</table>"]},"metadata":{}}`),
		json.RawMessage(`{"output_type":"display_data","data":{"image/png":"` + png[:4] + `\n` + png[4:] + `","text/plain":["<Figure>"]},"metadata":{}}`),
		json.RawMessage(`{"output_type":"error","ename":"KeyError","evalue":"'x'","traceback":["\u001b[0;31mKeyError\u001b[0m: 'x'"]}`),
	}
	text, imgs := OutputsSummary("c2", outs)
	for _, want := range []string{"epoch 3", "0  1  2", "[figure image/png attached]", "[error] KeyError: 'x'"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	for _, bad := range []string{"epoch 1", "<table>", "\x1b[", "<Figure>"} {
		if strings.Contains(text, bad) {
			t.Fatalf("should not show %q:\n%s", bad, text)
		}
	}
	if len(imgs) != 1 || imgs[0].Cell != "c2" {
		t.Fatalf("images = %+v", imgs)
	}
	raw, err := imgs[0].Bytes()
	if err != nil || string(raw) != "\x89PNG fake" {
		t.Fatalf("image bytes: %q %v", raw, err)
	}
}

func TestLongStreamKeepsTheEnd(t *testing.T) {
	long := strings.Repeat("línia de log\n", 2000) + "FINAL"
	raw, _ := json.Marshal(map[string]any{"output_type": "stream", "name": "stdout", "text": long})
	text, _ := OutputsSummary("c1", []json.RawMessage{raw})
	if !strings.Contains(text, "FINAL") || !strings.Contains(text, "earlier chars cut") || len(text) > maxStreamChars+200 {
		t.Fatalf("len %d:\n%.300s", len(text), text)
	}
}

func TestSummaryLimitsImages(t *testing.T) {
	nb := New()
	for i := 0; i < MaxImages+3; i++ {
		c, _ := nb.Insert("", CellCode, "plot()")
		c.Outputs = []json.RawMessage{json.RawMessage(`{"output_type":"display_data","data":{"image/png":"AAAA"},"metadata":{}}`)}
	}
	text, imgs := Summary(nb)
	if len(imgs) != MaxImages {
		t.Fatalf("images = %d", len(imgs))
	}
	if imgs[len(imgs)-1].Cell != nb.Cells[len(nb.Cells)-1].ID {
		t.Fatal("keep the latest figures")
	}
	if !strings.Contains(text, "(not run)") {
		t.Fatalf("summary:\n%s", text)
	}
}
