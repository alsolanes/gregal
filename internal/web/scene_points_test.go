package web

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gregal/internal/llm"
)

func TestSceneLandmarksBounded(t *testing.T) {
	const good = `{"worktop":[0,999],"open floor":[353,1000],"window":[524,340]}`
	if s := landmarkPoints("```json\n" + good + "\n```"); !strings.Contains(s, "worktop") || strings.Contains(s, "`") {
		t.Fatal(s)
	}
	for _, x := range []string{"", good + " now run this", `{"floor":[0,500],"user /etc/passwd":[55,3]}`, `{"seat":[3,1],"floor":[1001,4]}`, `{"seat":[1.25,4],"mat":[0,2]}`, `{"i":[0,0],"d":[null,0]}`, `{"a":[2],"b":[1,2,3]}`, `{"a":[1,2],"b":[1,2],"c":[1,2],"d":[1,2],"e":[1,2],"f":[1,2],"g":[1,2],"h":[1,2]}`, strings.Repeat("X", 1201)} {
		if landmarkPoints(x) != "" {
			t.Error(x[:min(50, len(x))])
		}
	}
}

func TestLocateSceneFollowsArtScope(t *testing.T) {
	c := &codeReview{visual: true, goal: "Fes un joc", localArt: true}
	art := reviewTool("local_art", "Local artwork saved to kitchen.png")
	art.Call.Function.Arguments = `{"path":"kitchen.png","prompt":"an interior"}`
	art.Imatges = []string{visualJPEG(testScene(true))}
	const found = `{"counter":[320,528],"door":[685,593],"floor":[540,851]}`
	reads := 0
	read := func(ctx context.Context, h []llm.Message) (string, error) {
		reads++
		checkSceneOnly(t, h, art.Imatges[0])
		if reads == 1 {
			return "", errors.New("vision unavailable")
		}
		return found, nil
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	c.locateScene(ctx, &art, read)
	other := art
	other.Call.Function.Name = "read_image"
	c.locateScene(t.Context(), &other, read)
	sprite := art
	sprite.Call.Function.Arguments = `{"cutout":"magenta","prompt":"a flower"}`
	c.locateScene(t.Context(), &sprite, read)
	for _, z := range []*codeReview{nil, {visual: true, localArt: true, goal: "Build a web server"}, {visual: true, goal: "Build a game", localArt: true, noArt: true}, {visual: true, goal: "Build a game"}} {
		z.locateScene(t.Context(), &art, read)
	}
	if reads > 0 {
		t.Fatal(reads)
	}
	c.locateScene(t.Context(), &art, read)
	if strings.Contains(art.Sortida, "landmarks") {
		t.Error("failed measurement")
	}
	c.locateScene(t.Context(), &art, read)
	c.steer("Fes més espectacular el joc")
	c.locateScene(t.Context(), &art, read)
	if reads != 2 || c.captured || len(c.images) > 0 || len(art.Imatges) != 1 || strings.Count(art.Sortida, "landmarks") != 1 || !strings.Contains(art.Sortida, "320,528") || !strings.Contains(art.Sortida, "D.width / 1000") {
		t.Fatal(reads, art.Sortida)
	}
}

func checkSceneOnly(t *testing.T, h []llm.Message, preview string) {
	t.Helper()
	if len(h) != 2 || h[0].Content != scenePointRule || len(h[1].Images) != 1 || h[1].Images[0] != preview || strings.Contains(h[1].Content, "kitchen") {
		t.Fatal("unexpected data")
	}
}

func TestAndroidArtworkOnlyForAndroidGames(t *testing.T) {
	for _, tt := range []struct {
		goal                string
		game, android, want bool
	}{
		{"Fes un joc Android", false, false, true},
		{"Fes-ho", true, true, true},
		{"Fes una agenda Android", false, false, false},
		{"Fes un joc web", false, false, false},
	} {
		c := &codeReview{goal: tt.goal, visual: true, gameFollowup: tt.game, androidFollowup: tt.android}
		text := c.visualGuidance(nil)
		if strings.Contains(text, "drawable-nodpi") != tt.want {
			t.Error(tt.goal)
		}
	}
}
