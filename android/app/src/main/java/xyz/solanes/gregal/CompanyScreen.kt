package xyz.solanes.gregal

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.core.spring
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.rememberScrollState
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.layout.positionInRoot
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.Share
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Groups
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Air
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.CleaningServices
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Diversity3
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.rounded.Terminal
import androidx.compose.material.icons.rounded.Tune
import androidx.compose.material.icons.rounded.Warning
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Close
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.platform.testTag
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material.icons.rounded.StarBorder
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.FolderShared
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.window.DialogProperties
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.text.ClickableText
import androidx.compose.foundation.gestures.scrollBy
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.ui.layout.layout
import androidx.compose.ui.graphics.graphicsLayer
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.compositeOver
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.zIndex
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.sp

/**
 * CompanyScreen — el mode company de Gregal: els teus vents.
 *
 * Els vents (companions amb nom de vent) al centre: cara viva del seu color,
 * xat amb context de projecte, i al voltant la resta del company (proposta
 * de memòria, check-in, corral). La feina proactiva es programa a Feines.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CompanyScreen(vm: GregalViewModel, openDrawer: () -> Unit) {
    val lang by vm.idioma.collectAsState()
    // L'aspecte del xat (mida del text, compacte, color de les bombolles) val per a tots els
    // xats: abans només el feia servir el xat amb un vent, i el de Gregal, els grups i els
    // compartits sortien sempre amb el per defecte. El fons de pantalla és per vent i es queda allà.
    val chatLook by vm.chatLook.collectAsState()
    CompositionLocalProvider(LocalChatLook provides chatLook) {
    Box(Modifier.fillMaxSize()) {
        VentsHome(vm, lang, openDrawer, openPet = { })
        val winds by vm.winds.collectAsState()
        WindArrivalBanner(vm, lang, winds, Modifier.align(Alignment.TopCenter))
        Box(Modifier.align(Alignment.BottomCenter).imePadding().padding(start = 16.dp, end = 16.dp, bottom = 88.dp)) {
            NoticeHost(vm)
        }
    }
    }
}

/**
 * VentsHome: l'app de xats dels vents.
 *
 * Llista de converses (vents i rotllanes) a l'estil Telegram + xat obert
 * a pantalla completa. Els vents i els seus xats deixen de ser una secció
 * dins d'una altra pantalla: són EL producte.
 */
@OptIn(androidx.compose.material3.ExperimentalMaterial3Api::class)
@Composable
fun VentsHome(vm: GregalViewModel, lang: String, openDrawer: () -> Unit, openLibrary: () -> Unit = {}, openPet: (Pet?) -> Unit) {
    var rulesOpen by remember { mutableStateOf(false) }
    var fesOpen by remember { mutableStateOf(false) }
    var apresOpen by remember { mutableStateOf(false) }
    var homeProfile by remember { mutableStateOf(false) }
    var guideOpen by remember { mutableStateOf(false) }
    var homeComputer by remember { mutableStateOf(false) }
    var watchHome by remember { mutableStateOf(false) }
    var cornerOpen by remember { mutableStateOf(false) }
    var gamesOpen by remember { mutableStateOf(false) }
    // Inici (preguntar primer) o Xats (la llista de converses).
    var tab by rememberSaveable { mutableStateOf(NavDest.Chats) }
    val askText = rememberAskText()
    // Una foto des de l'inici: es puja i la referència va al camp, com als xats.
    val homePhoto = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.GetContent()
    ) { uri -> if (uri != null) vm.attachImage(uri) { ref -> askText.value = (ref + " " + askText.value).trim() } }
    // Un document (PDF, Word, Excel…) com a context: es puja i el missatge en duu la ruta,
    // com als xats dels vents; el vent el llegeix al servidor.
    val homeDoc = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.GetContent()
    ) { uri -> if (uri != null) vm.attachDocument(uri) { path -> askText.value = appendDocMention(askText.value, path) } }
    val programats by vm.programats.collectAsState()
    val connections by vm.connections.collectAsState()
    val userName by vm.usuari.collectAsState()
    val windTasks by vm.windTasks.collectAsState()
    // Feines en marxa: es tornen a mirar cada 8 s (i cada minut si no n'hi ha
    // cap), així el progrés es reprèn en obrir l'app i l'avís arriba en acabar.
    // Només amb la pantalla visible: en segon pla ja vigila WindWatch.
    val anyRunning = windTasks.orEmpty().any { it.running }
    LifecyclePoll(anyRunning) {
        while (true) {
            vm.loadWindTasks()
            kotlinx.coroutines.delay(if (anyRunning) 8_000 else 60_000)
        }
    }
    val winds by vm.winds.collectAsState()
    val rotllanes by vm.rotllanes.collectAsState()
    val chats by vm.windChat.collectAsState()
    val rChats by vm.rotllanaChat.collectAsState()
    val wmeta by vm.windsMeta.collectAsState()
    val capHome by vm.capHome.collectAsState()
    val localBusy by vm.windBusy.collectAsState()
    val localRBusy by vm.rotllanaBusy.collectAsState()
    val live = vm.windLive.collectAsState()
    val news by vm.windNews.collectAsState()
    val newsCount by vm.windNewsCount.collectAsState()
    val pendingNews by vm.windPending.collectAsState()
    val conn by vm.conn.collectAsState()
    // Qui treballa segons el servidor (RemoteWorking.kt): també el que han engegat un altre dispositiu, un
    // recordatori o la colla d'un grup. Abans només es veia el que havia engegat aquest mòbil.
    LifecyclePoll(conn) { vm.followRemoteWorking() }
    val remote by vm.remoteWorking.collectAsState()
    val busy = localBusy + remote.winds
    val rBusy = localRBusy + remote.rotllanes
    // Veus proactives per obrir: es consulten en obrir els Vents i, amb l'app
    // oberta, cada 20 s (en segon pla, WindWatch cada 15 min). Un missatge nou
    // d'un vent arriba gairebé al moment, com als grans assistents.
    // B7: stream d'esdeveniments amb cursor (VentsStream.kt); si no hi és, sondeig de 20 s.
    NovetatsLive(conn) { vm.refreshWindNews() }
    // La mascota: en obrir els Vents (o canviar de lloc) diu què ha passat mentrestant.
    LaunchedEffect(conn) { vm.loadCap() }
    // Racó, Partits i Arena són plugins: només surten si el servidor els té encesos.
    val plugins by vm.plugins.collectAsState()
    LaunchedEffect(conn) { vm.loadPlugins() }
    // «Avui» a l'inici: els recordatoris que vénen i el resum del matí.
    val homeCards = tab == "home" && winds.isNotEmpty()
    LaunchedEffect(conn, homeCards) { if (homeCards) { vm.loadProgramats(); vm.loadConnections(); vm.loadTodayBrief() } }
    val todayBrief by vm.todayBrief.collectAsState()
    // «Avui»: la safata dels vents (VentsAvui.kt). Es llegeix en obrir els Vents
    // (per a la insígnia de la pestanya), en arribar veus noves i en entrar-hi.
    val avui by vm.avui.collectAsState()
    val avuiError by vm.avuiError.collectAsState()
    val avuiGlanceMsg by vm.avuiGlanceMsg.collectAsState()
    val weatherMap by vm.weather.collectAsState()
    LaunchedEffect(conn, news, tab) { vm.loadAvui() }
    // Amb la llista ja llegida, un plugin que el servidor no té no hi és: els
    // Partits i l'Arena només viuen al servidor de Gregal Jocs (gregal-jocs).
    // Mentre no se sap (llista buida), tot es mostra com abans.
    fun pluginOn(id: String) = if (plugins.isEmpty()) true else plugins[id] == true
    // El permís d'avisos ja no es demana aquí (B7): una sola política
    // contextual i durable a NotifPermission.kt.
    val open by vm.ventsOpen.collectAsState()
    // La cara tocada a la portada i on era: vola fins a la capçalera del xat que obre.
    var landing by remember { mutableStateOf<Pair<String, androidx.compose.ui.geometry.Rect>?>(null) }
    var creation by remember { mutableStateOf<String?>(null) }
    var menu by remember { mutableStateOf(false) }
    var tidyOpen by remember { mutableStateOf(false) }
    var manage by rememberSaveable { mutableStateOf(false) }
    var searching by rememberSaveable { mutableStateOf(false) }
    var query by rememberSaveable { mutableStateOf("") }
    var profile by remember { mutableStateOf<Wind?>(null) }
    var rowTarget by remember { mutableStateOf<RowTarget?>(null) }
    var sectionPicker by remember { mutableStateOf(false) }
    var sectionTargetKey by remember { mutableStateOf<String?>(null) }
    var programatsOpen by remember { mutableStateOf(false) }
    var wikiOpen by remember { mutableStateOf(false) }
    var wikiFromChat by remember { mutableStateOf<ChatTarget?>(null) }
    val wikiBusy by vm.wikiBusy.collectAsState()
    val creator by vm.windCreator.collectAsState()
    LaunchedEffect(Unit) { vm.loadWinds(); vm.loadRotllanes(); vm.loadWindsMeta() }
    // La portada en té prou amb l'últim missatge de cada conversa (cada fil es
    // carrega en obrir-lo); en tornar d'una conversa es refresca. Per cercar
    // dins dels missatges, sí que calen tots els fils.
    LaunchedEffect(conn, open, winds.size, rotllanes.size, windTasks, news) {
        if (open == null) vm.loadSummaries()
    }
    LaunchedEffect(searching) {
        if (searching) { winds.forEach { vm.loadWindChat(it.id, full = true) }; rotllanes.forEach { vm.loadRotllanaChat(it.id, full = true) } }
    }
    val summaries by vm.summaries.collectAsState()
    val capUi by vm.cap.collectAsState()
    var moreMenu by remember { mutableStateOf(false) }
    var exploreOpen by remember { mutableStateOf(false) }
    // Vents net: la capçalera només porta el menú, el títol i el «+»; el
    // directori i Explora s'obren des del calaix (o des de les cares de la portada).
    val panel by vm.ventsPanel.collectAsState()
    var panelShown by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(panel) {
        if (panel == null) {
            when (panelShown) {
                "directory" -> manage = false
                "explore" -> exploreOpen = false
                "today", "chats" -> tab = "home"
                "new" -> creation = null
                "guide" -> guideOpen = false
                "watch" -> watchHome = false
                "computer" -> homeComputer = false
            }
        } else {
            when (panel) {
                "directory" -> { exploreOpen = false; searching = false; manage = true }
                "explore" -> { manage = false; searching = false; exploreOpen = true }
                "today", "chats" -> { manage = false; searching = false; exploreOpen = false; tab = panel ?: "home" }
                // Inici des d'una altra pantalla: la portada, i el panell es buida de seguida.
                "home" -> { manage = false; searching = false; exploreOpen = false; tab = "home"; vm.openVentsPanel(null) }
                "new" -> { creation = "chat" }
                "guide" -> { guideOpen = true }
                "watch" -> { watchHome = true }
                "computer" -> { homeComputer = true }
            }
        }
        panelShown = panel
    }
    // El calaix i els fills poden tancar la vista. No esborrem el panell mentre
    // la secció demanada encara és oberta (p. ex. «Chats» o «Feina»).
    LaunchedEffect(manage, exploreOpen, tab, watchHome, homeComputer, guideOpen, creation, panelShown) {
        val stillOpen = when (panelShown) {
            "directory" -> manage
            "explore" -> exploreOpen
            "today", "chats" -> tab == panelShown
            "new" -> creation != null
            "guide" -> guideOpen
            "watch" -> watchHome
            "computer" -> homeComputer
            else -> false
        }
        if (panelShown != null && !stillOpen) { panelShown = null; vm.closeVentsPanel() }
    }
    androidx.activity.compose.BackHandler(enabled = exploreOpen && !manage && open == null && !creator.first) { exploreOpen = false }
    val showingToday = tab == NavDest.Today && !manage && !searching
    androidx.activity.compose.BackHandler(enabled = showingToday && !exploreOpen && open == null && !creator.first) {
        tab = NavDest.Chats
    }
    var libraryOpen by remember { mutableStateOf(false) }
    var inboxFilter by rememberSaveable { mutableStateOf("all") }
    val sessions by vm.sessions.collectAsState()
    val threads by vm.windThreads.collectAsState()
    LaunchedEffect(tab, conn) {
        if (tab == "chats" || tab == NavDest.Today) {
            vm.loadSessions(quiet = true)
        }
    }
    LaunchedEffect(tab, conn, open, manage) {
        if (open == null && !manage && (tab == "chats" || tab == NavDest.Today)) vm.loadWindThreads()
    }
    androidx.activity.compose.BackHandler(enabled = manage && open == null && !creator.first) { manage = false }
    androidx.activity.compose.BackHandler(enabled = searching && !manage && open == null && !creator.first && creation == null) {
        searching = false; query = ""
    }
    val crewUi by vm.crew.collectAsState()
    crewUi?.let { CrewSheet(vm, lang, it, winds) }
    // Rotllanes compartides amb altres persones del servidor (SharedChats.kt).
    SharedChatsSync(vm)
    val sharedChats by SharedChatsStore.chats.collectAsState()
    val sharedBusy by SharedChatsStore.busy.collectAsState()
    var sharedCreate by remember { mutableStateOf(false) }
    if (creator.first) {
        WindCreatorScreen(vm, lang, creator.second)
    } else if (creation != null) {
        ConversationCreator(vm, lang, winds, group = creation == "group") { creation = null }
    } else if (open != null) {
        val motion = LocalWindMotion.current
        AnimatedContent(
            targetState = open,
            transitionSpec = {
                if (motion) (fadeIn(tween(100), initialAlpha = .85f) + slideInHorizontally(tween(130)) { it / 24 })
                    .togetherWith(fadeOut(tween(75)))
                else EnterTransition.None togetherWith ExitTransition.None
            },
            label = "conversa",
        ) { target ->
            val key = target.orEmpty()
            val id = key.substringAfter(':')
            val wind = if (key.startsWith("wind:")) winds.firstOrNull { it.id == id } else null
            val rot = if (key.startsWith("rot:")) rotllanes.firstOrNull { it.id == id } else null
            when {
                key == "cap" -> VentetConversation(vm, lang, winds) { vm.openVentsChat(null) }
                key.startsWith("shared:") && sharedChats.any { it.id == id } ->
                    SharedChatConversation(vm, lang, sharedChats.first { it.id == id }) { vm.openVentsChat(null) }
                wind != null -> WindConversation(vm, lang, wind, { vm.openVentsChat(null) },
                    landFrom = landing?.takeIf { it.first == wind.id }?.second, onLanded = { landing = null }) {
                    wikiFromChat = ChatTarget(wind.name, wind.id, null)
                }
                rot != null -> RotllanaConversation(vm, lang, rot, winds, { vm.openVentsChat(null) }) { wikiFromChat = ChatTarget(rot.name, null, rot.id) }
                else -> MissingConversation(vm, lang, key)
            }
        }
    } else {
        // Amb Gregal al servidor, la portada és la pàgina d'inici (VentsStart.kt):
        // cada tema és una conversa nova.
        val homeThread = !manage && !searching && tab == "home" && winds.isNotEmpty()
        // Amb un servidor antic, sense Gregal, el Ventet de sempre.
        val gregalWind = winds.firstOrNull { it.id == "gregal" }
        // La barra de baix (BottomNav.kt): Inici, Avui, Xats, l'equip i Codi. Fora
        // mentre cerques o escrius, que el teclat ja ocupa aquest lloc.
        val typing = rememberKeyboardOpen()
        Scaffold(containerColor = StudioPaper,
            floatingActionButton = {
                if (!manage && tab == "chats" && !typing) Box {
                    FloatingActionButton(onClick = { menu = true }, containerColor = StudioTeal, contentColor = Color.White,
                        shape = RoundedCornerShape(20.dp)) {
                        Icon(Icons.Rounded.Edit, tr(lang, "app.vents.create"))
                    }
                    DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                        // Primer les converses, després el que crea un vent: el
                        // mateix ordre que el calaix.
                        if (gregalWind != null) {
                            GregalMenuItem(tr(lang, "app.vents.newChat"), { menu = false; vm.newVentsChat(gregalWind.id) },
                                icon = Icons.Rounded.ChatBubbleOutline, modifier = Modifier.testTag("new-gregal"))
                        }
                        val named = if (lang == "en") "Named conversation" else "Conversa amb nom"
                        GregalMenuItem(if (gregalWind != null) named else tr(lang, "app.vents.newChat"),
                            { menu = false; creation = "chat" }, icon = Icons.Rounded.Edit)
                        GregalMenuItem(tr(lang, "app.company.rotllanaNew"), { menu = false; creation = "group" },
                            icon = Icons.Rounded.Groups)
                        // Programar amb Gregal a la carpeta que triïs.
                        GregalMenuItem(codeNewLabel(lang), { menu = false; vm.codeInVents() },
                            icon = Icons.Rounded.Terminal)
                        GregalMenuItem(tr(lang, "app.shared.new"), { menu = false; sharedCreate = true },
                            icon = Icons.Rounded.FolderShared)
                        MenuDivider()
                        GregalMenuItem(tr(lang, "app.company.windNew"), { menu = false; vm.showWindCreator(true) },
                            icon = Icons.Rounded.Air)
                        GregalMenuItem(tr(lang, "app.crew.title"), { menu = false; vm.openCrew() },
                            icon = Icons.Rounded.Diversity3)
                    }
                }
            },
            bottomBar = {
                if (bottomBarShown(typing, searching)) GregalBottomBar(
                    lang, if (manage) NavDest.Winds else if (tab == NavDest.Today) NavDest.Chats else tab,
                    onSelect = { dest ->
                        when (dest) {
                            NavDest.Winds -> { searching = false; exploreOpen = false; manage = true }
                            NavDest.Work, NavDest.Projects -> vm.openTab(dest)
                            else -> { manage = false; searching = false; query = ""; tab = dest }
                        }
                    },
                    unread = newsCount.values.sum(), today = avui?.now?.count { it.state == "open" } ?: 0,
                    work = feinaBadge(vm.windAsks.collectAsState().value.size, windTasks),
                    windsName = VentNom.plural.replaceFirstChar { it.uppercase() },
                )
            },
            topBar = {
                if (homeThread && gregalWind != null) Unit
                else if (homeThread) {
                    val st = capUi.state
                    VentsChatHeader(lang, st.name, "",
                        Color(st.argb), st.faceStyle,
                        if (capUi.busy || capUi.going) WindMood.THINKING else WindMood.IDLE,
                        onBack = openDrawer, onProfile = { homeProfile = true }, centered = true, menu = true,
                        onComputer = { homeComputer = true })
                } else Column {
                    val backHome = !manage && tab != "home"
                    if (manage) StudioHeader(navLabel(lang, NavDest.Winds), lang, null) {
                        IconButton(onClick = { vm.showWindCreator(true) }, modifier = Modifier.size(42.dp).background(StudioTeal, CircleShape)) {
                            Icon(Icons.Rounded.Add, tr(lang, "app.company.windNew"), tint = Color.White)
                        }
                    } else if (tab == "chats") {
                        StudioHeader(askCopy(lang, tab), lang, openDrawer, userName)
                        StudioSearch(lang, query) { query = it; searching = it.isNotBlank() }
                    } else if (showingToday) {
                        GregalTopBar(navLabel(lang, NavDest.Today), lang, onBack = { tab = NavDest.Chats })
                    } else GregalTopBar(if (backHome) askCopy(lang, tab) else tr(lang, "app.vents.title"), lang, onMenu = openDrawer)
                    if (!manage && !searching) {
                        if (tab == "chats" && (winds.isNotEmpty() || sessions.isNotEmpty() || threads.isNotEmpty() || rotllanes.isNotEmpty())) VentsInboxFilters(lang, inboxFilter, unread = newsCount.values.sum()) { inboxFilter = it }
                    }
                }
            },
            ) { pad ->
            val home = !manage && !searching && tab == "home" && winds.isNotEmpty()
            val inboxQuery = if (home) "" else query
            val liveInbox = if (manage) emptyList() else remember(winds, rotllanes, chats, rChats, inboxQuery, summaries) {
                ventsInbox(winds, rotllanes, chats, rChats, inboxQuery, summaries)
            }
            val windSessions by vm.windSessions.collectAsState()
            val drafts = vm.windDrafts.snapshot()
            val unreadRows = pendingNews.groupingBy { n ->
                if (n.session.isBlank() || n.session == vm.shownWindThread(n.wind)) "wind:" + n.wind
                else topicKey(n.wind, n.session)
            }.eachCount()
            val inbox = remember(liveInbox, threads, winds, inboxQuery, windSessions, inboxFilter, manage, lang, drafts) {
                if (!manage && (inboxFilter == "all" || inboxFilter == "unread")) {
                    val topics = topicInbox(liveInbox, threads, winds, inboxQuery, lang, vm::shownWindThread)
                    if (inboxQuery.isBlank()) withThreadDrafts(topics, drafts, winds, lang, vm::shownWindThread) else topics
                }
                else liveInbox
            }
            if (home && gregalWind != null) {
                // Portada d'inici (tasca 027): cada tema és una conversa nova i els
                // vents es veuen d'entrada. Abans era el fil de Gregal, que no s'acabava.
                val windBusy = busy
                val gregalBusy = gregalWind.id in windBusy
                var gregalProfile by remember { mutableStateOf(false) }
                val arrival by vm.windArrival.collectAsState()
                val asks by vm.windAsks.collectAsState()
                // Recents i el que t'espera al dia en tornar a primer pla; les novetats i els torns acabats ja les rellegeixen al ViewModel.
                LifecyclePoll(conn) { vm.loadWindThreads(); vm.loadWindAsks() }
                Column(Modifier.fillMaxSize().padding(pad)) {
                    // Si Gregal encara treballa en una conversa, la cara ho diu.
                    GregalFloatingHeader(lang, Color(gregalWind.argb), gregalWind.faceStyle,
                        if (gregalBusy) WindMood.THINKING else WindMood.IDLE, gregalBusy,
                        onMenu = openDrawer, onProfile = { gregalProfile = true }, onComputer = { homeComputer = true },
                        onCode = { vm.switchArea(AppArea.Code) })
                    VentsStartPage(
                        // El quadre de la portada comença una conversa nova: només el bloqueja un torn d'aquest mòbil.
                        lang, userName, winds, threads, askText.value, { askText.value = it }, busy = gregalWind.id in localBusy,
                        onSend = { text ->
                            if (vm.startWindConversation(gregalWind.id, text) { askText.value = it }) askText.value = ""
                        },
                        onWind = { w, face -> landing = w.id to face; vm.openWindFromHome(w.id) },
                        onThread = { t -> vm.resumeWindThread(t.wind, t.name) },
                        modifier = Modifier.weight(1f),
                        news = newsCount, bounce = arrival, working = windBusy, workingGroups = rBusy, waiting = asks.map { it.wind }.toSet(),
                        onAllWinds = { vm.openVentsPanel("directory") },
                        onAllThreads = { inboxFilter = if (threads.isEmpty()) "all" else "history"; tab = "chats" },
                        team = inbox, onTeamRow = { vm.openVentsChat(it.key) },
                        remote = !conn.local,
                    )
                }
                if (gregalProfile) WindProfileDialog(vm, lang, gregalWind) { gregalProfile = false }
            } else if (home) {
                // La portada: salutació, lluïssor i el compositor al mig. Quan hi ha
                // conversa, aquesta mateixa pantalla passa a ser el xat —amb la
                // lluïssor al darrere i el camp a baix— en lloc de saltar a una altra.
                val capSt = capUi.state
                val chatting = capSt.history.isNotEmpty() || capUi.busy
                val homeList = rememberChatList("ventet-home", capSt.history.isNotEmpty())
                val homeFollow = rememberChatFollow(homeList, "ventet-home", capSentKey(capUi))
                // El missatge que no ha arribat torna al camp, també aquí.
                LaunchedEffect(capUi.failedText) {
                    val t = capUi.failedText
                    if (t.isNotBlank() && askText.value.isBlank()) askText.value = t
                }
                VentsOpening(
                    lang, userName, askText.value, { askText.value = it }, capUi.busy,
                    onPhoto = { homePhoto.launch("image/*") }, onDoc = { homeDoc.launch("*/*") },
                    onSend = { text ->
                        // Al Ventet: respon ell o ho passa a qui toca, i el xat es
                        // queda aquí mateix; res de canviar de finestra.
                        homeFollow.send(); vm.askCap(text); askText.value = ""
                    },
                    modifier = Modifier.fillMaxSize().padding(pad),
                    chat = if (chatting) ({ VentetThread(vm, lang, winds, homeList, homeFollow, Color(capSt.argb), showEmpty = false) }) else null,
                    halo = false,
                    assistant = capSt.name.ifBlank { "Gregal" },
                    aboveComposer = {
                        val running = feinaBadge(0, windTasks)
                        if (running > 0) WorkStrip(lang, running) { vm.go(Screen.Feina) }
                    },
                )
            } else if (showingToday) {
                val ww = remember(winds) { weatherWind(winds) }
                val forecast = ww?.let { weatherMap[it.id] }?.takeIf { it.now != null }
                LaunchedEffect(conn, ww?.id) { ww?.let { vm.loadWeather(it.id) } }
                val now by produceState(java.time.ZonedDateTime.now()) {
                    while (true) {
                        kotlinx.coroutines.delay(60_000)
                        value = java.time.ZonedDateTime.now()
                    }
                }
                val projects = remember(sessions, now) { dailyProjects(sessions, now) }
                val work = remember(windTasks, avui, now) {
                    val covered = avui?.all.orEmpty().filter { it.state == "open" }.map { it.source }.toSet()
                    dailyWork(windTasks.orEmpty().latestWork(), now, covered)
                }
                AvuiTray(
                    lang, avui, winds, avuiError,
                    greeting = dailyGreeting(lang, userName, now.hour),
                    activity = { DailyActivity(vm, lang, work, now) },
                    projects = { DailyProjects(vm, lang, projects) },
                    nightSources = work.night.map { "feina:${it.id}" }.toSet(),
                    onAct = { id, action -> vm.avuiAct(id, action) },
                    onRun = { card, action -> vm.avuiRun(card, action) },
                    onSettings = { s, tune -> vm.saveAvuiSettings(s, tune) },
                    onRetry = { vm.loadAvui() },
                    modifier = Modifier.padding(pad),
                    weather = if (ww != null && forecast != null) ({
                        WeatherCard(lang, forecast, Color(ww.argb), compact = true) { vm.openVentsChat("wind:" + ww.id) }
                    }) else null,
                    local = { LocalInfoSection(vm, lang) },
                    onFollow = { kind, name -> vm.avuiFollow(kind, name) },
                    onUnfollow = { vm.avuiUnfollow(it) },
                    onPlace = { vm.setAvuiPlace(it) },
                    glanceMessage = avuiGlanceMsg,
                )
            } else LazyColumn(
                modifier = Modifier.fillMaxSize().padding(pad),
                // Otherwise Compose follows the first visible Codi row far down into All.
                state = rememberInboxList(tab, inboxFilter, inboxQuery),
                contentPadding = PaddingValues(bottom = if (manage) 24.dp else 92.dp),
            ) {
                if (manage) {
                    item {
                        Row(Modifier.fillMaxWidth().padding(horizontal = 18.dp), verticalAlignment = Alignment.CenterVertically) {
                            Text(tr(lang, "app.vents.myWinds"), fontSize = 22.sp, fontWeight = FontWeight.Bold, color = Ink, modifier = Modifier.weight(1f))
                            IconButton(onClick = { tidyOpen = true }, modifier = Modifier.testTag("tidy-open")) {
                                Icon(Icons.Rounded.CleaningServices, if (lang == "en") "Tidy up" else "Posa ordre", tint = Muted)
                            }
                        }
                    }
                    if (winds.isEmpty()) item { VentsEmpty(lang, false) }
                    items(winds, key = { it.id }, contentType = { "wind-profile" }) { w ->
                        DirectoryRow(lang, w, onProfile = { profile = w }) { manage = false; vm.openVentsChat("wind:" + w.id) }
                    }
                    item {
                        OutlinedButton(onClick = { vm.showWindCreator(true) },
                            modifier = Modifier.fillMaxWidth().padding(16.dp), shape = RoundedCornerShape(12.dp),
                            colors = ButtonDefaults.outlinedButtonColors(contentColor = if (contrastWith(StudioTeal, StudioPaper) >= 4.5) StudioTeal else Color(0xFF62E1D2)),
                            border = androidx.compose.foundation.BorderStroke(1.dp, StudioTeal)) {
                            Icon(Icons.Rounded.Add, null)
                            Text(if (lang == "en") "Create a Wind" else "Crea un Vent", fontSize = 17.sp, fontWeight = FontWeight.Bold)
                        }
                    }
                    item { WindsModelRow(vm, lang) }
                    item { NewCrewMembersCard(vm, lang) }
                    item { SquadsRow(vm, lang) }
                } else if (tab == "chats" && inboxFilter == "history") {
                    val results = threadHistory(threads, winds, query)
                    if (results.isEmpty()) item {
                        Text(if (lang == "en") "No conversations found" else "No s’han trobat converses",
                            color = Muted, modifier = Modifier.padding(24.dp))
                    }
                    items(results, key = { "history:" + it.wind + ":" + it.name }) { t ->
                        val w = winds.firstOrNull { it.id == t.wind }
                        Box(Modifier.padding(horizontal = 16.dp, vertical = 4.dp)) {
                            RecentRow(topicTitle(t.title).ifBlank { w?.name ?: t.wind },
                                listOf(threadSubtitle(lang, w?.name ?: t.wind, t), threadWhen(t.at, lang)).filter { it.isNotBlank() }.joinToString(" · "),
                                onClick = { vm.resumeWindThread(t.wind, t.name) }) {
                                if (w != null) WindHalo(Color(w.argb), w.faceStyle, size = 32)
                            }
                        }
                    }
                } else {
                    // El Ventet viu a la seva secció; a la portada només si ho
                    // has triat a Preferències (les converses primer).
                    // Portada: el Ventet fixat a dalt i les converses just a sota. Els
                    // personatges són al directori; programats, biblioteca i feines,
                    // al menú «+»; la feina en marxa, una línia que només surt si n'hi ha.
                    if (tab == NavDest.Chats && !searching && inboxFilter == "all") {
                        item(key = "daily-summary", contentType = "today") {
                            TodayPreview(lang, avui) { vm.openVentsPanel(NavDest.Today) }
                        }
                    }
                    if (query.isBlank() && capHome && inboxFilter == "all") item { VentetRow(lang, capUi, summaries["cap"]) { vm.openVentsChat("cap") } }
                    // El Racó: la pàgina que fan els vents sols.
                    if (query.isBlank() && anyRunning) item {
                        RunningWorkLine(lang, feinaBadge(0, windTasks)) { vm.go(Screen.Feina) }
                    }
                    /** Fila amb favorit: estrella viva si hi és, i el menú llarg la marca. */
                    @Composable
                    fun InboxRow(entry: VentsInboxRow, showSectionHeader: String?) {
                        if (showSectionHeader != null) {
                            Text(showSectionHeader, color = Muted, style = GregalType.overline,
                                modifier = Modifier.padding(start = 20.dp, top = 18.dp, bottom = 4.dp))
                        }
                        val topic = entry.history
                        if (topic != null) {
                            val wind = entry.members.first()
                            ConversationRow(entry.title, entry.preview, Color(wind.argb), wind.faceStyle,
                                timestamp = entry.timestamp, lang = lang, draft = entry.draft,
                                unreadCount = unreadRows[entry.key] ?: 0,
                                onClick = { vm.resumeWindThread(topic.wind, topic.name) })
                            return
                        }
                        val id = entry.key.substringAfter(':')
                        val group = entry.key.startsWith("rot:")
                        val thinking = if (group) id in rBusy else id in busy
                        val unread = entry.key in unreadRows
                        val face = entry.members.firstOrNull()
                        // Un vent que espera el teu permís no «treballa»: la fila ho diu, com al web.
                        val asksNow by vm.windAsks.collectAsState()
                        val waiting = !group && id in remember(asksNow) { waitingWinds(asksNow) }
                        val mood = if (waiting) WindMood.WAITING else if (thinking) {
                            // Only this row observes its mood, not the timestamps and progress of every turn.
                            val activeMood by remember(live, id) {
                                derivedStateOf(structuralEqualityPolicy()) { live.value[id]?.mood }
                            }
                            activeMood
                        } else if (unread) WindMood.NEWS else null
                        ConversationRow(entry.title, entry.preview, face?.let { Color(it.argb) } ?: Sea,
                            face?.faceStyle ?: WindStyle(), faces = if (group) entry.members else emptyList(),
                            draft = entry.draft,
                            busy = thinking && !waiting, mood = mood,
                            unreadCount = unreadRows[entry.key] ?: 0,
                            timestamp = entry.timestamp,
                            favorite = entry.key in wmeta.favorites,
                            onFavorite = { vm.toggleFavorite(entry.key) },
                            onClick = { vm.openVentsChat(entry.key) },
                            onLongClick = {
                                if (group) rotllanes.firstOrNull { it.id == id }?.let { rowTarget = RowTarget.Rot(it) }
                                else face?.let { rowTarget = RowTarget.Dm(it) }
                            }, lang = lang)
                    }

                    val rows = inbox.filter { row ->
                        when (inboxFilter) {
                            "pinned" -> row.key in wmeta.favorites
                            "unread" -> row.key in unreadRows
                            "groups" -> row.key.startsWith("rot:")
                            "code" -> false
                            else -> true
                        }
                    }
                    // Les converses de Codi, a la mateixa llista (abans en un altre mode).
                    val codeRows = if (inboxFilter == "all" || inboxFilter == "code") codeInbox(sessions, query) else emptyList()
                    if (rows.isEmpty() && codeRows.isEmpty()) item {
                        if (query.isBlank() && inboxFilter == "unread") EmptyInboxFilter(lang, "unread", ventsCopy(lang, "all")) { inboxFilter = "all" }
                        else if (query.isBlank() && inboxFilter == "code") EmptyInboxFilter(lang, "code", codeNewLabel(lang)) { vm.codeInVents() }
                        else if (query.isBlank() && inboxFilter == "groups") EmptyInboxFilter(lang, "groups", tr(lang, "app.shared.new")) { sharedCreate = true }
                        // Compte nou, sense cap vent: la benvinguda amb la colla del dia a dia.
                        else if (query.isBlank() && winds.isEmpty()) VentsWelcome(vm, lang)
                        else if (query.isBlank()) VentsEmpty(lang, true)
                        else Column(Modifier.fillMaxWidth().padding(32.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text(tr(lang, "app.vents.searchEmpty"), color = Ink, fontWeight = FontWeight.SemiBold)
                            Text(tr(lang, "app.vents.searchEmptyHelp"), color = Muted, fontSize = GregalSize.body)
                        }
                    }
                    // Les converses de veritat primer; els vents amb qui encara no
                    // has parlat, a sota amb el seu títol. Abans tot anava barrejat i
                    // una fila «Xaloc · Música» semblava una conversa buida.
                    if (inboxFilter !in listOf("unread", "code", "pinned")) sharedChatRows(
                        sharedChats.filter { query.isBlank() || it.name.contains(query, ignoreCase = true) },
                        sharedBusy, lang) { vm.openVentsChat("shared:$it") }
                    val firstIdle = rows.indexOfFirst { !it.hasMessages }
                    val idleKey = if (query.isBlank() && firstIdle > 0) rows[firstIdle].key else null
                    // Grups: favorits a dalt, després les seccions temàtiques, i la
                    // resta a baix; dins de cada grup, la més recent primer.
                    val grouped = if (query.isBlank()) groupInbox(rows, wmeta, lang) else null
                    if (grouped != null && (grouped.size > 1 || wmeta.sections.isNotEmpty())) {
                        grouped.forEach { g ->
                            item(key = "hdr:" + g.header) {
                                InboxHeader(g.header, count = g.rows.size, favorite = g.isFavorites, lang = lang, onAddSection = { sectionPicker = true })
                            }
                            items(g.rows, key = { it.key }) { entry ->
                                if (entry.key == idleKey) InboxDivider(lang)
                                InboxRow(entry, null)
                            }
                        }
                    } else {
                        items(rows, key = { it.key }) { entry ->
                            if (entry.key == idleKey) InboxDivider(lang)
                            InboxRow(entry, null)
                        }
                    }
                    codeChatRows(codeRows, lang, max = if (inboxFilter == "code") Int.MAX_VALUE else 5,
                        onOpen = { vm.resumeSession(it) }, onAll = { vm.go(Screen.Sessions); vm.loadSessions() }, working = remote.code)
                }
            }
        }
    }
    // Explora puja des de baix, a sobre de qualsevol part (ara s'obre des del calaix): abans
    // s'obria enmig de la capçalera i empenyia tot cap avall.
    if (exploreOpen) ModalBottomSheet(onDismissRequest = { exploreOpen = false }, containerColor = SuperficieOpaca) {
        Column(Modifier.verticalScroll(rememberScrollState()).padding(bottom = 16.dp).testTag("explore-sheet")) {
            VentsExploreSheet(lang, pluginOn("corner"), pluginOn("games"),
                onCorner = { cornerOpen = true; exploreOpen = false },
                onGames = { gamesOpen = true; exploreOpen = false },
                onLibrary = { libraryOpen = true; openLibrary(); exploreOpen = false },
                onSaved = { exploreOpen = false; vm.go(Screen.Desat) },
                onWiki = { wikiOpen = true; exploreOpen = false },
                onRules = { rulesOpen = true; exploreOpen = false },
                onFes = { fesOpen = true; exploreOpen = false },
                onApres = { apresOpen = true; exploreOpen = false },
                onCrew = { vm.openCrew(); exploreOpen = false },
                onWorkspace = { exploreOpen = false; vm.go(Screen.Carpeta) })
        }
    }
    if (libraryOpen) WindLibraryDialog(vm, lang) { libraryOpen = false }
    if (sharedCreate) SharedChatCreator(vm, lang, winds, onClose = { sharedCreate = false }) { vm.openVentsChat("shared:$it") }
    if (tidyOpen) TidySheet(vm, lang) { tidyOpen = false }
    SharedInvitePopup(vm, lang) { vm.openVentsChat("shared:$it") }
    if (programatsOpen) ProgramatsDialog(vm, lang) { programatsOpen = false }
    if (rulesOpen) RulesDialog(conn, lang) { rulesOpen = false }
    if (apresOpen) ApresDialog(conn, lang) { apresOpen = false }
    // Fes: la plantilla va a Gregal en el seu fil (com quan hi escrius).
    if (fesOpen) FesDialog(lang, onSend = { msg -> vm.openVentsChat("wind:gregal"); vm.sendWindMessage("gregal", msg) }) { fesOpen = false }
    if (watchHome) ResponsabilitatsSheet(conn, lang, winds) { watchHome = false }
    if (homeProfile) VentetProfile(vm, lang) { homeProfile = false }
    // «Què pot fer Gregal»: la primera vegada que hi ha Gregal, i des del menú.
    val guideWind = winds.firstOrNull { it.id == "gregal" }
    val guidePrefs = androidx.compose.ui.platform.LocalContext.current.getSharedPreferences("gregal_guide", android.content.Context.MODE_PRIVATE)
    LaunchedEffect(guideWind != null) {
        if (guideWind != null && !guidePrefs.getBoolean("seen", false)) guideOpen = true
    }
    if (guideOpen) GregalGuide(lang, guideWind?.let { Color(it.argb) } ?: Sea,
        onTry = { text -> vm.openVentsPanel(null); vm.sendWindMessage(guideWind?.id ?: "gregal", text) }) {
        guideOpen = false; guidePrefs.edit().putBoolean("seen", true).apply()
    }
    if (homeComputer) OrdinadorSheet(conn, lang, Color(capUi.state.argb)) { homeComputer = false }
    if (cornerOpen) CornerDialog(vm, lang) { cornerOpen = false }
    if (gamesOpen) GamesDialog(vm, lang) { gamesOpen = false }
    if (wikiOpen) WikiDialog(vm, lang) { wikiOpen = false }
    // Triar o crear una secció temàtica: des del botó de la capçalera dels
    // favorits (secció nova) o des del menú llarg d'una fila (afegir-hi).
    if (sectionPicker) SectionPickerDialog(vm, lang, sectionTargetKey) { sectionPicker = false; sectionTargetKey = null }
    // «Resumeix a la wiki» des d'un xat: confirmació + estat en viu i avís en acabar.
    wikiFromChat?.let { target ->
        AlertDialog(
            onDismissRequest = { if (!wikiBusy) wikiFromChat = null },
            title = { Text(tr(lang, "app.wiki.summarize")) },
            text = { Text(if (wikiBusy) tr(lang, "app.wiki.summarizing") else tr(lang, "app.wiki.emptyHelp"), color = if (wikiBusy) Muted else Tinta) },
            confirmButton = {
                TextButton(enabled = !wikiBusy, onClick = {
                    vm.summarizeToWiki(target.windId, target.rotId) { ok ->
                        if (ok) vm.notify(tr(lang, "app.wiki.summarizeDone"))
                    }
                    wikiFromChat = null
                }) { Text(tr(lang, "app.wiki.summarize"), color = Sea) }
            },
            dismissButton = { TextButton(enabled = !wikiBusy, onClick = { wikiFromChat = null }) { Text("✕", color = Muted) } },
        )
    }
    profile?.let { w -> WindProfileDialog(vm, lang, w) { profile = null } }
    rowTarget?.let { t ->
        ChatRowDialog(vm, lang, t, onToSection = { key -> sectionTargetKey = key; sectionPicker = true }) { rowTarget = null }
    }
}

