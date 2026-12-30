package skills

import (
	"fmt"
	"strings"
	"testing"
)

func TestChatAvatarGuide(t *testing.T) {
	for _, q := range []string{"Per què l’avatar del xat sembla quiet?", "Why is the chat avatar still?", "On és el selector de model?"} {
		if !strings.Contains(ProductBrief(q), "gregal-equip:") {
			t.Error(q)
		}
	}
}

func TestProductDiscovery(t *testing.T) {
	for q, id := range map[string]string{"Com puc detectar Hermes sense triar cap carpeta?": "importacio", "Com activo els esborranys automàtics?": "aprenentatge", "How do I share a skill?": "aprenentatge", "Com funciona la cerca semàntica?": "aprenentatge", "On surt Converteix-ho en una skill?": "bibliotecari", "Com puc millorar una skill?": "bibliotecari", "Com funciona el perfil detectat?": "importacio", "Com activo /persistent?": "persistent", "Com puc importar skills?": "importacio", "Hi ha cap vent Bibliotecari?": "bibliotecari", "What does the Librarian do?": "bibliotecari", "Com puc recuperar notes repetides del meu vent?": "bibliotecari", "Qui són els vents?": "equip", "Què és la Rotllana?": "grups", "On és la memòria?": "memoria", "Com creo rutines?": "feines", "Què és l’Estudi?": "estudi", "Com afegeixo connexions?": "connexions", "Com importo l’Ada d’Hermes?": "importacio"} {
		if !strings.Contains(ProductBrief(q), "gregal-"+id+":") {
			t.Error(q)
		}
	}
	if ProductBrief("Bon dia!") != "" {
		t.Fatal("unrelated prompt")
	}
}
func TestWindLoopDiscovery(t *testing.T) {
	for _, question := range []string{"Per què el vent s’ha quedat encallat en un bucle?", "How do I resume after a loop?", "Què faig amb una prova fallida?", "El vent està encallat llegint el mateix fitxer, què faig?"} {
		brief := ProductBrief(question)
		if !strings.Contains(brief, "gregal-feines:") || !strings.Contains(brief, "Reprèn") {
			t.Errorf("no recovery instructions for %q", question)
		}
	}
}

func TestWindBackgroundDiscovery(t *testing.T) {
	for _, q := range []string{"Per què el vent no acaba si ja ha superat una altra prova?", "Què passa si una prova continua en segon pla?", "How does a wind check a test running in the background?"} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-feines:") || !strings.Contains(brief, "Pendent del resultat") {
			t.Errorf("no background instructions for %q", q)
		}
	}
}

func TestWindRestartDiscovery(t *testing.T) {
	for _, question := range []string{"Per què em torna a demanar permís després d’un reinici?", "What happens to my work after a restart?"} {
		brief := ProductBrief(question)
		if !strings.Contains(brief, "gregal-feines:") || !strings.Contains(brief, "aprovar-la") {
			t.Errorf("no restart instructions for %q", question)
		}
	}
}

func TestMenuDiscovery(t *testing.T) {
	for _, q := range []string{"On són els xats al menú lateral d’Android?", "How do I open the spaces menu?"} {
		if !strings.Contains(ProductBrief(q), "gregal-menus:") {
			t.Error(q)
		}
	}
}

func TestBudgetSearch(t *testing.T) {
	t.Setenv("GREGAL_SKILL_INDEX_CHARS", "512")
	var cat []Skill
	for i := 0; i < 200; i++ {
		cat = append(cat, Skill{Nom: fmt.Sprintf("test-%d", i), Descripcio: strings.Repeat("à", 150)})
	}
	cat[199].Cos = "orquídies"
	idx := Index(cat)
	if len([]rune(idx)) > 512 || strings.Contains(idx, "test-199") || !strings.Contains(Search(cat, "orquidies"), "test-199") {
		t.Fatal(idx)
	}
}

