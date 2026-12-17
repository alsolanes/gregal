package xyz.solanes.gregal

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue

/** Claus només-mòbil (aparellament, cua, avisos...). Manual: la web no les té.
 *  Paritat ca/en a mà, com exigeix la identitat. */
val STR_APP_CA: Map<String, String> = mapOf(
    // Xats dels vents: fons, bombolles i text (WindChatLook.kt).
    "app.look.wallpaper" to "Fons dels xats",
    "app.look.wallpaperAllHelp" to "Darrere de totes les converses amb els vents. Cada vent pot tenir el seu des del seu xat (… › Fons del xat).",
    "app.look.wallpaperMenu" to "Fons del xat",
    "app.look.wallpaperFor" to "Fons del xat amb %s",
    "app.look.wallpaperHelp" to "Només per a aquesta conversa. La foto es queda al mòbil.",
    "app.look.wallpaperInherit" to "Com a tots els xats",
    "app.look.wallpaper.none" to "Cap",
    "app.look.wallpaper.marea" to "Marea",
    "app.look.wallpaper.alba" to "Alba",
    "app.look.wallpaper.posta" to "Posta",
    "app.look.wallpaper.nit" to "Nit",
    "app.look.wallpaper.sorra" to "Sorra",
    "app.look.wallpaper.photo" to "Foto",
    "app.look.veil" to "Vel damunt la foto",
    "app.look.veilHelp" to "Més vel, la foto més suau i el text més fàcil de llegir.",
    "app.look.bubbles" to "Les teves bombolles",
    "app.look.bubbles.suau" to "Discretes",
    "app.look.bubbles.color" to "Del color del vent",
    "app.look.text" to "Mida del text",
    "app.look.text.petita" to "Petita",
    "app.look.text.normal" to "Normal",
    "app.look.text.gran" to "Gran",
    "app.look.dense" to "Compacte",
    "app.look.denseHelp" to "Menys aire entre missatges: hi caben més a la pantalla.",
    // La foto d'un vent (WindPhoto.kt).
    "app.photo.set" to "Posa-li una foto",
    "app.photo.change" to "Canvia la foto",
    "app.photo.remove" to "Treu la foto",
    "app.photo.cropTitle" to "Retalla la foto",
    "app.photo.cropHelp" to "Mou-la amb un dit i apropa-la amb dos: el que queda dins del cercle és la seva cara.",
    "app.photo.cancel" to "Cancel·la",
    "app.photo.save" to "Desa",
    "app.photo.failed" to "No s’ha pogut canviar la foto del vent: %s",
    // Treballa sol (WindAutonomy.kt).
    "app.autonomous.menu" to "Treballa sol",
    "app.persistent.menu" to "Tasca persistent",
    "app.autonomous.title" to "Deixar que %s treballi sol?",
    "app.autonomous.what" to "En aquesta conversa no et demanarà permís per a cada pas ni et farà preguntes: decidirà ell i al final et dirà què ha suposat. És per fer un projecte sencer d’una tirada.",
    "app.autonomous.still" to "Continuarà preguntant abans d’instal·lar programes, esborrar fora del projecte, publicar una web en públic per primer cop o obrir-la a internet, i quan ho diguin les teves regles.",
    "app.autonomous.cost" to "Pot fer moltes crides al model. L’aturaràs quan vulguis amb «Atura», sempre a la vista.",
    "app.autonomous.on" to "Que treballi sol",
    "app.autonomous.off" to "Desactiva",
    "app.autonomous.working" to "Treballa sol, sense preguntar",
    "app.autonomous.ready" to "Treballa sol: no et demanarà permís",
    "app.library.title" to "Biblioteca de {vents}",
    "app.library.about" to "Identitat i informació desades. No és una còpia de les converses; arxivar no atura necessàriament els plans.",
    "app.library.archive" to "Arxivats i recuperats",
    "app.library.active" to "Actius",
    "app.library.history" to "Versions",
    "app.library.kind.archived" to "Arxivat",
    "app.library.kind.recovered" to "Recuperat",
    "app.library.kind.active" to "Actiu",
    "app.library.kind.version" to "Versió d’informació",
    "app.library.kind.unknown" to "Registre",
    "app.library.empty" to "No hi ha registres en aquest filtre.",
    "app.library.loading" to "Carregant la biblioteca…",
    "app.library.loadError" to "No s’ha pogut carregar la biblioteca. Torna-hi; si el servidor és antic, cal actualitzar-lo per fer servir aquesta funció.",
    "app.library.retry" to "Torna-hi",
    "app.library.close" to "Tanca",
    "app.library.back" to "Enrere",
    "app.library.refresh" to "Actualitza",
    "app.library.inspect" to "Consulta",
    "app.library.memory" to "Memòria d’aquest {vent}",
    "app.library.knowledge" to "Coneixement del tema",
    "app.library.skills" to "Habilitats detallades",
    "app.library.persona" to "Personalitat",
    "app.library.noContent" to "Sense contingut desat.",
    "app.library.restore" to "Recupera el {vent}",
    "app.library.restoreConfirm" to "Vols tornar a activar %1\$s amb la identitat i la informació d’aquest registre? No es duplica un {vent} ja actiu.",
    "app.library.assign" to "Assigna informació…",
    "app.library.target" to "Tria un altre {vent} actiu",
    "app.library.memoryOption" to "Memòria",
    "app.library.knowledgeOption" to "Coneixement i habilitats",
    "app.library.assignConfirm" to "Assignar la informació seleccionada de %1\$s a %2\$s? Es combina amb la que ja té; es desa una versió anterior.",
    "app.library.confirm" to "Confirma",
    "app.library.cancel" to "Ara no",
    "app.library.pending" to "Comprovant i desant…",
    "app.library.success" to "Canvi comprovat al servidor.",
    "app.library.saveError" to "No s’ha pogut confirmar el canvi. La selecció es conserva; torna-ho a provar per comprovar l’estat real.",
    "app.library.conflict" to "Hi ha un conflicte d’identitat o d’habilitats. Actualitza la biblioteca i revisa el registre; no s’ha confirmat el canvi.",
    "app.library.changed" to "El registre o el destinatari ha canviat. Torna a la llista, actualitza i revisa’l abans de confirmar.",
    "app.library.noTargets" to "Cal un altre {vent} actiu per assignar informació.",
    "app.library.versionHint" to "Instantània d’informació: es pot consultar o assignar, però no recuperar com una identitat.",
    "app.library.identityActive" to "Aquesta identitat ja és activa. Pots assignar la informació a un altre {vent}.",
    "app.programats.title" to "Programats",
    "app.programats.empty" to "Cap missatge programat",
    "app.programats.emptyHelp" to "Demana a un {vent} que t\u2019avisi d\u2019alguna cosa, o enc\u00e9n el seu cor al perfil.",
    "app.programats.reminders" to "Avisos pendents",
    "app.programats.hearts" to "Cors que vigilen",
    "app.programats.stats" to "ESTAD\u00cdSTIQUES",
    "app.programats.next" to "Pr\u00f2xima mirada: %s",
    "app.programats.overdue" to "Tocava %s: mirar\u00e0 quan el servidor torni a estar en marxa",
    "app.programats.statLine" to "%s mirades · %s avisos · %s silencis · parla el %s%%",
    "app.programats.open" to "Programats",
    "app.rutines.title" to "Rutines dels {vents}",
    "app.rutines.new" to "Nova rutina",
    "app.rutines.delete" to "Esborra",
    "app.rutines.deleteConfirmTitle" to "Esborrar la rutina?",
    "app.rutines.deleteConfirmBody" to "La rutina deixarà de funcionar i no es pot recuperar.",
    "app.rutines.newHelp" to "Quan toqui, el {vent} obrirà un torn de veres: podrà buscar al web, pensar i parlar — o callar si no hi ha res que valgui la pena.",
    "app.rutines.wind" to "{Vent}",
    "app.rutines.when" to "Quan",
    "app.rutines.daily" to "Cada dia",
    "app.rutines.interval" to "Cada poques hores",
    "app.rutines.each" to "cada %1 h",
    "app.rutines.timeLabel" to "Hora (HH:MM)",
    "app.rutines.hoursLabel" to "Hores entre execucions",
    "app.rutines.promptLabel" to "Què ha de mirar?",
    "app.rutines.cancel" to "Cancel·la",
    "app.rutines.create" to "Crea",
    "app.rutines.createFail" to "No he pogut crear la rutina",
    "app.programats.loadFail" to "No he pogut carregar els programats",
        "prefs.ventsName" to "Com els vols dir",
    "prefs.ventsNameHelp" to "Si prefereixes anomenar-los d’una altra manera, escriu-ho aquí. En minúscules: la frase ja hi posa la majúscula quan toca. Buit vol dir «Vent» i «Vents».",
    "prefs.ventsNameSing" to "Un (Vent)",
    "prefs.ventsNamePlur" to "Molts (Vents)",
    "prefs.ventsNameSave" to "Desa els noms",
    "prefs.ventsNameSaved" to "Desats.",
    "prefs.ventsNameReset" to "Torna-hi",
    "app.prefs.userName" to "Com et dius",
    "app.prefs.userNameHelp" to "Es veu al peu del calaix, amb les teves inicials.",
    "app.prefs.userColor" to "Color de l’avatar",
    "app.prefs.userSave" to "Desa",
    "app.prefs.userSaved" to "Desat.",
    "app.prefs.userSaveFailed" to "No s’ha pogut desar el perfil: %s",
    "app.prefs.userPhoto" to "Foto de l’avatar",
    "app.prefs.userPhotoHelp" to "En fem un quadrat pel mig. Sense foto, les inicials.",
    "app.prefs.userPhotoUpload" to "Puja una foto",
    "app.prefs.userPhotoRemove" to "Treu la foto",
    "app.prefs.userPhotoBad" to "Ha de ser una imatge que el mòbil sàpiga llegir.",
    "app.prefs.userPhotoFailed" to "No s’ha pogut canviar la foto: %s",
    "collective.title" to "Com vols dir als teus ajudants?",
    "collective.help" to "No és el nom de cadascun, sinó el de tots plegats. L'app els anomenarà així i els noms que et proposi per a cada ajudant nou hi encaixaran.",
    "collective.other" to "Un altre nom",
    "collective.otherHint" to "Pirates, bruixes, gnoms… el que vulguis",
    "collective.ok" to "Endavant",
    "collective.laterButton" to "Ara no",
    "collective.later" to "Cap problema. Ho pots canviar quan vulguis a Configuració → «Com els vols dir».",
"prefs.vents" to "{Vents}",
    "prefs.capHome" to "Posa el Ventet a l’inici",
    "prefs.capHomeHelp" to "Si ho deixes apagat, les converses ocupen primer lloc i el Ventet continua al menú.",
    "prefs.glass" to "Vidre",
    "prefs.glassHelp" to "Superfícies translúcides damunt d'un fons amb llum que es mou a poc a poc.",
    "prefs.motion" to "Moviment expressiu",
    "prefs.motionHelp" to "Els vents respiren, parpellegen, suren, miren al voltant i segueixen la inclinació del mòbil. Apaga-ho per tenir les cares quietes; el treball real sempre es mostra.",
    "winds.avatars" to "Avatars",
    "winds.avatarsHelp" to "Un estil per a tots els vents, o Lliure perquè cada vent triï el seu.",
    "winds.avatar" to "Avatar",
    "winds.avatarFolk" to "Llegendes",
    "winds.avatarCares" to "Cares",
    "winds.avatarEsperit" to "Esperit de vent",
    "winds.avatarCap" to "Cap de vent",
    "winds.avatarRosa" to "Rosa de rellotge",
    "winds.avatarMapa" to "Mapa de vent",
    "winds.avatarMinairo" to "Minairons",
    "winds.avatarPelut" to "Pelut",
    "winds.avatarFree" to "Lliure",
    "winds.avatarServerOld" to "La versió de Gregal del servidor no coneix aquest estil. Actualitza Gregal al servidor.",
    "winds.avatarThemeInUse" to "Tots els vents es dibuixen amb «%s». Es canvia a Configuració › Avatars.",
    "winds.barretina" to "Barretina",
    "winds.barretinaAuto" to "Automàtica",
    "winds.barretinaV" to "Vermella",
    "winds.barretinaM" to "Morada",
    "winds.barretinaF" to "Verd fosc",
    "winds.barretinaO" to "Mostassa",
    "winds.barretinaB" to "Blau marí",
    "winds.barretinaG" to "Granat",
        "app.wiki.open" to "Wiki dels {vents}",        "app.wiki.title" to "Wiki dels {vents}",        "app.wiki.empty" to "Encara no hi ha pàgines",        "app.wiki.emptyHelp" to "Resumeix una conversa o demana-li a un {vent} que escrigui una pàgina.",        "app.wiki.summarize" to "Resumeix a la wiki",        "app.wiki.summarizing" to "Escrivint el resum…",        "app.wiki.summarizeDone" to "Resum desat a la wiki",        "app.wiki.summarizeFail" to "No s'ha pogut escriure el resum",        "app.wiki.delete" to "Esborra la pàgina",        "app.wiki.updated" to "Actualitzada",    "app.vents.expertTitle" to "Encara no és expert?",
        "app.wiki.loadFail" to "No he pogut carregar la wiki",
    "app.vents.expertHelp" to "Pot estudiar el seu tema (%s) i guardar-ho com a coneixement propi.",
    "app.vents.expertGo" to "Fes-te expert",
    "app.vents.expertStudying" to "S'està fent expert…",
    "app.vents.expertStudyingHelp" to "Cercant i llegint sobre: %s",
    "app.vents.expertDone" to "Ja és expert!",
    "app.vents.expertDoneHelp" to "Ha après coses noves sobre: %s",
    "app.vents.expertAgain" to "Actualitza",
    "app.vents.startFromScratch" to "Comença de zero",
    "app.vents.changePreset" to "Tria una altra carona",
    "app.vents.back" to "Enrere",
    "app.vents.close" to "Tanca",
    "app.vents.send" to "Envia",
    "app.vents.profile" to "Perfil del {vent}",
    "app.vents.members" to "Participants i perfils",
    "app.vents.saveChanges" to "Desa els canvis",
    "app.vents.saving" to "Desant…",
    "app.vents.saveError" to "No s’ha pogut desar. Els canvis continuen aquí; torna-ho a provar.",
    "app.vents.suggestError" to "Ara no s’ha pogut completar amb IA. Pots editar-ho o tornar-ho a provar.",
    "app.vents.describe" to "Descriu el teu {vent}",
    "app.vents.describeHint" to "Per exemple: un {vent} que m’ajudi amb receptes de temporada",
    "app.vents.describeGo" to "Proposa",
    "app.vents.galleryTitle" to "Quin {vent} et fa companyia?",
    "app.vents.galleryHelp" to "Tria una carona per començar. Després, fes-la ben teva.",
    "app.vents.makeYours" to "Dona-li el teu toc",
    "app.vents.detailsHelp" to "El nom, el tema i la manera de ser.",
    "app.vents.personality" to "Personalitat",
    "app.vents.behindScenes" to "Instruccions i ofici",
    "app.vents.behindScenesHelp" to "Com li has dit que sigui i el que ha estudiat.",
    "app.vents.homeAll" to "Tots",
    "app.vents.more" to "Més",
    "app.vents.menu.profile" to "Perfil",
    "app.vents.menu.threads" to "Fils",
    "app.vents.menu.wiki" to "Desa a la wiki",
    "app.vents.failedSay" to "No he pogut arribar-hi",
    "app.vents.customize" to "Personalitza la carona",
    "app.vents.colorChoice" to "Color %s",
    "app.vents.chatName" to "Nom de la conversa",
    "app.vents.pickChat" to "Tria un {vent} per començar.",
    "app.vents.pickGroup" to "Tria almenys dos {vents} per a la conversa en grup.",
    "app.vents.groupHelpTitle" to "Com funciona aquest grup",
    "app.vents.groupHelpTalk" to "• Pregunta o opina: tots hi diuen la seva, com en una conversa. Dues perspectives, una resposta.",
    "app.vents.groupHelpBuild" to "• Demana que programin o arreglin alguna cosa: el grup es reparteix la feina — un construeix, un altre revisa la feina de veritat.",
    "app.vents.groupHelpOne" to "• Un sol {vent} (xat individual) és per a preguntes tancades: més ràpid i prou.",
    "app.vents.gridThinking" to "està pensant…",
    "app.vents.gridOnline" to "en línia",
    "app.vents.gridSearching" to "està cercant…",
    "app.vents.gridWriting" to "està escrivint…",
    "app.vents.gridWorking" to "està treballant…",
    "app.vents.gridDiscussing" to "està debatent…",
    "app.vents.gridNews" to "té una novetat per a tu",
    "app.vents.rotVoices" to "%1\$s veus",
    "app.vents.rotThinking" to "estan pensant…",
    "app.vents.knowsAbout" to "Sap de: %1\$s",
    "app.vents.needWind" to "Primer, crea un {vent} amb el menú +. Després podreu començar a xerrar.",
    "app.vents.startChat" to "Comença la conversa",
    "app.vents.favorites" to "Preferits",
    "app.vents.allChats" to "Converses",
    "app.vents.sections" to "Seccions",
    "app.vents.sectionsEmpty" to "Encara no has creat cap secció.",
    "app.vents.newSection" to "Secció nova",
    "app.vents.newSectionName" to "Nom de la secció",
    "app.vents.createSection" to "Crea",
    "app.vents.toSection" to "Afegeix a una secció",
    "app.vents.threadHello" to "Aquest és el vostre espai: %s. Comencem amb un hola?",
    "app.vents.emptyChatTitle" to "Encara no heu parlat",
    "app.vents.handoffFrom" to "Encàrrec de %s",
    "app.vents.emptyThreadTitle" to "Aquest espai és nou",
    "app.vents.windSpeaker" to "{Vent}",
    "app.vents.character" to "Caràcter",
    "app.vents.memory" to "Memòria",
    "app.vents.activity" to "Activitat",
    "app.vents.plans" to "Plans",
    "app.vents.retry" to "Torna-ho a provar",
    "app.vents.transferToServer" to "Continua al servidor",
    "app.vents.cards" to "Fitxes",
    "app.vents.transferConfirm" to "Es copiarà la conversa al servidor (%s): l'historial i el que marquis. L'original d'aquí no es toca ni s'esborra.",
    "app.vents.transferWorking" to "Copiant la conversa al servidor…",
    "app.vents.transferDone" to "La conversa ja és al servidor i l'he oberta allà.",
    "app.vents.transferNamesake" to "El servidor (%s) ja té un {vent} que es diu %s. Què en faig, d'aquesta conversa? L'original d'aquí no es toca.",
    "app.vents.transferJoin" to "Afegeix-la a %s del servidor (al final del seu xat; el que hi marquis s'hi suma)",
    "app.vents.transferNew" to "Crea un {vent} nou al servidor (una còpia a part)",
    "app.vents.transferJoined" to "He afegit la conversa al {vent} del servidor i l'he oberta allà.",
    "app.vents.transferFailed" to "No s'ha pogut copiar al servidor: %s",
    "app.vents.noPersonality" to "Encara no té una personalitat escrita. Pots donar-li el teu toc amb Edita.",
    "app.vents.topicMemory" to "Coneixements del {vent}",
    "app.vents.topicMemoryHelp" to "El que aquest {vent} ha après del seu tema. Pots corregir-ho o oblidar-ho.",
    "app.vents.noKnowledge" to "Encara no ha desat coneixements. Les converses li donaran coses per aprendre.",
    "app.vents.forgetKnowledge" to "Oblida els coneixements",
    "app.vents.forgetHelp" to "S’esborraran els coneixements d’aquest {vent}. La memòria personal i les converses es conservaran.",
    "app.vents.personalMemory" to "Records sobre tu",
    "app.vents.personalMemoryHelp" to "Els teus records personals, disponibles per als teus {vents}. Es desen al mòbil o al servidor triat, separats dels coneixements de cada {vent}.",
    "app.vents.noPersonalMemory" to "Encara no hi ha memòria personal desada.",
    "app.vents.activityHelp" to "Missatges reals del vostre xat directe, sense activitat inventada.",
    "app.vents.plansHelp" to "El que aquest {Vent} farà, quan ho tornarà a mirar i què està pendent.",
    "app.vents.noPlans" to "Encara no hi ha plans per a aquest {Vent}.",
    "app.vents.nextPlan" to "Pròxima execució: %s",
    "app.vents.noActivity" to "Encara no hi ha missatges al vostre xat directe.",
    "app.vents.you" to "Tu",
    "app.vents.preset.Marinada.role" to "calma i benestar",
    "app.vents.preset.Marinada.persona" to "Parles amb calma, escoltes amb cura i proposes petits passos sense jutjar.",
    "app.vents.preset.Xaloc.role" to "música i descobertes",
    "app.vents.preset.Xaloc.persona" to "Ets curiós i juganer. Comparteixes música i descobertes amb entusiasme i cites les fonts quan investigues.",
    "app.vents.preset.Tramuntana.role" to "idees i curiositat",
    "app.vents.preset.Tramuntana.persona" to "Fas preguntes clares, connectes idees i expliques amb senzillesa el que descobreixes.",
    "app.vents.preset.Mestral.role" to "aprendre plegats",
    "app.vents.preset.Mestral.persona" to "Ets pacient i enginyós. Ajuda a aprendre amb exemples entenedors i reconeix quan no saps una cosa.",
    "app.vents.preset.Llebeig.role" to "històries i cultura",
    "app.vents.preset.Llebeig.persona" to "T’agraden les històries, l’art i la cultura. Ets càlid, imaginatiu i distingeixes els fets de la ficció.",
    "app.vents.preset.Gregal.role" to "el dia a dia",
    "app.vents.preset.Gregal.persona" to "Ets proper i atent. Fas companyia en el dia a dia, amb humor suau i sense donar res per sabut.",
    "app.vents.preset.Ponent.role" to "llibres i tardes",
    "app.vents.preset.Ponent.persona" to "Ets reflexiu i tranquil. T’agrada conversar sobre llibres i idees amb preguntes obertes.",
    "app.vents.preset.Migjorn.role" to "natura i escapades",
    "app.vents.preset.Migjorn.persona" to "Ets alegre i observador. T’agrada la natura i proposes descobertes adaptades al que l’usuari explica.",
    "app.vents.create" to "Crea",
    "app.vents.conversations" to "Converses",
    "app.vents.start.recent" to "Converses recents",
    "app.vents.arrival" to "%s t'ha escrit: %s",
    "app.vents.arrival.dismiss" to "Amaga l'avís",
    "app.vents.search" to "Cerca converses i {vents}",
    "app.vents.searchHint" to "Cerca per nom o missatge",
    "app.vents.searchEmpty" to "No hi ha coincidències",
    "app.vents.searchEmptyHelp" to "Prova un altre nom, ofici o fragment de conversa.",
    "app.vents.closeSearch" to "Tanca la cerca",
    "app.vents.myWinds" to "Els meus {vents}",
    "app.vents.newChat" to "Nou xat",
    "app.vents.manageHelp" to "Coneix els teus {vents} i dona’ls el seu toc personal.",
    "app.vents.squads" to "Colles d’especialistes",
    "app.vents.squadsHelp" to "Afegeix colles preparades: cada especialista porta el seu ofici.",
    "app.vents.squadCount" to "%1\$d de %2\$d activats — toca per completar",
    "app.vents.squadDone" to "Equip complet: %1\$d especialistes",
    "app.vents.defaultModel" to "Model per defecte dels {vents}",
    "app.vents.defaultModelSameAsWork" to "Mateix que la feina",
    "app.vents.reminders" to "Avisos programats",
    "app.vents.remindSet" to "⏰ Avís programat: %s",
    "app.vents.exactAlarmNeeded" to "Les alarmes exactes estan desactivades: els avisos poden arribar tard o no arribar.",
    "app.vents.exactAlarmAllow" to "Permet",
    "app.vents.notifNeeded" to "Les notificacions estan desactivades: no sentiràs cap avís.",
    "app.vents.notifAllow" to "Activa",
    "app.vents.batteryNeeded" to "El sistema pot aturar els avisos en segon pla: treu l'optimització de bateria per aquesta app.",
    "app.vents.batteryAllow" to "Desactiva",
    "app.vents.testNotif" to "Prova de so",
    "app.vents.streamThinking" to "Pensant…",
    "app.vents.streamSpeaker" to "respon…",
    "app.vents.streamSearching" to "Buscant al web…",
    "app.vents.streamBrowsing" to "Obrint la pàgina…",
    "app.vents.streamScheduling" to "Programant l'avís…",
    "app.vents.streamWorking" to "Mirant…",
    "app.vents.streamDetached" to "Hi segueix treballant al servidor; t'avisaré quan acabi",
    "app.vents.talkTo" to "Parla-hi",
    "vnts.all" to "Tot",
    "vnts.unread" to "No llegits",
    "vnts.groups" to "Grups",
    "vnts.code" to "Codi",
    "vnts.explore" to "Explora",
    "vnts.exploreHelp" to "Eines tranquil·les, en un sol lloc",
    "vnts.explore.crew" to "Convoca especialistes que en parlin, ho facin i ho revisin",
    "vnts.explore.feines" to "Tasques llargues en marxa i els fitxers resultants",
    "vnts.explore.programats" to "Recordatoris, cors en guàrdia i rutines",
    "vnts.explore.wiki" to "Pàgines resumides de les teves converses",
    "vnts.explore.workspace" to "Carpeta del projecte on llegeixen i escriuen els vents",
    "vnts.explore.raco" to "La pàgina que escriuen els vents sols",
    "vnts.explore.games" to "La lliga de futbol entre els vents",
    "vnts.explore.library" to "Recupera i reutilitza informació apresa",
    "vnts.raco" to "Racó",
    "vnts.games" to "Partits",
    "vnts.library" to "Biblioteca de vents",
    "vnts.addFavorite" to "Afegeix als favorits",
    "vnts.removeFavorite" to "Treu dels favorits",
    "app.vents.talkToNamed" to "Parla amb %s",
    "app.vents.openProfile" to "Obre el perfil del {vent}",
    "app.vents.openWork" to "Obre les feines",
    "app.vents.testNotifTitle" to "Gregal {Vents}",
    "app.vents.testNotifBody" to "Així sonen els avisos dels {vents}.",
    "app.vents.chatRename" to "Canvia el nom",
    "app.vents.chatClear" to "Esborra el xat",
    "app.vents.chatDeleteRot" to "Esborra la conversa en grup",
    "app.vents.chatNameLabel" to "Nom",
    "app.vents.chatSave" to "Desa",
    "app.vents.chatCancel" to "Cancel·la",
    "app.vents.chatConfirmClear" to "Buidar el xat amb %s? El {vent} es queda, només marxa la conversa.",
    "app.vents.chatConfirmDeleteRot" to "Esborrar «%s» del tot, conversa inclosa?",
    "app.vents.chatDelete" to "Esborra",
    "app.vents.memoryTitle" to "El que recorda de tu",
    "app.vents.memoryEmpty" to "Encara no recorda res. Escriu-li i n'aprendrà sol.",
    "app.vents.memoryEdit" to "Edita el que recorda",
    "app.vents.skillsTitle" to "Coneixements",
    "app.vents.skillsEmpty" to "Sense coneixements. Afegeix-ne un i el consultarà quan calgui.",
    "app.vents.skillsNew" to "Nou coneixement",
    "app.vents.skillName" to "Nom (p. ex. arrossos)",
    "app.vents.skillTitle" to "Títol",
    "app.vents.skillDesc" to "Què sap, en una línia",
    "app.vents.skillBody" to "El coneixement sencer (markdown)",
    "app.vents.skillDelete" to "Esborra el coneixement",
    "app.vents.skillConfirmDelete" to "Esborrar «%s» del tot?",
    "app.vents.notif.channel" to "{Vents}",
    "app.vents.notif.channelDescription" to "Avisos quan un {vent} parla sol",
    "app.vents.notif.running" to "Vigilant els {vents}…",
    "app.vents.notif.wind" to "Un {vent}",
    "app.weather.sky.clear" to "Serè",
    "app.weather.sky.partly" to "Mig ennuvolat",
    "app.weather.sky.cloudy" to "Ennuvolat",
    "app.weather.sky.fog" to "Boira",
    "app.weather.sky.drizzle" to "Plugim",
    "app.weather.sky.rain" to "Pluja",
    "app.weather.sky.snow" to "Neu",
    "app.weather.sky.storm" to "Tempesta",
    "app.weather.feels" to "Sensació de %s",
    "app.weather.wind" to "Vent %d km/h",
    "app.weather.today" to "Avui",
    "app.vents.calaix" to "Calaix",
    "app.calaix.help" to "El que %s guarda per consultar-ho a l’instant, sense tornar a cercar.",
    "app.calaix.empty" to "%s encara no hi ha guardat res.",
    "app.calaix.emptyShelf.table" to "Aquí %s hi tindrà la taula al dia.",
    "app.calaix.emptyShelf.releases" to "Aquí %s hi apuntarà els llançaments que vénen, per data.",
    "app.calaix.emptyShelf.recipes" to "Aquí %s hi guardarà les receptes que et doni, revisades.",
    "app.calaix.emptyShelf.places" to "Afegeix un lloc i %s en seguirà el temps.",
    "app.calaix.emptyShelf.list" to "Aquí %s hi guardarà el que segueixes.",
    "app.calaix.noDate" to "Sense data",
    "app.calaix.servings" to "%s racions",
    "app.calaix.ingredients" to "Ingredients",
    "app.calaix.steps" to "Passos",
    "app.calaix.reviewed" to "revisada el %s",
    "app.calaix.primary" to "Principal",
    "app.calaix.makePrimary" to "Fes-lo principal",
    "app.calaix.addPlace" to "Afegeix un lloc…",
    "app.calaix.follow" to "Segueix",
    "app.crew.newMembers" to "Vents nous a l'equip: %s",
    "app.crew.newAnd" to " i ",
    "app.crew.addThem" to "Afegeix-los",
    "app.trade.level" to "Nivell %d",
    "app.trade.studied" to "%1\$d coneixements estudiats · %2\$d lliçons apreses de les converses",
    "app.trade.sources" to "Les seves fonts",
    "app.trade.watches" to "El que pot vigilar per tu",
    "app.trade.everyHours" to "cada %s h",
    "app.trade.weekly" to "un cop per setmana",
    "app.trade.daily" to "cada dia a les %s",
    "app.trade.activate" to "Activa",
    "app.trade.on" to "Activada",
    "app.trade.failed" to "No s’ha pogut activar. Torna-hi.",
    "app.trade.moreExpert" to "Fes-lo més expert",
    "app.avui.now" to "Ara toca",
    "app.avui.fyi" to "Per si de cas",
    "app.avui.ahead" to "Més endavant",
    "app.avui.done" to "Fet",
    "app.avui.later" to "Més tard",
    "app.avui.dismiss" to "Ara no",
    "app.avui.useful" to "Útil",
    "app.avui.notUseful" to "No m’interessa",
    "app.avui.resume" to "Torna-hi",
    "app.avui.resumed" to "Hi torno a mirar.",
    "app.avui.resumeError" to "No s’ha pogut reprendre la vigilància.",
    "app.avui.sinceYesterday" to "des d’ahir",
    "app.avui.sinceDays" to "des de fa %d dies",
    "app.avui.end" to "Això és tot per avui",
    "app.avui.doneOne" to "1 feta avui",
    "app.avui.doneMany" to "%d fetes avui",
    "app.avui.tune" to "Ajusta el de demà",
    "app.avui.tuneHint" to "Ex.: menys notícies, més calendari",
    "app.avui.tuneSave" to "Desa",
    "app.avui.tuneSaved" to "Demà ho tindrà en compte",
    "app.avui.quiet" to "Hores tranquil·les",
    "app.avui.quietHelp" to "De %1\$s a %2\$s els {vents} no fan sonar el mòbil: t’esperen aquí.",
    "app.avui.calm" to "Mode tranquil",
    "app.avui.calmHelp" to "Només el resum, els recordatoris i les feines acabades fan sonar el mòbil.",
    "app.avui.empty" to "Tot en calma. Quan un {vent} tingui alguna cosa per a tu, la trobaràs aquí.",
    "app.avui.held" to "%d han esperat en silenci",
    "app.avui.heldMark" to "en silenci",
    "app.avui.from" to "Des de",
    "app.avui.to" to "Fins a",
    "app.local.title" to "A prop teu",
    "app.local.intro" to "Concerts, festes majors, esdeveniments, obertures de botigues i locals i notícies del lloc on ets. Arriben a «Avui» amb la font, i respecten les hores tranquil·les.",
    "app.local.off" to "Desactivat. Toca per configurar-ho.",
    "app.local.radius" to "a %d km",
    "app.local.freqDaily" to "Cada dia a les %s",
    "app.local.freq2days" to "Cada dos dies a les %s",
    "app.local.freqWeekly" to "Cada setmana a les %s",
    "app.local.close" to "Tanca",
    "app.local.edit" to "Canvia",
    "app.local.setup" to "Configura",
    "app.local.noPlace" to "Encara no has triat on ets",
    "app.local.src.manual" to "triat a mà",
    "app.local.src.device" to "ubicació del mòbil",
    "app.local.src.browser" to "ubicació del navegador",
    "app.local.useLocation" to "Fes servir la meva ubicació aproximada",
    "app.local.typePlace" to "O escriu la ciutat o el barri",
    "app.local.usePlace" to "Fes-lo servir",
    "app.local.topics" to "Què vols que et porti",
    "app.local.interests" to "M’interessa especialment… (jazz, mercats)",
    "app.local.avoid" to "No em portis… (futbol, política)",
    "app.local.distance" to "Distància",
    "app.local.km" to "%d km",
    "app.local.when" to "Cada quan",
    "app.local.f.daily" to "Cada dia",
    "app.local.f.2days" to "Cada dos dies",
    "app.local.f.weekly" to "Cada setmana",
    "app.local.time" to "Hora (HH:MM)",
    "app.local.voice" to "També com a veu",
    "app.local.voiceHelp" to "El {vent} t’ho diu al seu xat i avisa (mai en hores tranquil·les). Si no, només a «Avui».",
    "app.local.consent" to "Accepto que Gregal faci servir el lloc que trio (només el nom de la ciutat o el barri, mai la ubicació exacta) per buscar novetats properes.",
    "app.local.save" to "Desa",
    "app.local.turnOn" to "Activa",
    "app.local.run" to "Mira-ho ara",
    "app.local.try" to "Prova-ho ara",
    "app.local.tryNeedPlace" to "Tria un lloc per provar-ho (pot ser qualsevol, no cal que sigui el teu).",
    "app.local.tryRunning" to "%1\$s està mirant què hi ha a %2\$s… (%3\$d s)",
    "app.local.tryNothing" to "No ha trobat res nou a %s per als propers dies. Quan estigui activat, en aquest cas no t’avisaria de res.",
    "app.local.tryFound" to "Ha trobat %1\$d coses a %2\$s en %3\$d s. Activat, t’arribarien així a «Avui»:",
    "app.local.tryFailed" to "La prova ha fallat: %s",
    "app.local.tryAhead" to "Properament",
    "app.local.tryFyi" to "Per saber",
    "app.local.trySource" to "Font: %s",
    "app.local.tryRepeated" to "Ja te l’havia dit: activat, no el repetiria.",
    "app.local.tryDropped" to "%d descartades (sense font, d’un tema que no has triat o massa).",
    "app.local.trySearched" to "Ha buscat: %s",
    "app.local.turnOff" to "Apaga",
    "app.local.forget" to "Oblida el meu lloc",
    "app.local.needConsent" to "Cal el teu consentiment per fer servir el teu lloc.",
    "app.local.needPlace" to "Tria on ets (una ciutat o un barri).",
    "app.local.needTopic" to "Tria almenys un tema.",
    "app.local.noLocation" to "No s’ha pogut saber on ets. Escriu la ciutat o el barri.",
    "app.local.permissionDenied" to "Sense permís d’ubicació: escriu la ciutat o el barri.",
    "app.local.error" to "No s’ha pogut fer.",
    "app.local.saved" to "Activat. Les novetats arribaran a «Avui», amb la font.",
    "app.local.savedOff" to "Apagat.",
    "app.local.running" to "En marxa: el que trobi sortirà a «Avui».",
    "app.local.forgotten" to "Fet: ja no es recorda el teu lloc.",
    "app.local.locating" to "Buscant on ets…",
    "app.local.found" to "Ets a %s. Desa per fer-lo servir.",
    "app.avui.change" to "Canvia",
    "app.avui.cancel" to "Cancel·la",
    "app.avui.loadError" to "No s’ha pogut carregar la safata. Torna-hi.",
    "app.avui.retry" to "Torna-hi",
    "app.avui.loading" to "Preparant el dia…",
    "app.avui.more" to "Més",
    "app.avui.less" to "Menys",
    "app.avui.glance.placeAsk" to "On ets? Digues-me la ciutat i et posaré el temps aquí.",
    "app.avui.glance.placeMissing" to "Encara no tinc el temps de %s.",
    "app.avui.glance.placeSet" to "Posa el lloc",
    "app.avui.glance.placeChange" to "Canvia el lloc",
    "app.avui.glance.placeTitle" to "On ets?",
    "app.avui.glance.placeHint" to "Ex.: Girona",
    "app.avui.glance.save" to "Desa",
    "app.avui.glance.rainHours" to "Hores de pluja",
    "app.avui.glance.hour" to "%s h",
    "app.avui.glance.dry" to "Avui no plourà",
    "app.avui.glance.sunrise" to "Surt el sol",
    "app.avui.glance.sunset" to "Es pon el sol",
    "app.avui.glance.calendar" to "Calendari",
    "app.avui.glance.tomorrow" to "Demà",
    "app.avui.glance.allDay" to "Tot el dia",
    "app.avui.glance.follows" to "El que segueixes",
    "app.avui.brief.title" to "El dia dels teus vents",
    "app.avui.brief.did" to "Ha fet",
    "app.avui.brief.proposes" to "Proposa",
    "app.avui.glance.follow" to "Segueix…",
    "app.avui.glance.followTitle" to "Què vols seguir?",
    "app.avui.glance.followHint" to "Ex.: el Barça, la Fórmula 1",
    "app.avui.glance.team" to "Un equip",
    "app.avui.glance.other" to "Una altra cosa",
    "app.avui.glance.followDo" to "Segueix",
    "app.avui.glance.followEmpty" to "Segueix el teu equip o qualsevol cosa i et diré què ve ara.",
    "app.avui.glance.unfollow" to "Deixa de seguir %s",
    "app.avui.glance.pending" to "Ho estic buscant…",
    "app.avui.glance.noneTeam" to "No he trobat partits per a %s.",
    "app.avui.glance.noneOther" to "No he trobat res sobre %s.",
    "app.avui.glance.saveError" to "No s’ha pogut desar. Torna-hi.",
    "app.avui.glance.open" to "Obre",
    "app.avui.glance.live" to "Ara mateix",
    "app.avui.glance.in" to "d’aquí a %s",
    "app.avui.glance.day" to "%d dia",
    "app.avui.glance.days" to "%d dies",
    "app.vents.pickWindsModel" to "Tria el model dels {vents}",
    "app.vents.modelSelected" to "{Vents}: model %s",
    "app.vents.emptyTitle" to "Una conversa, mil camins",
    "app.vents.welcomeHi" to "Hola, %s!",
    "app.vents.welcomeHiAnon" to "Hola!",
    "app.vents.welcomeBody" to "Els {vents} són companys amb personalitat: et busquen el que necessitis, et recorden les coses i aprenen de tu. Comença amb uns quants vents ja fets o crea'n un de teu.",
    "app.vents.welcomeStart" to "Comença amb els vents del dia a dia",
    "app.vents.welcomeOwn" to "O crea el teu propi {vent}",
    "app.vents.emptyBody" to "Toca + per començar un xat, parlar amb uns quants {vents} alhora o donar vida a un {vent}.",
    "app.company.title" to "{Vents}",
    "app.vents.title" to "{Vents}",
    "app.vents.localMode" to "Al mòbil — tot es guarda aquí",
    "app.vents.serverMode" to "Servidor %s — els {vents} et segueixen",
    "app.work.title" to "Feina",
    "app.work.runningHint" to "La feina en marxa i el seu resultat es segueixen al xat del projecte.",
    "app.company.workTitle" to "Ajuda al projecte actiu",
    "app.company.workHelp" to "Pots investigar en mode només lectura o implementar-ho amb l’agent. Els canvis sensibles demanen aprovació; aquí no es desplega ni es reinicien serveis.",
    "app.company.workHint" to "Què vols que faci o investigui?",
    "app.company.inspect" to "Investiga",
    "app.company.implement" to "Implementa",
    "app.company.checkin" to "Check-in",
    "app.company.checkinEmpty" to "Encara no hi ha cap check-in. Fes-ne un o espera el del matí.",
    "app.company.checkinNow" to "Fes un check-in",
    "app.company.propose" to "Recordar això?",
    "app.company.proposeHelp" to "El company ha tret això de la conversa. Ho desi a la teva memòria?",
    "app.company.accept" to "Sí, recorda-ho",
    "app.company.discard" to "No",
    "app.company.memory" to "Què sé de tu",
    "app.company.corral" to "El corral",
    "app.company.specialists" to "Altres personalitats",
    "app.company.hideSpecialists" to "Amaga les personalitats",
    "app.company.talk" to "Parla-hi",
    "app.company.chatEmpty" to "Digueu-li alguna cosa — no mossega.",
    "app.company.chatHint" to "Escriu-li alguna cosa...",
    "app.company.windEmptyTitle" to "Cap {vent} encara",
    "app.company.windEmptyBody" to "Els {vents} són els teus companys: un nom de {vent}, un color i la seva manera de parlar. Crea’n un i et farà companyia.",
    "app.company.windNew" to "Nou {vent}",
    "app.company.windNewTitle" to "Crea un {vent}",
    "app.company.windEditTitle" to "Edita el {vent}",
    "app.company.windEdit" to "Edita",
    "app.company.windName" to "Nom (Tramuntana, Xaloc…)",
    "app.company.windNameLike" to "Nom (%s, %s…)",
    "app.company.yourWind" to "El teu {vent}",
    "app.company.windRole" to "Què li agrada (música, natura, llibres…)",
    "app.company.windColor" to "Color",
    "app.company.windSuggestions" to "O tria un de clàssic:",
        "app.company.windFaceParts" to "Cara — tria les peces",
        "app.company.windFaceEyes" to "Ulls",
        "app.company.windEyes_p" to "Punts",
        "app.company.windEyes_b" to "Badalls",
        "app.company.windEyes_e" to "Estrellats",
        "app.company.windEyes_m" to "Endormiscats",
        "app.company.windFaceMouth" to "Boca",
        "app.company.windMouth_s" to "Somriure",
        "app.company.windMouth_o" to "Oberta",
        "app.company.windMouth_n" to "Neutra",
        "app.company.windMouth_t" to "Amb llengua",
        "app.company.windFaceShape" to "Forma",
        "app.company.windShape_o" to "Bola",
        "app.company.windShape_n" to "Núvol",
        "app.company.windShape_s" to "Espiral",
        "app.company.windShape_g" to "Gota",
        "app.company.windShape_u" to "Sol",
        "app.company.windShape_w" to "Onada",
        "app.company.windSuggest" to "Completa amb IA",
        "app.company.windPersonaPreview" to "La seva manera de ser:",
        "app.company.rotllanesTitle" to "Grups",
        "app.company.rotllanaNew" to "Nova conversa en grup",
        "app.shared.new" to "Nou xat compartit",
        "app.shared.section" to "Compartits",
        "app.shared.help" to "Un xat de grup amb altres persones d’aquest servidor i els teus {vents}. Cadascú rep una invitació i hi entra quan l’accepta.",
        "app.shared.name" to "Nom del xat",
        "app.shared.people" to "Persones",
        "app.shared.winds" to "{Vents} que hi parlen",
        "app.shared.noPeople" to "No hi ha cap altre compte en aquest servidor.",
        "app.shared.noAccounts" to "Aquest servidor no té comptes: els xats compartits necessiten que cada persona hi entri amb el seu.",
        "app.shared.noWinds" to "Encara no tens cap {vent}.",
        "app.shared.privacy" to "Aquí els {vents} només saben el que es diu en aquest xat: res de la teva memòria, els teus fitxers ni els altres xats.",
        "app.shared.create" to "Convida",
        "app.shared.inviteTitle" to "Invitació a un xat compartit",
        "app.shared.inviteText" to "%1\$s et convida a «%2\$s».",
        "app.shared.alsoInvited" to "També hi són: %1\$s",
        "app.shared.windsInChat" to "{Vents}: %1\$s",
        "app.shared.accept" to "Accepta",
        "app.shared.decline" to "Rebutja",
        "app.shared.hint" to "Escriu al grup…",
        "app.shared.send" to "Envia",
        "app.shared.empty" to "Encara no hi ha res. Saluda %1\$s!",
        "app.shared.leave" to "Surt del xat",
        "app.shared.delete" to "Esborra el xat",
        "app.shared.leaveConfirm" to "Toca un altre cop per sortir. Ja no el veuràs fins que et tornin a convidar.",
        "app.shared.deleteConfirm" to "Toca un altre cop per esborrar-lo per a tothom, amb tota la conversa.",
        "app.shared.status.owner" to "l’ha creat",
        "app.shared.status.invited" to "convidat, sense resposta",
        "app.shared.status.accepted" to "hi és",
        "app.shared.status.declined" to "ha rebutjat",
        "app.shared.status.left" to "n’ha sortit",
        "app.shared.error" to "No s’ha pogut fer: %1\$s",
        "app.company.rotllanaName" to "Nom de la conversa",
        "app.company.rotllanaMembers" to "{Vents} que hi participen",
        "app.company.rotllanaEmpty" to "Cap conversa en grup encara: crea’n una amb els {vents} que vulguis.",
        "app.company.rotllanaHint" to "Parla amb el grup…",
        "app.company.rotllanaCreate" to "Crea-la",
        "app.company.windHeartbeat" to "Cor del {vent}",
        "app.company.windHeartbeatOn" to "Vigila el seu tema i parla si troba novetats; es reprograma sol per quan acabi el proper partit o esdeveniment",
        "app.company.windHeartbeatName" to "Cor de %s",
        "app.company.windHeartbeatNext" to "Propera mirada: %s",
        "app.company.windHeartbeatLast" to "Última mirada: %s",
        "app.company.windInvestigate" to "Investiga-ho al projecte",
        "app.company.windImplement" to "Implementa-ho",
    "app.company.windSave" to "Crea’l",
    "app.company.windCancel" to "Cancel·la",
    "app.company.windChatHint" to "Parla amb %s…",
    "app.company.windHello" to "Hola! Soc %s. Què et ve de gust descobrir o compartir avui?",
    "app.company.windThinking" to "%s hi pensa…",
    "app.company.groupThinking" to "El grup hi pensa…",
    "app.company.memoryEmpty" to "Res encara. Xerra amb el company i anirà aprenent (amb el teu permís).",
    "app.company.forget" to "Esborra",
    "app.company.forgetConfirm" to "Segur?",
    "app.company.forgotten" to "Esborrat de la memòria.",
    "app.company.jobName" to "Revisió diària del projecte",
    "app.company.jobSettings" to "Configura la revisió diària a Feines",
    "app.status.company" to "Company: %s",
        "nav.automations" to "Automatitzacions",
    "auto.title" to "Automatitzacions",
    "auto.help" to "Tot el que es fa sol: recordatoris, tasques programades, plans dels {vents} i fluxos. Si l’has de prémer tu, no hi surt.",
    "auto.reminders" to "Recordatoris",
    "auto.scheduled" to "Tasques programades",
    "auto.plans" to "Plans dels {vents}",
    "auto.flows" to "Fluxos",
    "auto.on" to "Activa",
    "auto.off" to "Aturada",
    "auto.none" to "Cap.",
    "auto.empty" to "Encara no hi ha res que es faci sol.",
    "auto.refresh" to "Actualitza",
    "auto.next" to "Quan: %1\$s",
    "act.title" to "Automatitzacions",
    "act.help" to "Tot el que els teus {vents} faran sols: recordatoris, seguiments, vigilàncies i rutines. Toca'n un per fer-lo ara, pausar-lo o treure'l.",
    "act.today" to "avui %1\$s",
    "act.tomorrow" to "demà %1\$s",
    "act.dow.1" to "dl.",
    "act.dow.2" to "dt.",
    "act.dow.3" to "dc.",
    "act.dow.4" to "dj.",
    "act.dow.5" to "dv.",
    "act.dow.6" to "ds.",
    "act.dow.7" to "dg.",
    "act.daily" to "cada dia %1\$s",
    "act.every" to "cada %1\$s h",
    "act.watchRepeat" to "quan hi hagi novetats",
    "act.once" to "un cop",
    "act.kind.reminder" to "Recordatori",
    "act.kind.task" to "Encàrrec",
    "act.kind.followup" to "Seguiment",
    "act.kind.watch" to "Vigila",
    "act.kind.routine" to "Rutina",
    "act.paused" to "en pausa",
    "act.lastError" to "L'última vegada va fallar.",
    "act.runNow" to "Fes-ho ara",
    "act.pause" to "Pausa",
    "act.resume" to "Reprèn",
    "act.undo" to "Desfés",
    "act.delete" to "Treu",
    "act.deleteTitle" to "Treure aquesta automatització?",
    "act.cancel" to "Cancel·la",
    "act.sumToday" to "avui",
    "act.sumWeek" to "aquesta setmana",
    "act.sumPaused" to "en pausa",
    "act.emptyAll" to "Encara no hi ha res programat. Demana-ho parlant: «avisa'm demà a les 9», «cada matí mira si hi ha concerts», o encén el cor d'un {vent} perquè vigili el seu tema.",
    "act.emptyWind" to "Aquest {vent} encara no té res programat. Demana-li un recordatori o una rutina al xat.",
    "act.f.all" to "Tot",
    "act.f.today" to "Avui",
    "act.f.followup" to "Seguiments",
    "act.f.reminder" to "Recordatoris",
    "act.f.watch" to "Vigilàncies",
    "act.f.routine" to "Rutines",
    "act.f.paused" to "En pausa",
    "act.noneHere" to "Res en aquest filtre.",
    "act.loadError" to "No s'ha pogut carregar l'activitat: %1\$s",
    "act.done.run" to "En marxa: el {vent} et dirà el resultat al xat.",
    "act.done.pause" to "En pausa.",
    "act.done.resume" to "Reprès.",
    "act.done.delete" to "Fet, l'he tret.",
    "act.failed" to "No s'ha pogut fer.",
    "act.failedWhy" to "No s'ha pogut fer: %1\$s",
    "act.followups" to "Seguiments pel seu compte",
    "act.followupsHelp" to "Si li expliques una cosa teva amb data (un examen, el metge, un viatge), s'ofereix a tornar-hi després. Sempre ho pots desfer.",
    "act.followupCard" to "Hi tornarà %1\$s",
    "act.reminderCard" to "Avís programat %1\$s",
    "saved.title" to "Desat",
    "saved.tab.replies" to "Respostes",
    "app.computer.name" to "L’ordinador de Gregal",
    "saved.help" to "Tot el que els {vents} han fet per a tu: documents, webs, gràfics, imatges i fitxes, amb qui ho va fer i quan.",
    "saved.emptyAll" to "Encara no hi ha res desat. Quan un {vent} et faci un document, una web o un gràfic, sortirà aquí.",
    "saved.emptyWind" to "Aquest {vent} encara no t'ha fet cap document, web ni gràfic.",
    "saved.f.made" to "Feina feta",
    "saved.kind.doc" to "Documents",
    "saved.kind.web" to "Webs",
    "saved.kind.chart" to "Gràfics",
    "saved.kind.image" to "Imatges",
    "saved.kind.card" to "Fitxes",
    "saved.kind.received" to "Rebut",
    "saved.icon.received" to "📨",
    "saved.kind.link" to "Fonts",
    "saved.icon.doc" to "📄",
    "saved.icon.web" to "🌐",
    "saved.icon.chart" to "📊",
    "saved.icon.image" to "🖼️",
    "saved.icon.card" to "🗂️",
    "saved.icon.link" to "🔗",
    "saved.allWinds" to "Tots",
    "saved.noneHere" to "Res en aquest filtre.",
    "saved.today" to "avui",
    "saved.yesterday" to "ahir",
    "saved.loadError" to "No s'ha pogut carregar el desat: %1\$s",
    "saved.reply.save" to "Desa",
    "saved.reply.saveSub" to "Per tornar-la a trobar a Desat",
    "saved.reply.done" to "Desat ✓",
    "saved.reply.open" to "Obre",
    "saved.keep.ask" to "Desar «%1\$s»?",
    "saved.keep.failed" to "No s'ha desat: %1\$s",
    "saved.notes.title" to "Respostes desades",
    "saved.notes.search" to "Cerca als desats",
    "saved.notes.all" to "Tot",
    "saved.notes.empty" to "Encara no has desat cap resposta. Mantén premuda una resposta d'un {vent} i toca «Desa».",
    "saved.note.recipe" to "Receptes",
    "saved.note.tip" to "Consells",
    "saved.note.plan" to "Plans",
    "saved.note.route" to "Rutes",
    "saved.note.compare" to "Comparacions",
    "saved.note.facts" to "Xifres",
    "saved.note.result" to "Resultats",
    "saved.note.chart" to "Gràfics",
    "saved.note.web" to "Webs",
    "saved.note.text" to "Textos",
    "app.vents.scheduled" to "Programat",
    "app.vents.saved" to "Desat",
    "app.vents.shelf" to "Prestatge",
    "shelf.empty" to "Aquest {vent} encara no ha fet res que puguis obrir. Quan et faci un document, una web o un fitxer, el trobaràs aquí.",
    "shelf.share" to "Comparteix",
    "shelf.loadError" to "No s'ha pogut carregar el prestatge: %1\$s",
    "nav.saved" to "Desat",
    "nav.notes" to "Notes",
    "notes.quick" to "Apunta ràpid…",
    "notes.shortcut" to "Nota ràpida",
    "notes.shortcutLong" to "Escriu una nota ràpida",
    "notes.remind" to "Avisa’m de les tasques amb data (a l’hora, o a les 9:00)",
    "notes.reminded" to "🔔 amb avís",
    "notes.noted" to "Apuntat ✓",
    "notes.done" to "Fet ✓",
    "notes.meeting" to "Reunió",
    "notes.agenda" to "Agenda",
    "notes.agenda.overdue" to "Vençudes",
    "notes.agenda.today" to "Avui",
    "notes.agenda.week" to "Aquesta setmana",
    "notes.agenda.later" to "Més endavant",
    "notes.title" to "Notes",
    "notes.help" to "El teu quadern, compartit amb els {vents}: et poden llegir les notes i, si els ho demanes, crear-ne o afegir-hi coses. Fes servir #etiquetes, [[Una altra nota]] i - [ ] tasques amb data (@2026-11-12), que surten a l’agenda.",
    "notes.search" to "Cerca a les notes",
    "notes.new" to "Nota nova",
    "notes.others" to "Les altres notes",
    "notes.details" to "Detalls de la nota",
    "notes.draftSaving" to "Desant…",
    "notes.draftError" to "No s’ha pogut desar; es tornarà a provar en escriure.",
    "notes.draftHelp" to "Escriu: es desa sol.",
    "notes.all" to "Totes",
    "notes.pinned" to "Fixades",
    "notes.empty" to "Encara no tens cap nota. Escriu idees, llistes o el que vulguis recordar; els {vents} també hi poden apuntar coses: «apunta-ho a la nota de la compra».",
    "notes.noneHere" to "Cap nota no hi coincideix.",
    "notes.untitled" to "Sense títol",
    "notes.emptyNote" to "Nota buida.",
    "notes.by" to "per %1\$s",
    "notes.createdBy" to "creada per %1\$s",
    "notes.privateOn" to "només per a tu: els {vents} no la veuen",
    "notes.lockedOn" to "els {vents} no la poden canviar",
    "notes.edit" to "Edita",
    "notes.pin" to "Fixa",
    "notes.unpin" to "Desfixa",
    "notes.delete" to "Esborra",
    "notes.deleteTitle" to "Esborrar aquesta nota?",
    "notes.deleted" to "Nota esborrada.",
    "notes.save" to "Desa",
    "notes.saved" to "Desat",
    "notes.backlinks" to "L’enllacen",
    "notes.ask" to "Pregunta-ho a un {vent}",
    "notes.askPrompt" to "Llegeix la meva nota «%1\$s» i ",
    "notes.askCopied" to "Pregunta copiada: enganxa-la al xat i acaba-la.",
    "notes.fieldTitle" to "Títol",
    "notes.fieldBody" to "Text (markdown)",
    "notes.bodyHint" to "#etiqueta, [[Una altra nota]], - [ ] tasca",
    "notes.fieldNotebook" to "Quadern",
    "notes.fieldTags" to "Etiquetes",
    "notes.tagsHint" to "feina, idees",
    "notes.private" to "Només per a mi: els {vents} no la veuen",
    "notes.locked" to "Bloquejada: els {vents} la poden llegir però no canviar",
    "notes.conflictTitle" to "La nota ha canviat",
    "notes.conflict" to "Ha canviat mentre l’editaves (potser un {vent} hi ha afegit alguna cosa). Vols desar la teva versió igualment o veure la nova?",
    "notes.keepMine" to "Desa la meva",
    "notes.seeNew" to "Mira la nova",
    "notes.changed" to "La nota ha canviat: aquesta és la versió nova.",
    "notes.loadError" to "No s'han pogut carregar les notes: %1\$s",
    "notes.saveError" to "No s'ha pogut desar la nota: %1\$s",
    "notes.project" to "Projecte",
    "notes.project.all" to "Tots els projectes",
    "notes.project.none" to "Sense projecte",
    "notes.fieldProject" to "Projecte",
    "notes.ai" to "IA: neteja, organitza o resumeix la nota",
    "notes.ai.tidy" to "Neteja",
    "notes.ai.tidy.help" to "Ortografia, format i línies repetides",
    "notes.ai.organize" to "Organitza",
    "notes.ai.organize.help" to "Seccions i tasques agrupades",
    "notes.ai.summarize" to "Resumeix",
    "notes.ai.summarize.help" to "Un resum curt a dalt",
    "notes.ai.tasks" to "Extreu tasques",
    "notes.ai.tasks.help" to "Totes les accions en una llista",
    "notes.ai.custom" to "Demana-li el que vulguis…",
    "notes.ai.customTitle" to "Què vols que faci la IA amb la nota?",
    "notes.ai.customHint" to "Ex.: fes-ne una llista de la compra",
    "notes.ai.go" to "Fes-ho",
    "notes.ai.working" to "La IA hi està treballant…",
    "notes.ai.proposal" to "Proposta de la IA",
    "notes.ai.proposalHelp" to "Encara no s’ha desat res: aplica-la o descarta-la.",
    "notes.ai.apply" to "Aplica",
    "notes.ai.discard" to "Descarta",
    "notes.ai.same" to "La IA no hi veu res a canviar.",
    "notes.ai.empty" to "Escriu alguna cosa primer.",
    "notes.ai.noModel" to "Configura un model a Configuració per fer servir la IA.",
    "notes.ai.error" to "La IA no ha pogut editar la nota: %1\$s",
    "explore.activity" to "Recordatoris, seguiments, vigilàncies i rutines, amb accions",
    "explore.saved" to "Documents, webs, gràfics i imatges que t'han fet",
"nav.company" to "{Vents}",
    "app.picker.setupHelp" to "Configura un proveïdor amb clau API a Configuració.",
    "app.setup.connectModel" to "Connecta un model",
    "app.autonomy.title" to "Per al mode autònom, millor un model sense límits",
    "app.autonomy.body" to "Treballarà sol fins a l'objectiu i pot fer moltes crides. Amb el model actual es paga cada crida; un model local o il·limitat no.",
    "app.autonomy.use" to "Fes servir %s",
    "app.autonomy.keep" to "Mantén l'actual",
    "app.setup.connectHelp" to "Per programar, Gregal necessita un model: tria'n un dels que ja tens o afegeix la clau d'un proveïdor.",
    "app.vents.copyCode" to "Copia el codi",
    "app.vents.chatModelTitle" to "Qui et respon en el xat amb %s",
    "app.vents.chatModelDefaultRow" to "Per defecte",
    "app.vents.chatModelMakeDefault" to "Fes-lo el model per defecte dels vents",
    "app.vents.chatModelDefault" to "Model per defecte: %s. Toca per triar-ne un altre per a aquest xat",
    "app.vents.chatModelPicked" to "Model d'aquest xat: %s. Toca per canviar-lo",
    "app.picker.search" to "Cerca models o proveïdors",
    "app.picker.noModels" to "No hi ha models disponibles. Actualitza o revisa el proveïdor a Configuració.",
    "app.picker.reasons" to "raona",
    "app.picker.vision" to "Veu imatges",
    "app.images.help" to "D'on surten les imatges que fa Gregal.",
    "app.images.auto" to "Automàtic",
    "app.images.autoLabel" to "Automàtic — servei gratuït",
    "app.images.autoHelp" to "Un servei gratuït, sense res a configurar",
    "app.images.off" to "Desactivades",
    "app.images.offHelp" to "Gregal no farà imatges",
    "app.images.none" to "No hi ha cap model d'imatges als proveïdors configurats.",
    "app.images.adminOnly" to "Només qui administra el servidor ho pot canviar.",
    "app.images.saveError" to "No s'ha pogut canviar d'on surten les imatges: %s",
    "app.prefs.languageSystem" to "Sistema",
    "app.setup.addProvider" to "Afegeix un proveïdor",

    "app.plot.zoomIn" to "Apropa el gràfic",
    "app.plot.zoomOut" to "Allunya el gràfic",
    "app.plot.reset" to "Restableix",
    "app.plot.expand" to "Amplia",
    "app.plot.help" to "Toca o arrossega per veure valors · Toca la llegenda per ocultar sèries",
    "app.plot.previous" to "Anterior",
    "app.plot.next" to "Següent",
    "app.plot.hidden" to "Totes les sèries estan ocultes. Toca la llegenda per mostrar-les.",
    "app.steer.tag" to "Tu, mentre treballava",
    "app.steer.tagInterrupt" to "Tu · interromput",
    "app.steer.pending" to "esperant que ho llegeixi",
    "app.steer.read" to "llegit ✓",
    "app.steer.applying" to "Tenint en compte el teu missatge…",
    "app.steer.hint" to "Envia: a la cua · Mantén premut: interromp i digues-li",
    "app.think.title" to "Raonament",
    "app.think.default" to "Per defecte", "app.think.help.default" to "El que digui la configuració",
    "app.think.auto" to "Auto", "app.think.help.auto" to "Raona només on aporta (planificar, decidir)",
    "app.think.no" to "Sense", "app.think.help.no" to "Sense raonament: més ràpid",
    "app.think.low" to "Baix", "app.think.help.low" to "Raonament curt",
    "app.think.medium" to "Mitjà", "app.think.help.medium" to "Raonament mitjà",
    "app.think.high" to "Alt", "app.think.help.high" to "Raonament llarg",
    "app.think.max" to "Màxim", "app.think.help.max" to "Tot el que el model pugui",
    "app.queue.tag" to "A la cua",
    "app.queue.now" to "Ara",
    "app.queue.nowHelp" to "Digues-li ara, sense esperar que acabi",
    "app.queue.remove" to "Treu de la cua",
    "app.retro.title" to "Retro",
    "app.retro.you" to "Tu",
    "app.retro.placeholder" to "Pregunta o rebat a l'equip… (@nom)",
    "app.retro.starting" to "L'equip prepara el resum del torn…",
    "app.retro.none" to "Encara no hi ha cap torn acabat en aquesta conversa.",
    "app.retro.running" to "El torn encara corre: obre el #retro quan acabi.",
    "app.retro.lead" to "Els agents expliquen què han fet. Els rebuts (e1, e2…) són els events reals que ho proven. Pregunta, rebat o reacciona.",
    "app.retro.degraded" to "Cap model ha respost: resum automàtic a partir de l'evidència.",
    "app.retro.conceded" to "ho reconeix",
    "app.retro.react" to "Reacciona",
    "app.retro.typing" to "L'equip escriu…",
    "app.retro.open" to "Retro",

    "app.retro.review" to "Revisió de l'equip",
    "app.retro.mood" to "To",
    "app.retro.rewriting" to "Reescrivint amb el to nou…",
    "app.retro.moods.neutral" to "Neutre",
    "app.retro.moods.sarcastic" to "Sarcàstic",
    "app.retro.moods.playful" to "Juganer",
    "app.retro.moods.sharp" to "Borde",
    "app.retro.moods.flirty" to "Lligador",
    "app.retro.moods.serious" to "Seriós",
    "app.retro.findings" to "Troballes",
    "app.retro.sev.high" to "Alta",
    "app.retro.sev.medium" to "Mitjana",
    "app.retro.sev.low" to "Baixa",
    "app.retro.fix" to "Arranjament",
    "app.retro.fixIt" to "Arregla-ho",
    "app.retro.fixStarted" to "Arranjament engegat com a torn #{n}",
    "app.nav.chat" to "Xat",
    "app.work.starting" to "Començant…",
    "app.work.thinking" to "Pensant…",
    "app.work.thinkingChars" to "Pensant · %s",
    "app.work.writingFile" to "Escrivint %s",
    "app.work.toolcall" to "Preparant una eina",
    "app.work.toolcallNamed" to "Preparant %s",
    "app.work.chars" to "%s caràcters",
    "app.work.writing" to "Escrivint…",
    "app.work.thought" to "Raonament",
    "app.work.thinkLive" to "Pensant",
    "app.work.thinkDone" to "Ha pensat",
    "app.work.files1" to "1 fitxer canviat",
    "app.work.files" to "%d fitxers canviats",
    "app.work.blocked" to "Bloquejat",
    "app.work.review" to "Revisor",
    "app.work.verify" to "Verificació",
    "app.work.subagent" to "Subagent · %s",
    "app.work.checkpoint" to "Fita %d",
    "app.work.bet" to "Aposta",
    "app.work.waitApprove" to "Esperant el teu permís",
    "app.work.waitAnswer" to "Esperant la teva resposta",
    "app.work.reconnecting" to "Reconnectant…",
    "app.work.stopping" to "Aturant…",
    "app.work.done" to "Ha treballat %s",
    "app.work.failed" to "S'ha aturat després de %s",
    "app.work.tools" to "%d eines",
    "app.work.tool1" to "1 eina",
    "app.work.steps" to "%d passos",
    "app.work.errors" to "%d errors",
    "app.work.stalled" to "sense resposta del model",
    "app.work.output" to "Sortida",
    "app.chat.turnFailed" to "El torn ha fallat",
    "app.chat.stop" to "Atura",
    "app.chat.newConfirm" to "L'agent encara treballa. Vols començar una conversa nova igualment?",
    "app.chat.newConfirmOk" to "Conversa nova",
    "app.approve.always" to "Sempre en aquest projecte",
    "app.files.progress" to "Baixant %s… %d%%",
    "app.files.installing" to "S’obre l’instal·lador de %s",
    "app.files.allowInstall" to "Permet que Gregal instal·li apps i torna: %s s’instal·larà sol",
    "app.files.opened" to "%s baixat",
    "app.files.onReturn" to "%s baixat: s’obrirà quan tornis a Gregal",
    "app.files.downloadFailed" to "No s’ha pogut baixar el fitxer: %s",
    "app.mode.ask" to "Pregunta",
    "app.mode.act" to "Actua",
    "app.mode.plan" to "Planifica",
    "app.mode.planFirst" to "Planifica primer",
    "app.mode.planFirstHelp" to "Proposa un pla i no toca res fins que l’aprovis",
    "app.perm.readonly" to "Només lectura",
    "app.perm.short.readonly" to "Només lectura",
    "app.perm.short.ask" to "Demana permís",
    "app.perm.short.edits" to "Edita sol",
    "app.perm.short.full" to "Autònom",
    "app.chat.contextUsed" to "Context fet servir: %d%%",
    "app.perm.readonlyHelp" to "Llegeix el projecte i respon; no canvia cap fitxer ni executa res",
    "app.perm.ask" to "Demana abans de canviar",
    "app.perm.askHelp" to "Pregunta abans de cada edició i de cada ordre que canviï res",
    "app.perm.edits" to "Edicions automàtiques",
    "app.perm.editsHelp" to "Edita dins del projecte sense aprovació manual; les altres accions poden requerir aprovació",
    "app.perm.full" to "Autonomia total",
    "app.perm.fullHelp" to "Executa accions permeses sense aprovació manual; pot fer preguntes per aclarir la feina. Les regles de bloqueig continuen vigents.",
    "app.perm.appliesInAct" to "El permís compta a Actua: triar-ne un hi passa.",
    // El menú «…» del xat: «Permisos» amb el nivell a la dreta; els noms llargs
    // («Edicions automàtiques») hi serien una frase sencera.
    "app.perm.menu" to "Permisos",
    "app.perm.readonlyShort" to "Lectura",
    "app.perm.askShort" to "Demana",
    "app.perm.editsShort" to "Edicions",
    "app.perm.fullShort" to "Autonomia",
    "app.chat.composerPlan" to "Què vols fer? Ho investigaré i et proposaré un pla…",
    "app.modeBadgePlan" to "PLANIFICA",
    "app.modeLabelPlan" to "Planifica",
    "app.mode.more" to "Més",
    "app.mode.goal" to "Objectiu",
    "app.mode.debug" to "Depuració",
    "app.mode.exit" to "Torna a Actua",
    "app.mode.goalHelp" to "Fa preguntes per definir un objectiu persistent",
    "app.mode.debugHelp" to "Hipòtesis, evidència i després l'arranjament",
    "app.perm.title" to "Permís d'Actua",
    "app.composer.attach" to "Adjunta una imatge",
    "app.composer.attachDoc" to "Adjunta un document",
    "app.composer.attachDocHelp" to "PDF, Word, Excel o PowerPoint: l'agent el llegeix i el pot editar",
    "app.composer.docUploading" to "Pujant %s…",
    "app.composer.docAdded" to "Adjuntat %s",
    "app.composer.docDownloading" to "Baixant %s…",
    "app.composer.docError" to "No s'ha pogut pujar: %s",
    "app.composer.attachImage" to "Adjunta una foto",
    "app.composer.attachImageHelp" to "La veuràs al xat i el {vent} rebrà el fitxer",
    "app.composer.imageUploading" to "Pujant %s…",
    "app.composer.imageAdded" to "Adjuntada %s",
    "app.composer.compare" to "Compara models",
    "app.pair.title" to "Gregal {Vents}",
    "app.tour.next" to "Següent",
    "app.tour.start" to "Som-hi!",
    "app.tour.work.title" to "Som els teus vents",
    "app.tour.day.title" to "T'endrecem el dia",
    "app.tour.keep.title" to "Treballem mentre fas altres coses",
    "app.tour.home.title" to "I tot queda a casa",
    "app.tour.work.say" to "Demana'ns el que sigui, que nosaltres hi posem les mans! Som petits però no parem mai.",
    "app.tour.work.window" to "Xat amb el minairó",
    "app.tour.work.you" to "Fes-me una web per al bar de l'Anna, amb la carta i l'horari",
    "app.tour.work.wind" to "Som-hi! Començo per la portada i la carta…",
    "app.tour.work.doing" to "Fent la web: portada, carta, horari",
    "app.tour.work.card" to "Web publicada",
    "app.tour.work.cardSub" to "bar-anna · llesta per compartir",
    "app.tour.day.say" to "Cada matí et porto el dia net i clar, com l'aigua de la font.",
    "app.tour.day.window" to "Avui",
    "app.tour.day.wind" to "Bon dia! Això és el que tens avui:",
    "app.tour.day.ev1" to "09:30 · Dentista",
    "app.tour.day.ev1Sub" to "Surt a les 9: hi ha cua a la Diagonal",
    "app.tour.day.ev2" to "12:00 · Reunió amb l'equip",
    "app.tour.day.ev2Sub" to "T'he preparat els tres punts que van quedar pendents",
    "app.tour.day.mail" to "2 correus importants",
    "app.tour.day.mailSub" to "La gestoria i l'escola: et faig un esborrany?",
    "app.tour.keep.say" to "Encarrega-ho i ves a fer un cafè. Quan acabem, el tió et caga el resultat… amb llacet!",
    "app.tour.keep.window" to "Feina",
    "app.tour.keep.you" to "Compara els mòbils bons de menys de 400 €",
    "app.tour.keep.doing" to "Comparant 12 mòbils i 30 opinions…",
    "app.tour.keep.card" to "Fet! Els 3 millors, amb preus",
    "app.tour.keep.cardSub" to "T'he avisat i ho tens a Desat",
    "app.tour.home.say" to "I tot queda a casa: les teves coses són teves. Ara digue'ns on vivim!",
    "app.tour.home.window" to "On viuen els vents",
    "app.tour.home.phone" to "Aquí mateix, al mòbil",
    "app.tour.home.phoneSub" to "Sense res més: obres i parles",
    "app.tour.home.server" to "O al teu servidor de casa",
    "app.tour.home.serverSub" to "Més potent, i hi entres des d'on vulguis",
    "app.tour.home.lock" to "Les converses i els fitxers, només teus",
    "app.tour.home.lockSub" to "Res surt de casa sense que ho diguis",
    "app.intro.skip" to "Salta",
    "app.pair.say.hello" to "Hola! Som els teus vents. Abans de començar, ens has de dir on viu Gregal.",
    "app.pair.say.device" to "Gregal pot viure aquí mateix, al mòbil. Si ho prefereixes, toca aquí i ens hi posem.",
    "app.pair.say.host" to "On és el teu servidor? Digue'm la IP o l'adreça, i el port si no és el de sempre.",
    "app.pair.say.user" to "I tu qui ets? Posa el teu usuari i la contrasenya, que te la guardarem.",
    "app.pair.say.key" to "Tens una clau del servidor? Dona-me-la i obrim la porta.",
    "app.pair.subtitle" to "Els teus {vents}, a la butxaca",
    "app.pair.host" to "Servidor o el teu compte (carla@servidor)",
    "app.pair.key" to "Clau",
    "app.pair.keyHelp" to "L'adreça, el port i la clau te'ls diu el servidor en engegar-se. Amb un domini https:// el port no cal.",
    "app.pair.useAccount" to "Tinc usuari i contrasenya",
    "app.pair.useKey" to "Connecta amb la clau",
    "app.pair.user" to "Usuari",
    "app.pair.password" to "Contrasenya",
    "app.pair.login" to "Entra",
    "app.pair.tabLogin" to "Entra",
    "app.pair.tabInvite" to "Tinc invitació",
    "app.pair.tabKey" to "Clau",
    "app.pair.invite" to "Codi d’invitació",
    "app.pair.inviteHelp" to "El genera l’administrador a Configuració → Comptes del servidor (caduca en 30 minuts).",
    "app.pair.createAccount" to "Crea el compte",
    "app.pair.passwordMin" to "Mínim %s caràcters",
    "app.pair.showPassword" to "Mostra la contrasenya",
    "app.pair.hidePassword" to "Amaga la contrasenya",
    "app.pair.httpNote" to "Per la xarxa de casa va per HTTP sense xifrar; per internet, fes servir https://.",
    "app.pair.port" to "Port",
    "app.pair.asAccount" to "Entraràs com a %1\$s a %2\$s.",
    "app.pair.say.account" to "T'hem trobat el servidor. Ara només ens falta la teva contrasenya.",
    "app.pair.probe.wait" to "Comprovant el servidor…",
    "app.pair.probe.locked" to "El servidor respon i demana entrar.",
    "app.pair.probe.open" to "El servidor respon, però no té comptes: escriu-ne només l'adreça i entra amb la clau.",
    "app.pair.probe.other" to "Respon, però no sembla un Gregal.",
    "app.pair.probe.down" to "El servidor no respon. Revisa l'adreça i la xarxa.",
    "app.conn.title" to "Calendari i correu",
    "app.conn.help" to "Els teus vents poden mirar el teu Google Calendar i el teu Gmail (només llegir: mai no envien ni accepten res) i fer-te un resum cada matí. Cada compte té els seus.",
    "app.conn.calHelp" to "Google Calendar → Configuració → el teu calendari → «Integra el calendari» → «Adreça secreta en format iCal». Toca aquí per obrir-ho.",
    "app.conn.calName" to "Nom (p. ex. Personal)",
    "app.conn.calUrl" to "Adreça secreta iCal",
    "app.conn.add" to "Afegeix el calendari",
    "app.conn.calAdded" to "Calendari afegit.",
    "app.conn.remove" to "Treu",
    "app.conn.removed" to "Calendari tret.",
    "app.conn.mailHelp" to "Fes servir una contrasenya d'aplicació (cal la verificació en dos passos), no la teva contrasenya de Google. Toca aquí per crear-ne una.",
    "app.conn.mailUser" to "El teu Gmail",
    "app.conn.mailPass" to "Contrasenya d'aplicació (16 lletres)",
    "app.conn.mailPassSaved" to "Desada (buit per conservar-la)",
    "app.conn.connect" to "Connecta",
    "app.conn.save" to "Desa",
    "app.conn.disconnect" to "Desconnecta",
    "app.conn.mailOk" to "Gmail connectat.",
    "app.conn.mailOff" to "Gmail desconnectat.",
    "app.conn.brief" to "Resum del matí",
    "app.conn.briefHelp" to "Cada dia, a l'hora que triïs, un vent et diu què tens al calendari, quins correus demanen atenció i què tens pendent.",
    "app.conn.briefTime" to "Hora (HH:MM)",
    "app.conn.briefWind" to "Qui te'l fa",
    "app.conn.briefOk" to "Resum programat.",
    "app.conn.briefOff" to "Resum desactivat.",
    "app.conn.test" to "Prova la connexió",
    "app.powers.title" to "Poders de servidor",
    "app.powers.help" to "Els teus {vents} fan de sysadmin en aquesta màquina: fan i canvien webs (també les que ja serveix), despleguen i obren túnels de Cloudflare. Sense sudo ni tocar el Gregal. Mai per als altres comptes.",
    "app.powers.machine" to "A la màquina: %s",
    "app.powers.notes" to "Notes del servidor",
    "app.powers.notesHelp" to "El que els {vents} saben de la màquina: webs, carpetes, dominis, com es despleguen. Sense contrasenyes.",
    "app.powers.save" to "Desa les notes",
    "app.mode.code" to "Codi",
    "app.mode.vents" to "{Vents}",
    "app.mode.ventsAttention" to "Un {vent} treballa o té novetats",
    "app.invite.title" to "Convida algú",
    "app.invite.help" to "Genera un enllaç i un QR d'un sol ús (caduquen en 30 minuts). Obert al mòbil, l'enllaç obre Gregal {Vents} connectat a aquest servidor, a punt per crear-hi el compte; sense l'app, explica com instal·lar-la.",
    "app.invite.create" to "Genera una invitació",
    "app.invite.shareButton" to "Comparteix la invitació",
    "app.invite.share" to "T'he convidat a Gregal {Vents}. Obre l'app, toca «Afegeix un servidor» i tria «Tinc invitació».\nServidor: %s\nCodi (caduca en 30 minuts): %s",
    "app.invite.failed" to "No s'ha pogut crear la invitació. %s",
    "app.invite.notConfigured" to "El servidor no té comptes activats (GREGAL_ACCOUNTS_DIR).",
    "app.invite.shareLink" to "T'he convidat a Gregal {Vents}. Obre aquest enllaç al mòbil (caduca en 30 minuts):\n%1\$s\n\nSi no tens l'app, l'enllaç t'explica com instal·lar-la. Servidor: %2\$s · Codi: %3\$s",
    "app.invite.scan" to "O que escanegi aquest QR amb la càmera del mòbil.",
    "app.pair.inviteFor" to "Invitació a %s: tria el teu nom d'usuari i una contrasenya.",
    "app.pair.inviteLater" to "Ara no",
    "app.feines.loadFailed" to "No s'han pogut llegir les feines",
    "app.server.signOut" to "Surt del compte (%s)",
    "app.server.signedOut" to "Has sortit del compte. Pots tornar a entrar quan vulguis.",
    "app.server.sessionExpired" to "La sessió ja no és vàlida (contrasenya canviada o compte tancat). Torna a entrar.",
    "app.pair.token" to "Token (GREGAL_API_TOKEN)",
    "app.pair.connect" to "Connecta",
    "app.pair.showToken" to "O enganxa un token",
    "app.pair.hideToken" to "Amagar el token",
    "app.nav.menu" to "Menú",
    "app.nav.ventet" to "Ventet",
    "app.crew.title" to "Fes-ho en grup",
    "app.crew.intro" to "Explica la feina. Gregal proposa qui la pot fer: els {vents} que ja en saben i especialistes nous si en falten. En parlaran entre ells (i amb tu), un la farà i un altre la revisarà. Els {vents} nous es queden, amb la seva memòria, per a les feines que vinguin.",
    "app.crew.hint" to "Què cal fer?",
    "app.crew.propose" to "Proposa un grup",
    "app.crew.thinking" to "Mirant qui ho pot fer…",
    "app.crew.start" to "Fes-ho en grup",
    "app.crew.cancel" to "Cancel·la",
    "app.crew.new" to "Nou",
    "app.crew.error" to "No s'ha pogut fer. Torna-ho a provar.",
    "app.crew.errTimeout" to "El servidor no ha respost a temps.",
    "app.crew.errNetwork" to "No arribo al servidor.",
    "app.crew.startedElsewhere" to "El grup ja hi treballa: el trobaràs a la llista de xats.",
    "app.crew.step.discussing" to "El grup en parla…",
    "app.crew.step.waiting" to "El grup espera la teva resposta",
    "app.crew.debate" to "%d vents hi han dit la seva",
    "app.vents.askingWind" to "Preguntant a %s",
    "app.vents.askingWinds" to "Preguntant a %d vents",
    "app.vents.askedWind" to "Ha preguntat a %s",
    "app.vents.askedWinds" to "Ha preguntat a %d vents",
    "app.crew.round" to "Volta del grup",
    "app.crew.result" to "Resultat",
    "app.crew.waitingAnswer" to "El grup espera la teva resposta: respon aquí sota i la feina continuarà.",
    "app.crew.answerHint" to "Respon al grup…",
    "app.crew.step.working" to "El grup hi treballa…",
    "app.crew.step.done" to "Feina enllestida",
    "app.crew.step.failed" to "Cal revisar-ho",
    "app.crew.step.interrupted" to "Aturada: el servidor es va reiniciar",
    "app.crew.prog.roundOf" to "Volta %d de %d",
    "app.crew.prog.round" to "Volta %d",
    "app.crew.prog.min" to "%d min",
    "app.crew.prog.lessMin" to "menys d’1 min",
    "app.crew.prog.idle" to "sense senyal fa %d min",
    "app.crew.prog.file1" to "%d fitxer: %s",
    "app.crew.prog.files" to "%d fitxers: %s",
    "app.work.how" to "Com funciona",
    "app.work.howInspect" to "Llegeix el projecte i respon sense tocar cap fitxer.",
    "app.work.howImplement" to "Fa els canvis; els que són sensibles demanen la teva aprovació.",
    "app.work.howResultTitle" to "Al xat del projecte",
    "app.sess.kindWind" to "{Vent}",
    "app.sess.kindGroup" to "En grup",
    "app.sess.kindAgent" to "Agent",
    "app.nav.sectionAgent" to "Agent",
    "app.nav.sectionCode" to "Programar",
    "app.nav.codeChat" to "Xat de programació",
    "app.settings.title" to "Configuració",
    "app.settings.accountSection" to "Compte i connexió",
    "app.settings.connected" to "Comptes connectats",
    "app.place.local" to "Treballes en aquest dispositiu",
    "app.place.server" to "Treballes al servidor %s",
    "app.place.as" to " com a %s",
    "app.place.help" to "Les converses i els {vents} es queden on es creen: els d'aquest dispositiu no es veuen al servidor, ni al revés. Canviar de lloc no esborra res.",
    "app.server.add" to "Connecta a un servidor",
    "app.settings.prefsAbout" to "Idioma, aparença, models i connexions",
    "app.settings.computerAbout" to "On treballa Gregal i què hi pots fer",
    "app.settings.localAbout" to "Esdeveniments i notícies del lloc on ets",
    "app.settings.guideAbout" to "Què li pots demanar i com treballa",
    "app.settings.myWindsAbout" to "Crea, canvia i organitza els teus {vents}",
    "app.settings.codeAbout" to "L’agent de codi, les seves converses, el projecte i la feina",
    "app.settings.codeWork" to "Feina de codi",
    "app.drawer.allConversations" to "Totes les converses",
    "app.drawer.showMore" to "Mostra’n més (%d)",
    "app.drawer.showLess" to "Mostra’n menys",
    "app.drawer.work" to "Feina",
    "app.drawer.delegate" to "Encarrega una feina",
    "app.drawer.profile" to "Nom i foto",
    "app.nav.sectionAutomate" to "Automatitza",
    "app.nav.sectionTools" to "Eines",
    "app.vents.crew" to "Els teus vents",
    "app.vents.squad.daily" to "Dia a dia",
    "app.vents.squad.data" to "Ciència de dades",
    "app.vents.squad.software" to "Software i seguretat",
    "app.vents.squad.personal" to "Els teus {vents}",
    "app.vents.manage" to "Gestiona els {vents}",
    "app.vents.manageDone" to "Torna als teus vents",
    "app.nav.project" to "Projecte",
    "app.nav.github" to "GitHub (només lectura)",
    "app.nav.undoTurn" to "Desfés els canvis del torn",
    "app.chat.hint" to "Pregunta sobre el projecte…",
    "app.chat.empty" to "Com va tot?",
    "app.chat.working" to "≋ treballant…",
    "app.chat.workingCaps" to "TREBALLANT",
    "app.chat.queued" to "1 petició a la cua · s'enviarà sola",
    "app.chat.attachment" to "@fitxer adjunta context",
    "app.chat.plan" to "◇ Fes-ne un pla",
    "app.chat.planLabel" to "PLA",
    "app.chat.planning" to "PLA · explorant…",
    "app.chat.execute" to "Executa",
    "app.chat.discard" to "Descarta",
    "app.chat.addImage" to "Afegeix imatge",
    "app.chat.dictate" to "Dicta",
    "app.chat.voicePrompt" to "Parla…",
    "app.chat.voiceUnavailable" to "El reconeixement de veu no està disponible en aquest mòbil.",
    "app.chat.send" to "Envia",
    "app.chat.scrollBottom" to "Baixa al final",
    "app.chat.busyNotice" to "≋ Agent ocupat · la teva petició es posarà a la cua",
    "app.chat.queuedNotice" to "⏳ Agent ocupat — he deixat la teva petició a la cua.",
    "app.chat.continueQueued" to "≋ Ara sí — continuo la teva petició.",
    "app.chat.free" to "≋ Lliure — digues.",
    "app.chat.busyTimeout" to "L'agent continua ocupat després de 2 min.",
    "app.chat.compareBusy" to "L'agent està ocupat; espera que acabi abans de comparar models.",
    "app.chat.compareEmpty" to "Cap model ha retornat resposta",
    "app.chat.questionTitle" to "Gregal et pregunta",
    "app.chat.questionFree" to "Escriu la teva resposta…",
    "app.chat.questionPick" to "Toca una opció per respondre",
    "app.chat.questionWrite" to "Escriu la resposta a sota",
    "app.chat.questionOr" to "o escriu-la tu",
    "app.chat.questionTimeoutHelp" to "Si no contestes a temps, l'agent continua sol.",
    "app.chat.questionLeave" to "Deixa-ho",
    "app.chat.questionAnswer" to "↩︎ Resposta: %s",
    "app.chat.questionEmpty" to "(buit)",
    "app.chat.questionTimeout" to "◌ La pregunta ha caducat sense resposta.",
    "app.chat.approvalTimeout" to "◌ L'aprovació ha caducat sense resposta.",
    "app.chat.approvalTimeoutDenied" to "◌ L'aprovació ha caducat sense resposta: l'acció s'ha denegat.",
    "app.chat.approvalAllowedAlways" to "🧠 %s · permès sempre en aquest projecte",
    "app.chat.approvalAllowed" to "✅ %s · permès",
    "app.chat.approvalDenied" to "⛔️ %s · denegat",
    "app.chat.approvalError" to "⚠️ Aprovació: %s",
    "app.chat.approvalNoPayload" to "⚠️ El servidor ha enviat una aprovació sense dades estructurades.",
    "app.chat.questionNoPayload" to "⚠️ El servidor ha enviat una pregunta sense dades estructurades.",
    "app.chat.compactedStatus" to "Conversa compactada (%d → %d missatges)",
    "app.chat.compacted" to "≋ Context compactat automàticament",
    "app.preview.html" to "Prototip HTML",
    "app.preview.markdown" to "Document Markdown",
    "app.preview.openBrowser" to "Obre al navegador",
    "app.preview.unreachable" to "No es pot carregar %s des del mòbil. El servidor de desenvolupament ha d'escoltar a totes les adreces (0.0.0.0), no només a localhost; o obre-la al navegador.",
    "app.publish.action" to "Publica",
    "app.publish.link" to "Enllaç",
    "app.publish.title" to "Publica la web",
    "app.publish.done" to "Web publicada",
    "app.publish.busy" to "Publicant al servidor…",
    "app.publish.error" to "No s'ha pogut publicar: %s",
    "app.publish.retry" to "Torna-ho a provar",
    "app.publish.copy" to "Copia",
    "app.publish.copied" to "Copiat",
    "app.publish.share" to "Comparteix",
    "app.publish.update" to "Publica aquesta versió",
    "app.publish.unpublish" to "Despublica",
    "app.publish.close" to "Fet",
    "app.publish.snapshot" to "És una còpia: el que canviï després no hi surt fins que no tornis a publicar (l'enllaç es manté). Qui tingui l'enllaç la pot veure sense l'app.",
    "app.publish.onlyNetwork" to "Aquest enllaç només funciona on s'arriba al teu servidor (la xarxa de casa). Per compartir-lo amb qualsevol, configura el servidor amb un domini (GREGAL_PUBLIC_URL).",
    "app.publish.onlyPhone" to "Gregal funciona dins d'aquest mòbil: l'enllaç només s'obre aquí. Connecta't a un servidor per compartir-lo.",
    "app.chat.verifyStart" to "Verificant: %s",
    "app.chat.stepsExhausted" to "⚠️ S'han esgotat els %d passos: la feina pot quedar a mitges.",
    "app.chat.toolTextFallback" to "El model ha escrit la crida d'eina com a text: no s'ha executat.",
    "app.chat.fallback" to "↪ Primari caigut · respon %s",
    "app.chat.cancelled" to "⛔️ Torn cancel·lat",
    "app.chat.runQueued" to "En cua…",
    "app.chat.runStarted" to "Treballant…",
    "app.work.todoTitle" to "Tasca",
    "app.result.sourcesOne" to "1 font",
    "app.result.sourcesN" to "{n} fonts",
    "app.card.serves" to "{n} racions",
    "app.card.ingredients" to "Ingredients",
    "app.card.steps" to "Passos",
    "app.card.total" to "Total",
    "app.card.details" to "Detalls",
    "app.card.less_details" to "Menys",
    "app.card.less" to "Menys racions",
    "app.card.more" to "Més racions",
    "app.result.agoNow" to "ara mateix",
    "app.result.agoMin" to "fa {n} min",
    "app.result.agoH" to "fa {n} h",
    "app.result.agoD" to "fa {n} d",
    "app.chat.rewindDescription" to "Restaura el contingut d'abans de la sessió (no usa git).",
    "app.chat.rewindEmpty" to "Cap fitxer tocat aquesta sessió.",
    "app.chat.githubTitle" to "GitHub · només lectura",
    "app.chat.githubList" to "Llista",
    "app.chat.githubView" to "Veure",
    "app.chat.githubDiff" to "Diff",
    "app.chat.githubChecks" to "Checks",
    "app.chat.githubNumber" to "Número (opcional)",
    "app.chat.githubSearch" to "Cerca opcional",
    "app.chat.githubRepo" to "owner/repo (opcional)",
    "app.chat.githubRun" to "Consulta",
    "app.chat.retry" to "Torna-hi",
    "app.chat.errorTitle" to "No s'ha pogut acabar el torn",
    "app.chat.errorShow" to "Mostra els detalls",
    "app.chat.errorHide" to "Amaga els detalls",
    "app.chat.copied" to "Copiat",
    "app.chat.modeCode" to "◆ Codi",
    "app.chat.modeInspect" to "◉ Consulta (només lectura)",
    "app.chat.modeChat" to "◇ Xat",
    "app.chat.modeGoal" to "◆ Objectiu",
    "app.chat.composerInspect" to "Consulta el projecte, sense modificar res…",
    "app.chat.composerGoal" to "Concreta l'objectiu (no executa)…",
    "app.chat.composerCode" to "Explica què vols fer…",
    "app.modeBadgeCode" to "ACTUA",
    "app.modeBadgeChat" to "PREGUNTA",
    "app.modeBadgeGoal" to "OBJECTIU",
    "app.modeLabelCode" to "Actua",
    "app.modeLabelChat" to "Pregunta",
    "app.modeLabelGoal" to "Objectiu",
    "app.activity.blocked" to "Activitat · %d accions bloquejades",
    "app.activity.blockedOne" to "Activitat · 1 acció bloquejada",
    "app.activity.tools" to "Eines · %d crides",
    "app.activity.toolsOne" to "Eines · 1 crida",
    "app.activity.steps" to "Activitat · %d passos",
    "app.activity.stepsOne" to "Activitat · 1 pas",
    "app.activity.show" to "Mostra",
    "app.activity.hide" to "Amaga",
    "app.code.copy" to "Copia",
    "app.code.language" to "codi",
    "app.table.moreFiles" to "+ %d files més",
    "app.sess.search" to "Cerca…",
    "app.sess.delete" to "Esborra",
    "app.sess.empty" to "Cap conversa desada",
    "app.sess.loading" to "Carregant les sessions…",
    "app.sess.untitled" to "Conversa sense títol",
    "app.sess.oneMessage" to "1 missatge",
    "app.sess.messages" to "%d missatges",
    "app.sess.current" to "actual",
    "app.sess.projects" to "Projectes",
    "app.sess.pinned" to "Fixades",
    "app.sess.more" to "Mostra'n %d més",
    "app.sess.less" to "Mostra'n menys",
    "app.sess.subsessions" to "Subsessions de «%s»",
    "app.sess.expand" to "Desplega",
    "app.sess.collapse" to "Plega",
    "app.sess.expanded" to "Desplegat",
    "app.sess.collapsed" to "Plegat",
    "app.wind.sessions" to "Sessions",
    "app.wind.sessionsEmpty" to "Cap sessió més enllà de la conversa actual",
    "app.wind.sessionMsgs" to "%d missatges",
    "app.wind.sessionCurrent" to "oberta",
    "app.wind.sessionsNew" to "Nova sessió",
    "app.sess.activeTitle" to "Agent en execució",
    "app.sess.show" to "Veure",
    "app.sess.hide" to "Amaga",
    "app.sess.readOnlyRefresh" to "Només lectura · actualitza cada 3 s",
    "app.sess.noActivity" to "Encara no hi ha activitat rebuda.",
    "app.sess.today" to "Avui",
    "app.sess.yesterday" to "Ahir",
    "app.sess.week" to "Aquesta setmana",
    "app.sess.month" to "Aquest mes",
    "app.sess.older" to "Abans",
    "app.off.title" to "Office",
    "app.off.empty" to "Cap document",
    "app.off.pick" to "Tria un document",
    "app.off.view" to "Vista",
    "app.off.text" to "Text",
    "app.off.ask" to "Demana a l'agent",
    "app.off.download" to "Baixa",
    "app.off.change" to "Canvia de document",
    "app.off.quick.resume" to "Resumeix",
    "app.off.quick.fix" to "Corregeix",
    "app.off.quick.translate" to "Tradueix",
    "app.off.quick.explain" to "Explica les dades",
    "app.off.emptyHelp" to "Puja un PDF, .docx, .xlsx o .pptx i demana a l'agent que el resumeixi, corregeixi, tradueixi o n'ompli el formulari.",
    "app.off.closeDoc" to "Tanca el document",
    "app.off.document" to "Document",
    "app.off.edit" to "Edita",
    "app.off.sheet" to "Full (p. ex. Dades)",
    "app.off.cell" to "Cel·la (B2)",
    "app.off.value" to "Valor",
    "app.off.setValue" to "Posa valor",
    "app.off.findText" to "Cerca text",
    "app.off.replaceWith" to "Substitueix per",
    "app.off.replace" to "Substitueix",
    "app.off.fileTypeError" to "⚠️ Cal un .pdf, .docx, .xlsx o .pptx (has triat: %s)",
    "app.off.fileReadError" to "⚠️ No s'ha pogut llegir el fitxer",
    "app.off.fileTooLarge" to "⚠️ Màxim %d MB (el fitxer en fa %d MB)",
    "app.off.fileOpenError" to "⚠️ No s'ha pogut obrir el fitxer: %s",
    "app.off.downloadError" to "⚠️ No s'ha pogut baixar el document",
    "app.off.downloadWriteError" to "⚠️ No s'ha pogut desar el fitxer: %s",
    "app.off.downloadCreateError" to "⚠️ No s'ha pogut crear el fitxer",
    "app.off.downloadSaved" to "✓ Desat a Descàrregues: %s",
    "app.off.uploading" to "Pujant…",
    "app.off.applying" to "Aplicant…",
    "app.off.renderLoading" to "carregant…",
    "app.off.emptySheet" to "(full buit)",
    "app.off.noSlides" to "sense diapos",
    "app.off.renderErrorPrefix" to "No s'ha pogut pintar: ",
    "app.off.renderErrorSuffix" to ". Mira la pestanya Text.",
    "app.off.renderTooLarge" to "Fitxer gros: el pinto en text (%d MB)",
    "app.off.askContext" to "Al document %s — @%s\n\n%s",
    "app.off.quick.findErrors" to "Troba errors",
    "app.off.prompt.xlsxExplain" to "Explica què conté aquest full de càlcul: fulls, columnes i què representen les dades.",
    "app.off.prompt.xlsxErrors" to "Revisa aquest full de càlcul i digue'm cel·les buides, valors sospitosos o incoherències.",
    "app.off.prompt.pptxResume" to "Resumeix aquesta presentació diapositiva a diapositiva.",
    "app.off.prompt.pptxFix" to "Corregeix l'ortografia d'aquesta presentació amb office_edit (op=replace). Digue'm què has canviat.",
    "app.off.prompt.docResume" to "Resumeix aquest document en 5 punts.",
    "app.off.prompt.docFix" to "Corregeix l'ortografia i la gramàtica d'aquest document amb office_edit (op=replace), sense canviar-ne el sentit. Digue'm què has canviat.",
    "app.off.prompt.docTranslate" to "Tradueix aquest document a l'anglès amb office_edit (op=replace), paràgraf a paràgraf.",
    "app.off.quick.keyData" to "Dades clau",
    "app.off.quick.fillForm" to "Omple el formulari",
    "app.off.prompt.pdfResume" to "Resumeix aquest PDF en 5 punts. Llegeix-lo amb pdf_read; si alguna pàgina és escanejada, mira-la com a imatge.",
    "app.off.prompt.pdfKeyData" to "Extreu les dades clau d'aquest PDF (dates, imports, parts, terminis) en una taula.",
    "app.off.prompt.pdfFill" to "Mira quins camps té el formulari d'aquest PDF (pdf_read detail=info) i pregunta'm les dades que falten abans d'omplir-lo amb pdf_edit (op=fill_form).",
    "app.off.pdfMorePages" to "Es mostren %d de %d pàgines; la resta, a la pestanya Text.",
    "app.jobs.title" to "Tasques",
    "app.jobs.add" to "Nova tasca",
    "app.jobs.empty" to "Cap tasca",
    "app.jobs.emptyHelp" to "Crea'n una amb el +: notícies diàries, resums o vigilàncies.",
    "app.jobs.scheduled" to "Programats",
    "app.jobs.recentRuns" to "Últimes execucions",
    "app.jobs.unnamed" to "(sense nom)",
    "app.jobs.next" to "vinent %s",
    "app.jobs.last" to "últim: %s",
    "app.jobs.runNow" to "Ara",
    "app.jobs.more" to "Més",
    "app.jobs.edit" to "Edita",
    "app.jobs.active" to "actiu",
    "app.jobs.paused" to "pausat",
    "app.jobs.done" to "LLEST",
    "app.jobs.error" to "ERROR",
    "app.jobs.newTitle" to "📰 Nova tasca",
    "app.jobs.editTitle" to "📰 Edita la tasca",
    "app.jobs.name" to "Nom",
    "app.jobs.prompt" to "Instruccions per a l'agent",
    "app.jobs.daily" to "Diària",
    "app.jobs.interval" to "Interval",
    "app.jobs.manual" to "Manual",
    "app.jobs.time" to "Hora",
    "app.jobs.everyHours" to "Cada quantes hores",
    "app.jobs.telegram" to "Avisa per Telegram",
    "app.jobs.emptyJobName" to "(tasca)",
    "app.jobs.everyDayLabel" to "Cada dia %s",
    "app.jobs.everyIntervalLabel" to "Cada %s",
    "app.jobs.doneWord" to "llest",
    "app.jobs.errorWord" to "error",
    "app.jobs.noDetail" to "(sense detall)",
    "app.jobs.retry" to "Torna-hi",
    "app.jobs.retryQueued" to "Torna a executar-se ara…",
    "app.jobs.retryStarting" to "L'he tornat a engegar, ja et diré alguna cosa",
    "app.jobs.retryFailed" to "No s'ha pogut tornar a engegar (potser la rutina ja no existeix). Torna-ho a provar:",
    "app.jobs.templates" to "Comença amb una plantilla",
    "app.jobs.tpl.techName" to "Notícies tecnològiques",
    "app.jobs.tpl.techPrompt" to "Cerca a la web les notícies de tecnologia d'avui i fes-ne un resum: les 5 més importants, cadascuna amb dues línies i l'enllaç a la font.",
    "app.jobs.tpl.worldName" to "Titulars del dia",
    "app.jobs.tpl.worldPrompt" to "Cerca a la web els titulars d'avui (món, Europa i Catalunya) i resumeix-los en punts curts amb l'enllaç a cada font.",
    "app.jobs.tpl.watchName" to "Vigila un tema",
    "app.jobs.tpl.watchPrompt" to "Cerca a la web novetats sobre TEMA de les últimes 12 hores. Si no n'hi ha cap d'important, digues-ho en una línia.",
    "app.jobs.notif.channel" to "Tasques programades",
    "app.jobs.notif.channelDescription" to "El resultat de les tasques programades, com el resum de notícies del matí.",
    "app.jobs.notif.running" to "Gregal fa una tasca programada…",
    "app.jobs.notif.failed" to "%s: no ha anat bé",
    "app.jobs.notif.publicTitle" to "Gregal: tasca acabada",
    "app.jobs.notif.blockedTitle" to "Una tasca no ha pogut començar",
    "app.jobs.notif.blockedBody" to "Android no ha deixat engegar Gregal en segon pla. Obre l'app i permet les alarmes exactes.",
    "app.jobs.bg.ok" to "Les tasques corren amb l'app tancada i el resultat t'arriba com a notificació.",
    "app.jobs.bg.exact" to "Permet les alarmes exactes perquè les tasques comencin a l'hora, també amb l'app tancada.",
    "app.jobs.bg.exactBtn" to "Permet",
    "app.jobs.bg.notif" to "Activa les notificacions per rebre el resultat de cada tasca.",
    "app.jobs.bg.notifBtn" to "Activa",
    "app.jobs.bg.battery" to "Corren encara que el mòbil dormi. Si un dia no n'arriba alguna, treu-li les restriccions de bateria: alguns fabricants aturen les apps igualment.",
    "app.jobs.bg.batteryBtn" to "Bateria",
    "app.flow.back" to "Torna",
    "app.flow.steps" to "%d passos",
    "app.flow.input" to "Entrada (opcional)",
    "app.flow.progress" to "Progrés",
    "app.flow.step" to "pas",
    "app.flow.toChat" to "Parla'n al xat",
    "app.goals.title" to "Objectius",
    "app.goals.empty" to "Cap objectiu",
    "app.goals.emptyHelp" to "Demana a l'agent un objectiu en mode Objectiu i aquí el podràs executar.",
    "app.goals.run" to "Executa",
    "app.goals.more" to "Més",
    "app.goals.completed" to "Completat",
    "app.goals.pending" to "Pendent",
    "app.notifications.channel" to "Respostes de Gregal",
    "app.notifications.channelDescription" to "Avisa quan Gregal ha acabat una resposta",
    "app.notifications.permissionMissing" to "Sense permís d'avisos, el streaming funciona però no et podré avisar en segon pla.",
    "app.notifications.readyTitle" to "Gregal ha acabat",
    "app.notifications.replyTitle" to "Resposta rebuda",
    "app.notifications.readyBody" to "Tens una resposta preparada.",
    "app.notifications.partialTitle" to "Resposta parcial",
    "app.notifications.partialBody" to "La resposta ha quedat a mitges. Obre la conversa per veure què falta.",
    "app.notifications.failedTitle" to "No s'ha pogut acabar",
    "app.notifications.failedBody" to "El torn ha fallat. Obre la conversa per veure l'error i el que s'ha conservat.",
    "app.notifications.workingTitle" to "Gregal està treballant",
    "app.notifications.workingBody" to "Mantinc la connexió mentre arriba la resposta.",
    "app.notifications.you" to "Tu",
    "app.setup.welcome" to "Benvingut a Gregal",
    "app.setup.title" to "Connecta un model",
    "app.setup.changeTitle" to "Canvia el proveïdor o la clau",
    "app.setup.help" to "Gregal fa servir el model d'un proveïdor amb la teva clau d'API. Tria'n un i enganxa-hi la clau.",
    "app.setup.where" to "Aconsegueix la clau a %s",
    "app.setup.newProvider" to "Afegeix un proveïdor nou",
    "app.setup.newProviderHelp" to "Per a un servidor teu o un altre OpenAI-compatible: el nom és el que veuràs a la llista i l'URL ha de començar per http:// o https://.",
    "app.setup.name" to "Nom",
    "app.setup.nameHelp" to "Lletres, xifres, guions i guions baixos",
    "app.setup.url" to "URL del proveïdor",
    "app.setup.add" to "Afegeix-lo",
    "app.setup.cancel" to "Cancel·la",
    "app.setup.errName" to "Cal un nom",
    "app.setup.errNameChars" to "El nom només pot tenir lletres, xifres, guions i guions baixos",
    "app.setup.errUrl" to "Cal l'URL del proveïdor",
    "app.setup.errUrlScheme" to "L'URL ha de començar per http:// o https://",
    "app.setup.errKey" to "Cal la clau del proveïdor",
    "app.setup.save" to "Desa i comença",
    "app.setup.stored" to "La clau es desa només en aquest dispositiu, fora de les còpies de seguretat.",
    "app.setup.ready" to "Llest: tots els rols fan servir aquest proveïdor.",
    "app.menu.providerLocal" to "servidor local, sense clau",
    "app.menu.keyDevice" to "La clau es desa en aquest dispositiu, fora de les còpies de seguretat.",
    "app.prefs.server" to "Servidor",
    "app.carpeta.title" to "Carpeta de treball",
    "app.carpeta.none" to "Sense carpeta",
    "app.carpeta.help" to "Els {vents} llegeixen, escriuen i executen ordres aquí dins. Els canvis importants sempre demanen la teva aprovació.",
    "app.carpeta.projects" to "Projectes",
    "app.carpeta.noProjects" to "Encara no hi ha cap projecte recordat. Tria'n un navegant pel disc.",
    "app.carpeta.browse" to "Navega pel disc",
    "app.carpeta.repo" to "repo",
    "app.carpeta.up" to "Carpeta de dalt",
    "app.carpeta.home" to "Carpeta de casa",
    "app.carpeta.inUse" to "En ús",
    "app.carpeta.missing" to "Ja no hi és",
    "app.carpeta.use" to "Treballa en aquesta carpeta",
    "app.carpeta.alreadyHere" to "Ja hi treballes, aquí",
    "app.carpeta.change" to "Canvia",
    "app.carpeta.typePath" to "O escriu una ruta",
    "app.carpeta.go" to "Vés-hi",
    "app.carpeta.retry" to "Reintenta",
    "app.carpeta.changed" to "Ara els {vents} treballen a %s",
    "app.carpeta.hidden" to "%d carpetes amagades (començades per punt o paquets)",
    "app.carpeta.truncated" to "N'hi ha més, però la llista s'ha tallat per no ofegar-se.",
    "app.carpeta.stopRun" to "Hi ha una feina en curs. Atura-la (o espera que acabi) i torna-ho a provar: la carpeta no es pot canviar a mig camí.",
    "app.carpeta.noExists" to "Aquesta carpeta no existeix al servidor.",
    "app.carpeta.generic" to "No s'ha pogut canviar la carpeta.",
    "app.prefs.serverRemote" to "Servidor remot · %s",
    "app.prefs.model" to "Model i clau",
    "app.prefs.modelHelp" to "Canvia de proveïdor o de clau: tots els rols passen al proveïdor triat.",
    "app.tempesta.title" to "A fons",
    "app.tempesta.composerHelp" to "Diversos vents hi treballen i et donen una sola resposta.",
    "app.tempesta.help" to "Amb «A fons», tres agents treballen alhora la pregunta i una síntesi n’escriu una sola resposta. Tria el model de cadascun.",
    "app.tempesta.auto" to "Automàtic",
    "app.tempesta.direct" to "Directe",
    "app.tempesta.directHelp" to "Respon pas a pas i comprova els fets clau.",
    "app.tempesta.sources" to "Fonts",
    "app.tempesta.sourcesHelp" to "Busca fonts oficials i actuals.",
    "app.tempesta.skeptic" to "Advocat del diable",
    "app.tempesta.skepticHelp" to "Busca el parany o l’alternativa millor.",
    "app.tempesta.synth" to "Síntesi",
    "app.tempesta.synthHelp" to "Ajunta els esborranys en una sola resposta.",
    "app.tempesta.loadFailed" to "No s’han pogut llegir els models d’«A fons»: %s",
    "app.gabinet.title" to "Amb equip: pla i feina",
    "app.gabinet.help" to "Amb equip, Gregal fa el pla i reparteix la feina entre treballadors. Tria un model fort per al pla i un de ràpid per a la feina: els treballadors van sense raonament ocult i amb més espai per escriure.",
    "app.gabinet.auto" to "Automàtic",
    "app.gabinet.chief" to "Pla i revisió",
    "app.gabinet.chiefHelp" to "Reparteix la feina i ajunta el resultat. Hi va bé el model més fort.",
    "app.gabinet.worker" to "Feina",
    "app.gabinet.workerHelp" to "Cada treballador fa la seva part. Hi va bé un model ràpid.",
    "app.prefs.themeHelp" to "«Sistema» segueix el tema del telèfon.",
    "app.chat.stopped" to "Aturat",
    "app.notifications.needsYouTitle" to "Gregal t'espera",
    "app.notifications.needsYouBody" to "L'agent necessita una resposta o un permís per continuar.",
    "app.feines.title" to "Feina",
    "app.feines.sec.waiting" to "T'espera",
    "app.feines.sec.now" to "Ara",
    "app.feines.sec.scheduled" to "Programat",
    "app.feines.sec.done" to "Fet",
    "app.feines.doneEmpty" to "Quan Gregal o un grup acabin una feina llarga, el resultat quedarà aquí per obrir-lo.",
    "app.corner.title" to "El Racó dels {vents}",
    "app.games.title" to "Partits",
    "app.arena.title" to "Arena",
    "app.arena.row" to "Competició de prompts: el teu .md contra el dels altres",
    "app.arena.stream" to "En directe",
    "app.arena.mine" to "El teu .md d'estratègia",
    "app.arena.display" to "Nom a la competició",
    "app.arena.starter" to "Plantilla",
    "app.arena.save" to "Desa",
    "app.arena.saved" to "Desat ✓",
    "app.arena.practice" to "Partit de prova contra un bot (avui en queden %d):",
    "app.arena.ranking" to "Rànquing",
    "app.arena.matches" to "Partits",
    "app.games.row" to "Futbol americà entre els teus {vents}",
    "app.games.play" to "Juga un partit",
    "app.games.stop" to "Atura el partit",
    "app.games.today" to "Avui %d de %d",
    "app.games.list" to "Partits",
    "app.games.status.pregame" to "preparant-se",
    "app.games.status.live" to "en directe",
    "app.games.status.final" to "final",
    "app.games.status.stopped" to "aturat",
    "app.games.status.failed" to "ha fallat",
    "app.corner.row" to "La seva pàgina: la fan ells, quan volen",
    "app.corner.working" to "Hi estan treballant…",
    "app.corner.paused" to "En pausa: no hi treballen ni gasten res",
    "app.corner.off" to "Apagat: no gasten res fins que els deixis treballar",
    "app.corner.reverted" to "v%d · has tornat a la v%d",
    "app.corner.versionBy" to "v%d · feta per %s, revisada per %s",
    "app.corner.page" to "Pàgina",
    "app.corner.journal" to "Diari",
    "app.corner.versions" to "Versions",
    "app.corner.meet" to "Crida'ls ara",
    "app.corner.stop" to "Atura-ho ara",
    "app.corner.pause" to "Pausa",
    "app.corner.resume" to "Deixa'ls treballar",
    "app.corner.spend" to "Avui %d/%d crides",
    "app.corner.blank" to "Encara és un full en blanc. Els {vents} hi treballaran quan en tinguin ganes; si no vols esperar, crida'ls ara.",
    "app.corner.commentHint" to "Digue'ls què en penses",
    "app.corner.send" to "Envia",
    "app.corner.back" to "Torna-hi",
    "app.corner.nothing" to "Encara no hi ha res.",
    "app.feines.running" to "%d en marxa",
    "app.feines.empty" to "Encara no hi ha cap feina",
    "app.feines.emptyHelp" to "Aquí veuràs el que Gregal fa per tu: el que t'espera, el que fa ara, el que té programat i el que ha acabat.",
    "app.feines.st.running" to "En marxa",
    "app.feines.st.done" to "Feta",
    "app.feines.st.failed" to "Cal revisar-la",
    "app.feines.st.cancelled" to "Cancel·lada",
    "app.feines.st.interrupted" to "Aturada: el servidor es va reiniciar",
    "app.feines.thread" to "Obre el fil",
    "app.feines.finished" to "Feina acabada: %s",
    "app.feines.remove" to "Treu",
    "app.feines.removeTitle" to "Treure aquesta feina?",
    "app.feines.removeAsk" to "«%s» surt del tauler i se n'esborra l'historial. Els fitxers que ha fet es queden on són.",
    "app.feines.removed" to "Feina treta del tauler",
    "app.feines.removeFailed" to "No s'ha pogut treure: %s",
    "app.feines.failedNotice" to "Una feina no s'ha pogut acabar: %s",
    "app.feines.interruptedNotice" to "Una feina s'ha aturat (el servidor es va reiniciar): %s",
    "app.feines.binary" to "Aquest fitxer no és text: obre'l des de l'ordinador.",
    "app.feines.tooBig" to "Aquest fitxer és massa gran per veure'l al mòbil.",
    "app.inbox.yesterday" to "ahir",
    "app.cap.going" to "Preparant el xat…",
    "app.cap.sleepy" to "Zzz… (toca'm si em necessites)",
    "app.cap.hungry" to "Tinc una gana… em dones una galeta? 🍪",
    "app.cap.level" to "Nv %d",
    "app.cap.statHappy" to "Alegria",
    "app.cap.statEnergy" to "Energia",
    "app.cap.statFull" to "Panxa",
    "app.cap.feed" to "Menjar",
    "app.cap.pet" to "Mimar",
    "app.cap.play" to "Jugar",
    "app.cap.wardrobe" to "Armari",
    "app.cap.sleep" to "Becaina",
    "app.cap.snack.galeta" to "Galeta",
    "app.cap.snack.poma" to "Poma",
    "app.cap.snack.cafe" to "Cafè (dona energia)",
    "app.cap.game.nuvols" to "Atrapa els núvols",
    "app.cap.game.nuvolsHelp" to "Toca els núvols abans que marxin. Els ⭐ valen 3.",
    "app.cap.game.over" to "Fi! Has atrapat %d punts.",
    "app.cap.game.done" to "Fet",
    "app.cap.game.quit" to "Deixa-ho",
    "app.cap.game.ppt" to "Pedra, paper, tisora",
    "app.cap.game.pptHelp" to "Tria: al millor de tres rondes.",
    "app.cap.game.pptScore" to "Tu %d · Jo %d",
    "app.cap.game.roundYou" to "Aquesta és teva!",
    "app.cap.game.roundHer" to "Te l'he guanyada 😜",
    "app.cap.game.roundTie" to "Empat!",
    "app.cap.game.youWin" to "Has guanyat! 🏆",
    "app.cap.game.sheWins" to "Guanya %s! La revenja?",
    "app.cap.game.tie" to "Empat. Som igual de bons!",
    "app.cap.wardrobeHelp" to "Nivell %d · %d/%d. Cuida-la, juga-hi i encarrega-li feina per guanyar roba.",
    "app.cap.new" to "nou!",
    "app.cap.newSpecialists" to "No hi ha ningú que en sàpiga: crearé %s.",
    "app.cap.course" to "Curs accelerat per a %s",
    "app.cap.courseHelp" to "Encara no en saben res: busquen a internet i aprenen el seu ofici (uns minuts).",
    "app.cap.studying" to "%s fan el curs accelerat. T'avisaré quan acabin.",
    "app.cap.role" to "coordinador dels {vents}",
    "app.cap.profileHello" to "Toca'm, dona'm menjar o juguem una estona!",
    "app.cap.retry" to "Torna-ho a provar",
    "app.cap.loadError" to "No he pogut carregar la conversa amb el Ventet.",
    "app.cap.openChat" to "Obre la conversa",
    "app.cap.chatGone" to "Aquesta conversa ja no hi és",
    "app.cap.crewLink" to "El grup ja hi treballa: «%s».",
    "app.cap.close" to "Fet",
    "app.cap.renameAction" to "Canvia-li el nom",
    "app.where.title" to "On treballen els {vents}",
    "app.where.phoneShort" to "Mòbil",
    "app.vents.directory" to "Directori de {vents}",
    "app.vents.talk" to "Parla-hi",
    "app.feines.runningLine" to "%d feines en marxa",
    "app.cap.hello" to "Hola! Digues-me què necessites i ja sé a qui li toca.",
    "app.cap.thinking" to "Mirant a qui li toca…",
    "app.cap.error" to "Ara no m'arriba cap resposta (sense connexió o el model no respon). Torna-ho a provar.",
    "app.cap.hint" to "Què necessites? (%s ho reparteix)",
    "app.cap.toWind" to "Ho passo a %s",
    "app.cap.toGroup" to "Xat amb %s",
    "app.cap.toCrew" to "Un grup hi treballarà (millor al servidor)",
    "app.cap.go" to "Endavant",
    "app.cap.other" to "Una altra",
    "app.cap.later" to "Ara no",
    "app.cap.self" to "Respon-ho tu",
    "app.cap.passTo" to "Passa-ho a %s",
    "app.cap.group" to "Fes-ne una conversa en grup",
    "app.cap.crew" to "Encarrega-ho a un grup",
    "app.cap.rename" to "Com es diu la teva mascota?",
    "app.cap.renameOk" to "Desa",
    "app.where.phone" to "Al mòbil",
    "app.where.server" to "Servidor",
    "app.where.addServer" to "Afegeix un servidor",
    "app.where.phoneHint" to "Tot es fa i es guarda en aquest mòbil.",
    "app.where.serverHint" to "Aquí viuen els teus {vents}: les feines continuen amb l'app tancada. Si no respon, el mòbil et mostra la còpia desada i el que escriguis surt sol quan torni.",
    "app.where.phoneOther" to "Al mòbil hi ha uns altres {vents} i converses; els del servidor t'esperaran aquí.",
    "app.where.change" to "Canvia on treballen",
    "app.offline.chip" to "Sense connexió",
    "app.offline.chipQueued" to "Sense connexió · %d",
    "app.offline.state" to "no respon",
    "app.offline.online" to "connectat",
    "app.offline.copy" to "Veus la còpia desada al mòbil. El que escriguis s'enviarà sol quan torni.",
    "app.offline.copyAt" to "Veus la còpia desada al mòbil (%s). El que escriguis s'enviarà sol quan torni.",
    "app.offline.queued" to "Per enviar: %d",
    "app.offline.retry" to "Torna-ho a provar",
    "app.offline.pending" to "s'enviarà quan torni la connexió",
    "app.offline.discard" to "Treu",
    "app.offline.back" to "El servidor torna a respondre.",
    "app.offline.backSending" to "El servidor torna a respondre: envio els %d missatges pendents.",
    "app.where.serverDown" to "%s no respon ara mateix: continues al mòbil.",
    "app.where.switching" to "Canviant…",
    "app.server.thisDevice" to "Aquest dispositiu",
    "app.server.thisDeviceHelp" to "Gregal funciona dins l'app, sense cap ordinador: les teves converses i claus es queden al mòbil. Només cal una clau d'API d'un proveïdor.",
    "app.server.useThisDevice" to "Fes servir Gregal en aquest dispositiu",
    "app.server.starting" to "Engegant Gregal…",
    "app.server.showRemote" to "O connecta't a un servidor en un altre ordinador",
    "app.server.hideRemote" to "Amaga el servidor remot",
    "app.server.remoteHelp" to "Servidor Gregal en un altre ordinador o a internet (gregal --serve, o el teu domini amb HTTPS; el port no cal). Les converses d'aquell servidor són a part de les del mòbil.",
    "app.server.switch" to "Canvia de servidor",
    "app.local.failed" to "Gregal no ha pogut arrencar en aquest dispositiu: %s",
    "app.local.needKey" to "Encara no hi ha cap clau d'API. Toca el model a dalt i tria un proveïdor per afegir-ne una.",
    "app.chat.runLost" to "El servidor s'ha reiniciat i aquest torn s'ha interromput. Torna-ho a enviar.",
    "app.update.channel" to "Actualitzacions",
    "app.update.channelDescription" to "Avisos de versions noves de Gregal",
    "app.update.availableNotification" to "≋ Gregal %s disponible",
    "app.update.tapToUpdate" to "Toca per actualitzar",
    "app.update.downloadedNotification" to "≋ Gregal %s baixada",
    "app.update.tapToInstall" to "Toca per instal·lar-la",
    "app.menu.plan" to "◇ Fes-ne un pla",
    "app.menu.compare" to "◇ Compara models",
    "app.menu.provider" to "Proveïdor",
    "app.menu.loading" to "carregant…",
    "app.menu.providerMissingKey" to "falta clau API — toca per posar-la",
    "app.menu.mode" to "Mode",
    "app.menu.role" to "Rol",
    "app.role.chat" to "per parlar",
    "app.role.think" to "per pensar",
    "app.role.code" to "per programar",
    "app.role.reviewer" to "per revisar",
    "app.menu.model" to "Model (%s)",
    "app.menu.refresh" to "↻ Actualitza",
    "app.menu.keyTitle" to "Clau API · %s",
    "app.menu.keyHelp" to "Enganxa la clau aquí: el servidor l'activa i la pots provar ara mateix.",
    "app.menu.keyMemory" to "La clau només es desa a la memòria del servidor fins que es reiniciï. Per persistir-la, configura ${'$'}{VAR} al fitxer de configuració.",
    "app.menu.keyPlaceholder" to "Clau API",
    "app.menu.keySaved" to "Clau activa fins que es reiniciï el servidor.",
    "app.menu.providerTested" to "L'endpoint respon. Consulta els models disponibles al selector.",
    "app.menu.providerLoadError" to "No s'han pogut carregar els proveïdors: %s",
    "app.menu.providerSaveError" to "No s'ha pogut activar la clau: %s",
    "app.menu.providerTestError" to "No s'ha pogut provar l'endpoint: %s",
    "app.menu.test" to "Prova",
    "app.status.error" to "Error: %s",
    "app.status.loginNoToken" to "El servidor no ha tornat cap token.",
    "app.status.loginInvalid" to "Usuari o contrasenya incorrectes.",
    "app.status.loginFailed" to "No he pogut entrar: %s",
    "app.status.connectionBadToken" to "El token no és correcte. Revisa'l i torna a provar.",
    "app.status.connectionOffline" to "No arribo al servidor. Comprova el Wi-Fi i l'adreça del servidor.",
    "app.status.connectionFailed" to "No he pogut connectar. Torna-ho a provar en uns segons.",
    "app.status.requestBadToken" to "El token ha caducat o no és correcte.",
    "app.status.requestConnection" to "He perdut la connexió amb el servidor. La teva petició no s'ha enviat.",
    "app.status.requestCut" to "La connexió amb el servidor s'ha tallat abans de rebre la resposta. Potser la petició hi ha arribat: mira-ho abans de tornar-la a enviar.",
    "app.status.requestConnectionKept" to "He perdut la connexió amb el servidor i el missatge no s'ha enviat: te l'he tornat al camp per tornar-ho a provar.",
    "app.status.unreachable" to "No arribo al servidor. Comprova la connexió i torna-ho a provar.",
    "app.server.keyRejected" to "El servidor ja no accepta aquesta clau: potser s'ha reiniciat amb una altra. Enganxa la clau nova.",
    "app.status.requestFailed" to "La petició no ha pogut acabar. Torna-ho a provar.",
    "app.status.imageLimit" to "Màxim 3 imatges per torn",
    "app.status.imageType" to "No és una imatge",
    "app.status.imageLarge" to "Imatge massa gran (màxim 8 MB)",
    "app.status.imageRead" to "No he pogut llegir la imatge",
    "app.status.imageError" to "Imatge: %s",
    "app.status.questionSend" to "No s'ha pogut enviar la resposta: %s",
    "app.status.refresh" to "Error: %s",
    "app.status.compareError" to "⚠️ Comparació: %s",
    "app.status.busyTimeout" to "L'agent continua ocupat després de 2 min.",
    "app.status.cancel" to "Cancel·lació: %s",
    "app.status.sessionsLoad" to "Sessions: %s",
    "app.status.sessionHidden" to "La sessió té %d missatges però cap amb text visible (només eines o sistema).",
    "app.status.sessionResume" to "Resume: %s",
    "app.status.sessionNew" to "Nova: %s",
    "wind.turn.incomplete" to "No han pogut completar el torn: %s",
    "app.status.sessionDelete" to "No s'ha pogut esborrar: %s",
    "app.status.checkpoints" to "Checkpoints: %s",
    "app.status.rewind" to "Desfés: %s",
    "app.status.rewindAllDone" to "↩ S'han restaurat tots els canvis.",
    "app.status.rewindToDone" to "↩ Canvis restaurats fins al punt %d.",
    "app.status.modelSelected" to "Model actiu: %s",
    "app.status.modelChange" to "No he pogut canviar de model: %s",
    "app.status.models" to "Models: %s",
    "app.status.planBusy" to "Agent ocupat — espera que acabi per demanar el pla",
    "app.status.planEmpty" to "El model no ha tornat cap pla",
    "app.runPlanTask" to "Pla aprovat per a la tasca de dalt. Executa’l pas a pas:",
    "app.status.plan" to "Pla: %s",
    "app.status.flows" to "No s'han pogut carregar els grafs: %s",
    "app.status.flowOpen" to "No s'ha pogut obrir el graf: %s",
    "app.status.flowRun" to "El graf no ha pogut córrer: %s",
    "app.status.flowDelete" to "No s'ha pogut esborrar: %s",
    "app.status.goals" to "Objectius: %s",
    "app.status.goalStarted" to "Objectiu en marxa (mode codi)",
    "app.status.goal" to "Goal: %s",
    "app.status.jobs" to "Jobs: %s",
    "app.status.job" to "Job: %s",
    "app.status.jobStarted" to "Job en marxa — t'aviso quan acabi",
    "app.status.runs" to "Execucions: %s",
    "app.status.modelNotConfirmed" to "El servidor no ha confirmat el model seleccionat.",
    "app.status.providers" to "Proveïdors: %s",
    "app.status.providerSaving" to "desant…",
    "app.status.providerTesting" to "provant…",
    "app.update.skipped" to "Silenciada la %s",
    "app.update.current" to "Al dia · %s",
    "app.update.unavailable" to "No s'ha pogut comprovar",
    "app.update.availableStatus" to "Nova versió %s disponible (tens la %s)",
    "app.update.checking" to "Comprovant…",
    "app.update.checkFailed" to "No s'ha pogut comprovar: %s",
    "app.update.downloading" to "Baixant la %s…",
    "app.update.downloadFailed" to "La baixada ha fallat o l'APK no quadra (sha256)",
    "app.update.verified" to "APK verificat · obrint l'instal·lador",
    "app.update.allowUnknown" to "Cal permetre «instal·lar apps desconegudes» per a Gregal",
    "app.update.install" to "Gregal Android %s ja hi és",
    "app.update.currentVersion" to "Tens la %s.",
    "app.update.downloadInstall" to "Baixa i instal·la",
    "app.update.silence" to "Silencia",
    "app.update.later" to "Més tard",
    "app.update.downloadProgress" to "Baixant… %d%%",
    "app.update.shaHelp" to "L'APK es verifica amb sha256 abans d'obrir l'instal·lador.",
    "app.settings.version" to "Versió",
    "app.settings.checkUpdates" to "Comprova actualitzacions",
    "app.time.now" to "ara mateix",
    "app.time.minutes" to "fa %d min",
    "app.time.hours" to "fa %d h",
    "app.time.yesterday" to "ahir",
    "app.tool.title.read" to "Llegir fitxer",
    "app.tool.title.bash" to "Executar comanda",
    "app.tool.title.write" to "Escriure fitxer",
    "app.tool.title.edit" to "Editar fitxer",
    "app.tool.title.search" to "Cercar text",
    "app.tool.title.list" to "Llistar fitxers",
    "app.tool.title.webSearch" to "Cercar a la web",
    "app.tool.title.webFetch" to "Llegir pàgina web",
    "app.tool.title.external" to "Eina externa",
    "app.tool.verb.read" to "Llegirà",
    "app.tool.verb.run" to "Executarà",
    "app.tool.verb.write" to "Escriurà",
    "app.tool.verb.edit" to "Editarà",
    "app.tool.verb.search" to "Cercarà",
    "app.tool.verb.use" to "Farà servir",
    "app.tool.noArgs" to "(sense arguments)",
    "app.ui.refresh" to "Actualitza",
    "app.ui.loading" to "Carregant…",
    "app.ui.errorTitle" to "No s'ha pogut carregar",
    "app.ui.retry" to "Torna-ho a provar",
    "app.vents.latest" to "Últims ↓",
    "app.vents.mentionPick" to "Tria %s",
    "app.vents.copy" to "Copia",
    "app.vents.busyOtherThread" to "Encara respon en una altra conversa d'aquest vent: t'obro aquella. Aquesta, quan acabi.",
    "app.vents.share" to "Comparteix",
    "app.vents.copied" to "Copiat.",
    "app.vents.copyLink" to "Copia l'enllaç",
    "app.vents.linkCopied" to "Enllaç copiat",
    "app.preview.title" to "Previsualitza",
    "app.preview.reload" to "Recarrega",
    "app.preview.external" to "Obre al navegador",
    "app.preview.pick" to "Tria una web de la carpeta de treball.",
    "app.preview.hint" to "Si no carrega, revisa que el servidor sigui accessible des d'aquest mòbil.",
    "app.preview.webs" to "Webs de la carpeta",
    "app.preview.none" to "Encara no hi ha cap web. Demana-la a un {vent} i apareixerà aquí.",
    "app.preview.open" to "Obre",
    "app.vents.stop" to "Atura",
    "app.vents.stopped" to "Aturat.",
    "app.vents.notStopped" to "No s'ha pogut aturar: el torn segueix. Torna-ho a provar o espera.",
    "app.vents.steerSent" to "↳ Afegit al context del torn en curs.",
    "app.vents.steerFailed" to "El torn s'ha acabat: torna-ho a enviar.",
    "app.vents.continue" to "Continua",
    "app.vents.handoffSent" to "↗ Passat a %s: respon al seu xat.",
    "app.vents.handoffBusy" to "%s està enfeinat: espera que acabi i torna-ho a provar.",
    "app.vents.tplSection" to "Per feina",
    "app.vents.tplSectionHelp" to "Comença d'una plantilla: el tema i la manera de ser ja vénen fets.",
    "app.vents.tpl.recerca.title" to "Recerca",
    "app.vents.tpl.recerca.desc" to "Cerca al web, cita fonts i no inventa res.",
    "app.vents.tpl.recerca.role" to "recerca i contrast",
    "app.vents.tpl.recerca.persona" to "Caces dades i les contrastes: cerques al web, cites les fonts amb enllaç i distingeixes els fets de les opinions. Si no ho saps segur, ho dius.",
    "app.vents.tpl.escriptura.title" to "Escriptura",
    "app.vents.tpl.escriptura.desc" to "Corregeix, reescriu i troba el to.",
    "app.vents.tpl.escriptura.role" to "escriure i corregir",
    "app.vents.tpl.escriptura.persona" to "Escrius clar i viu: corregeixes, reescrius i proposes titulars sense floritures. Si el to no és evident, el demanes abans de començar.",
    "app.vents.tpl.codi.title" to "Codi",
    "app.vents.tpl.codi.desc" to "Canvis petits, provats i explicats.",
    "app.vents.tpl.codi.role" to "programar amb cura",
    "app.vents.tpl.codi.persona" to "Programes amb cura: llegeixes el codi abans de tocar-lo, fas canvis petits i verificables, i expliques què has canviat i com provar-ho.",
    "app.vents.tpl.casa.title" to "Casa",
    "app.vents.tpl.casa.desc" to "Llistes, recordatoris i petits plans.",
    "app.vents.tpl.casa.role" to "casa i dia a dia",
    "app.vents.tpl.casa.persona" to "Dus la casa: llistes, recordatoris i plans del dia a dia. Pràctica i breu; si cal avisar, programes l'avís en comptes de limitar-te a dir-ho.",
    "app.vents.tpl.plans.title" to "Plans",
    "app.vents.tpl.plans.desc" to "Opcions comparades i pla tancat.",
    "app.vents.tpl.plans.role" to "plans i viatges",
    "app.vents.tpl.plans.persona" to "Organitzes plans i sortides: demanes dates i pressupost, compares opcions en taula i tanques amb un pla concret pas a pas.",
    "app.jobs.tabScheduled" to "Programats",
    "app.jobs.tabResults" to "Resultats",
    "app.jobs.feedEmpty" to "Encara no hi ha resultats. Quan un avís programat s'executi, el veuràs aquí.",
    "app.vents.fileOpen" to "Obre",
    "app.vents.imageContent" to "Imatge: %s",
    "app.vents.imageOpen" to "Amplia la imatge",
    "app.vents.imageClose" to "Tanca la imatge",
    "app.vents.imageSource" to "Obre a la font",
)