/** L'estat d'un vent en paraules (mai només amb la insígnia); null si està en repòs. */
internal fun windStateLabel(lang: String, mood: WindMood, busy: Boolean): String? = when (mood) {
    WindMood.SEARCHING -> tr(lang, "app.vents.gridSearching")
    WindMood.READING -> if (lang == "en") "reading…" else "està llegint…"
    WindMood.WRITING -> tr(lang, "app.vents.gridWriting")
    WindMood.WORKING -> tr(lang, "app.vents.gridWorking")
    WindMood.DISCUSSING -> tr(lang, "app.vents.gridDiscussing")
    WindMood.NEWS -> tr(lang, "app.vents.gridNews")
    WindMood.WAITING -> if (lang == "en") "waiting for you" else "t'espera"
    else -> if (busy) tr(lang, "app.vents.gridThinking") else null
}

/** Una sola fila de mascotes: les converses sempre queden al primer viewport. */
@Composable
internal fun VentsCrew(
    lang: String, winds: List<Wind>, busy: Set<String>,
    live: Map<String, WindLive> = emptyMap(), news: Set<String> = emptySet(), onOpen: (Wind) -> Unit,
) {
    LazyRow(
        modifier = Modifier.fillMaxWidth().testTag("vents-strip"),
        // Columnes de 78 dp: la cinquena mascota treu mitja cara pel marge i
        // convida a lliscar (abans només en sobresortia un tros d'etiqueta).
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 4.dp),
        horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        items(winds, key = { it.id }) { w ->
            val thinking = w.id in busy
            val mood = when {
                thinking -> live[w.id]?.mood ?: WindMood.THINKING
                w.id in news -> WindMood.NEWS
                else -> WindMood.IDLE
            }
            Column(
                Modifier.width(78.dp).clip(RoundedCornerShape(18.dp))
                    .clickable { onOpen(w) }.semantics { contentDescription = w.name }
                    .padding(vertical = 4.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(5.dp),
            ) {
                WindHalo(Color(w.argb), w.faceStyle, size = 64, mood = mood, online = false, showKit = true)
                Text(w.name, color = Ink, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
                windStateLabel(lang, mood, thinking)?.let {
                    Text(it, color = Muted, fontSize = GregalSize.label, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        }
    }
}

/**
 * Primer cop (o compte nou): es pot programar sense crear cap vent. Un toc posa la
 * colla del dia a dia (compres, llibres, esports, música i organització) i
 * ja es pot parlar; qui vulgui, en crea un de seu.
 */
@Composable
private fun VentsWelcome(vm: GregalViewModel, lang: String) {
    val squads by vm.squads.collectAsState()
    val user by vm.usuari.collectAsState()
    var activating by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { vm.loadSquads() }
    val daily = squads.firstOrNull { it.id == "daily" }
    Column(Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 24.dp),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(14.dp)) {
        if (daily == null) WindHalo(Color(0xFFFFB45C), windStyleOf(null).copy(windId = "gregal"), size = 136, clay = true)
        Text(if (user.isNotBlank()) tr(lang, "app.vents.welcomeHi", user) else tr(lang, "app.vents.welcomeHiAnon"),
            color = Ink, fontSize = GregalSize.display, fontWeight = FontWeight.ExtraBold, textAlign = TextAlign.Center)
        val en = lang == "en"
        Text(if (daily != null) tr(lang, "app.vents.welcomeBody")
            else if (en) "Create an assistant to chat with or open a project to build an app."
            else "Crea un assistent per conversar o obre un projecte per fer una aplicació.",
            color = Muted, fontSize = GregalSize.body, lineHeight = 21.sp, textAlign = TextAlign.Center)
        if (daily != null) Surface(shape = RoundedCornerShape(26.dp), color = SeaSoft(0.09f),
            border = androidx.compose.foundation.BorderStroke(1.dp, Sea.copy(alpha = 0.30f)), modifier = Modifier.fillMaxWidth()) {
            Column(Modifier.padding(18.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceEvenly) {
                    daily.members.take(5).forEach { m ->
                        Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            WindHalo(accent = Color(windArgb(m.color)), style = windStyleOf(m.style).copy(kit = m.key, character = studioCharacter(m.name)), size = 50, mood = WindMood.HAPPY)
                            Text(m.name, color = Ink, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold, maxLines = 1)
                        }
                    }
                }
                Text(if (lang == "ca") daily.members.joinToString(" · ") { it.ca } else daily.members.joinToString(" · ") { it.en },
                    color = Muted, fontSize = GregalSize.caption, textAlign = TextAlign.Center, lineHeight = 16.sp)
                androidx.compose.material3.Button(onClick = {
                    activating = true
                    vm.activateSquad(daily.id, lang) { activating = false }
                }, enabled = !activating, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth().height(50.dp)) {
                    if (activating) TypingDots(Ink) else Text(tr(lang, "app.vents.welcomeStart"), fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
                }
            }
        }
        if (daily == null) {
            androidx.compose.material3.Button(onClick = { vm.showWindCreator(true) },
                colors = androidx.compose.material3.ButtonDefaults.buttonColors(containerColor = Color(0xFF00776F), contentColor = Color.White),
                modifier = Modifier.fillMaxWidth().heightIn(min = 50.dp), shape = RoundedCornerShape(16.dp)) {
                Text(if (en) "Create an assistant" else "Crea un assistent")
            }
        } else androidx.compose.material3.TextButton(onClick = { vm.showWindCreator(true) }) {
            Text(tr(lang, "app.vents.welcomeOwn"), color = Sea, fontSize = GregalSize.body)
        }
        androidx.compose.material3.OutlinedButton(onClick = { vm.codeInVents() },
            modifier = Modifier.fillMaxWidth().heightIn(min = 50.dp), shape = RoundedCornerShape(16.dp)) {
            Text(codeNewLabel(lang), color = Ink)
        }
    }
}

@Composable
private fun VentsEmpty(lang: String, conversations: Boolean) {
    Column(Modifier.fillMaxWidth().padding(horizontal = 32.dp, vertical = 30.dp),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(12.dp)) {
        // Trio de cares flotants: el buit també somriu.
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(2.dp)) {
            // Els colors del tema (accent, sorra i aqua): els pastels fixos
            // d'abans quedaven esvaïts damunt del tema clar.
            Box(Modifier.offset(x = 12.dp)) { WindHalo(Sea, windStyleOf("esn").copy(character = "mestral"), size = 62) }
            Box(Modifier.offset(y = (-10).dp)) { WindHalo(Sand, windStyleOf("bsn").copy(character = "gregal"), size = 90) }
            Box(Modifier.offset(x = (-12).dp)) { WindHalo(Onada, windStyleOf("pso").copy(character = "xaloc"), size = 62) }
        }
        Text(tr(lang, if (conversations) "app.vents.emptyTitle" else "app.company.windEmptyTitle"), color = Ink,
            fontSize = GregalSize.title, fontWeight = FontWeight.ExtraBold, textAlign = TextAlign.Center)
        Text(tr(lang, if (conversations) "app.vents.emptyBody" else "app.company.windEmptyBody"), color = Muted,
            fontSize = GregalSize.body, textAlign = TextAlign.Center)
    }
}

/**
 * La colla que ja tens ha crescut (p. ex. la de cada dia amb Llevantada i
 * Oreig): una targeta petita amb les cares i «Afegeix-los». Els que ja tenien
 * la colla no els reben sols.
 */
@Composable
private fun NewCrewMembersCard(vm: GregalViewModel, lang: String) {
    val squads by vm.squads.collectAsState()
    val winds by vm.winds.collectAsState()
    var adding by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { vm.loadSquads() }
    val (squad, missing) = remember(squads, winds) { missingSquadMembers(squads, winds) } ?: return
    val names = missing.map { m -> m.name + " (" + (if (lang == "ca") m.ca else m.en).lowercase() + ")" }
    val joined = if (names.size == 1) names[0] else names.dropLast(1).joinToString(", ") + tr(lang, "app.crew.newAnd") + names.last()
    Surface(shape = RoundedCornerShape(20.dp), color = SeaSoft(0.08f),
        border = androidx.compose.foundation.BorderStroke(1.dp, Sea.copy(alpha = 0.30f)),
        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 5.dp).testTag("crew-new")) {
        Row(Modifier.padding(horizontal = 12.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Row(horizontalArrangement = Arrangement.spacedBy((-10).dp)) {
                missing.take(3).forEach { m ->
                    WindHalo(accent = Color(windArgb(m.color)), style = windStyleOf(m.style).copy(kit = m.key, character = studioCharacter(m.name)), size = 34, mood = WindMood.HAPPY, showKit = false)
                }
            }
            Text(tr(lang, "app.crew.newMembers", joined), color = Ink, style = GregalType.bodySmall, modifier = Modifier.weight(1f))
            androidx.compose.material3.TextButton(onClick = {
                adding = true
                vm.activateSquad(squad.id, lang) { adding = false; vm.loadSquads() }
            }, enabled = !adding) {
                if (adding) TypingDots(Sea) else Text(tr(lang, "app.crew.addThem"), color = Sea, fontWeight = FontWeight.SemiBold)
            }
        }
    }
}

/** Colles predefinides: targeta que activa els especialistes que falten. */
@Composable
private fun SquadsRow(vm: GregalViewModel, lang: String) {
    val squads by vm.squads.collectAsState()
    val winds by vm.winds.collectAsState()
    var expanded by remember { mutableStateOf(false) }
    var activating by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(Unit) { vm.loadSquads() }
    if (squads.isEmpty()) return
    Surface(
        shape = RoundedCornerShape(20.dp),
        color = SeaSoft(0.08f),
        border = androidx.compose.foundation.BorderStroke(1.dp, Sea.copy(alpha = 0.30f)),
        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 5.dp)
            .clip(RoundedCornerShape(20.dp)).clickable { expanded = !expanded },
    ) {
        Column(Modifier.padding(horizontal = 12.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                // Icona de 44 dp (la de 64 dels estats buits feia la targeta el doble d'alta).
                TintedIcon(Icons.Rounded.Groups, Sea, box = 44.dp, glyph = 22.dp)
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    Text(tr(lang, "app.vents.squads"), style = GregalType.heading, color = Ink)
                    Text(tr(lang, "app.vents.squadsHelp"), style = GregalType.bodySmall, color = Muted, maxLines = 2, overflow = TextOverflow.Ellipsis)
                }
                Icon(if (expanded) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore,
                    contentDescription = null, tint = Muted, modifier = Modifier.size(20.dp))
            }
            if (expanded) {
                squads.forEach { s ->
                    val have = s.members.count { m -> winds.any { w -> w.specialty == m.key && w.id.startsWith("w-") } }
                    val done = have == s.members.size
                    Row(
                        Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp))
                            .background(Superficie.copy(alpha = 0.7f))
                            .clickable(enabled = !done && activating == null) {
                                activating = s.id
                                vm.activateSquad(s.id, lang) { activating = null }
                            }
                            .padding(horizontal = 10.dp, vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(10.dp),
                    ) {
                        // Mini preview de les cares dels membres.
                        Row(horizontalArrangement = Arrangement.spacedBy((-10).dp)) {
                            s.members.take(5).forEach { m ->
                                WindHalo(accent = Color(windArgb(m.color)), style = windStyleOf(m.style).copy(kit = m.key, character = studioCharacter(m.name)), size = 34, mood = WindMood.HAPPY)
                            }
                        }
                        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(1.dp)) {
                            Text(if (lang == "ca") s.ca else s.en, fontSize = GregalSize.body, fontWeight = FontWeight.Bold, color = Ink)
                            Text(
                                if (done) tr(lang, "app.vents.squadDone", s.members.size)
                                else tr(lang, "app.vents.squadCount", have, s.members.size),
                                fontSize = GregalSize.caption, color = Muted,
                            )
                        }
                        if (done) Text("✓", color = Sea, fontSize = GregalSize.large, fontWeight = FontWeight.Bold)
                        else if (activating == s.id) TypingDots(Sea)
                    }
                }
            }
        }
    }
}

