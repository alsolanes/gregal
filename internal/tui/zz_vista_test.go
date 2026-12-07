package tui

import (
	"strings"
	"testing"
)

func TestZZVista(t *testing.T) {
	for _, ample := range []int{80, 120} {
		m := modelDeBarra(t, ample)
		v := m.View()
		lines := strings.Split(v, "\n")
		t.Logf("ample=%d total=%d acaba_en_nova_linia=%v", ample, len(lines), strings.HasSuffix(v, "\n"))
	}
}
