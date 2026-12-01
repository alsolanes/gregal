package web

import (
	"testing"
	"time"
)

// Torn 745: la persona aprova una comprovació contra el túnel i, un minut
// després, el vent demana el mateix permís per a la següent.
func TestWindGrantCoversTheSameServerForAWhile(t *testing.T) {
	now := time.Now()
	first := windGrantKey("aleix", "download", `curl -s -o app.apk https://abc.trycloudflare.com/app.apk`)
	again := windGrantKey("aleix", "download", `cd web && curl -sS -o x.zip "https://ABC.trycloudflare.com/x.zip"`)
	other := windGrantKey("aleix", "download", `curl -o x.zip https://e.com/x.zip`)
	if first == "" || first != again {
		t.Fatalf("el mateix servidor ha de tenir la mateixa clau: %q %q", first, again)
	}
	if windGranted(first, now) {
		t.Fatal("sense aprovar, no hi ha permís")
	}
	windGrant(first, now)
	if !windGranted(again, now.Add(time.Minute)) {
		t.Error("la segona baixada del mateix servidor ha de passar")
	}
	if windGranted(other, now.Add(time.Minute)) {
		t.Error("un altre servidor torna a preguntar")
	}
	if windGranted(first, now.Add(windGrantTTL+time.Second)) {
		t.Error("el permís caduca")
	}
	if windGranted(windGrantKey("una-altra", "download", `curl -o a.zip https://abc.trycloudflare.com/a.zip`), now) {
		t.Error("el permís és de qui l'ha donat")
	}
}

func TestWindGrantNeverCoversInstallsDeletesOrSystem(t *testing.T) {
	for _, kind := range []string{"install", "delete", "system", "publish_public", "other"} {
		if k := windGrantKey("aleix", kind, `curl https://e.com/x`); k != "" {
			t.Errorf("%s no s'ha de recordar: %q", kind, k)
		}
	}
	if k := windGrantKey("aleix", "download", `wget x.zip`); k != "" {
		t.Errorf("sense servidor no hi ha clau: %q", k)
	}
}