/** ARGB d'un color hex del servidor (#RRGGBB). */
private fun windArgb(hex: String): Long = runCatching {
    val v = hex.removePrefix("#")
    (0xFF000000L or v.toLong(16))
}.getOrDefault(0xFFBFCCA8L)

/** Model per defecte dels vents: fila + diàleg amb el catàleg del servidor. */
@Composable
private fun WindsModelRow(vm: GregalViewModel, lang: String) {
    val windsModel by vm.windsModel.collectAsState()
    var picker by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { vm.loadModels() }
    Surface(
        shape = RoundedCornerShape(20.dp),
        color = SeaSoft(0.08f),
        border = androidx.compose.foundation.BorderStroke(1.dp, Sea.copy(alpha = 0.30f)),
        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 5.dp)
            .clip(RoundedCornerShape(20.dp)).clickable(onClick = { picker = true }),
    ) {
        Row(
            Modifier.padding(horizontal = 12.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            TintedIcon(Icons.Rounded.AutoAwesome, Sea, box = 44.dp, glyph = 22.dp)
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(tr(lang, "app.vents.defaultModel"), style = GregalType.heading, color = Ink)
                Text(
                    // El nom bonic, com al compositor i a la barra de dalt;
                    // aquí hi sortia l'identificador sencer («zen/deepseek-v4.1-flash»).
                    prettyModelName(windsModel).ifBlank { tr(lang, "app.vents.defaultModelSameAsWork") },
                    style = GregalType.bodySmall, color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
    if (picker) WindsModelDialog(vm, lang) { picker = false }
}

@Composable
private fun WindsModelDialog(vm: GregalViewModel, lang: String, onDismiss: () -> Unit) {
    val current by vm.windsModel.collectAsState()
    val providers by vm.providers.collectAsState()
    val models by vm.models.collectAsState()
    val meta by vm.modelMeta.collectAsState()
    var query by remember { mutableStateOf("") }
    LaunchedEffect(Unit) { vm.loadProviders(); vm.loadModels() }
    GregalDialog(onDismissRequest = onDismiss, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(shape = RoundedCornerShape(20.dp), color = Superficie, shadowElevation = 8.dp) {
            Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(tr(lang, "app.vents.pickWindsModel"), fontSize = GregalSize.large, fontWeight = FontWeight.Bold, color = Ink)
                val directory = ModelSearch(lang, query, { query = it }, providers, models, meta)
                val groups = configuredModelChoices(providers, models, query, meta, directory.filters)
                LazyColumn(Modifier.fillMaxWidth().heightIn(max = 320.dp)) {
                    if (groups.isEmpty()) item {
                        Text(directory.emptyLabel(lang, query), Modifier.padding(12.dp), color = Muted)
                    }
                    groups.forEach { (provider, choices) ->
                        item(key = "provider:$provider") { ModelProviderHeader(provider, choices.size) }
                        items(choices, key = { it.ref }) { c ->
                            ModelChoiceRow(lang, c, directory, meta.capsOf(c.provider, c.model), picked = c.ref == current,
                                onClick = { vm.setWindsModel(c.ref); onDismiss() })
                        }
                    }
                }
            }
        }
    }
}

/**
 * Qui et respon en aquest xat: el model per defecte dels vents (primer) o un altre
 * només per a aquesta conversa. El que tries aquí també es pot fer el per defecte.
 */
@Composable
internal fun WindChatModelDialog(vm: GregalViewModel, lang: String, windId: String, windName: String, onDismiss: () -> Unit) {
    val providers by vm.providers.collectAsState()
    val models by vm.models.collectAsState()
    val meta by vm.modelMeta.collectAsState()
    val chatModels by vm.windChatModel.collectAsState()
    val windsDefault by vm.windsModel.collectAsState()
    val workModel by vm.workModel.collectAsState()
    val default = windsDefault.ifBlank { workModel }
    val picked = chatModels[windId].orEmpty()
    var query by remember { mutableStateOf("") }
    LaunchedEffect(Unit) { vm.loadProviders(); vm.loadModels() }
    GregalDialog(onDismissRequest = onDismiss, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(shape = RoundedCornerShape(20.dp), color = Superficie, shadowElevation = 8.dp,
            modifier = Modifier.padding(horizontal = 16.dp).testTag("vents-model-dialog")) {
            Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(tr(lang, "app.vents.chatModelTitle", windName), fontSize = GregalSize.large, fontWeight = FontWeight.Bold, color = Ink)
                val directory = ModelSearch(lang, query, { query = it }, providers, models, meta)
                val groups = configuredModelChoices(providers, models, query, meta, directory.filters)
                LazyColumn(Modifier.fillMaxWidth().heightIn(max = 360.dp)) {
                    if (query.isBlank() && directory.filters == ModelFilters()) item(key = "default") {
                        Row(
                            Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp))
                                .clickable(onClick = { vm.setWindChatModel(windId, ""); onDismiss() })
                                .padding(horizontal = 12.dp, vertical = 10.dp).testTag("vents-model-default"),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                                Text(tr(lang, "app.vents.chatModelDefaultRow"), color = Ink, fontSize = GregalSize.body,
                                    fontWeight = if (picked.isBlank()) FontWeight.SemiBold else FontWeight.Normal)
                                Text(prettyModelName(default), color = Muted, fontSize = GregalSize.caption,
                                    maxLines = 2, overflow = TextOverflow.Ellipsis)
                            }
                            if (picked.isBlank()) Icon(Icons.Rounded.Check, null, tint = Sea, modifier = Modifier.size(16.dp))
                        }
                    }
                    if (query.isBlank() && directory.filters == ModelFilters() && picked.isNotBlank() && picked != default) item(key = "make-default") {
                        TextButton(onClick = { vm.setWindsModel(picked); vm.setWindChatModel(windId, ""); onDismiss() }) {
                            Text(tr(lang, "app.vents.chatModelMakeDefault"), color = Sea, fontSize = GregalSize.caption)
                        }
                    }
                    if (groups.isEmpty()) item {
                        Text(directory.emptyLabel(lang, query), Modifier.padding(12.dp), color = Muted)
                    }
                    groups.forEach { (provider, choices) ->
                        item(key = "provider:$provider") { ModelProviderHeader(provider, choices.size) }
                        items(choices, key = { "m:" + it.ref }) { c ->
                            // Només per a aquest xat: el per defecte no canvia.
                            ModelChoiceRow(lang, c, directory, meta.capsOf(c.provider, c.model), picked = c.ref == picked,
                                onClick = { vm.setWindChatModel(windId, if (c.ref == default) "" else c.ref); onDismiss() },
                                modifier = Modifier.testTag("vents-model-row"))
                        }
                    }
                }
            }
        }
    }
}

/** Quina fila de la llista s'està editant: DM amb un vent o rotllana. */
private sealed interface RowTarget {
    data class Dm(val wind: Wind) : RowTarget
    data class Rot(val rot: Rotllana) : RowTarget
}

/** Accions d'una fila de la llista: canviar el nom o esborrar el xat. */
@Composable
private fun ChatRowDialog(vm: GregalViewModel, lang: String, target: RowTarget, onToSection: (String) -> Unit, onClose: () -> Unit) {
    var mode by remember(target) { mutableStateOf(0) } // 0 menú, 1 nom, 2 confirmar
    val currentName = when (target) {
        is RowTarget.Dm -> target.wind.name
        is RowTarget.Rot -> target.rot.name
    }
    var name by remember(target) { mutableStateOf(currentName) }
    val deleteLabel = tr(lang, if (target is RowTarget.Dm) "app.vents.chatClear" else "app.vents.chatDeleteRot")
    val confirmText = tr(
        lang,
        if (target is RowTarget.Dm) "app.vents.chatConfirmClear" else "app.vents.chatConfirmDeleteRot",
        currentName,
    )
    GregalDialog(onDismissRequest = onClose) {
        Surface(shape = RoundedCornerShape(20.dp), color = Superficie, shadowElevation = 6.dp) {
            Column(Modifier.padding(horizontal = 20.dp, vertical = 16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(currentName, fontSize = GregalSize.large, fontWeight = FontWeight.ExtraBold, color = Ink,
                    maxLines = 1, overflow = TextOverflow.Ellipsis)
                when (mode) {
                    1 -> {
                        OutlinedTextField(
                            value = name, onValueChange = { name = it },
                            label = { Text(tr(lang, "app.vents.chatNameLabel")) },
                            singleLine = true, shape = RoundedCornerShape(14.dp),
                            modifier = Modifier.fillMaxWidth(),
                        )
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                            TextButton(onClick = onClose) { Text(tr(lang, "app.vents.chatCancel")) }
                            TextButton(onClick = {
                                when (target) {
                                    is RowTarget.Dm -> vm.renameWind(target.wind, name)
                                    is RowTarget.Rot -> vm.renameRotllana(target.rot, name)
                                }
                                onClose()
                            }) { Text(tr(lang, "app.vents.chatSave")) }
                        }
                    }
                    2 -> {
                        Text(confirmText, fontSize = GregalSize.body, color = Tinta)
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                            TextButton(onClick = onClose) { Text(tr(lang, "app.vents.chatCancel")) }
                            TextButton(onClick = {
                                when (target) {
                                    is RowTarget.Dm -> vm.clearWindChat(target.wind.id)
                                    is RowTarget.Rot -> vm.deleteRotllana(target.rot.id)
                                }
                                onClose()
                            }) { Text(tr(lang, "app.vents.chatDelete"), color = MaterialTheme.colorScheme.error) }
                        }
                    }
                    else -> {
                        val sectionKey = when (target) {
                            is RowTarget.Dm -> "wind:" + target.wind.id
                            is RowTarget.Rot -> "rot:" + target.rot.id
                        }
                        val meta by vm.windsMeta.collectAsState()
                        TextButton(onClick = { vm.toggleFavorite(sectionKey); onClose() }, modifier = Modifier.fillMaxWidth()) {
                            Text(ventsCopy(lang, if (sectionKey in meta.favorites) "removeFavorite" else "addFavorite"),
                                modifier = Modifier.fillMaxWidth())
                        }
                        TextButton(
                            onClick = { mode = 1 },
                            modifier = Modifier.fillMaxWidth(),
                            contentPadding = PaddingValues(vertical = 10.dp),
                        ) { Text(tr(lang, "app.vents.chatRename"), modifier = Modifier.fillMaxWidth()) }
                        TextButton(
                            onClick = { onToSection(sectionKey); onClose() },
                            modifier = Modifier.fillMaxWidth(),
                            contentPadding = PaddingValues(vertical = 10.dp),
                        ) { Text(tr(lang, "app.vents.toSection"), modifier = Modifier.fillMaxWidth()) }
                        TextButton(
                            onClick = { mode = 2 },
                            modifier = Modifier.fillMaxWidth(),
                            contentPadding = PaddingValues(vertical = 10.dp),
                        ) { Text(deleteLabel, color = MaterialTheme.colorScheme.error, modifier = Modifier.fillMaxWidth()) }
                    }
                }
            }
        }
    }
}

/** Un grup de la bústia: favorits, una secció o la resta de converses. */
internal data class InboxGroup(
    val header: String,
    val rows: List<VentsInboxRow>,
    val isFavorites: Boolean = false,
)

/**
 *parteix la bústia en grups: favorits primer, després les seccions temàtiques
 * (en l'ordre que les has creat) i al final la resta. Dins de cada grup es manté
 * l'ordre per recència. Les files d'una secció no es repeteixen a la resta.
 */
internal fun groupInbox(rows: List<VentsInboxRow>, meta: GregalApi.WindsMeta, lang: String = "ca"): List<InboxGroup> {
    val groups = mutableListOf<InboxGroup>()
    val claimed = mutableSetOf<String>()
    val favs = rows.filter { it.key in meta.favorites }
    if (favs.isNotEmpty()) {
        favs.forEach { claimed.add(it.key) }
        groups += InboxGroup(tr(lang, "app.vents.favorites"), favs, isFavorites = true)
    }
    for (s in meta.sections) {
        val inSec = rows.filter { it.key in s.items && it.key !in claimed }
        if (inSec.isEmpty()) continue
        inSec.forEach { claimed.add(it.key) }
        groups += InboxGroup(s.name, inSec)
    }
    val rest = rows.filter { it.key !in claimed }
    if (rest.isNotEmpty()) groups += InboxGroup(tr(lang, "app.vents.allChats"), rest)
    return groups
}

