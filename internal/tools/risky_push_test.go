package tools

import "testing"

// git push és una porta dura; la resta de git local no.
func TestRiskyGitPush(t *testing.T) {
	for _, cmd := range []string{"git push", "git push origin main", "git -C web push --force", "cd web && git push -u origin x", "git -c user.name=x push"} {
		if r, ok := Risky(cmd, "/proj", "/home/u"); !ok || r.Kind != "push" {
			t.Errorf("%q: %+v %v, volia push", cmd, r, ok)
		}
	}
	for _, cmd := range []string{"git status", "git commit -m push", "git log --grep push", "git -C web pull", "git checkout -b push"} {
		if r, ok := Risky(cmd, "/proj", "/home/u"); ok {
			t.Errorf("%q no és arriscat: %+v", cmd, r)
		}
	}
}
