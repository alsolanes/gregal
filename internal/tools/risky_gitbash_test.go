package tools

import (
	"encoding/json"
	"testing"
)

// A Windows les ordres corren a Git Bash i el model hi escriu /c/dev/…: a la
// prova amb Qwen, «cd /c/…/projectes/meteo-bcn && rm -f prova5.png» (un
// fitxer del mateix projecte) demanava permís per esborrar «fora».
func TestRiskyUnderstandsGitBashDrivePaths(t *testing.T) {
	defer SimulaGitBash(true)()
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
	SimulaGitBash(false)
	if GitBashDrive("/c/dev/x") != "/c/dev/x" {
		t.Fatal("fora de Windows /c/… és un camí normal")
	}
}

// Les eines de fitxers reben el mateix /c/…: GitBashArgs el tradueix a
// "path", "dir", "out" i "paths", sense tocar el contingut ni /mnt/c/….
func TestGitBashArgs(t *testing.T) {
	defer SimulaGitBash(true)()
	in := `{"path":"/c/dev/bench-ide/gregal/Cargo.toml","content":"<a> & \"/c/no\"","offset":12345678901234}`
	var got map[string]any
	if err := json.Unmarshal([]byte(GitBashArgs(in)), &got); err != nil {
		t.Fatal(err)
	}
	if got["path"] != "C:/dev/bench-ide/gregal/Cargo.toml" {
		t.Fatalf("path: %v", got["path"])
	}
	if got["content"] != `<a> & "/c/no"` {
		t.Fatalf("el contingut no es toca: %v", got["content"])
	}
	if n, _ := got["offset"].(float64); n != 12345678901234 {
		t.Fatalf("els nombres es conserven: %v", got["offset"])
	}
	for in, want := range map[string]string{
		`{"pattern":"x","dir":"/d"}`:                                   `{"dir":"D:/","pattern":"x"}`,
		`{"op":"merge","out":"/c/o.pdf","paths":["/c/a.pdf","b.pdf"]}`: `{"op":"merge","out":"C:/o.pdf","paths":["C:/a.pdf","b.pdf"]}`,
		`{"path":"/mnt/c/dev/x"}`:                                      `{"path":"/mnt/c/dev/x"}`,
		`{"path":"/tmp/x"}`:                                            `{"path":"/tmp/x"}`,
		`{"path":"/cc/x"}`:                                             `{"path":"/cc/x"}`,
		`{"path":"C:/dev/x"}`:                                          `{"path":"C:/dev/x"}`,
		`no és json "/c/x"`:                                            `no és json "/c/x"`,
	} {
		if got := GitBashArgs(in); got != want {
			t.Errorf("GitBashArgs(%s) = %s, volia %s", in, got, want)
		}
	}
	SimulaGitBash(false)
	if got := GitBashArgs(`{"path":"/c/dev/x"}`); got != `{"path":"/c/dev/x"}` {
		t.Fatalf("fora de Windows /c/… no es toca: %s", got)
	}
}