/** Capçalera d'un grup de la bústia: títol, compte i (als favorits) crear secció. */
@Composable
internal fun InboxHeader(title: String, count: Int, favorite: Boolean = false, lang: String = "ca", onAddSection: () -> Unit = {}) {
    Row(
        Modifier.fillMaxWidth().padding(start = 20.dp, end = 12.dp, top = 18.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(title, color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold,
            modifier = Modifier.weight(1f))
        if (favorite) IconButton(onClick = onAddSection) {
            Icon(Icons.Rounded.Folder, tr(lang, "app.vents.newSection"), tint = Muted, modifier = Modifier.size(16.dp))
        }
    }
}

/** «Comença un xat»: el tall entre converses i vents sense parlar. */
@Composable
internal fun InboxDivider(lang: String) {
    Text(tr(lang, "app.vents.startChat"), color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold,
        modifier = Modifier.padding(start = 20.dp, top = 18.dp, bottom = 4.dp))
}

/** Fila de missatgeria, sense targeta: la mascota porta tot el color. */
@OptIn(ExperimentalFoundationApi::class)
@Composable
internal fun ConversationRow(
    title: String,
    subtitle: String,
    accent: Color,
    style: WindStyle,
    busy: Boolean = false,
    mood: WindMood? = null,
    faces: List<Wind> = emptyList(),
    timestamp: Long = 0L,
    favorite: Boolean = false,
    onFavorite: (() -> Unit)? = null,
    /** Quants missatges esperen resposta; 0 = cap insígnia. */
    unreadCount: Int = 0,
    onClick: () -> Unit,
    onLongClick: (() -> Unit)? = null,
    lang: String = "ca",
    draft: Boolean = false,
    /** Un altre avatar en lloc de la cara del vent (les converses de codi, CodeChatAvatar). */
    avatar: (@Composable () -> Unit)? = null,
) {
    val unread = mood == WindMood.NEWS
    val state = if (unread) null else windStateLabel(lang, mood ?: WindMood.IDLE, busy)
    val receipt = remember(timestamp, lang) {
        if (timestamp > 0L) inboxWhen(timestamp, lang) else ""
    }
    val waiting = mood == WindMood.WAITING
    Row(
        Modifier.fillMaxWidth().heightIn(min = 76.dp)
            .combinedClickable(onClick = onClick, onLongClick = onLongClick)
            .padding(horizontal = 14.dp, vertical = 6.dp).testTag("conversation-row"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        if (avatar != null) avatar()
        else WindHalo(accent, style, size = if (faces.size > 1) 51 else 43, mood = mood ?: WindMood.IDLE, online = false, stacked = faces.drop(1))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(title, fontSize = 16.sp, lineHeight = 21.sp, fontWeight = FontWeight.SemiBold,
                    color = Ink, maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                if (receipt.isNotBlank()) Text(receipt, color = Muted, fontSize = GregalSize.label)
            }
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(state ?: subtitle, fontSize = 15.sp,
                    color = if (waiting) WaitAmber else if (draft && state == null) Sea else Muted,
                    fontWeight = if (waiting) FontWeight.Medium else FontWeight.Normal,
                    maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                if (busy) TypingDots(Muted)
                else if (waiting) Box(Modifier.size(8.dp).background(WaitAmber, CircleShape).testTag("row-waiting"))
                else if (unread) {
                    // Amb el número: un «3» diu quants missatges t'esperen, un
                    // punt només deia que n'hi havia algun.
                    val badge = unreadBadge(unreadCount)
                    if (badge.isEmpty()) Box(Modifier.size(8.dp).background(StudioTeal, CircleShape))
                    else Surface(shape = CircleShape, color = StudioTeal) {
                        Text(
                            badge, color = Color.White, fontSize = GregalSize.label, fontWeight = FontWeight.Bold,
                            modifier = Modifier.padding(horizontal = 6.dp, vertical = 1.dp),
                        )
                    }
                }
            }
        }
        // L'estrella, al marge dret: dins de la línia del nom l'estirava i
        // separava massa el nom del text de sota.
        if (onFavorite != null && (favorite || onLongClick == null)) IconButton(
            onClick = onFavorite,
            // 48 dp (abans 36): la fila ja en fa 68, no creix, i l'estrella es toca a la primera.
            modifier = Modifier.semantics {
                contentDescription = if (favorite) ventsCopy(lang, "removeFavorite") else ventsCopy(lang, "addFavorite")
                selected = favorite
            },
        ) {
            Icon(
                if (favorite) Icons.Rounded.Star else Icons.Rounded.StarBorder,
                // L'estrella apagada en gris quedava invisible: l'accent
                // ple marca el favorit i el contorn fosc el desmarcat.
                contentDescription = null, tint = if (favorite) Ink else Muted.copy(alpha = .6f),
                modifier = Modifier.size(18.dp))
        }
    }
    HorizontalDivider(Modifier.padding(start = 86.dp, end = 16.dp), color = Ink.copy(alpha = .09f))
}

/** El xat d'un vent a pantalla completa: capçalera amb la cara, bombolles, input. */
@Composable
internal fun WindConversation(vm: GregalViewModel, lang: String, wind: Wind, onBack: () -> Unit,
    /** D'on surt la cara si s'ha obert tocant-la a la portada (FaceLanding). */
    landFrom: androidx.compose.ui.geometry.Rect? = null, onLanded: () -> Unit = {}, onWiki: () -> Unit = {}) {
    val chats by vm.windChat.collectAsState()
    val loadingChat by vm.windChatLoading.collectAsState()
    // Ocupat si el torn és d'aquest mòbil o si el servidor diu que hi treballa (un altre dispositiu, un recordatori):
    // els punts, l'estat i Atura hi surten igual, i Atura ho para al servidor.
    val localBusy by vm.windBusy.collectAsState()
    val remote by vm.remoteWorking.collectAsState()
    val busy = localBusy + remote.winds
    val resuming by vm.windResuming.collectAsState()
    val live by vm.windLive.collectAsState()
    val traces by vm.windTrace.collectAsState()
    val tracesDone by vm.windTraceDone.collectAsState()
    val tempestaOn by vm.tempesta.collectAsState()
    val turnActionsAll by vm.turnActions.collectAsState()
    val msgs = chats[wind.id].orEmpty()
    val sessions by vm.windSessions.collectAsState()
    val thread = shownThread(wind.id, vm.openWindThread(wind.id), sessions[wind.id].orEmpty())
    val pageBase = msgs.firstOrNull()?.pageStart ?: 0
    // El visor (Viewer.kt) passa d'una cosa ensenyada a l'altra d'aquesta conversa.
    ViewerItemsFrom(remember(msgs) { msgs.mapNotNull { if (it.from != "user" && !it.streaming) it.text else null } })
    val clipboard = LocalClipboardManager.current
    val drafts = vm.windDrafts
    val starting = vm.startingThread(wind.id)
    val chatFocus = androidx.compose.ui.platform.LocalFocusManager.current
    val editorFocus = remember(wind.id, thread) { androidx.compose.ui.focus.FocusRequester() }
    val keyboard = androidx.compose.ui.platform.LocalSoftwareKeyboardController.current
    val fieldState = androidx.compose.runtime.key(wind.id, thread) {
        rememberSaveable(stateSaver = TextFieldValue.Saver) {
            mutableStateOf(drafts.read(wind.id, thread) ?: TextFieldValue(""))
        }
    }
    var field by fieldState
    DisposableEffect(drafts, wind.id, thread) {
        onDispose {
            drafts.save(wind.id, thread, fieldState.value)
            chatFocus.clearFocus()
        }
    }
    val accent = Color(wind.argb)
    val winds by vm.winds.collectAsState()
    // Mencions @Nom: el desplegable segueix el cursor; en enviar,
    // si hi ha @UnAltre, la feina es deriva al seu xat (handoff).
    val mention = activeMention(field.text, field.selection.start, winds)
    // Mentrestant el vent treballa, enviar = steer: el missatge entra al
    // context del torn sense aturar-lo (el ViewModel ho decideix).
    val canSend = field.text.isNotBlank()
    var profile by remember(wind.id) { mutableStateOf(false) }
    var askTransfer by remember(wind.id) { mutableStateOf(false) }
    var showPerm by remember(wind.id) { mutableStateOf(false) }
    var sessionsOpen by remember(wind.id) { mutableStateOf(false) }
    var computerOpen by remember(wind.id) { mutableStateOf(false) }
    var whyId by remember(wind.id) { mutableStateOf("") }
    // Com es veu el xat (fons, bombolles, text) i si el vent treballa sol.
    val look by vm.chatLook.collectAsState()
    val wallStamp by vm.wallpaperStamp.collectAsState()
    val autoSet by vm.windAutonomous.collectAsState()
    val auto = WindAutonomy.isOn(autoSet, wind.id)
    var wallpaperOpen by remember(wind.id) { mutableStateOf(false) }
    var askAuto by remember(wind.id) { mutableStateOf(false) }
    val wallId = ChatLooks.wallpaperFor(look, wind.id)
    val wallPhoto = if (wallId == "photo") rememberWallpaperPhoto(wind.id, ChatLooks.photoIsOwn(look, wind.id), wallStamp) else null
    val st by vm.state.collectAsState()
    val pickDocs = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.GetMultipleContents()
    ) { uris ->
        uris.take(3).forEach { uri ->
            vm.attachDocument(uri) { path ->
                val next = appendDocMention(field.text, path)
                field = TextFieldValue(next, TextRange(next.length))
            }
        }
    }
    // Una foto: es puja i queda al camp la imatge (es veu al xat) amb la ruta.
    val pickPhoto = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.GetContent()
    ) { uri ->
        if (uri != null) vm.attachImage(uri) { next ->
            val txt = (next + " " + field.text).trim()
            field = TextFieldValue(txt, TextRange(txt.length))
        }
    }
    LaunchedEffect(wind.id) { vm.loadWindChat(wind.id) }
    // El separador de novetats no canvia la posició inicial del fil.
    val newMarks by vm.windNew.at.collectAsState()
    val newFrom = newMarks[wind.id]?.minus(pageBase)
    val ready = msgs.isNotEmpty() && !vm.windNew.pending(wind.id)
    val listState = rememberChatList("wind:" + wind.id, ready, thread)
    ChatPages(listState, vm, false, wind.id, msgs.firstOrNull(), lang)
    val chatConn by vm.conn.collectAsState()
    ThreadReadEffect(vm, wind.id, thread, msgs)
    var shareTarget by remember { mutableStateOf<ShareTarget?>(null) }
    shareTarget?.let { t -> ShareSheet(vm, lang, t, onDismiss = { shareTarget = null }) }
    ChatMessageFocus("wind:${wind.id}", listState, msgs)
    val follow = rememberChatFollow(listState, wind.id, msgs.indexOfLast { it.from == "user" }.takeIf { it >= 0 }?.plus(pageBase), wind.id in busy && msgs.isNotEmpty())
    FollowChatJump(vm, "wind:" + wind.id, follow)
    var liveFrom by remember(wind.id) { mutableIntStateOf(Int.MAX_VALUE) }
    LaunchedEffect(wind.id, msgs.size) { if (msgs.isNotEmpty() && liveFrom == Int.MAX_VALUE) liveFrom = pageBase + msgs.size }
    // Tirades de respostes consultades obertes; clau: l'índex del primer missatge.
    val openConsults = remember(wind.id, thread) { mutableStateListOf<Int>() }
    // Rastres oberts (el punt o «N passos»); clau: l'id del torn, que és el mateix en directe i acabat.
    val openTraces = remember(wind.id, thread) { mutableStateListOf<Long>() }
    val toggleTrace = { id: Long -> if (id in openTraces) openTraces.remove(id) else openTraces.add(id); Unit }

    val isBusy = busy.contains(wind.id)
    val asks by vm.windAsks.collectAsState()
    // Encàrrecs del vent: en marxa, cada 5 s; quiet, cada minut.
    val encarrecsAll by vm.encarrecs.collectAsState()
    val encarrecs = remember(encarrecsAll[wind.id]) { EncarrecLogic.visible(encarrecsAll[wind.id].orEmpty(), System.currentTimeMillis()) }
    val encarrecLive = encarrecs.any { EncarrecLogic.active(it.state) }
    LifecyclePoll(wind.id, encarrecLive, isBusy) {
        while (true) { vm.loadEncarrecs(wind.id); kotlinx.coroutines.delay(if (encarrecLive || isBusy) 5_000 else 60_000) }
    }
    // El rastre dels que treballen (què pensa, quines eines fa servir), cada 3 s
    // i només el que és nou; el d'un d'acabat que encara en té, un cop.
    val encarrecTraces by vm.encarrecTraces.collectAsState()
    val openEncarrecs = remember(wind.id) { mutableStateListOf<String>() }
    val tracedNow = encarrecs.filter { it.trace && EncarrecLogic.active(it.state) }.map { it.id }
    LifecyclePoll(wind.id, tracedNow) {
        if (tracedNow.isNotEmpty()) while (true) { tracedNow.forEach { vm.loadEncarrecTrace(it) }; kotlinx.coroutines.delay(3_000) }
    }
    val tracedDone = encarrecs.filter { it.trace && !EncarrecLogic.active(it.state) }.map { it.id }
    LaunchedEffect(wind.id, tracedDone) { tracedDone.filter { it !in encarrecTraces }.forEach { vm.loadEncarrecTrace(it, last = true) } }
    // «Fet» des que acaba un torn fins que tornes a escriure (un torn nou) o surts.
    var done by remember(wind.id, thread) { mutableStateOf(false) }
    var wasBusy by remember(wind.id, thread) { mutableStateOf(isBusy) }
    val perch = remember(wind.id) { WindPerch() }
    // Fora dels efectes: si el torn torna a començar a mig gest, el gest acaba igualment i no queda glaçat.
    val scope = rememberCoroutineScope()
    // El vent reacciona amb el cos: assenteix quan envies i, en acabar el torn, s'hi acosta o fa que no.
    fun react(event: WindEvent) { scope.launch { perch.react(windReaction(event)) } }
    val haptic = androidx.compose.ui.platform.LocalHapticFeedback.current
    val sent = {
        haptic.performHapticFeedback(androidx.compose.ui.hapticfeedback.HapticFeedbackType.TextHandleMove)
        follow.send(); react(WindEvent.SENT)
    }
    LaunchedEffect(wind.id, thread, isBusy) {
        if (wasBusy && !isBusy) {
            val event = windTurnEvent(msgs)
            done = event != null
            event?.let { react(it) }
        }
        if (isBusy) done = false
        wasBusy = isBusy
    }
    val wash = windWash(accent, Pagina)
    // Fons pla (sense imatge): el vel de la capçalera es fa amb el mateix color i
    // la llista estalvia la capa fora de pantalla a cada fotograma.
    val flatWall = wallId == "none" || wallId == "photo" && wallPhoto == null
    // A direct turn can also appear in the server's task list before its
    // first token. Only one owner renders progress and handles Stop.
    val here = EncarrecLogic.here(encarrecs, thread)
    val stopHere: () -> Unit = { here?.let { vm.encarrecAction(wind.id, it.id, "stop") } ?: vm.cancelWindTurn(wind.id) }
    val followingTask = here != null && wind.id !in localBusy && wind.id !in resuming && msgs.none { it.streaming }
    val stopped by vm.stoppedWind.collectAsState()
    val stoppedHere = !isBusy && stopped?.matches(wind.id, thread, msgs) == true
    val threadAsks = asksForThread(asks, thread)
    val chatState = windChatState(wind.id, busy, threadAsks, done && !stoppedHere && msgs.isNotEmpty(),
        failed = msgs.lastOrNull()?.kind == "error", background = here?.state == "running")
    // El vent present a la cantonada; amb el fil buit ja hi ha la cara gran de benvinguda.
    val present = msgs.isNotEmpty()
    // Un torn que acaba malament: la cara s'arronsa (FAILED) en lloc de celebrar-ho (DONE).
    val turnMood = if (done && msgs.lastOrNull()?.kind == "error") WindMood.FAILED else windPresenceMood(chatState, live[wind.id]?.mood)
    Box(Modifier.fillMaxSize().background(wash).onGloballyPositioned { perch.root = it.positionInRoot() }) {
        // El fons triat (WindChatLook.kt): cap, un predefinit o una foto amb vel.
        if (wallId != "none") ChatWallpaper(wallId, accent, wallPhoto, look.veil)
        CompositionLocalProvider(LocalChatLook provides look, LocalChatOnWallpaper provides (wallId != "none" && (wallId != "photo" || wallPhoto != null))) {
        Column(Modifier.fillMaxSize()) {
        // La capçalera diu qui és; «què està fent» es diu al final del fil.
        // A la portada de Gregal la capçalera és una capa flotant (a sota): el fil hi passa per sota.
        // Missatges
        Box(Modifier.weight(1f)) {
        // Els botons d'acció de les targetes (RichCards.kt) envien el seu text al vent.
        val cardSay: (String) -> Unit = { text -> if (!busy.contains(wind.id)) { sent(); vm.sendWindMessage(wind.id, text) } }
        CompositionLocalProvider(LocalCardSay provides cardSay) {
        // Un sol lloc per «què està fent»: els punts al final del fil, amb
        // l'acció en marxa al costat («Cercant al web…»); l'humor el porta la
        // cara del xat. La capçalera i la franja de dalt ja no en diuen res.
        val liveNow = live[wind.id]
        val traceNow = traces[wind.id]
        // L'encàrrec que treballa al fil obert no és una targeta: és el «treballant» del fil.
        val hereAt = here?.let { EncarrecLogic.startedAt(it) }?.takeIf { it > 0 }
        val rows = withPendingReply(msgs, !followingTask && (isBusy || wind.id in resuming))
        // «N passos» va a l'última resposta amb aquell text (si es repeteix, no a totes).
        val traceAt = remember(rows, tracesDone) {
            val at = HashMap<Int, TurnTrace>()
            val seen = HashSet<String>()
            for (i in rows.indices.reversed()) {
                val r = rows[i]
                if (r.from != "pet" || r.streaming || r.kind == "consult" || r.kind == "progress") continue
                val k = TurnTraceLogic.key(wind.id, r.text)
                // El d'aquest dispositiu (amb el raonament) o, si no hi és, la feina que el servidor desa amb la resposta.
                if (seen.add(k)) (tracesDone[k] ?: r.work?.let { TurnTraceLogic.fromWork(k + "|work", it) })?.let { at[i] = it }
            }
            at
        }
        LazyColumn(
            Modifier.fillMaxSize().keepChatEnd(follow).then(if (flatWall) Modifier else Modifier.fadeUnderChatHeader()),
            state = listState,
            // El vent viu a la capçalera: el fil arriba fins al camp sense cap franja reservada a sota.
            contentPadding = PaddingValues(start = 12.dp, end = 12.dp, top = ChatHeaderInset, bottom = 10.dp),
            verticalArrangement = Arrangement.spacedBy(0.dp),
        ) {
            if (msgs.isEmpty()) {
                // Mentre el fil arriba del servidor, l'esquelet: ensenyar el
                // «comença la conversa» un instant i treure'l de cop feia
                // l'entrada pobra i el xat, buit.
                item {
                    // L'esquelet només si no hi ha res a ensenyar: amb la teva
                    // bombolla ja pintada (enviament optimista) taparia el que
                    // acabes d'escriure.
                    if (starting || wind.id in loadingChat && msgs.isEmpty()) ChatSkeleton(accent, Modifier.fillParentMaxHeight())
                    else if (wind.id == "gregal") {
                        if (field.text.isBlank()) GregalWelcome(lang, accent, face = {
                            WindHalo(size = 88, accent = accent, style = wind.faceStyle, mood = WindMood.HAPPY, tappable = true, clay = true)
                        }) { draft ->
                            field = TextFieldValue(draft, TextRange(draft.length))
                            editorFocus.requestFocus()
                            keyboard?.show()
                        } else GregalDraftGuide(lang, field.text, Modifier.fillParentMaxHeight()) {
                            WindHalo(size = 58, accent = accent, style = wind.faceStyle, mood = WindMood.HAPPY, clay = true)
                        }
                    }
                    else ChatEmptyState(
                        face = { WindHalo(size = 88, accent = accent, style = wind.faceStyle, mood = WindMood.HAPPY, tappable = true, clay = true) },
                        title = tr(lang, "app.vents.emptyChatTitle"),
                        hint = tr(lang, "app.company.windHello", wind.name),
                        // Una proposta es pot revisar i personalitzar abans d'enviar.
                        suggestions = if (field.text.isBlank()) windStarters(lang, wind.specialty) else emptyList(),
                        onPick = { draft ->
                            field = TextFieldValue(draft, TextRange(draft.length))
                            editorFocus.requestFocus()
                            keyboard?.show()
                        },
                    )
                }
            }
            items(rows.size, key = { idx -> pageBase + idx }, contentType = { idx -> rows[idx].from }) { idx ->
                // Les lambdes capturen el missatge, no la llista: cada fragment del
                // streaming crea una llista nova i, si la capturessin, totes les
                // bombolles visibles es tornarien a compondre, no només l'última.
                val m = rows[idx]
                // El que han respost els vents consultats (163) es plega com un debat de colla.
                val fold = if (m.kind == "consult" || m.kind == "progress") debateRunStart(rows, idx) else -1
                if (fold >= 0 && fold != idx && (pageBase + fold) !in openConsults) return@items
                if (fold == idx) {
                    val open = (pageBase + fold) in openConsults
                    // La ratlla «Nous» no pot quedar amagada dins d'una tirada plegada.
                    if (newFrom != null && (newFrom == idx || !open && newFrom in idx..debateRunEnd(rows, idx)))
                        ThreadDivider(threadCopy(lang, "new"), accent = true)
                    val toggle: () -> Unit = {
                        if (open) openConsults.remove(pageBase + fold) else openConsults.add(pageBase + fold)
                    }
                    if (m.kind == "progress") {
                        val last = debateRunEnd(rows, idx)
                        // Preserve the last public update while waiting for the
                        // next step. The final answer stays outside this fold.
                        val waiting = isBusy && last >= rows.lastIndex - 1 &&
                            rows.lastOrNull()?.let { it.kind == "progress" || it.streaming && it.text.isBlank() } == true
                        WindUpdateHeader(lang, last - idx + 1, if (waiting) rows[last].text else "", open, toggle)
                    } else DebateHeader(lang, rows, idx, winds, open, toggle)
                    if (!open) return@items
                }
                val consulted = if (m.kind == "consult") winds.firstOrNull { it.id == m.speakerId } else null
                // Aire segons bàndol: juntes les del mateix, separades en canviar. Un encàrrec
                // d'un altre vent és del vent que el demana, no teu.
                val side = { r: GregalViewModel.PetMsg -> r.by?.let { "by:" + it.id } ?: r.from }
                val prev = rows.getOrNull(idx - 1)
                val next = rows.getOrNull(idx + 1)
                val sameRun = { a: GregalViewModel.PetMsg, b: GregalViewModel.PetMsg -> side(a) == side(b) &&
                    (a.kind == "progress") == (b.kind == "progress") &&
                    !((a.kind == "consult" || b.kind == "consult") && (a.kind != b.kind || a.speakerId != b.speakerId)) }
                val firstOfRun = prev == null || !sameRun(m, prev)
                // La cua i l'hora, només a l'última de la ratxa (com a qualsevol missatgeria).
                val lastOfRun = next == null || !sameRun(m, next) || next.kind == "memory" || next.kind == "doc"
                val gap = chatRowGap(idx, firstOfRun, look.dense)
                // Mentre la resposta és en directe la fila només creix: el primer fotograma del text
                // (encara buit, que es revela a poc a poc) era més baix que els punts i el fil hi saltava.
                var tallest by remember { mutableIntStateOf(0) }
                if (m.kind == "memory") {
                    val facts = remember(m.text) { m.text.lines().map { it.trim() }.filter { it.isNotEmpty() } }
                    MemoryNotice(lang, facts) { vm.forgetLearned(wind.id, facts) }
                } else if (m.kind == "doc" && m.doc != null) {
                    DocCard(m.doc, lang) { vm.openDoc(m.doc) }
                } else if (m.by != null) Column(Modifier.padding(top = gap)) {
                    if (idx == newFrom) ThreadDivider(threadCopy(lang, "new"), accent = true)
                    HandoffRow(m, m.by, winds.firstOrNull { it.id == m.by.id }, lang) {
                        clipboard.setText(AnnotatedString(stripMdInline(handoffBody(m.text, m.by.name))))
                        scope.launch { vm.notify(tr(lang, "app.vents.copied")) }
                    }
                } else Column(Modifier.padding(top = gap).testTag("chat-row").then(if (!m.streaming) Modifier else Modifier
                    .heightIn(min = with(androidx.compose.ui.platform.LocalDensity.current) { tallest.toDp() })
                    .onSizeChanged { tallest = maxOf(tallest, it.height) })) {
                    if (idx == newFrom && fold != idx) ThreadDivider(threadCopy(lang, "new"), accent = true)
                    if (m.kind == "guest" && m.speakerName.isNotBlank()) GuestJoinsLine(lang, m.speakerName)
                    val cap = rememberBubbleCapture()
                    // Un torn que no ha arribat també el diu el vent (WindBubble).
                    if ((m.from == "pet" || m.kind == "error") && m.kind != "consult" && firstOfRun) WindByline(m.speakerName.ifBlank { wind.name }, accent, modifier = Modifier.padding(start = 6.dp))
                    BubbleIn("dm#${pageBase + idx}", animate = pageBase + idx >= liveFrom, mine = m.from == "user") {
                        // Abans del primer fragment, el punt i què fa, a la mateixa fila on creixerà el text.
                        if (m.streaming && m.text.isBlank()) Column {
                            val traceId = traceNow?.id ?: 0L
                            WindWorkingRow(lang, wind, accent,
                                label = TurnTraceLogic.nowLabel(lang, traceNow, liveNow, quietNow(true)),
                                startedAt = minOf(liveNow?.startedAt ?: System.currentTimeMillis(), hereAt ?: Long.MAX_VALUE),
                                steps = traceNow?.tools ?: 0,
                                draftChars = liveNow?.takeIf { it.phase == "preparing_tool" }?.draftChars ?: 0,
                                // Aturar és el botó rodó del compositor: l'«Atura» d'aquesta línia el repetia.
                                open = traceId in openTraces, onToggle = { toggleTrace(traceId) }, onStop = null,
                                asking = liveNow?.takeIf { it.phase == "tool" && it.tool.lowercase() == "wind" && !it.writing }?.asking?.firstOrNull())
                            if (traceNow != null && traceId in openTraces) TurnTracePanel(lang, accent, traceNow, live = true)
                            // Tempesta: què fa cada agent mentre treballen.
                            liveNow?.tempesta?.let { TempestaPanel(lang, it) }
                        } else Box(if (m.from != "user") cap.modifier else Modifier) {
                        WindBubble(m, consulted?.let { Color(it.argb) } ?: accent, lang = lang,
                            speaker = if (firstOfRun) consulted else null,
                            speakerName = if (firstOfRun && m.kind == "consult") consulted?.name ?: m.speakerName else "",
                            onCopy = {
                                // Prémer llarg una resposta obre «Comparteix» (Share.kt); la teva, la copia.
                                if (m.from != "user" && !m.streaming) shareTarget = ShareTarget(m.text, wind.name, cap.shot)
                                else {
                                    clipboard.setText(AnnotatedString(stripMdInline(m.text)))
                                    scope.launch { vm.notify(tr(lang, "app.vents.copied")) }
                                }
                            },
                            onContinue = if (!isBusy) ({ sent(); vm.sendWindContinue(wind.id) }) else null,
                            onRetry = if (!isBusy) ({ sent(); vm.retryLastWindTurn(wind.id) }) else null,
                            onTransfer = if (vm.canTransferToServer() && !isBusy) ({ askTransfer = true }) else null,
                            onDiscard = if (m.kind == "queued") ({ vm.discardQueued(wind.id, m.ts) }) else null,
                            onCopied = { scope.launch { vm.notify(tr(lang, "app.vents.linkCopied")) } },
                            onCopyText = if (m.from != "user" && !m.streaming) ({
                                clipboard.setText(AnnotatedString(ShareText.plain(m.text, lang)))
                                scope.launch { vm.notify(tr(lang, "app.vents.copied")) }
                            }) else null,
                            tail = lastOfRun, showMeta = lastOfRun, vm = vm)
                        }
                    }
                    // B6: un missatge que ve d'una responsabilitat diu per què.
                    if (m.proactive) TextButton(onClick = { whyId = m.id },
                        modifier = Modifier.padding(start = 4.dp).testTag("msg-why")) {
                        Text(respCopy(lang, "whyShort"), color = accent, fontSize = GregalSize.small)
                    }
                    // Captures del que ha fet a l'ordinador en aquest torn.
                    if (m.from != "user" && m.shots.isNotEmpty()) TurnShotsStrip(chatConn, lang, accent, m.shots)
                    // Mentre escriu, el punt es queda sota el text si el torn ja ha fet passos (en acabar
                    // hi va «N passos», de la mateixa alçada: el fil no salta).
                    if (m.streaming && m.text.isNotBlank() && traceNow != null && (traceNow.steps > 0 || traceNow.id in openTraces)) {
                        WindWorkDot(lang, wind, accent, label = TurnTraceLogic.nowLabel(lang, traceNow, liveNow),
                            open = traceNow.id in openTraces, onToggle = { toggleTrace(traceNow.id) },
                            modifier = Modifier.padding(start = 4.dp, top = 2.dp))
                        if (traceNow.id in openTraces) TurnTracePanel(lang, accent, traceNow, live = true)
                    }
                    // El que va fer per arribar a aquesta resposta: «N passos» el torna a obrir.
                    traceAt[idx]?.let { t ->
                        val w = m.work
                        TurnStepsChip(lang, accent, maxOf(t.tools, w?.total ?: 0), open = t.id in openTraces, workedMs = w?.ms) { toggleTrace(t.id) }
                        if (t.id in openTraces) TurnTracePanel(lang, accent, t, live = false)
                    }
                }
            }
            // Fil reobert amb la feina en marxa (sense torn en directe en aquesta app): el mateix «treballant».
            if (here != null && followingTask) item(key = "working") {
                val t = encarrecTraces[here.id]?.trace
                Column(Modifier.padding(start = 4.dp, top = 6.dp)) {
                    WindWorkingRow(lang, wind, accent, label = EncarrecLogic.nowLabel(here, lang) ?: traceCopy(lang, "thinking"),
                        startedAt = hereAt ?: System.currentTimeMillis(), steps = t?.tools ?: 0,
                        open = here.id in openEncarrecs, onStop = if (isBusy) null else stopHere, onToggle = {
                            if (here.id in openEncarrecs) openEncarrecs.remove(here.id) else { openEncarrecs.add(here.id); vm.loadEncarrecTrace(here.id) }
                        })
                    if (here.id in openEncarrecs) TurnTracePanel(lang, accent, t ?: TurnTrace(here.id.hashCode().toLong()), live = true)
                }
            }
            // Respostes ràpides que el vent proposa al final del seu missatge.
            if (!isBusy && !stoppedHere && field.text.isBlank()) {
                val quick = msgs.lastOrNull { it.kind != "memory" }?.takeIf { it.from != "user" && !it.streaming }?.let { extractChoices(it.text) }.orEmpty()
                if (quick.isNotEmpty()) item(key = "quick") {
                    ChoiceChips(quick, accent) { pick -> sent(); vm.sendWindMessage(wind.id, pick) }
                }
            }
            val strip = encarrecs.filter { it.id != here?.id }
            if (strip.isNotEmpty()) item(key = "encarrecs") {
                EncarrecsStrip(strip, lang, accent, wind = wind, traces = encarrecTraces, open = openEncarrecs,
                    onToggle = { e ->
                        if (e.id in openEncarrecs) openEncarrecs.remove(e.id)
                        else { openEncarrecs.add(e.id); vm.loadEncarrecTrace(e.id, last = !EncarrecLogic.active(e.state)) }
                    },
                    streamShown = isBusy && traces[wind.id] != null,
                ) { e, act -> vm.encarrecAction(wind.id, e.id, act) }
            }
            // Prova del que el vent ha programat de debò en aquest torn, amb «Desfés».
            val turnActs = turnActionsAll[wind.id].orEmpty()
            if (turnActs.isNotEmpty() && msgs.lastOrNull()?.from != "user") item(key = "turn-actions") {
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    for (a in turnActs) TurnActionCard(lang, a, accent) { vm.undoTurnAction(wind.id, a) }
                }
            }
        }
        }
        if (flatWall) ChatHeaderScrim(wash)
        LatestPill(lang, visible = follow.behind) {
            scope.launch { follow.toEnd() }
        }
        }
        // Keep recovery next to the composer even when the user has scrolled
        // away. Do not overwrite another draft or resend anything on stop.
        if (stoppedHere && field.text.isBlank()) stopped?.let { task ->
            Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp).testTag("wind-stopped"),
                verticalAlignment = Alignment.CenterVertically) {
                Text(if (lang == "en") "Task stopped" else "Tasca aturada", color = Muted,
                    style = GregalType.bodySmall, modifier = Modifier.weight(1f))
                TextButton(onClick = {
                    val text = task.message.text
                    field = TextFieldValue(text, androidx.compose.ui.text.TextRange(text.length))
                    vm.dismissStoppedWind(task)
                }) {
                    Text(if (lang == "en") "Restore draft" else "Recupera el text", color = windNameColor(accent, Ink))
                }
                IconButton(onClick = { vm.dismissStoppedWind(task) }) {
                    Icon(Icons.Rounded.Close, if (lang == "en") "Dismiss" else "Tanca", tint = Muted)
                }
            }
        }
        // Aprovacions i preguntes del vent: el torn espera aquí la teva resposta.
        WindAskCards(vm, lang, accent, isBusy, wind, thread = vm.shownWindThread(wind.id), onOwnAnswer = if (present) ({ ok ->
            scope.launch { perch.react(windReaction(if (ok) WindEvent.APPROVED else WindEvent.DECLINED)) }
        }) else null)
        // Input píndola amb el color del vent + enviament amb resplendor.
        // El desplegable de mencions va just a sobre del camp.
        mention?.let { q ->
            MentionSuggestions(lang, q, accent) { w ->
                val handle = "@" + w.name + " "
                field = TextFieldValue(
                    field.text.replaceRange(q.at, field.selection.start, handle),
                    TextRange(q.at + handle.length),
                )
            }
        }
        // Mentre el vent fa servir l'ordinador o escriu un document, la seva feina a sobre del camp.
        GregalWorkStrip(chatConn, lang, accent, working = (isBusy || resuming.contains(wind.id) || followingTask) &&
            threadAsks.none { it.wind == wind.id },
            trace = if (followingTask) here?.let { encarrecTraces[it.id]?.trace } else traces[wind.id], doc = turnDoc(msgs),
            onOpen = { computerOpen = true }, onDoc = { vm.openDoc(it) })
        // Conversa per veu: escolta, envia, llegeix la resposta i torna a escoltar.
        val lastReply = msgs.lastOrNull { it.from != "user" && it.kind != "memory" && !it.streaming }
        val replyKey = lastReply?.let { "${it.ts}:${it.text.hashCode()}" }.orEmpty()
        val voiceConv = rememberVoiceConversation(lang) { said ->
            sent()
            vm.sendWindMessage(wind.id, said)
        }
        if (voiceConv != null) {
            VoiceConversationEffects(voiceConv, lang, isBusy, replyKey, lastReply?.text.orEmpty())
            VoiceConversationStrip(voiceConv, lang, accent)
        }
        // Treballant sol: mentre treballa, l'avís i «Atura» a la vista, damunt
        // del camp. Parat, la franja no hi és (ocupava una fila a cada xat): el
        // llamp al costat del nom diu que treballa sol i «…» → «Treballa sol» ho treu.
        val autoWorking = isBusy || resuming.contains(wind.id)
        if (autonomyStripShown(auto, autoWorking)) AutonomyStrip(lang, accent, working = autoWorking,
            onStop = { vm.cancelWindTurn(wind.id) }, onOff = { vm.setWindAutonomous(wind.id, false) })
        // El model que respondrà en aquest xat: el per defecte dels vents, o el que hi has triat.
        val chatModels by vm.windChatModel.collectAsState()
        val windsDefault by vm.windsModel.collectAsState()
        val workModel by vm.workModel.collectAsState()
        var modelPicker by remember { mutableStateOf(false) }
        LaunchedEffect(Unit) { vm.loadModels() }
        val pickedModel = chatModels[wind.id].orEmpty()
        if (starting) {
            LinearProgressIndicator(modifier = Modifier.fillMaxWidth().padding(24.dp), color = Sea)
        } else VentsComposer(lang, field, { field = it }, tr(lang, "app.company.windChatHint", wind.name), canSend,
            editorFocus = editorFocus,
            busy = busy.contains(wind.id), accent = accent, st = st,
            tempesta = tempestaOn, onTempesta = { vm.toggleTempesta() },
            modelLabel = prettyModelName(pickedModel.ifBlank { windsDefault.ifBlank { workModel } }),
            modelPicked = pickedModel.isNotBlank(), onModel = { modelPicker = true },
            onAttachDoc = { pickDocs.launch("*/*") },
            onAttachImage = { pickPhoto.launch("image/*") },
            onWorkspace = { vm.go(Screen.Carpeta) },
            onStop = if (isBusy) ({ if (followingTask) stopHere() else vm.cancelWindTurn(wind.id) }) else null,
            onVoiceTalk = voiceConv?.let { c -> { c.before = replyKey; c.toggle() } }) {
            val body = field.text
            val target = resolveMention(body, winds)
            if (target != null && target.id != wind.id) {
                if (busy.contains(target.id)) vm.notify(tr(lang, "app.vents.handoffBusy", target.name))
                else {
                    vm.sendWindMessage(target.id, body)
                    vm.notify(tr(lang, "app.vents.handoffSent", target.name))
                    field = TextFieldValue("")
                }
            } else {
                sent(); vm.sendWindMessage(wind.id, body); field = TextFieldValue("")
            }
        }
        if (modelPicker) WindChatModelDialog(vm, lang, wind.id, wind.name) { modelPicker = false }
        }
        }
        // La capçalera flota: el fil passa per sota de les pastilles.
        // Keep the generic activity in the header only while reading older
        // messages. At the end of the chat the live row has the precise step.
        val progressKey: Any = if (followingTask) "working"
            else pageBase + msgs.size - if (msgs.lastOrNull()?.streaming == true) 1 else 0
        val progressVisible by remember(listState, progressKey) {
            derivedStateOf { listState.layoutInfo.visibleItemsInfo.any { it.key == progressKey } }
        }
        val headerState = chatState?.takeUnless {
            (!follow.behind || progressVisible) && (it == "winds.state.working" || it == "winds.state.background")
        }
        VentsChatHeader(lang, wind.name, headerState?.let { tr(lang, it) }.orEmpty(),
            accent, wind.faceStyle,
            if (isBusy) live[wind.id]?.mood ?: WindMood.THINKING else turnMood.takeIf { it == WindMood.DONE || it == WindMood.FAILED } ?: WindMood.IDLE,
            onBack = onBack, onProfile = { profile = true },
            onTasks = { vm.go(Screen.Feina) },
            onCode = { vm.switchArea(AppArea.Code) },
            onWiki = onWiki,
            onSessions = { sessionsOpen = true; vm.loadWindSessions(wind.id) },
            onTransfer = if (vm.canTransferToServer()) ({ askTransfer = true }) else null,
            onComputer = { computerOpen = true },
            wind = wind,
            // El vent seu sempre aquí, al costat del nom: a la cantonada de baix tapava el fil
            // i hi reservava una franja. Al forat hi aterra la cara de la portada (FaceLanding).
            faceSlot = if (present || landFrom != null) Modifier.width(44.dp).onGloballyPositioned { perch.header = it.positionInRoot() } else null,
            onWallpaper = { wallpaperOpen = true },
            autonomous = auto,
            onAutonomy = { if (auto) vm.setWindAutonomous(wind.id, false) else askAuto = true },
            // Les tasques persistents corren al servidor: al mòbil sol no n'hi ha.
            onPersistent = if (vm.conn.value.local) null else ({ vm.openPersistent(fieldState.value.text) }),
            access = st.access, onPerm = { showPerm = true },
            modifier = Modifier.align(Alignment.TopCenter))
        // Mentre la cara de la portada hi vola, la del xat l'espera amagada al forat i després baixa al seu lloc.
        if (present) QuietWhileScrolling(listState) {
            WindPresence(perch, mood = turnMood, accent = accent, style = wind.faceStyle,
                label = tr(lang, "app.vents.profile"), hidden = landFrom != null) { profile = true }
        }
        if (landFrom != null) FaceLanding(perch, landFrom, accent, wind.faceStyle, onLanded)
    }
    if (profile) WindProfileDialog(vm, lang, wind) { profile = false }
    if (askTransfer) TransferConfirmDialog(vm, lang, "wind", wind.id) { askTransfer = false }
    if (showPerm) PermissionDialog(st, lang, onPick = { vm.setAccess(it); showPerm = false }, onClose = { showPerm = false })
    if (sessionsOpen) WindSessionsSheet(vm, lang, wind) { sessionsOpen = false }
    if (computerOpen) OrdinadorSheet(chatConn, lang, accent) { computerOpen = false }
    if (whyId.isNotBlank()) RespWhySheet(chatConn, lang, whyId) { whyId = "" }
    if (wallpaperOpen) WindWallpaperSheet(vm, lang, wind) { wallpaperOpen = false }
    if (askAuto) AutonomyConfirmDialog(lang, wind.name,
        onConfirm = { vm.setWindAutonomous(wind.id, true); askAuto = false }, onDismiss = { askAuto = false })
}

