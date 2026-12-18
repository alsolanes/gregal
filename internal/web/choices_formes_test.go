package web

import "testing"

func TestPlainChoices(t *testing.T) {
	want := "Final.\n\n```choices\nSí, fes-ho\nAra no\n```"
	for _, in := range []string{
		"Final.\n\n```choices\n[{\"label\":\"Sí, fes-ho\",\"value\":\"si\"},{\"label\":\"Ara no\",\"value\":\"no\"}]\n```",
		"Final.\n\n```choices\n[\n  {\"label\": \"Sí, fes-ho\", \"value\": \"si\"},\n  {\"label\": \"Ara no\", \"value\": \"no\"}\n]\n```",
		"Final.\n\n```choices\n[\"Sí, fes-ho\", \"Ara no\"]\n```",
		"Final.\n\n```choices\n- Sí, fes-ho\n- Ara no\n```",
		"Final.\n\n```choices\n[Sí, fes-ho](si)\n[Ara no](no)\n```",
		"Final.\n\n```choices\n[Sí, fes-ho]\n[Ara no]\n```",
		"Final.\n\n```choices\nSí, fes-ho\nAra no\n```",
	} {
		if got := repairChoicesBlock(in); got != want {
			t.Errorf("repairChoicesBlock(%q) = %q", in, got)
		}
	}
	if got := repairChoicesBlock("Text sense opcions."); got != "Text sense opcions." {
		t.Fatalf("un text sense bloc no canvia: %q", got)
	}
}