func TestRankedSkillSearch(t *testing.T) {
	cat := []Skill{{Nom: "alpha", Descripcio: "total"}, {Nom: "beta", Descripcio: "total"}, {Nom: "gamma", Descripcio: "total"}, {Nom: "delta", Descripcio: "total"}, {Nom: "offtopic", Descripcio: "other"}}
	result := RankedSearch(cat, "total", map[string]int{"beta": 2, "offtopic": 10}, map[string]int{"delta": 4}, 3)
	if !strings.HasPrefix(result, "- delta:") || strings.Index(result, "beta") > strings.Index(result, "alpha") || strings.Contains(result, "offtopic") || strings.Count(result, "\n") != 3 {
		t.Fatal(result)
	}
}

func TestWindCourtesyDiscovery(t *testing.T) {
	for _, q := range []string{"El vent fa diverses crides al model quan només saludo?", "Are there extra model calls if I only say hello?"} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-salutacions:") || !strings.Contains(brief, "agraïment") {
			t.Errorf("missing greeting guidance for %q", q)
		}
	}
}

func TestPersistentGoalDiscovery(t *testing.T) {
	if b := ProductBrief("Com puc enviar un objectiu en segon pla i després tornar al mode persistent del fil?"); !strings.Contains(b, "/objectiu") || !strings.Contains(b, "mateix fil") {
		t.Fatal(b)
	}
}

func TestPersistentWindDiscovery(t *testing.T) {
	for _, q := range []string{"Amb /persistent també farà servir les skills de l’Ada?", "Can my wind read a skill in persistent mode?", "On toco per obrir la feina persistent des del xat?", "Can I pick a different wind for a persistent task?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-persistent:") || !strings.Contains(b, "toca l’indicador Persistent") || !strings.Contains(b, "dues skills") || !strings.Contains(b, "no té eines") {
			t.Error(q)
		}
	}
}

func TestWindImportCatalogDiscovery(t *testing.T) {
	for _, q := range []string{"Quantes skills d’Hermes puc importar de cop?", "Can I import skills from a large Hermes library?", "Com selecciono un lot de skills d’Hermes?", "Com puc revisar una skill d’Hermes abans d’importar-la a Android?"} {
		if b := ProductBrief(q); !strings.Contains(b, "gregal-importacio:") || !strings.Contains(b, "8 MiB") || !strings.Contains(b, "Selecciona un lot") || !strings.Contains(b, "Desmarca-ho tot") {
			t.Error(q)
		}
	}
}

func TestWindArchivedIdentityDiscovery(t *testing.T) {
	for _, q := range []string{"Si creo dos vents amb el mateix nom, comparteixen la memòria?", "Can two winds with the same name share a history?"} {
		if b := ProductBrief(q); !strings.Contains(b, "gregal-equip:") || !strings.Contains(b, "identificador diferent") {
			t.Error(q)
		}
	}
}

func TestWindArchiveLibraryDiscovery(t *testing.T) {
	for _, q := range []string{"Com puc recuperar un vent arxivat?", "How do I restore a wind?", "Com puc assignar coneixement a un altre vent?"} {
		if b := ProductBrief(q); !strings.Contains(b, "gregal-arxiu:") || !strings.Contains(b, "compte propietari") {
			t.Error(q)
		}
	}
}

func TestWindWebsiteArchiveDiscovery(t *testing.T) {
	if b := ProductBrief("Com puc cercar a la biblioteca general del web?"); !strings.Contains(b, "gregal-arxiu:") || !strings.Contains(b, "Cerca al contingut") {
		t.Fatal("missing wind guide: arxiu")
	}
}

func TestWindAndroidArchiveDiscovery(t *testing.T) {
	if b := ProductBrief("On trobo la biblioteca general a Android per assignar coneixement?"); !strings.Contains(b, "gregal-arxiu:") || !strings.Contains(b, "Explora → Biblioteca") {
		t.Fatal("missing wind guide: arxiu")
	}
}

