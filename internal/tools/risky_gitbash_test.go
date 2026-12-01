package tools

import "testing"

// A Windows les ordres corren a Git Bash i el model hi escriu /c/dev/…: a la
// prova amb Qwen, «cd /c/…/projectes/meteo-bcn && rm -f prova5.png» (un
// fitxer del mateix projecte) demanava permís per esborrar «fora».
func TestRiskyUnderstandsGitBashDrivePaths(t *testing.T) {
	old := riskyWindows
	riskyWindows = true
	defer func() { riskyWindows = old }()
	proj := "C:/dev/proves/projectes/meteo-bcn"
	if r, risky := Risky(`cd /c/dev/proves/projectes/meteo-bcn && rm -f prova5.png`, proj, "C:/Users/u"); risky {
		t.Fatalf("esborrar dins del projecte no és arriscat: %+v", r)
	}
	if _, risky := Risky(`rm -f /c/dev/proves/projectes/meteo-bcn/out/vell.png`, proj, "C:/Users/u"); risky {
		t.Fatal("un camí /c/… dins del projecte és dins")
	}
	for _, cmd := range []string{
		`cd /c/dev/altre && rm -f x.txt`,
		`rm -rf /c/Users/u/Documents`,
	} {
		if _, risky := Risky(cmd, proj, "C:/Users/u"); !risky {
			t.Errorf("%q esborra fora del projecte i ha de preguntar", cmd)
		}
	}
	riskyWindows = false
	if gitBashDrive("/c/dev/x") != "/c/dev/x" {
		t.Fatal("fora de Windows /c/… és un camí normal")
	}
}
