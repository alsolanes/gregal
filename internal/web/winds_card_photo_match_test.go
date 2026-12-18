package web

import (
	"context"
	"strings"
	"testing"
)

// imageResults escriu resultats com els de web_images: títol, foto i pàgina.
func imageResults(hits ...[3]string) string {
	var b strings.Builder
	for i, h := range hits {
		b.WriteString(string(rune('1'+i)) + ". " + h[0] + "\n   image: " + h[1] + "\n   page: " + h[2] + "\n")
	}
	return b.String()
}

// El lloc del final de la consulta és un qualificatiu: una foto qualsevol de
// Barcelona no és el parc Güell. La foto principal de l'article sí que val.
func TestRelevantImageQualifierAloneIsNotTheSubject(t *testing.T) {
	commons := [3]string{"Barcelona - Exterior of the Apse of the Sagrada Família",
		"https://upload.wikimedia.org/thumb/e/e8/960px-Barcelona_-_Apse.jpg?utm_source=commons.wikimedia.org",
		"https://commons.wikimedia.org/wiki/File:Barcelona_-_Apse.jpg"}
	if got := relevantImage("Park Guell Barcelona", imageResults(commons)); got != "" {
		t.Fatalf("a photo of somewhere else in Barcelona passed for Park Güell: %s", got)
	}
	lead := [3]string{"Park Güell", "https://upload.wikimedia.org/thumb/3/33/960px-Parc_guell.jpg", "https://en.wikipedia.org/wiki/Park_G%C3%BCell"}
	if got := relevantImage("Park Guell Barcelona", imageResults(commons, lead)); got != lead[1] {
		t.Fatalf("the article's lead photo should win, got %q", got)
	}
}

// La consulta de l'adreça (utm_campaign, commons.wikimedia.org) i una
// paraula dins d'una altra («StaCeciliaMontserrat» no és Montserrat) no
// fan que una foto sigui del que s'ha buscat.
func TestRelevantImageMatchesWordsNotURLNoise(t *testing.T) {
	out := imageResults(
		[3]string{"StaCeciliaMontserrat", "https://upload.wikimedia.org/thumb/e/eb/960px-StaCeciliaMontserrat.jpg?utm_campaign=imageinfo", "https://commons.wikimedia.org/wiki/File:StaCeciliaMontserrat.jpg"},
		[3]string{"Old poster", "https://upload.wikimedia.org/x/Old_poster.jpg?utm_campaign=napoleon", "https://commons.wikimedia.org/wiki/File:Old_poster.jpg"},
	)
	if got := relevantImage("Montserrat monastery Catalonia", out); got != "" {
		t.Fatalf("another monastery passed for Montserrat: %s", got)
	}
	if got := relevantImage("Napoleon Russian campaign", out); got != "" {
		t.Fatalf("a word in the URL's query string made a photo match: %s", got)
	}
	// El nom del fitxer, amb accents codificats, sí que compta.
	enc := imageResults([3]string{"1", "https://upload.wikimedia.org/thumb/b/b9/960px-Sagrada_Fam%C3%ADlia_nit.jpg", "https://commons.wikimedia.org/wiki/File:x.jpg"})
	if got := relevantImage("Sagrada Familia Barcelona", enc); got == "" {
		t.Fatal("the encoded file name says Sagrada Família and should match")
	}
}

// Una foto de Commons (o una pàgina de fitxer de la Viquipèdia) ha de dir
// dues paraules de la consulta: «Tour Eiffel» sol no, «The Eiffel Tower» sí.
func TestRelevantImageLooseResultsNeedTwoWords(t *testing.T) {
	tour := [3]string{"Tour Eiffel Wikimedia Commons", "https://upload.wikimedia.org/a/Tour_Eiffel.jpg", "https://en.wikipedia.org/wiki/File:Tour_Eiffel.jpg"}
	tower := [3]string{"Paris - The Eiffel Tower in spring", "https://upload.wikimedia.org/b/Eiffel_spring.jpg", "https://commons.wikimedia.org/wiki/File:Eiffel_spring.jpg"}
	if got := relevantImage("Eiffel Tower Paris", imageResults(tour, tower)); got != tower[1] {
		t.Fatalf("got %q, want the photo that names the tower", got)
	}
	peas := [3]string{"Green peas", "https://upload.wikimedia.org/c/Peas.jpg", "https://commons.wikimedia.org/wiki/File:Peas.jpg"}
	if got := relevantImage("cuttlefish with peas", imageResults(peas)); got != "" {
		t.Fatalf("peas alone passed for cuttlefish with peas: %s", got)
	}
}

// De punta a punta: si la cerca només troba una foto que no és de la
// targeta, la targeta queda sense foto en lloc d'enganyar.
func TestCardWithoutAMatchingPhotoStaysWithoutPhoto(t *testing.T) {
	old := cardImageSearch
	t.Cleanup(func() { cardImageSearch = old })
	cardImageSearch = func(_ context.Context, q string, _ int) (string, error) {
		return imageResults([3]string{"Barcelona skyline at night", "https://upload.wikimedia.org/d/Barcelona_skyline.jpg", "https://commons.wikimedia.org/wiki/File:Barcelona_skyline.jpg"}), nil
	}
	s := &Server{}
	got := s.windCardImages("Té:\n\n```gregal-plan\n{\"title\":\"Matí al parc\",\"image_query\":\"Park Guell Barcelona\",\"items\":[{\"title\":\"Entrada\"}]}\n```")
	if strings.Contains(got, `"image"`) || strings.Contains(got, "skyline") {
		t.Fatalf("the card got an unrelated photo:\n%s", got)
	}
	if strings.Contains(got, "image_query") {
		t.Fatalf("image_query should be consumed:\n%s", got)
	}
}

// «Mistral» també és un míssil: una resposta sobre el model va sortir amb la
// foto d'un llançador. L'article d'un altre sentit de la paraula no val.
func TestRelevantImageSkipsAnotherMeaningOfTheWord(t *testing.T) {
	missile := [3]string{"Mistral (missile)", "https://upload.wikimedia.org/wikipedia/commons/2/2c/Mistral_Atlas_launcher.jpg", "https://en.wikipedia.org/wiki/Mistral_(missile)"}
	if got := relevantImage("Mistral AI model", imageResults(missile)); got != "" {
		t.Fatalf("la foto del míssil ha passat: %q", got)
	}
	if got := relevantImage("Mistral missile launcher", imageResults(missile)); got != missile[1] {
		t.Fatalf("qui demana el míssil l'ha de rebre: %q", got)
	}
	wind := [3]string{"Mistral (wind)", "https://upload.wikimedia.org/wikipedia/commons/a/aa/Mistral_wind.jpg", "https://en.wikipedia.org/wiki/Mistral_(wind)"}
	if got := relevantImage("Mistral wind Provence", imageResults(missile, wind)); got != wind[1] {
		t.Fatalf("ha de triar el sentit que es demana: %q", got)
	}
	plain := [3]string{"Sagrada Família", "https://upload.wikimedia.org/wikipedia/commons/5/5f/Sagrada_Familia.jpg", "https://en.wikipedia.org/wiki/Sagrada_Fam%C3%ADlia"}
	if got := relevantImage("Sagrada Familia Barcelona", imageResults(plain)); got != plain[1] {
		t.Fatalf("un article sense parèntesi no canvia: %q", got)
	}
}
