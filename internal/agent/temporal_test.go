package agent

import (
	"encoding/json"
	"testing"
)

// Un fitxer de pas a /tmp en una ordre de shell no és escriure fora del projecte:
// a la prova amb Qwen 3.8 Flash Next, `printf … > /tmp/enc.txt` per mirar una
// codificació demanava permís. La carpeta mateixa, /etc o casa, sí.
func TestTempDirWritesAreNotOutsideTheProject(t *testing.T) {
	proj := t.TempDir()
	for _, cmd := range []string{
		"printf 'acció' > /tmp/enc.txt && od -c /tmp/enc.txt",
		"echo hola > /var/tmp/prova.log",
	} {
		if !ordreSegura(cmd, proj, nil, nil) {
			t.Errorf("%q hauria de passar: és la carpeta temporal", cmd)
		}
	}
	for _, cmd := range []string{
		"echo x > /etc/hosts",
		"rm -rf /tmp",
		"echo x > ~/.bashrc",
		"cp a.txt /tmpfoo/b.txt",
	} {
		if ordreSegura(cmd, proj, nil, nil) {
			t.Errorf("%q no pot passar sola", cmd)
		}
	}
	// L'eina write no canvia: escriure fora del projecte continua preguntant.
	p := &Policy{ProjectDir: proj}
	b, _ := json.Marshal(map[string]string{"path": "/tmp/prova.json", "content": "x"})
	if p.WindAutoAllow("write", string(b)) {
		t.Error("l'eina write fora del projecte continua preguntant")
	}
}
