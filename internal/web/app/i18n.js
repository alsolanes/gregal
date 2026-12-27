// Idioma de la interfície.
//
// El codi i els comentaris continuen sent en català —això no es toca— però
// el que es llegeix a la pantalla no ha d'obligar ningú a saber-lo.
//
// Les claus són curtes i estables (`nav.changes`), no la frase catalana:
// si la clau fos la frase, corregir una coma en català trencaria l'anglès.
// identitat.test.js comprova que els dos diccionaris tenen exactament les
// mateixes claus, que és l'única manera que això no es quedi a mitges.

export const IDIOMES = [['ca', 'Català'], ['en', 'English']];

import { CA } from './i18n-ca.js';
import { EN } from './i18n-en.js';

// Winds: desktop work desk, conversations and profile forms.
Object.assign(CA, {
  "winds.aSmallCrewByYourSide": "Uns quants vents, al teu costat",
  "winds.makeRoomForYourIdeas": "Fem lloc a les teves idees.",
  "winds.youSetTheCourseYourWindsHelpYou": "Tu poses el rumb. Els teus vents t’ajuden a fer camí.",
  "winds.new": "＋ Nou",
  "winds.createAWind": "Crea un vent",
  "winds.aFaceAndVoiceOfTheirOwn": "Una cara i una veu pròpies",
  "winds.newConversation": "Nova conversa",
  "winds.withOneWindOrAGroup": "Amb un vent o amb uns quants",
  "winds.windsWorkspace": "Espai de treball dels vents",
  "winds.aTaskToMoveThingsForward": "Un encàrrec per avançar",
  "winds.whatWouldYouLikeUsToDo": "Què t’agradaria que féssim?",
  "winds.whatWouldYouLikeToAchieve": "Què vols aconseguir?",
  "winds.aWebsiteResearchWithSourcesThatCodeChange": "Una web, una cerca amb fonts, aquell canvi de codi que tens pendent…",
  "winds.typeOfWork": "Tipus de feina",
  "winds.createOrModify": "Crear o modificar",
  "winds.researchReadOnly": "Investigar · només lectura",
  "winds.takingCareOfIt": "Se n’encarrega",
  "winds.aSecondPairOfEyes": "Una segona mirada",
  "winds.noReview": "Sense revisió",
  "winds.withProjectTools": "Amb eines del projecte",
  "winds.letSGo": "Som-hi ↗",
  "winds.withToolsEnabledYourWindCanReadSearch": "Amb eines, el vent pot llegir, cercar i editar segons els permisos del projecte. Mantén Gregal obert mentre treballen.",
  "winds.keepTheLittleThingsOnTrack": "Les petites coses, al dia",
  "winds.neverMissAThing": "Que no se’t passi.",
  "winds.scheduleRecurringResearchAndSummariesCheckTheirHistory": "Programa cerques i resums recurrents. Consulta’n l’historial i reprèn el fil quan vulguis.",
  "winds.setUpARoutine": "Prepara una rutina ↗",
  "winds.routinesCurrentlySupportReadingAndResearchTheService": "Les rutines actuals són de lectura i cerca. El servei ha d’estar actiu perquè s’executin.",
  "winds.currentTask": "Encàrrec actual",
  "winds.startShortcut": "Ctrl/⌘ + Retorn",
  "winds.attachDocument": "📎 Adjunta un document",
  "winds.attachedDoc": "Document adjunt: {name} → {path} (llegeix-lo amb pdf_read o office_read; si l’has de canviar, fes-ho amb pdf_edit o office_edit).",
  "winds.gettingToWork": "Ens hi posem",
  "winds.stop": "Atura",
  "winds.followTheWork": "El fil de la feina",
  "winds.thereSTimeToTalkToo": "També hi ha temps per parlar",
  "winds.yourCornerWithTheWinds": "El teu racó amb els vents",
  "winds.conversationsMemoriesAndGroups": "Converses, records i rotllanes.",
  "winds.windsAndConversations": "Vents i converses",
  "winds.yourWinds": "Els teus vents",
  "winds.conversations": "Converses",
  "winds.refreshTheList": "Actualitza la llista",
  "winds.weReHere": "Som aquí.",
  "winds.chooseAWindToThinkOutLoudPick": "Tria un vent per pensar en veu alta, reprendre una conversa o compartir una idea abans de posar fil a l’agulla.",
  "winds.participantProfiles": "Perfils dels participants",
  "winds.messages": "Missatges",
  "winds.messageYourWinds": "Missatge als vents",
  "winds.whatSOnYourMind": "Què tens al cap?",
  "winds.send": "Envia",
  "winds.enterToSendShiftEnterForANew": "Retorn per enviar · Majúscules + Retorn per fer un salt de línia",
  "winds.windProfile": "Perfil del vent",
  "winds.byYourSide": "Al teu costat",
  "winds.waiting": "En espera",
  "winds.preparingTheWay": "Preparant el camí",
  "winds.inProgress": "En marxa",
  "winds.workCompleted": "Feina enllestida",
  "winds.taskCompleted": "Encàrrec acabat",
  "winds.somethingNeedsAttention": "Cal revisar un entrebanc",
  "winds.taskStopped": "Encàrrec aturat",
  "winds.chooseAWindForThisTask": "Tria un vent per a l’encàrrec.",
  "winds.chooseADifferentWindToReviewTheWork": "Tria un altre vent per revisar la feina.",
  "winds.aHelpingHandForYourDay": "Una mà per al teu dia a dia",
  "winds.giveThemATask": "Encarrega-li una cosa ↗",
  "winds.yourCrewStartsWithOneWindCreateOne": "Tot comença amb un vent. Crea’l des de «Nou» i ja li podràs confiar el primer encàrrec.",
  "winds.workshopDemoNoRealTaskIsRunning": "Demostració del taller; no s’està executant cap encàrrec real.",
  "winds.theResultWillAppearHereWhenThisStep": "El resultat apareixerà aquí quan acabi aquest pas.",
  "winds.openTheResult": "Obre el resultat ↗",
  "winds.resultFileUnavailable": "No s’ha pogut obrir el fitxer del resultat.",
  "winds.taskOptions": "Opcions de l’encàrrec",
  "winds.filesSavedIn": "Els fitxers es desen a {path}.",
  "winds.automatic": "Automàtic",
  "winds.readyToHelp": "Explica què vols. Els vents es reparteixen la feina i treballen al projecte obert.",
  "winds.starterCrew": "Els teus vents es preparen amb el primer encàrrec. Escriu què vols fer i prem Som-hi.",
  "winds.openWebsite": "Obre la web ↗",
  "winds.toolFinished": "fet",
  "winds.readingFiles": "Llegint fitxers",
  "winds.searchingFiles": "Cercant fitxers",
  "winds.writingFiles": "Escrivint fitxers",
  "winds.checkingProject": "Comprovant el projecte",
  "winds.searchingSources": "Cercant fonts",
  "winds.readingSources": "Llegint fonts",
  "winds.reviewingAction": "Revisant una acció",
  "winds.theWorkEngineIsNotReadyYetTry": "El motor de treball encara no està preparat. Torna-ho a provar d’aquí a un moment.",
  "winds.readingYourWindsContext": "Recuperant el context dels vents…",
  "winds.weCouldNotReadTheWindSContext": "No hem pogut recuperar el context del vent. Torna-ho a provar.",
  "winds.weCouldNotVerifyTheWindSProfile": "No hem pogut verificar el perfil del vent.",
  "winds.weCouldNotStartTheTask": "No hem pogut iniciar l’encàrrec.",
  "winds.aWebsite": "Una web",
  "winds.createAWarmAccessibleWebsiteForACaf": "Crea una web per a una cafeteria: càlida, accessible i que funcioni bé al mòbil. Prepara els fitxers al projecte i comprova el resultat.",
  "winds.research": "Una cerca",
  "winds.researchThisTopicUsingReliableSourcesCompareThe": "Investiga aquest tema amb fonts contrastades, compara les opcions i explica què recomanes: ",
  "winds.aCodeChange": "Un canvi de codi",
  "winds.reviewTheProjectAndImplementThisChangeWith": "Revisa el projecte i implementa aquest canvi amb les comprovacions necessàries: ",
  "winds.aTaskIsAlreadyRunningInTheWorkshop": "Ja hi ha un encàrrec en marxa al taller. Espera que acabi o atura’l.",
  "winds.describeWhatYouWouldLikeToAchieve": "Explica què vols aconseguir.",
  "winds.youDoNotHaveAnyWindsYetCreate": "Els teus vents es preparen amb el primer encàrrec.",
  "winds.oneWind": "Un vent",
  "winds.newConversationsWillAppearHere": "Les noves converses apareixeran aquí.",
  "winds.oneToOneConversation": "Conversa individual",
  "winds.profileOf": "Perfil de {name}",
  "winds.editTheGroupAndItsMembers": "Edita el grup i els membres",
  "winds.loadingYourWinds": "Carregant els teus vents…",
  "winds.weCouldNotLoadYourWindsTryRefresh": "No hem pogut carregar els vents. Torna-ho a provar amb «Actualitza la llista».",
  "winds.yourConversationStartsHereWhatWouldYouLike": "Aquí comença la conversa. Què us voleu explicar?",
  "winds.you": "Tu",
  "winds.wind": "Vent",
  "winds.waitingForAReply": "Esperant la resposta…",
  "winds.loadingTheConversation": "Carregant la conversa…",
  "winds.weCouldNotReadTheConversationOpenIt": "No hem pogut llegir la conversa. Torna-la a obrir per reintentar-ho.",
  "winds.yourMessageWasSentButWeCouldNot": "El missatge s’ha enviat, però no hem pogut actualitzar la conversa. Torna-la a obrir.",
  "winds.weCouldNotSendYourMessageYourDraft": "No hem pogut enviar el missatge. El text continua aquí; torna-ho a provar.",
  "winds.loadingTheProfile": "Carregant el perfil…",
  "winds.hasNews": "Té una novetat per explicar-te",
  "winds.waitingForYou": "T'espera",
  "winds.weCouldNotReadTheProfileNoMemories": "No hem pogut llegir el perfil. No s’ha canviat cap record.",
  "winds.tryAgain": "Torna-ho a provar",
  "winds.closeProfile": "Tanca el perfil",
  "winds.aGregalWind": "Vent de Gregal",
  "winds.editCharacter": "Edita el caràcter",
  "winds.character": "Caràcter",
  "winds.youHaveNotDefinedACharacterYet": "Encara no has definit cap caràcter propi.",
  "winds.whatWouldYouLikeThemToKnow": "Què vols que sàpiga?",
  "winds.thisWindSSavedKnowledgeSavingReplacesThe": "Coneixement desat d’aquest vent. Desar substitueix tot aquest text; deixar-lo buit l’esborra.",
  "winds.windKnowledge": "Coneixement del vent",
  "winds.youHaveNotSavedAnyKnowledgeYet": "Encara no hi has desat cap coneixement.",
  "winds.saveKnowledge": "Desa el coneixement",
  "winds.personalMemories": "Records personals",
  "winds.personalMemorySharedWithThisWindExactlyAs": "Memòria personal compartida amb el vent, tal com està desada. Només de lectura.",
  "winds.thereAreNoSavedPersonalMemoriesYet": "Encara no hi ha records personals desats.",
  "winds.savingKnowledge": "Desant el coneixement…",
  "winds.knowledgeSaved": "Coneixement desat.",
  "winds.theTextWasSavedButWeCouldNot": "S’ha desat el text, però no hem pogut tornar a llegir el perfil. Reobre’l per comprovar-lo.",
  "winds.weCouldNotSaveTheKnowledgeYourText": "No hem pogut desar el coneixement. Conservem el text perquè ho puguis tornar a provar.",
  "winds.whichWindWillJoinYou": "Quin vent et farà companyia?",
  "collective.title": "Com vols dir als teus ajudants?",
  "collective.help": "No és el nom de cadascun, sinó el de tots plegats. L'app els anomenarà així i els noms que et proposi per a cada ajudant nou hi encaixaran.",
  "collective.other": "Un altre nom",
  "collective.otherHint": "Pirates, bruixes, gnoms… el que vulguis",
  "collective.plural": "Molts (p. ex. pirates)",
  "collective.singular": "Un (p. ex. pirata)",
  "collective.ok": "Endavant",
  "collective.laterButton": "Ara no",
  "collective.later": "Cap problema. Ho pots canviar quan vulguis a Configuració → Aparença → «Com es diuen els ajudants».",
  "collective.failed": "No s'ha pogut desar. Torna-ho a provar.",
  "collective.prefs": "Com es diuen els ajudants",
  "collective.prefsHelp": "En lloc de «vents»: fullets, minairons, el que vulguis. Els noms que es proposen per a cada ajudant nou s'hi adapten. Buit vol dir «vents».",
  "collective.save": "Desa",
  "collective.reset": "Torna a «vents»",
  "winds.chooseACharacterToGetStarted": "Tria un personatge per començar",
  "winds.cancel": "Cancel·la",
  "winds.createACustomWind": "Crea un vent personalitzat",
  "winds.chooseAFriendlyFaceAndMakeItYours": "Tria una cara amiga i fes-la teva: podràs canviar-ne el nom, el caràcter i tots els detalls.",
  "winds.saving": "Desant…",
  "winds.yourChangesWereSentButWeCouldNot": "Els canvis s’han enviat, però no hem pogut comprovar-los. Actualitza la llista abans de tornar-ho a provar.",
  "winds.weCouldNotSaveYourChangesCheckYour": "No hem pogut desar els canvis. Revisa la connexió i torna-ho a provar.",
  "winds.aNewWind": "Un vent nou",
  "winds.saveChanges": "Desa els canvis",
  "winds.createWind": "Crea el vent",
  "winds.giveYourWindAName": "Posa un nom al vent.",
  "winds.characterUpdated": "Caràcter actualitzat.",
  "winds.name": "Nom",
  "winds.howCanTheyHelpYou": "En què et pot ajudar?",
  "winds.researchWebsitesCodeReviews": "Cerques, webs, codi, revisió…",
  "winds.characterAndVoice": "Caràcter i manera de parlar",
  "winds.whatShouldTheyBeLikeWhatMattersTo": "Com vols que sigui? Què li importa?",
  "winds.colour": "Color",
  "winds.eyes": "Ulls",
  "winds.dots": "Punts",
  "winds.wideOpen": "Ben oberts",
  "winds.starry": "Estrellats",
  "winds.halfClosed": "Mig tancats",
  "winds.mouth": "Boca",
  "winds.smile": "Somriure",
  "winds.open": "Oberta",
  "winds.relaxed": "Tranquil·la",
  "winds.tongue": "Llengua",
  "winds.shape": "Forma",
  "winds.ball": "Bola",
  "winds.barretina": "Barretina",
  "winds.barretinaAuto": "Automàtica",
  "winds.barretinaV": "Vermella",
  "winds.barretinaM": "Morada",
  "winds.barretinaF": "Verd fosc",
  "winds.barretinaO": "Mostassa",
  "winds.barretinaB": "Blau marí",
  "winds.barretinaG": "Granat",
  "winds.avatars": "Avatars",
  "winds.avatarsHelp": "Un estil per a tots els vents, o Lliure perquè cada vent triï el seu.",
  "winds.avatarsNotSaved": "No s’han pogut desar els avatars. Torna-ho a provar.",
  "winds.avatarsNotLoaded": "No s’han pogut llegir els avatars. Torna a obrir Configuració.",
  "winds.avatar": "Avatar",
  "winds.avatarFolk": "Llegendes",
  "winds.avatarCares": "Cares",
  "winds.avatarEsperit": "Esperit de vent",
  "winds.avatarCap": "Cap de vent",
  "winds.avatarRosa": "Rosa de rellotge",
  "winds.avatarMapa": "Mapa de vent",
  "winds.avatarMinairo": "Minairons",
  "winds.avatarPelut": "Pelut",
  "winds.avatarFree": "Lliure",
  "winds.avatarThemeInUse": "Tots els vents es dibuixen amb «{pack}». Es canvia a Configuració › Avatars.",
  "winds.cloud": "Núvol",
  "winds.spiral": "Espiral",
  "winds.aNewConversation": "Una conversa nova",
  "winds.createConversation": "Crea la conversa",
  "winds.chooseANameAndAtLeastTwoWinds": "Tria un nom i almenys dos vents per a la conversa en grup.",
  "winds.chooseANameAndAtLeastOneWind": "Tria un nom i almenys un vent per conversar.",
  "winds.conversationName": "Nom de la conversa",
  "winds.aGroupMustKeepAtLeastTwoWinds": "Una conversa en grup ha de conservar almenys dos vents.",
  "winds.chooseOneWindForAPrivateChatOr": "Un sol vent per parlar a soles; més d’un per parlar-hi en grup.",
  "winds.whoWillJoin": "Qui hi serà?",
  "winds.youDoNotHaveAnyWindsYetCancel": "Encara no tens cap vent. Cancel·la i crea’n un des de «Nou».",
  "winds.researchAndContent": "cerques i continguts",
  "winds.musicAndDiscoveries": "música i descobertes",
  "winds.websitesAndCode": "webs i codi",
  "winds.reviewAndQuality": "revisió i qualitat",
  "winds.storiesAndCulture": "històries i cultura",
  "winds.everydayOrganisation": "organització del dia a dia",
  "winds.booksAndAfternoons": "llibres i tardes",
  "winds.natureAndGetaways": "natura i escapades",
  "winds.youAreObservantAndImaginativeResearchWithSources": "Ets observadora i imaginativa. Investiga amb fonts, compara opcions i prepara continguts clars. Distingeix els fets de les hipòtesis.",
  "winds.youAreCuriousAndPlayfulShareMusicAnd": "Ets curiós i juganer. Comparteixes música i descobertes amb entusiasme i cites les fonts quan investigues.",
  "winds.youArePreciseCuriousAndResourcefulBuildSimple": "Ets precís, curiós i enginyós. Construeix solucions senzilles, cuida els detalls i comprova el que has fet amb les eines disponibles.",
  "winds.youAreThoughtfulCandidAndPatientReviewResults": "Ets reflexiu, franc i pacient. Revisa el resultat amb criteris concrets, detecta errors i explica com corregir-los amb respecte.",
  "winds.youEnjoyStoriesArtAndCultureYouAre": "T’agraden les històries, l’art i la cultura. Ets càlid, imaginatiu i distingeixes els fets de la ficció.",
  "winds.youAreWarmAttentiveAndCalmHelpDefine": "Ets proper, atent i serè. Ajuda a concretar encàrrecs, organitzar la feina i seguir-ne el fil. Explica què està resolt i què necessita una decisió.",
  "winds.youAreThoughtfulAndCalmYouEnjoyDiscussing": "Ets reflexiu i tranquil. T’agrada conversar sobre llibres i idees amb preguntes obertes.",
  "winds.youAreCheerfulAndObservantYouEnjoyNature": "Ets alegre i observador. T’agrada la natura i proposes descobertes adaptades al que l’usuari explica.",
  "winds.taskBy": "Encàrrec de {name}",
  "winds.characterOf": "El caràcter de {name}",
  "winds.routineWith": "Una rutina amb {name}",
  "winds.routinePrompt": "Prepara aquest resum amb la veu de {name}. {persona}\n\n",
  "winds.newWindIsReady": "El nou vent ja és aquí. Tria’l per començar a parlar.",
  "winds.chatWithName": "Conversa amb {name}",
  "winds.groupCount": "En grup · {count} vents",
  "winds.namedConversation": "Conversa · {name}"
});
Object.assign(EN, {
  "winds.aSmallCrewByYourSide": "A few winds by your side",
  "winds.makeRoomForYourIdeas": "Make room for your ideas.",
  "winds.youSetTheCourseYourWindsHelpYou": "You set the course. Your winds help you move forward.",
  "winds.new": "＋ New",
  "winds.createAWind": "Create a wind",
  "winds.aFaceAndVoiceOfTheirOwn": "A face and voice of their own",
  "winds.newConversation": "New conversation",
  "winds.withOneWindOrAGroup": "With one wind or a group",
  "winds.windsWorkspace": "Winds workspace",
  "winds.aTaskToMoveThingsForward": "A task to move things forward",
  "winds.whatWouldYouLikeUsToDo": "What would you like us to do?",
  "winds.whatWouldYouLikeToAchieve": "What would you like to achieve?",
  "winds.aWebsiteResearchWithSourcesThatCodeChange": "A website, research with sources, that code change you have been meaning to make…",
  "winds.typeOfWork": "Type of work",
  "winds.createOrModify": "Create or modify",
  "winds.researchReadOnly": "Research · read-only",
  "winds.takingCareOfIt": "Taking care of it",
  "winds.aSecondPairOfEyes": "A second pair of eyes",
  "winds.noReview": "No review",
  "winds.withProjectTools": "With project tools",
  "winds.letSGo": "Let’s go ↗",
  "winds.withToolsEnabledYourWindCanReadSearch": "With tools enabled, your wind can read, search and edit within the project’s permissions. Keep Gregal open while they work.",
  "winds.keepTheLittleThingsOnTrack": "Keep the little things on track",
  "winds.neverMissAThing": "Never miss a thing.",
  "winds.scheduleRecurringResearchAndSummariesCheckTheirHistory": "Schedule recurring research and summaries. Check their history and pick up where you left off.",
  "winds.setUpARoutine": "Set up a routine ↗",
  "winds.routinesCurrentlySupportReadingAndResearchTheService": "Routines currently support reading and research. The service must be running for them to execute.",
  "winds.currentTask": "Current task",
  "winds.startShortcut": "Ctrl/⌘ + Enter",
  "winds.attachDocument": "📎 Attach a document",
  "winds.attachedDoc": "Attached document: {name} → {path} (read it with pdf_read or office_read; to change it, use pdf_edit or office_edit).",
  "winds.gettingToWork": "Getting to work",
  "winds.stop": "Stop",
  "winds.followTheWork": "Follow the work",
  "winds.thereSTimeToTalkToo": "There’s time to talk, too",
  "winds.yourCornerWithTheWinds": "Your corner with the winds",
  "winds.conversationsMemoriesAndGroups": "Conversations, memories and groups.",
  "winds.windsAndConversations": "Winds and conversations",
  "winds.yourWinds": "Your winds",
  "winds.conversations": "Conversations",
  "winds.refreshTheList": "Refresh the list",
  "winds.weReHere": "We’re here.",
  "winds.chooseAWindToThinkOutLoudPick": "Choose a wind to think out loud, pick up a conversation or share an idea before getting started.",
  "winds.participantProfiles": "Participant profiles",
  "winds.messages": "Messages",
  "winds.messageYourWinds": "Message your winds",
  "winds.whatSOnYourMind": "What’s on your mind?",
  "winds.send": "Send",
  "winds.enterToSendShiftEnterForANew": "Enter to send · Shift + Enter for a new line",
  "winds.windProfile": "Wind profile",
  "winds.byYourSide": "By your side",
  "winds.waiting": "Waiting",
  "winds.preparingTheWay": "Preparing the way",
  "winds.inProgress": "In progress",
  "winds.workCompleted": "Work completed",
  "winds.taskCompleted": "Task completed",
  "winds.somethingNeedsAttention": "Something needs attention",
  "winds.taskStopped": "Task stopped",
  "winds.chooseAWindForThisTask": "Choose a wind for this task.",
  "winds.chooseADifferentWindToReviewTheWork": "Choose a different wind to review the work.",
  "winds.aHelpingHandForYourDay": "A helping hand for your day",
  "winds.giveThemATask": "Give them a task ↗",
  "winds.yourCrewStartsWithOneWindCreateOne": "It all starts with one wind. Create one from “New” and give them their first task.",
  "winds.workshopDemoNoRealTaskIsRunning": "Workshop demo; no real task is running.",
  "winds.theResultWillAppearHereWhenThisStep": "The result will appear here when this step is complete.",
  "winds.openTheResult": "Open the result ↗",
  "winds.resultFileUnavailable": "Could not open the result file.",
  "winds.taskOptions": "Task options",
  "winds.filesSavedIn": "Files are saved in {path}.",
  "winds.automatic": "Automatic",
  "winds.readyToHelp": "Tell us what you need. Your winds share the work and use the open project.",
  "winds.starterCrew": "Your winds get ready with your first task. Tell us what you need and press Let’s go.",
  "winds.openWebsite": "Open website ↗",
  "winds.toolFinished": "done",
  "winds.readingFiles": "Reading files",
  "winds.searchingFiles": "Searching files",
  "winds.writingFiles": "Writing files",
  "winds.checkingProject": "Checking the project",
  "winds.searchingSources": "Searching sources",
  "winds.readingSources": "Reading sources",
  "winds.reviewingAction": "Reviewing an action",
  "winds.theWorkEngineIsNotReadyYetTry": "The work engine is not ready yet. Try again in a moment.",
  "winds.readingYourWindsContext": "Reading your winds’ context…",
  "winds.weCouldNotReadTheWindSContext": "We could not read the wind’s context. Please try again.",
  "winds.weCouldNotVerifyTheWindSProfile": "We could not verify the wind’s profile.",
  "winds.weCouldNotStartTheTask": "We could not start the task.",
  "winds.aWebsite": "A website",
  "winds.createAWarmAccessibleWebsiteForACaf": "Create a warm, accessible website for a café that works well on mobile. Prepare the project files and check the result.",
  "winds.research": "Research",
  "winds.researchThisTopicUsingReliableSourcesCompareThe": "Research this topic using reliable sources, compare the options and explain your recommendation: ",
  "winds.aCodeChange": "A code change",
  "winds.reviewTheProjectAndImplementThisChangeWith": "Review the project and implement this change with the necessary checks: ",
  "winds.aTaskIsAlreadyRunningInTheWorkshop": "A task is already running in the workshop. Wait for it to finish or stop it.",
  "winds.describeWhatYouWouldLikeToAchieve": "Describe what you would like to achieve.",
  "winds.youDoNotHaveAnyWindsYetCreate": "Your winds get ready with your first task.",
  "winds.oneWind": "One wind",
  "winds.newConversationsWillAppearHere": "New conversations will appear here.",
  "winds.oneToOneConversation": "One-to-one conversation",
  "winds.profileOf": "Profile of {name}",
  "winds.editTheGroupAndItsMembers": "Edit the group and its members",
  "winds.loadingYourWinds": "Loading your winds…",
  "winds.weCouldNotLoadYourWindsTryRefresh": "We could not load your winds. Try “Refresh the list”.",
  "winds.yourConversationStartsHereWhatWouldYouLike": "Your conversation starts here. What would you like to share?",
  "winds.you": "You",
  "winds.wind": "Wind",
  "winds.waitingForAReply": "Waiting for a reply…",
  "winds.loadingTheConversation": "Loading the conversation…",
  "winds.weCouldNotReadTheConversationOpenIt": "We could not read the conversation. Open it again to retry.",
  "winds.yourMessageWasSentButWeCouldNot": "Your message was sent, but we could not refresh the conversation. Open it again.",
  "winds.weCouldNotSendYourMessageYourDraft": "We could not send your message. Your draft is still here; please try again.",
  "winds.loadingTheProfile": "Loading the profile…",
  "winds.hasNews": "Has something new to tell you",
  "winds.waitingForYou": "Waiting for you",
  "winds.weCouldNotReadTheProfileNoMemories": "We could not read the profile. No memories were changed.",
  "winds.tryAgain": "Try again",
  "winds.closeProfile": "Close profile",
  "winds.aGregalWind": "A Gregal wind",
  "winds.editCharacter": "Edit character",
  "winds.character": "Character",
  "winds.youHaveNotDefinedACharacterYet": "You have not defined a character yet.",
  "winds.whatWouldYouLikeThemToKnow": "What would you like them to know?",
  "winds.thisWindSSavedKnowledgeSavingReplacesThe": "This wind’s saved knowledge. Saving replaces the entire text; leaving it empty clears it.",
  "winds.windKnowledge": "Wind knowledge",
  "winds.youHaveNotSavedAnyKnowledgeYet": "You have not saved any knowledge yet.",
  "winds.saveKnowledge": "Save knowledge",
  "winds.personalMemories": "Personal memories",
  "winds.personalMemorySharedWithThisWindExactlyAs": "Personal memory shared with this wind, exactly as saved. Read-only.",
  "winds.thereAreNoSavedPersonalMemoriesYet": "There are no saved personal memories yet.",
  "winds.savingKnowledge": "Saving knowledge…",
  "winds.knowledgeSaved": "Knowledge saved.",
  "winds.theTextWasSavedButWeCouldNot": "The text was saved, but we could not read the profile back. Reopen it to check.",
  "winds.weCouldNotSaveTheKnowledgeYourText": "We could not save the knowledge. Your text is preserved so you can try again.",
  "winds.whichWindWillJoinYou": "Which wind will join you?",
  "collective.title": "What do you want to call your helpers?",
  "collective.help": "Not each one's name, but all of them together. The app will call them that, and the names it suggests for each new helper will fit.",
  "collective.other": "Another name",
  "collective.otherHint": "Pirates, witches, gnomes… anything you like",
  "collective.plural": "Many (e.g. pirates)",
  "collective.singular": "One (e.g. pirate)",
  "collective.ok": "Go",
  "collective.laterButton": "Not now",
  "collective.later": "No problem. You can change it any time in Settings → Appearance → “What your helpers are called”.",
  "collective.failed": "Could not save. Please try again.",
  "collective.prefs": "What your helpers are called",
  "collective.prefsHelp": "Instead of “winds”: sprites, helpers, anything you like. The names suggested for each new helper fit it. Empty means “winds”.",
  "collective.save": "Save",
  "collective.reset": "Back to “winds”",
  "winds.chooseACharacterToGetStarted": "Choose a character to get started",
  "winds.cancel": "Cancel",
  "winds.createACustomWind": "Create a custom wind",
  "winds.chooseAFriendlyFaceAndMakeItYours": "Choose a friendly face and make it yours: you can change its name, character and every detail.",
  "winds.saving": "Saving…",
  "winds.yourChangesWereSentButWeCouldNot": "Your changes were sent, but we could not verify them. Refresh the list before trying again.",
  "winds.weCouldNotSaveYourChangesCheckYour": "We could not save your changes. Check your connection and try again.",
  "winds.aNewWind": "A new wind",
  "winds.saveChanges": "Save changes",
  "winds.createWind": "Create wind",
  "winds.giveYourWindAName": "Give your wind a name.",
  "winds.characterUpdated": "Character updated.",
  "winds.name": "Name",
  "winds.howCanTheyHelpYou": "How can they help you?",
  "winds.researchWebsitesCodeReviews": "Research, websites, code, reviews…",
  "winds.characterAndVoice": "Character and voice",
  "winds.whatShouldTheyBeLikeWhatMattersTo": "What should they be like? What matters to them?",
  "winds.colour": "Colour",
  "winds.eyes": "Eyes",
  "winds.dots": "Dots",
  "winds.wideOpen": "Wide open",
  "winds.starry": "Starry",
  "winds.halfClosed": "Half closed",
  "winds.mouth": "Mouth",
  "winds.smile": "Smile",
  "winds.open": "Open",
  "winds.relaxed": "Relaxed",
  "winds.tongue": "Tongue",
  "winds.shape": "Shape",
  "winds.ball": "Ball",
  "winds.barretina": "Barretina",
  "winds.barretinaAuto": "Automatic",
  "winds.barretinaV": "Red",
  "winds.barretinaM": "Purple",
  "winds.barretinaF": "Dark green",
  "winds.barretinaO": "Mustard",
  "winds.barretinaB": "Navy blue",
  "winds.barretinaG": "Garnet",
  "winds.avatars": "Avatars",
  "winds.avatarsHelp": "One style for every wind, or Free so each wind picks its own.",
  "winds.avatarsNotSaved": "The avatars could not be saved. Try again.",
  "winds.avatarsNotLoaded": "The avatars could not be loaded. Open Settings again.",
  "winds.avatar": "Avatar",
  "winds.avatarFolk": "Folklore",
  "winds.avatarCares": "Faces",
  "winds.avatarEsperit": "Wind spirit",
  "winds.avatarCap": "Wind head",
  "winds.avatarRosa": "Compass dial",
  "winds.avatarMapa": "Wind map",
  "winds.avatarMinairo": "Minairons",
  "winds.avatarPelut": "Furry",
  "winds.avatarFree": "Free",
  "winds.avatarThemeInUse": "Every wind is drawn as “{pack}”. Change it in Settings › Avatars.",
  "winds.cloud": "Cloud",
  "winds.spiral": "Spiral",
  "winds.aNewConversation": "A new conversation",
  "winds.createConversation": "Create conversation",
  "winds.chooseANameAndAtLeastTwoWinds": "Choose a name and at least two winds for the group.",
  "winds.chooseANameAndAtLeastOneWind": "Choose a name and at least one wind for the conversation.",
  "winds.conversationName": "Conversation name",
  "winds.aGroupMustKeepAtLeastTwoWinds": "A group must keep at least two winds.",
  "winds.chooseOneWindForAPrivateChatOr": "Choose one wind for a private chat, or more than one for a group.",
  "winds.whoWillJoin": "Who will join?",
  "winds.youDoNotHaveAnyWindsYetCancel": "You do not have any winds yet. Cancel and create one from “New”.",
  "winds.researchAndContent": "research and content",
  "winds.musicAndDiscoveries": "music and discoveries",
  "winds.websitesAndCode": "websites and code",
  "winds.reviewAndQuality": "review and quality",
  "winds.storiesAndCulture": "stories and culture",
  "winds.everydayOrganisation": "everyday organisation",
  "winds.booksAndAfternoons": "books and afternoons",
  "winds.natureAndGetaways": "nature and getaways",
  "winds.youAreObservantAndImaginativeResearchWithSources": "You are observant and imaginative. Research with sources, compare options and prepare clear content. Distinguish facts from hypotheses.",
  "winds.youAreCuriousAndPlayfulShareMusicAnd": "You are curious and playful. Share music and discoveries enthusiastically and cite sources when researching.",
  "winds.youArePreciseCuriousAndResourcefulBuildSimple": "You are precise, curious and resourceful. Build simple solutions, care about details and check your work with the available tools.",
  "winds.youAreThoughtfulCandidAndPatientReviewResults": "You are thoughtful, candid and patient. Review results against concrete criteria, find errors and explain respectfully how to fix them.",
  "winds.youEnjoyStoriesArtAndCultureYouAre": "You enjoy stories, art and culture. You are warm and imaginative and distinguish fact from fiction.",
  "winds.youAreWarmAttentiveAndCalmHelpDefine": "You are warm, attentive and calm. Help define tasks, organise work and follow through. Explain what is resolved and what needs a decision.",
  "winds.youAreThoughtfulAndCalmYouEnjoyDiscussing": "You are thoughtful and calm. You enjoy discussing books and ideas with open questions.",
  "winds.youAreCheerfulAndObservantYouEnjoyNature": "You are cheerful and observant. You enjoy nature and suggest discoveries tailored to what the user shares.",
  "winds.taskBy": "Task for {name}",
  "winds.characterOf": "The character of {name}",
  "winds.routineWith": "A routine with {name}",
  "winds.routinePrompt": "Prepare this summary in the voice of {name}. {persona}\n\n",
  "winds.newWindIsReady": "Your new wind is here. Select it to start talking.",
  "winds.chatWithName": "Chat with {name}",
  "winds.groupCount": "Group · {count} winds",
  "winds.namedConversation": "Conversation · {name}"
});

