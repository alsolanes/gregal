package web

import (
	"context"
	"strings"
	"testing"
	"time"

	"gregal/internal/jobs"
	"gregal/internal/runs"
)

func TestWindUpdateLead(t *testing.T) {
	for in, want := range map[string]string{
		"No és important, però el concert comença a les 20 h.": "El concert comença a les 20 h.",
		"No es important... obren la carretera.":               "Obren la carretera.",
		"Res, avui hi ha vaga.":                                "Avui hi ha vaga.",
		"Res: el preu és de 48 € [font](https://example.org).": "El preu és de 48 € [font](https://example.org).",
		"Res de nou: el servei continua aturat.":               "El servei continua aturat.",
		"Res, no hi ha novetats.":                              "",
		"**(res)**":                                            "",
		"Nothing new, but the deadline is tomorrow.":           "The deadline is tomorrow.",
		"Res no indica una avaria.":                            "Res no indica una avaria.",
		"Res de cancel·lar el servei.":                         "Res de cancel·lar el servei.",
		"No hi ha novetats sobre el vol.":                      "No hi ha novetats sobre el vol.",
		"No és important que hi vagis.":                        "No és important que hi vagis.",
	} {
		if got := windUpdateText(in); got != want {
			t.Errorf("%q gives %q, want %q", in, got, want)
		}
	}
}

func TestWindUpdateDelivery(t *testing.T) {
	t.Setenv("GREGAL_DATA_DIR", t.TempDir())
	s := remindTestServer(t)
	w, _ := s.winds.ByID("xaloc")
	job := jobs.Job{ID: WindJobID(w.ID), Name: "Trens", Wind: w.ID}
	stubHeartbeat(t, "Res de nou.\nNEXT: 2030-01-02T10:00:00Z")
	run, err := s.executeWindHeartbeat(context.Background(), job, runs.Run{}, w)
	if err != nil || run.Output != "" || len(loadNovetats(s)) != 0 {
		t.Fatalf("unexpected notification for a quiet watch: %+v %v", run, err)
	}
	res := datedWatchResult("Res: el tren surt a les 18 h.\nMoll 2.", time.Now().Format(time.DateOnly))
	windHeartbeatLoop = func(*Server, context.Context, string) (exploracio, error) { return res, nil }
	run, err = s.executeWindHeartbeat(context.Background(), job, runs.Run{}, w)
	ns := loadNovetats(s)
	if err != nil || run.Output != "Xaloc: "+strings.Replace(res.text, "Res: el", "El", 1) || len(ns) != 1 || ns[0].Text != "El tren surt a les 18 h." {
		t.Fatalf("run %+v, notices %+v, error %v", run, ns, err)
	}
	if got := s.windRoutineText(job, "Res de nou."); !strings.HasPrefix(got, "Trens · ") {
		t.Fatalf("missing periodic report: %q", got)
	}
	job.Prompt = "Si no hi ha canvis, respon (res)"
	if got := s.windRoutineText(job, "Res de nou."); got != "" {
		t.Fatalf("change-only watch: %q", got)
	}
}

// Una vigilància sense novetats respon «(res)», però sovint amb una frase
// davant: el text sencer, amb el «(res)» literal, entrava a qualsevol
// conversa oberta del vent.
func TestJobOutputSilentWithTrailingMarker(t *testing.T) {
	for _, out := range []string{
		"(res)",
		"  (res).  ",
		"He mirat les novetats del model i no n'hi ha cap de nova.\n(res)",
		"Avui no hi ha res que valgui la pena. (res)",
		"",
	} {
		if !jobOutputSilent(out) {
			t.Errorf("hauria de ser silenci: %q", out)
		}
	}
	for _, out := range []string{
		"Ha sortit la versió 4 del model: [notes](https://example.org/notes).",
		"El preu ha baixat a 329 € (res de nou a la resta de botigues, però aquesta sí).",
	} {
		if jobOutputSilent(out) {
			t.Errorf("no és silenci: %q", out)
		}
	}
}
