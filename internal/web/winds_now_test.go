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

func TestWindTurnTagAnalyticGuidanceIsScopedAndStable(t *testing.T) {
	at := time.Date(2026, 12, 14, 11, 45, 0, 0, time.UTC)
	for _, msg := range []string{"Analitza les dades de la web", "Compara la taxa de conversió", "Analyze this CSV", "Calcula el porcentaje a partir de la tabla"} {
		tag := windTurnTag(at, msg)
		if !strings.Contains(tag, "No arbitrary percentages") || tag != windTurnTag(at, msg) {
			t.Errorf("%s: %s", msg, tag)
		}
	}
	for _, msg := range []string{"Crea una taula", "Compara els dos textos", "Analitza un poema", "Comparteix aquesta taula", "Compartir los datos"} {
		if strings.Contains(windTurnTag(at, msg), "analysis:") {
			t.Errorf("extra advice: %s", msg)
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
