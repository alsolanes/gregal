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
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.StateFlow
import androidx.lifecycle.compose.collectAsStateWithLifecycle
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

// Key the state holder as well as the flow, so a change of wind never
// displays a frame from the previous conversation.
@Composable
private fun <T> StateFlow<Map<String,T>>.forWind(id: String) = androidx.compose.runtime.key(this, id) {
    val selected = remember(this, id) { map { it[id] }.distinctUntilChanged() }
    selected.collectAsStateWithLifecycle(initialValue = value[id])
}

// Only a live tail can be excluded without shifting trace indices.
internal fun historyBeforeLiveTail(rows: List<GregalViewModel.PetMsg>) =
    if (rows.lastOrNull()?.streaming == true) rows.subList(0, rows.lastIndex) else rows

@Composable
private fun ChatViewerHistory(rows: List<GregalViewModel.PetMsg>) {
    val history = historyBeforeLiveTail(rows)
    ViewerItemsFrom(remember(history) { history.mapNotNull { if (it.from != "user" && !it.streaming) it.text else null } })
}

/** El xat d'un vent a pantalla completa: capçalera amb la cara, bombolles, input. */
@Composable
internal fun WindConversation(vm: GregalViewModel, lang: String, wind: Wind, onBack: () -> Unit,
    /** D'on surt la cara si s'ha obert tocant-la a la portada (FaceLanding). */
    landFrom: androidx.compose.ui.geometry.Rect? = null, onLanded: () -> Unit = {}, onWiki: () -> Unit = {}) {
    val chats by vm.windChat.forWind(wind.id)
    val loadingChat by vm.windChatLoading.collectAsState()
    // Ocupat si el torn és d'aquest mòbil o si el servidor diu que hi treballa (un altre dispositiu, un recordatori):
    // els punts, l'estat i Atura hi surten igual, i Atura ho para al servidor.
    val localBusy by vm.windBusy.collectAsState()
    val remote by vm.remoteWorking.collectAsState()
    val busy = localBusy + remote.winds
    val resuming by vm.windResuming.collectAsState()
    val live by vm.windLive.forWind(wind.id)
    val traces by vm.windTrace.forWind(wind.id)
    val tracesDone by vm.windTraceDone.collectAsState()
    val tempestaOn by vm.tempesta.collectAsState()
    val turnActionsAll by vm.turnActions.forWind(wind.id)
    val msgs = chats.orEmpty()
    val sessions by vm.windSessions.forWind(wind.id)
    val thread = shownThread(wind.id, vm.openWindThread(wind.id), sessions.orEmpty())
    var consult by remember(wind.id, thread) { mutableStateOf<Wind?>(null) }
    val parentThread = vm.consultationParents[wind.id to thread]
    val pageBase = msgs.firstOrNull()?.pageStart ?: 0
    // El visor (Viewer.kt) passa d'una cosa ensenyada a l'altra d'aquesta conversa.
    ChatViewerHistory(msgs)
    val clipboard = LocalClipboardManager.current
    val drafts = vm.windDrafts
    val starting = vm.startingThread(wind.id)
    val chatFocus = androidx.compose.ui.platform.LocalFocusManager.current
    val editorFocus = remember(wind.id, thread) { androidx.compose.ui.focus.FocusRequester() }
    val keyboard = androidx.compose.ui.platform.LocalSoftwareKeyboardController.current
    val fieldState = androidx.compose.runtime.key(drafts.instance, wind.id, thread) {
        rememberSaveable(stateSaver = TextFieldValue.Saver) {
            mutableStateOf(drafts.read(wind.id, thread) ?: TextFieldValue(""))
        }
    }
    var field by fieldState
    val attachments = rememberAttachments(vm, wind.id to thread, { field.text }) {
        field = TextFieldValue(it, TextRange(it.length))
    }
    val redirect = drafts.redirect(wind.id, thread)
    LaunchedEffect(drafts, redirect) {
        if (redirect?.missed == true) {
            field = drafts.restoreRedirect(redirect, field)
            vm.notify(if (lang == "en") "The turn is no longer active. Review your draft." else "El torn ja no és actiu. Revisa l’esborrany.")
        }
    }
    val requestedSkill = drafts.pendingSkill(wind.id, thread)
    LaunchedEffect(drafts, wind.id, thread, requestedSkill) {
        if (requestedSkill != null) {
            drafts.takeSkill(wind.id, thread, lang, field.text)?.let { field = it }
        }
    }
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
    val canSend = field.text.isNotBlank() && !attachments.blocked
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
    LaunchedEffect(wind.id) { vm.loadWindChat(wind.id) }
    // El separador de novetats no canvia la posició inicial del fil.
    val newMarks by vm.windNew.at.collectAsState()
    val newFrom = newMarks[wind.id]?.minus(pageBase)
    val ready = msgs.isNotEmpty() && !vm.windNew.pending(wind.id)
    val openConsults = remember(wind.id, thread) { mutableStateListOf<Int>() }
    val (listState, follow) = rememberWindReading(vm, lang, false, wind.id, thread, msgs, openConsults, ready, wind.id in busy)
    val chatConn by vm.conn.collectAsState()
    val offers by vm.skillOffers.collectAsState()
    val offer = offers[wind.id]?.takeIf { it.first == msgs.lastOrNull { m -> m.kind != "memory" }?.id }
    var editingSkill by remember(chatConn, wind.id, thread, offer) { mutableStateOf(false) }
    fun dismissSkill() {
        editingSkill = false
        if (vm.skillOffers.value[wind.id] == offer) vm.skillOffers.value = vm.skillOffers.value - wind.id
    }
    if (editingSkill && offer != null) {
        SkillEditor(chatConn, lang, wind.id, org.json.JSONObject(), { editingSkill = false }, offer.second) { dismissSkill() }
    }
    val admin by vm.isAdmin.collectAsState()
    var maintenance by remember(chatConn, wind.id, thread) { mutableStateOf(false) }
    ThreadReadEffect(vm, wind.id, thread, msgs)
    var shareTarget by remember { mutableStateOf<ShareTarget?>(null) }
    shareTarget?.let { t -> ShareSheet(vm, lang, t, onDismiss = { shareTarget = null }) }
    val pendingNotice by MessageFocus.request.collectAsState()
    FollowChatJump(vm, "wind:" + wind.id, follow)
    var liveFrom by remember(wind.id) { mutableIntStateOf(Int.MAX_VALUE) }
    LaunchedEffect(wind.id, msgs.size) { if (msgs.isNotEmpty() && liveFrom == Int.MAX_VALUE) liveFrom = pageBase + msgs.size }
    // Tirades de respostes consultades obertes; clau: l'índex del primer missatge.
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
    val wash = if (LocalPal.current.dark && !LocalPal.current.dots) ChatPetrol else windWash(accent, Pagina)
    val frost = rememberFrost(enabled = true)
    // A direct turn can also appear in the server's task list before its
    // first token. Only one owner renders progress and handles Stop.
    val here = EncarrecLogic.here(encarrecs, thread)
    val stopHere: () -> Unit = { here?.let { vm.encarrecAction(wind.id, it.id, "stop") } ?: vm.cancelWindTurn(wind.id) }
    val followingTask = here != null && wind.id !in localBusy && wind.id !in resuming && msgs.none { it.streaming }
    val stopped by vm.stoppedWind.collectAsState()
    val stoppedHere = !isBusy && stopped?.matches(wind.id, thread, msgs) == true
    val threadAsks = asksForThread(asks, thread)
    val missing = if (!starting && !isBusy && !stoppedHere && here == null && threadAsks.isEmpty() &&
        wind.id !in loadingChat) DetachedTurn.unanswered(msgs) else null
    var checks by remember(wind.id, thread, missing) { mutableIntStateOf(0) }
    var checking by remember(wind.id, thread, missing) { mutableStateOf(false) }
    LifecyclePoll(wind.id, thread, missing, checks) {
        if (missing != null) {
            checking = true
            try {
                for (n in 0..5) {
                    val running = vm.checkMissingReply(wind.id, missing)
                    if ((!running && n >= 1) || n == 5) break
                    kotlinx.coroutines.delay(DetachedTurn.delayMs(n, 0))
                }
            } finally { checking = false }
        }
    }
    val chatState = windChatState(wind.id, busy, threadAsks, missing == null && done && !stoppedHere && msgs.isNotEmpty(),
        failed = msgs.lastOrNull()?.kind == "error", background = here?.state == "running")
    // El vent present a la cantonada; amb el fil buit ja hi ha la cara gran de benvinguda.
    val present = msgs.isNotEmpty()
    // Un torn que acaba malament: la cara s'arronsa (FAILED) en lloc de celebrar-ho (DONE).
    val turnMood = if (done && msgs.lastOrNull()?.kind == "error") WindMood.FAILED else windPresenceMood(chatState, live?.mood)
    Box(Modifier.fillMaxSize().background(wash).onGloballyPositioned { perch.root = it.positionInRoot() }) {
        // El fons triat (WindChatLook.kt): cap, un predefinit o una foto amb vel.
        if (wallId != "none") ChatWallpaper(wallId, accent, wallPhoto, look.veil)
        var headerPx by remember { mutableIntStateOf(0) }
        CompositionLocalProvider(LocalChatLook provides look, LocalChatOnWallpaper provides (wallId != "none" && (wallId != "photo" || wallPhoto != null))) {
        val header = with(androidx.compose.ui.platform.LocalDensity.current) { maxOf(ChatHeaderInset, headerPx.toDp()) }
        var footerPx by remember { mutableIntStateOf(0) }
        val footer = with(androidx.compose.ui.platform.LocalDensity.current) { footerPx.toDp() }
        // La capçalera diu qui és; «què està fent» es diu al final del fil.
        // A la portada de Gregal la capçalera és una capa flotant (a sota): el fil hi passa per sota.
        // Missatges
        Box(Modifier.fillMaxSize()) {
        // Els botons d'acció de les targetes (RichCards.kt) envien el seu text al vent.
        val cardSay: (String) -> Unit = { text -> if (!busy.contains(wind.id)) { sent(); vm.sendWindMessage(wind.id, text) } }
        CompositionLocalProvider(LocalCardSay provides cardSay) {
        // Un sol lloc per «què està fent»: els punts al final del fil, amb
        // l'acció en marxa al costat («Cercant al web…»); l'humor el porta la
        // cara del xat. La capçalera i la franja de dalt ja no en diuen res.
        val liveNow = live
        val traceNow = traces
        // L'encàrrec que treballa al fil obert no és una targeta: és el «treballant» del fil.
        val hereAt = here?.let { EncarrecLogic.startedAt(it) }?.takeIf { it > 0 }
        val awaitingDecision = threadAsks.any { it.wind == wind.id || it.thread == thread }
        val rows = withPendingReply(msgs, !awaitingDecision && !followingTask && (isBusy || wind.id in resuming))
        // «N passos» va a l'última resposta amb aquell text (si es repeteix, no a totes).
        val settled = historyBeforeLiveTail(rows)
        val traceAt = remember(wind.id, settled, tracesDone) {
            val at = HashMap<Int, TurnTrace>()
            val seen = HashSet<String>()
            for (i in settled.indices.reversed()) {
                val r = settled[i]
                if (r.from != "pet" || r.streaming || r.kind == "consult" || r.kind == "progress") continue
                val k = TurnTraceLogic.key(wind.id, r.text)
                // El d'aquest dispositiu (amb el raonament) o, si no hi és, la feina que el servidor desa amb la resposta.
                if (seen.add(k)) (tracesDone[k] ?: r.work?.let { TurnTraceLogic.fromWork(k + "|work", it) })?.let { at[i] = it }
            }
            at
        }
        val keyboardUp = WindowInsets.ime.getBottom(androidx.compose.ui.platform.LocalDensity.current) > 0
        LazyColumn(
            Modifier.fillMaxSize().keepChatEnd(follow, footerPx).chatEdges(footer).frostSource(frost),
            state = listState,
            // El vent viu a la capçalera: el fil arriba fins al camp sense cap franja reservada a sota.
            contentPadding = PaddingValues(start = 12.dp, end = 12.dp, top = header + 16.dp, bottom = footer + 16.dp),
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
                        if (field.text.isBlank() && keyboardUp) {
                            Box(Modifier.fillParentMaxSize(), contentAlignment = Alignment.Center) {
                                Text(startCopy(lang, "ask"), color = Muted, style = GregalType.title)
                            }
                        } else if (field.text.isBlank()) GregalWelcome(lang, accent, face = {
                            WindHalo(size = 88, accent = accent, style = wind.faceStyle, mood = WindMood.HAPPY, tappable = true, clay = true)
                        }) { draft ->
                            field = TextFieldValue(draft, TextRange(draft.length))
                            editorFocus.requestFocus()
                            keyboard?.show()
                        } else GregalDraftGuide(lang, field.text, Modifier.fillParentMaxHeight()) {
                            WindHalo(size = 58, accent = accent, style = wind.faceStyle, mood = WindMood.HAPPY, clay = true)
                        }
                    }
                    else {
                        val starters = rememberStarterNames(chatConn, wind.id)
                        ChatEmptyState(
                            face = { WindHalo(size = 88, accent = accent, style = wind.faceStyle, mood = WindMood.HAPPY, tappable = true, clay = true) },
                            title = if (starters.isEmpty()) tr(lang, "app.vents.emptyChatTitle") else wind.name,
                            hint = when {
                                starters.isEmpty() -> tr(lang, "app.company.windHello", wind.name)
                                lang == "en" -> "Try a skill. You can edit the question before sending."
                                else -> "Prova una skill. Pots editar la pregunta abans d’enviar-la."
                            },
                            // Una proposta es pot revisar i personalitzar abans d'enviar.
                            suggestions = when {
                                field.text.isNotBlank() -> emptyList()
                                starters.isNotEmpty() -> starters
                                else -> windStarters(lang, wind.specialty)
                            },
                            onPick = { picked ->
                                val draft = if (picked in starters) skillStarter(lang, picked) else picked
                                field = TextFieldValue(draft, TextRange(draft.length))
                                editorFocus.requestFocus()
                                keyboard?.show()
                            },
                        )
                    }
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
                val consulted = if (m.kind == "error") null else directSpeaker(m, wind, winds)
                // Aire segons bàndol: juntes les del mateix, separades en canviar. Un encàrrec
                // d'un altre vent és del vent que el demana, no teu.
                val side = { r: GregalViewModel.PetMsg -> r.by?.let { "by:" + it.id } ?: r.from }
                val prev = rows.getOrNull(idx - 1)
                val next = rows.getOrNull(idx + 1)
                val sameRun = { a: GregalViewModel.PetMsg, b: GregalViewModel.PetMsg -> side(a) == side(b) &&
                    !a.kind.startsWith("auto-") && !b.kind.startsWith("auto-") &&
                    (a.kind == "progress") == (b.kind == "progress") &&
                    !((a.kind == "consult" || b.kind == "consult") && (a.kind != b.kind || a.speakerId != b.speakerId)) }
                val firstOfRun = prev == null || !sameRun(m, prev)
                // La cua i l'hora, només a l'última de la ratxa (com a qualsevol missatgeria).
                val lastOfRun = next == null || !sameRun(m, next) || next.kind == "memory" || next.kind == "doc"
                val gap = chatRowGap(idx, firstOfRun, look.dense)
                // Mentre la resposta és en directe la fila només creix: el primer fotograma del text
                // (encara buit, que es revela a poc a poc) era més baix que els punts i el fil hi saltava.
                if (m.kind == "memory") {
                    val facts = remember(m.text) { visibleMemoryFacts(m.text) }
                    if (facts.isNotEmpty()) MemoryNotice(lang, facts) { vm.forgetLearned(wind.id, it) }
                } else if (m.kind == "doc" && m.doc != null) {
                    DocCard(m.doc, lang) { vm.openDoc(m.doc) }
                } else if (m.by != null) Column(Modifier.padding(top = gap)) {
                    if (idx == newFrom) ThreadDivider(threadCopy(lang, "new"), accent = true)
                    HandoffRow(m, m.by, winds.firstOrNull { it.id == m.by.id }, lang) {
                        clipboard.setText(AnnotatedString(stripMdInline(handoffBody(m.text, m.by.name))))
                        scope.launch { vm.notify(tr(lang, "app.vents.copied")) }
                    }
                } else Column(Modifier.padding(top = gap).testTag("chat-row").liveRowHeight(m)) {
                    if (idx == newFrom && fold != idx) ThreadDivider(threadCopy(lang, "new"), accent = true)
                    automaticLabel(lang, m.kind)?.let { WindByline(it, Sea, modifier = Modifier.padding(start = 6.dp, bottom = 4.dp)) }
                    if (m.kind == "guest" && m.speakerName.isNotBlank()) GuestJoinsLine(lang, m.speakerName)
                    val cap = rememberBubbleCapture()
                    // Un torn que no ha arribat també el diu el vent (WindBubble).
                    if (firstOfRun && (m.kind == "error" || (consulted == null && m.kind != "consult" && m.speakerName.isNotBlank() && m.speakerName != wind.name)))
                        WindByline(m.speakerName.ifBlank { wind.name }, accent, modifier = Modifier.padding(start = 6.dp))
                    BubbleIn("dm#${pageBase + idx}", animate = pageBase + idx >= liveFrom, mine = m.from == "user") {
                        // Abans del primer fragment, el punt i què fa, a la mateixa fila on creixerà el text.
                        if (m.streaming && m.text.isBlank()) Column {
                            if (awaitingDecision) return@Column
                            val traceId = traceNow?.id ?: 0L
                            WindWorkingRow(lang, wind, accent, icon = activityIcon(traceNow, liveNow),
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
                            onSpeakerClick = if (wind.id == "gregal" && consulted != null && consulted.id != wind.id)
                                ({ consult = consulted }) else null,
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
                    if (!awaitingDecision && m.streaming && m.text.isNotBlank() && traceNow != null && (traceNow.steps > 0 || traceNow.id in openTraces)) {
                        WindWorkDot(lang, wind, accent, icon = activityIcon(traceNow, liveNow), label = TurnTraceLogic.nowLabel(lang, traceNow, liveNow),
                            open = traceNow.id in openTraces, onToggle = { toggleTrace(traceNow.id) },
                            modifier = Modifier.padding(start = 4.dp, top = 2.dp))
                        if (traceNow.id in openTraces) TurnTracePanel(lang, accent, traceNow, live = true)
                    }
                    // El que va fer per arribar a aquesta resposta: «N passos» el torna a obrir.
                    traceAt[idx]?.let { t ->
                        val w = m.work
                        TurnStepsChip(lang, accent, maxOf(t.tools, w?.total ?: 0), open = t.id in openTraces, workedMs = w?.ms, trace = t) { toggleTrace(t.id) }
                        if (t.id in openTraces) TurnTracePanel(lang, accent, t, live = false)
                    }
                }
            }
            if (offer != null && !isBusy) item(key = "skill-offer") {
                Row {
                    TextButton(onClick = { editingSkill = true }) {
                        Text(if (lang == "ca") "Converteix-ho en una skill" else "Turn into a skill")
                    }
                    TextButton(onClick = { dismissSkill() }) { Text(if (lang == "ca") "Ara no" else "Not now") }
                }
            }
            // Fil reobert amb la feina en marxa (sense torn en directe en aquesta app): el mateix «treballant».
            if (!awaitingDecision && here != null && followingTask) item(key = "working") {
                val t = encarrecTraces[here.id]?.trace
                Column(Modifier.padding(start = 4.dp, top = 6.dp)) {
                    WindWorkingRow(lang, wind, accent, icon = activityIcon(t, null, here.nowTool), label = EncarrecLogic.nowLabel(here, lang) ?: traceCopy(lang, "thinking"),
                        startedAt = hereAt ?: System.currentTimeMillis(), steps = t?.tools ?: 0,
                        open = here.id in openEncarrecs, onStop = if (isBusy) null else stopHere, onToggle = {
                            if (here.id in openEncarrecs) openEncarrecs.remove(here.id) else { openEncarrecs.add(here.id); vm.loadEncarrecTrace(here.id) }
                        })
                    if (here.id in openEncarrecs) TurnTracePanel(lang, accent, t ?: TurnTrace(here.id.hashCode().toLong()), live = true)
                }
            }
            if (missing != null) item(key = "missing-reply") {
                Column(Modifier.padding(horizontal = 8.dp, vertical = 6.dp)) {
                    Text(if (checking) {
                        if (lang == "en") "Checking for the reply…" else "Buscant la resposta…"
                    } else if (lang == "en") "No reply found yet. Your message hasn’t been resent."
                    else "Encara no he trobat la resposta. No he reenviat el missatge.",
                        color = Muted, style = GregalType.bodySmall)
                    if (!checking) TextButton(onClick = { checks++ }, modifier = Modifier.testTag("check-reply")) {
                        Text(if (lang == "en") "Check again" else "Torna a comprovar-ho")
                    }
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
                    streamShown = isBusy && traces != null,
                    onRemove = { vm.removeEncarrec(wind.id, it.id) },
                ) { e, act -> vm.encarrecAction(wind.id, e.id, act) }
            }
            // Prova del que el vent ha programat de debò en aquest torn, amb «Desfés».
            val turnActs = turnActionsAll.orEmpty()
            if (turnActs.isNotEmpty() && msgs.lastOrNull()?.from != "user") item(key = "turn-actions") {
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    for (a in turnActs) TurnActionCard(lang, a, accent) { vm.undoTurnAction(wind.id, a) }
                }
            }
        }
        }
        Box(Modifier.fillMaxSize().padding(bottom = footer)) {
            LatestPill(lang, visible = follow.behind) { scope.launch { follow.toEnd() } }
        }
        }
        WindChatDock(header, { footerPx = it }) {
        // Conversa per veu: escolta, envia, llegeix la resposta i torna a escoltar.
        val lastReply = msgs.lastOrNull { it.from != "user" && it.kind != "memory" && !it.streaming }
        val replyKey = lastReply?.let { "${it.ts}:${it.text.hashCode()}" }.orEmpty()
        val voiceConv = rememberVoiceConversation(lang) { said ->
            sent()
            vm.sendWindMessage(wind.id, said)
        }
        Column(Modifier.fillMaxWidth()) {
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
        if (parentThread != null && !isBusy && !starting && field.text.isBlank()) {
            val reply = msgs.lastOrNull { it.from == "pet" && !it.streaming && it.kind != "error" }
            if (reply != null) androidx.compose.material3.TextButton(onClick = {
                if ("gregal" in busy || vm.startingThread("gregal")) {
                    vm.notify(tr(lang, "app.vents.busyOtherThread"))
                } else {
                    val old = drafts.read("gregal", parentThread)?.text.orEmpty()
                    val next = listOf(old, wind.name + " · " + reply.text).filter { it.isNotBlank() }.joinToString("\n\n")
                    drafts.save("gregal", parentThread, TextFieldValue(next, TextRange(next.length)))
                    vm.resumeWindThread("gregal", parentThread)
                }
            }) { Text(if (lang == "en") "Draft a reply to Gregal" else "Porta la proposta a Gregal") }
        }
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
            trace = if (followingTask) here?.let { encarrecTraces[it.id]?.trace } else traces, doc = turnDoc(msgs),
            onOpen = { computerOpen = true }, onDoc = { vm.openDoc(it) })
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
        }
        // El model que respondrà en aquest xat: el per defecte dels vents, o el que hi has triat.
        val chatModels by vm.windChatModel.collectAsState()
        val windsDefault by vm.windsModel.collectAsState()
        val workModel by vm.workModel.collectAsState()
        var modelPicker by remember { mutableStateOf(false) }
        LaunchedEffect(Unit) { vm.loadModels() }
        val pickedModel = chatModels[wind.id].orEmpty()
        val modelRef = pickedModel.ifBlank { windsDefault.ifBlank { workModel } }
        val meta by vm.modelMeta.collectAsState()
        val available = if (tempestaOn) emptyList() else meta.windThinking[modelRef].orEmpty()
        val thinking = remember(chatConn, wind.id, thread, modelRef) {
            WindThinking(vm.appContext, chatConn, wind.id, thread, modelRef)
        }
        var levels by remember(thinking, available) { mutableStateOf(thinking.cycle(available)) }
        var level by remember(thinking, available) {
            mutableStateOf(if (available.isEmpty()) "default" else thinking.read())
        }
        var editLevels by remember(thinking, available) { mutableStateOf(false) }
        if (editLevels) {
            ThinkingCycleDialog(lang, modelDisplayName(meta, modelRef), available, levels,
                onClose = { editLevels = false },
                onSave = {
                    thinking.saveCycle(available, it)
                    levels = thinking.cycle(available)
                    level = thinking.read()
                    editLevels = false
                })
        }
        val persistentKey = "wind:" + wind.id + ":" + thread
        val modes by vm.persistentChats.collectAsState()
        val mode = modes[vm.companionEpoch.toString() + ":" + persistentKey]
        val persistent = persistentAction(field.text, mode?.enabled == true)
        val mayRedirect = persistent == null && isBusy && canSend && !starting && redirect == null &&
            resolveMention(field.text, winds)?.let { it.id != wind.id } != true
        PersistentHint(vm, persistentKey, lang, taskOnly = true)
        attachments.Status(lang)
        if (starting) {
            LinearProgressIndicator(modifier = Modifier.fillMaxWidth().padding(24.dp), color = Sea)
        } else VentsComposer(lang, field, { field = it }, tr(lang, "app.company.windChatHint", wind.name), canSend,
            editorFocus = editorFocus,
            sendLabel = persistent?.label(lang) ?: if (mayRedirect) {
                if (lang == "en") "Add it to the work" else "Afegeix-ho a la feina"
            } else null,
            onRedirect = if (!mayRedirect) null else ({
                val correction = field.text.trim()
                if (correction.isNotEmpty() && !attachments.blocked && drafts.redirect(wind.id, thread) == null) {
                    sent()
                    vm.sendSteer(wind.id, correction, rotllana = false, interrupt = true)
                    field = TextFieldValue("")
                }
            }),
            busy = busy.contains(wind.id), accent = accent, st = st,
            tempesta = tempestaOn, onTempesta = { vm.toggleTempesta() },
            modeSelector = if (vm.conn.value.local) null else ({ PersistentModePill(vm, persistentKey, lang) }),
            frost = frost, modelLabel = modelDisplayName(meta, modelRef).ifBlank { "Auto" },
            thinkOptions = levels, think = level.takeIf { it in levels } ?: "default",
            onThink = { thinking.set(it); level = it },
            onEditThinking = if (available.size > 2) ({ editLevels = true }) else null,
            modelPicked = pickedModel.isNotBlank(), onModel = { modelPicker = true },
            onAttachDoc = attachments.document,
            onAttachImage = attachments.photo,
            onWorkspace = { vm.go(Screen.Carpeta) },
            onStop = if (isBusy) ({ if (followingTask) stopHere() else vm.cancelWindTurn(wind.id) }) else null,
            onVoiceTalk = voiceConv?.let { c -> { c.before = replyKey; c.toggle() } }) {
            if (attachments.blocked) return@VentsComposer
            val body = field.text
            if (vm.chatPersistence(persistentKey, body, wind = wind.id, current = { field.text == body }) { if (field.text == body) field = TextFieldValue("") }) return@VentsComposer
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
        // The fixed header keeps the identity and status visible when scrolling.
        VentsChatHeader(lang, wind.name,
            if (pendingNotice?.target == "wind:${wind.id}") {
                if (lang == "en") "Finding the message…" else "Recuperant el missatge…"
            } else chatState?.let { tr(lang, it) } ?: wind.role,
            accent, wind.faceStyle,
            if (isBusy) live?.mood ?: WindMood.THINKING else turnMood.takeIf { it == WindMood.DONE || it == WindMood.FAILED } ?: WindMood.IDLE,
            onBack = onBack, onProfile = { profile = true },
            onTasks = { vm.go(Screen.Feina) },
            onMaintenance = if (admin && !chatConn.local) ({ maintenance = true }) else null,
            onCode = { vm.switchArea(AppArea.Code) },
            onWiki = onWiki,
            onSessions = { sessionsOpen = true; vm.loadWindSessions(wind.id) },
            onTransfer = if (vm.canTransferToServer()) ({ askTransfer = true }) else null,
            onComputer = { computerOpen = true },
            wind = wind, recovering = pendingNotice?.target == "wind:${wind.id}",
            // El vent seu sempre aquí, al costat del nom: a la cantonada de baix tapava el fil
            // i hi reservava una franja. Al forat hi aterra la cara de la portada (FaceLanding).
            faceSlot = if (present || landFrom != null) Modifier.width(44.dp).onGloballyPositioned { perch.header = it.positionInRoot() } else null,
            onWallpaper = { wallpaperOpen = true },
            autonomous = auto,
            onAutonomy = { if (auto) vm.setWindAutonomous(wind.id, false) else askAuto = true },
            access = st.access, onPerm = { showPerm = true },
            modifier = Modifier.align(Alignment.TopCenter).onSizeChanged { headerPx = it.height }.chatBarGlass(frost, wash))
        // Mentre la cara de la portada hi vola, la del xat l'espera amagada al forat i després baixa al seu lloc.
        if (present) QuietWhileScrolling(listState) {
            WindPresence(perch, mood = turnMood, accent = accent, style = wind.faceStyle,
                label = tr(lang, "app.vents.profile"), hidden = landFrom != null) { profile = true }
        }
        if (landFrom != null) FaceLanding(perch, landFrom, accent, wind.faceStyle, onLanded)
    }
    if (maintenance && admin) MaintenanceDialog(chatConn, lang, wind.name, isBusy || starting,
        onDismiss = { maintenance = false },
        onRun = { request ->
            if (vm.runMaintenance(chatConn, wind.id, thread, request)) {
                maintenance = false
                sent()
            }
        })
    consult?.let { specialist ->
        val en = lang == "en"
        var text by remember(specialist.id) {
            mutableStateOf(msgs.lastOrNull { it.from == "user" }?.text.orEmpty().take(1200))
        }
        androidx.compose.material3.AlertDialog(
            onDismissRequest = { consult = null },
            title = { Text(specialist.name) },
            text = {
                androidx.compose.material3.OutlinedTextField(value = text, onValueChange = { text = it },
                    label = { Text(if (en) "Only this text will be sent" else "Només s’enviarà aquest text") },
                    minLines = 3, maxLines = 7)
            },
            confirmButton = {
                androidx.compose.material3.TextButton(enabled = text.isNotBlank(), onClick = {
                    if (vm.offline.value) vm.notify(tr(lang, "app.status.unreachable"))
                    else if (vm.startWindConversation(specialist.id, text, parentThread = thread)) consult = null
                    else vm.notify(tr(lang, "app.vents.busyOtherThread"))
                }) { Text(if (en) "Send to new chat" else "Envia a un fil nou") }
            },
            dismissButton = { androidx.compose.material3.TextButton(onClick = { consult = null }) {
                Text(if (en) "Cancel" else "Cancel·la")
            } },
        )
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

@Composable
internal fun DeleteThreadDialog(vm: GregalViewModel, lang: String, thread: WindThread, close: () -> Unit) {
    val conn by vm.conn.collectAsState()
    val epoch = remember(thread) { vm.companionEpoch }
    val en = lang == "en"
    val title = topicTitle(thread.title).ifBlank { thread.name }
    var pending by remember(thread) { mutableStateOf(false) }
    var error by remember(thread) { mutableStateOf<String?>(null) }
    val prompt = when {
        conn.local && en -> "Delete “$title” from this device? This can’t be undone."
        conn.local -> "Vols esborrar «$title» d’aquest dispositiu? No es pot desfer."
        en -> "Delete “$title” from the server? This can’t be undone."
        else -> "Vols esborrar «$title» del servidor? No es pot desfer."
    }
    androidx.compose.material3.AlertDialog(
        onDismissRequest = { if (!pending) close() },
        title = { Text(if (en) "Delete conversation" else "Esborra la conversa") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(prompt)
                error?.let { Text(it, color = Red) }
            }
        },
        confirmButton = {
            TextButton(enabled = !pending, onClick = {
                if (!vm.isCompanionOrigin(conn, epoch)) { close(); return@TextButton }
                pending = true
                error = null
                vm.deleteWindSession(thread.wind, thread.name) { reason ->
                    pending = false
                    if (reason == null) close() else error = reason
                }
            }) { Text(if (pending) "…" else tr(lang, "app.sess.delete"), color = Red) }
        },
        dismissButton = {
            TextButton(enabled = !pending, onClick = close) { Text(tr(lang, "app.vents.chatCancel")) }
        },
    )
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
    val conn by vm.conn.collectAsState()
    var query by remember(conn, wind.id) { mutableStateOf("") }
    val matches = remember(list, selected, query, bySession, lang) {
        visibleWindSessions(list, selected, query, bySession, lang)
    }
    var deletion by remember(conn, wind.id) { mutableStateOf<WindThread?>(null) }
    deletion?.let { DeleteThreadDialog(vm, lang, it) { deletion = null } }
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
            if (list.size > 1 || query.isNotEmpty()) {
                OutlinedTextField(
                    value = query, onValueChange = { query = it }, singleLine = true,
                    modifier = Modifier.fillMaxWidth().testTag("wind-sessions-search"),
                    shape = RoundedCornerShape(18.dp),
                    placeholder = { Text(tr(lang, "app.sess.search")) },
                    leadingIcon = { Icon(Icons.Rounded.Search, null) },
                    trailingIcon = if (query.isEmpty()) null else ({
                        IconButton(onClick = { query = "" }) {
                            Icon(Icons.Rounded.Close, if (lang == "en") "Clear search" else "Esborra la cerca")
                        }
                    }),
                )
            }
            if (isLoading && list.isEmpty()) {
                Text(tr(lang, "app.sess.loading"), color = Faint, fontSize = GregalSize.small, modifier = Modifier.padding(vertical = 12.dp))
            } else if (list.isEmpty()) {
                Text(tr(lang, "app.wind.sessionsEmpty"), color = Faint, fontSize = GregalSize.small, modifier = Modifier.padding(vertical = 12.dp))
            } else if (matches.isEmpty()) {
                Text(tr(lang, "app.vents.searchEmpty"), color = Muted, modifier = Modifier.padding(vertical = 16.dp))
            } else {
                LazyColumn(Modifier.weight(1f, fill = false), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    items(matches, key = { it.name }) { s ->
                        val opened = s.name == selected
                        Row(
                            Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp))
                                .background(if (opened) accent.copy(alpha = 0.12f) else Color.Transparent)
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
                            }
                            IconButton(onClick = {
                                deletion = bySession[s.name] ?: WindThread(wind.id, s.name, s.title)
                            }) {
                                Icon(Icons.Rounded.Delete, tr(lang, "app.sess.delete") + " · " + s.title, tint = Muted, modifier = Modifier.size(20.dp))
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
    ChatViewerHistory(msgs)
    val clipboard = LocalClipboardManager.current
    val drafts = vm.windDrafts
    val key = "group:" + rot.id
    val fieldState = androidx.compose.runtime.key(drafts.instance, key) {
        rememberSaveable(stateSaver = TextFieldValue.Saver) {
            mutableStateOf(drafts.read("", key) ?: TextFieldValue(""))
        }
    }
    var field by fieldState
    DisposableEffect(drafts, key) { onDispose { drafts.save("", key, fieldState.value) } }
    val attachments = rememberAttachments(vm, "" to key, { field.text }) {
        field = TextFieldValue(it, TextRange(it.length))
    }
    var groupProfile by remember(rot.id) { mutableStateOf(false) }
    var askTransfer by remember(rot.id) { mutableStateOf(false) }
    var shareTarget by remember { mutableStateOf<ShareTarget?>(null) }
    shareTarget?.let { t -> ShareSheet(vm, lang, t, onDismiss = { shareTarget = null }) }
    var showPerm by remember(rot.id) { mutableStateOf(false) }
    var speakerProfile by remember(rot.id) { mutableStateOf<Wind?>(null) }
    val st by vm.state.collectAsState()
    val openDebates = remember(rot.id) { mutableStateListOf<Int>() }
    val (listState, follow) = rememberWindReading(vm, lang, true, rot.id, "", msgs, openDebates, msgs.isNotEmpty(), rot.id in busy)
    val faces = rot.members.mapNotNull { mid -> winds.firstOrNull { it.id == mid } }
    // Mencions @Nom: etiquetar un membre dirigeix el torn (només respon ell).
    val mention = activeMention(field.text, field.selection.start, faces)
    // Mentrestant la rotllana treballa, enviar = steer (el ViewModel decideix).
    val canSend = field.text.isNotBlank() && !attachments.blocked
    LaunchedEffect(rot.id) { vm.loadRotllanaChat(rot.id) }
    FollowChatJump(vm, "rot:" + rot.id, follow)
    var liveFrom by remember(rot.id) { mutableIntStateOf(Int.MAX_VALUE) }
    LaunchedEffect(rot.id, msgs.size) { if (msgs.isNotEmpty() && liveFrom == Int.MAX_VALUE) liveFrom = pageBase + msgs.size }

    val rotBusy = busy.contains(rot.id)
    val rotAccent = faces.firstOrNull()?.let { Color(it.argb) } ?: Sea
    // El debat de la colla (discussió i progrés) es plega: cada tirada és una
    // línia que s'obre amb un toc. Clau: l'índex del primer missatge de la tirada.
    val pendingNotice by MessageFocus.request.collectAsState()
    val wash = if (LocalPal.current.dark && !LocalPal.current.dots) ChatPetrol else Pagina
    val frost = rememberFrost(enabled = true)
    Box(Modifier.fillMaxSize().background(wash)) {
        var headerPx by remember { mutableIntStateOf(0) }
        val header = with(androidx.compose.ui.platform.LocalDensity.current) { maxOf(ChatHeaderInset, headerPx.toDp()) }
        var footerPx by remember { mutableIntStateOf(0) }
        val footer = with(androidx.compose.ui.platform.LocalDensity.current) { footerPx.toDp() }
        val crewSteps by vm.crewStep.collectAsState()
        val crewStep = crewSteps[rot.id]
        val crewProgress = vm.crewProgress.collectAsState().value[rot.id]
        val scope = rememberCoroutineScope()
        Box(Modifier.fillMaxSize()) {
        LazyColumn(
            Modifier.fillMaxSize().keepChatEnd(follow, footerPx).chatEdges(footer).frostSource(frost),
            state = listState,
            contentPadding = PaddingValues(start = 12.dp, end = 12.dp, top = header + 16.dp, bottom = footer + 16.dp),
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
                        val speaking = faces.firstOrNull { it.name == liveRot?.speaker }
                        if (speaking != null) WindByline(speaking.name, Color(speaking.argb), speaking)
                        ActivitySymbol(speaking?.let { Color(it.argb) } ?: rotAccent, activityIcon(null, liveRot))
                        Text(what ?: traceCopy(lang, "thinking"), modifier = Modifier.padding(start = 6.dp),
                            style = GregalType.bodySmall, color = Ink)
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
        Box(Modifier.fillMaxSize().padding(bottom = footer)) {
            LatestPill(lang, visible = follow.behind) { scope.launch { follow.toEnd() } }
        }
        }
        WindChatDock(header, { footerPx = it }) {
        Column(Modifier.fillMaxWidth()) {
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
        }
        val waitingAnswer = msgs.lastOrNull()?.kind == "question"
        var directed by remember(rot.id) { mutableStateOf("") }
        val recipient = faces.firstOrNull { it.id == directed }
        if (!waitingAnswer && !rotBusy && faces.size > 1)
            TeamTurnPicker(lang, faces, recipient?.id.orEmpty()) { directed = it }
        val hint = when {
            recipient != null && !waitingAnswer && !rotBusy -> tr(lang, "app.company.windChatHint", recipient.name)
            waitingAnswer -> tr(lang, "app.crew.answerHint")
            rot.members.size == 1 -> tr(lang, "app.company.windChatHint", faces.firstOrNull()?.name ?: rot.name)
            else -> tr(lang, "app.company.rotllanaHint")
        }
        PersistentHint(vm, "group:" + rot.id, lang)
        attachments.Status(lang)
        VentsComposer(lang, field, { field = it }, hint, canSend, frost = frost,
            busy = busy.contains(rot.id), accent = rotAccent, st = st,
            onAttachDoc = attachments.document,
            onAttachImage = attachments.photo,
            onWorkspace = { vm.go(Screen.Carpeta) },
            onStop = if (busy.contains(rot.id)) ({ vm.cancelRotllanaTurn(rot.id) }) else null) {
            if (attachments.blocked) return@VentsComposer
            val body = field.text
            if (vm.chatPersistence("group:" + rot.id, body, current = { field.text == body }) { if (field.text == body) field = TextFieldValue("") }) return@VentsComposer
            val mentions = mentionedWinds(body, faces)
            val target = if (mentions.isEmpty()) recipient?.takeUnless { waitingAnswer || rotBusy } else mentions.singleOrNull()
            directed = ""
            follow.send(); vm.sendRotllanaMessage(rot.id, body, target?.id.orEmpty()); field = TextFieldValue("")
        }
        }
        // Capçalera flotant: el fil passa per sota de les pastilles.
        VentsChatHeader(lang, rot.name,
            // El pas de la colla i «què està fent» es diuen al final del fil.
            if (pendingNotice?.target == "rot:${rot.id}") {
                if (lang == "en") "Finding the message…" else "Recuperant el missatge…"
            } else faces.joinToString(", ") { it.name },
            rotAccent, faces.firstOrNull()?.faceStyle ?: WindStyle(),
            if (rotBusy) live[rot.id]?.mood ?: WindMood.THINKING else WindMood.IDLE, faces,
            onBack = onBack, onProfile = { groupProfile = true },
            onCode = { vm.switchArea(AppArea.Code) },
            onWiki = onWiki,
            onTransfer = if (vm.canTransferToServer()) ({ askTransfer = true }) else null,
            access = st.access, onPerm = { showPerm = true },
            modifier = Modifier.align(Alignment.TopCenter).onSizeChanged { headerPx = it.height }.chatBarGlass(frost, wash))
    }
    if (groupProfile) GroupProfileDialog(vm, lang, rot, winds) { groupProfile = false }
    speakerProfile?.let { WindProfileDialog(vm, lang, it) { speakerProfile = null } }
    if (askTransfer) TransferConfirmDialog(vm, lang, "rot", rot.id) { askTransfer = false }
    if (showPerm) PermissionDialog(st, lang, onPick = { vm.setAccess(it); showPerm = false }, onClose = { showPerm = false })
}