/** L'aire abans d'una fila del fil: més en canviar de parlant, poc dins d'una ratxa; menys amb «Compacte». */
internal fun chatRowGap(idx: Int, firstOfRun: Boolean, dense: Boolean): Dp = when {
    idx == 0 -> 0.dp
    firstOfRun -> if (dense) 10.dp else GregalChat.gapBetween
    else -> if (dense) 2.dp else GregalChat.gapInRun
}

/**
 * Sessions d'un vent: els seus fils de conversa. La marcada és l'oberta;
 * tocar-ne un altre el fa actiu i el fil es repinta amb el seu historial.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun WindSessionsSheet(vm: GregalViewModel, lang: String, wind: Wind, onClose: () -> Unit) {
    val sessions by vm.windSessions.collectAsState()
    val loading by vm.windSessionsLoading.collectAsState()
    val threads by vm.windThreads.collectAsState()
    val bySession = remember(threads, wind.id) { threads.filter { it.wind == wind.id }.associateBy { it.name } }
    val list = sessions[wind.id].orEmpty()
    val selected = shownThread(wind.id, vm.openWindThread(wind.id), list)
    val isLoading = wind.id in loading
    val accent = Color(wind.argb)
    val accentInk = windNameColor(accent, Ink)
    ModalBottomSheet(onDismissRequest = onClose, sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
        containerColor = SuperficieOpaca) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp).padding(bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                WindHalo(accent, wind.faceStyle, size = 30, mood = WindMood.IDLE)
                Column(Modifier.weight(1f)) {
                    Text(wind.name, color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold)
                    Text(tr(lang, "app.wind.sessions"), color = Muted, fontSize = GregalSize.caption)
                }
                TextButton(onClick = { vm.newWindSession(wind.id); onClose() }, contentPadding = PaddingValues(horizontal = 12.dp)) {
                    Icon(Icons.Rounded.Add, null, tint = accentInk, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(4.dp))
                    Text(tr(lang, "nav.new"), color = accentInk, fontSize = GregalSize.small)
                }
            }
            if (isLoading && list.isEmpty()) {
                Text(tr(lang, "app.sess.loading"), color = Faint, fontSize = GregalSize.small, modifier = Modifier.padding(vertical = 12.dp))
            } else if (list.isEmpty()) {
                Text(tr(lang, "app.wind.sessionsEmpty"), color = Faint, fontSize = GregalSize.small, modifier = Modifier.padding(vertical = 12.dp))
            } else {
                LazyColumn(Modifier.weight(1f, fill = false), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    items(list.sortedByDescending { it.name == selected }, key = { it.name }) { s ->
                        val opened = s.name == selected
                        var confirmDelete by remember(s.name) { mutableStateOf(false) }
                        Row(
                            Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp))
                                .background(if (opened) accent.copy(alpha = 0.12f) else SuperficieAlta)
                                .clickable { if (!opened) vm.openWindSession(wind.id, s.name); onClose() }
                                .padding(horizontal = 14.dp, vertical = 12.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Column(Modifier.weight(1f).padding(end = 8.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                                Text(remember(s.title) { topicTitle(s.title) }.ifBlank { wind.name }, color = Ink, fontSize = GregalSize.body, fontWeight = if (opened) FontWeight.SemiBold else FontWeight.Normal, maxLines = 2, overflow = TextOverflow.Ellipsis)
                                val detail = bySession[s.name]?.let { threadDetail(lang, it) }.orEmpty()
                                val subtitle = listOf(detail, s.whenText).filter(String::isNotBlank).joinToString(" · ")
                                if (subtitle.isNotBlank()) Text(subtitle, color = Muted, fontSize = GregalSize.label,
                                    maxLines = 2, overflow = TextOverflow.Ellipsis)
                            }
                            if (opened) {
                                Icon(Icons.Rounded.Check, tr(lang, "app.wind.sessionCurrent"), tint = accentInk, modifier = Modifier.size(22.dp))
                            } else if (s.current) {
                                // The server protects its active thread from deletion,
                                // even when this phone is reading a different thread.
                                Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Muted)
                            } else if (confirmDelete) {
                                TextButton(onClick = { vm.deleteWindSession(wind.id, s.name) }, contentPadding = PaddingValues(horizontal = 8.dp)) {
                                    Text(tr(lang, "app.sess.delete"), color = Red, fontSize = GregalSize.caption)
                                }
                            } else {
                                IconButton(onClick = { confirmDelete = true }) {
                                    Icon(Icons.Rounded.Delete, tr(lang, "app.sess.delete"), tint = Muted, modifier = Modifier.size(16.dp))
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

/** El xat d'una rotllana a pantalla completa. */
@Composable
internal fun RotllanaConversation(vm: GregalViewModel, lang: String, rot: Rotllana, winds: List<Wind>, onBack: () -> Unit, onWiki: () -> Unit = {}) {
    // Com al xat d'un vent: el grup surt ocupat també quan treballa sense que ho hagi engegat aquest mòbil.
    val remoteRot by vm.remoteWorking.collectAsState()
    val chats by vm.rotllanaChat.collectAsState()
    val loadingChat by vm.rotllanaChatLoading.collectAsState()
    val localRotBusy by vm.rotllanaBusy.collectAsState()
    val busy = localRotBusy + remoteRot.rotllanes
    val live by vm.windLive.collectAsState()
    val msgs = chats[rot.id].orEmpty()
    val pageBase = msgs.firstOrNull()?.pageStart ?: 0
    ViewerItemsFrom(remember(msgs) { msgs.mapNotNull { if (it.from != "user" && !it.streaming) it.text else null } })
    val clipboard = LocalClipboardManager.current
    var field by rememberSaveable(rot.id, stateSaver = TextFieldValue.Saver) { mutableStateOf(TextFieldValue("")) }
    var groupProfile by remember(rot.id) { mutableStateOf(false) }
    var askTransfer by remember(rot.id) { mutableStateOf(false) }
    var shareTarget by remember { mutableStateOf<ShareTarget?>(null) }
    shareTarget?.let { t -> ShareSheet(vm, lang, t, onDismiss = { shareTarget = null }) }
    var showPerm by remember(rot.id) { mutableStateOf(false) }
    var speakerProfile by remember(rot.id) { mutableStateOf<Wind?>(null) }
    val st by vm.state.collectAsState()
    val pickDocs = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.GetMultipleContents()
    ) { uris ->
        uris.take(3).forEach { uri ->
            vm.attachDocument(uri) { path ->
                val next = appendDocMention(field.text, path)
                field = TextFieldValue(next, TextRange(next.length))
            }
        }
    }
    // Una foto: es puja i queda al camp la imatge (es veu al xat) amb la ruta.
    val pickPhoto = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.GetContent()
    ) { uri ->
        if (uri != null) vm.attachImage(uri) { next ->
            val txt = (next + " " + field.text).trim()
            field = TextFieldValue(txt, TextRange(txt.length))
        }
    }
    val listState = rememberChatList("rot:" + rot.id, msgs.isNotEmpty())
    ChatPages(listState, vm, true, rot.id, msgs.firstOrNull(), lang)
    val faces = rot.members.mapNotNull { mid -> winds.firstOrNull { it.id == mid } }
    // Mencions @Nom: etiquetar un membre dirigeix el torn (només respon ell).
    val mention = activeMention(field.text, field.selection.start, faces)
    // Mentrestant la rotllana treballa, enviar = steer (el ViewModel decideix).
    val canSend = field.text.isNotBlank()
    LaunchedEffect(rot.id) { vm.loadRotllanaChat(rot.id) }
    val follow = rememberChatFollow(listState, rot.id, msgs.indexOfLast { it.from == "user" }.takeIf { it >= 0 }?.plus(pageBase), rot.id in busy && msgs.isNotEmpty())
    FollowChatJump(vm, "rot:" + rot.id, follow)
    var liveFrom by remember(rot.id) { mutableIntStateOf(Int.MAX_VALUE) }
    LaunchedEffect(rot.id, msgs.size) { if (msgs.isNotEmpty() && liveFrom == Int.MAX_VALUE) liveFrom = pageBase + msgs.size }

    val rotBusy = busy.contains(rot.id)
    val rotAccent = faces.firstOrNull()?.let { Color(it.argb) } ?: Sea
    // El debat de la colla (discussió i progrés) es plega: cada tirada és una
    // línia que s'obre amb un toc. Clau: l'índex del primer missatge de la tirada.
    val openDebates = remember(rot.id) { mutableStateListOf<Int>() }
    ChatMessageFocus("rot:${rot.id}", listState, msgs) { idx ->
        val run = debateRunStart(msgs, idx)
        if (run >= 0 && (pageBase + run) !in openDebates) openDebates.add(pageBase + run)
    }
    Box(Modifier.fillMaxSize().background(Pagina)) {
        Column(Modifier.fillMaxSize()) {
        val crewSteps by vm.crewStep.collectAsState()
        val crewStep = crewSteps[rot.id]
        val crewProgress = vm.crewProgress.collectAsState().value[rot.id]
        val scope = rememberCoroutineScope()
        Box(Modifier.weight(1f)) {
        LazyColumn(
            // El fons de la colla és pla: el vel es pinta amb el seu color, sense capa.
            Modifier.fillMaxSize().keepChatEnd(follow),
            state = listState,
            contentPadding = PaddingValues(start = 12.dp, end = 12.dp, top = ChatHeaderInset, bottom = 10.dp),
            verticalArrangement = Arrangement.spacedBy(0.dp),
        ) {
            if (msgs.isEmpty()) item {
                if (rot.id in loadingChat) ChatSkeleton(rotAccent, Modifier.fillParentMaxHeight())
                else ChatEmptyState(
                    face = {
                        WindHalo(
                            size = 88, accent = rotAccent,
                            style = faces.firstOrNull()?.faceStyle ?: WindStyle(),
                            stacked = faces.drop(1), mood = WindMood.HAPPY, tappable = true,
                        )
                    },
                    title = if (rot.members.size == 1) rot.name else tr(lang, "app.vents.emptyThreadTitle"),
                    hint = if (rot.members.size == 1) {
                        if (lang == "en") "What would you like to work on in this chat?"
                        else "Què vols fer en aquesta conversa?"
                    } else tr(lang, "app.vents.threadHello", rot.name),
                )
            }
            items(msgs.size, key = { idx -> pageBase + idx }) { idx ->
                val run = debateRunStart(msgs, idx)
                if (run >= 0 && run != idx && (pageBase + run) !in openDebates) return@items
                if (run == idx) {
                    DebateHeader(lang, msgs, idx, faces, (pageBase + run) in openDebates) {
                        if ((pageBase + run) in openDebates) openDebates.remove(pageBase + run) else openDebates.add(pageBase + run)
                    }
                    if ((pageBase + run) !in openDebates) return@items
                }
                val resolved = resolveWindMessage(msgs[idx], faces)
                // La cara i el nom només al primer missatge de cada ratxa
                // del mateix parlant: si no, cada bombolla repetia cara +
                // insígnia i el xat semblava ple de cercles verds.
                // (from només diu user/pet i l'historial antic no porta
                // speakerId: la ratxa va pel parlant ja resolt.)
                val firstOfRun = idx == 0 || runKeyOf(resolved) != runKeyOf(resolveWindMessage(msgs[idx - 1], faces))
                // Aire segons bàndol: juntes les del mateix, separades en canviar.
                val gap = if (firstOfRun && idx > 0) 16.dp else 4.dp
                Column(Modifier.padding(top = gap)) {
                if (msgs[idx].kind == "result") Text("✅ " + tr(lang, "app.crew.result"), color = Muted, fontSize = GregalSize.caption,
                    fontWeight = FontWeight.SemiBold, modifier = Modifier.padding(start = 8.dp, bottom = 4.dp))
                if (msgs[idx].kind == "round") Text("· " + tr(lang, "app.crew.round"), color = Muted, fontSize = GregalSize.caption,
                    fontWeight = FontWeight.SemiBold, modifier = Modifier.padding(start = 8.dp, bottom = 4.dp))
                val cap = rememberBubbleCapture()
                val rm = resolved.message
                BubbleIn("rot#${pageBase + idx}", animate = pageBase + idx >= liveFrom) {
                Box(if (rm.from != "user") cap.modifier else Modifier) {
                WindBubble(resolved.message, if (resolved.message.from == "user") rotAccent else resolved.wind?.let { Color(it.argb) } ?: Sea,
                    lang = lang, speaker = if (firstOfRun) resolved.wind else null,
                    speakerName = if (firstOfRun) resolved.name.ifBlank { tr(lang, "app.vents.windSpeaker") } else "",
                    onSpeakerClick = { resolved.wind?.let { speakerProfile = it } },
                    indent = 0.dp,
                    onCopy = {
                        if (rm.from != "user" && !rm.streaming) shareTarget = ShareTarget(rm.text, resolved.name, cap.shot)
                        else {
                            clipboard.setText(AnnotatedString(stripMdInline(rm.text)))
                            scope.launch { vm.notify(tr(lang, "app.vents.copied")) }
                        }
                    },
                    onContinue = if (!busy.contains(rot.id)) ({ follow.send(); vm.sendRotllanaContinue(rot.id, resolved.message.speakerId) }) else null,
                    onRetry = if (!busy.contains(rot.id)) ({ follow.send(); vm.retryLastRotllanaTurn(rot.id) }) else null,
                    onTransfer = if (vm.canTransferToServer() && !busy.contains(rot.id)) ({ askTransfer = true }) else null,
                    onCopied = { scope.launch { vm.notify(tr(lang, "app.vents.linkCopied")) } }, vm = vm)
                }
                }
                if (msgs[idx].kind == "question" && idx == msgs.lastIndex) CrewQuestionCard(lang, rotAccent)
                }
            }
            // Respostes ràpides que l'últim vent proposa al final del seu missatge.
            if (!busy.contains(rot.id)) {
                val proposer = msgs.lastOrNull { it.kind != "memory" }?.takeIf { it.from != "user" && !it.streaming }
                val quick = proposer?.let { extractChoices(it.text) }.orEmpty()
                // La proposta la continua qui l'ha feta: abans responia el vent que menys havia parlat.
                if (quick.isNotEmpty()) item(key = "quick") {
                    ChoiceChips(quick, rotAccent) { pick -> follow.send(); vm.sendRotllanaMessage(rot.id, pick, proposer?.speakerId.orEmpty()) }
                }
            }
            // Un sol lloc per «què està fent» la colla: els punts al final del
            // fil, amb el pas o l'acció al costat. La capçalera només diu qui hi és.
            // També quan la colla treballa sense flux obert (app reoberta, xarxa
            // tallada): el sondeig diu que hi és i abans aquí no es pintava res.
            if ((busy.contains(rot.id) || crewStep != null || crewProgress != null) && msgs.lastOrNull()?.streaming != true) {
                val liveRot = live[rot.id]
                item {
                    // El rellotge del silenci només pot córrer dins del composable.
                    val what = liveRot?.let { l -> windVisibleWork(lang, l) ?: windStallNote(lang, l, quietNow(true)) }
                        ?: crewStep?.let { tr(lang, "app.crew.step.$it") }
                    Row(
                        Modifier.fillMaxWidth().padding(vertical = 4.dp),
                        horizontalArrangement = Arrangement.Center,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        TypingDots(rotAccent)
                        if (what != null) Text("  " + what, fontSize = GregalSize.caption, color = rotAccent)
                    }
                    // El grup treballa alhora: què fa cada vent (winds_stream.go).
                    // Capçalera de progrés (volta, temps, silenci, fitxers) si el servidor ho ha dit per sondeig.
                    crewProgress?.let { p ->
                        crewProgressCaption(lang, p.round, p.maxRounds, p.elapsedS, p.idleS, p.files).forEach { line ->
                            Text(line, fontSize = GregalSize.caption, color = Muted, textAlign = TextAlign.Center,
                                modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp).testTag("crew-progress"))
                        }
                    }
                    // Un sol tauler de membres: el del flux en directe si hi és; sense flux (colla començada
                    // en un altre lloc, xarxa tallada, app reoberta) el dels agents sondejats.
                    (liveRot?.tempesta?.takeIf { it.isNotEmpty() } ?: crewProgress?.agents)?.let { TempestaPanel(lang, it) }
                }
            }
        }
        ChatHeaderScrim(Pagina)
        LatestPill(lang, visible = follow.behind) {
            scope.launch { follow.toEnd() }
        }
        }
        // Aprovacions i preguntes dels vents del grup: el torn espera aquí la teva resposta.
        WindAskCards(vm, lang, rotAccent, busy.contains(rot.id))
        mention?.let { q ->
            MentionSuggestions(lang, q, rotAccent) { w ->
                val handle = "@" + w.name + " "
                field = TextFieldValue(
                    field.text.replaceRange(q.at, field.selection.start, handle),
                    TextRange(q.at + handle.length),
                )
            }
        }
        val waitingAnswer = msgs.lastOrNull()?.kind == "question"
        val hint = when {
            waitingAnswer -> tr(lang, "app.crew.answerHint")
            rot.members.size == 1 -> tr(lang, "app.company.windChatHint", faces.firstOrNull()?.name ?: rot.name)
            else -> tr(lang, "app.company.rotllanaHint")
        }
        VentsComposer(lang, field, { field = it }, hint, canSend,
            busy = busy.contains(rot.id), accent = rotAccent, st = st,
            onAttachDoc = { pickDocs.launch("*/*") },
            onAttachImage = { pickPhoto.launch("image/*") },
            onWorkspace = { vm.go(Screen.Carpeta) },
            onStop = if (busy.contains(rot.id)) ({ vm.cancelRotllanaTurn(rot.id) }) else null) {
            val body = field.text
            val target = resolveMention(body, faces)
            follow.send(); vm.sendRotllanaMessage(rot.id, body, target?.id.orEmpty()); field = TextFieldValue("")
        }
        }
        // Capçalera flotant: el fil passa per sota de les pastilles.
        VentsChatHeader(lang, rot.name,
            // El pas de la colla i «què està fent» es diuen al final del fil.
            faces.joinToString(", ") { it.name },
            rotAccent, faces.firstOrNull()?.faceStyle ?: WindStyle(),
            if (rotBusy) live[rot.id]?.mood ?: WindMood.THINKING else WindMood.IDLE, faces,
            onBack = onBack, onProfile = { groupProfile = true },
            onCode = { vm.switchArea(AppArea.Code) },
            onWiki = onWiki,
            onTransfer = if (vm.canTransferToServer()) ({ askTransfer = true }) else null,
            access = st.access, onPerm = { showPerm = true },
            modifier = Modifier.align(Alignment.TopCenter))
    }
    if (groupProfile) GroupProfileDialog(vm, lang, rot, winds) { groupProfile = false }
    speakerProfile?.let { WindProfileDialog(vm, lang, it) { speakerProfile = null } }
    if (askTransfer) TransferConfirmDialog(vm, lang, "rot", rot.id) { askTransfer = false }
    if (showPerm) PermissionDialog(st, lang, onPick = { vm.setAccess(it); showPerm = false }, onClose = { showPerm = false })
}