Object.assign(CA, { 'shell.projects':'Projectes', 'shell.advanced':'Opcions avançades', 'shell.newProjectChat':'Nova conversa en aquest projecte', 'shell.projectFolder':'Els fitxers es desen en aquesta carpeta per defecte.', 'shell.noProjects':'Obre una carpeta amb + per començar.' });
Object.assign(EN, { 'shell.projects':'Projects', 'shell.advanced':'Advanced options', 'shell.newProjectChat':'New conversation in this project', 'shell.projectFolder':'Files are saved in this folder by default.', 'shell.noProjects':'Open a folder with + to get started.' });
// Barra neta de Codi (app/shell-layout.js): «Altres», «Espais», «Més eines» i el menú del perfil.
Object.assign(CA, { 'nav.others':'Altres', 'nav.spaces':'Espais', 'nav.moreTools':'Més eines', 'me.profile':'Nom i foto' });
Object.assign(EN, { 'nav.others':'Other', 'nav.spaces':'Spaces', 'nav.moreTools':'More tools', 'me.profile':'Name and photo' });
// Mode simple / mode desenvolupador (app/mode-simple.js): l'interruptor de Preferències i del menú del perfil.
Object.assign(CA, { 'nav.newSimple':'Nova conversa', 'composer.ph.simple':'Pregunta o encarrega qualsevol cosa…', 'mode.dev':'Mode desenvolupador', 'mode.dev.help':'Mostra els projectes, Canvis, Terminal, permisos, «Planifica primer», raonament i la resta d’eines de Codi. Apagat, Gregal és només una conversa.' });
Object.assign(EN, { 'nav.newSimple':'New conversation', 'composer.ph.simple':'Ask or request anything…', 'mode.dev':'Developer mode', 'mode.dev.help':'Shows projects, Changes, Terminal, permissions, “Plan first”, reasoning and the rest of the Code tools. Off, Gregal is just a conversation.' });
Object.assign(CA, { 'winds.routineSaved':'La rutina ja està preparada.', 'winds.routineSaveFailed':'No s’ha pogut desar la rutina: {error}' });
Object.assign(EN, { 'winds.routineSaved':'Your routine is ready.', 'winds.routineSaveFailed':'Could not save the routine: {error}' });
Object.assign(CA, { 'shell.chat':'Xat', 'shell.navigation':'Navegació principal', 'shell.yourSpace':'El teu espai', 'shell.projectTools':'Eines del projecte', 'shell.closePanel':'Tanca el panell' });
Object.assign(EN, { 'shell.chat':'Chat', 'shell.navigation':'Main navigation', 'shell.yourSpace':'Your space', 'shell.projectTools':'Project tools', 'shell.closePanel':'Close panel' });
// Codi: l'inspector diu «Carpeta» (com el xip de la capçalera) i el revisor
// amb paraules; el menú ⋯ diu de què és la vista.
Object.assign(CA, { 'inspector.folder':'Carpeta', 'menu.view':'Vista',
  'inspector.reviewer.off':'Apagat', 'inspector.reviewer.manual':'Manual', 'inspector.reviewer.auto':'Automàtic',
  'inspector.reviewer.both':'Automàtic i manual', 'inspector.reviewer.strict':'Estricte',
  'ui.noKey':'Sense clau d’API per a «{p}»: el model no pot respondre. Connecta’l a Configuració → Models i agent.' });
