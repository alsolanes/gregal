package web

import "testing"

func TestWorkVerbsInReferences(t *testing.T) {
	s := &Server{}
	for _, msg := range []string{
		"Read build.gradle and report the application version.",
		"Consulta el fitxer dades/crea.txt i digues quin color hi diu.",
		"Resume el archivo proyecto/modifica.ini en una frase.",
		"Read the documentation at https://example.org/build/project.",
		"Compare the file move-to-api.md with the current project.",
		"Look at the file C:\\src\\build\\app and tell me its size.",
		"Read app/fix/bug and list the values.",
		"Consulta el fitxer modifica.html i explica el resultat.",
		"Read https://example.org/fix/app and summarize it.",
	} {
		if got := s.crewChatIntent(msg); got != "chat" || windWantsEncarrec(got, msg) || s.crewGroupWork(msg) {
			t.Errorf("unrequested work: %q, intent %s", msg, got)
		}
	}
	for _, msg := range []string{
		"Fix the project using build.gradle.",
		"Fix the app using https://example.org/build/guide",
		"Modifica el fitxer dades/crea.txt.",
		"Crea un fitxer al directori app/build/.",
		"Build the app from src/main.go.",
		"Move the file build.gradle to app/build.gradle.",
	} {
		if s.crewChatIntent(msg) != "work" || !s.crewGroupWork(msg) {
			t.Errorf("lost work: %q", msg)
		}
	}
}

func TestReviewAndSiteActionsOutsideReferences(t *testing.T) {
	s := &Server{}
	for _, msg := range []string{"Revisa docs/crea-web.md", "Review the project and fix.md", "Revisa la web i modifica.html"} {
		if got := s.crewChatIntent(msg); got != "review" || windWantsSiteEdit(msg) {
			t.Errorf("%q: %s", msg, got)
		}
	}
	for _, msg := range []string{"Review https://example.org/app. Fix the bug.", "Review https://example.org/app; update the site."} {
		if s.crewChatIntent(msg) != "work" {
			t.Errorf("lost action after URL: %q", msg)
		}
	}
	msg := "Revisa docs/crea-web.md i corregeix l’errada al web"
	if s.crewChatIntent(msg) != "work" || !windWantsSiteEdit(msg) {
		t.Errorf("missing explicit correction: %s", msg)
	}
}

func TestFileReferenceCannotLiftPublicationRestriction(t *testing.T) {
	e := windSiteEdit{noPublish: true}
	for _, msg := range []string{"Read publish.html", "Check deploy-now.md", "Consulta publica.txt", "Look at https://example.org/publish."} {
		e.applyRequest(msg)
		if !e.noPublish {
			t.Fatalf("file removed no-publish restriction: %q", msg)
		}
	}
	e.applyRequest("Publish the site using index.html.")
	if e.noPublish {
		t.Fatal("explicit publication request ignored")
	}
}