/** Desplegable de @mencions: cares candidates sobre el camp de text.
 *  Compartit pel xat directe i la rotllana. */
@Composable
private fun MentionSuggestions(lang: String, q: MentionQuery, accent: Color, onPick: (Wind) -> Unit) {
    Row(
        Modifier.fillMaxWidth().horizontalScroll(rememberScrollState())
            .padding(horizontal = 12.dp, vertical = 4.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        q.cands.take(6).forEach { w ->
            Surface(
                shape = RoundedCornerShape(999.dp),
                color = accent.copy(alpha = 0.12f),
                modifier = Modifier.clip(RoundedCornerShape(999.dp)).clickable { onPick(w) }
                    .semantics { contentDescription = tr(lang, "app.vents.mentionPick", w.name) },
            ) {
                Row(
                    Modifier.padding(horizontal = 10.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    WindFace(size = 22, accent = Color(w.argb), style = w.faceStyle)
                    Text("@" + w.name, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold, color = Ink)
                }
            }
        }
    }
}

/** Bytes d'una foto penjada al servidor (id de la pujada), amb la clau. */
internal fun gregalImageBytes(ctx: android.content.Context, id: String): ByteArray? = try {
    if (id.isBlank()) null else {
        val p = ctx.getSharedPreferences("gregal", android.content.Context.MODE_PRIVATE)
        val token = p.getString("token", "").orEmpty()
        val host = p.getString("host", "").orEmpty()
        val port = p.getString("port", "8097").orEmpty()
        if (token.isBlank() || host.isBlank()) null
        else GregalApi(baseUrlOf(host, port), token).officeDownload(id)
    }
} catch (_: Exception) { null }

/** Bitmap del xat a partir dels bytes, reduït a 1024 px de costat com a màxim. */
internal fun decodeChatBytes(bytes: ByteArray?): ImageBitmap? {
    if (bytes == null || bytes.isEmpty() || bytes.size > 12 * 1024 * 1024) return null
    return try {
        val probe = android.graphics.BitmapFactory.Options()
        probe.inJustDecodeBounds = true
        android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size, probe)
        var sample = 1
        while (maxOf(probe.outWidth, probe.outHeight) / sample > 1024) sample *= 2
        val opts = android.graphics.BitmapFactory.Options()
        opts.inSampleSize = sample
        android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size, opts)?.asImageBitmap()
    } catch (_: Exception) { null }
}

/** Memòria d'imatges del xat (http): evita tornar a baixar en recomposar. */
private val chatImageCache = object : LinkedHashMap<String, ImageBitmap>(32, 0.75f, true) {
    override fun removeEldestEntry(eldest: MutableMap.MutableEntry<String, ImageBitmap>?) = size > 20
}

/** Baixa i redueix una imatge web per al xat (màx 1024px, 8MB). Blocant:
 *  cridar en IO. Només http(s); tota la resta, null. */
private fun loadChatBitmap(url: String): ImageBitmap? {
    if (!url.startsWith("http://") && !url.startsWith("https://")) return null
    // Dos intents: un tall de xarxa d'un moment no ha de deixar la foto fora.
    repeat(2) { attempt ->
        val bytes = fetchChatImageBytes(url)
        if (bytes != null) return decodeChatBytes(bytes)
        if (attempt == 0) Thread.sleep(400)
    }
    return null
}

/** Baixa els bytes d'una imatge web com ho faria un navegador: segueix
 *  redireccions (també de http a https, que HttpURLConnection no fa sol),
 *  demana una imatge i diu qui és. Abans, una redirecció o un servidor
 *  exigent deixaven l'adreça en lloc de la foto. Blocant: cridar en IO. */
internal fun fetchChatImageBytes(start: String, maxBytes: Int = 12 * 1024 * 1024): ByteArray? {
    var url = start
    repeat(5) {
        val conn = try { java.net.URL(url).openConnection() as java.net.HttpURLConnection } catch (_: Exception) { return null }
        try {
            conn.connectTimeout = 8000
            conn.readTimeout = 10000
            conn.instanceFollowRedirects = false
            conn.setRequestProperty("User-Agent", "Gregal (Android; +https://github.com/alsolanes/gregal)")
            conn.setRequestProperty("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
            val code = conn.responseCode
            if (code in 300..399) {
                val next = conn.getHeaderField("Location") ?: return null
                url = java.net.URL(java.net.URL(url), next).toString()
                if (!url.startsWith("http://") && !url.startsWith("https://")) return null
                return@repeat
            }
            if (code !in 200..299) return null
            if (conn.contentLength > maxBytes) return null
            val bytes = conn.inputStream.use { it.readBytes() }
            return if (bytes.isEmpty() || bytes.size > maxBytes) null else bytes
        } catch (_: Exception) {
            return null
        } finally {
            conn.disconnect()
        }
    }
    return null
}

/** Imatge d'un missatge (estil Redde: el vent t'envia fitxers al xat).
 *  Placeholder → foto (toc = visor). Si no es pot baixar, no hi és: com a
 *  l'escriptori, millor res que l'adreça en cru enmig del text. */
@Composable
internal fun MdImage(url: String, alt: String, link: Color, lang: String) {
    val (bmp, failed) = rememberChatImage(url)
    when {
        bmp != null -> ChatImageFrame(bmp, url, alt, lang)
        failed -> {}
        else -> Surface(
            color = CodeDark, shape = RoundedCornerShape(12.dp),
            modifier = Modifier.fillMaxWidth().height(160.dp),
        ) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(Modifier.size(24.dp), strokeWidth = 2.dp, color = link)
            }
        }
    }
}

/** Baixa una imatge del xat (web, foto penjada o d'un vent) amb la memòria
 *  compartida. Torna (bitmap o null, ha fallat). Ho fan servir el markdown i
 *  les targetes riques (RichCards.kt). */
@Composable
internal fun rememberChatImage(url: String): Pair<ImageBitmap?, Boolean> {
    var bmp by remember(url) { mutableStateOf(chatImageCache[url]) }
    var failed by remember(url) { mutableStateOf(false) }
    val ctx = LocalContext.current
    LaunchedEffect(url) {
        if (bmp == null && !failed) {
            val got = withContext(Dispatchers.IO) {
                // «gregal-image:<id>» és una foto que has penjat tu al servidor:
                // es baixa amb la clau, com els documents.
                if (url.startsWith("gregal-image:")) {
                    decodeChatBytes(gregalImageBytes(ctx, url.removePrefix("gregal-image:")))
                } else if (isWindImageUrl(url)) {
                    // Una imatge que ha fet un vent: també es baixa amb la clau.
                    decodeChatBytes(windImageBytes(ctx, url))
                } else {
                    // Una foto que el vent t'ha enviat (/f/… del servidor) pot dir
                    // 127.0.0.1: des del mòbil, es baixa del servidor de l'app.
                    loadChatBitmap(WebPreviewLogic.serverLink(url, WebPreviewLogic.serverBase(ctx)))
                }
            }
            if (got != null) {
                synchronized(chatImageCache) { chatImageCache[url] = got }
                bmp = got
            } else failed = true
        }
    }
    return bmp to failed
}

/**
 * Xat encara buit: cara gran contenta + títol + pista, en comptes d'una
 * línia grisa. La cara entra per slot: un vent sol o la pila de la rotllana.
 */
@Composable
internal fun ChatEmptyState(face: @Composable () -> Unit, title: String, hint: String,
    suggestions: List<String> = emptyList(), onPick: (String) -> Unit = {}) {
    Column(
        Modifier.fillMaxWidth().padding(vertical = 36.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        BubbleIn("empty-face") { face() }
        Text(title, fontSize = GregalSize.large, fontWeight = FontWeight.ExtraBold, color = Ink, textAlign = TextAlign.Center)
        Text(hint, fontSize = GregalSize.small, color = Muted, textAlign = TextAlign.Center, modifier = Modifier.padding(horizontal = 40.dp))
        if (suggestions.isNotEmpty()) {
            Spacer(Modifier.height(6.dp))
            suggestions.forEach { q ->
                Surface(onClick = { onPick(q) }, shape = RoundedCornerShape(18.dp), color = SuperficieAlta.copy(alpha = 0.55f),
                    border = androidx.compose.foundation.BorderStroke(1.dp, Line), modifier = Modifier.padding(horizontal = 28.dp).fillMaxWidth()) {
                    Text(q, color = Ink, fontSize = GregalSize.body, modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp))
                }
            }
        }
    }
}

/** Primeres frases suggerides per a un xat buit, segons l'ofici del vent. */
internal fun windStarters(lang: String, specialty: String): List<String> {
    val ca = lang == "ca"
    return when (specialty) {
        "shopping" -> if (ca) listOf("Compara’m dos mòbils per menys de 400 €", "Quina cafetera em convé per a dues persones?", "Avisa’m si baixa de preu una cosa que vull")
            else listOf("Compare two phones under €400 for me", "Which coffee maker suits two people?", "Tell me if something I want drops in price")
        "books" -> if (ca) listOf("Recomana’m una novel·la per a aquest cap de setmana", "Un llibre com l’últim que m’ha agradat", "Què val la pena llegir aquest any?")
            else listOf("Recommend a novel for this weekend", "A book like the last one I loved", "What is worth reading this year?")
        "sports" -> if (ca) listOf("Quan juga el meu equip?", "Com va quedar el partit d’ahir?", "Fes-me un resum de la jornada")
            else listOf("When does my team play next?", "How did yesterday’s match end?", "Give me a round-up of the matchday")
        "music" -> if (ca) listOf("Descobreix-me música nova com la que escolto", "Quins concerts hi ha aquest mes a prop?", "Fes-me una llista per cuinar")
            else listOf("Find me new music like what I listen to", "Which concerts are near me this month?", "Make me a playlist for cooking")
        "organisation" -> if (ca) listOf("Recorda’m demà a les 9 que truqui al metge", "Organitza’m la setmana", "Fes-me una llista de la compra")
            else listOf("Remind me tomorrow at 9 to call the doctor", "Plan my week", "Make me a shopping list")
        else -> if (ca) listOf("Què em proposes per avui?", "Explica’m alguna cosa interessant del que t’agrada", "Recorda’m d’aquí a una hora que faci un descans")
            else listOf("What do you suggest for today?", "Tell me something interesting about what you love", "Remind me in an hour to take a break")
    }
}

/**
 * Entrada d'una bombolla nova: fos i una molla d'escala des de la cantonada
 * de qui parla (sense lliscar), perquè l'ítem ocupa l'alçada des del primer
 * fotograma i l'auto-scroll no es desquadra; l'escala és a la capa.
 * La clau és estable per posició (NO pel text): si no, cada token del
 * streaming la reiniciava i la bombolla parpellejava.
 */