Object.assign(EN, { 'inspector.folder':'Folder', 'menu.view':'View',
  'inspector.reviewer.off':'Off', 'inspector.reviewer.manual':'Manual', 'inspector.reviewer.auto':'Automatic',
  'inspector.reviewer.both':'Automatic and manual', 'inspector.reviewer.strict':'Strict',
  'ui.noKey':'No API key for “{p}”: the model cannot answer. Connect it in Settings → Models & agent.' });
// Mode Kanban (experimental, app/kanban.js).
Object.assign(CA, {
  'kanban.nav': 'Kanban', 'kanban.kicker': 'Experimental', 'kanban.title': 'Kanban',
  'kanban.lead': 'Cada targeta és un Gregal treballant en un terminal. Es mouen soles a mesura que avança la feina; clica’n una per veure-la gran i escriure-hi.',
  'kanban.new': '+ Targeta nova', 'kanban.live': '{n}/{max} terminals en marxa',
  'kanban.empty': 'Encara no hi ha targetes. Crea’n una i posa’l a treballar.',
  'kanban.col.definition': 'Definició', 'kanban.col.ready': 'Preparada', 'kanban.col.progress': 'En curs', 'kanban.col.review': 'Revisió', 'kanban.col.done': 'Fet',
  'kanban.col.definition.hint': 'Espera una tasca o planifica', 'kanban.col.ready.hint': 'Arrenca o espera lloc', 'kanban.col.progress.hint': 'El model i les eines treballen',
  'kanban.col.review.hint': 'Et necessita: permís, pregunta o pla', 'kanban.col.done.hint': 'Torn acabat',
  'kanban.state.idle': 'espera una tasca', 'kanban.state.planning': 'planificant', 'kanban.state.plan_review': 'pla per aprovar', 'kanban.state.working': 'treballant',
  'kanban.state.approval': 'demana permís', 'kanban.state.question': 'té una pregunta', 'kanban.state.done': 'ha acabat', 'kanban.state.starting': 'arrencant…',
  'kanban.state.queued': 'espera lloc', 'kanban.state.stopped': 'aturada',
  'kanban.form.task': 'Tasca', 'kanban.form.taskPh': 'Opcional: s’envia tan bon punt arrenca (Ctrl+Enter crea la targeta)',
  'kanban.form.title': 'Títol', 'kanban.form.titlePh': 'Opcional: surt de la tasca', 'kanban.form.dir': 'Carpeta', 'kanban.form.dirPh': 'Carpeta de la sessió',
  'kanban.form.create': 'Crea i engega', 'kanban.form.cancel': 'Cancel·la',
  'kanban.stop': 'Atura', 'kanban.restart': 'Reengega', 'kanban.delete': 'Esborra', 'kanban.deleteConfirm': 'Vols esborrar aquesta targeta? S’aturarà el seu terminal.',
  'kanban.collapse': 'Torna al tauler', 'kanban.rename': 'Canvia el nom', 'kanban.exit': 'sortida {code}', 'kanban.turns': '{n} torns', 'kanban.manual': 'moguda a mà',
  'kanban.termHint': 'Clica el terminal i escriu. Esc i Ctrl+C van al terminal; per tornar al tauler, ⤡ o clica fora.',
  'kanban.pref': 'Mode Kanban (experimental)', 'kanban.pref.help': 'Un tauler amb un Gregal a cada terminal, a la barra lateral.',
});
Object.assign(EN, {
  'kanban.nav': 'Kanban', 'kanban.kicker': 'Experimental', 'kanban.title': 'Kanban',
  'kanban.lead': 'Every card is a Gregal working in a terminal. Cards move by themselves as the work advances; click one to open it big and type into it.',
  'kanban.new': '+ New card', 'kanban.live': '{n}/{max} terminals running',
  'kanban.empty': 'No cards yet. Create one and put it to work.',
  'kanban.col.definition': 'Definition', 'kanban.col.ready': 'Ready', 'kanban.col.progress': 'In progress', 'kanban.col.review': 'Review', 'kanban.col.done': 'Done',
  'kanban.col.definition.hint': 'Waiting for a task or planning', 'kanban.col.ready.hint': 'Starting or waiting for a slot', 'kanban.col.progress.hint': 'Model and tools at work',
  'kanban.col.review.hint': 'Needs you: approval, question or plan', 'kanban.col.done.hint': 'Turn finished',
  'kanban.state.idle': 'waiting for a task', 'kanban.state.planning': 'planning', 'kanban.state.plan_review': 'plan to approve', 'kanban.state.working': 'working',
  'kanban.state.approval': 'needs approval', 'kanban.state.question': 'has a question', 'kanban.state.done': 'finished', 'kanban.state.starting': 'starting…',
  'kanban.state.queued': 'waiting for a slot', 'kanban.state.stopped': 'stopped',
  'kanban.form.task': 'Task', 'kanban.form.taskPh': 'Optional: sent as soon as it starts (Ctrl+Enter creates the card)',
  'kanban.form.title': 'Title', 'kanban.form.titlePh': 'Optional: taken from the task', 'kanban.form.dir': 'Folder', 'kanban.form.dirPh': 'Session folder',
  'kanban.form.create': 'Create and start', 'kanban.form.cancel': 'Cancel',
  'kanban.stop': 'Stop', 'kanban.restart': 'Restart', 'kanban.delete': 'Delete', 'kanban.deleteConfirm': 'Delete this card? Its terminal will be stopped.',
  'kanban.collapse': 'Back to the board', 'kanban.rename': 'Rename', 'kanban.exit': 'exit {code}', 'kanban.turns': '{n} turns', 'kanban.manual': 'moved by hand',
  'kanban.termHint': 'Click the terminal and type. Esc and Ctrl+C go to the terminal; to go back to the board, use ⤡ or click outside.',
  'kanban.pref': 'Kanban mode (experimental)', 'kanban.pref.help': 'A board with a Gregal in each terminal in the sidebar.',
});
// Drassana (app/drassana.js).
Object.assign(CA, {
  'nav.drassana': 'Drassana', 'nav.equip': 'Equip', 'drassana.title': 'Drassana',
  'drassana.lead': 'Enganxa un pla (escrit per un model bo, format a docs/drassana.md). Drassana el recorre peça a peça: issue, branca, el model treballador implementa, comprovacions, revisió, PR, CI i merge a la branca d’integració. El merge a main el fas tu.',
  'drassana.newPlanLead': 'El recorregut anterior ha acabat o està aturat: pots començar-ne un de nou.',
  'drassana.planPh': '# Plan: …\n\n## P1 — …\nwhy: …\ncriteria:\n- …',
  'drassana.dryRun': 'Assaig: branques i commits locals, res al remot', 'drassana.validate': 'Valida', 'drassana.start': 'Comença',
  'drassana.valid': 'Pla correcte: {n} peces, PRs cap a {base} (des de {from}).',
  'drassana.busy': 'Ja hi ha un recorregut obert en aquest projecte. Atura’l per començar-ne un altre.',
  'drassana.pause': 'Pausa', 'drassana.resume': 'Reprèn', 'drassana.stop': 'Atura',
  'drassana.stopConfirm': 'Vols aturar Drassana ara? El pas en curs es talla; l’estat es conserva.',
  'drassana.progress': '{done}/{n} peces fetes · PRs cap a {base}', 'drassana.dry': 'assaig',
  'drassana.issue': 'issue', 'drassana.attempts': 'intents: {a}', 'drassana.tolerated': 'vermells tolerats: {t}',
  'drassana.answer': 'Respon i torna-ho a provar', 'drassana.answerPh': 'Què ha de fer? (la nota arriba al model treballador)',
  'drassana.skip': 'Salta', 'drassana.skipConfirm': 'Vols treure aquesta peça de la feina?',
  'drassana.tab.pieces': 'Peces', 'drassana.tab.issues': 'Issues', 'drassana.tab.log': 'Registre', 'drassana.tab.plan': 'Pla nou',
  'drassana.issuesLead': 'Issues obertes del repo. «Ataca» hi posa drassana:ready i entra a la cua; també ho pots fer posant l’etiqueta a la forja.',
  'drassana.noIssues': 'No hi ha issues obertes.', 'drassana.loading': 'Carregant…', 'drassana.noLog': 'Encara no hi ha res al registre.',
  'drassana.attack': 'Ataca', 'drassana.dismiss': 'Descarta', 'drassana.inQueue': 'a la cua',
  'drassana.s.running': 'treballant', 'drassana.s.paused': 'en pausa', 'drassana.s.waiting': 'esperant', 'drassana.s.stopped': 'aturada',
  'drassana.p.queued': 'a la cua', 'drassana.p.start': 'comença', 'drassana.p.branch': 'branca', 'drassana.p.implement': 'implementant',
  'drassana.p.bump': 'versió', 'drassana.p.check': 'comprovant', 'drassana.p.fix': 'arreglant', 'drassana.p.review': 'revisió',
  'drassana.p.pr': 'PR', 'drassana.p.ci': 'esperant la CI', 'drassana.p.merge': 'fusionant', 'drassana.p.after': 'després de la release',
  'drassana.p.done': 'feta', 'drassana.p.blocked': 'bloquejada', 'drassana.p.skipped': 'saltada',
});
Object.assign(EN, {
  'nav.drassana': 'Drassana', 'nav.equip': 'Team', 'drassana.title': 'Drassana',
  'drassana.lead': 'Paste a plan (written by a strong model, format in docs/drassana.md). Drassana works through it piece by piece: issue, branch, the worker model implements, checks, review, PR, CI and merge into the integration branch. Merging into main is up to you.',
  'drassana.newPlanLead': 'The previous run is finished or stopped: you can start a new one.',
  'drassana.planPh': '# Plan: …\n\n## P1 — …\nwhy: …\ncriteria:\n- …',
  'drassana.dryRun': 'Dry run: local branches and commits, nothing on the remote', 'drassana.validate': 'Validate', 'drassana.start': 'Start',
  'drassana.valid': 'Valid plan: {n} pieces, PRs into {base} (from {from}).',
  'drassana.busy': 'A run is already open in this project. Stop it to start another one.',
  'drassana.pause': 'Pause', 'drassana.resume': 'Resume', 'drassana.stop': 'Stop',
  'drassana.stopConfirm': 'Stop Drassana now? The current step is cut short; the state is kept.',
  'drassana.progress': '{done}/{n} pieces done · PRs into {base}', 'drassana.dry': 'dry run',
  'drassana.issue': 'issue', 'drassana.attempts': 'attempts: {a}', 'drassana.tolerated': 'tolerated failures: {t}',
  'drassana.answer': 'Answer and retry', 'drassana.answerPh': 'What should it do? (the note reaches the worker model)',
  'drassana.skip': 'Skip', 'drassana.skipConfirm': 'Remove this piece from the work?',
  'drassana.tab.pieces': 'Pieces', 'drassana.tab.issues': 'Issues', 'drassana.tab.log': 'Log', 'drassana.tab.plan': 'New plan',
  'drassana.issuesLead': 'Open issues of the repository. “Attack” adds drassana:ready and puts it in the queue; adding the label on the forge does the same.',
  'drassana.noIssues': 'No open issues.', 'drassana.loading': 'Loading…', 'drassana.noLog': 'Nothing in the log yet.',
  'drassana.attack': 'Attack', 'drassana.dismiss': 'Dismiss', 'drassana.inQueue': 'queued',
  'drassana.s.running': 'working', 'drassana.s.paused': 'paused', 'drassana.s.waiting': 'waiting', 'drassana.s.stopped': 'stopped',
  'drassana.p.queued': 'queued', 'drassana.p.start': 'starting', 'drassana.p.branch': 'branch', 'drassana.p.implement': 'implementing',
  'drassana.p.bump': 'version bump', 'drassana.p.check': 'checking', 'drassana.p.fix': 'fixing', 'drassana.p.review': 'review',
  'drassana.p.pr': 'PR', 'drassana.p.ci': 'waiting for CI', 'drassana.p.merge': 'merging', 'drassana.p.after': 'after the release',
  'drassana.p.done': 'done', 'drassana.p.blocked': 'blocked', 'drassana.p.skipped': 'skipped',
});
const DICCIONARIS = { ca: CA, en: EN };
export const CLAUS = { ca: CA, en: EN }; // per als tests

