//go:build live

package tools

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLiveBrowserCalendar(t *testing.T) {
	t.Setenv("GREGAL_BROWSER_HEADLESS", "1")
	t.Setenv("GREGAL_BROWSER_PROFILE", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `<!doctype html><title>Prova</title>
 <label>Data de la nit <input type=date id=d value="2031-02-25" min="2031-02-25"></label>
 <input id=t type=time aria-label="Hora"><input id=m type=month aria-label="Mes"><input id=w type=week aria-label="Setmana">
 <input id=dt type=datetime-local aria-label="Moment">
 <input id=c type=date autocomplete="cc-exp" aria-label="Caducitat" >
 <input id=r type=date readonly aria-label="Lectura">
 <input id=s type=date disabled aria-label="Desactivat">
 <input id=p type=date onfocus="this.name='password'">
 <input id=undo type=date onchange="this.value=''">
 <input id=redirect type=date onfocus="document.querySelector('#other').focus()">
 <input id=other type=text>
 <output id=count></output>
 <script>
 window.events=[];
 for(const a of ["input","change"])document.addEventListener(a,event=>{
 events.push(a+"="+event.target.value);
 document.querySelector('#count').textContent=events.join(" ");
 })
 </script>`)
	}))
	defer srv.Close()
	defer CloseBrowser()
	const scope = "calendar-native"
	page, _, err := BrowserActionFor(t.Context(), scope, "open", map[string]any{"action": "open", "url": srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	b := sessionBrowser(scope)
	date := refOf(t, page, `Date "Data de la nit"`)
	if strings.Contains(page, "spinbutton") || strings.Contains(page, "- button") {
		t.Error("exposed localized picker parts instead of whole control")
	}
	r, ok := b.refNode(date)
	if !ok {
		t.Fatal("missing date ref")
	}
	if _, err := b.TypeRef(r, "2032-02-29", true, false); err != nil {
		t.Fatal(err)
	}
	read := func(expr, val string) {
		t.Helper()
		if got, err := b.evalString(expr); err != nil || got != val {
			t.Errorf("%s got %q want %q err %v", expr, got, val, err)
		}
	}
	read("document.querySelector('#d').value", "2032-02-29")
	read("events.join(',')", "input=2032-02-29,change=2032-02-29")
	if _, err = b.Type("#d", "2031-02-29", false); err == nil {
		t.Error("nonleap")
	}
	read("document.querySelector('#d').value", "2032-02-29")
	if _, err = b.Type("#d", "2031-02-24", false); err != nil {
		t.Error(err)
	}
	read("String(document.querySelector('#d').validity.rangeUnderflow)", "true")
	checkCalendarInputs(t, b, read)
}

func checkCalendarInputs(t *testing.T, b *Browser, read func(string, string)) {
	t.Helper()
	var err error
	for _, x := range [][2]string{{"d", ""}, {"t", "15:01"}, {"m", "2031-02"}, {"w", "2031-W09"}, {"dt", "2031-02-24T09:32"}} {
		if _, err = b.Type("#"+x[0], x[1], false); err != nil {
			t.Error(x, err)
		}
		read("document.querySelector('#"+x[0]+"').value", x[1])
	}
	if _, err = b.typeSelector("#d", "2032-01-01", false, false); err == nil {
		t.Error("append")
	}
	for _, target := range []string{"#undo", "#r", "#s", "#c", "#p", "#redirect"} {
		_, err = b.Type(target, "2031-02-25", false)
		if err == nil || (target == "#c" || target == "#p") && !errors.Is(err, ErrCredentialField) {
			t.Errorf("accepted %q %v", target, err)
		}
		read("document.querySelector('"+target+"').value", "")
	}
	read("document.querySelector('#other').value", "")
}
