package xyz.solanes.gregal

import androidx.compose.material.icons.rounded.FileDownload
import androidx.compose.runtime.key
import androidx.compose.animation.AnimatedContent
import androidx.compose.ui.input.nestedscroll.nestedScroll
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
    var importing by remember { mutableStateOf(false) }
    val importLabel = if (lang == "en") "Import an agent" else "Importa un agent"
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
    var tab by rememberSaveable { mutableStateOf(NavDest.Home) }
    val programats by vm.programats.collectAsState()
    val connections by vm.connections.collectAsState()
    val userName by vm.usuari.collectAsState()
    val windTasks by vm.windTasks.collectAsState()
    // Feines en marxa: es tornen a mirar cada 8 s (i cada minut si no n'hi ha
    // cap), així el progrés es reprèn en obrir l'app i l'avís arriba en acabar.
    // Només amb la pantalla visible: en segon pla ja vigila WindWatch.
    val openAsks by vm.windAsks.collectAsState()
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
    var offer by remember(conn) { mutableStateOf<AgentOffer?>(null) }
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
    var profile by remember(conn) { mutableStateOf<Wind?>(null) }
    var showSkills by remember(conn) { mutableStateOf(false) }
    var windSearch by remember(conn, manage) { mutableStateOf("") }
    if (importing) key(conn) {
        AgentImport(vm, conn, lang, offer, openSkills = { showSkills = true; profile = it }) {
            importing = false
            offer = null
        }
    }
    var rowTarget by remember(conn) { mutableStateOf<RowTarget?>(null) }
    var deleteThread by remember(conn) { mutableStateOf<WindThread?>(null) }
    var sectionPicker by remember { mutableStateOf(false) }
    var sectionTargetKey by remember { mutableStateOf<String?>(null) }
    var programatsOpen by remember { mutableStateOf(false) }
    var wikiOpen by remember { mutableStateOf(false) }
    var wikiFromChat by remember { mutableStateOf<ChatTarget?>(null) }
    val wikiBusy by vm.wikiBusy.collectAsState()
    val creator by vm.windCreator.collectAsState()
    LaunchedEffect(conn) { vm.loadRotllanes(); vm.loadWindsMeta() }
    // A profile may have been imported on another device since this screen opened.
    LaunchedEffect(conn, manage) { vm.loadWinds() }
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
    fun rowThread(row: VentsInboxRow): WindThread? {
        row.history?.let { return it }
        if (!row.key.startsWith("wind:")) return null
        val id = row.key.substringAfter(':')
        val name = vm.shownWindThread(id)
        return threads.firstOrNull { it.wind == id && it.name == name }
    }
    LaunchedEffect(tab, conn, open, manage) {
        if (open == null && !manage && (tab == "chats" || tab == NavDest.Today)) {
            vm.loadSessions(quiet = true)
            vm.loadWindThreads()
        }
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
    // Un sol consumidor encara que canviem de pestanya mentre es mostra un avís.
    val notices = rememberNoticeHostState(vm)
    val inInbox = !creator.first && creation == null && open == null && !manage && tab == NavDest.Chats
    if (creator.first) {
        WindCreatorScreen(vm, lang, creator.second)
    } else if (creation != null) {
        ConversationCreator(vm, lang, winds, group = creation == "group") { creation = null }
    } else if (open != null) {
        val motion = LocalWindMotion.current
        AnimatedContent(
            targetState = open,
            modifier = Modifier.fillMaxSize().swipeSections(rightOnly = true) { vm.openVentsChat(null) },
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
        val inboxHeader = rememberInboxHeader(inInbox && !typing && !searching && query.isEmpty(), inboxFilter)
        val shelfCounts = rememberShelfCounts(conn, (manage || homeThread) && profile == null && !importing && !LocalOffline.current, winds)
        val results = remember(lang, winds, windSearch) { directoryResults(lang, winds, windSearch) }
        val selected = if (manage) NavDest.Winds else if (tab == NavDest.Today) NavDest.Chats else tab
        fun selectTab(dest: String) {
            when (dest) {
                NavDest.Winds -> { searching = false; exploreOpen = false; manage = true }
                NavDest.Work, NavDest.Projects -> vm.openTab(dest)
                else -> { manage = false; searching = false; query = ""; tab = dest }
            }
        }
        Scaffold(containerColor = StudioPaper,
            modifier = Modifier.sectionNavigation(selected, bottomBarShown(typing, searching) && !exploreOpen, ::selectTab),
            // L'Scaffold situa tot l’avís per damunt del botó de crear, també amb lletra gran.
            snackbarHost = {
                if (inInbox) SnackbarHost(notices, Modifier.imePadding().testTag("inbox-notice"))
            },
            floatingActionButton = {
                if (inInbox && !typing) Box {
                    FloatingActionButton(onClick = { menu = true }, containerColor = Sea, contentColor = MaterialTheme.colorScheme.onPrimary,
                        shape = RoundedCornerShape(20.dp)) {
                        Icon(Icons.Rounded.Edit, tr(lang, "app.vents.create"))
                    }
                    GregalMenu(expanded = menu, onDismissRequest = { menu = false }) {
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
                        GregalMenuItem(tr(lang, "app.company.windNewTitle"), { menu = false; vm.showWindCreator(true) },
                            icon = Icons.Rounded.Air)
                        GregalMenuItem(importLabel, { menu = false; importing = true },
                            icon = Icons.Rounded.FileDownload)
                        GregalMenuItem(tr(lang, "app.crew.title"), { menu = false; vm.openCrew() },
                            icon = Icons.Rounded.Diversity3)
                    }
                }
            },
            bottomBar = {
                if (bottomBarShown(typing, searching)) GregalBottomBar(
                    lang, selected, onSelect = ::selectTab,
                    unread = pendingNews.size, today = avui?.now?.count { it.state == "open" } ?: 0,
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
                        onBack = openDrawer, onProfile = { homeProfile = true }, centered = true, menu = true)
                } else Column {
                    val backHome = !manage && tab != "home"
                    if (manage) StudioHeader(navLabel(lang, NavDest.Winds), lang, null) {
                        IconButton(onClick = { tidyOpen = true }, modifier = Modifier.testTag("tidy-open")) {
                            Icon(Icons.Rounded.CleaningServices, if (lang == "en") "Tidy up" else "Posa ordre", tint = Muted)
                        }
                    } else if (tab == "chats" || (tab == "home" && winds.isEmpty())) {
                        InboxHeader(inboxHeader) {
                            StudioHeader(askCopy(lang, NavDest.Chats), lang, openDrawer, userName)
                            StudioSearch(lang, query) { query = it; searching = it.isNotBlank() }
                        }
                    } else if (showingToday) {
                        GregalTopBar(navLabel(lang, NavDest.Today), lang, onBack = { tab = NavDest.Chats })
                    } else GregalTopBar(if (backHome) askCopy(lang, tab) else tr(lang, "app.vents.title"), lang, onMenu = openDrawer)
                    if (!manage && !searching) {
                        if (tab == "chats" && (winds.isNotEmpty() || sessions.isNotEmpty() || threads.isNotEmpty() || rotllanes.isNotEmpty())) VentsInboxFilters(lang, inboxFilter, unread = pendingNews.size) { inboxFilter = it }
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
            val unreadRows = pendingNews.groupingBy { noticeRowKey(it, vm.shownWindThread(it.wind)) }.eachCount()
            val inbox = remember(liveInbox, threads, winds, inboxQuery, windSessions, inboxFilter, manage, home, lang, drafts) {
                if (!manage && (home || inboxFilter == "all" || inboxFilter == "unread")) {
                    val topics = topicInbox(liveInbox, threads, winds, inboxQuery, lang, vm::shownWindThread)
                    if (inboxQuery.isBlank()) withThreadDrafts(topics, drafts, winds, lang, vm::shownWindThread) else topics
                }
                else liveInbox
            }
            if (home && gregalWind != null) {
                // Portada d'inici (tasca 027): cada tema és una conversa nova i els
                // vents es veuen d'entrada. Abans era el fil de Gregal, que no s'acabava.
                val windBusy = busy
                val drafts = vm.windDrafts
                var choiceOfWind by drafts.homeRecipient
                val recipient = choiceOfWind ?: HomeRecipient(gregalWind)
                val addressed = recipient.resolve(winds)
                // A missing destination may borrow the default styling, never the default recipient.
                val homeWind = addressed ?: gregalWind
                val homeModels by vm.windChatModel.collectAsState()
                val defaultWindModel by vm.windsModel.collectAsState()
                val workModel by vm.workModel.collectAsState()
                val meta by vm.modelMeta.collectAsState()
                LaunchedEffect(conn) { vm.loadModels() }
                val homeModel = homeModels[homeWind.id].orEmpty().ifBlank { defaultWindModel.ifBlank { workModel } }
                val choice = remember(conn, homeWind.id, homeModel) {
                    WindThinking(vm.appContext, conn, homeWind.id, "home-draft", homeModel)
                }
                val options = choice.cycle(meta.windThinking[homeModel].orEmpty())
                var level by remember(choice, options) { mutableStateOf(choice.read().takeIf { it in options } ?: "default") }
                var gregalProfile by remember { mutableStateOf(false) }
                val arrival by vm.windArrival.collectAsState()
                val asks by vm.windAsks.collectAsState()
                // Recents i el que t'espera al dia en tornar a primer pla; les novetats i els torns acabats ja les rellegeixen al ViewModel.
                LifecyclePoll(conn) { vm.loadWindThreads(); vm.loadWindAsks() }
                Column(Modifier.fillMaxSize().ventsHomeBackground().padding(pad)) {
                    GregalFloatingHeader(lang,
                        onMenu = openDrawer, onProfile = { gregalProfile = true }, onNewChat = { vm.newVentsChat(gregalWind.id) },
                        onCode = { vm.switchArea(AppArea.Code) })
                    val activeWind = (windBusy - asks.map { it.wind }.toSet()).singleOrNull()?.takeIf { rBusy.isEmpty() }
                    val progress by remember(live, activeWind, lang) {
                        derivedStateOf(structuralEqualityPolicy()) {
                            activeWind?.let { live.value[it] }?.let { windProgressLabel(lang, it) }
                        }
                    }
                    val askText = drafts.home
                    val attachments = rememberAttachments(vm, "" to "home", { askText.value }) {
                        if (choiceOfWind == null && it.isNotBlank()) choiceOfWind = recipient
                        askText.value = it
                    }
                    drafts.availableRecovery()?.let { item ->
                        TextButton(onClick = { drafts.recoverHome(item) }) {
                            Text(if (lang == "en") "Restore draft · ${item.name}" else "Recupera el text · ${item.name}")
                        }
                    }
                    if (addressed != null) PersistentHint(vm, "home:" + addressed.id, lang)
                    val review = winds.firstOrNull { (shelfCounts[it.id]?.drafts ?: 0) > 0 }
                    val notice = if (asks.isEmpty() && review == null) rememberProfileOffers(conn, importing) else null
                    VentsStartPage(
                        // El quadre de la portada comença una conversa nova: només el bloqueja un torn d'aquest mòbil.
                        lang, userName, winds, threads, askText.value, {
                            if (choiceOfWind == null && it.isNotBlank()) choiceOfWind = recipient
                            askText.value = it
                        }, busy = addressed != null && addressed.id in localBusy,
                        thinking = {
                            ThinkingButton(lang, level, options, Sand, { choice.set(it); level = it })
                        },
                        attachments = attachments,
                        selectedId = addressed?.id.orEmpty(), onSelect = { choiceOfWind = HomeRecipient(it) },
                        onSend = send@{ text ->
                            fun current() = vm.windDrafts === drafts && (choiceOfWind ?: HomeRecipient(gregalWind)) == recipient &&
                                recipient.resolve(vm.winds.value) != null && askText.value.trim() == text.trim()
                            if (addressed == null || !current()) return@send
                            choiceOfWind = recipient
                            if (!vm.chatPersistence("home:" + recipient.id, text, wind = recipient.id,
                                current = ::current) { if (current()) askText.value = "" } &&
                                vm.startWindConversation(recipient.id, text, initialThinking = level, persistent = vm.inlineMode("home:" + recipient.id)) { failed ->
                                    drafts.restoreHome(recipient, addressed.name, failed)
                                }) askText.value = ""
                        },
                        onWind = { w, face -> landing = w.id to face; vm.openWindFromHome(w.id) },
                        onThread = { t -> vm.resumeWindThread(t.wind, t.name) },
                        onDeleteThread = { deleteThread = it }, threadOf = ::rowThread,
                        modifier = Modifier.weight(1f),
                        news = newsCount, bounce = arrival, working = windBusy, workingGroups = rBusy, waiting = asks.map { it.wind }.toSet(),
                        onAllWinds = { vm.openVentsPanel("directory") },
                        progress = progress, onWork = {
                            if (activeWind != null && activeWind in localBusy) vm.openVentsChat("wind:$activeWind")
                            else { inboxFilter = "all"; tab = "chats" }
                        },
                        onAllThreads = { inboxFilter = if (threads.isEmpty()) "all" else "history"; tab = "chats" },
                        team = inbox, onTeamRow = { row ->
                            row.history?.let { vm.resumeWindThread(it.wind, it.name) } ?: vm.openVentsChat(row.key)
                        },
                        hasNotice = asks.isNotEmpty() || review != null || notice?.current != null,
                        aboveComposer = {
                            if (asks.isEmpty()) {
                                if (review != null) SkillReviewNotice(lang, review, shelfCounts.getValue(review.id).drafts) {
                                    showSkills = true
                                    profile = review
                                } else if (notice != null) ProfileNotice(conn, lang, notice, winds) { offer = it; importing = true }
                            }
                            // Una pregunta cada vegada, amb els seus botons; la resta espera a Xats.
                            WindAskCards(vm, lang, Sea, busy = false, maxVisible = 1)
                            if (asks.size > 1) TextButton(onClick = { inboxFilter = "all"; tab = "chats" },
                                modifier = Modifier.align(Alignment.CenterHorizontally)) {
                                Text(if (lang == "en") "${asks.size - 1} more waiting" else "N’hi ha ${asks.size - 1} més que t’esperen", color = Sea)
                            }
                        },
                        today = remember(lang, avui) { todayLines(lang, avui, java.time.ZonedDateTime.now()) },
                        onToday = { vm.openVentsPanel(NavDest.Today) },
                        remote = !conn.local,
                    )
                }
                if (gregalProfile) WindProfileDialog(vm, lang, gregalWind) { gregalProfile = false }
            } else if (home) {
                // La portada: salutació, lluïssor i el compositor al mig. Quan hi ha
                // conversa, aquesta mateixa pantalla passa a ser el xat —amb la
                // lluïssor al darrere i el camp a baix— en lloc de saltar a una altra.
                val askText = vm.windDrafts.cap
                val attachments = rememberAttachments(vm, "" to "cap", { askText.value }) { askText.value = it }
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
                    onPhoto = attachments.photo, onDoc = attachments.document, attachments = attachments,
                    onSend = { text ->
                        // Al Ventet: respon ell o ho passa a qui toca, i el xat es
                        // queda aquí mateix; res de canviar de finestra.
                        if (!vm.chatPersistence("cap", text) { if (askText.value.trim() == text.trim()) askText.value = "" }) {
                            homeFollow.send(); vm.askCap(text); askText.value = ""
                        }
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
                modifier = Modifier.fillMaxSize().padding(pad).nestedScroll(inboxHeader),
                // Otherwise Compose follows the first visible Codi row far down into All.
                state = rememberInboxList(if (manage) "directory" else tab, inboxFilter, if (manage) "" else inboxQuery),
                contentPadding = PaddingValues(bottom = if (manage) 24.dp else 92.dp),
            ) {
                if (manage) {
                    item(key = "directory-actions") {
                        DirectoryActions(lang, { vm.showWindCreator(true) }, { importing = true })
                        if (winds.size > 5 || windSearch.isNotEmpty())
                            StudioSearch(lang, windSearch, if (lang == "en") "Search by name or role" else "Cerca per nom o ofici") { windSearch = it }
                        TeamHeading(lang, results.size) {
                            libraryOpen = true
                            openLibrary()
                        }
                        if (results.isEmpty() && winds.isNotEmpty()) Text(if (lang == "en") "No matching winds" else "Cap vent coincideix amb la cerca",
                            color = Muted, modifier = Modifier.padding(horizontal = 20.dp))
                    }
                    if (winds.isEmpty()) item { if (LocalOffline.current) OfflineBoard(vm, lang) else VentsEmpty(lang, false) }
                    items(results, key = { "member:" + it.id }, contentType = { "wind-profile" }) { w ->
                        DirectoryRow(lang, w, counts = shelfCounts[w.id], onProfile = { profile = w }, onSkills = { showSkills = true; profile = w }) {
                            manage = false
                            vm.openVentsChat("wind:" + w.id)
                        }
                    }
                    if (windSearch.isBlank()) {
                        item { DirectorySection(if (lang == "en") "Team settings" else "Configuració de l’equip") }
                        item { WindsModelRow(vm, lang, Modifier.padding(horizontal = 16.dp, vertical = 5.dp)) }
                        item { NewCrewMembersCard(vm, lang) }
                        item { SquadsRow(vm, lang) }
                    }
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
                                onClick = { vm.resumeWindThread(t.wind, t.name) },
                                onDelete = { deleteThread = t }, deleteLabel = tr(lang, "app.sess.delete")) {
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
                    // Primer qui t'espera, després qui treballa i a sota la resta.
                    if (tab == NavDest.Chats && !searching && inboxFilter == "all") {
                        // La llista s'ancora a la primera fila: amb una de fixa, el que arriba a dalt es veu.
                        item(key = "inbox-top") { Spacer(Modifier.height(1.dp)) }
                        if (openAsks.isNotEmpty()) item(key = "inbox-asks") {
                            FeinesSection(tr(lang, "app.feines.sec.waiting"), openAsks.size)
                            WindAskCards(vm, lang, Sea, busy = false)
                        }
                        val running = windTasks.orEmpty().latestWork().filter { it.running && !it.paused }
                        if (running.isNotEmpty()) {
                            item(key = "inbox-running") { FeinesSection(tr(lang, "app.feines.sec.now"), running.size) }
                            items(running, key = { "running:" + it.id }) { t ->
                                FeinaCard(lang, t, winds.firstOrNull { it.name == t.agents.firstOrNull() },
                                    onFile = { vm.go(Screen.Feina) }, onThread = { vm.openTaskResult(t) })
                            }
                        }
                    }
                    if (query.isBlank() && capHome && inboxFilter == "all") item { VentetRow(lang, capUi, summaries["cap"]) { vm.openVentsChat("cap") } }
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
                                onClick = { vm.resumeWindThread(topic.wind, topic.name) },
                                onLongClick = { deleteThread = topic })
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
                                else face?.let { rowTarget = RowTarget.Dm(it, rowThread(entry)) }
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
                    val codeRows = if (inboxFilter == "all" || inboxFilter == "code") codeInbox(sessions, query)
                        else if (inboxFilter == "unread") codeInbox(sessions, query).filter { "code:" + it.name in unreadRows } else emptyList()
                    if (rows.isEmpty() && codeRows.isEmpty()) item {
                        if (query.isBlank() && LocalOffline.current) OfflineBoard(vm, lang)
                        else if (query.isBlank() && inboxFilter == "unread") EmptyInboxFilter(lang, "unread", ventsCopy(lang, "all")) { inboxFilter = "all" }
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
                    codeChatRows(codeRows, lang, max = if (inboxFilter == "all") 5 else Int.MAX_VALUE, unread = unreadRows,
                        onOpen = { name -> vm.markWindNewsSeen(pendingNews.filter { it.conversation == name }); vm.resumeSession(name) }, onAll = { vm.go(Screen.Sessions); vm.loadSessions() }, working = remote.code)
                }
            }
        }
    }
    if (!inInbox) Box(Modifier.fillMaxSize(), contentAlignment = Alignment.BottomCenter) {
        SnackbarHost(notices, Modifier.imePadding().padding(start = 16.dp, end = 16.dp, bottom = 88.dp))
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
    deleteThread?.let { DeleteThreadDialog(vm, lang, it) { deleteThread = null } }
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
            dismissButton = { TextButton(enabled = !wikiBusy, onClick = { wikiFromChat = null }) { Text(tr(lang, "act.cancel"), color = Muted) } },
        )
    }
    profile?.let { w -> WindProfileDialog(vm, lang, w, openSkills = showSkills) { profile = null; showSkills = false } }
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

/**
 * Primer cop (o compte nou): es pot programar sense crear cap vent. Un toc posa la
 * colla del dia a dia (compres, llibres, esports, música i organització) i
 * ja es pot parlar; qui vulgui, en crea un de seu.
 */
@Composable
private fun VentsWelcome(vm: GregalViewModel, lang: String) {
    var importing by remember { mutableStateOf(false) }
    val source by vm.conn.collectAsState()
    if (importing) key(source) { AgentImport(vm, source, lang) { importing = false } }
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
                modifier = Modifier.fillMaxWidth().heightIn(min = 50.dp), shape = RoundedCornerShape(16.dp)) {
                Text(if (en) "Create an assistant" else "Crea un assistent")
            }
        } else androidx.compose.material3.TextButton(onClick = { vm.showWindCreator(true) }) {
            Text(tr(lang, "app.vents.welcomeOwn"), color = Sea, fontSize = GregalSize.body)
        }
        androidx.compose.material3.TextButton(onClick = { importing = true }) {
            Text(if (en) "Import an agent" else "Importa un agent", color = Sea)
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
/** Model per defecte dels vents: fila + diàleg amb el catàleg del servidor. */
@Composable
internal fun WindsModelRow(vm: GregalViewModel, lang: String, modifier: Modifier = Modifier) {
    val windsModel by vm.windsModel.collectAsState()
    val meta by vm.modelMeta.collectAsState()
    var picker by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { vm.loadModels() }
    Surface(
        shape = RoundedCornerShape(20.dp),
        color = SeaSoft(0.08f),
        border = androidx.compose.foundation.BorderStroke(1.dp, Sea.copy(alpha = 0.30f)),
        modifier = modifier.fillMaxWidth().testTag("winds-default-model")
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
                    // El nom del camp name del proveïdor, o el derivat de l'id.
                    modelDisplayName(meta, windsModel).ifBlank { tr(lang, "app.vents.defaultModelSameAsWork") },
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
                                onClick = { vm.setWindsModel(c.ref); onDismiss() },
                                name = modelDisplayName(meta, c.ref))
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
                                Text(modelDisplayName(meta, default), color = Muted, fontSize = GregalSize.caption,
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
                                modifier = Modifier.testTag("vents-model-row"),
                                name = modelDisplayName(meta, c.ref))
                        }
                    }
                }
            }
        }
    }
}

