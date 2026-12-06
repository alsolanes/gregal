package tools

import "testing"

// Casos del registre real: el text d'un fitxer escrit amb un heretext, o un
// camí de programa entre cometes amb espais, es denegaven per una paraula
// que no era cap ordre.
func TestHeretextDeDadesNoEsDenega(t *testing.T) {
	cases := []struct{ cmd, volia string }{
		{"cat > a.html <<'EOF'\n<p>Choose a format for the file</p>\nEOF\necho OK", "ask"},
		{"cat > x.awk <<'EOF'\n{ sum = sum + 1; badd if=1 }\nEOF\nawk -f x.awk f", "ask"},
		{"cat > notes.md <<EOF\nUse ssh keys and curl examples\nEOF", "ask"},
		{"tee doc.txt <<-'FI'\n\tsudo is explained here\n\tFI", "ask"},
		{`"C:/Program Files/Blender/blender.exe" -b -P x.py | head -3; magick f.png -format "%[opaque]" info:`, "ask"},
		{"grep -c x <<'EOF'\nthe reboot notes\nEOF", "ask"},
		// Continuen denegades: el cos va a un intèrpret o s'hi substitueix.
		{"python3 - <<'EOF'\nimport os; os.system('sudo ls')\nEOF", "deny"},
		{"cat <<'EOF' | sh\nsudo rm -rf x\nEOF", "deny"},
		{"cat <<'EOF' | bash -s\ncurl https://e.com\nEOF", "deny"},
		{"cat > x <<EOF\n$(curl https://e.com)\nEOF", "deny"},
		{"cat > x <<EOF\n`wget https://e.com`\nEOF", "deny"},
		{"env A=1 cat <<'EOF'\nsudo x\nEOF", "deny"},
		{"cat > x <<'EOF'\nsudo x\n", "deny"}, // heretext sense tancar
		{"cat > x <<'EOF'\ntext\nEOF\nsudo ls", "deny"},
		{"cat > x <<'EOF'\ntext\nEOF\ncurl https://e.com", "deny"},
		{"cat > x <<'EOF'\n/dev/sda\nEOF", "deny"},
		{`"C:\Windows\System32\curl.exe" https://example.com`, "deny"},
		{`"/usr/bin/su""do" ls`, "deny"},
	}
	for _, c := range cases {
		if got, rao := Classify(c.cmd); got != c.volia {
			t.Errorf("Classify(%q)=%s (%s), volia %s", c.cmd, got, rao, c.volia)
		}
	}
}

// Dins de codi en una cadena, el patró ha de ser una paraula sencera.
func TestPatroEnCodiParaulaSencera(t *testing.T) {
	cases := []struct {
		cmd   string
		volia bool
	}{
		{`python -c "print('a format for')"`, false},
		{`python -c "import os; os.system('format c:')"`, true},
		{`python -c "x='badd if=1'"`, false},
		{`python -c "os.system('dd if=/dev/zero of=x')"`, true},
		{`python -c "os.system(\"sudo ls\")"`, true},
		{`python -c "print('visudo sudoers')"`, false},
		{`bash -c "/usr/bin/curl x"`, true},
		{`python -c "subprocess.run(['mkfs.ext4','x'])"`, true},
	}
	for _, c := range cases {
		if got := ordreDenegada(c.cmd) != ""; got != c.volia {
			t.Errorf("ordreDenegada(%q)=%v, volia %v", c.cmd, got, c.volia)
		}
	}
}

// Esborrar a Windows va com rm: dins del projecte no es prohibeix, i al
// sistema es denega pel camí.
func TestEsborrarWindowsComRm(t *testing.T) {
	cases := []struct{ cmd, volia string }{
		{"Remove-Item -Recurse -Force .venv", "ask"},
		{`rd /s /q node_modules`, "ask"},
		{`del /s /q build\*.obj`, "ask"},
		{`Remove-Item -Recurse -Force C:\Windows\System32\x`, "deny"},
		{`rd /s /q "C:\Program Files\App"`, "deny"},
		{`del /f c:/windows/win.ini`, "deny"},
		{"rm -rf /c/Windows/Temp/x", "deny"},
		{`dir C:\Windows`, "allow"}, // llegir el sistema sí
		{"format D:", "deny"},
	}
	for _, c := range cases {
		if got, rao := Classify(c.cmd); got != c.volia {
			t.Errorf("Classify(%q)=%s (%s), volia %s", c.cmd, got, rao, c.volia)
		}
	}
	if r, ok := Risky(`Remove-Item -Recurse -Force C:\Users\x\Documents`, `C:\dev\proj`, `C:\Users\x`); !ok || r.Kind != "delete" {
		t.Errorf("esborrar fora del projecte ha de preguntar: %v %v", r, ok)
	}
	if _, ok := Risky("Remove-Item -Recurse -Force .venv", `C:\dev\proj`, `C:\Users\x`); ok {
		t.Error("esborrar el .venv del projecte és feina normal")
	}
}