@Composable
private fun BubbleIn(key: String, animate: Boolean = true, mine: Boolean = false, content: @Composable () -> Unit) {
    // Només anima els missatges nous en directe: en obrir el xat tot
    // apareix de cop (si no, cada bombolla fa fade una per una i es veu
    // lent i lleig mentre la llista es posiciona).
    if (!windMotionEnabled() || !animate) {
        content()
        return
    }
    // A la capa, sense AnimatedVisibility: aquesta no pintava res el primer fotograma (alçada
    // zero) i la fila creixia al segon. La teva es veu de seguida (mig opaca, sencera en 90 ms):
    // amb un fos de 200 ms des de zero, el que acabes d'enviar trigava a sortir.
    // Només entra un cop: en tornar a la vista en desplaçar-te, ja hi és (abans tornava a fer el fos).
    val seen = rememberSaveable(key) { mutableStateOf(false) }
    val pop = remember(key) { androidx.compose.animation.core.Animatable(if (seen.value) 1f else 0f) }
    val fade = remember(key) { androidx.compose.animation.core.Animatable(if (seen.value) 1f else if (mine) .6f else 0f) }
    LaunchedEffect(key) {
        if (seen.value) return@LaunchedEffect
        seen.value = true
        launch { fade.animateTo(1f, tween(if (mine) 90 else 200)) }
        pop.animateTo(1f, androidx.compose.animation.core.spring(dampingRatio = .62f, stiffness = 900f))
    }
    Box(Modifier.graphicsLayer {
        alpha = fade.value
        val scale = .86f + .14f * pop.value
        scaleX = scale
        scaleY = scale
        transformOrigin = androidx.compose.ui.graphics.TransformOrigin(if (mine) 1f else 0f, 1f)
    }) { content() }
}
@OptIn(ExperimentalFoundationApi::class)
@Composable
internal fun WindBubble(raw: GregalViewModel.PetMsg, accent: Color, lang: String = "ca", speaker: Wind? = null,
    speakerName: String = "", onSpeakerClick: (() -> Unit)? = null, indent: Dp = 0.dp,
    onCopy: (() -> Unit)? = null, onContinue: (() -> Unit)? = null,
    onRetry: (() -> Unit)? = null, onTransfer: (() -> Unit)? = null,
    /** Avís opcional en copiar un enllaç (p. ex. «Enllaç copiat»). */
    onCopied: (() -> Unit)? = null,
    /** El botó «Copia» de sota la resposta; sense, no surt. */
    onCopyText: (() -> Unit)? = null,
    /** Missatge a la cua sense connexió: treu-lo abans que surti. */
    onDiscard: (() -> Unit)? = null,
    /** Última bombolla de la seva ratxa (abans hi anava la cua; ara totes tenen la mateixa forma). */
    tail: Boolean = true,
    /** L'hora (i l'altaveu) només una vegada per ratxa: a l'última. */
    showMeta: Boolean = true,
    /** Per desar la resposta des del xip de proposta del vent; sense, el xip no surt. */
    vm: GregalViewModel? = null) {
    // El bloc ```choices són botons de resposta ràpida, no text de la bombolla.
    val m = remember(raw) { if (raw.from == "user") raw else raw.copy(text = windVisibleText(raw.text, raw.streaming)) }
    val mine = m.from == "user"
    if (m.kind == "error") {
        // Un torn que no ha arribat el diu el vent, al fil (128 al web): «No he pogut arribar-hi»,
        // el motiu en petit i com tornar-hi (el mateix text o continuar al servidor).
        val card = RoundedCornerShape(18.dp)
        Surface(color = Red.copy(alpha = 0.05f), shape = card,
            border = androidx.compose.foundation.BorderStroke(1.dp, Red.copy(alpha = 0.16f).compositeOver(Line)),
            modifier = Modifier.padding(vertical = 4.dp).widthIn(max = GregalChat.readingMax).testTag("wind-failed")) {
            Column(Modifier.padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 14.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Icon(Icons.Rounded.Warning, contentDescription = null, tint = Red, modifier = Modifier.size(18.dp))
                    Text(tr(lang, "app.vents.failedSay"), color = Ink, style = GregalType.chatBody)
                }
                Text(m.text, color = Muted, fontSize = GregalSize.small, lineHeight = 19.sp)
                if (onRetry != null || onTransfer != null) {
                    Row(Modifier.padding(top = 8.dp), horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) {
                        if (onRetry != null) Surface(onClick = onRetry, shape = GregalShape.pill, color = accent.copy(alpha = .14f),
                            border = androidx.compose.foundation.BorderStroke(1.dp, androidx.compose.ui.graphics.lerp(Line, accent, .5f))) {
                            Text(tr(lang, "app.vents.retry"), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold,
                                modifier = Modifier.padding(horizontal = 14.dp, vertical = 6.dp))
                        }
                        if (onTransfer != null) TextButton(onClick = onTransfer) {
                            Text(tr(lang, "app.vents.transferToServer"), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold)
                        }
                    }
                }
            }
        }
        return
    }
    val displayName = speakerName.ifBlank { speaker?.name.orEmpty() }
    // La teva, una bombolla discreta (les respostes ja no en porten): un vel de tinta,
    // perquè la superfície alta en fosc gairebé no es distingia del fons del xat.
    // Amb fons (WindChatLook.kt) la bombolla es fa opaca perquè el text no hi competeixi;
    // «Del color del vent» la tenyeix amb el seu color.
    val look = LocalChatLook.current
    val onWall = LocalChatOnWallpaper.current
    val bodyStyle = chatBodyStyle()
    val ownBackground = LocalPal.current.let { pal ->
        val veil = pal.ink.copy(alpha = if (pal.dark) .10f else .06f)
        when {
            look.bubbles == "color" && accent != Color.Unspecified -> windBubbleColor(accent, if (onWall) pal.surface else pal.page)
            onWall -> veil.compositeOver(pal.surface)
            else -> veil
        }
    }
    val ownText = Ink
    // L'hora arriba del backend en segons Unix; els missatges creats en aquesta
    // sessió (enviats per l'app) són en millis. Unificat a millis una sola volta.
    val tsMillis = remember(m.ts) { if (m.ts > 10_000_000_000L) m.ts else m.ts * 1000L }
    val receipt = remember(tsMillis, lang) {
        if (tsMillis > 0L) java.text.SimpleDateFormat("HH:mm", java.util.Locale.getDefault())
            .format(java.util.Date(tsMillis)) else ""
    }
    if (mine) {
        Column(Modifier.fillMaxWidth().padding(start = indent), horizontalAlignment = Alignment.End) {
            // Ample màxim 78 %: el Box el limita i la bombolla s'hi arrauleix a la dreta.
            Box(Modifier.fillMaxWidth(GregalChat.userWidth), contentAlignment = Alignment.CenterEnd) {
            Surface(
                shape = GregalShape.bubble,
                color = ownBackground,
                shadowElevation = 0.dp,
                // Prémer llarg copia el missatge en text pla (sense marques).
                modifier = Modifier.combinedClickable(
                    onClick = {}, onLongClick = { onCopy?.invoke() },
                ),
            ) {
                // Les fotos que envies tu també s'han de veure: amb text pla
                // sortia «![foto](gregal-image:…)» en lloc de la foto.
                val ownImages = remember(m.text) { richBlocks(m.text).filterIsInstance<Rich.Image>() }
                val ownText2 = remember(m.text) { stripMarkdownImages(m.text) }
                Column(
                    Modifier.padding(horizontal = GregalChat.bubblePadH, vertical = GregalChat.bubblePadV),
                    verticalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    for (img in ownImages) MdImage(img.url, img.alt, ownText, lang)
                    // Les adreces que escrius tu també s'obren d'un toc (com les del vent); sense cap
                    // adreça, el text tal qual, i prémer llarg el continua copiant.
                    val ownLinks = remember(ownText2, ownText) {
                        val segs = parseInline(ownText2)
                        if (segs.none { it is Seg.Link }) null else renderSegs(segs, ownText.copy(alpha = 0.12f), link = ownText)
                    }
                    val ownUri = LocalUriHandler.current
                    if (ownLinks != null) ClickableText(ownLinks, style = bodyStyle.copy(color = ownText),
                        modifier = Modifier.testTag("own-links"),
                        onClick = { off -> ownLinks.getStringAnnotations("URL", off, off).firstOrNull()?.let { runCatching { ownUri.openUri(it.item) } } })
                    else if (ownText2.isNotBlank()) Text(ownText2, style = bodyStyle, color = ownText)
                }
            }
            }
            // Rebut d'hora com el dots («Read 2:59 PM»): només als enviats
            // en aquesta sessió (l'historial antic no porta hora).
            if (m.kind == "queued") {
                // Escrit sense connexió: surt sol quan el servidor torni.
                Row(Modifier.padding(top = 2.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("⏳ " + tr(lang, "app.offline.pending"), fontSize = GregalSize.label, color = Sand)
                    // Un toc de debò (abans era la mida de la lletra, uns 16 dp).
                    if (onDiscard != null) Text(tr(lang, "app.offline.discard"), fontSize = GregalSize.caption, color = Ink.copy(alpha = 0.7f),
                        fontWeight = FontWeight.SemiBold, modifier = Modifier.clip(GregalShape.xs).clickable(onClick = onDiscard)
                            .padding(horizontal = 10.dp, vertical = 12.dp).testTag("discard-queued"))
                }
            } else if (m.kind.startsWith("steer")) {
                val note = when (m.kind) {
                    "steer_sending" -> if (lang == "en") "Sending…" else "S’està enviant…"
                    "steer_waiting" -> if (lang == "en") "Will send when this task ends" else "S’enviarà quan acabi la tasca"
                    "steer_uncertain" -> if (lang == "en") "Delivery unconfirmed. Not sent again." else "Sense confirmació de lliurament. No s’ha reenviat."
                    else -> if (lang == "en") "Added to the current task" else "Afegit a la tasca en curs"
                }
                Text("↳ " + note, style = GregalType.chatMeta,
                    color = if (m.kind == "steer_uncertain") WaitAmber else Muted,
                    modifier = Modifier.padding(top = 3.dp, end = 4.dp).testTag("steer-tag"))
            } else if (receipt.isNotEmpty() && showMeta) {
                Text(receipt, style = GregalType.chatMeta, color = Muted,
                    modifier = Modifier.padding(top = 3.dp, end = 4.dp))
            }
        }
        return
    }
    // Bombolla o superfície de lectura (regla pura a ChatThread.kt): les
    // respostes curtes van en bombolla suau com a qualsevol missatgeria; les
    // taules, el codi i les respostes llargues, a tot l'ample i sense caixa,
    // que dins d'una bombolla quedaven estretes i feixugues.
    // El text arriba a salts; es revela de forma contínua perquè la bombolla creixi suau.
    // Lletra a lletra (LiveText.kt): amb el tall a paraules senceres, una paraula
    // llarga o codi quedava quiet i saltava de cop.
    val shownText = rememberLiveText(m.text, m.streaming)
    // Blocs estables, un per paràgraf (com es pinta aquí): el que ja s'ha vist
    // no es refà mentre només creix l'últim paràgraf.
    val blocks = rememberLiveParagraphs(shownText, m.streaming)
    // Sempre superfície de lectura (sense bombolla): decidir-ho pel text feia que
    // la resposta nasqués en bombolla i, en passar de 900 caràcters o en arribar
    // una taula/codi, perdés la bombolla i canviés d'ample i de color a mig stream.
    val reading = true
    Row(
        Modifier.fillMaxWidth().padding(start = indent),
        horizontalArrangement = Arrangement.Start,
    ) {
        Box(
            if (reading) Modifier.fillMaxWidth()
            else Modifier.fillMaxWidth(GregalChat.assistantWidth).widthIn(max = GregalChat.assistantMax),
            contentAlignment = Alignment.CenterStart,
        ) {
            val dark = LocalPal.current.dark
            Surface(
                shape = GregalShape.bubble,
                // Damunt d'un fons, la resposta porta una làmina de la superfície: es llegeix sempre.
                color = if (onWall) Superficie.copy(alpha = .92f) else if (reading) Color.Transparent else SuperficieAlta,
                shadowElevation = 0.dp,
                // Prémer llarg copia la resposta en text pla (sense marques).
                // Sense animateContentSize en directe: cada línia nova rellançava
                // l'animació i retallava el text per baix, i amb el seguiment del
                // final tota la resposta pujava a esgraons a 30 Hz (el tremolor).
                modifier = (if (reading) Modifier.fillMaxWidth().widthIn(max = GregalChat.readingMax) else Modifier)
                    .combinedClickable(
                    onClick = {}, onLongClick = { onCopy?.invoke() },
                ),
            ) {
                val uri = LocalUriHandler.current
                val linkCtx = LocalContext.current
                // Color d'enllaç llegible + blocs parsejats: tot amb remember perquè
                // no es recalculi a cada recomposició (streaming, scroll, teclat).
                // El parse viu a més en cau global: en tornar a la pantalla no se'n
                // refà ni un.
                val link = remember(accent, dark) { readableLink(accent, dark) }
                // El codi en línia, dins la bombolla (que ja és surfaceHi), sobre la superfície.
                val codeBg = if (reading) CodeDark else Superficie
                Column(
                    if (reading && !onWall) Modifier.padding(horizontal = 6.dp, vertical = 6.dp)
                    else Modifier.padding(horizontal = GregalChat.bubblePadH, vertical = GregalChat.bubblePadV),
                    verticalArrangement = Arrangement.spacedBy(GregalChat.blockGap)) {
                    if (displayName.isNotBlank()) WindByline(displayName, accent, speaker, onSpeakerClick)
                    // En directe el markdown parcial es trencaria: text pla net
                    // (sense marques crues) fins al done. El cursor que
                    // pampallugueja diu «ho està escrivint ara».
                    // En directe es pinta igual que acabat (sense cau: cada prefix és
                    // nou). Abans era text pla fins al done i, en canviar a
                    // markdown, títols, llistes i taules saltaven de mida de cop.
                    if (m.streaming && shownText.isBlank()) TypingCursor(accent)
                    // Prémer llarg el text el selecciona per copiar-ne un tros, com a qualsevol app de
                    // missatges; abans obria Comparteix i no es podia triar res (Comparteix és a sota).
                    androidx.compose.foundation.text.selection.SelectionContainer { Column(verticalArrangement = Arrangement.spacedBy(GregalChat.blockGap)) { for (b in blocks) {
                        when (b) {
                            // Cada paràgraf és un bloc: una línia en blanc sencera feia més aire que entre una llista i el codi.
                            // El bloc ja és un sol paràgraf (rememberLiveParagraphs).
                            is Rich.Inline -> remember(b, link, codeBg) { renderSegs(b.segs, codeBg, link = link) }.let { rich ->
                                ClickableText(
                                    rich,
                                    style = MaterialTheme.typography.bodyMedium.merge(bodyStyle).copy(color = Tinta),
                                    onClick = { off ->
                                        rich.getStringAnnotations("URL", off, off).firstOrNull()?.let {
                                            runCatching { uri.openUri(WebPreviewLogic.serverLink(it.item, WebPreviewLogic.serverBase(linkCtx))) }
                                        }
                                    },
                                )
                            }
                            is Rich.Code -> if (WebPreviewLogic.kind(b.lang, b.code).isNotEmpty()) CodePreviewBlock(WebPreviewLogic.kind(b.lang, b.code), b.code, lang) else CopyableCode(b.code, lang, dark)
                            // Cada bloc va amb la seva clau: en créixer l'últim, els
                            // altres no es tornen a compondre ni a mesurar.
                            is Rich.Table -> key(b) { MdTable(b.headers, b.rows, lang) }
                            is Rich.Result -> key(b) { GregalResultCard(b.spec, if (accent != Color.Unspecified) accent else Sea, lang, tsMillis) }
                            is Rich.Chart -> key(b) { ChartBlock(b.spec, accent, dark) }
                            is Rich.Card -> key(b) { RichCardBlock(b.card, if (accent != Color.Unspecified) accent else Sea, lang) }
                            is Rich.Image -> key(b) { MdImage(b.url, b.alt, link, lang) }
                            is Rich.Keep -> if (vm != null && !m.streaming) key(b) { KeepChip(vm, lang, m.text, b, link) }
                        }
                    }
                    } }
                    if (m.streaming && shownText.isNotBlank()) TypingCursor(accent)
                    // Enllaços del missatge com a pastilles per copiar d'un toc:
                    // al mòbil, obrir-los al navegador és fàcil; copiar-los, no.
                    if (!m.streaming) MessageLinks(lang, m.text, link, onCopied = onCopied)
                    // Parcial: el vent s'ha quedat a mitges (pressupost exhaurit).
                    // El botó reprèn la resposta pel mateix fil, sense preguntar.
                    if (onContinue != null && m.parcial && !m.streaming) {
                        TextButton(onClick = onContinue, contentPadding = PaddingValues(0.dp)) {
                            Text(tr(lang, "app.vents.continue"), color = link,
                                fontSize = GregalSize.small, fontWeight = FontWeight.Bold)
                        }
                    }
                    // Hora de la bombolla: tot missatge durador en porta una;
                    // els antics (ts=0) i els que estan en directe, no.
                    // L'hora i l'altaveu per escoltar la resposta (com els grans assistents).
                    if (!m.streaming && showMeta) Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(top = 2.dp)) {
                        if (tsMillis > 0L) Text(receipt, style = GregalType.chatMeta, color = Muted)
                        Spacer(Modifier.weight(1f, fill = false).widthIn(min = 8.dp))
                        // Copia d'un toc, a la vista: abans només s'hi arribava prement llarg i triant-ho a Comparteix.
                        if (onCopyText != null) IconButton(onClick = onCopyText, modifier = Modifier.size(36.dp).testTag("copy-reply")) {
                            Icon(androidx.compose.material.icons.Icons.Rounded.ContentCopy, contentDescription = tr(lang, "app.vents.copy"),
                                tint = Tinta.copy(alpha = 0.32f), modifier = Modifier.size(18.dp))
                        }
                        if (onCopyText != null && onCopy != null) IconButton(onClick = onCopy, modifier = Modifier.size(36.dp).testTag("share-reply")) {
                            Icon(androidx.compose.material.icons.Icons.Rounded.Share, contentDescription = tr(lang, "app.vents.share"),
                                tint = Tinta.copy(alpha = 0.32f), modifier = Modifier.size(18.dp))
                        }
                        ReadAloudButton("msg:" + m.ts + ":" + m.text.hashCode(), m.text, lang, Tinta.copy(alpha = 0.32f))
                    }
                }
            }

        }
    }
}

/**
 * La conversa d'un avís (o d'un enllaç) que encara no és a la llista: abans deia «Esperant les dades»
 * per sempre i «Recarrega» no feia res que es veiés (ni tornava a demanar les converses compartides).
 * Ara ho torna a demanar tot sol, i si al cap d'uns segons no hi és, ho diu clar: sol ser una
 * conversa de l'altre lloc (aquest mòbil o el servidor) o una que ja no existeix.
 */
@Composable
internal fun MissingConversation(vm: GregalViewModel, lang: String, key: String) {
    val en = lang == "en"
    var tries by remember(key) { mutableIntStateOf(0) }
    var waiting by remember(key) { mutableStateOf(true) }
    val conn by vm.conn.collectAsState()
    LaunchedEffect(key, tries) {
        waiting = true
        vm.loadWinds(); vm.loadRotllanes()
        if (key.startsWith("shared:") && conn.host.isNotBlank()) runCatching { SharedChatsStore.refresh(conn.api()) }
        kotlinx.coroutines.delay(5_000)
        waiting = false
    }
    Column(Modifier.fillMaxSize().background(Pagina).padding(20.dp).testTag("missing-conversation"), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        TextButton(onClick = { vm.openVentsChat(null) }) { Text(tr(lang, "app.vents.back")) }
        if (waiting) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                CircularProgressIndicator(Modifier.size(18.dp), strokeWidth = 2.dp)
                Text(if (en) "Opening the conversation…" else "Obrint la conversa…", color = Ink)
            }
        } else {
            Text(if (en) "This conversation isn't here" else "Aquesta conversa no és aquí", color = Ink, fontWeight = FontWeight.SemiBold)
            Text(if (en) (if (conn.local) "It may be on your server: open it from there, or switch in Settings. Nothing was sent again." else "It may be on this phone, or it no longer exists. Nothing was sent again.")
                else (if (conn.local) "Potser és al servidor: obre-la des d'allà o canvia-hi a Configuració. No s'ha tornat a enviar res." else "Potser és en aquest mòbil, o ja no existeix. No s'ha tornat a enviar res."),
                color = Muted, fontSize = GregalSize.small)
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Button(onClick = { vm.openVentsChat(null) }) { Text(if (en) "Back to Vents" else "Torna als Vents") }
                OutlinedButton(onClick = { tries++ }, modifier = Modifier.testTag("missing-retry")) { Text(if (en) "Try again" else "Torna-ho a provar") }
            }
        }
    }
}

/** Avatar pixel-art 16x16 d'una mascota, dibuixat amb Canvas (PICO-8). */
@Composable
fun PetAvatar(petId: String, size: Int = 48) {
    val grid = remember(petId) { PetAvatars.grid(petId) }
    val px = remember(petId) { PetAvatars.pixels(grid) }
    Canvas(Modifier.size(size.dp)) {
        val cell = this.size.width / 16f
        for (y in 0 until 16) {
            for (x in 0 until 16) {
                drawRect(
                    color = Color(px[y][x]),
                    topLeft = Offset(x * cell, y * cell),
                    size = Size(cell, cell),
                )
            }
        }
    }
}


/** Icona del calaix: la carona del vent actiu (o un vent genèric). */
@Composable
fun DrawerWindIcon(vm: GregalViewModel) {
    val winds by vm.winds.collectAsState()
    val active by vm.activeWind.collectAsState()
    val wind = active ?: winds.firstOrNull()
    if (wind != null) {
        WindFace(size = 24, accent = Color(wind.argb), style = wind.faceStyle)
    } else {
        Icon(Icons.Rounded.AutoAwesome, null)
    }
}

/**
 * «Convoca una colla»: escrius l'encàrrec, Gregal proposa qui el pot fer (els
 * vents que ja hi encaixen i especialistes nous amb el seu color i ofici) i,
 * en acceptar, s'obre la rotllana on en parlen i després el fan.
 */
@Composable
private fun CrewSheet(vm: GregalViewModel, lang: String, ui: GregalViewModel.CrewUi, winds: List<Wind>) {
    var task by remember(ui.task) { mutableStateOf(ui.task) }
    GregalDialog(onDismissRequest = { if (!ui.starting) vm.closeCrew() }, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(shape = RoundedCornerShape(28.dp), color = Superficie, modifier = Modifier.fillMaxWidth().padding(16.dp)) {
            Column(Modifier.verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(tr(lang, "app.crew.title"), color = Ink, fontSize = GregalSize.title, fontWeight = FontWeight.Bold)
                Text(tr(lang, "app.crew.intro"), color = Muted, fontSize = GregalSize.small, lineHeight = 19.sp)
                OutlinedTextField(task, { task = it }, enabled = !ui.loading && !ui.starting,
                    placeholder = { Text(tr(lang, "app.crew.hint"), color = Faint) }, minLines = 2, maxLines = 5,
                    shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth())
                val p = ui.proposal
                if (p == null) {
                    if (ui.loading) Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        TypingDots(Sea); Text(tr(lang, "app.crew.thinking"), color = Muted, fontSize = GregalSize.small)
                    }
                    if (ui.error) CrewError(lang, ui.errorText)
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                        TextButton(onClick = { vm.closeCrew() }) { Text(tr(lang, "app.crew.cancel"), color = Muted) }
                        Spacer(Modifier.weight(1f))
                        PrimaryPill(tr(lang, "app.crew.propose"), { vm.proposeCrew(task) }, enabled = task.isNotBlank() && !ui.loading)
                    }
                } else {
                    if (p.plan.isNotBlank()) Text(p.plan, color = Tinta, fontSize = GregalSize.body, lineHeight = 20.sp)
                    p.reuse.forEach { r ->
                        val w = winds.firstOrNull { it.id == r.id } ?: Wind(r.id, r.name, "#BFCCA8", r.role)
                        CrewMemberRow(lang, w, r.why, isNew = false)
                    }
                    p.create.forEach { c -> CrewMemberRow(lang, c.wind, c.why, isNew = true) }
                    if (ui.error) CrewError(lang, ui.errorText)
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
                        TextButton(onClick = { vm.closeCrew() }, enabled = !ui.starting) { Text(tr(lang, "app.crew.cancel"), color = Muted) }
                        Spacer(Modifier.weight(1f))
                        if (ui.starting) TypingDots(Sea)
                        else PrimaryPill(tr(lang, "app.crew.start"), { vm.startCrew() })
                    }
                }
            }
        }
    }
}

@Composable
private fun CrewMemberRow(lang: String, w: Wind, why: String, isNew: Boolean) {
    val accent = Color(w.argb)
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp))
            .background(if (isNew) SeaSoft(0.08f) else SuperficieAlta.copy(alpha = 0.5f))
            .border(1.dp, if (isNew) Sea.copy(alpha = 0.35f) else Line, RoundedCornerShape(18.dp))
            .padding(10.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        WindFace(size = 48, accent = accent, style = w.faceStyle, showKit = true)
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(w.name, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.Bold)
                if (isNew) Text(tr(lang, "app.crew.new"), color = Sea, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold,
                    modifier = Modifier.background(SeaSoft(0.14f), RoundedCornerShape(999.dp)).padding(horizontal = 7.dp, vertical = 2.dp))
            }
            Text(w.role, color = Muted, fontSize = GregalSize.caption)
            if (why.isNotBlank()) Text(why, color = Tinta, fontSize = GregalSize.caption, lineHeight = 17.sp)
        }
    }
}

/** Un xat des d'on demanem un resum a la wiki (vent o rotllana). */
internal data class ChatTarget(val nom: String, val windId: String?, val rotId: String?)

/**
 * On viuen els vents, d'un toc: «Al mòbil» (tot es queda aquí, sense cap
 * ordinador) o al servidor desat (feines llargues que continuen amb l'app
 * tancada). El punt diu si el servidor respon. Cada lloc té els seus vents i
 * converses: el text de sota ho recorda.
 */