/** Quina fila de la llista s'està editant: DM amb un vent o rotllana. */
private sealed interface RowTarget {
    data class Dm(val wind: Wind, val thread: WindThread?) : RowTarget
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
    val thread = (target as? RowTarget.Dm)?.thread
    if (mode == 2 && thread != null) {
        DeleteThreadDialog(vm, lang, thread, onClose)
        return
    }
    val deleteLabel = when {
        thread != null -> if (lang == "en") "Delete conversation" else "Esborra la conversa"
        target is RowTarget.Dm -> tr(lang, "app.vents.chatClear")
        else -> tr(lang, "app.vents.chatDeleteRot")
    }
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
    val unread = mood == WindMood.NEWS || (unreadCount > 0 && !busy && mood != WindMood.WAITING)
    val state = if (unread) null else windStateLabel(lang, mood ?: WindMood.IDLE, busy)
    val receipt = remember(timestamp, lang) {
        if (timestamp > 0L) inboxWhen(timestamp, lang) else ""
    }
    val waiting = mood == WindMood.WAITING
    Row(
        Modifier.fillMaxWidth().heightIn(min = 76.dp)
            .background(if (unread) Sea.copy(alpha = .065f) else Color.Transparent)
            .combinedClickable(onClick = onClick, onLongClick = onLongClick)
            .padding(horizontal = 14.dp, vertical = 6.dp).testTag("conversation-row"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        if (avatar != null) avatar()
        else WindHalo(accent, style, size = if (faces.size > 1) 51 else 43, mood = mood ?: WindMood.IDLE, online = false, stacked = faces.drop(1))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(title, fontSize = 16.sp, lineHeight = 21.sp, fontWeight = if (unread) FontWeight.Bold else FontWeight.Medium,
                    color = Ink, maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                if (receipt.isNotBlank()) Text(receipt, color = if (unread) Sea else Muted, fontSize = GregalSize.label, maxLines = 1)
            }
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(state ?: subtitle, fontSize = 14.sp, lineHeight = 20.sp,
                    color = if (waiting) WaitAmber else if (busy || (draft && state == null)) Sea else if (unread) Ink else Muted,
                    fontWeight = if (waiting) FontWeight.Medium else FontWeight.Normal,
                    maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                if (busy) TypingDots(Sea)
                else if (waiting) Box(Modifier.size(8.dp).background(WaitAmber, CircleShape).testTag("row-waiting"))
                else if (unread) {
                    // Amb el número: un «3» diu quants missatges t'esperen, un
                    // punt només deia que n'hi havia algun.
                    val badge = unreadBadge(unreadCount)
                    if (badge.isEmpty()) Box(Modifier.size(8.dp).background(Sea, CircleShape))
                    else Surface(shape = CircleShape, color = Sea) {
                        Text(
                            badge, color = OnSea, fontSize = GregalSize.label, fontWeight = FontWeight.Bold,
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
                contentDescription = null, tint = if (favorite) Sea else Muted,
                modifier = Modifier.size(20.dp))
        }
    }
    HorizontalDivider(Modifier.padding(start = 86.dp, end = 16.dp), color = Ink.copy(alpha = .09f))
}