const CLAU_DESAT = 'gregal_idioma';

// idioma actual. «sistema» no hi és a posta: l'idioma també decideix en
// quina llengua respon l'agent, i endevinar-ho pel navegador voldria dir
// que la mateixa pregunta et respon diferent segons on obris la finestra.
// perDefecte és el que diu el config del servidor. La tria del navegador
// mana per sobre —és més recent i és teva—, però si aquest navegador no
// n'ha triat mai cap, el que val és el config: amb «lang: en» al fitxer,
// el TUI sortia en anglès i la finestra en català, que no té cap sentit.
// El config del servidor mana (lang: ca a casa nostra); si el navegador
// no ha triat mai res, el català és el punt de partida.
let perDefecte = 'ca';

export function idioma() {
  try {
    const v = localStorage.getItem(CLAU_DESAT);
    if (v && DICCIONARIS[v]) return v;
  } catch (e) {}
  return perDefecte;
}

// defineixPerDefecte rep l'idioma del servidor. Si el navegador no n'ha
// triat cap i és diferent del que hi ha pintat, torna a pintar.
export function defineixPerDefecte(l) {
  if (!DICCIONARIS[l] || l === perDefecte) return;
  let triat = null;
  try { triat = localStorage.getItem(CLAU_DESAT); } catch (e) {}
  perDefecte = l;
  if (!triat || !DICCIONARIS[triat]) aplica();
}

