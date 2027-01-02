package skills

import (
	"fmt"
	"strings"
	"testing"
)

func TestChatRecallGuide(t *testing.T) {
	for _, q := range []string{"Com funciona la memòria selectiva?", "How does selective memory work?"} {
		if !strings.Contains(ProductBrief(q), "gregal-memoria-selectiva:") {
			t.Error(q)
		}
	}
}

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
	if got := ProductBrief("Codi es queda encallat en un bucle quan llegeix fitxers numerats?"); !strings.Contains(got, "fitxer o interval") {
		t.Error("missing numbered read guidance")
	}
	for _, question := range []string{"Per què el vent s'ha quedat encallat en un bucle?", "How do I resume after a loop?", "Què faig amb una prova fallida?", "El vent està encallat llegint el mateix fitxer, què faig?"} {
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

func TestContextWindowDiscovery(t *testing.T) {
	for _, q := range []string{
		"Per què em compacta el context cada pas amb DeepSeek?",
		"How big is the context window of the model I picked?",
		"Quin context té DeepSeek V4.1 Flash?",
		"Why does «Context compactat automàticament» appear after every tool?",
	} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-context:") || !strings.Contains(brief, "1.000.000") {
			t.Errorf("missing context guidance for %q: %s", q, brief)
		}
	}
}

func TestDocumentToolContextDiscovery(t *testing.T) {
	for _, q := range []string{
		"Per què no surten les eines d'Office en una tasca de codi?",
		"Why are Office tools hidden until I mention a document?",
		"Com puc estalviar context en una tasca normal?",
	} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-context:") || !strings.Contains(brief, "només s'ensenyen") {
			t.Errorf("missing document tool context guidance for %q: %s", q, brief)
		}
	}
}

func TestPermissionAllowRulesDiscovery(t *testing.T) {
	for _, q := range []string{
		"Com puc fer que Codi no em demani permís per fer git push en una release?",
		"Can I pre-approve gh release upload in the config?",
		"On es configuren les regles allow dels permisos?",
	} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-permisos:") || !strings.Contains(brief, "consentiment previ") {
			t.Errorf("missing permission allow rules guidance for %q: %s", q, brief)
		}
	}
}

func TestAndroidChatKeyboardDiscovery(t *testing.T) {
	for _, q := range []string{
		"Com puc amagar el teclat quan faig scroll a Android?",
		"How do I hide the keyboard when scrolling a chat?",
		"Quan arrossego el fil el teclat no es tanca",
		"Com puc fer que el text passi per sota la barra superior?",
		"How do I let chat text scroll under the top bar?",
	} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-xat-android:") || !strings.Contains(b, "arrossegues el fil") {
			t.Errorf("missing Android chat guidance for %q: %s", q, b)
		}
		if strings.Contains(q, "sota") || strings.Contains(q, "under") {
			if !strings.Contains(b, "passar el text per sota") {
				t.Errorf("missing top bar guidance for %q: %s", q, b)
			}
		}
	}
}

func TestMistralNanoGuideDiscovery(t *testing.T) {
	for _, q := range []string{
		"Com millorar Mistral Nano local?",
		"Per què Mistral Nano fa servir el perfil compacte?",
		"Which harness works best for Mistral 5 Nano?",
	} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-mistral-nano:") || !strings.Contains(brief, "perfil compacte") {
			t.Errorf("missing Mistral Nano guidance for %q: %s", q, brief)
		}
	}
}

func TestNewChatWhileWorkingDiscovery(t *testing.T) {
	for _, q := range []string{
		"Què passa si premo el botó + mentre Codi treballa?",
		"What happens if I start a new chat while the agent is working?",
		"El botó + dona error perquè hi ha una tasca en marxa",
		"Què passa amb el text que he escrit si premo +?",
	} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-codi:") || !strings.Contains(brief, "conversa nova") {
			t.Errorf("missing new chat guidance for %q: %s", q, brief)
		}
	}
}

func TestCodiComposerDiscovery(t *testing.T) {
	for _, q := range []string{
		"Com s'esborra el text del compositor de Codi a Android?",
		"El camp d'escriure de Codi creix si escric diverses línies?",
		"On es veuen els adjunts de Codi abans d'enviar?",
		"Com amplio el camp d'escriure de Codi?",
		"How do I clear the Codi composer text?",
	} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-codi:") || !strings.Contains(b, "vuit línies") || !strings.Contains(b, "adjunts") || !strings.Contains(b, "pantalla completa") {
			t.Errorf("missing composition guidance for %q: %s", q, b)
		}
	}
}

