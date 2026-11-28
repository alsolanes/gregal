package agent

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"gregal/internal/config"
)

// El scout costava 45-55 s per torn en aquest repo (1.467 fitxers): el 71-87%
// del total, abans que el coordinador fes ni un pas. La mesura va dir dues
// coses que aquests tests fixen:
//
//  1. Si la tasca ja diu on mirar (fitxer, camí o identificador), el scout no
//     aporta res: el primer read/grep del coordinador hi arriba igual.
//  2. Si la tasca és oberta, el scout S'HA DE QUEDAR. Saltar-lo també aquí es
//     va provar i el coordinador es va perdre rastrejant: un torn de 63 s no
//     va acabar ni en quatre minuts.

func TestTasquesAmbFitxerNoPortenScout(t *testing.T) {
	cfg := &config.Config{}
	cfg.Agent.Scout = "auto"
	tasques := []string{
		"Mira a CarpetaScreen.kt i digues quantes linies te.",
		"Revisa internal/agent/scout.go i resumeix què fa el gate",
		"Què fa la funció `tascaJaDiuOnMirar` del gate del scout? Explica-ho en dues línies.",
		"Investiga on es desa la carpeta de treball a workspace.go i digues-ho en dues linies",
	}
	for _, task := range tasques {
		if !tascaJaDiuOnMirar(task) {
			t.Fatalf("una tasca que diu el fitxer hauria de saltar-se el scout: %q", task)
		}
		if ScoutWantedIn(cfg, ModeCode, task, granProjecte(t)) {
			t.Fatalf("ScoutWantedIn hauria de dir que no per a: %q", task)
		}
		if got := ScoutReason(cfg, ModeCode, task, granProjecte(t)); !strings.Contains(got, "ja diu on mirar") {
			t.Fatalf("el motiu hauria d'explicar-ho per a %q, i diu %q", task, got)
		}
	}
}

// granProjecte fa un workspace per sobre del llindar de projecte petit.
func granProjecte(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i < scoutMinFitxers+5; i++ {
		name := fmt.Sprintf("%s/f%02d.txt", dir, i)
		if err := os.WriteFile(name, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
