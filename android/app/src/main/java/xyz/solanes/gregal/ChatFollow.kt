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
internal fun DebateHeader(lang: String, msgs: List<GregalViewModel.PetMsg>, start: Int, faces: List<Wind>, open: Boolean, onToggle: () -> Unit) {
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
internal fun QuietWhileScrolling(list: LazyListState, content: @Composable () -> Unit) {
    val motion = LocalWindMotion.current && !list.isScrollInProgress
    CompositionLocalProvider(LocalWindMotion provides motion) { content() }
}

/** La colla ha preguntat i espera: la resposta del camp de sota la reprèn. */
@Composable
internal fun CrewQuestionCard(lang: String, accent: Color) {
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

    // A tall reply can grow again when Markdown, images or the footer finish measuring.
    private var reading: ReadAnchor? = null

    internal fun readAt(anchor: ReadAnchor) {
        reading = anchor
        stick = false
        dragged = false
    }

    internal fun releaseReading() { reading = null }

    fun send() { releaseReading(); armed = true; settling = true; sends++ }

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
        if (was == 0 || height >= was || reading != null) return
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
        releaseReading()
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
        reading?.let { point ->
            if (wasBottom && list.canScrollForward && !dragged && sameAnchor &&
                point.index < info.totalItemsCount && list.firstVisibleItemIndex <= point.index)
                list.scrollToItem(point.index, point.pixels)
            return
        }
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
    val keyboard = androidx.compose.ui.platform.LocalSoftwareKeyboardController.current
    val focus = androidx.compose.ui.platform.LocalFocusManager.current
    LaunchedEffect(list, follow, keyboard, focus) {
        list.interactionSource.interactions.collect {
            if (it is androidx.compose.foundation.interaction.DragInteraction.Start) {
                // En arrossegar el fil per llegir, el teclat i el cursor marxen:
                // el gest és per mirar amunt, no per continuar escrivint.
                keyboard?.hide()
                focus.clearFocus()
                follow.releaseReading(); follow.dragged = true; follow.stick = false
            }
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
internal fun FollowChatJump(vm: GregalViewModel, link: String, follow: ChatFollowState) {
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
internal fun Modifier.keepChatEnd(follow: ChatFollowState, footerPx: Int = 0): Modifier = layout { measurable, constraints ->
    if (constraints.hasBoundedHeight) follow.resized((constraints.maxHeight - footerPx).coerceAtLeast(0))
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