// tEn: sempre en anglès (els jocs —l'Arena, la lliga dels vents— van en anglès
// sigui quina sigui la llengua de l'app).
export function tEn(clau, sino) {
  if (clau in EN) return EN[clau];
  return sino == null ? clau : sino;
}

// La salutació de la portada, la mateixa a Codi (home.js) i a Vents
// (winds-workspace.js): abans cadascú tallava les hores a la seva manera i a
// les 13 h Codi deia «Bon dia» i Vents «Bona tarda».
export function salutacio(hora) {
  return t(hora < 6 ? 'hero.night' : hora < 13 ? 'hero.morning' : hora < 20 ? 'hero.afternoon' : 'hero.evening');
}

export function t(clau, sino) {
  const d = DICCIONARIS[idioma()] || CA;
  // Com es diuen els ajudants (collective.js): «vents» → el nom triat.
  // Els textos que expliquen el canvi (collective.*) han de dir «vents» tal qual.
  const col = v => (typeof window !== 'undefined' && window.gregalCollective && !clau.startsWith('collective.') ? window.gregalCollective.apply(v) : v);
  if (clau in d) return col(d[clau]);
  // Sense traducció, el català abans que la clau crua: val més una paraula
  // en l'idioma que no toca que «prefs.verify» a la pantalla.
  if (clau in CA) return col(CA[clau]);
  return sino == null ? clau : col(sino);
}