func TestCodiHeaderDiscovery(t *testing.T) {
	for _, q := range []string{
		"On és la fletxa enrere del mode Codi a Android?",
		"Com torno als xats del projecte des de Codi a Android?",
		"How do I go back in Code mode on Android?",
		"How do I open the project chats in Code mode?",
		"On puc veure tots els xats i altres projectes des d'un xat de Codi a Android?",
	} {
		if b := ProductBrief(q); !strings.Contains(b, "gregal-codi:") || !strings.Contains(b, "Portada de Codi") || !strings.Contains(b, "Tots els xats") || !strings.Contains(b, "píndola") {
			t.Errorf("missing Code header guidance for %q: %s", q, b)
		}
	}
}

func TestCodeFinalResponseDiscovery(t *testing.T) {
	b := ProductBrief("Com respon Codi en acabar una tasca?")
	if !strings.Contains(b, "gregal-codi:") || !strings.Contains(b, "resposta curta i estructurada") {
		t.Fatalf("missing Codi final response guidance: %s", b)
	}
}

func TestModelNamesDiscovery(t *testing.T) {
	for _, q := range []string{
		"Per què no surt Hy4.1 Flash al selector?",
		"Why is the model name Hy4.1 Flash instead of the id?",
		"D’on surt el nom dels models?",
	} {
		if brief := ProductBrief(q); !strings.Contains(brief, "gregal-models:") || !strings.Contains(brief, "camp `name`") {
			t.Errorf("missing model names guidance for %q: %s", q, brief)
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

func TestAndroidEngineGuide(t *testing.T) {
	for _, q := range []string{"Com instal·lo el motor local a Android?", "How do I install the Android local engine?"} {
		if !strings.Contains(ProductBrief(q), "gregal-android-motor:") {
			t.Error(q)
		}
	}
}

func TestAndroidModeMenu(t *testing.T) {
	for _, q := range []string{"Com canvio el mode normal a Android?", "How do I change normal mode?"} {
		if brief := ProductBrief(q); !strings.Contains(brief, "Obrir-lo no canvia el mode") || !strings.Contains(brief, "bombolla de diàleg") {
			t.Error(q)
		}
	}
}

func TestModeIconDiscovery(t *testing.T) {
	for _, q := range []string{"Quina icona em diu quin mode està actiu als Vents?", "Which mode is active in the composer icons?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-persistent:") || !strings.Contains(b, "icona") || !strings.Contains(b, "tooltip") {
			t.Errorf("missing mode icon guide for %q: %s", q, b)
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

func TestChatMenuHelp(t *testing.T) {
	brief := ChatProductBrief("Com funcionen les eines sota demanda de Gregal?")
	if !strings.Contains(brief, "load_tool") || len(brief) > 3200 {
		t.Errorf("chat guidance: %d bytes", len(brief))
	}
	for _, q := range []string{"Com funcionen les eines sota demanda?", "What goes into the chat prompt?"} {
		if !strings.Contains(ProductBrief(q), "load_tool") {
			t.Error(q)
		}
	}
}

func TestNewsWatchHelp(t *testing.T) {
	for _, q := range []string{"Per què rebo notícies antigues?", "Why am I getting old news?"} {
		if !strings.Contains(ProductBrief(q), "gregal-novetats:") {
			t.Error(q)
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
	for _, q := range []string{"Com comprovo el mapa de tocs en una prova tàctil d’Android?", "Com puc provar un joc en vertical i horitzontal?", "Does a playtest check game controls?", "Què comprova Gregal en reprendre la partida?", "Puc veure els dos gestos en una prova tàctil d’Android?", "How does a playtest capture two taps?", "Com es comprova la mida en dp en una prova tàctil?", "En reprendre la partida puc comparar les dues captures?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-jocs:") || !strings.Contains(b, "PASS") || !strings.Contains(b, "poses") {
			t.Errorf("missing game checks for %q", q)
		}
	}
}

func TestCodePlanHelp(t *testing.T) {
	for _, q := range []string{"Com funciona el pla tècnic a Codi?", "Does Gregal run an independent review?", "Com dono un encàrrec en un fitxer a Gregal?", "Can you work from my project brief?", "Com contrasta els dies de la setmana una revisió independent?", "What if the test runner is missing during the independent review?", "Com funciona el diagnòstic de Kotlin?", "El diagnòstic de Kotlin detecta càlculs que barregen Double i Float?", "Can code quality checks catch a Float and Double mismatch in Kotlin?", "El diagnòstic de Kotlin avisa si deso a cada fotograma?", "Can code quality checks flag a drifting Float clock?", "How does Gregal protect code quality after an ambiguous edit?", "Why did the independent review say no tests ran?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-qualitat-codi:") || !strings.Contains(b, "tres revisions") || !strings.Contains(b, "coerceIn") || !strings.Contains(b, "rellotge Float") {
			t.Errorf("missing code review guide for %q", q)
		}
	}
}

func TestRepairRecordAndPlanHelp(t *testing.T) {
	for _, q := range []string{
		"En un encàrrec d'un sol enviament, la revisió independent prepara un pla tècnic separat?",
		"Does the independent review of a one-shot task get a technical plan?",
		"Què passa amb les captures fallides després d'una reparació a la revisió independent?",
		"Can the independent review see failed attempts and the elapsed time?",
		"Es conserven les captures anteriors a la reparació a la revisió independent?",
		"Does the independent review keep rejected screenshots so the fix can be compared?",
	} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-qualitat-codi:") || !strings.Contains(b, "un sol enviament") || !strings.Contains(b, "reparació") {
			t.Errorf("missing repair record guide for %q", q)
		}
	}
}

func TestVisualProgressGuide(t *testing.T) {
	for _, question := range []string{"Com puc comparar captures d’un gest després d’instal·lar l’APK a l’emulador?", "Com puc comparar captures al xat de Codi?", "Can Gregal generate local artwork for a web project?", "Com puc fer variants d’imatges en local per al meu joc?", "Puc fer variants d’imatges del mateix personatge per animar-lo?", "Can I make local artwork of the same character in different poses?", "Puc fer una web sense generar imatges?", "Can I make a site without generating images?", "Què és el progrés visual?", "Can I compare screenshots in Gregal?", "Puc comparar captures del web per veure si talla la imatge en mòbil?", "Can I compare screenshots from the emulator after installing my APK?", "Puc fer imatges en local amb fons transparent?", "How do I use transparent local artwork for a character?", "Puc comparar captures per revisar l’espai entre els camps en mòbil?", "Can I compare screenshots to check mobile field spacing?", "Com puc comparar captures per saber quina part de la imatge queda tapada?", "Can I compare screenshots to see which part of the image is covered?", "Puc comparar captures del formulari si els controls queden petits?", "Can I compare screenshots to check small mobile controls?", "Quantes postures puc fer amb imatges en local per a un joc?", "How many poses can I generate with local artwork in a game?", "Com es mesura la inclinació de les imatges en local?", "Does transparent local artwork report the silhouette angle?"} {
		got := ProductBrief(question)
		if !strings.Contains(got, "gregal-progres-visual:") || !strings.Contains(got, "local_art") || !strings.Contains(got, "Compara") || !strings.Contains(got, "flex-basis") || !strings.Contains(got, "dos intents addicionals") || !strings.Contains(got, "franja es veu") || !strings.Contains(got, "32 píxels CSS") || !strings.Contains(got, "inclinació") {
			t.Fatal(question)
		}
	}
}

func TestSuiteClaimGuide(t *testing.T) {
	guide := ProductBrief("Cal repetir la verificació si la compilació ha acabat bé però Gregal diu que falten proves?")
	if !strings.Contains(guide, "gregal-verificacio-codi:") || !strings.Contains(guide, "no acredita una suite") {
		t.Fatal("missing test evidence guidance")
	}
}

func TestShellExampleGuide(t *testing.T) {
	guide := ProductBrief("Cal repetir la verificació si el terminal només mostra un exemple de com executar les proves?")
	if !strings.Contains(guide, "gregal-verificacio-codi:") || !strings.Contains(guide, "text imprès") {
		t.Fatal("missing example guidance")
	}
}

func TestCheckDeliveryGuide(t *testing.T) {
	for _, q := range []string{"Cal repetir la verificació si només falta la captura del web?", "Do I need to rerun the check after taking a screenshot?", "Com carrega les eines quan li dic que acabi quan passin les proves?", "Puc demanar que acabi quan passin les proves?", "Can Gregal finish when the tests pass?", "Si li dic que acabi quan passin les proves, es manté el nivell de raonament?", "Can local edits start faster if I ask to stop after verification?", "Com s’emplena un camp de data al navegador?", "Can Gregal test a date field in a form?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-verificacio-codi:") || !strings.Contains(b, "/verify") || !strings.Contains(b, "primera edició directa") {
			t.Fatal(q)
		}
	}
}

func TestJSONBodyGuide(t *testing.T) {
	for _, q := range []string{"Per què surt un avís de segon valor JSON en editar l’endpoint?", "Why did I get a JSON warning about a second JSON value in the request body?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-cos-json:") || !strings.Contains(b, "http.Request.Body") {
			t.Fatal(q)
		}
	}
}

func TestGameSceneHelp(t *testing.T) {
	for _, q := range []string{"Com localitza els punts 2D al dibuix d’un joc?", "How does Gregal locate game landmarks?", "Com puc provar un joc si el rellotge es queda aturat?", "How can I test a game clock at different update rates?", "Com reviso la postura del personatge durant la prova tàctil?", "Can you check the game pose during a playtest?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-jocs:") || !strings.Contains(b, "coordenades aproximades") || !strings.Contains(b, "contacte de les mans") {
			t.Error(q)
		}
	}
}

