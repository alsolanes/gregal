package tools

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// finestresFalses fa veure que hi ha finestres: cada crida torna la llista
// següent de passos (l'última es repeteix), i la captura anota quina ha fet.
func finestresFalses(t *testing.T, passos ...[]string) *string {
	t.Helper()
	antLlista, antCaptura, antPausa := llistaFinestres, capturaFinestra, pausaFinestres
	t.Cleanup(func() { llistaFinestres, capturaFinestra, pausaFinestres = antLlista, antCaptura, antPausa })
	pausaFinestres = time.Millisecond
	i := 0
	llistaFinestres = func(context.Context, string) ([]string, error) {
		p := passos[min(i, len(passos)-1)]
		i++
		return p, nil
	}
	capturada := ""
	capturaFinestra = func(_ context.Context, _, id string) (string, error) {
		capturada = id
		return "captura-" + id + ".png", nil
	}
	return &capturada
}

func TestShotNewWindowEsperaLaFinestraNova(t *testing.T) {
	// La 11 ja hi era (una instància vella): s'espera la 22, que surt al
	// tercer cop.
	capturada := finestresFalses(t, []string{"11"}, []string{"11"}, []string{"11", "22"})
	path, err := ShotNewWindow(context.Background(), "IDE", []string{"11"}, time.Second, 0, func() bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	if *capturada != "22" || path != "captura-22.png" {
		t.Fatalf("ha de capturar la finestra nova: %q %q", *capturada, path)
	}
}

func TestShotNewWindowDiuQueElProcesHaPetat(t *testing.T) {
	capturada := finestresFalses(t, []string{"11"})
	_, err := ShotNewWindow(context.Background(), "IDE", []string{"11"}, time.Minute, 0, func() bool { return false })
	if !errors.Is(err, ErrAppTancada) {
		t.Fatalf("volia ErrAppTancada, tinc %v", err)
	}
	if *capturada != "" {
		t.Fatal("no ha de capturar la instància vella")
	}
}

func TestShotNewWindowNoEsperaPerSempre(t *testing.T) {
	finestresFalses(t, nil)
	inici := time.Now()
	_, err := ShotNewWindow(context.Background(), "IDE", nil, 20*time.Millisecond, 0, func() bool { return true })
	if err == nil || !strings.Contains(err.Error(), "cap finestra nova") {
		t.Fatalf("volia l'error de temps esgotat, tinc %v", err)
	}
	if time.Since(inici) > 2*time.Second {
		t.Fatal("ha esperat massa")
	}
}

func TestShotNewWindowEsCancella(t *testing.T) {
	finestresFalses(t, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ShotNewWindow(ctx, "IDE", nil, time.Minute, 0, func() bool { return true }); !errors.Is(err, context.Canceled) {
		t.Fatalf("volia context.Canceled, tinc %v", err)
	}
}
