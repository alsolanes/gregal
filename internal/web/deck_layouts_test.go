package web

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"testing"

	"gregal/internal/ooxml"
)

// La vista web (deck-view.js) dibuixa els layouts hero, quote, steps i
// cards amb les mateixes caixes que el pptx: si una canvia, l'altra també.
func TestDeckViewLayoutBoxesMatchThePptx(t *testing.T) {
	src, err := os.ReadFile("app/deck-view.js")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`const LAYOUT_BOXES = (\{.*\});`).FindSubmatch(src)
	if m == nil {
		t.Fatal("deck-view.js sense LAYOUT_BOXES")
	}
	var web map[string]map[string]ooxml.SlideBox
	if err := json.Unmarshal(m[1], &web); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(web, ooxml.LayoutBoxes) {
		t.Fatalf("deck-view.js LAYOUT_BOXES = %v\nooxml.LayoutBoxes = %v", web, ooxml.LayoutBoxes)
	}
	for k := range web {
		if !ooxml.SlideLayout(k) {
			t.Errorf("%s no és un layout del constructor", k)
		}
	}
}