func TestVisualLiveHelp(t *testing.T) {
	for _, q := range []string{"Puc seguir les imatges quan Gregal treballa?", "Amb les imatges en directe he d’esperar que les acabi totes?", "Puc veure el nom del fitxer a la galeria en directe?", "Can I see PNG filenames in live previews?", "Com activo les captures en directe?", "How do live previews work in Gregal?", "Can I follow the latest image while comparing?", "Com puc fixar una imatge al mosaic?", "Can I pin a preview when comparing?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-directe-codi:") || !strings.Contains(b, "En directe") || !strings.Contains(b, "L’avís no envia") || !strings.Contains(b, "xinxeta") {
			t.Error(q)
		}
	}
}

func TestDesignDecisionsGuide(t *testing.T) {
	for _, q := range []string{"Com delego les decisions de disseny a Codi?", "Who makes design decisions in a prototype?"} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-decisions-codi:") || !strings.Contains(b, "decide") {
			t.Fatal(q)
		}
	}
}

func TestProjectIconGuideDiscovery(t *testing.T) {
	for _, q := range []string{
		"D'on surt la icona del projecte a la barra lateral?",
		"Per què el meu projecte no té icona a la barra lateral?",
		"Where does the project icon in the sidebar come from?",
		"Per què no surt el favicon del meu web com a icona?",
		"Quina icona de l'app d'Android fa servir l'escriptori?",
		"Can the desktop app show my Android launcher icon?",
		"On veig la icona del projecte a la portada de Codi d’Android?",
		"Per què no surt la icona de gregal-live a la barra lateral?",
	} {
		b := ProductBrief(q)
		if !strings.Contains(b, "gregal-icones-projecte:") || !strings.Contains(b, "favicon") || !strings.Contains(b, "portada de Codi") {
			t.Errorf("missing project icon guide for %q", q)
		}
	}
	if b := ProductBrief("Bon dia!"); strings.Contains(b, "gregal-icones-projecte") {
		t.Fatal("unrelated prompt")
	}
}

