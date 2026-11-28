package llm

import (
	"context"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func foServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

const foOK = `{"choices":[{"message":{"content":"hola","tool_calls":[]}}]}`

func TestFailoverPrimariCau(t *testing.T) {
	bad := foServer(t, 500, "error intern")
	defer bad.Close()
	good := foServer(t, 200, foOK)
	defer good.Close()
	c := New()
	prim := Target{BaseURL: bad.URL, Model: "caigut"}
	fb := &Target{BaseURL: good.URL, Model: "reserva"}
	out, _, used, err := c.ChatWithToolsFO(context.Background(), prim, fb, []Message{{Role: "user", Content: "hola"}}, 0, 100, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !used || out != "hola" {
		t.Fatalf("used=%v out=%q", used, out)
	}
}

func TestFailoverNoAmaga400(t *testing.T) {
	bad := foServer(t, 400, "petició malformada")
	defer bad.Close()
	good := foServer(t, 200, foOK)
	defer good.Close()
	c := New()
	prim := Target{BaseURL: bad.URL, Model: "mal-configurat"}
	fb := &Target{BaseURL: good.URL, Model: "reserva"}
	_, _, used, err := c.ChatWithToolsFO(context.Background(), prim, fb, []Message{{Role: "user", Content: "hola"}}, 0, 100, nil, nil)
	if err == nil || used {
		t.Fatalf("el 400 no ha de provar fallback: used=%v err=%v", used, err)
	}
	if !strings.Contains(err.Error(), "400") {
		t.Fatalf("err=%v", err)
	}
}

func TestFailoverTotsDosCauen(t *testing.T) {
	b1 := foServer(t, 500, "a")
	defer b1.Close()
	b2 := foServer(t, 500, "b")
	defer b2.Close()
	c := New()
	_, _, _, err := c.ChatWithToolsFO(context.Background(),
		Target{BaseURL: b1.URL, Model: "u"}, &Target{BaseURL: b2.URL, Model: "dos"},
		[]Message{{Role: "user", Content: "hola"}}, 0, 100, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "dos") {
		t.Fatalf("cal error dels dos: %v", err)
	}
}