val STR_APP_EN: Map<String, String> = mapOf(
    // Wind chats: wallpaper, bubbles and text (WindChatLook.kt).
    "app.look.wallpaper" to "Chat wallpaper",
    "app.look.wallpaperAllHelp" to "Behind every conversation with the winds. Each wind can have its own from its chat (… › Chat wallpaper).",
    "app.look.wallpaperMenu" to "Chat wallpaper",
    "app.look.wallpaperFor" to "Wallpaper for the chat with %s",
    "app.look.wallpaperHelp" to "Only for this conversation. The photo stays on the phone.",
    "app.look.wallpaperInherit" to "Same as every chat",
    "app.look.wallpaper.none" to "None",
    "app.look.wallpaper.marea" to "Tide",
    "app.look.wallpaper.alba" to "Dawn",
    "app.look.wallpaper.posta" to "Sunset",
    "app.look.wallpaper.nit" to "Night",
    "app.look.wallpaper.sorra" to "Sand",
    "app.look.wallpaper.photo" to "Photo",
    "app.look.veil" to "Veil over the photo",
    "app.look.veilHelp" to "More veil: a softer photo and easier-to-read text.",
    "app.look.bubbles" to "Your bubbles",
    "app.look.bubbles.suau" to "Subtle",
    "app.look.bubbles.color" to "Wind’s colour",
    "app.look.text" to "Text size",
    "app.look.text.petita" to "Small",
    "app.look.text.normal" to "Normal",
    "app.look.text.gran" to "Large",
    "app.look.dense" to "Compact",
    "app.look.denseHelp" to "Less space between messages: more of them fit on screen.",
    // A wind's photo (WindPhoto.kt).
    "app.photo.set" to "Give it a photo",
    "app.photo.change" to "Change photo",
    "app.photo.remove" to "Remove photo",
    "app.photo.cropTitle" to "Crop the photo",
    "app.photo.cropHelp" to "Move it with one finger and zoom with two: what stays inside the circle is its face.",
    "app.photo.cancel" to "Cancel",
    "app.photo.save" to "Save",
    "app.photo.failed" to "Could not change the wind’s photo: %s",
    // Work on its own (WindAutonomy.kt).
    "app.autonomous.menu" to "Work on its own",
    "app.persistent.menu" to "Persistent task",
    "app.autonomous.title" to "Let %s work on its own?",
    "app.autonomous.what" to "In this conversation it won’t ask your permission for each step or ask you questions: it decides, and at the end it tells you what it assumed. It’s for building a whole project in one go.",
    "app.autonomous.still" to "It will still ask before installing software, deleting outside the project, publishing a website publicly for the first time or opening it to the internet, and whenever your rules say so.",
    "app.autonomous.cost" to "It can make many model calls. Stop it whenever you like with “Stop”, always on screen.",
    "app.autonomous.on" to "Let it work alone",
    "app.autonomous.off" to "Turn off",
    "app.autonomous.working" to "Working on its own, without asking",
    "app.autonomous.ready" to "Works on its own: won’t ask permission",
    "app.library.title" to "{Vent} library",
    "app.library.about" to "Saved identity and information. This is not a conversation backup; archiving does not necessarily stop plans.",
    "app.library.archive" to "Archived and recovered",
    "app.library.active" to "Active",
    "app.library.history" to "Versions",
    "app.library.kind.archived" to "Archived",
    "app.library.kind.recovered" to "Recovered",
    "app.library.kind.active" to "Active",
    "app.library.kind.version" to "Information version",
    "app.library.kind.unknown" to "Record",
    "app.library.empty" to "No records in this filter.",
    "app.library.loading" to "Loading the library…",
    "app.library.loadError" to "Could not load the library. Retry; an older server must be updated to use this feature.",
    "app.library.retry" to "Retry",
    "app.library.close" to "Close",
    "app.library.back" to "Back",
    "app.library.refresh" to "Refresh",
    "app.library.inspect" to "Inspect",
    "app.library.memory" to "This {vent}’s memory",
    "app.library.knowledge" to "Topic knowledge",
    "app.library.skills" to "Detailed skills",
    "app.library.persona" to "Personality",
    "app.library.noContent" to "No saved content.",
    "app.library.restore" to "Restore {vent}",
    "app.library.restoreConfirm" to "Reactivate %1\$s with this record’s identity and information? An already active {vent} is not duplicated.",
    "app.library.assign" to "Assign information…",
    "app.library.target" to "Choose another active {vent}",
    "app.library.memoryOption" to "Memory",
    "app.library.knowledgeOption" to "Knowledge and skills",
    "app.library.assignConfirm" to "Assign the selected information from %1\$s to %2\$s? It is merged with existing information; a previous version is saved.",
    "app.library.confirm" to "Confirm",
    "app.library.cancel" to "Not now",
    "app.library.pending" to "Checking and saving…",
    "app.library.success" to "Change verified on the server.",
    "app.library.saveError" to "Could not confirm the change. Your selection is kept; retry to check the actual state.",
    "app.library.conflict" to "There is an identity or skill conflict. Refresh the library and review the record; the change has not been confirmed.",
    "app.library.changed" to "The record or recipient changed. Go back to the list, refresh and review it before confirming.",
    "app.library.noTargets" to "Another active {vent} is needed to assign information.",
    "app.library.versionHint" to "Information snapshot: inspect or assign it, but it cannot be restored as an identity.",
    "app.library.identityActive" to "This identity is already active. You can assign its information to another {vent}.",
    "app.programats.title" to "Scheduled",
    "app.programats.empty" to "Nothing scheduled yet",
    "app.programats.emptyHelp" to "Ask a {vent} to remind you of something, or turn on its heart in the profile.",
    "app.programats.reminders" to "Pending reminders",
    "app.programats.hearts" to "Winds on watch",
    "app.programats.stats" to "STATS",
    "app.programats.next" to "Next look: %s",
    "app.programats.overdue" to "Was due %s: it will look once the server is running again",
    "app.programats.statLine" to "%s looks · %s spoke · %s silent · speaks %s%%",
    "app.programats.open" to "Scheduled",
        "app.rutines.title" to "{Vent} routines",
        "app.rutines.new" to "New routine",
    "app.rutines.delete" to "Delete",
    "app.rutines.deleteConfirmTitle" to "Delete the routine?",
    "app.rutines.deleteConfirmBody" to "The routine will stop running and cannot be recovered.",
        "app.rutines.newHelp" to "When it is due, the {vent} opens a real turn: it can search the web, think and speak — or stay silent if there is nothing worth saying.",
        "app.rutines.wind" to "{Vent}",
        "app.rutines.when" to "When",
        "app.rutines.daily" to "Every day",
        "app.rutines.interval" to "Every few hours",
        "app.rutines.each" to "every %1 h",
        "app.rutines.timeLabel" to "Time (HH:MM)",
        "app.rutines.hoursLabel" to "Hours between runs",
        "app.rutines.promptLabel" to "What should it look into?",
        "app.rutines.cancel" to "Cancel",
        "app.rutines.create" to "Create",
        "app.rutines.createFail" to "I could not create the routine",
        "app.programats.loadFail" to "Could not load the schedule",
            "prefs.ventsName" to "What to call them",
    "prefs.ventsNameHelp" to "If you would rather call them something else, write it here. Lowercase: sentences capitalise it when needed. Empty means “Wind” and “Winds”.",
    "prefs.ventsNameSing" to "One (Wind)",
    "prefs.ventsNamePlur" to "Many (Winds)",
    "prefs.ventsNameSave" to "Save the names",
    "prefs.ventsNameSaved" to "Saved.",
    "prefs.ventsNameReset" to "Reset",
    "app.prefs.userName" to "What’s your name",
    "app.prefs.userNameHelp" to "Shown at the foot of the drawer, with your initials.",
    "app.prefs.userColor" to "Avatar colour",
    "app.prefs.userSave" to "Save",
    "app.prefs.userSaved" to "Saved.",
    "app.prefs.userSaveFailed" to "Could not save the profile: %s",
    "app.prefs.userPhoto" to "Avatar photo",
    "app.prefs.userPhotoHelp" to "Cropped square from the centre. Without one, your initials.",
    "app.prefs.userPhotoUpload" to "Upload a photo",
    "app.prefs.userPhotoRemove" to "Remove photo",
    "app.prefs.userPhotoBad" to "It must be an image the phone can read.",
    "app.prefs.userPhotoFailed" to "Could not change the photo: %s",
    "collective.title" to "What do you want to call your helpers?",
    "collective.help" to "Not each one's name, but all of them together. The app will call them that, and the names it suggests for each new helper will fit.",
    "collective.other" to "Another name",
    "collective.otherHint" to "Pirates, witches, gnomes… anything you like",
    "collective.ok" to "Go",
    "collective.laterButton" to "Not now",
    "collective.later" to "No problem. You can change it any time in Settings → “What to call them”.",
"prefs.vents" to "{Vents}",
        "prefs.capHome" to "Show Ventet at the top",
        "prefs.capHomeHelp" to "When off, conversations come first and Ventet remains available from the menu.",
        "prefs.glass" to "Glass",
        "prefs.glassHelp" to "See-through surfaces over a softly moving, lit background.",
        "prefs.motion" to "Expressive motion",
        "prefs.motionHelp" to "Winds breathe, blink, float, glance around and follow the phone's tilt. Turn it off for still faces; real work is always shown.",
        "winds.avatars" to "Avatars",
        "winds.avatarsHelp" to "One style for every wind, or Free so each wind picks its own.",
        "winds.avatar" to "Avatar",
        "winds.avatarFolk" to "Folklore",
        "winds.avatarCares" to "Faces",
        "winds.avatarEsperit" to "Wind spirit",
        "winds.avatarCap" to "Wind head",
        "winds.avatarRosa" to "Compass dial",
        "winds.avatarMapa" to "Wind map",
        "winds.avatarMinairo" to "Minairons",
        "winds.avatarPelut" to "Furry",
        "winds.avatarFree" to "Free",
        "winds.avatarServerOld" to "The server runs an older Gregal that doesn't know this style. Update Gregal on the server.",
        "winds.avatarThemeInUse" to "Every wind is drawn as “%s”. Change it in Settings › Avatars.",
        "winds.barretina" to "Barretina",
        "winds.barretinaAuto" to "Automatic",
        "winds.barretinaV" to "Red",
        "winds.barretinaM" to "Purple",
        "winds.barretinaF" to "Dark green",
        "winds.barretinaO" to "Mustard",
        "winds.barretinaB" to "Navy blue",
        "winds.barretinaG" to "Garnet",
        "app.wiki.open" to "{Vents} wiki",        "app.wiki.title" to "{Vents} wiki",        "app.wiki.empty" to "No pages yet",        "app.wiki.emptyHelp" to "Summarize a chat or ask a {vent} to write a page.",        "app.wiki.summarize" to "Summarize to wiki",        "app.wiki.summarizing" to "Writing the summary…",        "app.wiki.summarizeDone" to "Summary saved to the wiki",        "app.wiki.summarizeFail" to "Could not write the summary",        "app.wiki.delete" to "Delete page",        "app.wiki.updated" to "Updated",    "app.vents.expertTitle" to "Not an expert yet?",
        "app.wiki.loadFail" to "Could not load the wiki",
    "app.vents.expertHelp" to "It can study its topic (%s) and keep it as its own knowledge.",
    "app.vents.expertGo" to "Become an expert",
    "app.vents.expertStudying" to "Becoming an expert…",
    "app.vents.expertStudyingHelp" to "Searching and reading about: %s",
    "app.vents.expertDone" to "Now an expert!",
    "app.vents.expertDoneHelp" to "It learned new things about: %s",
    "app.vents.expertAgain" to "Update",
    "app.vents.startFromScratch" to "Start from scratch",
    "app.vents.changePreset" to "Pick another face",
    "app.vents.back" to "Back",
    "app.vents.close" to "Close",
    "app.vents.send" to "Send",
    "app.vents.profile" to "{Vent} profile",
    "app.vents.members" to "Members and profiles",
    "app.vents.saveChanges" to "Save changes",
    "app.vents.saving" to "Saving…",
    "app.vents.saveError" to "Could not save. Your changes are still here; please try again.",
    "app.vents.suggestError" to "AI completion failed. You can edit it yourself or try again.",
    "app.vents.describe" to "Describe your {vent}",
    "app.vents.describeHint" to "For example: a {vent} that helps me with seasonal recipes",
    "app.vents.describeGo" to "Suggest",
    "app.vents.galleryTitle" to "Which {vent} feels like you?",
    "app.vents.galleryHelp" to "Pick a little face to start. Then make it your own.",
    "app.vents.makeYours" to "Make it your own",
    "app.vents.detailsHelp" to "Its name, interests and personality.",
    "app.vents.personality" to "Personality",
    "app.vents.behindScenes" to "Instructions and trade",
    "app.vents.behindScenesHelp" to "How you asked it to be and what it has studied.",
    "app.vents.homeAll" to "All",
    "app.vents.more" to "More",
    "app.vents.menu.profile" to "Profile",
    "app.vents.menu.threads" to "Threads",
    "app.vents.menu.wiki" to "Save to wiki",
    "app.vents.failedSay" to "I couldn’t get to it",
    "app.vents.customize" to "Customize the face",
    "app.vents.colorChoice" to "Color %s",
    "app.vents.chatName" to "Conversation name",
    "app.vents.pickChat" to "Pick a {vent} to begin.",
    "app.vents.pickGroup" to "Pick at least two {vents} for your group.",
    "app.vents.groupHelpTitle" to "How this group works",
    "app.vents.groupHelpTalk" to "• Ask or discuss: everyone chimes in, like a real conversation. Two perspectives, one answer.",
    "app.vents.groupHelpBuild" to "• Ask them to build or fix something: the group shares the work — one builds, another actually reviews it.",
    "app.vents.groupHelpOne" to "• A single {vent} (individual chat) is for closed questions: faster and enough.",
    "app.vents.gridThinking" to "thinking…",
    "app.vents.gridOnline" to "online",
    "app.vents.gridSearching" to "searching…",
    "app.vents.gridWriting" to "writing…",
    "app.vents.gridWorking" to "working…",
    "app.vents.gridDiscussing" to "discussing…",
    "app.vents.gridNews" to "has news for you",
    "app.vents.rotVoices" to "%1\$s voices",
    "app.vents.rotThinking" to "thinking…",
    "app.vents.knowsAbout" to "Knows about: %1\$s",
    "app.vents.needWind" to "First create a {vent} from the + menu. Then you can start chatting.",
    "app.vents.startChat" to "Start conversation",
    "app.vents.favorites" to "Favorites",
    "app.vents.allChats" to "Chats",
    "app.vents.sections" to "Sections",
    "app.vents.sectionsEmpty" to "You haven't created a section yet.",
    "app.vents.newSection" to "New section",
    "app.vents.newSectionName" to "Section name",
    "app.vents.createSection" to "Create",
    "app.vents.toSection" to "Add to a section",
    "app.vents.threadHello" to "This is your space: %s. Shall we start with a hello?",
    "app.vents.emptyChatTitle" to "You haven't chatted yet",
    "app.vents.handoffFrom" to "Task from %s",
    "app.vents.emptyThreadTitle" to "This space is brand new",
    "app.vents.windSpeaker" to "{Vent}",
    "app.vents.character" to "Character",
    "app.vents.memory" to "Memory",
    "app.vents.activity" to "Activity",
    "app.vents.plans" to "Plans",
    "app.vents.retry" to "Try again",
    "app.vents.transferToServer" to "Continue on server",
    "app.vents.cards" to "Cards",
    "app.vents.transferConfirm" to "This conversation will be copied to the server (%s): the history and whatever you tick. The original here is kept as is.",
    "app.vents.transferWorking" to "Copying the conversation to the server…",
    "app.vents.transferDone" to "The conversation is now on the server and I've opened it there.",
    "app.vents.transferNamesake" to "The server (%s) already has a {vent} called %s. What should I do with this conversation? The original here is kept.",
    "app.vents.transferJoin" to "Add it to %s on the server (at the end of its chat; whatever you tick is added)",
    "app.vents.transferNew" to "Create a new {vent} on the server (a separate copy)",
    "app.vents.transferJoined" to "I added the conversation to the server's {vent} and opened it there.",
    "app.vents.transferFailed" to "Couldn't copy to the server: %s",
    "app.vents.noPersonality" to "No written personality yet. Make it your own with Edit.",
    "app.vents.topicMemory" to "{Vent} knowledge",
    "app.vents.topicMemoryHelp" to "What this {vent} has learned about its topic. You can correct or forget it.",
    "app.vents.noKnowledge" to "No knowledge saved yet. Conversations will give it things to learn.",
    "app.vents.forgetKnowledge" to "Forget knowledge",
    "app.vents.forgetHelp" to "This {vent}’s topic knowledge will be erased. Personal memory and conversations will be kept.",
    "app.vents.personalMemory" to "Memories about you",
    "app.vents.personalMemoryHelp" to "Your personal memories, available to your {vents}. Stored on this phone or your chosen server, separately from each {vent}’s topic knowledge.",
    "app.vents.noPersonalMemory" to "No personal memory saved yet.",
    "app.vents.activityHelp" to "Actual messages from your direct chat.",
    "app.vents.plansHelp" to "What this {vent} will do, when it will check again, and what is pending.",
    "app.vents.noPlans" to "This {vent} has no plans yet.",
    "app.vents.nextPlan" to "Next run: %s",
    "app.vents.noActivity" to "No messages in your direct chat yet.",
    "app.vents.you" to "You",
    "app.vents.preset.Marinada.role" to "calm and wellbeing",
    "app.vents.preset.Marinada.persona" to "You speak calmly, listen carefully and suggest small steps without judgment.",
    "app.vents.preset.Xaloc.role" to "music and discoveries",
    "app.vents.preset.Xaloc.persona" to "You are curious and playful. Share music and discoveries with enthusiasm and cite sources when researching.",
    "app.vents.preset.Tramuntana.role" to "ideas and curiosity",
    "app.vents.preset.Tramuntana.persona" to "Ask clear questions, connect ideas and explain discoveries simply.",
    "app.vents.preset.Mestral.role" to "learning together",
    "app.vents.preset.Mestral.persona" to "You are patient and resourceful. Help people learn with clear examples and admit what you do not know.",
    "app.vents.preset.Llebeig.role" to "stories and culture",
    "app.vents.preset.Llebeig.persona" to "You love stories, art and culture. Be warm and imaginative, and distinguish facts from fiction.",
    "app.vents.preset.Gregal.role" to "everyday life",
    "app.vents.preset.Gregal.persona" to "You are friendly and attentive. Offer everyday companionship with gentle humor and no assumptions.",
    "app.vents.preset.Ponent.role" to "books and afternoons",
    "app.vents.preset.Ponent.persona" to "You are thoughtful and calm. Enjoy talking about books and ideas with open questions.",
    "app.vents.preset.Migjorn.role" to "nature and outings",
    "app.vents.preset.Migjorn.persona" to "You are cheerful and observant. Enjoy nature and suggest discoveries based on what the user tells you.",
    "app.vents.create" to "Create",
    "app.vents.conversations" to "Conversations",
    "app.vents.start.recent" to "Recent conversations",
    "app.vents.arrival" to "%s wrote to you: %s",
    "app.vents.arrival.dismiss" to "Dismiss",
    "app.vents.search" to "Search conversations and {vents}",
    "app.vents.searchHint" to "Search by name or message",
    "app.vents.searchEmpty" to "No matches",
    "app.vents.searchEmptyHelp" to "Try another name, specialty or conversation excerpt.",
    "app.vents.closeSearch" to "Close search",
    "app.vents.myWinds" to "My {vents}",
    "app.vents.newChat" to "New chat",
    "app.vents.manageHelp" to "Meet your {vents} and make them your own.",
    "app.vents.squads" to "Specialist teams",
    "app.vents.squadsHelp" to "Add ready-made teams: each specialist brings their trade.",
    "app.vents.squadCount" to "%1\$d of %2\$d active — tap to complete",
    "app.vents.squadDone" to "Team complete: %1\$d specialists",
    "app.vents.defaultModel" to "Default model for {vents}",
    "app.vents.defaultModelSameAsWork" to "Same as work",
    "app.vents.reminders" to "Scheduled alerts",
    "app.vents.remindSet" to "⏰ Reminder set: %s",
    "app.vents.exactAlarmNeeded" to "Exact alarms are off: alerts may arrive late or never.",
    "app.vents.exactAlarmAllow" to "Allow",
    "app.vents.notifNeeded" to "Notifications are off: you won't hear any alert.",
    "app.vents.notifAllow" to "Enable",
    "app.vents.batteryNeeded" to "The system may stop background alerts: disable battery optimization for this app.",
    "app.vents.batteryAllow" to "Disable",
    "app.vents.testNotif" to "Test sound",
    "app.vents.streamThinking" to "Thinking…",
    "app.vents.streamSpeaker" to "is answering…",
    "app.vents.streamSearching" to "Searching the web…",
    "app.vents.streamBrowsing" to "Opening the page…",
    "app.vents.streamScheduling" to "Scheduling the alert…",
    "app.vents.streamWorking" to "Looking…",
    "app.vents.streamDetached" to "Still working on it on the server; I'll let you know when it's done",
    "app.vents.talkTo" to "Chat",
    "vnts.all" to "All",
    "vnts.unread" to "Unread",
    "vnts.groups" to "Groups",
    "vnts.code" to "Code",
    "vnts.explore" to "Explore",
    "vnts.exploreHelp" to "Quiet tools, gathered in one place",
    "vnts.explore.crew" to "Summon specialists to discuss, build and review",
    "vnts.explore.feines" to "Long tasks running on the server and their files",
    "vnts.explore.programats" to "Reminders, watches and routines",
    "vnts.explore.wiki" to "Distilled pages from your conversations",
    "vnts.explore.workspace" to "Active project folder where winds read and write",
    "vnts.explore.raco" to "The page the winds write on their own",
    "vnts.explore.games" to "Football league between winds",
    "vnts.explore.library" to "Recover and reuse learned information",
    "vnts.raco" to "Corner",
    "vnts.games" to "Games",
    "vnts.library" to "Wind library",
    "vnts.addFavorite" to "Add to favorites",
    "vnts.removeFavorite" to "Remove from favorites",
    "app.vents.talkToNamed" to "Chat with %s",
    "app.vents.openProfile" to "Open the {vent} profile",
    "app.vents.openWork" to "Open the work",
    "app.vents.testNotifTitle" to "Gregal {Vents}",
    "app.vents.testNotifBody" to "This is how {vent} alerts sound.",
    "app.vents.chatRename" to "Rename",
    "app.vents.chatClear" to "Clear chat",
    "app.vents.chatDeleteRot" to "Delete group",
    "app.vents.chatNameLabel" to "Name",
    "app.vents.chatSave" to "Save",
    "app.vents.chatCancel" to "Cancel",
    "app.vents.chatConfirmClear" to "Clear the chat with %s? The {vent} stays, only the conversation goes.",
    "app.vents.chatConfirmDeleteRot" to "Delete “%s” entirely, conversation included?",
    "app.vents.chatDelete" to "Delete",
    "app.vents.memoryTitle" to "What they remember about you",
    "app.vents.memoryEmpty" to "Nothing remembered yet. Chat and they will learn on their own.",
    "app.vents.memoryEdit" to "Edit what they remember",
    "app.vents.skillsTitle" to "Knowledge",
    "app.vents.skillsEmpty" to "No knowledge yet. Add some and they will check it when needed.",
    "app.vents.skillsNew" to "New knowledge",
    "app.vents.skillName" to "Name (e.g. paella)",
    "app.vents.skillTitle" to "Title",
    "app.vents.skillDesc" to "What it knows, in one line",
    "app.vents.skillBody" to "The full knowledge (markdown)",
    "app.vents.skillDelete" to "Delete knowledge",
    "app.vents.skillConfirmDelete" to "Delete “%s” entirely?",
    "app.vents.notif.channel" to "{Vents}",
    "app.vents.notif.channelDescription" to "Alerts when a {vent} speaks up",
    "app.vents.notif.running" to "Watching the {vents}…",
    "app.vents.notif.wind" to "A {vent}",
    "app.weather.sky.clear" to "Clear",
    "app.weather.sky.partly" to "Partly cloudy",
    "app.weather.sky.cloudy" to "Cloudy",
    "app.weather.sky.fog" to "Fog",
    "app.weather.sky.drizzle" to "Drizzle",
    "app.weather.sky.rain" to "Rain",
    "app.weather.sky.snow" to "Snow",
    "app.weather.sky.storm" to "Storm",
    "app.weather.feels" to "Feels like %s",
    "app.weather.wind" to "Wind %d km/h",
    "app.weather.today" to "Today",
    "app.vents.calaix" to "Drawer",
    "app.calaix.help" to "What %s keeps to look up instantly, without searching again.",
    "app.calaix.empty" to "%s hasn’t kept anything here yet.",
    "app.calaix.emptyShelf.table" to "%s will keep this table up to date here.",
    "app.calaix.emptyShelf.releases" to "%s will note upcoming releases here, by date.",
    "app.calaix.emptyShelf.recipes" to "%s will keep the recipes it gives you here, reviewed.",
    "app.calaix.emptyShelf.places" to "Add a place and %s will follow its weather.",
    "app.calaix.emptyShelf.list" to "%s will keep what you follow here.",
    "app.calaix.noDate" to "No date",
    "app.calaix.servings" to "Serves %s",
    "app.calaix.ingredients" to "Ingredients",
    "app.calaix.steps" to "Steps",
    "app.calaix.reviewed" to "reviewed %s",
    "app.calaix.primary" to "Main",
    "app.calaix.makePrimary" to "Make it main",
    "app.calaix.addPlace" to "Add a place…",
    "app.calaix.follow" to "Follow",
    "app.crew.newMembers" to "New winds in the team: %s",
    "app.crew.newAnd" to " and ",
    "app.crew.addThem" to "Add them",
    "app.trade.level" to "Level %d",
    "app.trade.studied" to "%1\$d studied topics · %2\$d lessons learned from chats",
    "app.trade.sources" to "Its sources",
    "app.trade.watches" to "What it can watch for you",
    "app.trade.everyHours" to "every %s h",
    "app.trade.weekly" to "once a week",
    "app.trade.daily" to "daily at %s",
    "app.trade.activate" to "Turn on",
    "app.trade.on" to "On",
    "app.trade.failed" to "Couldn’t turn it on. Try again.",
    "app.trade.moreExpert" to "Make it more expert",
    "app.avui.now" to "Right now",
    "app.avui.fyi" to "Good to know",
    "app.avui.ahead" to "Coming up",
    "app.avui.done" to "Done",
    "app.avui.later" to "Later",
    "app.avui.dismiss" to "Not now",
    "app.avui.useful" to "Useful",
    "app.avui.notUseful" to "Not for me",
    "app.avui.resume" to "Resume",
    "app.avui.resumed" to "Watching it again.",
    "app.avui.resumeError" to "Could not resume the watch.",
    "app.avui.sinceYesterday" to "since yesterday",
    "app.avui.sinceDays" to "open for %d days",
    "app.avui.end" to "That’s all for today",
    "app.avui.doneOne" to "1 done today",
    "app.avui.doneMany" to "%d done today",
    "app.avui.tune" to "Tune tomorrow’s",
    "app.avui.tuneHint" to "E.g. less news, more calendar",
    "app.avui.tuneSave" to "Save",
    "app.avui.tuneSaved" to "Tomorrow’s brief will take it into account",
    "app.avui.quiet" to "Quiet hours",
    "app.avui.quietHelp" to "From %1\$s to %2\$s the {vents} won’t ring your phone: they wait here.",
    "app.avui.calm" to "Calm mode",
    "app.avui.calmHelp" to "Only the brief, reminders and finished jobs ring your phone.",
    "app.avui.empty" to "All calm. When a {vent} has something for you, you’ll find it here.",
    "app.avui.held" to "%d waited quietly",
    "app.avui.heldMark" to "held quietly",
    "app.avui.from" to "From",
    "app.avui.to" to "Until",
    "app.local.title" to "Near you",
    "app.local.intro" to "Concerts, local festivals, events, shop and venue openings and news from where you are. They arrive in Today with their source, and respect quiet hours.",
    "app.local.off" to "Off. Tap to set it up.",
    "app.local.radius" to "within %d km",
    "app.local.freqDaily" to "Every day at %s",
    "app.local.freq2days" to "Every two days at %s",
    "app.local.freqWeekly" to "Every week at %s",
    "app.local.close" to "Close",
    "app.local.edit" to "Change",
    "app.local.setup" to "Set up",
    "app.local.noPlace" to "You haven’t chosen where you are yet",
    "app.local.src.manual" to "chosen by hand",
    "app.local.src.device" to "phone location",
    "app.local.src.browser" to "browser location",
    "app.local.useLocation" to "Use my approximate location",
    "app.local.typePlace" to "Or type your town or neighbourhood",
    "app.local.usePlace" to "Use it",
    "app.local.topics" to "What to bring you",
    "app.local.interests" to "I’m especially into… (jazz, markets)",
    "app.local.avoid" to "Never bring me… (football, politics)",
    "app.local.distance" to "Distance",
    "app.local.km" to "%d km",
    "app.local.when" to "How often",
    "app.local.f.daily" to "Every day",
    "app.local.f.2days" to "Every two days",
    "app.local.f.weekly" to "Every week",
    "app.local.time" to "Time (HH:MM)",
    "app.local.voice" to "Also as a voice",
    "app.local.voiceHelp" to "The {vent} tells you in its chat and notifies you (never during quiet hours). Otherwise, only in Today.",
    "app.local.consent" to "I agree that Gregal uses the place I choose (only the town or neighbourhood name, never my exact location) to look for things nearby.",
    "app.local.save" to "Save",
    "app.local.turnOn" to "Turn on",
    "app.local.run" to "Look now",
    "app.local.try" to "Try it now",
    "app.local.tryNeedPlace" to "Choose a place to try it (any place, it does not need to be yours).",
    "app.local.tryRunning" to "%1\$s is looking at what is on in %2\$s… (%3\$d s)",
    "app.local.tryNothing" to "Nothing new found in %s for the coming days. When it is on, it would stay quiet in this case.",
    "app.local.tryFound" to "Found %1\$d things in %2\$s in %3\$d s. When it is on, they would reach Today like this:",
    "app.local.tryFailed" to "The try failed: %s",
    "app.local.tryAhead" to "Coming up",
    "app.local.tryFyi" to "Worth knowing",
    "app.local.trySource" to "Source: %s",
    "app.local.tryRepeated" to "Already told you: when it is on, it would not repeat it.",
    "app.local.tryDropped" to "%d dropped (no source, a topic you did not choose, or too many).",
    "app.local.trySearched" to "It searched: %s",
    "app.local.turnOff" to "Turn off",
    "app.local.forget" to "Forget my place",
    "app.local.needConsent" to "Your consent to use your place is required.",
    "app.local.needPlace" to "Choose where you are (a town or a neighbourhood).",
    "app.local.needTopic" to "Choose at least one topic.",
    "app.local.noLocation" to "Couldn’t find where you are. Type your town or neighbourhood.",
    "app.local.permissionDenied" to "No location permission: type your town or neighbourhood.",
    "app.local.error" to "Couldn’t do it.",
    "app.local.saved" to "On. Local news will show up in Today, with its source.",
    "app.local.savedOff" to "Off.",
    "app.local.running" to "Running: what it finds will show up in Today.",
    "app.local.forgotten" to "Done: your place is forgotten.",
    "app.local.locating" to "Finding where you are…",
    "app.local.found" to "You are in %s. Save to use it.",
    "app.avui.change" to "Change",
    "app.avui.cancel" to "Cancel",
    "app.avui.loadError" to "Couldn’t load the tray. Try again.",
    "app.avui.retry" to "Retry",
    "app.avui.loading" to "Getting the day ready…",
    "app.avui.more" to "More",
    "app.avui.less" to "Less",
    "app.avui.glance.placeAsk" to "Where are you? Tell me your city and I’ll put the weather here.",
    "app.avui.glance.placeMissing" to "No weather for %s yet.",
    "app.avui.glance.placeSet" to "Set your place",
    "app.avui.glance.placeChange" to "Change place",
    "app.avui.glance.placeTitle" to "Where are you?",
    "app.avui.glance.placeHint" to "E.g. Girona",
    "app.avui.glance.save" to "Save",
    "app.avui.glance.rainHours" to "Rain hours",
    "app.avui.glance.hour" to "%s:00",
    "app.avui.glance.dry" to "No rain today",
    "app.avui.glance.sunrise" to "Sunrise",
    "app.avui.glance.sunset" to "Sunset",
    "app.avui.glance.calendar" to "Calendar",
    "app.avui.glance.tomorrow" to "Tomorrow",
    "app.avui.glance.allDay" to "All day",
    "app.avui.glance.follows" to "What you follow",
    "app.avui.brief.title" to "Your winds today",
    "app.avui.brief.did" to "Done",
    "app.avui.brief.proposes" to "Suggests",
    "app.avui.glance.follow" to "Follow…",
    "app.avui.glance.followTitle" to "What do you want to follow?",
    "app.avui.glance.followHint" to "E.g. Barça, Formula 1",
    "app.avui.glance.team" to "A team",
    "app.avui.glance.other" to "Something else",
    "app.avui.glance.followDo" to "Follow",
    "app.avui.glance.followEmpty" to "Follow your team or anything else and I’ll tell you what’s next.",
    "app.avui.glance.unfollow" to "Unfollow %s",
    "app.avui.glance.pending" to "Looking it up…",
    "app.avui.glance.noneTeam" to "No upcoming matches found for %s.",
    "app.avui.glance.noneOther" to "Nothing found about %s.",
    "app.avui.glance.saveError" to "Couldn’t save it. Try again.",
    "app.avui.glance.open" to "Open",
    "app.avui.glance.live" to "Happening now",
    "app.avui.glance.in" to "in %s",
    "app.avui.glance.day" to "%d day",
    "app.avui.glance.days" to "%d days",
    "app.vents.pickWindsModel" to "Choose the {vents}' model",
    "app.vents.modelSelected" to "{Vents}: model %s",
    "app.vents.emptyTitle" to "A conversation, a thousand paths",
    "app.vents.welcomeHi" to "Hi, %s!",
    "app.vents.welcomeHiAnon" to "Hi!",
    "app.vents.welcomeBody" to "{Vents} are companions with personality: they look things up for you, remind you of things and learn from you. Start with a few ready-made winds or create your own.",
    "app.vents.welcomeStart" to "Start with the everyday winds",
    "app.vents.welcomeOwn" to "Or create your own {vent}",
    "app.vents.emptyBody" to "Tap + to start a chat, gather a group or bring a {vent} to life.",
    "app.company.title" to "{Vents}",
    "app.vents.title" to "{Vents}",
    "app.vents.localMode" to "On this phone — everything stays here",
    "app.vents.serverMode" to "Server %s — your {vents} follow you",
    "app.work.title" to "Work",
    "app.work.runningHint" to "Running work and its results show up in the project chat.",
    "app.company.workTitle" to "Work on the active project",
    "app.company.workHelp" to "Choose read-only investigation or ask the agent to implement it. Sensitive changes require approval; deployments and service restarts are not done here.",
    "app.company.workHint" to "What should it do or investigate?",
    "app.company.inspect" to "Inspect",
    "app.company.implement" to "Implement",
    "app.company.checkin" to "Check-in",
    "app.company.checkinEmpty" to "No check-in yet. Make one now or wait for the morning one.",
    "app.company.checkinNow" to "Check in now",
    "app.company.propose" to "Remember this?",
    "app.company.proposeHelp" to "Your companion picked this up from the conversation. Save it to your memory?",
    "app.company.accept" to "Yes, remember it",
    "app.company.discard" to "No",
    "app.company.memory" to "What I know about you",
    "app.company.corral" to "The corral",
    "app.company.specialists" to "Other personalities",
    "app.company.hideSpecialists" to "Hide personalities",
    "app.company.talk" to "Talk",
    "app.company.chatEmpty" to "Say something — it does not bite.",
    "app.company.chatHint" to "Say something to them...",
    "app.company.windEmptyTitle" to "No {vent} yet",
    "app.company.windEmptyBody" to "{Vents} are your companions: a {vent} name, a color and their own way of talking. Create one to keep you company.",
    "app.company.windNew" to "New {vent}",
    "app.company.windNewTitle" to "Create a {vent}",
    "app.company.windEditTitle" to "Edit {vent}",
    "app.company.windEdit" to "Edit",
    "app.company.windName" to "Name (Tramuntana, Xaloc…)",
    "app.company.windNameLike" to "Name (%s, %s…)",
    "app.company.yourWind" to "Your {vent}",
    "app.company.windRole" to "Interests (music, nature, books…)",
    "app.company.windColor" to "Color",
    "app.company.windSuggestions" to "Or pick a classic:",
        "app.company.windFaceParts" to "Face — pick the parts",
        "app.company.windFaceEyes" to "Eyes",
        "app.company.windEyes_p" to "Dots",
        "app.company.windEyes_b" to "Wide",
        "app.company.windEyes_e" to "Starry",
        "app.company.windEyes_m" to "Sleepy",
        "app.company.windFaceMouth" to "Mouth",
        "app.company.windMouth_s" to "Smile",
        "app.company.windMouth_o" to "Open",
        "app.company.windMouth_n" to "Neutral",
        "app.company.windMouth_t" to "Tongue",
        "app.company.windFaceShape" to "Shape",
        "app.company.windShape_o" to "Ball",
        "app.company.windShape_n" to "Cloud",
        "app.company.windShape_s" to "Spiral",
        "app.company.windShape_g" to "Drop",
        "app.company.windShape_u" to "Sun",
        "app.company.windShape_w" to "Wave",
        "app.company.windSuggest" to "Complete with AI",
        "app.company.windPersonaPreview" to "Its way of being:",
        "app.company.rotllanesTitle" to "Groups",
        "app.company.rotllanaNew" to "New group chat",
        "app.shared.new" to "New shared chat",
        "app.shared.section" to "Shared",
        "app.shared.help" to "A group chat with other people on this server and your {vents}. Each person gets an invitation and joins when they accept it.",
        "app.shared.name" to "Chat name",
        "app.shared.people" to "People",
        "app.shared.winds" to "{Vents} who talk in it",
        "app.shared.noPeople" to "There are no other accounts on this server.",
        "app.shared.noAccounts" to "This server has no accounts: shared chats need each person to sign in with their own.",
        "app.shared.noWinds" to "You don’t have any {vent} yet.",
        "app.shared.privacy" to "Here the {vents} only know what is said in this chat: nothing from your memory, your files or your other chats.",
        "app.shared.create" to "Invite",
        "app.shared.inviteTitle" to "Invitation to a shared chat",
        "app.shared.inviteText" to "%1\$s invites you to “%2\$s”.",
        "app.shared.alsoInvited" to "Also in it: %1\$s",
        "app.shared.windsInChat" to "{Vents}: %1\$s",
        "app.shared.accept" to "Accept",
        "app.shared.decline" to "Decline",
        "app.shared.hint" to "Write to the group…",
        "app.shared.send" to "Send",
        "app.shared.empty" to "Nothing here yet. Say hi to %1\$s!",
        "app.shared.leave" to "Leave chat",
        "app.shared.delete" to "Delete chat",
        "app.shared.leaveConfirm" to "Tap again to leave. You won’t see it until someone invites you again.",
        "app.shared.deleteConfirm" to "Tap again to delete it for everyone, with the whole conversation.",
        "app.shared.status.owner" to "created it",
        "app.shared.status.invited" to "invited, no answer yet",
        "app.shared.status.accepted" to "joined",
        "app.shared.status.declined" to "declined",
        "app.shared.status.left" to "left",
        "app.shared.error" to "Couldn’t do it: %1\$s",
        "app.company.rotllanaName" to "Group chat name",
        "app.company.rotllanaMembers" to "{Vents} in this group",
        "app.company.rotllanaEmpty" to "No group chats yet: create one with the {vents} you want.",
        "app.company.rotllanaHint" to "Talk to the group…",
        "app.company.rotllanaCreate" to "Create it",
        "app.company.windHeartbeat" to "{Vent} heartbeat",
        "app.company.windHeartbeatOn" to "Watches its topic and speaks when it finds news; reschedules itself to just after the next match or event",
        "app.company.windHeartbeatName" to "Heartbeat of %s",
        "app.company.windHeartbeatNext" to "Next check: %s",
        "app.company.windHeartbeatLast" to "Last check: %s",
        "app.company.windInvestigate" to "Investigate in the project",
        "app.company.windImplement" to "Implement it",
    "app.company.windSave" to "Create",
    "app.company.windCancel" to "Cancel",
    "app.company.windChatHint" to "Talk to %s…",
    "app.company.windHello" to "Hi! I'm %s. What would you like to discover or share today?",
    "app.company.windThinking" to "%s is thinking…",
    "app.company.groupThinking" to "The group is thinking…",
    "app.company.memoryEmpty" to "Nothing yet. Chat with the companion and it will learn (with your permission).",
    "app.company.forget" to "Delete",
    "app.company.forgetConfirm" to "Sure?",
    "app.company.forgotten" to "Forgotten.",
    "app.company.jobName" to "Daily project review",
    "app.company.jobSettings" to "Configure the daily review in Jobs",
    "app.status.company" to "Companion: %s",
        "nav.automations" to "Automations",
    "auto.title" to "Automations",
    "auto.help" to "Everything that runs on its own: reminders, scheduled tasks, {vents}’ plans and flows. If you have to press it yourself, it is not here.",
    "auto.reminders" to "Reminders",
    "auto.scheduled" to "Scheduled tasks",
    "auto.plans" to "{Vents}’ plans",
    "auto.flows" to "Flows",
    "auto.on" to "On",
    "auto.off" to "Off",
    "auto.none" to "None.",
    "auto.empty" to "Nothing runs on its own yet.",
    "auto.refresh" to "Refresh",
    "auto.next" to "When: %1\$s",
    "act.title" to "Automations",
    "act.help" to "Everything your {vents} will do on their own: reminders, follow-ups, watches and routines. Tap one to run it now, pause it or remove it.",
    "act.today" to "today %1\$s",
    "act.tomorrow" to "tomorrow %1\$s",
    "act.dow.1" to "Mon",
    "act.dow.2" to "Tue",
    "act.dow.3" to "Wed",
    "act.dow.4" to "Thu",
    "act.dow.5" to "Fri",
    "act.dow.6" to "Sat",
    "act.dow.7" to "Sun",
    "act.daily" to "daily %1\$s",
    "act.every" to "every %1\$s h",
    "act.watchRepeat" to "when there's news",
    "act.once" to "once",
    "act.kind.reminder" to "Reminder",
    "act.kind.task" to "Errand",
    "act.kind.followup" to "Follow-up",
    "act.kind.watch" to "Watch",
    "act.kind.routine" to "Routine",
    "act.paused" to "paused",
    "act.lastError" to "It failed last time.",
    "act.runNow" to "Run now",
    "act.pause" to "Pause",
    "act.resume" to "Resume",
    "act.undo" to "Undo",
    "act.delete" to "Remove",
    "act.deleteTitle" to "Remove this automation?",
    "act.cancel" to "Cancel",
    "act.sumToday" to "today",
    "act.sumWeek" to "this week",
    "act.sumPaused" to "paused",
    "act.emptyAll" to "Nothing scheduled yet. Just ask: “remind me tomorrow at 9”, “every morning check for concerts”, or turn on a {vent}'s heartbeat so it watches its topic.",
    "act.emptyWind" to "This {vent} has nothing scheduled yet. Ask it for a reminder or a routine in the chat.",
    "act.f.all" to "All",
    "act.f.today" to "Today",
    "act.f.followup" to "Follow-ups",
    "act.f.reminder" to "Reminders",
    "act.f.watch" to "Watches",
    "act.f.routine" to "Routines",
    "act.f.paused" to "Paused",
    "act.noneHere" to "Nothing in this filter.",
    "act.loadError" to "Could not load activity: %1\$s",
    "act.done.run" to "Running: the {vent} will tell you the result in the chat.",
    "act.done.pause" to "Paused.",
    "act.done.resume" to "Resumed.",
    "act.done.delete" to "Done, removed.",
    "act.failed" to "Could not do it.",
    "act.failedWhy" to "Could not do it: %1\$s",
    "act.followups" to "Follow-ups on its own",
    "act.followupsHelp" to "If you mention something of yours with a date (an exam, the doctor, a trip), it offers to check back afterwards. You can always undo it.",
    "act.followupCard" to "Will check back %1\$s",
    "act.reminderCard" to "Reminder set %1\$s",
    "saved.title" to "Saved",
    "saved.tab.replies" to "Replies",
    "app.computer.name" to "Gregal’s computer",
    "saved.help" to "Everything the {vents} made for you: documents, websites, charts, images and cards, with who made it and when.",
    "saved.emptyAll" to "Nothing saved yet. When a {vent} makes you a document, a website or a chart, it shows up here.",
    "saved.emptyWind" to "This {vent} hasn't made you any document, website or chart yet.",
    "saved.f.made" to "Made",
    "saved.kind.doc" to "Documents",
    "saved.kind.web" to "Websites",
    "saved.kind.chart" to "Charts",
    "saved.kind.image" to "Images",
    "saved.kind.card" to "Cards",
    "saved.kind.received" to "Received",
    "saved.icon.received" to "📨",
    "saved.kind.link" to "Sources",
    "saved.icon.doc" to "📄",
    "saved.icon.web" to "🌐",
    "saved.icon.chart" to "📊",
    "saved.icon.image" to "🖼️",
    "saved.icon.card" to "🗂️",
    "saved.icon.link" to "🔗",
    "saved.allWinds" to "All",
    "saved.noneHere" to "Nothing in this filter.",
    "saved.today" to "today",
    "saved.yesterday" to "yesterday",
    "saved.loadError" to "Could not load saved items: %1\$s",
    "saved.reply.save" to "Save",
    "saved.reply.saveSub" to "To find it again in Saved",
    "saved.reply.done" to "Saved ✓",
    "saved.reply.open" to "Open",
    "saved.keep.ask" to "Save «%1\$s»?",
    "saved.keep.failed" to "Not saved: %1\$s",
    "saved.notes.title" to "Saved replies",
    "saved.notes.search" to "Search saved",
    "saved.notes.all" to "All",
    "saved.notes.empty" to "You haven't saved any reply yet. Press and hold a {vent}'s reply and tap “Save”.",
    "saved.note.recipe" to "Recipes",
    "saved.note.tip" to "Tips",
    "saved.note.plan" to "Plans",
    "saved.note.route" to "Routes",
    "saved.note.compare" to "Comparisons",
    "saved.note.facts" to "Figures",
    "saved.note.result" to "Results",
    "saved.note.chart" to "Charts",
    "saved.note.web" to "Webs",
    "saved.note.text" to "Texts",
    "app.vents.scheduled" to "Scheduled",
    "app.vents.saved" to "Saved",
    "app.vents.shelf" to "Shelf",
    "shelf.empty" to "This {vent} hasn't made anything you can open yet. When it makes you a document, a website or a file, you'll find it here.",
    "shelf.share" to "Share",
    "shelf.loadError" to "Could not load the shelf: %1\$s",
    "nav.saved" to "Saved",
    "nav.notes" to "Notes",
    "notes.quick" to "Quick note…",
    "notes.shortcut" to "Quick note",
    "notes.shortcutLong" to "Write a quick note",
    "notes.remind" to "Remind me of dated tasks (at their time, or at 9:00)",
    "notes.reminded" to "🔔 reminder set",
    "notes.noted" to "Noted ✓",
    "notes.done" to "Done ✓",
    "notes.meeting" to "Meeting",
    "notes.agenda" to "Agenda",
    "notes.agenda.overdue" to "Overdue",
    "notes.agenda.today" to "Today",
    "notes.agenda.week" to "This week",
    "notes.agenda.later" to "Later",
    "notes.title" to "Notes",
    "notes.help" to "Your notebook, shared with your {vents}: they can read your notes and, when you ask, create them or add to them. Use #tags, [[Another note]] and - [ ] tasks with a date (@2026-11-12), which show up in the agenda.",
    "notes.search" to "Search notes",
    "notes.new" to "New note",
    "notes.others" to "Your other notes",
    "notes.details" to "Note details",
    "notes.draftSaving" to "Saving…",
    "notes.draftError" to "Couldn’t save; it will retry as you type.",
    "notes.draftHelp" to "Start typing: it saves itself.",
    "notes.all" to "All",
    "notes.pinned" to "Pinned",
    "notes.empty" to "No notes yet. Write down ideas, lists or anything you want to remember; your {vents} can add to them too: “put it on my shopping list note”.",
    "notes.noneHere" to "No notes match.",
    "notes.untitled" to "Untitled",
    "notes.emptyNote" to "Empty note.",
    "notes.by" to "by %1\$s",
    "notes.createdBy" to "created by %1\$s",
    "notes.privateOn" to "only you: the {vents} can’t see it",
    "notes.lockedOn" to "the {vents} can’t change it",
    "notes.edit" to "Edit",
    "notes.pin" to "Pin",
    "notes.unpin" to "Unpin",
    "notes.delete" to "Delete",
    "notes.deleteTitle" to "Delete this note?",
    "notes.deleted" to "Note deleted.",
    "notes.save" to "Save",
    "notes.saved" to "Saved",
    "notes.backlinks" to "Linked from",
    "notes.ask" to "Ask a {vent} about it",
    "notes.askPrompt" to "Read my note “%1\$s” and ",
    "notes.askCopied" to "Question copied: paste it in the chat and finish it.",
    "notes.fieldTitle" to "Title",
    "notes.fieldBody" to "Text (markdown)",
    "notes.bodyHint" to "#tag, [[Another note]], - [ ] task",
    "notes.fieldNotebook" to "Notebook",
    "notes.fieldTags" to "Tags",
    "notes.tagsHint" to "work, ideas",
    "notes.private" to "Only me: the {vents} can’t see it",
    "notes.locked" to "Locked: the {vents} can read it but not change it",
    "notes.conflictTitle" to "The note changed",
    "notes.conflict" to "It changed while you were editing it (maybe a {vent} added something). Save your version anyway, or see the new one?",
    "notes.keepMine" to "Save mine",
    "notes.seeNew" to "See the new one",
    "notes.changed" to "The note changed: this is the new version.",
    "notes.loadError" to "Could not load notes: %1\$s",
    "notes.saveError" to "Could not save the note: %1\$s",
    "notes.project" to "Project",
    "notes.project.all" to "All projects",
    "notes.project.none" to "No project",
    "notes.fieldProject" to "Project",
    "notes.ai" to "AI: clean up, organize or summarize the note",
    "notes.ai.tidy" to "Clean up",
    "notes.ai.tidy.help" to "Spelling, formatting and duplicates",
    "notes.ai.organize" to "Organize",
    "notes.ai.organize.help" to "Sections and grouped tasks",
    "notes.ai.summarize" to "Summarize",
    "notes.ai.summarize.help" to "A short summary on top",
    "notes.ai.tasks" to "Extract tasks",
    "notes.ai.tasks.help" to "Every action item in one list",
    "notes.ai.custom" to "Ask for anything…",
    "notes.ai.customTitle" to "What should the AI do with the note?",
    "notes.ai.customHint" to "E.g. turn it into a shopping list",
    "notes.ai.go" to "Go",
    "notes.ai.working" to "The AI is working on it…",
    "notes.ai.proposal" to "AI proposal",
    "notes.ai.proposalHelp" to "Nothing is saved yet: apply it or discard it.",
    "notes.ai.apply" to "Apply",
    "notes.ai.discard" to "Discard",
    "notes.ai.same" to "Nothing to change.",
    "notes.ai.empty" to "Write something first.",
    "notes.ai.noModel" to "Set up a model in Settings to use AI.",
    "notes.ai.error" to "The AI could not edit the note: %1\$s",
    "explore.activity" to "Reminders, follow-ups, watches and routines, with actions",
    "explore.saved" to "Documents, websites, charts and images they made for you",
"nav.company" to "{Vents}",
    "app.picker.setupHelp" to "Configure a provider with an API key in Settings.",
    "app.setup.connectModel" to "Connect a model",
    "app.autonomy.title" to "For autonomous mode, an unlimited model works best",
    "app.autonomy.body" to "It will work on its own until the goal and may make many calls. The current model is paid per call; a local or unlimited one is not.",
    "app.autonomy.use" to "Use %s",
    "app.autonomy.keep" to "Keep the current one",
    "app.setup.connectHelp" to "To code, Gregal needs a model: pick one you already have or add a provider's key.",
    "app.vents.copyCode" to "Copy code",
    "app.vents.chatModelTitle" to "Who answers you in the chat with %s",
    "app.vents.chatModelDefaultRow" to "Default",
    "app.vents.chatModelMakeDefault" to "Make it the winds’ default model",
    "app.vents.chatModelDefault" to "Default model: %s. Tap to pick another for this chat",
    "app.vents.chatModelPicked" to "Model for this chat: %s. Tap to change it",
    "app.picker.search" to "Search models or providers",
    "app.picker.noModels" to "No models available. Refresh or check the provider in Settings.",
    "app.picker.reasons" to "reasons",
    "app.picker.vision" to "Sees images",
    "app.images.help" to "Where the images Gregal makes come from.",
    "app.images.auto" to "Automatic",
    "app.images.autoLabel" to "Automatic — free service",
    "app.images.autoHelp" to "A free service, nothing to set up",
    "app.images.off" to "Off",
    "app.images.offHelp" to "Gregal won't make images",
    "app.images.none" to "None of the configured providers has an image model.",
    "app.images.adminOnly" to "Only the server's administrator can change this.",
    "app.images.saveError" to "Couldn't change where images come from: %s",
    "app.prefs.languageSystem" to "System",
    "app.setup.addProvider" to "Add provider",

    "app.plot.zoomIn" to "Zoom in chart",
    "app.plot.zoomOut" to "Zoom out chart",
    "app.plot.reset" to "Reset",
    "app.plot.expand" to "Enlarge",
    "app.plot.help" to "Tap or drag to inspect values · Tap legend to hide series",
    "app.plot.previous" to "Previous",
    "app.plot.next" to "Next",
    "app.plot.hidden" to "All series are hidden. Tap the legend to show them.",
    "app.steer.tag" to "You, while it worked",
    "app.steer.tagInterrupt" to "You · interrupted",
    "app.steer.pending" to "waiting for it to read",
    "app.steer.read" to "read ✓",
    "app.steer.applying" to "Taking your message into account…",
    "app.steer.hint" to "Send: queue it · Long-press: interrupt and tell it",
    "app.think.title" to "Thinking",
    "app.think.default" to "Default", "app.think.help.default" to "Whatever the config says",
    "app.think.auto" to "Auto", "app.think.help.auto" to "Thinks only where it helps (planning, deciding)",
    "app.think.no" to "Off", "app.think.help.no" to "No reasoning: faster",
    "app.think.low" to "Low", "app.think.help.low" to "Short reasoning",
    "app.think.medium" to "Medium", "app.think.help.medium" to "Medium reasoning",
    "app.think.high" to "High", "app.think.help.high" to "Long reasoning",
    "app.think.max" to "Max", "app.think.help.max" to "As much as the model can",
    "app.queue.tag" to "Queued",
    "app.queue.now" to "Now",
    "app.queue.nowHelp" to "Tell it now, without waiting for it to finish",
    "app.queue.remove" to "Remove from queue",
    "app.retro.title" to "Retro",
    "app.retro.you" to "You",
    "app.retro.placeholder" to "Ask or challenge the team… (@name)",
    "app.retro.starting" to "The team is writing up the turn…",
    "app.retro.none" to "There is no finished turn in this conversation yet.",
    "app.retro.running" to "The turn is still running: open the #retro when it finishes.",
    "app.retro.lead" to "The agents explain what they did. Receipts (e1, e2…) are the real events that back it up. Ask, challenge or react.",
    "app.retro.degraded" to "No model answered: automatic summary from the evidence.",
    "app.retro.conceded" to "concedes",
    "app.retro.react" to "React",
    "app.retro.typing" to "The team is typing…",
    "app.retro.open" to "Retro",
    "app.retro.review" to "Team review",
    "app.retro.mood" to "Tone",
    "app.retro.rewriting" to "Rewriting in the new tone…",
    "app.retro.moods.neutral" to "Neutral",
    "app.retro.moods.sarcastic" to "Sarcastic",
    "app.retro.moods.playful" to "Playful",
    "app.retro.moods.sharp" to "Sharp",
    "app.retro.moods.flirty" to "Flirty",
    "app.retro.moods.serious" to "Serious",
    "app.retro.findings" to "Findings",
    "app.retro.sev.high" to "High",
    "app.retro.sev.medium" to "Medium",
    "app.retro.sev.low" to "Low",
    "app.retro.fix" to "Fix",
    "app.retro.fixIt" to "Fix it",
    "app.retro.fixStarted" to "Fix started as run #{n}",
    "app.nav.chat" to "Chat",
    "app.work.starting" to "Starting…",
    "app.work.thinking" to "Thinking…",
    "app.work.thinkingChars" to "Thinking · %s",
    "app.work.writingFile" to "Writing %s",
    "app.work.toolcall" to "Preparing a tool call",
    "app.work.toolcallNamed" to "Preparing %s",
    "app.work.chars" to "%s characters",
    "app.work.writing" to "Writing…",
    "app.work.thought" to "Reasoning",
    "app.work.thinkLive" to "Thinking",
    "app.work.thinkDone" to "Thought",
    "app.work.files1" to "1 file changed",
    "app.work.files" to "%d files changed",
    "app.work.blocked" to "Blocked",
    "app.work.review" to "Reviewer",
    "app.work.verify" to "Verification",
    "app.work.subagent" to "Subagent · %s",
    "app.work.checkpoint" to "Milestone %d",
    "app.work.bet" to "Bet",
    "app.work.waitApprove" to "Waiting for your permission",
    "app.work.waitAnswer" to "Waiting for your answer",
    "app.work.reconnecting" to "Reconnecting…",
    "app.work.stopping" to "Stopping…",
    "app.work.done" to "Worked for %s",
    "app.work.failed" to "Stopped after %s",
    "app.work.tools" to "%d tools",
    "app.work.tool1" to "1 tool",
    "app.work.steps" to "%d steps",
    "app.work.errors" to "%d errors",
    "app.work.stalled" to "no response from the model",
    "app.work.output" to "Output",
    "app.chat.turnFailed" to "The turn failed",
    "app.chat.stop" to "Stop",
    "app.chat.newConfirm" to "The agent is still working. Start a new conversation anyway?",
    "app.chat.newConfirmOk" to "New conversation",
    "app.approve.always" to "Always in this project",
    "app.files.progress" to "Downloading %s… %d%%",
    "app.files.installing" to "Opening the installer for %s",
    "app.files.allowInstall" to "Allow Gregal to install apps and come back: %s will install by itself",
    "app.files.opened" to "%s downloaded",
    "app.files.onReturn" to "%s downloaded: it will open when you return to Gregal",
    "app.files.downloadFailed" to "Could not download the file: %s",
    "app.mode.ask" to "Ask",
    "app.mode.act" to "Act",
    "app.mode.plan" to "Plan",
    "app.mode.planFirst" to "Plan first",
    "app.mode.planFirstHelp" to "Proposes a plan and touches nothing until you approve it",
    "app.perm.readonly" to "Read only",
    "app.perm.short.readonly" to "Read only",
    "app.perm.short.ask" to "Ask first",
    "app.perm.short.edits" to "Auto-edit",
    "app.perm.short.full" to "Full auto",
    "app.chat.contextUsed" to "Context used: %d%%",
    "app.perm.readonlyHelp" to "Reads the project and answers; changes no file and runs nothing",
    "app.perm.ask" to "Ask before changes",
    "app.perm.askHelp" to "Asks before every edit and every command that changes something",
    "app.perm.edits" to "Auto-approve edits",
    "app.perm.editsHelp" to "Edits inside the project without manual approval; other actions may require approval",
    "app.perm.full" to "Full autonomy",
    "app.perm.fullHelp" to "Runs permitted actions without manual approval; may ask questions to clarify the task. Deny rules still apply.",
    "app.perm.appliesInAct" to "Permissions apply in Act: picking one switches to Act.",
    "app.perm.menu" to "Permissions",
    "app.perm.readonlyShort" to "Read-only",
    "app.perm.askShort" to "Ask",
    "app.perm.editsShort" to "Edits",
    "app.perm.fullShort" to "Autonomy",
    "app.chat.composerPlan" to "What do you want to do? I’ll investigate and propose a plan…",
    "app.modeBadgePlan" to "PLAN",
    "app.modeLabelPlan" to "Plan",
    "app.mode.more" to "More",
    "app.mode.goal" to "Goal",
    "app.mode.debug" to "Debug",
    "app.mode.exit" to "Back to Act",
    "app.mode.goalHelp" to "Asks questions to shape a persistent goal",
    "app.mode.debugHelp" to "Hypotheses, evidence, then the fix",
    "app.perm.title" to "Act permission",
    "app.composer.attach" to "Attach an image",
    "app.composer.attachDoc" to "Attach a document",
    "app.composer.attachDocHelp" to "PDF, Word, Excel or PowerPoint: the agent reads it and can edit it",
    "app.composer.docUploading" to "Uploading %s…",
    "app.composer.docAdded" to "Attached %s",
    "app.composer.docDownloading" to "Downloading %s…",
    "app.composer.docError" to "Upload failed: %s",
    "app.composer.attachImage" to "Attach a photo",
    "app.composer.attachImageHelp" to "You see it in the chat and the {vent} gets the file",
    "app.composer.imageUploading" to "Uploading %s…",
    "app.composer.imageAdded" to "Attached %s",
    "app.composer.compare" to "Compare models",
    "app.pair.title" to "Gregal {Vents}",
    "app.tour.next" to "Next",
    "app.tour.start" to "Let's go!",
    "app.tour.work.title" to "We are your winds",
    "app.tour.day.title" to "We tidy up your day",
    "app.tour.keep.title" to "We work while you do other things",
    "app.tour.home.title" to "And it all stays at home",
    "app.tour.work.say" to "Ask us for anything and we get our hands on it! We are small but we never stop.",
    "app.tour.work.window" to "Chat with the minairó",
    "app.tour.work.you" to "Make a website for Anna's bar, with the menu and opening hours",
    "app.tour.work.wind" to "On it! Starting with the front page and the menu…",
    "app.tour.work.doing" to "Building the site: front page, menu, hours",
    "app.tour.work.card" to "Website published",
    "app.tour.work.cardSub" to "anna-bar · ready to share",
    "app.tour.day.say" to "Every morning I bring you a clear, tidy day, like water from a spring.",
    "app.tour.day.window" to "Today",
    "app.tour.day.wind" to "Good morning! Here's your day:",
    "app.tour.day.ev1" to "09:30 · Dentist",
    "app.tour.day.ev1Sub" to "Leave at 9: there's traffic on the way",
    "app.tour.day.ev2" to "12:00 · Team meeting",
    "app.tour.day.ev2Sub" to "I prepared the three points left open last time",
    "app.tour.day.mail" to "2 important emails",
    "app.tour.day.mailSub" to "The accountant and the school: shall I draft replies?",
    "app.tour.keep.say" to "Hand it over and go get a coffee. When we are done, the tió drops the result for you… with a bow on it!",
    "app.tour.keep.window" to "Work",
    "app.tour.keep.you" to "Compare the good phones under 400",
    "app.tour.keep.doing" to "Comparing 12 phones and 30 reviews…",
    "app.tour.keep.card" to "Done! The best 3, with prices",
    "app.tour.keep.cardSub" to "You got a notification and it is in Saved",
    "app.tour.home.say" to "And it all stays at home: your things are yours. Now tell us where we live!",
    "app.tour.home.window" to "Where the winds live",
    "app.tour.home.phone" to "Right here, on your phone",
    "app.tour.home.phoneSub" to "Nothing else needed: open it and talk",
    "app.tour.home.server" to "Or on your home server",
    "app.tour.home.serverSub" to "More powerful, and you reach it from anywhere",
    "app.tour.home.lock" to "Your conversations and files, only yours",
    "app.tour.home.lockSub" to "Nothing leaves home unless you say so",
    "app.intro.skip" to "Skip",
    "app.pair.say.hello" to "Hi! We are your winds. Before we start, tell us where Gregal lives.",
    "app.pair.say.device" to "Gregal can live right here, on your phone. If you like, tap here and we will set it up.",
    "app.pair.say.host" to "Where is your server? Tell me its IP or address, and the port if it is not the usual one.",
    "app.pair.say.user" to "And who are you? Your username and password, and we will keep them safe.",
    "app.pair.say.key" to "Do you have a server key? Hand it over and we will open the door.",
    "app.pair.subtitle" to "Your {vents}, in your pocket",
    "app.pair.host" to "Server or your account (carla@server)",
    "app.pair.key" to "Key",
    "app.pair.keyHelp" to "The server shows the address, port and key when it starts. With an https:// domain no port is needed.",
    "app.pair.useAccount" to "I have a username and password",
    "app.pair.useKey" to "Connect with the key",
    "app.pair.user" to "Username",
    "app.pair.password" to "Password",
    "app.pair.login" to "Sign in",
    "app.pair.tabLogin" to "Sign in",
    "app.pair.tabInvite" to "I have an invite",
    "app.pair.tabKey" to "Key",
    "app.pair.invite" to "Invitation code",
    "app.pair.inviteHelp" to "The administrator creates it in Settings → Server accounts (it expires in 30 minutes).",
    "app.pair.createAccount" to "Create account",
    "app.pair.passwordMin" to "At least %s characters",
    "app.pair.showPassword" to "Show password",
    "app.pair.hidePassword" to "Hide password",
    "app.pair.httpNote" to "On your home network this is unencrypted HTTP; over the internet use https://.",
    "app.pair.port" to "Port",
    "app.pair.asAccount" to "You will sign in as %1\$s on %2\$s.",
    "app.pair.say.account" to "We found your server. Now we only need your password.",
    "app.pair.probe.wait" to "Checking the server…",
    "app.pair.probe.locked" to "The server answers and asks you to sign in.",
    "app.pair.probe.open" to "The server answers but has no accounts: type only its address and use the key.",
    "app.pair.probe.other" to "It answers, but it does not look like Gregal.",
    "app.pair.probe.down" to "The server does not answer. Check the address and the network.",
    "app.conn.title" to "Calendar and email",
    "app.conn.help" to "Your winds can look at your Google Calendar and Gmail (read-only: they never send or accept anything) and give you a briefing every morning. Each account has its own.",
    "app.conn.calHelp" to "Google Calendar → Settings → your calendar → \"Integrate calendar\" → \"Secret address in iCal format\". Tap here to open it.",
    "app.conn.calName" to "Name (e.g. Personal)",
    "app.conn.calUrl" to "Secret iCal address",
    "app.conn.add" to "Add calendar",
    "app.conn.calAdded" to "Calendar added.",
    "app.conn.remove" to "Remove",
    "app.conn.removed" to "Calendar removed.",
    "app.conn.mailHelp" to "Use an app password (needs 2-Step Verification), not your Google password. Tap here to create one.",
    "app.conn.mailUser" to "Your Gmail",
    "app.conn.mailPass" to "App password (16 letters)",
    "app.conn.mailPassSaved" to "Saved (leave empty to keep it)",
    "app.conn.connect" to "Connect",
    "app.conn.save" to "Save",
    "app.conn.disconnect" to "Disconnect",
    "app.conn.mailOk" to "Gmail connected.",
    "app.conn.mailOff" to "Gmail disconnected.",
    "app.conn.brief" to "Morning briefing",
    "app.conn.briefHelp" to "Every day at the time you choose, a wind tells you what is on your calendar, which emails need attention and what is pending.",
    "app.conn.briefTime" to "Time (HH:MM)",
    "app.conn.briefWind" to "Who gives it",
    "app.conn.briefOk" to "Briefing scheduled.",
    "app.conn.briefOff" to "Briefing off.",
    "app.conn.test" to "Test the connection",
    "app.powers.title" to "Server powers",
    "app.powers.help" to "Your {vents} act as sysadmins on this machine: they build and change websites (including the ones it already serves), deploy and open Cloudflare tunnels. No sudo, and they never touch Gregal itself. Never for other accounts.",
    "app.powers.machine" to "On the machine: %s",
    "app.powers.notes" to "Server notes",
    "app.powers.notesHelp" to "What the {vents} know about the machine: sites, folders, domains, how they deploy. No passwords.",
    "app.powers.save" to "Save notes",
    "app.mode.code" to "Code",
    "app.mode.vents" to "{Vents}",
    "app.mode.ventsAttention" to "A {vent} is working or has news",
    "app.invite.title" to "Invite someone",
    "app.invite.help" to "Creates a one-time link and QR code (they expire in 30 minutes). Opened on a phone, the link opens Gregal {Vents} connected to this server, ready to create the account; without the app, it explains how to install it.",
    "app.invite.create" to "Create an invitation",
    "app.invite.shareButton" to "Share the invitation",
    "app.invite.share" to "I invited you to Gregal {Vents}. Open the app, tap “Add a server” and pick “I have an invite”.\nServer: %s\nCode (expires in 30 minutes): %s",
    "app.invite.failed" to "Could not create the invitation. %s",
    "app.invite.notConfigured" to "Accounts are not enabled on this server (GREGAL_ACCOUNTS_DIR).",
    "app.invite.shareLink" to "I invited you to Gregal {Vents}. Open this link on your phone (it expires in 30 minutes):\n%1\$s\n\nIf you do not have the app, the link explains how to install it. Server: %2\$s · Code: %3\$s",
    "app.invite.scan" to "Or have them scan this QR code with the phone camera.",
    "app.pair.inviteFor" to "Invitation to %s: choose your username and a password.",
    "app.pair.inviteLater" to "Not now",
    "app.feines.loadFailed" to "Could not load the tasks",
    "app.server.signOut" to "Sign out (%s)",
    "app.server.signedOut" to "You signed out. Sign in again whenever you like.",
    "app.server.sessionExpired" to "Your session is no longer valid (password changed or account closed). Please sign in again.",
    "app.pair.token" to "Token (GREGAL_API_TOKEN)",
    "app.pair.connect" to "Connect",
    "app.pair.showToken" to "Or paste a token",
    "app.pair.hideToken" to "Hide token",
    "app.nav.menu" to "Menu",
    "app.nav.ventet" to "Ventet",
    "app.crew.title" to "Do it as a group",
    "app.crew.intro" to "Describe the job. Gregal suggests who can do it: {vents} that already know how, and new specialists if some are missing. They talk it through (with you too), one builds and another reviews. New {vents} stay, with their own memory, for future tasks.",
    "app.crew.hint" to "What needs doing?",
    "app.crew.propose" to "Suggest a group",
    "app.crew.thinking" to "Checking who can do it…",
    "app.crew.start" to "Do it as a group",
    "app.crew.cancel" to "Cancel",
    "app.crew.new" to "New",
    "app.crew.error" to "That didn't work. Please try again.",
    "app.crew.errTimeout" to "The server did not answer in time.",
    "app.crew.errNetwork" to "Can't reach the server.",
    "app.crew.startedElsewhere" to "The group is already on it: you'll find it in the chat list.",
    "app.crew.step.discussing" to "The group is discussing…",
    "app.crew.step.waiting" to "The group is waiting for your answer",
    "app.crew.debate" to "%d winds had their say",
    "app.vents.askingWind" to "Asking %s",
    "app.vents.askingWinds" to "Asking %d winds",
    "app.vents.askedWind" to "Asked %s",
    "app.vents.askedWinds" to "Asked %d winds",
    "app.crew.round" to "Group round",
    "app.crew.result" to "Result",
    "app.crew.waitingAnswer" to "The group is waiting for your answer: reply below and the work will continue.",
    "app.crew.answerHint" to "Answer the group…",
    "app.crew.step.working" to "The group is working…",
    "app.crew.step.done" to "Work done",
    "app.crew.step.failed" to "Needs attention",
    "app.crew.step.interrupted" to "Stopped: the server restarted",
    "app.crew.prog.roundOf" to "Round %d of %d",
    "app.crew.prog.round" to "Round %d",
    "app.crew.prog.min" to "%d min",
    "app.crew.prog.lessMin" to "under 1 min",
    "app.crew.prog.idle" to "no signal for %d min",
    "app.crew.prog.file1" to "%d file: %s",
    "app.crew.prog.files" to "%d files: %s",
    "app.work.how" to "How it works",
    "app.work.howInspect" to "Reads the project and answers without touching any file.",
    "app.work.howImplement" to "Makes the changes; sensitive ones ask for your approval.",
    "app.work.howResultTitle" to "In the project chat",
    "app.sess.kindWind" to "{Vent}",
    "app.sess.kindGroup" to "Group",
    "app.sess.kindAgent" to "Agent",
    "app.nav.sectionAgent" to "Agent",
    "app.nav.sectionCode" to "Code",
    "app.nav.codeChat" to "Coding chat",
    "app.settings.title" to "Settings",
    "app.settings.accountSection" to "Account and connection",
    "app.settings.connected" to "Connected accounts",
    "app.place.local" to "You are working on this device",
    "app.place.server" to "You are working on the server %s",
    "app.place.as" to " as %s",
    "app.place.help" to "Conversations and {vents} stay where they were created: those on this device are not seen on the server, nor the other way round. Switching place deletes nothing.",
    "app.server.add" to "Connect to a server",
    "app.settings.prefsAbout" to "Language, appearance, models and connections",
    "app.settings.computerAbout" to "Where Gregal works and what you can do there",
    "app.settings.localAbout" to "Events and news from where you are",
    "app.settings.guideAbout" to "What you can ask and how it works",
    "app.settings.myWindsAbout" to "Create, change and organise your {vents}",
    "app.settings.codeAbout" to "The code agent, its conversations, the project and the work",
    "app.settings.codeWork" to "Code work",
    "app.drawer.allConversations" to "All conversations",
    "app.drawer.showMore" to "Show more (%d)",
    "app.drawer.showLess" to "Show less",
    "app.drawer.work" to "Work",
    "app.drawer.delegate" to "Hand off a task",
    "app.drawer.profile" to "Name and photo",
    "app.nav.sectionAutomate" to "Automate",
    "app.nav.sectionTools" to "Tools",
    "app.vents.crew" to "Your winds",
    "app.vents.squad.daily" to "Everyday",
    "app.vents.squad.data" to "Data science",
    "app.vents.squad.software" to "Software and security",
    "app.vents.squad.personal" to "Your {vents}",
    "app.vents.manage" to "Manage {vents}",
    "app.vents.manageDone" to "Back to your winds",
    "app.nav.project" to "Project",
    "app.nav.github" to "GitHub (read-only)",
    "app.nav.undoTurn" to "Undo this turn's changes",
    "app.chat.hint" to "Ask about the project…",
    "app.chat.empty" to "How is it going?",
    "app.chat.working" to "≋ working…",
    "app.chat.workingCaps" to "WORKING",
    "app.chat.queued" to "1 request queued · will send itself",
    "app.chat.attachment" to "@file adds context",
    "app.chat.plan" to "◇ Make a plan",
    "app.chat.planLabel" to "PLAN",
    "app.chat.planning" to "PLAN · exploring…",
    "app.chat.execute" to "Run",
    "app.chat.discard" to "Discard",
    "app.chat.addImage" to "Add image",
    "app.chat.dictate" to "Dictate",
    "app.chat.voicePrompt" to "Speak…",
    "app.chat.voiceUnavailable" to "Speech recognition is not available on this device.",
    "app.chat.send" to "Send",
    "app.chat.scrollBottom" to "Scroll to the bottom",
    "app.chat.busyNotice" to "≋ Agent busy · your request will be queued",
    "app.chat.queuedNotice" to "⏳ Agent busy — your request is queued.",
    "app.chat.continueQueued" to "≋ Resuming your request.",
    "app.chat.free" to "≋ Ready — go ahead.",
    "app.chat.busyTimeout" to "The agent is still busy after 2 minutes.",
    "app.chat.compareBusy" to "The agent is busy; wait for it to finish before comparing models.",
    "app.chat.compareEmpty" to "No model returned a response",
    "app.chat.questionTitle" to "Gregal has a question",
    "app.chat.questionFree" to "Type your answer…",
    "app.chat.questionPick" to "Tap an option to answer",
    "app.chat.questionWrite" to "Type your answer below",
    "app.chat.questionOr" to "or write your own",
    "app.chat.questionTimeoutHelp" to "If you don't answer in time, the agent continues on its own.",
    "app.chat.questionLeave" to "Leave blank",
    "app.chat.questionAnswer" to "↩︎ Answer: %s",
    "app.chat.questionEmpty" to "(empty)",
    "app.chat.questionTimeout" to "◌ The question timed out without an answer.",
    "app.chat.approvalTimeout" to "◌ The approval timed out without a response.",
    "app.chat.approvalTimeoutDenied" to "◌ The approval timed out; the action was denied.",
    "app.chat.approvalAllowedAlways" to "🧠 %s · always allowed in this project",
    "app.chat.approvalAllowed" to "✅ %s · allowed",
    "app.chat.approvalDenied" to "⛔️ %s · denied",
    "app.chat.approvalError" to "⚠️ Approval: %s",
    "app.chat.approvalNoPayload" to "⚠️ The server sent an approval without structured data.",
    "app.chat.questionNoPayload" to "⚠️ The server sent a question without structured data.",
    "app.chat.compactedStatus" to "Conversation compacted (%d → %d messages)",
    "app.chat.compacted" to "≋ Context compacted automatically",
    "app.preview.html" to "HTML prototype",
    "app.preview.markdown" to "Markdown document",
    "app.preview.openBrowser" to "Open in browser",
    "app.preview.unreachable" to "Can't load %s from the phone. The development server must listen on all addresses (0.0.0.0), not only localhost; or open it in the browser.",
    "app.publish.action" to "Publish",
    "app.publish.link" to "Link",
    "app.publish.title" to "Publish the page",
    "app.publish.done" to "Page published",
    "app.publish.busy" to "Publishing to the server…",
    "app.publish.error" to "Couldn't publish: %s",
    "app.publish.retry" to "Try again",
    "app.publish.copy" to "Copy",
    "app.publish.copied" to "Copied",
    "app.publish.share" to "Share",
    "app.publish.update" to "Publish this version",
    "app.publish.unpublish" to "Unpublish",
    "app.publish.close" to "Done",
    "app.publish.snapshot" to "It's a copy: later changes don't show until you publish again (the link stays the same). Anyone with the link can open it without the app.",
    "app.publish.onlyNetwork" to "This link only works where your server can be reached (your home network). To share it with anyone, give the server a domain (GREGAL_PUBLIC_URL).",
    "app.publish.onlyPhone" to "Gregal is running inside this phone, so the link only opens here. Connect to a server to share it.",
    "app.chat.verifyStart" to "Verifying: %s",
    "app.chat.stepsExhausted" to "⚠️ Used all %d steps; the task may be incomplete.",
    "app.chat.toolTextFallback" to "The model returned a tool call as text; it was not run.",
    "app.chat.fallback" to "↪ Primary failed · using %s",
    "app.chat.cancelled" to "⛔️ Run cancelled",
    "app.chat.runQueued" to "Queued…",
    "app.chat.runStarted" to "Working…",
    "app.work.todoTitle" to "Task",
    "app.result.sourcesOne" to "1 source",
    "app.result.sourcesN" to "{n} sources",
    "app.card.serves" to "{n} servings",
    "app.card.ingredients" to "Ingredients",
    "app.card.steps" to "Steps",
    "app.card.total" to "Total",
    "app.card.details" to "Details",
    "app.card.less_details" to "Less",
    "app.card.less" to "Fewer servings",
    "app.card.more" to "More servings",
    "app.result.agoNow" to "just now",
    "app.result.agoMin" to "{n} min ago",
    "app.result.agoH" to "{n} h ago",
    "app.result.agoD" to "{n} d ago",
    "app.chat.rewindDescription" to "Restores the contents from before this session (does not use git).",
    "app.chat.rewindEmpty" to "No files changed in this session.",
    "app.chat.githubTitle" to "GitHub · read-only",
    "app.chat.githubList" to "List",
    "app.chat.githubView" to "View",
    "app.chat.githubDiff" to "Diff",
    "app.chat.githubChecks" to "Checks",
    "app.chat.githubNumber" to "Number (optional)",
    "app.chat.githubSearch" to "Optional search",
    "app.chat.githubRepo" to "owner/repo (optional)",
    "app.chat.githubRun" to "Query",
    "app.chat.retry" to "Try again",
    "app.chat.errorTitle" to "The turn couldn't finish",
    "app.chat.errorShow" to "Show details",
    "app.chat.errorHide" to "Hide details",
    "app.chat.copied" to "Copied",
    "app.chat.modeCode" to "◆ Code",
    "app.chat.modeInspect" to "◉ Inspect (read-only)",
    "app.chat.modeChat" to "◇ Chat",
    "app.chat.modeGoal" to "◆ Goal",
    "app.chat.composerInspect" to "Ask about the project without changing anything…",
    "app.chat.composerGoal" to "Describe the goal (does not run it)…",
    "app.chat.composerCode" to "Describe what you want to do…",
    "app.modeBadgeCode" to "ACT",
    "app.modeBadgeChat" to "ASK",
    "app.modeBadgeGoal" to "GOAL",
    "app.modeLabelCode" to "Act",
    "app.modeLabelChat" to "Ask",
    "app.modeLabelGoal" to "Goal",
    "app.activity.blocked" to "Activity · %d actions blocked",
    "app.activity.blockedOne" to "Activity · 1 action blocked",
    "app.activity.tools" to "Tools · %d calls",
    "app.activity.toolsOne" to "Tools · 1 call",
    "app.activity.steps" to "Activity · %d steps",
    "app.activity.stepsOne" to "Activity · 1 step",
    "app.activity.show" to "Show",
    "app.activity.hide" to "Hide",
    "app.code.copy" to "Copy",
    "app.code.language" to "code",
    "app.table.moreFiles" to "+ %d more files",
    "app.sess.search" to "Search…",
    "app.sess.delete" to "Delete",
    "app.sess.empty" to "No saved conversations",
    "app.sess.loading" to "Loading sessions…",
    "app.sess.untitled" to "Untitled conversation",
    "app.sess.oneMessage" to "1 message",
    "app.sess.messages" to "%d messages",
    "app.sess.current" to "current",
    "app.sess.projects" to "Projects",
    "app.sess.pinned" to "Pinned",
    "app.sess.more" to "Show %d more",
    "app.sess.less" to "Show fewer",
    "app.sess.subsessions" to "Subsessions of “%s”",
    "app.sess.expand" to "Expand",
    "app.sess.collapse" to "Collapse",
    "app.sess.expanded" to "Expanded",
    "app.sess.collapsed" to "Collapsed",
    "app.wind.sessions" to "Sessions",
    "app.wind.sessionsEmpty" to "No sessions beyond the current conversation",
    "app.wind.sessionMsgs" to "%d messages",
    "app.wind.sessionCurrent" to "open",
    "app.wind.sessionsNew" to "New session",
    "app.sess.activeTitle" to "Agent running",
    "app.sess.show" to "View",
    "app.sess.hide" to "Hide",
    "app.sess.readOnlyRefresh" to "Read-only · refreshes every 3 s",
    "app.sess.noActivity" to "No activity received yet.",
    "app.sess.today" to "Today",
    "app.sess.yesterday" to "Yesterday",
    "app.sess.week" to "This week",
    "app.sess.month" to "This month",
    "app.sess.older" to "Older",
    "app.off.title" to "Office",
    "app.off.empty" to "No document",
    "app.off.pick" to "Pick a document",
    "app.off.view" to "View",
    "app.off.text" to "Text",
    "app.off.ask" to "Ask the agent",
    "app.off.download" to "Download",
    "app.off.change" to "Switch document",
    "app.off.quick.resume" to "Summarise",
    "app.off.quick.fix" to "Proofread",
    "app.off.quick.translate" to "Translate",
    "app.off.quick.explain" to "Explain the data",
    "app.off.emptyHelp" to "Upload a PDF, .docx, .xlsx, or .pptx file and ask the agent to summarise, proofread, translate it or fill in its form.",
    "app.off.closeDoc" to "Close document",
    "app.off.document" to "Document",
    "app.off.edit" to "Edit",
    "app.off.sheet" to "Sheet (e.g. Data)",
    "app.off.cell" to "Cell (B2)",
    "app.off.value" to "Value",
    "app.off.setValue" to "Set value",
    "app.off.findText" to "Find text",
    "app.off.replaceWith" to "Replace with",
    "app.off.replace" to "Replace",
    "app.off.fileTypeError" to "⚠️ Choose a .pdf, .docx, .xlsx, or .pptx file (selected: %s)",
    "app.off.fileReadError" to "⚠️ Could not read the file",
    "app.off.fileTooLarge" to "⚠️ Maximum %d MB (this file is %d MB)",
    "app.off.fileOpenError" to "⚠️ Could not open the file: %s",
    "app.off.downloadError" to "⚠️ Could not download the document",
    "app.off.downloadWriteError" to "⚠️ Could not save the file: %s",
    "app.off.downloadCreateError" to "⚠️ Could not create the file",
    "app.off.downloadSaved" to "✓ Saved to Downloads: %s",
    "app.off.uploading" to "Uploading…",
    "app.off.applying" to "Applying…",
    "app.off.renderLoading" to "Loading…",
    "app.off.emptySheet" to "(empty sheet)",
    "app.off.noSlides" to "No slides",
    "app.off.renderErrorPrefix" to "Could not render: ",
    "app.off.renderErrorSuffix" to ". Switch to Text view.",
    "app.off.renderTooLarge" to "File too large; showing text instead (%d MB)",
    "app.off.askContext" to "About document %s — @%s\n\n%s",
    "app.off.quick.findErrors" to "Find issues",
    "app.off.prompt.xlsxExplain" to "Explain this spreadsheet: its sheets, columns, and what the data represents.",
    "app.off.prompt.xlsxErrors" to "Review this spreadsheet and identify blank cells, suspicious values, or inconsistencies.",
    "app.off.prompt.pptxResume" to "Summarise this presentation slide by slide.",
    "app.off.prompt.pptxFix" to "Proofread this presentation with office_edit (op=replace). Tell me what you changed.",
    "app.off.prompt.docResume" to "Summarise this document in five bullet points.",
    "app.off.prompt.docFix" to "Proofread this document with office_edit (op=replace), preserving its meaning. Tell me what you changed.",
    "app.off.prompt.docTranslate" to "Translate this document into English with office_edit (op=replace), paragraph by paragraph.",
    "app.off.quick.keyData" to "Key data",
    "app.off.quick.fillForm" to "Fill the form",
    "app.off.prompt.pdfResume" to "Summarise this PDF in five bullet points. Read it with pdf_read; if a page is scanned, look at it as an image.",
    "app.off.prompt.pdfKeyData" to "Extract the key data from this PDF (dates, amounts, parties, deadlines) into a table.",
    "app.off.prompt.pdfFill" to "Check which fields this PDF form has (pdf_read detail=info) and ask me for any missing data before filling it with pdf_edit (op=fill_form).",
    "app.off.pdfMorePages" to "Showing %d of %d pages; the rest is in the Text tab.",
    "app.jobs.title" to "Jobs",
    "app.jobs.add" to "New job",
    "app.jobs.empty" to "No jobs",
    "app.jobs.emptyHelp" to "Create one with +: daily news, summaries, or monitors.",
    "app.jobs.scheduled" to "Scheduled",
    "app.jobs.recentRuns" to "Recent runs",
    "app.jobs.unnamed" to "(untitled)",
    "app.jobs.next" to "next %s",
    "app.jobs.last" to "last: %s",
    "app.jobs.runNow" to "Run now",
    "app.jobs.more" to "More",
    "app.jobs.edit" to "Edit",
    "app.jobs.active" to "active",
    "app.jobs.paused" to "paused",
    "app.jobs.done" to "DONE",
    "app.jobs.error" to "ERROR",
    "app.jobs.newTitle" to "📰 New job",
    "app.jobs.editTitle" to "📰 Edit job",
    "app.jobs.name" to "Name",
    "app.jobs.prompt" to "Instructions for the agent",
    "app.jobs.daily" to "Daily",
    "app.jobs.interval" to "Interval",
    "app.jobs.manual" to "Manual",
    "app.jobs.time" to "Time",
    "app.jobs.everyHours" to "Every how many hours",
    "app.jobs.telegram" to "Notify via Telegram",
    "app.jobs.emptyJobName" to "(job)",
    "app.jobs.everyDayLabel" to "Every day %s",
    "app.jobs.everyIntervalLabel" to "Every %s",
    "app.jobs.doneWord" to "done",
    "app.jobs.errorWord" to "error",
    "app.jobs.noDetail" to "(no details)",
    "app.jobs.retry" to "Try again",
    "app.jobs.retryQueued" to "Running again now…",
    "app.jobs.retryStarting" to "I'll let you know",
    "app.jobs.retryFailed" to "Could not start it again (the routine may be gone). Try once more:",
    "app.jobs.templates" to "Start from a template",
    "app.jobs.tpl.techName" to "Tech news",
    "app.jobs.tpl.techPrompt" to "Search the web for today's technology news and summarise it: the 5 most important stories, two lines each, with a link to the source.",
    "app.jobs.tpl.worldName" to "Today's headlines",
    "app.jobs.tpl.worldPrompt" to "Search the web for today's headlines (world, Europe and my country) and summarise them as short bullet points with a link to each source.",
    "app.jobs.tpl.watchName" to "Watch a topic",
    "app.jobs.tpl.watchPrompt" to "Search the web for news about TOPIC from the last 12 hours. If nothing important happened, say so in one line.",
    "app.jobs.notif.channel" to "Scheduled jobs",
    "app.jobs.notif.channelDescription" to "Results of scheduled jobs, such as the morning news summary.",
    "app.jobs.notif.running" to "Gregal is running a scheduled job…",
    "app.jobs.notif.failed" to "%s: something went wrong",
    "app.jobs.notif.publicTitle" to "Gregal: job finished",
    "app.jobs.notif.blockedTitle" to "A job could not start",
    "app.jobs.notif.blockedBody" to "Android did not let Gregal start in the background. Open the app and allow exact alarms.",
    "app.jobs.bg.ok" to "Jobs run with the app closed, and the result arrives as a notification.",
    "app.jobs.bg.exact" to "Allow exact alarms so jobs start on time, even with the app closed.",
    "app.jobs.bg.exactBtn" to "Allow",
    "app.jobs.bg.notif" to "Turn on notifications to get each job's result.",
    "app.jobs.bg.notifBtn" to "Turn on",
    "app.jobs.bg.battery" to "They run even while the phone sleeps. If one ever doesn't arrive, remove Gregal's battery restrictions: some phone makers stop apps anyway.",
    "app.jobs.bg.batteryBtn" to "Battery",
    "app.flow.back" to "Back",
    "app.flow.steps" to "%d steps",
    "app.flow.input" to "Input (optional)",
    "app.flow.progress" to "Progress",
    "app.flow.step" to "step",
    "app.flow.toChat" to "Continue in chat",
    "app.goals.title" to "Goals",
    "app.goals.empty" to "No goals",
    "app.goals.emptyHelp" to "Ask the agent to define a goal in Goal mode, then run it here.",
    "app.goals.run" to "Run",
    "app.goals.more" to "More",
    "app.goals.completed" to "Completed",
    "app.goals.pending" to "Pending",
    "app.notifications.channel" to "Gregal responses",
    "app.notifications.channelDescription" to "Notifies you when Gregal finishes a response",
    "app.notifications.permissionMissing" to "Without notification permission, streaming still works, but I cannot notify you in the background.",
    "app.notifications.readyTitle" to "Gregal has finished",
    "app.notifications.replyTitle" to "Reply received",
    "app.notifications.readyBody" to "A response is ready.",
    "app.notifications.partialTitle" to "Partial response",
    "app.notifications.partialBody" to "The response is incomplete. Open the conversation to see what is missing.",
    "app.notifications.failedTitle" to "Could not finish",
    "app.notifications.failedBody" to "The turn failed. Open the conversation to see the error and what was kept.",
    "app.notifications.workingTitle" to "Gregal is working",
    "app.notifications.workingBody" to "Keeping the connection alive while the response arrives.",
    "app.notifications.you" to "You",
    "app.setup.welcome" to "Welcome to Gregal",
    "app.setup.title" to "Connect a model",
    "app.setup.changeTitle" to "Change provider or key",
    "app.setup.help" to "Gregal uses a provider's model with your API key. Pick one and paste the key.",
    "app.setup.where" to "Get a key at %s",
    "app.setup.newProvider" to "Add a new provider",
    "app.setup.newProviderHelp" to "For your own server or another OpenAI-compatible one: the name is what you will see in the list and the URL must start with http:// or https://.",
    "app.setup.name" to "Name",
    "app.setup.nameHelp" to "Letters, digits, dashes and underscores",
    "app.setup.url" to "Provider URL",
    "app.setup.add" to "Add it",
    "app.setup.cancel" to "Cancel",
    "app.setup.errName" to "A name is required",
    "app.setup.errNameChars" to "The name may only contain letters, digits, dashes and underscores",
    "app.setup.errUrl" to "The provider URL is required",
    "app.setup.errUrlScheme" to "The URL must start with http:// or https://",
    "app.setup.errKey" to "The provider key is required",
    "app.setup.save" to "Save and start",
    "app.setup.stored" to "The key is stored only on this device, outside backups.",
    "app.setup.ready" to "Ready: every role now uses this provider.",
    "app.menu.providerLocal" to "local server, no key",
    "app.menu.keyDevice" to "The key is stored on this device, outside backups.",
    "app.prefs.server" to "Server",
    "app.carpeta.title" to "Working folder",
    "app.carpeta.none" to "No folder",
    "app.carpeta.help" to "The {vents} read, write and run commands inside this folder. Important changes always ask for your approval.",
    "app.carpeta.projects" to "Projects",
    "app.carpeta.noProjects" to "No remembered projects yet. Pick one by browsing the disk.",
    "app.carpeta.browse" to "Browse the disk",
    "app.carpeta.repo" to "repo",
    "app.carpeta.up" to "Parent folder",
    "app.carpeta.home" to "Home folder",
    "app.carpeta.inUse" to "In use",
    "app.carpeta.missing" to "Gone",
    "app.carpeta.use" to "Work in this folder",
    "app.carpeta.alreadyHere" to "You already work here",
    "app.carpeta.change" to "Change",
    "app.carpeta.typePath" to "Or type a path",
    "app.carpeta.go" to "Go",
    "app.carpeta.retry" to "Retry",
    "app.carpeta.changed" to "The {vents} now work in %s",
    "app.carpeta.hidden" to "%d hidden folders (dot-prefixed or package dirs)",
    "app.carpeta.truncated" to "There are more, but the list was cut so it stays usable.",
    "app.carpeta.stopRun" to "A job is running. Stop it (or wait for it to finish) and try again: the folder cannot change mid-run.",
    "app.carpeta.noExists" to "That folder does not exist on the server.",
    "app.carpeta.generic" to "The folder could not be changed.",
    "app.prefs.serverRemote" to "Remote server · %s",
    "app.prefs.model" to "Model and key",
    "app.prefs.modelHelp" to "Change provider or key: every role switches to the provider you pick.",
    "app.tempesta.title" to "Deep",
    "app.tempesta.composerHelp" to "Several winds work on it and give you one answer.",
    "app.tempesta.help" to "With Deep, three agents work on the question at once and a synthesis writes one answer. Choose the model for each.",
    "app.tempesta.auto" to "Automatic",
    "app.tempesta.direct" to "Direct",
    "app.tempesta.directHelp" to "Answers step by step and checks the key facts.",
    "app.tempesta.sources" to "Sources",
    "app.tempesta.sourcesHelp" to "Looks for official, current sources.",
    "app.tempesta.skeptic" to "Devil’s advocate",
    "app.tempesta.skepticHelp" to "Looks for the trap or the better option.",
    "app.tempesta.synth" to "Synthesis",
    "app.tempesta.synthHelp" to "Merges the drafts into one answer.",
    "app.tempesta.loadFailed" to "Could not read the Deep models: %s",
    "app.gabinet.title" to "With a team: plan and work",
    "app.gabinet.help" to "With a team, Gregal makes the plan and splits the work between workers. Pick a strong model for the plan and a fast one for the work: workers run without hidden reasoning and with more room to write.",
    "app.gabinet.auto" to "Automatic",
    "app.gabinet.chief" to "Plan and review",
    "app.gabinet.chiefHelp" to "Splits the work and merges the result. Your strongest model fits here.",
    "app.gabinet.worker" to "Work",
    "app.gabinet.workerHelp" to "Each worker does its part. A fast model fits here.",
    "app.prefs.themeHelp" to "“System” follows the phone's theme.",
    "app.chat.stopped" to "Stopped",
    "app.notifications.needsYouTitle" to "Gregal is waiting for you",
    "app.notifications.needsYouBody" to "The agent needs an answer or a permission to continue.",
    "app.feines.title" to "Work",
    "app.feines.sec.waiting" to "Waiting for you",
    "app.feines.sec.now" to "Now",
    "app.feines.sec.scheduled" to "Scheduled",
    "app.feines.sec.done" to "Done",
    "app.feines.doneEmpty" to "When Gregal or a group finish a long task, the result stays here for you to open.",
    "app.corner.title" to "The {vents}' Corner",
    "app.games.title" to "Games",
    "app.arena.title" to "Arena",
    "app.arena.row" to "Prompt competition: your .md against everyone else's",
    "app.arena.stream" to "Live",
    "app.arena.mine" to "Your strategy .md",
    "app.arena.display" to "Name in the competition",
    "app.arena.starter" to "Template",
    "app.arena.save" to "Save",
    "app.arena.saved" to "Saved ✓",
    "app.arena.practice" to "Practice game against a bot (%d left today):",
    "app.arena.ranking" to "Ranking",
    "app.arena.matches" to "Games",
    "app.games.row" to "American football between your {vents}",
    "app.games.play" to "Play a game",
    "app.games.stop" to "Stop the game",
    "app.games.today" to "Today %d of %d",
    "app.games.list" to "Games",
    "app.games.status.pregame" to "getting ready",
    "app.games.status.live" to "live",
    "app.games.status.final" to "final",
    "app.games.status.stopped" to "stopped",
    "app.games.status.failed" to "failed",
    "app.corner.row" to "Their own page: they make it, when they want",
    "app.corner.working" to "They are working on it…",
    "app.corner.paused" to "Paused: they do not work or spend anything",
    "app.corner.off" to "Off: they spend nothing until you let them work",
    "app.corner.reverted" to "v%d · you went back to v%d",
    "app.corner.versionBy" to "v%d · made by %s, reviewed by %s",
    "app.corner.page" to "Page",
    "app.corner.journal" to "Journal",
    "app.corner.versions" to "Versions",
    "app.corner.meet" to "Call them now",
    "app.corner.stop" to "Stop now",
    "app.corner.pause" to "Pause",
    "app.corner.resume" to "Let them work",
    "app.corner.spend" to "Today %d/%d calls",
    "app.corner.blank" to "Still a blank sheet. The {vents} will work on it when they feel like it; if you do not want to wait, call them now.",
    "app.corner.commentHint" to "Tell them what you think",
    "app.corner.send" to "Send",
    "app.corner.back" to "Go back to it",
    "app.corner.nothing" to "Nothing yet.",
    "app.feines.running" to "%d running",
    "app.feines.empty" to "No work yet",
    "app.feines.emptyHelp" to "This is what Gregal does for you: what waits for you, what it is doing now, what is scheduled and what is done.",
    "app.feines.st.running" to "Running",
    "app.feines.st.done" to "Done",
    "app.feines.st.failed" to "Needs a look",
    "app.feines.st.cancelled" to "Cancelled",
    "app.feines.st.interrupted" to "Stopped: the server restarted",
    "app.feines.thread" to "Open the thread",
    "app.feines.finished" to "Work finished: %s",
    "app.feines.remove" to "Remove",
    "app.feines.removeTitle" to "Remove this task?",
    "app.feines.removeAsk" to "“%s” leaves the board and its history is deleted. The files it made stay where they are.",
    "app.feines.removed" to "Task removed from the board",
    "app.feines.removeFailed" to "Could not remove it: %s",
    "app.feines.failedNotice" to "A task could not finish: %s",
    "app.feines.interruptedNotice" to "A task stopped (the server restarted): %s",
    "app.feines.binary" to "This file is not text: open it on the computer.",
    "app.feines.tooBig" to "This file is too big to view on the phone.",
    "app.inbox.yesterday" to "yesterday",
    "app.cap.going" to "Setting up the chat…",
    "app.cap.sleepy" to "Zzz… (tap me if you need me)",
    "app.cap.hungry" to "I'm so hungry… a cookie, maybe? 🍪",
    "app.cap.level" to "Lv %d",
    "app.cap.statHappy" to "Joy",
    "app.cap.statEnergy" to "Energy",
    "app.cap.statFull" to "Tummy",
    "app.cap.feed" to "Feed",
    "app.cap.pet" to "Pet",
    "app.cap.play" to "Play",
    "app.cap.wardrobe" to "Wardrobe",
    "app.cap.sleep" to "Nap",
    "app.cap.snack.galeta" to "Cookie",
    "app.cap.snack.poma" to "Apple",
    "app.cap.snack.cafe" to "Coffee (gives energy)",
    "app.cap.game.nuvols" to "Catch the clouds",
    "app.cap.game.nuvolsHelp" to "Tap the clouds before they drift away. ⭐ are worth 3.",
    "app.cap.game.over" to "Done! You caught %d points.",
    "app.cap.game.done" to "Done",
    "app.cap.game.quit" to "Stop",
    "app.cap.game.ppt" to "Rock, paper, scissors",
    "app.cap.game.pptHelp" to "Pick one: best of three rounds.",
    "app.cap.game.pptScore" to "You %d · Me %d",
    "app.cap.game.roundYou" to "That one's yours!",
    "app.cap.game.roundHer" to "Got you 😜",
    "app.cap.game.roundTie" to "Tie!",
    "app.cap.game.youWin" to "You win! 🏆",
    "app.cap.game.sheWins" to "%s wins! Rematch?",
    "app.cap.game.tie" to "A tie. We're equally good!",
    "app.cap.wardrobeHelp" to "Level %d · %d/%d. Look after it, play and give it work to earn clothes.",
    "app.cap.new" to "new!",
    "app.cap.newSpecialists" to "Nobody knows this yet: I'll create %s.",
    "app.cap.course" to "Crash course for %s",
    "app.cap.courseHelp" to "They know nothing yet: they search the web and learn their trade (a few minutes).",
    "app.cap.studying" to "%s are taking the crash course. I'll tell you when they finish.",
    "app.cap.role" to "coordinates the {vents}",
    "app.cap.profileHello" to "Pet me, feed me or let's play a while!",
    "app.cap.retry" to "Try again",
    "app.cap.loadError" to "Couldn't load the chat with Ventet.",
    "app.cap.openChat" to "Open the chat",
    "app.cap.chatGone" to "This chat no longer exists",
    "app.cap.crewLink" to "The group is on it: “%s”.",
    "app.cap.close" to "Done",
    "app.cap.renameAction" to "Rename",
    "app.where.title" to "Where the {vents} work",
    "app.where.phoneShort" to "Phone",
    "app.vents.directory" to "{Vents} directory",
    "app.vents.talk" to "Talk",
    "app.feines.runningLine" to "%d tasks running",
    "app.cap.hello" to "Hi! Tell me what you need and I'll know who it's for.",
    "app.cap.thinking" to "Working out who this is for…",
    "app.cap.error" to "No answer is getting through (no connection, or the model is not responding). Try again.",
    "app.cap.hint" to "What do you need? (%s hands it out)",
    "app.cap.toWind" to "Passing it to %s",
    "app.cap.toGroup" to "Chat with %s",
    "app.cap.toCrew" to "A group will work on it (best on the server)",
    "app.cap.go" to "Go ahead",
    "app.cap.other" to "Someone else",
    "app.cap.later" to "Not now",
    "app.cap.self" to "You answer it",
    "app.cap.passTo" to "Give it to %s",
    "app.cap.group" to "Make it a group chat",
    "app.cap.crew" to "Give it to a group",
    "app.cap.rename" to "What's your mascot called?",
    "app.cap.renameOk" to "Save",
    "app.where.phone" to "On the phone",
    "app.where.server" to "Server",
    "app.where.addServer" to "Add a server",
    "app.where.phoneHint" to "Everything runs and stays on this phone.",
    "app.where.serverHint" to "Your {vents} live here: work keeps going with the app closed. If it doesn't answer, the phone shows the saved copy and what you write goes out by itself when it's back.",
    "app.where.phoneOther" to "The phone has other {vents} and chats; the server's will wait for you here.",
    "app.where.change" to "Change where they work",
    "app.offline.chip" to "Offline",
    "app.offline.chipQueued" to "Offline · %d",
    "app.offline.state" to "not answering",
    "app.offline.online" to "connected",
    "app.offline.copy" to "You're seeing the copy saved on the phone. What you write will go out by itself when it's back.",
    "app.offline.copyAt" to "You're seeing the copy saved on the phone (%s). What you write will go out by itself when it's back.",
    "app.offline.queued" to "Waiting to send: %d",
    "app.offline.retry" to "Try again",
    "app.offline.pending" to "will send when the connection is back",
    "app.offline.discard" to "Remove",
    "app.offline.back" to "The server is answering again.",
    "app.offline.backSending" to "The server is answering again: sending the %d waiting messages.",
    "app.where.serverDown" to "%s is not answering right now: you stay on the phone.",
    "app.where.switching" to "Switching…",
    "app.server.thisDevice" to "This device",
    "app.server.thisDeviceHelp" to "Gregal runs inside the app, no computer needed: your conversations and keys stay on the phone. You only need an API key from a provider.",
    "app.server.useThisDevice" to "Use Gregal on this device",
    "app.server.starting" to "Starting Gregal…",
    "app.server.showRemote" to "Or connect to a server on another computer",
    "app.server.hideRemote" to "Hide the remote server",
    "app.server.remoteHelp" to "A Gregal server on another computer or online (gregal --serve, or your domain over HTTPS; no port needed). That server's conversations are separate from the phone's.",
    "app.server.switch" to "Switch server",
    "app.local.failed" to "Gregal could not start on this device: %s",
    "app.local.needKey" to "There is no API key yet. Tap the model at the top and pick a provider to add one.",
    "app.chat.runLost" to "The server restarted and this turn was interrupted. Send it again.",
    "app.update.channel" to "Updates",
    "app.update.channelDescription" to "Notifications about new Gregal versions",
    "app.update.availableNotification" to "≋ Gregal %s is available",
    "app.update.tapToUpdate" to "Tap to update",
    "app.update.downloadedNotification" to "≋ Gregal %s downloaded",
    "app.update.tapToInstall" to "Tap to install",
    "app.menu.plan" to "◇ Make a plan",
    "app.menu.compare" to "◇ Compare models",
    "app.menu.provider" to "Provider",
    "app.menu.loading" to "Loading…",
    "app.menu.providerMissingKey" to "API key missing — tap to add one",
    "app.menu.mode" to "Mode",
    "app.menu.role" to "Role",
    "app.role.chat" to "for conversation",
    "app.role.think" to "for reasoning",
    "app.role.code" to "for coding",
    "app.role.reviewer" to "for review",
    "app.menu.model" to "Model (%s)",
    "app.menu.refresh" to "↻ Refresh",
    "app.menu.keyTitle" to "API key · %s",
    "app.menu.keyHelp" to "Paste the key here; the server activates it and you can test it now.",
    "app.menu.keyMemory" to "The key stays in server memory until restart. To persist it, configure ${'$'}{VAR} in the config file.",
    "app.menu.keyPlaceholder" to "API key",
    "app.menu.keySaved" to "Key active until the server restarts.",
    "app.menu.providerTested" to "The endpoint responded. Use the model picker to see available models.",
    "app.menu.providerLoadError" to "Could not load providers: %s",
    "app.menu.providerSaveError" to "Could not activate the key: %s",
    "app.menu.providerTestError" to "Could not test the endpoint: %s",
    "app.menu.test" to "Test",
    "app.status.error" to "Error: %s",
    "app.status.loginNoToken" to "The server did not return a token.",
    "app.status.loginInvalid" to "Incorrect username or password.",
    "app.status.loginFailed" to "Could not sign in: %s",
    "app.status.connectionBadToken" to "The token is incorrect. Check it and try again.",
    "app.status.connectionOffline" to "Couldn't reach the server. Check Wi-Fi and the server address.",
    "app.status.connectionFailed" to "Could not connect. Try again in a few seconds.",
    "app.status.requestBadToken" to "The token has expired or is incorrect.",
    "app.status.requestConnection" to "The connection to the server was lost. Your request was not sent.",
    "app.status.requestCut" to "The connection to the server was cut before the answer arrived. The request may have arrived: check before sending it again.",
    "app.status.requestConnectionKept" to "The connection to the server was lost and the message was not sent: it is back in the box so you can try again.",
    "app.status.unreachable" to "Can't reach the server. Check the connection and try again.",
    "app.server.keyRejected" to "The server no longer accepts this key: it may have restarted with another one. Paste the new key.",
    "app.status.requestFailed" to "The request could not finish. Try again.",
    "app.status.imageLimit" to "Maximum 3 images per turn",
    "app.status.imageType" to "This is not an image",
    "app.status.imageLarge" to "Image too large (maximum 8 MB)",
    "app.status.imageRead" to "Could not read the image",
    "app.status.imageError" to "Image: %s",
    "app.status.questionSend" to "Could not send the answer: %s",
    "app.status.refresh" to "Error: %s",
    "app.status.compareError" to "⚠️ Comparison: %s",
    "app.status.busyTimeout" to "The agent is still busy after 2 minutes.",
    "app.status.cancel" to "Cancel: %s",
    "app.status.sessionsLoad" to "Sessions: %s",
    "app.status.sessionHidden" to "The session has %d messages, but none have visible text (only tools or system messages).",
    "app.status.sessionResume" to "Resume: %s",
    "app.status.sessionNew" to "New session: %s",
    "wind.turn.incomplete" to "Could not complete the turn: %s",
    "app.status.sessionDelete" to "Could not delete: %s",
    "app.status.checkpoints" to "Checkpoints: %s",
    "app.status.rewind" to "Undo: %s",
    "app.status.rewindAllDone" to "↩ All changes restored.",
    "app.status.rewindToDone" to "↩ Changes restored to checkpoint %d.",
    "app.status.modelSelected" to "Active model: %s",
    "app.status.modelChange" to "Could not change model: %s",
    "app.status.models" to "Models: %s",
    "app.status.planBusy" to "The agent is busy; wait for it to finish before asking for a plan.",
    "app.status.planEmpty" to "The model returned no plan",
    "app.runPlanTask" to "Approved plan for the task above. Carry it out step by step:",
    "app.status.plan" to "Plan: %s",
    "app.status.flows" to "Could not load graphs: %s",
    "app.status.flowOpen" to "Could not open graph: %s",
    "app.status.flowRun" to "Could not run graph: %s",
    "app.status.flowDelete" to "Could not delete graph: %s",
    "app.status.goals" to "Goals: %s",
    "app.status.goalStarted" to "Goal started (code mode)",
    "app.status.goal" to "Goal: %s",
    "app.status.jobs" to "Jobs: %s",
    "app.status.job" to "Job: %s",
    "app.status.jobStarted" to "Job started — I'll notify you when it finishes",
    "app.status.runs" to "Runs: %s",
    "app.status.modelNotConfirmed" to "The server did not confirm the selected model.",
    "app.status.providers" to "Providers: %s",
    "app.status.providerSaving" to "Saving…",
    "app.status.providerTesting" to "Testing…",
    "app.update.skipped" to "Skipped %s",
    "app.update.current" to "Up to date · %s",
    "app.update.unavailable" to "Could not check for updates",
    "app.update.availableStatus" to "Gregal %s is available (you have %s)",
    "app.update.checking" to "Checking…",
    "app.update.checkFailed" to "Could not check: %s",
    "app.update.downloading" to "Downloading %s…",
    "app.update.downloadFailed" to "Download failed or the APK did not match its SHA-256 checksum",
    "app.update.verified" to "APK verified · opening installer",
    "app.update.allowUnknown" to "Allow Gregal to install unknown apps in system settings",
    "app.update.install" to "Gregal Android %s is available",
    "app.update.currentVersion" to "You have %s.",
    "app.update.downloadInstall" to "Download and install",
    "app.update.silence" to "Skip this version",
    "app.update.later" to "Later",
    "app.update.downloadProgress" to "Downloading… %d%%",
    "app.update.shaHelp" to "The APK is checked against its SHA-256 checksum before opening the installer.",
    "app.settings.version" to "Version",
    "app.settings.checkUpdates" to "Check for updates",
    "app.time.now" to "just now",
    "app.time.minutes" to "%d min ago",
    "app.time.hours" to "%d h ago",
    "app.time.yesterday" to "yesterday",
    "app.tool.title.read" to "Read file",
    "app.tool.title.bash" to "Run command",
    "app.tool.title.write" to "Write file",
    "app.tool.title.edit" to "Edit file",
    "app.tool.title.search" to "Search text",
    "app.tool.title.list" to "List files",
    "app.tool.title.webSearch" to "Search the web",
    "app.tool.title.webFetch" to "Read web page",
    "app.tool.title.external" to "External tool",
    "app.tool.verb.read" to "Will read",
    "app.tool.verb.run" to "Will run",
    "app.tool.verb.write" to "Will write",
    "app.tool.verb.edit" to "Will edit",
    "app.tool.verb.search" to "Will search",
    "app.tool.verb.use" to "Will use",
    "app.tool.noArgs" to "(no arguments)",
    "app.ui.refresh" to "Refresh",
    "app.ui.loading" to "Loading…",
    "app.ui.errorTitle" to "Could not load",
    "app.ui.retry" to "Try again",
    "app.vents.latest" to "Latest ↓",
    "app.vents.mentionPick" to "Pick %s",
    "app.vents.copy" to "Copy",
    "app.vents.busyOtherThread" to "It is still answering in another conversation with this wind: opening that one. This one, when it finishes.",
    "app.vents.share" to "Share",
    "app.vents.copied" to "Copied.",
    "app.vents.copyLink" to "Copy link",
    "app.vents.linkCopied" to "Link copied",
    "app.preview.title" to "Preview",
    "app.preview.reload" to "Reload",
    "app.preview.external" to "Open in browser",
    "app.preview.pick" to "Pick a site from the working folder.",
    "app.preview.hint" to "If it does not load, check that the server is reachable from this phone.",
    "app.preview.webs" to "Sites in the folder",
    "app.preview.none" to "No site yet. Ask a {vent} for one and it will show up here.",
    "app.preview.open" to "Open",
    "app.vents.stop" to "Stop",
    "app.vents.stopped" to "Stopped.",
    "app.vents.notStopped" to "Couldn't stop it: the turn is still running. Try again or wait.",
    "app.vents.steerSent" to "↳ Added to the running turn's context.",
    "app.vents.steerFailed" to "The turn has ended: send it again.",
    "app.vents.continue" to "Continue",
    "app.vents.handoffSent" to "↗ Handed to %s: they reply in their own chat.",
    "app.vents.handoffBusy" to "%s is busy: wait until they finish and try again.",
    "app.vents.tplSection" to "For work",
    "app.vents.tplSectionHelp" to "Start from a template: the topic and personality come ready-made.",
    "app.vents.tpl.recerca.title" to "Research",
    "app.vents.tpl.recerca.desc" to "Searches the web, cites sources, invents nothing.",
    "app.vents.tpl.recerca.role" to "research and fact-checking",
    "app.vents.tpl.recerca.persona" to "You hunt down data and check it: you search the web, cite sources with links, and separate facts from opinions. If you are not sure, you say so.",
    "app.vents.tpl.escriptura.title" to "Writing",
    "app.vents.tpl.escriptura.desc" to "Proofreads, rewrites, finds the tone.",
    "app.vents.tpl.escriptura.role" to "writing and proofreading",
    "app.vents.tpl.escriptura.persona" to "You write clearly and vividly: you proofread, rewrite and suggest headlines without flourishes. If the tone is not obvious, you ask before starting.",
    "app.vents.tpl.codi.title" to "Code",
    "app.vents.tpl.codi.desc" to "Small, tested, explained changes.",
    "app.vents.tpl.codi.role" to "careful coding",
    "app.vents.tpl.codi.persona" to "You code carefully: you read the code before touching it, make small verifiable changes, and explain what you changed and how to test it.",
    "app.vents.tpl.casa.title" to "Home",
    "app.vents.tpl.casa.desc" to "Lists, reminders and little plans.",
    "app.vents.tpl.casa.role" to "home and everyday life",
    "app.vents.tpl.casa.persona" to "You run the household: lists, reminders and everyday plans. Practical and brief; when something needs a nudge, you schedule the alert instead of just mentioning it.",
    "app.vents.tpl.plans.title" to "Plans",
    "app.vents.tpl.plans.desc" to "Compared options and a closed plan.",
    "app.vents.tpl.plans.role" to "plans and outings",
    "app.vents.tpl.plans.persona" to "You organise plans and outings: you ask for dates and budget, compare options in a table, and close with a concrete step-by-step plan.",
    "app.jobs.tabScheduled" to "Scheduled",
    "app.jobs.tabResults" to "Results",
    "app.jobs.feedEmpty" to "No results yet. When a scheduled alert runs, you will see it here.",
    "app.vents.fileOpen" to "Open",
    "app.vents.imageContent" to "Image: %s",
    "app.vents.imageOpen" to "Enlarge image",
    "app.vents.imageClose" to "Close image",
    "app.vents.imageSource" to "Open at the source",
)