func TestWindRecipientDiscovery(t *testing.T) {
	if b := ProductBrief("Quina diferència hi ha entre «En grup» i «Amb equip»?"); !strings.Contains(b, "gregal-inici:") || !strings.Contains(b, "xat amb la colla") {
		t.Fatal("missing wind guide: inici")
	}
}

func TestWindTransferConfirmationDiscovery(t *testing.T) {
	if b := ProductBrief("Com puc comprovar si he pogut assignar coneixement a un altre vent?"); !strings.Contains(b, "gregal-arxiu:") || !strings.Contains(b, "sense tornar a enviar") {
		t.Fatal("missing wind guide: arxiu")
	}
}

func TestWindLibraryConflictDiscovery(t *testing.T) {
	if b := ProductBrief("La biblioteca general a Android diu que el destinatari ha canviat, què faig?"); !strings.Contains(b, "gregal-arxiu:") || !strings.Contains(b, "Actualitza la llista") {
		t.Fatal("missing wind guide: arxiu")
	}
}

func TestWindChatDraftDiscovery(t *testing.T) {
	if b := ProductBrief("On és l’esborrany del xat després de tornar a Vents?"); !strings.Contains(b, "gregal-esborranys:") || !strings.Contains(b, "aquesta pestanya") {
		t.Fatal("missing wind guide: esborranys")
	}
}

func TestWindPhotoDraftDiscovery(t *testing.T) {
	if b := ProductBrief("Què passa si estic pujant una foto i decideixo canviar de vent?"); !strings.Contains(b, "gregal-esborranys:") || !strings.Contains(b, "Continua sense el fitxer") {
		t.Fatal("missing wind guide: esborranys")
	}
}

func TestWindPhotoAndroidDiscovery(t *testing.T) {
	if b := ProductBrief("Puc canviar de vent mentre estic pujant una foto a Android?"); !strings.Contains(b, "gregal-esborranys:") || !strings.Contains(b, "20 MB per foto") {
		t.Fatal("missing wind guide: esborranys")
	}
}

func TestWindNextProfileDiscovery(t *testing.T) {
	if b := ProductBrief("Com puc passar a un altre perfil detectat d’Hermes sense descartar el primer?"); !strings.Contains(b, "gregal-importacio:") || !strings.Contains(b, "Següent perfil") {
		t.Fatal("missing wind guide: importacio")
	}
}

func TestWindRepairProcessDiscovery(t *testing.T) {
	if b := ProductBrief("Què passa si la prova de la correcció d’un encàrrec també va a segon pla?"); !strings.Contains(b, "gregal-feines:") || !strings.Contains(b, "el segon resultat") {
		t.Fatal("missing wind guide: feines")
	}
}

func TestWindQueuedCorrectionDiscovery(t *testing.T) {
	if b := ProductBrief("Es perd una correcció si hi ha un reinici mentre l’encàrrec passa a segon pla?"); !strings.Contains(b, "gregal-feines:") || !strings.Contains(b, "correccions rebudes") {
		t.Fatal("missing wind guide: feines")
	}
}

func TestWindSkillCorrectionDiscovery(t *testing.T) {
	if b := ProductBrief("Puc demanar una skill mentre treballa el vent?"); !strings.Contains(b, "gregal-procediments:") || !strings.Contains(b, "pas segur") {
		t.Fatal("missing wind guide: procediments")
	}
}

func TestWindLastCorrectionDiscovery(t *testing.T) {
	if b := ProductBrief("Puc corregir un encàrrec mentre el vent prepara la resposta final?"); !strings.Contains(b, "gregal-feines:") || !strings.Contains(b, "mateix xat") {
		t.Fatal("missing wind guide: feines")
	}
}

func TestWindSideProgressDiscovery(t *testing.T) {
	if b := ProductBrief("Quan pregunto «Com va?» durant un encàrrec, què veu el model?"); !strings.Contains(b, "gregal-feines:") || !strings.Contains(b, "quatre missatges") {
		t.Fatal("missing wind guide: feines")
	}
}