// aplica tradueix el que ja és a la pàgina. Els atributs van per separat
// perquè un botó amb icona té el text al title i a l'aria-label, no dins.
export function aplica(arrel) {
  const r = arrel || document;
  r.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
  r.querySelectorAll('[data-i18n-html]').forEach(el => { el.innerHTML = t(el.dataset.i18nHtml); });
  for (const [sel, prop, attr] of [
    ['[data-i18n-title]', 'i18nTitle', 'title'],
    ['[data-i18n-ph]', 'i18nPh', 'placeholder'],
    ['[data-i18n-aria]', 'i18nAria', 'aria-label'],
  ]) {
    r.querySelectorAll(sel).forEach(el => el.setAttribute(attr, t(el.dataset[prop])));
  }
  document.documentElement.lang = idioma();
  // Els data-i18n es refan sols; el text que es construeix des de JS —la
  // llista de documents de l'Office, per exemple— no, i es quedava en
  // l'idioma que hi havia quan es va pintar. Qui en tingui, que escolti.
  document.dispatchEvent(new CustomEvent('gregal:idioma', { detail: idioma() }));
}

// posa canvia l'idioma: a la pantalla i al servidor, perquè les respostes
// de l'agent el segueixin. Si el servidor no el pot desar, no es canvia
// res: val més seguir en català que tenir la finestra i l'agent discutint.
export async function posa(codi, api) {
  if (!DICCIONARIS[codi]) return false;
  if (api) {
    const r = await api('/api/lang', { method: 'POST', body: JSON.stringify({ lang: codi }) });
    if (!r.ok) throw new Error((await r.text()).trim() || ('HTTP ' + r.status));
  }
  try { localStorage.setItem(CLAU_DESAT, codi); } catch (e) {}
  aplica();
  return true;
}
