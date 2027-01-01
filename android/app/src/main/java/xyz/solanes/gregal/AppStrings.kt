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
    "app.autonomous.what" to "Gregal pot completar tots els passos habituals de la feina i explicar-te les decisions que hagi pres.",
    "app.autonomous.still" to "Et demanarà permís per instal·lar programari al sistema, descartar canvis, actuar sobre un compte connectat o fer pública una web per primer cop. També respectarà les teves regles.",
    "app.autonomous.cost" to "Pot fer moltes crides al model. L’aturaràs quan vulguis amb «Atura», sempre a la vista.",
    "app.autonomous.on" to "Que treballi sol",
    "app.autonomous.off" to "Desactiva",
    "app.autonomous.working" to "Treballa de manera autònoma",
    "app.autonomous.ready" to "Autonomia activa amb confirmacions puntuals",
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
    "prefs.ventsNameReset" to "Restableix",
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
    "app.vents.menu.threads" to "Altres converses",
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
    "act.help" to "El que els teus {vents} faran sols. Toca'n un per fer-lo ara, pausar-lo o treure'l.",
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
    "app.computer.name" to "L’ordinador de Gregal",
    "saved.help" to "El que els {vents} han fet per a tu",
    "saved.emptyAll" to "Encara no hi ha res desat. Quan un {vent} et faci un document, una web o un gràfic, sortirà aquí.",
    "saved.emptyWind" to "Aquest {vent} encara no t'ha fet cap document, web ni gràfic.",
    "saved.f.made" to "Feina feta",
    "saved.kind.doc" to "Documents",
    "saved.kind.web" to "Webs",
    "saved.kind.chart" to "Gràfics",
    "saved.kind.image" to "Imatges",
    "saved.kind.card" to "Fitxes",
    "saved.kind.received" to "Rebut",
    "saved.kind.link" to "Fonts",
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
    "app.vents.saved" to "Fet",
    "shelf.empty" to "Aquest {vent} encara no ha fet res que puguis obrir. Quan et faci un document, una web o un fitxer, el trobaràs aquí.",
    "shelf.share" to "Comparteix",
    "shelf.loadError" to "No s'ha pogut carregar el prestatge: %1\$s",
    "nav.notes" to "Notes",
    "notes.quick" to "Apunta ràpid…",
    "notes.shortcut" to "Nota ràpida",
    "notes.shortcutLong" to "Escriu una nota ràpida",
    "notes.remind" to "Avisa’m de les tasques amb data (a l’hora, o a les 9:00)",
    "notes.noted" to "Apuntat ✓",
    "notes.done" to "Fet ✓",
    "notes.meeting" to "Reunió",
    "notes.agenda" to "Agenda",
    "notes.agenda.overdue" to "Vençudes",
    "notes.agenda.today" to "Avui",
    "notes.agenda.week" to "Aquesta setmana",
    "notes.agenda.later" to "Més endavant",
    "notes.title" to "Notes",
    "notes.help" to "El teu quadern, compartit amb els {vents}. Pots posar-hi #etiquetes, [[enllaços]] i tasques.",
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
    "app.think.customize" to "Nivells de la bombeta",
    "app.think.cycleHint" to "Tria els nivells que vols recórrer amb cada toc per a aquest model. Sempre podràs tornar a «Per defecte».",
    "app.think.save" to "Desa",
    "app.think.cancel" to "Cancel·la",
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
    "app.chat.openSiteError" to "No s’ha pogut obrir la web. Comprova el compte i torna-ho a provar des de Webs.",
    "app.work.waited" to "%s esperant resposta",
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
    "app.perm.tiny.readonly" to "Lectura",
    "app.perm.tiny.ask" to "Demana",
    "app.perm.tiny.edits" to "Edita",
    "app.perm.tiny.full" to "Autònom",
    "app.chat.contextUsed" to "Context fet servir: %d%%",
    "app.perm.readonlyHelp" to "Llegeix el projecte i respon; no canvia cap fitxer ni executa res",
    "app.perm.ask" to "Demana abans de canviar",
    "app.perm.askHelp" to "Pregunta abans de cada edició i de cada ordre que canviï res",
    "app.perm.edits" to "Edicions automàtiques",
    "app.perm.editsHelp" to "Edita dins del projecte sense aprovació manual; les altres accions poden requerir aprovació",
    "app.perm.full" to "Autonomia total",
    "app.perm.fullHelp" to "Fa la feina habitual i et demana permís per a accions sensibles. Es mantenen els bloquejos.",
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
    "app.nav.sectionCode" to "Converses de codi",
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
    "app.codi.home" to "Portada de Codi",
    "app.codi.chats" to "Xats del projecte",
    "app.codi.noChats" to "Encara no hi ha xats en aquest projecte.",
    "app.codi.openProject" to "Obre els projectes i els xats de Codi",
    "app.codi.homeHelp" to "Projectes i xats recents",
    "app.codi.allChats" to "Tots els xats",
    "app.codi.allChatsHelp" to "Cerca i canvia de projecte",
    "app.codi.otherProjects" to "Altres projectes",
    "app.codi.thisChat" to "Aquesta conversa",
    "app.codi.loadingChats" to "Carregant els xats…",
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
    "app.chat.clear" to "Esborra el text",
    "app.chat.fullscreenTitle" to "Escriu el missatge",
    "app.chat.expand" to "Amplia el camp de text",
    "app.chat.collapse" to "Tanca l’editor gran",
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
    "app.drawer.new" to "Nova conversa",
    "app.drawer.more" to "Més",
    "app.drawer.persistentHelp" to "Feina llarga al servidor, per rondes, fins que estigui feta",
    "app.drawer.autonomousHelp" to "Fa la feina que té pendent sense esperar que li escriguis",
    "app.card.kind.recipe" to "Recepta",
    "app.card.kind.plan" to "Pla",
    "app.card.kind.compare" to "Comparació",
    "app.card.kind.facts" to "Xifres",
    "app.card.kind.mail" to "Correu",
    "app.card.kind.message" to "Missatge",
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
    "app.jobs.newTitle" to "Nova tasca",
    "app.jobs.editTitle" to "Edita la tasca",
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
    "app.jobs.bg.battery" to "Si algun dia no arriba una tasca, treu les restriccions de bateria a Gregal.",
    "app.jobs.bg.batteryBtn" to "Bateria",
    "app.flow.back" to "Torna",
    "app.flow.none" to "Encara no hi ha cap graf",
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
    "app.feines.st.waiting" to "Espera una decisió",
    "app.feines.sec.paused" to "En pausa",
    "app.feines.st.blocked" to "Et necessita",
    "app.feines.st.stuck" to "En pausa per repetició",
    "app.feines.st.budget" to "Límit de feina assolit",
    "app.feines.st.done" to "Feta",
    "app.feines.st.failed" to "Cal revisar-la",
    "app.feines.st.cancelled" to "Cancel·lada",
    "app.feines.st.interrupted" to "Aturada: el servidor es va reiniciar",
    "app.feines.thread" to "Obre el fil",
    "app.feines.finished" to "Feina acabada: %s",
    "app.encarrec.remove" to "Elimina",
    "app.encarrec.removeTitle" to "Eliminar aquest encàrrec?",
    "app.encarrec.removeAsk" to "«%s» s'elimina per sempre i ja no es podrà reprendre. La conversa i els fitxers que ha fet es queden on són.",
    "app.encarrec.removeFailed" to "No s'ha pogut eliminar: %s",
    "app.feines.remove" to "Treu",
    "app.feines.removeTitle" to "Treure aquesta feina?",
    "app.feines.removeAsk" to "«%s» surt del tauler i se n'esborra l'historial. Els fitxers que ha fet es queden on són.",
    "app.feines.removed" to "Feina treta del tauler",
    "app.feines.removeFailed" to "No s'ha pogut treure: %s",
    "app.feines.failedNotice" to "Una feina no s'ha pogut acabar: %s",
    "app.feines.stoppedNotice" to "S’ha aturat la feina «%s»",
    "app.feines.pausedNotice" to "La feina «%s» necessita la teva atenció",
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
    "app.offline.pending" to "Pendent d’enviament",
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
    "app.menu.provider" to "Proveïdor",
    "app.menu.loading" to "carregant…",
    "app.menu.providerMissingKey" to "falta clau API — toca per posar-la",
    "app.menu.mode" to "Mode",
    "app.menu.role" to "Rol",
    "app.menu.model" to "Model (%s)",
    "app.menu.refresh" to "Actualitza",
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
    "app.update.verified" to "Actualització verificada i a punt per instal·lar",
    "app.update.allowUnknown" to "Cal permetre «instal·lar apps desconegudes» per a Gregal",
    "app.update.install" to "Gregal Android %s ja hi és",
    "app.update.currentVersion" to "Tens la %s.",
    "app.update.downloadInstall" to "Instal·la l’actualització",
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