func TestWindMotionPreferenceDiscovery(t *testing.T) {
	for _, q := range []string{"Com activo el moviment reduït per als vents?", "Does reduced motion stop my task?"} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-inici:") || !strings.Contains(brief, "continua treballant") {
			t.Fatal(q)
		}
	}
}

func TestWindAndroidReconnectDiscovery(t *testing.T) {
	for _, q := range []string{"A Android diu Reconnectant, on puc tornar a entrar?", "Com torno a connectar amb una sessió caducada?", "What happens in offline mode?"} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-connexio-android:") || !strings.Contains(brief, "Canvia de servidor") {
			t.Fatal(q)
		}
	}
}

func TestWindDirectoryLibraryDiscovery(t *testing.T) {
	if b := ProductBrief("On puc obrir la biblioteca general des del meu equip?"); !strings.Contains(b, "gregal-arxiu:") || !strings.Contains(b, "Vents → Biblioteca") {
		t.Fatal("missing wind guide: arxiu")
	}
}

func TestWindRedirectChatDiscovery(t *testing.T) {
	if b := ProductBrief("Com puc rectificar una ordre mentre el vent espera el meu permís?"); !strings.Contains(b, "gregal-rectificacions:") || !strings.Contains(b, "Redirigeix ara") {
		t.Fatal("missing wind guide: rectificacions")
	}
}

func TestWindRedirectEnglishDiscovery(t *testing.T) {
	if b := ProductBrief("Can I redirect this turn before the next file is changed?"); !strings.Contains(b, "gregal-rectificacions:") || !strings.Contains(b, "encara no havien començat") {
		t.Fatal("missing wind guide: rectificacions")
	}
}

func TestWindFilteredImportDiscovery(t *testing.T) {
	if b := ProductBrief("Com sé quines skills d’Hermes tinc marcades si he filtrat la llista?"); !strings.Contains(b, "gregal-importacio:") || !strings.Contains(b, "selecció parcial") {
		t.Fatal("missing wind guide: importacio")
	}
}

func TestWindMotionSettingDiscovery(t *testing.T) {
	if b := ProductBrief("Com aturo les animacions de les cares a la portada de Vents amb Android?"); !strings.Contains(b, "gregal-inici:") || !strings.Contains(b, "Moviment expressiu") {
		t.Fatal("missing wind guide: inici")
	}
}

func TestWindDraftRecipientDiscovery(t *testing.T) {
	if b := ProductBrief("Si canvio de vent a Android, què passa amb l’esborrany del xat?"); !strings.Contains(b, "gregal-esborranys:") || !strings.Contains(b, "destinatari original") {
		t.Fatal("missing wind guide: esborranys")
	}
}

func TestWindPersistentDuringTurnDiscovery(t *testing.T) {
	if b := ProductBrief("Puc canviar el mode persistent mentre el vent encara respon?"); !strings.Contains(b, "gregal-persistent:") || !strings.Contains(b, "sense redirigir el torn") {
		t.Fatal("missing wind guide: persistent")
	}
}

func TestWindKeyboardRedirectDiscovery(t *testing.T) {
	if b := ProductBrief("On és «Redirigeix ara» amb el teclat obert a Android?"); !strings.Contains(b, "gregal-rectificacions:") || !strings.Contains(b, "teclat ocupa") {
		t.Fatal("missing wind guide: rectificacions")
	}
}

func TestWindAndroidCreateMenuDiscovery(t *testing.T) {
	if b := ProductBrief("On és el botó Crea per programar en una carpeta a Android?"); !strings.Contains(b, "gregal-menus:") || !strings.Contains(b, "per sobre del llapis") {
		t.Fatal("missing wind guide: menus")
	}
}