@Composable
internal fun WhereSwitch(vm: GregalViewModel, lang: String) {
    val conn by vm.conn.collectAsState()
    val reach by vm.serverReach.collectAsState()
    val switching by vm.switchingWhere.collectAsState()
    val local by vm.localState.collectAsState()
    val onServer = !conn.local
    val canLocal = remember { vm.localAvailable() }
    // La provabilitat del servidor es mira només mentre es veu l'interruptor.
    LifecyclePoll(onServer) {
        while (true) {
            vm.checkServerReach()
            kotlinx.coroutines.delay(60_000)
        }
    }
    val serverName = vm.savedServerName().ifBlank { tr(lang, "app.where.server") }
    Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp)) {
        Row(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(22.dp)).background(SuperficieAlta.copy(alpha = .55f)).padding(4.dp),
            horizontalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            @Composable
            fun Option(selected: Boolean, enabled: Boolean, onClick: () -> Unit, content: @Composable RowScope.() -> Unit) {
                Row(
                    Modifier.weight(1f).clip(RoundedCornerShape(18.dp))
                        .background(if (selected) SeaSoft(.22f) else Color.Transparent)
                        .clickable(enabled = enabled && !selected && !switching, onClick = onClick)
                        .semantics { this.selected = selected }
                        .padding(vertical = 9.dp, horizontal = 10.dp),
                    horizontalArrangement = Arrangement.Center,
                    verticalAlignment = Alignment.CenterVertically,
                    content = content,
                )
            }
            Option(!onServer, canLocal, { vm.switchWhere(false) }) {
                Text("📱 " + tr(lang, "app.where.phone"), color = if (!onServer) Ink else Muted, fontSize = GregalSize.body,
                    fontWeight = if (!onServer) FontWeight.SemiBold else FontWeight.Normal, maxLines = 1)
            }
            Option(onServer, true, { vm.switchWhere(true) }) {
                val dot = reachDot(reach, switching)
                Box(Modifier.size(8.dp).clip(CircleShape).background(dot))
                Spacer(Modifier.width(7.dp))
                Text(if (vm.hasSavedServer()) serverName else tr(lang, "app.where.addServer"),
                    color = if (onServer) Ink else Muted, fontSize = GregalSize.body,
                    fontWeight = if (onServer) FontWeight.SemiBold else FontWeight.Normal,
                    maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
        val hint = when {
            switching || local is LocalState.Starting -> tr(lang, "app.where.switching")
            onServer -> tr(lang, "app.where.phoneOther")
            reach == false && vm.hasSavedServer() -> tr(lang, "app.where.serverDown", serverName)
            else -> tr(lang, "app.where.phoneHint")
        }
        Text(hint, color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp, modifier = Modifier.padding(start = 6.dp, top = 5.dp))
    }
}


/** Triar secció: llistar les que hi ha (afegir-hi la fila) o crear-ne una de nova. */
@Composable
private fun SectionPickerDialog(vm: GregalViewModel, lang: String, targetKey: String?, onClose: () -> Unit) {
    val meta by vm.windsMeta.collectAsState()
    var name by remember { mutableStateOf("") }
    GregalDialog(onDismissRequest = onClose) {
        Surface(shape = RoundedCornerShape(20.dp), color = Superficie, shadowElevation = 6.dp) {
            Column(Modifier.padding(horizontal = 20.dp, vertical = 16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(tr(lang, "app.vents.sections"), fontSize = GregalSize.large, fontWeight = FontWeight.ExtraBold, color = Ink)
                // Seccions que ja existeixen: un toc afegeix (o treu) la conversa.
                meta.sections.forEach { sec ->
                    val inIt = targetKey != null && targetKey in sec.items
                    TextButton(
                        onClick = {
                            if (targetKey != null) vm.toggleSectionItem(sec.id, targetKey)
                            onClose()
                        },
                        modifier = Modifier.fillMaxWidth(),
                        contentPadding = PaddingValues(vertical = 8.dp),
                    ) { Text((if (inIt) "✓ " else "") + sec.name + " · " + sec.items.size, modifier = Modifier.fillMaxWidth()) }
                }
                if (meta.sections.isEmpty()) Text(tr(lang, "app.vents.sectionsEmpty"), color = Muted, fontSize = GregalSize.small)
                OutlinedTextField(
                    value = name, onValueChange = { name = it },
                    label = { Text(tr(lang, "app.vents.newSectionName")) },
                    singleLine = true, shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    TextButton(onClick = onClose) { Text(tr(lang, "app.vents.chatCancel")) }
                    TextButton(
                        onClick = {
                            val n = name.trim()
                            if (n.isNotEmpty()) { vm.createSection(n, targetKey); onClose() }
                        },
                        enabled = name.trim().isNotEmpty(),
                    ) { Text(tr(lang, "app.vents.createSection")) }
                }
            }
        }
    }
}

/** «No s'ha pogut fer» i, a sota, el motiu de debò (es pot seleccionar per copiar-lo). */
@Composable
private fun CrewError(lang: String, detail: String) {
    Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Text(tr(lang, "app.crew.error"), color = Red, fontSize = GregalSize.small)
        if (detail.isNotBlank()) androidx.compose.foundation.text.selection.SelectionContainer {
            Text(detail, color = Muted, fontSize = GregalSize.label, lineHeight = 14.sp, modifier = Modifier.testTag("crew-error-detail"))
        }
    }
}

/** On comença la tirada plegada on és idx: debat d'una colla o respostes consultades (163); -1 si no n'és. */
internal fun debateRunStart(msgs: List<GregalViewModel.PetMsg>, idx: Int): Int {
    val kind = msgs.getOrNull(idx)?.kind
    if (kind != "debate" && kind != "consult" && kind != "progress") return -1
    var i = idx
    while (i > 0 && msgs[i - 1].kind == kind) i--
    return i
}

internal fun debateRunEnd(msgs: List<GregalViewModel.PetMsg>, start: Int): Int {
    var end = start
    while (end + 1 < msgs.size && msgs[end + 1].kind == msgs[start].kind) end++
    return end
}

@Composable
internal fun WindUpdateHeader(lang: String, count: Int, latest: String, open: Boolean, onToggle: () -> Unit) {
    val title = if (lang == "en") {
        if (count == 1) "1 task update" else "$count task updates"
    } else if (count == 1) "1 nota de seguiment" else "$count notes de seguiment"
    Row(Modifier.fillMaxWidth().padding(top = 4.dp).clip(RoundedCornerShape(14.dp))
        .clickable(onClick = onToggle, role = androidx.compose.ui.semantics.Role.Button,
            onClickLabel = if (lang == "en") { if (open) "Collapse" else "Expand" } else if (open) "Plega" else "Desplega")
        .heightIn(min = 48.dp).padding(horizontal = 8.dp, vertical = 6.dp).testTag("wind-updates"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(title, color = Muted, fontSize = GregalSize.small, fontWeight = FontWeight.Medium)
            if (!open && latest.isNotBlank()) Text(stripMdInline(latest).trim(), color = Ink, fontSize = GregalSize.small,
                maxLines = 2, overflow = TextOverflow.Ellipsis)
        }
        Icon(if (open) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null, tint = Muted,
            modifier = Modifier.size(18.dp))
    }
}

/** La línia d'un debat plegat: qui hi ha parlat, quantes intervencions i l'última. */
@Composable
private fun DebateHeader(lang: String, msgs: List<GregalViewModel.PetMsg>, start: Int, faces: List<Wind>, open: Boolean, onToggle: () -> Unit) {
    val run = msgs.subList(start, debateRunEnd(msgs, start) + 1)
    val who = run.mapNotNull { m -> faces.firstOrNull { it.id == m.speakerId } }.distinctBy { it.id }
    val consult = run[0].kind == "consult"
    val asked = run.map { it.speakerId }.distinct()
    val title = when {
        !consult -> tr(lang, "app.crew.debate", run.size)
        asked.size == 1 -> tr(lang, "app.vents.askedWind", who.firstOrNull()?.name ?: run[0].speakerName)
        else -> tr(lang, "app.vents.askedWinds", asked.size)
    }
    // Al debat cada missatge porta «Nom: »; la resposta consultada, no.
    val last = stripMdInline(if (consult) run.last().text else run.last().text.substringAfter(": ")).replace(Regex("\\s+"), " ").trim()
    Surface(onClick = onToggle, shape = RoundedCornerShape(14.dp), color = SuperficieAlta.copy(alpha = .45f),
        modifier = Modifier.fillMaxWidth().padding(top = 10.dp).testTag("crew-debate")) {
        Row(Modifier.padding(horizontal = 12.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            who.take(4).forEach { WindFace(size = 22, accent = Color(it.argb), style = it.faceStyle) }
            Column(Modifier.weight(1f)) {
                Text(title, color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold)
                if (!open) Text(last, color = Muted, fontSize = GregalSize.small, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
            Text(if (open) "▴" else "▾", color = Muted, fontSize = GregalSize.large)
        }
    }
}

/** Les cares es queden quietes mentre el dit llisca el fil: el dibuix no canvia i
 *  no cal repintar-lo a cada fotograma just quan la llista necessita el marge. */
@Composable
private fun QuietWhileScrolling(list: LazyListState, content: @Composable () -> Unit) {
    val motion = LocalWindMotion.current && !list.isScrollInProgress
    CompositionLocalProvider(LocalWindMotion provides motion) { content() }
}

/** La colla ha preguntat i espera: la resposta del camp de sota la reprèn. */
@Composable
private fun CrewQuestionCard(lang: String, accent: Color) {
    Surface(shape = RoundedCornerShape(14.dp), color = accent.copy(alpha = .14f),
        modifier = Modifier.fillMaxWidth().padding(top = 6.dp).testTag("crew-question")) {
        Text("❓ " + tr(lang, "app.crew.waitingAnswer"), color = Ink, fontSize = GregalSize.small, lineHeight = 18.sp,
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 9.dp))
    }
}

/**
 * El final del fil, com a qualsevol missatgeria: **enviar hi porta**, i mentre la
 * resposta creix la vista baixa amb ella fins que el dit la mou.
 *
 * Abans el missatge enviat pujava a dalt de tot i la llista es quedava quieta
 * (una llista de l'espai reservat sota). Eren dos salts instantanis seguits
 * —baixar al final i tornar a pujar— i això és el que es notava com a relliscós.
 */
internal class ChatFollowState(private val list: LazyListState, private val openedDuringReply: Boolean = false) {
    /** S'ha enviat: en entrar el teu missatge, la vista hi va. */
    internal var armed = false
    /** Has arrossegat des que vas enviar: la llista ja no es mou sola. */
    internal var dragged = false
    /** Has tocat «Ves al final» o has enviat: la vista segueix el que creix a baix. */
    internal var stick = false
    /** Acabes d'enviar i la llista encara hi llisca: «Ves al final» no ha de parpellejar mentrestant. */
    internal var settling by mutableStateOf(false)
    internal var sends by mutableIntStateOf(0)
    /** El fil passa de la pantalla: surt el botó per anar al final. */
    val behind: Boolean get() = list.canScrollForward && !settling

    fun send() { armed = true; settling = true; sends++ }

    /** El que acabes d'enviar entra lliscant, un sol cop; seguir la resposta que creix és sec. */
    internal var glide = false
    private var tall = 0

    /**
     * La llista canvia d'alçada (el teclat puja fotograma a fotograma, el camp creix): si el
     * final era a la vista, hi continua en aquest mateix mesurament, enganxat al compositor
     * com a qualsevol missatgeria. [keepPinned] ho corregeix després del layout, un fotograma
     * tard: mentre el teclat pujava, l'últim missatge anava mig tapat al darrere.
     */
    internal fun resized(height: Int) {
        val was = tall.also { tall = height }
        if (was == 0 || height >= was) return
        androidx.compose.runtime.snapshots.Snapshot.withoutReadObservation {
            val total = list.layoutInfo.totalItemsCount
            if (total > 0 && !list.isScrollInProgress && !list.canScrollForward) list.requestScrollToItem(total - 1, Int.MAX_VALUE)
        }
    }

    /**
     * Cap al final després d'enviar. Des del final mateix, el missatge nou només queda una
     * bombolla per sota: la llista hi llisca ([ChatGlideMs]) en lloc de saltar. Des de més
     * amunt, o sense moviment, de cop.
     */
    internal suspend fun land() {
        if (list.isScrollInProgress || !list.canScrollForward) return
        val slide = glide.also { glide = false }
        val info = list.layoutInfo
        val last = info.visibleItemsInfo.lastOrNull()
        val gap = if (last != null && last.index == info.totalItemsCount - 1)
            last.offset + last.size - (info.viewportEndOffset - info.afterContentPadding) else 0
        if (slide && gap in 1..info.viewportSize.height / 2)
            list.animateScrollBy(gap.toFloat(), tween(ChatGlideMs, easing = androidx.compose.animation.core.FastOutSlowInEasing))
        if (list.canScrollForward) list.scrollToLatest()
    }

    // La píndola «Ves al final» glissa: un salt sec a mitja conversa desorienta.
    // [animate] és per a qui ha de saber on és quan torna (les proves): amb el
    // rellotge aturat, una animació no acaba mai.
    suspend fun toEnd(animate: Boolean = true) {
        stick = true; dragged = false
        if (animate) list.animateToLatest() else list.scrollToLatest()
    }

    private var room = 0
    private var atBottom = false
    private var previousCount = 0
    private var previousFirst = -1
    private var previousOffset = -1

    /** El contingut ha crescut: si seguim el final, la vista hi baixa. */
    internal suspend fun keepPinned(info: androidx.compose.foundation.lazy.LazyListLayoutInfo) {
        val was = room.also { room = info.viewportSize.height - info.beforeContentPadding - info.afterContentPadding }
        val wasBottom = atBottom.also { atBottom = !list.canScrollForward }
        // Cached history may be replaced after the first frame. A bubble can
        // also grow in place when Markdown or an image finishes measuring.
        val changedCount = previousCount != info.totalItemsCount
        val sameAnchor = previousFirst == list.firstVisibleItemIndex &&
            previousOffset == list.firstVisibleItemScrollOffset
        previousCount = info.totalItemsCount
        previousFirst = list.firstVisibleItemIndex
        previousOffset = list.firstVisibleItemScrollOffset
        // El teclat s'obre (o es plega) amb el final a la vista: l'últim missatge no queda tapat.
        if (list.isScrollInProgress) return
        if (wasBottom && room < was && !dragged) return list.scrollToLatest()
        if (dragged) return
        if (!stick) {
            // An existing typing indicator becomes the live reply in place.
            // Keep the question still while the short reply is already visible.
            val last = info.visibleItemsInfo.lastOrNull()
            val pendingVisible = openedDuringReply && last != null &&
                last.index == info.totalItemsCount - 1 && last.size < room / 2
            if (wasBottom && !pendingVisible && !armed && !settling && list.canScrollForward && (changedCount || sameAnchor)) {
                list.scrollToLatest()
            }
            return
        }
        land()
    }
}

@Composable
internal fun rememberChatFollow(list: LazyListState, key: Any, lastSent: Any?, busyAtOpen: Boolean = false): ChatFollowState {
    val follow = remember(list, key) { ChatFollowState(list, busyAtOpen) }
    val motion = windMotionEnabled()
    LaunchedEffect(list, follow) {
        list.interactionSource.interactions.collect {
            if (it is androidx.compose.foundation.interaction.DragInteraction.Start) { follow.dragged = true; follow.stick = false }
        }
    }
    LaunchedEffect(follow, lastSent) {
        if (!follow.armed || lastSent == null) return@LaunchedEffect
        follow.armed = false; follow.dragged = false; follow.stick = true
        // Enviar des de dalt et porta al final, com a WhatsApp; des del final, la bombolla nova hi entra lliscant.
        follow.glide = motion
        follow.land()
    }
    LaunchedEffect(follow, follow.sends) {
        if (!follow.settling) return@LaunchedEffect
        // Pel rellotge dels fotogrames (a les proves, el virtual): el temps de lliscar i una mica més.
        val start = withFrameNanos { it }
        while (withFrameNanos { it } - start < (ChatGlideMs + 300) * 1_000_000L) Unit
        follow.settling = false
    }
    LaunchedEffect(list, follow) {
        // Do not observe layout changes or start coroutines on every frame of a drag or fling.
        snapshotFlow { if (list.isScrollInProgress) null else list.layoutInfo }.collect { info ->
            if (info == null) return@collect
            if (follow.dragged && !list.canScrollForward && list.canScrollBackward) {
                follow.dragged = false
                follow.stick = true
            }
            // Un dit atura el moviment sense acabar amb aquest observador.
            kotlinx.coroutines.coroutineScope { launch { follow.keepPinned(info) }.join() }
        }
    }
    return follow
}

/**
 * Un xat que en Gregal ha obert (eina `wind`, `group`) rep el teu primer missatge sense passar
 * pel teclat: la llista segueix igualment el final, com si l'haguessis enviat tu.
 */
@Composable
private fun FollowChatJump(vm: GregalViewModel, link: String, follow: ChatFollowState) {
    val jumped by vm.jumpSent.collectAsState()
    LaunchedEffect(follow, jumped) {
        if (jumped != link) return@LaunchedEffect
        vm.jumpSeen(); follow.toEnd(animate = false)
    }
}

/** Quant (ms) triga la bombolla enviada a entrar lliscant: prou per seguir-la amb la vista, sense fer esperar. */
internal const val ChatGlideMs = 220

/**
 * [ChatFollowState.resized] a la llista d'un xat: el final del fil segueix el teclat en el
 * mateix fotograma. Va just després de la mida de la llista (fillMaxSize, weight).
 */
internal fun Modifier.keepChatEnd(follow: ChatFollowState): Modifier = layout { measurable, constraints ->
    if (constraints.hasBoundedHeight) follow.resized(constraints.maxHeight)
    val placeable = measurable.measure(constraints)
    layout(placeable.width, placeable.height) { placeable.place(0, 0) }
}

/** Índex inicial «pel final»: la llista el retalla a l'últim element i omple cap amunt. */
private const val OpenAtEnd = Int.MAX_VALUE / 2

/** Obre cada fil pel final, sense recuperar la posició d’una visita anterior.
 * El destí de les notificacions continua sent el xat, encara que canviï el fil. */
@Composable
internal fun rememberChatList(id: String, ready: Boolean, thread: String = ""): LazyListState {
    // Si l’historial arriba més tard, no reutilitzem la posició de la pantalla buida.
    val opened = remember(id, thread) { booleanArrayOf(false) }
    val list = remember(id, thread, ready || opened[0]) { LazyListState(OpenAtEnd) }
    LaunchedEffect(list, ready) {
        if (!ready || opened[0]) return@LaunchedEffect
        snapshotFlow { list.layoutInfo.totalItemsCount }.first { it > 0 }
        opened[0] = true
        if (MessageFocus.request.value?.target != id && !list.isScrollInProgress) {
            list.scrollToLatest()
        }
    }
    return list
}

/** A tall last bubble must be aligned at its bottom, not its top. */
internal suspend fun LazyListState.scrollToLatest() {
    val last = layoutInfo.totalItemsCount - 1
    if (last >= 0) scrollToItem(last, Int.MAX_VALUE)
}

/** Com [scrollToLatest], però amb el moviment que fa un missatger en tornar-hi. */
internal suspend fun LazyListState.animateToLatest() {
    val last = layoutInfo.totalItemsCount - 1
    if (last >= 0) animateScrollToItem(last, Int.MAX_VALUE)
}

/** Píndola que apareix quan has pujat a llegir: un toc i tornes a l'últim missatge. */
@Composable
internal fun BoxScope.LatestPill(lang: String, visible: Boolean, onClick: () -> Unit) {
    // Puja des de sota amb una molla i se'n va fonent-se: aparèixer i desaparèixer de cop
    // feia parpellejar la cantonada cada cop que el final del fil entrava i sortia de la vista.
    val motion = windMotionEnabled()
    AnimatedVisibility(visible,
        modifier = Modifier.align(Alignment.BottomEnd).padding(end = 18.dp, bottom = 14.dp),
        enter = if (motion) fadeIn(tween(160)) + slideInVertically(spring(dampingRatio = .7f, stiffness = 700f)) { it } +
            androidx.compose.animation.scaleIn(spring(dampingRatio = .7f, stiffness = 700f), initialScale = .8f) else EnterTransition.None,
        exit = if (motion) fadeOut(tween(120)) + androidx.compose.animation.scaleOut(tween(120), targetScale = .9f) else ExitTransition.None) {
        Surface(onClick = onClick, shape = RoundedCornerShape(999.dp), color = Ink, shadowElevation = 3.dp,
            modifier = Modifier.testTag("latest-pill")) {
            Row(Modifier.padding(start = 14.dp, end = 10.dp, top = 8.dp, bottom = 8.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(tr(lang, "app.vents.latest").trimEnd('↓', ' '), color = Superficie, fontSize = GregalSize.caption)
                Icon(Icons.Rounded.KeyboardArrowDown, null, tint = Superficie, modifier = Modifier.size(16.dp))
            }
        }
    }
}

/**
 * El fil amb la resposta que ve: mentre el vent treballa i encara no escriu, una
 * fila en directe buida al lloc on creixerà el text. Els punts, el text en directe
 * i la resposta acabada són així la mateixa fila (la clau és l'índex) i la llista
 * no en canvia cap per una altra, que és el salt que es veia en arribar el text.
 */
internal fun withPendingReply(msgs: List<GregalViewModel.PetMsg>, working: Boolean): List<GregalViewModel.PetMsg> =
    if (working && msgs.none { it.streaming }) msgs + GregalViewModel.PetMsg("pet", "", streaming = true) else msgs

/**
 * Claus per fila de xat. La posició no val: quan el fil es torna a omplir
 * (o n'arriba un de més antic) totes les bombolles canvien de lloc, la llista
 * sencera es recompon i l'scroll salta a una altra banda. Amb una clau
 * d'identitat, el que ja es veia es queda on era.
 *
 * `idOf` ha de ser estable en el temps (una marca del servidor, no el text:
 * un missatge en directe canvia a cada fragment). Si dues files coincideixen
 * —mateix segon, mateix parlant— es desenmpalen amb un contador.
 */
internal fun <T> chatRowKeys(items: List<T>, idOf: (T) -> String): List<String> {
    val used = HashSet<String>(items.size)
    val seen = HashMap<String, Int>(items.size)
    return items.map { item ->
        val base = idOf(item)
        var n = seen.merge(base, 1) { a, b -> a + b } ?: 1
        var key = if (n == 1) base else "$base#$n"
        // Un identificador que ja porta el sufix no pot xocar amb el d'una altra fila.
        while (!used.add(key)) {
            n++; seen[base] = n; key = "$base#$n"
        }
        key
    }
}

/**
 * Un bloc de codi d'una resposta, amb un botó discret per copiar-lo sencer
 * (una ordre, una configuració): abans calia mantenir premuda la bombolla i
 * retallar el text a mà. En copiar, la icona fa un «fet» un moment.
 */
@Composable
internal fun CopyableCode(code: String, lang: String, dark: Boolean) {
    val clipboard = androidx.compose.ui.platform.LocalClipboardManager.current
    val haptic = androidx.compose.ui.platform.LocalHapticFeedback.current
    var copied by remember(code) { mutableStateOf(false) }
    LaunchedEffect(copied) { if (copied) { kotlinx.coroutines.delay(1500); copied = false } }
    Box(Modifier.fillMaxWidth().background(Ink.copy(alpha = if (dark) .10f else .06f), GregalShape.xs).testTag("code-block")) {
        Row(Modifier.horizontalScroll(rememberScrollState())) {
            Text(
                code,
                fontSize = GregalSize.small,
                lineHeight = 20.sp,
                fontFamily = FontFamily.Monospace,
                softWrap = false,
                color = Ink,
                modifier = Modifier.padding(start = 12.dp, end = 44.dp, top = 10.dp, bottom = 10.dp),
            )
        }
        IconButton(
            onClick = {
                clipboard.setText(androidx.compose.ui.text.AnnotatedString(code))
                haptic.performHapticFeedback(androidx.compose.ui.hapticfeedback.HapticFeedbackType.LongPress)
                copied = true
            },
            modifier = Modifier.align(Alignment.TopEnd).size(36.dp).testTag("code-copy"),
        ) {
            Icon(
                if (copied) Icons.Rounded.Check else Icons.Rounded.ContentCopy,
                tr(lang, if (copied) "app.vents.copied" else "app.vents.copyCode"),
                tint = Muted, modifier = Modifier.size(16.dp),
            )
        }
    }
}

@Composable
internal fun rememberInboxList(tab: String, filter: String, query: String): LazyListState =
    key(tab, filter, query) { rememberLazyListState() }