func TestChatProductBriefKeepsGenericRequestsClean(t *testing.T) {
	for _, q := range []string{"Respon només amb el preu de les entrades", "Correcció, ara són set."} {
		if got := ChatProductBrief(q); got != "" {
			t.Fatal(got)
		}
	}
	for _, q := range []string{"Com funciona el cache hit de Gregal?", "Explain cache hit in Gregal."} {
		got := ChatProductBrief(q)
		if !strings.Contains(got, "reutilitzar el prefix") || strings.Contains(got, "gregal-codi") {
			t.Fatal(got)
		}
	}
}

func TestAndroidThinkingBulbGuide(t *testing.T) {
	for _, q := range []string{"On és la bombeta del nivell de thinking?", "Where is the thinking bulb on Android?"} {
		if got := ProductBrief(q); !strings.Contains(got, "gregal-bombeta:") || !strings.Contains(got, "a la dreta del model") {
			t.Error(q)
		}
	}
}

func TestPartialTurnGuide(t *testing.T) {
	for _, q := range []string{"Per què surt torn inacabat?", "How do I resume from summary?", "Torna a intentar-ho", "Try again"} {
		if !strings.Contains(ProductBrief(q), "gregal-reprendre:") {
			t.Error(q)
		}
	}
}

func TestComposerModeIcons(t *testing.T) {
	for _, q := range []string{"On són les icones del mode al xat?", "Where are the mode selector icons?"} {
		if got := ProductBrief(q); !strings.Contains(got, "gregal-persistent:") || !strings.Contains(got, "una fila") {
			t.Error(q)
		}
	}
}