func TestCalaDiscovery(t *testing.T) {
	for _, q := range []string{"Quina tipografia fa servir l’escriptori de Gregal?", "Which font does the Gregal desktop app use?", "Quina és la tipografia del web?", "Can I use the same font on Android?"} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-tipografia:") || !strings.Contains(brief, "Gregal Sans Cala 1.1") {
			t.Error(q)
		}
	}
}

func TestLargeWindDiscovery(t *testing.T) {
	t.Setenv("GREGAL_SKILL_INDEX_CHARS", "4000")
	var cat []Skill
	own := map[string]bool{}
	for i := range 90 {
		name := fmt.Sprintf("example-procedure-%d", i)
		cat = append(cat, Skill{Nom: name, Descripcio: strings.Repeat("x", 100)})
		own[name] = true
	}
	index := WindIndex(cat, own)
	if len([]rune(index)) > 4000 || strings.Count(index, "- example-procedure-") != len(cat) {
		t.Fatal("own names missing or budget exceeded")
	}
	cat = []Skill{{Nom: "project-workflow"}, {Nom: "project"}}
	if !strings.Contains(RankedSearch(cat, "project", nil, nil, 1), "- project:") {
		t.Fatal("missing exact result")
	}
	hits := MatchProcedures(cat, "Aplica la skill project-workflow", ProcedureOptions{Own: map[string]bool{"project": true}})
	if len(hits) == 0 || hits[0].Nom != "project-workflow" {
		t.Fatal("shorter prefix won")
	}
}

func TestDesktopCodeHelp(t *testing.T) {
	for _, question := range []string{
		"Com puc pausar la cua de missatges mentre programo a l’escriptori?",
		"Com puc triar fitxers per fer un commit parcial sense pujar la memòria?",
		"How do I select files to include in a commit?",
		"Quines línies canvien si trio Permet un cop en una edició?",
	} {
		b := ProductBrief(question)
		if !strings.Contains(b, "gregal-codi:") || !strings.Contains(b, "Alt + Retorn") || !strings.Contains(b, "canvis marcats") {
			t.Fatalf("missing code guide for %q", question)
		}
	}
}

func TestSessionDurationAndOwnerPreviewDiscovery(t *testing.T) {
	for q, want := range map[string]string{
		"Cal confirmar la prova obligatòria d’un objectiu en segon pla?":                "persistent",
		"Per què surt el primer missatge com a títol del xat?":                          "sessions",
		"How does Gregal choose a session title?":                                       "sessions",
		"Per què hi posa sis hores de feina si el mòbil estava desconnectat?":           "sessions",
		"Com obro la web que acabo de fer sense publicar-la?":                           "webs",
		"How do I open a private preview from chat?":                                    "webs",
		"Puc fer una captura horitzontal si no tinc permís per al navegador compartit?": "webs",
	} {
		if !strings.Contains(ProductBrief(q), "gregal-"+want+":") {
			t.Errorf("missing %s guide for %q", want, q)
		}
	}
}

func TestReleaseWatchHelp(t *testing.T) {
	for _, q := range []string{"Per què rebo avisos de versions que ja tinc?", "Do GitHub releases show my installed version?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-versions:") || !strings.Contains(b, "versió instal·lada") {
			t.Errorf("missing release watch guide for %q", q)
		}
	}
}

func TestGameQualityHelp(t *testing.T) {
	for _, q := range []string{"Com puc provar un joc en vertical i horitzontal?", "Does a playtest check game controls?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-jocs:") || !strings.Contains(b, "PASS") || !strings.Contains(b, "poses") {
			t.Errorf("missing game checks for %q", q)
		}
	}
}

func TestCodePlanHelp(t *testing.T) {
	for _, q := range []string{"Com funciona el pla tècnic a Codi?", "Does Gregal run an independent review?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-qualitat-codi:") || !strings.Contains(b, "tres revisions") {
			t.Errorf("missing code review guide for %q", q)
		}
	}
}
