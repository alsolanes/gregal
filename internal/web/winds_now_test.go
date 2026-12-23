package web

import (
	"strings"
	"testing"
	"time"
)

// El prompt del sistema no pot dependre de l'hora: va abans de tot
// l'historial, i qualsevol canvi hi feia tornar a processar la conversa
// sencera. La data i l'hora exactes van a l'etiqueta del missatge.
func TestWindNowBriefHasNoClockAndTagHasDateAndTime(t *testing.T) {
	if strings.ContainsAny(windNowBrief(), "0123456789") {
		t.Fatalf("el sistema porta una data o una hora: %q", windNowBrief())
	}
	tag := windClockTag(time.Date(2026, 11, 17, 11, 45, 0, 0, time.UTC))
	for _, want := range []string{"12:45", "17 November 2026", "Tuesday"} {
		if !strings.Contains(tag, want) {
			t.Fatalf("l'etiqueta del missatge ha de portar %q: %q", want, tag)
		}
	}
}

func TestWindTurnTagOnlyUsesClockAndLanguage(t *testing.T) {
	at := time.Date(2026, 12, 14, 11, 45, 0, 0, time.UTC)
	for _, q := range []string{"Analitza les dades de la web", "en equip", "Calcula 3 euros", "Digues només el CSV", "Mostra una foto", "llista de compra", "Canvia index.html", "Idescat", "Explica en tres passos"} {
		got := windTurnTag(at, q)
		base := windClockTag(at)
		if got != base && got != strings.TrimSuffix(base, "]")+" · reply in Catalan]" && got != strings.TrimSuffix(base, "]")+" · reply in Spanish]" && got != strings.TrimSuffix(base, "]")+" · reply in English]" {
			t.Errorf("%s: %s", q, got)
		}
		if got != windTurnTag(at, q) {
			t.Error("unstable turn metadata")
		}
	}
}

// L'idioma va a l'etiqueta de cada missatge i es refà del text: el mateix
// missatge dona sempre la mateixa etiqueta, i un «ok» massa curt no en porta.
func TestWindTurnTagCarriesTheReplyLanguage(t *testing.T) {
	at := time.Date(2026, 11, 17, 11, 45, 0, 0, time.UTC)
	ca := windTurnTag(at, "Què em recomanes per sopar aquesta nit amb els nens?")
	if !strings.Contains(ca, "reply in Catalan]") {
		t.Fatalf("etiqueta sense idioma: %q", ca)
	}
	if again := windTurnTag(at, "Què em recomanes per sopar aquesta nit amb els nens?"); again != ca {
		t.Fatalf("la mateixa entrada ha de donar la mateixa etiqueta:\n%q\n%q", ca, again)
	}
	if short := windTurnTag(at, "ok"); strings.Contains(short, "reply in") || !strings.Contains(short, "12:45") {
		t.Fatalf("un missatge curt porta l'hora i cap idioma: %q", short)
	}
}

// L'hora que el model llegeix a [time now] i l'hora en què s'entén un
// recordatori «a les 09:00» són la mateixa zona, sigui quina sigui la del
// servidor: si no, en un servidor en UTC el recordatori sona una o dues hores
// tard.
func TestReminderTimeUsesTheClockTagZone(t *testing.T) {
	now := time.Date(2026, 7, 1, 6, 0, 0, 0, time.UTC) // 08:00 a l'etiqueta
	if tag := windClockTag(now); !strings.Contains(tag, "08:00") {
		t.Fatalf("etiqueta inesperada: %s", tag)
	}
	at, err := parseRemindAt("09:00", now.In(windZone()))
	if err != nil {
		t.Fatal(err)
	}
	if got := at.Sub(now); got != time.Hour {
		t.Fatalf("«09:00» amb l'etiqueta a les 08:00 ha de ser d'aquí a una hora, no %s", got)
	}
}