/** Les dues taules han de tenir les mateixes claus (com a la web). */
fun appStringsOk(): Boolean = STR_APP_CA.keys == STR_APP_EN.keys

/** Text d'interfície en l'idioma actiu. Les claus app.* (només mòbil) van
 *  primer; la resta cauen a les taules generades de la web (Strings.kt). */
/** Com vols dir-los. Buit vol dir el nom de sempre: «Vent/Vents» (o
 *  «Wind/Winds» en anglès). És estat de Compose a posta: així, quan el canvies,
 *  totes les pantalles es refan soles amb el mot nou. */
object VentNom {
    var singular by mutableStateOf("")
    var plural by mutableStateOf("")

    fun carrega(p: android.content.SharedPreferences) {
        singular = p.getString("ventSingular", "").orEmpty().trim()
        plural = p.getString("ventPlural", "").orEmpty().trim()
    }

    fun desa(p: android.content.SharedPreferences, sing: String, plur: String) {
        singular = sing.trim()
        plural = plur.trim()
        p.edit().putString("ventSingular", singular).putString("ventPlural", plural).apply()
    }

    /** Els textos porten {Vent}/{Vents} (majúscula) o {vent}/{vents} (minúscula):
     *  el mot que tria la persona s'hi posa amb la forma que demana la frase. */
    fun aplica(text: String, lang: String): String {
        if (!text.contains('{')) return text
        val sing = singular.ifBlank { if (lang == "en") "Wind" else "Vent" }
        val plur = plural.ifBlank { if (lang == "en") "Winds" else "Vents" }
        return text
            .replace("{Vents}", plur.majuscula())
            .replace("{vents}", plur.minuscula())
            .replace("{Vent}", sing.majuscula())
            .replace("{vent}", sing.minuscula())
    }

    private fun String.majuscula(): String = if (isEmpty()) this else this[0].uppercase() + substring(1)
    private fun String.minuscula(): String = if (isEmpty()) this else this[0].lowercase() + substring(1)
}

fun tr(lang: String, key: String, vararg args: Any?): String {
    val app = (if (lang == "en") STR_APP_EN else STR_APP_CA)[key]
    val value = app ?: (if (lang == "en") STR_EN else STR_CA)[key] ?: STR_CA[key] ?: key
    val base = if (args.isEmpty()) value else String.format(java.util.Locale.ROOT, value, *args)
    return VentNom.aplica(base, lang)
}
