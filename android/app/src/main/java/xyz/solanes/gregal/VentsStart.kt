package xyz.solanes.gregal

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.snapping.SnapPosition
import androidx.compose.foundation.gestures.snapping.rememberSnapFlingBehavior
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.ui.draw.rotate
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Lightbulb
import androidx.compose.material.icons.automirrored.rounded.EventNote
import androidx.compose.material.icons.rounded.NotificationsActive
import androidx.compose.material.icons.rounded.TravelExplore
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.isSpecified
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlin.math.PI
import kotlin.math.sin

/** Un sol degradat per a la capçalera i el contingut d'Inici. */
@Composable
internal fun Modifier.ventsHomeBackground(): Modifier {
    val tint = Sea.copy(alpha = .09f)
    val clear = tint.copy(alpha = 0f)
    val height = with(androidx.compose.ui.platform.LocalDensity.current) { 380.dp.toPx() }
    return background(Brush.verticalGradient(0f to clear, .24f to tint, 1f to clear, endY = height))
}

/**
 * La portada d'inici de Vents: la colla, la salutació i només el que cal ara:
 * una pregunta que t'espera, qui treballa i el dia en tres línies. Sense res
 * pendent ofereix reprendre el fil més recent i un parell de dreceres. El
 * primer dia, sense cap conversa, ensenya què pots demanar. Les converses són a
 * Xats; escriure a baix en comença una de nova.
 */
@OptIn(androidx.compose.foundation.layout.ExperimentalLayoutApi::class)
@Composable
internal fun VentsStartPage(
    lang: String,
    name: String,
    winds: List<Wind>,
    threads: List<WindThread>,
    text: String,
    onText: (String) -> Unit,
    busy: Boolean,
    onSend: (String) -> Unit,
    /** La cara tocada i on és (a l'arrel), perquè hi pugui volar fins a la capçalera del xat. */
    onWind: (Wind, Rect) -> Unit,
    onThread: (WindThread) -> Unit,
    modifier: Modifier = Modifier,
    aboveComposer: @Composable () -> Unit = {},
    attachments: AttachmentActions? = null,
    hasNotice: Boolean = false,
    news: Map<String, Int> = emptyMap(),
    bounce: WindArrival? = null,
    /** Els vents que treballen ara: porten un punt a la cara. */
    working: Set<String> = emptySet(),
    /** Grups que treballen (ids de rotllana): la seva fila també ho diu. */
    workingGroups: Set<String> = emptySet(),
    /** 168: els vents que t'esperen (una pregunta o un permís pendents): cara d'espera, amb la seva marca. */
    waiting: Set<String> = emptySet(),
    /** «Tots els vents · N»: el directori. Només surt si n'hi ha més dels que caben a la fila. */
    onAllWinds: (() -> Unit)? = null,
    /** «Veure tot» de l'activitat recent: la llista de xats. */
    onAllThreads: (() -> Unit)? = null,
    /** El dia en tres línies; tocar-les obre «Avui». */
    today: List<TodayLine> = emptyList(),
    onToday: () -> Unit = {},
    /**
     * L'última notícia de cada vent (les files de Xats, ventsInbox): la portada
     * les ensenya com un equip que t'explica què ha fet, una fila per vent.
     * Buida (encara cap missatge), surten les converses recents com abans.
     */
    team: List<VentsInboxRow> = emptyList(),
    onTeamRow: (VentsInboxRow) -> Unit = {},
    remote: Boolean = false,
    threadOf: (VentsInboxRow) -> WindThread? = { it.history },
    onDeleteThread: ((WindThread) -> Unit)? = null,
    progress: String? = null,
    onWork: (() -> Unit)? = null,
    thinking: @Composable () -> Unit = {},
    selectedId: String = "gregal",
    onSelect: ((Wind) -> Unit)? = null,
) {
    val usual = homeRow(winds, threads, selectedId)
    val selected = if (selectedId.isBlank()) null else usual.firstOrNull { it.id == selectedId } ?: usual.firstOrNull()
    val activeWinds = working - waiting
    val active = activeWinds.size + workingGroups.size
    val known = team.any { it.hasMessages }
    var expanded by androidx.compose.runtime.saveable.rememberSaveable { mutableStateOf(false) }
    val calm = known && active == 0 && waiting.isEmpty() && today.isEmpty()
    VentsOpening(
        lang, name, text, onText, busy, onPhoto = attachments?.photo, onDoc = attachments?.document, onSend = onSend,
        attachments = attachments, addressed = selected != null || onSelect == null,
        aboveComposer = {
            if (onSelect != null && (selected == null || text.isNotBlank() && winds.size > 1))
                HomeRecipientPicker(lang, winds, selected, onSelect)
        },
        modifier = modifier, halo = false,
        thinking = thinking, composerHint = selected?.let { tr(lang, "app.company.windChatHint", it.name) },
        intro = { prefill ->
            val hello = askGreeting(lang, java.util.Calendar.getInstance().get(java.util.Calendar.HOUR_OF_DAY), name)
            Column(
                Modifier.fillMaxSize()
                    .verticalScroll(androidx.compose.foundation.rememberScrollState())
                    .padding(vertical = 8.dp).testTag("start-home"),
            ) {
                val side = Modifier.padding(horizontal = 20.dp)
                if (usual.isNotEmpty()) WindOrbit(lang, usual, selected, news, bounce, working, waiting,
                    { onSelect?.invoke(it) }, onWind, onSelect != null, height = if (waiting.isNotEmpty() || active > 0 || hasNotice) 126.dp else 178.dp)
                Column(side.fillMaxWidth().padding(vertical = if (hasNotice) 4.dp else 12.dp), horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(3.dp)) {
                    Text(hello, color = Ink, style = GregalType.hero.copy(fontSize = GregalSize.display, lineHeight = 34.sp),
                        textAlign = androidx.compose.ui.text.style.TextAlign.Center, modifier = Modifier.testTag("start-greeting"))
                    if (active > 0) {
                        // Qui treballa i en què, en una línia que porta a la feina.
                        val owner = winds.firstOrNull { it.id == activeWinds.singleOrNull() }?.name.takeIf { active == 1 }
                        val doing = progress?.takeIf { active == 1 && it.isNotBlank() } ?: tr(lang, "app.feines.st.running")
                        Text(owner?.let { "$it · $doing" } ?: if (lang == "en") "$active chats working" else "$active converses treballant",
                            color = Sea, fontSize = GregalSize.body, maxLines = 2, overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.clip(RoundedCornerShape(12.dp))
                                .clickable(enabled = onWork != null, role = Role.Button) { onWork?.invoke() }
                                .heightIn(min = 40.dp).padding(horizontal = 12.dp, vertical = 8.dp).testTag("start-work"))
                    } else if (waiting.isEmpty() && !hasNotice) Text(
                        if (calm) (if (lang == "en") "All in order." else "Tot en ordre.") else startCopy(lang, "ask"),
                        color = Muted, fontSize = GregalSize.body)
                }
                aboveComposer()
                if (today.isNotEmpty()) {
                    Spacer(Modifier.height(8.dp))
                    TodayLines(lang, today, onToday)
                }
                if (calm && text.isBlank()) {
                    Spacer(Modifier.height(8.dp))
                    startFeed(team, 1).firstOrNull()?.let { last ->
                        Column(side.fillMaxWidth()) {
                            StartSection(startCopy(lang, "news"), onAllThreads?.let { startCopy(lang, "seeAll") to it }, "start-see-all")
                            ContinueChat(lang, last) { onTeamRow(last) }
                        }
                    }
                    Spacer(Modifier.height(12.dp))
                    Box(side) {
                        val label = if (expanded) (if (lang == "en") "Show less" else "Mostra’n menys")
                            else if (lang == "en") "More ideas" else "Més idees"
                        StartSection(if (lang == "en") "Start something new" else "Comença una conversa", label to { expanded = !expanded }, "start-options")
                    }
                    StartActions(lang, text, remote, prefill, compact = !expanded)
                } else if ((!known || bounce != null) && waiting.isEmpty() && active == 0) {
                    Spacer(Modifier.height(10.dp))
                    StartActions(lang, text, remote, prefill)
                }
                if (!known && onAllWinds != null && winds.size > usual.size) {
                    Spacer(Modifier.height(18.dp))
                    Box(side) {
                        StartSection(startCopy(lang, "team"),
                            action = ((if (lang == "en") "All winds · " else "Tots els vents · ") + winds.size + " ›") to onAllWinds,
                            actionTag = "start-all-winds")
                    }
                }
                if (team.none { it.hasMessages } && threads.isNotEmpty()) {
                    Spacer(Modifier.height(16.dp))
                    Box(side) {
                        StartSection(tr(lang, "app.vents.start.recent"),
                            action = onAllThreads?.let { startCopy(lang, "seeAll") to it }, actionTag = "start-see-all")
                    }
                    Box(side) {
                        StartRecents(lang, titled = false) {
                            newestFirst(threads).filterNot { it.wind in waiting }.distinctBy { it.wind }.take(2).forEach { t ->
                                val wind = winds.firstOrNull { it.id == t.wind }
                                RecentRow(t.title.ifBlank { wind?.name ?: t.wind },
                                    listOfNotNull(wind?.name, threadWhen(t.at, lang).ifBlank { null }).joinToString(" · "),
                                    onClick = { onThread(t) }, onDelete = onDeleteThread?.let { delete -> { delete(t) } },
                                    deleteLabel = tr(lang, "app.sess.delete")) {
                                    if (wind != null) WindHalo(Color(wind.argb), wind.faceStyle, size = 28, online = false, showKit = false)
                                }
                            }
                        }
                    }
                }
                Spacer(Modifier.height(12.dp))
            }
        },
    )
}

/** Les files de l'equip que surten a la portada: les que tenen missatges, de la més nova a la més vella (pura: testejable). */
internal fun startFeed(team: List<VentsInboxRow>, max: Int = StartRecentsMax): List<VentsInboxRow> =
    team.filter { it.hasMessages }.sortedByDescending { it.timestamp }.distinctBy { it.key }.take(max)

/** Quantes converses recents surten a la portada: la resta, a «Veure tot». */
internal const val StartRecentsMax = 4

/** Textos de la portada (purs: testejables). */
internal fun startCopy(lang: String, key: String): String {
    val en = lang == "en"
    return when (key) {
        "ask" -> if (en) "What shall we do today?" else "Què fem avui?"
        "team" -> if (en) "Your team" else "El teu equip"
        "seeAll" -> if (en) "See all" else "Veure tot"
        "news" -> if (en) "Continue" else "Continua"
        else -> key
    }
}

/** Un començament de la portada: el títol, què vol dir i el text que deixa al camp. */
internal data class StartAction(val key: String, val title: String, val sub: String, val prefill: String)

/** Els quatre començaments, en ordre (purs: testejables). */
internal fun startActions(lang: String): List<StartAction> = if (lang == "en") listOf(
    StartAction("organize", "Organize me", "Plan the week", "Help me plan my week: "),
    StartAction("research", "Research", "Discover and compare", "Research and compare "),
    StartAction("watch", "Watch", "Follow what's new", "Keep an eye on "),
    StartAction("create", "Create", "Projects and code", "Help me create "),
) else listOf(
    StartAction("organize", "Organitza'm", "Planifica la setmana", "Ajuda'm a planificar la setmana: "),
    StartAction("research", "Investiga", "Descobreix i compara", "Investiga i compara "),
    StartAction("watch", "Vigila", "Segueix novetats", "Vigila i avisa'm de "),
    StartAction("create", "Crea", "Projectes i codi", "Ajuda'm a crear "),
)

internal fun serverActions(lang: String): List<StartAction> = if (lang == "en") listOf(
    StartAction("site", "Build a website", "Build and test on my server", "Build and test a website on my server for "),
    StartAction("project", "Edit project", "Resume an existing project", "In the existing project "),
    StartAction("app", "Build an app", "Choose features", "Build and test an app that "),
    StartAction("review", "Analyze code", "Read-only review", "Analyze this existing project without changing files. Summarize the architecture, risks and improvements for "),
    StartAction("advice", "Advice", "Help me decide", "What do you recommend for "),
) else listOf(
    StartAction("site", "Crea una web", "Crea i prova al meu servidor", "Crea i prova al meu servidor una web per a "),
    StartAction("project", "Modifica un projecte", "Reprèn un projecte existent", "Al projecte existent "),
    StartAction("app", "Crea una app", "Defineix les funcions", "Crea i prova una aplicació que "),
    StartAction("review", "Analitza codi", "Revisió sense canvis", "Analitza aquest projecte sense modificar fitxers. Resumeix l’arquitectura, els riscos i les millores de "),
    StartAction("advice", "Consell", "Ajuda'm a decidir", "Què em recomanes per "),
)

@Composable
private fun ContinueChat(lang: String, row: VentsInboxRow, open: () -> Unit) {
    val wind = row.members.firstOrNull()
    val summary = listOfNotNull(
        if (row.draft) (if (lang == "en") "Draft" else "Esborrany") else null,
        wind?.name?.takeUnless { it == row.title },
        dayLabel(row.timestamp, lang = lang).takeIf { it.isNotBlank() }, hourMinute(row.timestamp).takeIf { it.isNotBlank() }
    ).joinToString(" · ")
    Row(Modifier.fillMaxWidth().clip(GregalShape.lg).background(Superficie)
        .border(1.dp, Line, GregalShape.lg).clickable(role = Role.Button, onClick = open)
        .padding(14.dp).testTag("start-continue"), horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically) {
        if (wind != null) CompositionLocalProvider(LocalWindMotion provides false) {
            WindHalo(Color(wind.argb), wind.faceStyle, size = 32, online = false, stacked = row.members.drop(1))
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Text(row.title, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold,
                lineHeight = 21.sp, maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (summary.isNotBlank()) Text(summary, color = Muted, fontSize = GregalSize.caption,
                maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Sea, modifier = Modifier.size(21.dp))
    }
}

@Composable
private fun StartActions(lang: String, draft: String, remote: Boolean, prefill: (String) -> Unit, compact: Boolean = false) {
    val tomorrow = if (lang == "en") StartAction("tomorrow", "Tomorrow", "Check my day", "What do I have tomorrow?")
        else StartAction("tomorrow", "Demà", "Consulta l’agenda", "Què tinc demà?")
    val acts = if (compact) listOf(tomorrow, startActions(lang)[1])
        else if (remote) serverActions(lang) + startActions(lang) else startActions(lang)
    val looks = mapOf(
        "app" to Icons.Rounded.AutoAwesome, "review" to Icons.Rounded.TravelExplore,
        "site" to Icons.Rounded.Language, "project" to Icons.Rounded.FolderOpen, "advice" to Icons.Rounded.Lightbulb,
        "tomorrow" to Icons.AutoMirrored.Rounded.EventNote, "organize" to Icons.AutoMirrored.Rounded.EventNote, "research" to Icons.Rounded.TravelExplore,
        "watch" to Icons.Rounded.NotificationsActive, "create" to Icons.Rounded.AutoAwesome,
    )
    var more by androidx.compose.runtime.saveable.rememberSaveable { mutableStateOf(false) }
    val columns = if (androidx.compose.ui.platform.LocalDensity.current.fontScale > 1.35f) 1 else 2
    Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp).testTag("start-actions"),
        verticalArrangement = Arrangement.spacedBy(10.dp)) {
        (if (more) acts else acts.take(4)).chunked(columns).forEach { pair ->
            Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                pair.forEach { a ->
                    val shape = RoundedCornerShape(18.dp)
                    val tint = when (a.key) {
                        "site", "organize", "tomorrow" -> Green
                        "app", "create", "research" -> Lila
                        "review", "watch" -> Tinta
                        else -> Sea
                    }
                    Column(Modifier.weight(1f).fillMaxHeight().clip(shape).background(Superficie)
                        .border(1.dp, Line, shape)
                        .clickable(role = Role.Button) { prefill(if (draft.isBlank()) a.prefill else draft.trimEnd() + "\n" + a.prefill) }
                        .padding(14.dp).testTag("start-action-" + a.key),
                        verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Box(Modifier.size(36.dp).background(tint.copy(alpha = .11f), RoundedCornerShape(12.dp)),
                            contentAlignment = Alignment.Center) {
                            Icon(looks.getValue(a.key), null, tint = tint, modifier = Modifier.size(21.dp))
                        }
                        Spacer(Modifier.height(2.dp))
                        Text(a.title, color = Ink, style = GregalType.heading.copy(fontSize = GregalSize.body, lineHeight = 20.sp))
                        Text(a.sub, color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
                    }
                }
            }
        }
        if (acts.size > 4) {
            androidx.compose.material3.TextButton(onClick = { more = !more }, modifier = Modifier.align(Alignment.CenterHorizontally)) {
                Text(if (more) (if (lang == "en") "Show fewer ideas" else "Menys idees")
                    else if (lang == "en") "More ideas" else "Més idees", color = Sea)
            }
        }
    }
}

/** Capçalera d'una secció de la portada: el nom i, a la dreta, un enllaç discret. */
@Composable
private fun StartSection(title: String, action: Pair<String, () -> Unit>? = null, actionTag: String = "") {
    Row(Modifier.fillMaxWidth().padding(bottom = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(title, color = Ink, style = GregalType.heading.copy(fontSize = GregalSize.body), modifier = Modifier.weight(1f))
        if (action != null) Text(action.first, color = Sea, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium,
            modifier = Modifier.clip(RoundedCornerShape(50)).clickable(role = Role.Button, onClick = action.second)
                .padding(horizontal = 8.dp, vertical = 14.dp).testTag(actionTag))
    }
}

/** Quants vents surten a la portada: la resta, a «Tots els vents». */
internal const val StartWindsMax = 5

/** Gregal i els vents amb qui has parlat fa menys (les recents, de la més nova a la més vella); si n'hi ha menys, la resta en ordre. */
internal fun startWinds(winds: List<Wind>, threads: List<WindThread>, max: Int = StartWindsMax): List<Wind> {
    val out = mutableListOf<Wind>()
    fun add(w: Wind?) { if (w != null && w !in out && out.size < max) out += w }
    add(winds.firstOrNull { it.id == "gregal" })
    threads.forEach { t -> add(winds.firstOrNull { it.id == t.wind }) }
    winds.forEach { add(it) }
    return out
}

/** Un alè de [StartFaceBreathPeriod] s: l'escala de la cara [index] al segon [t], desfasada de la del costat. */
internal fun startFaceBreath(t: Float, index: Int): Float =
    1f + .018f * sin(2f * PI.toFloat() * (t / StartFaceBreathPeriod + index * .382f))

internal const val StartFaceBreathPeriod = 3.6f

/**
 * La cara tocada a la portada vola de [from] (a l'arrel) al forat de la cara de
 * la capçalera del xat i s'hi encongeix; en arribar, [onLanded] i el xat torna
 * a pintar la seva. Sense moviment no vola: arriba de seguida.
 */
@Composable
internal fun BoxScope.FaceLanding(perch: WindPerch, from: Rect, accent: Color, style: WindStyle, onLanded: () -> Unit) {
    val motion = windMotionEnabled()
    val flight = remember { Animatable(0f) }
    val ready = perch.root.isSpecified && perch.header.isSpecified
    LaunchedEffect(ready) {
        if (motion && !ready) return@LaunchedEffect
        if (motion) flight.animateTo(1f, spring(dampingRatio = .8f, stiffness = Spring.StiffnessMediumLow))
        onLanded()
    }
    if (!motion) return
    // La de la portada fa 55 dp (WindHalo de 46); la de la capçalera, 38 al mig del forat de 44.
    WindFace(size = 55, accent = accent, style = style, clay = true, modifier = Modifier.align(Alignment.TopStart).graphicsLayer {
        val root = perch.root
        if (!root.isSpecified) { alpha = 0f; return@graphicsLayer }
        val start = from.center - root
        val end = if (perch.header.isSpecified) perch.header + Offset(22.dp.toPx(), 22.dp.toPx()) - root else start
        val f = flight.value
        val half = 27.5f.dp.toPx()
        translationX = start.x + (end.x - start.x) * f - half
        translationY = start.y + (end.y - start.y) * f - half
        scaleX = 1f + (38f / 55f - 1f) * f
        scaleY = scaleX
    }.testTag("face-landing"))
}

/** Les converses recents d'una portada, la de Vents i la de Codi: el títol i les fileres dins una targeta. */
@Composable
internal fun StartRecents(lang: String, titled: Boolean = true, rows: @Composable ColumnScope.() -> Unit) = Column(Modifier.fillMaxWidth()) {
    if (titled) Text(tr(lang, "app.vents.start.recent"), color = Muted, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold,
        modifier = Modifier.padding(start = 4.dp, bottom = 6.dp))
    Column(Modifier.fillMaxWidth().clip(GregalShape.lg).background(Superficie).border(1.dp, Line, GregalShape.lg)
        .padding(horizontal = 8.dp, vertical = 4.dp).testTag("start-recents")) {
        rows()
    }
}

@Composable
internal fun RecentRow(title: String, detail: String, onClick: () -> Unit, onDelete: (() -> Unit)? = null,
                       deleteLabel: String = "", lead: @Composable () -> Unit = {}) {
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).clickable(role = Role.Button, onClick = onClick)
            .heightIn(min = 48.dp).padding(horizontal = 4.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        lead()
        Column(Modifier.weight(1f)) {
            Text(title, color = Ink, fontSize = GregalSize.body, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(detail, color = Muted, fontSize = GregalSize.caption, maxLines = 1)
        }
        if (onDelete != null) IconButton(onClick = onDelete) {
            Icon(Icons.Rounded.Delete, "$deleteLabel · $title", tint = Muted, modifier = Modifier.size(20.dp))
        }
    }
}

/** «Avui 10:24», «Ahir» o «18-11» per a la marca RFC 3339 d'una conversa (pura: testejable). */
internal fun threadWhen(at: String, lang: String, nowMs: Long = System.currentTimeMillis()): String {
    val ms = runCatching { java.time.OffsetDateTime.parse(at).toInstant().toEpochMilli() }.getOrNull() ?: return ""
    val day = dayLabel(ms, nowMs, lang)
    return if (dayKey(ms) == dayKey(nowMs)) day + " " + hourMinute(ms) else day
}

internal fun threadHistory(threads: List<WindThread>, winds: List<Wind>, query: String): List<WindThread> {
    val names = winds.associate { it.id to it.name }
    val term = query.trim()
    return newestFirst(threads).distinctBy { it.wind to it.name }.filter {
        term.isEmpty() || it.title.contains(term, ignoreCase = true) ||
            it.webTitle.contains(term, ignoreCase = true) ||
            (names[it.wind] ?: it.wind).contains(term, ignoreCase = true)
    }
}

/** Les recents de la més nova a la més vella per l'instant, no pel text: «09:00+01:00» és abans que «08:30Z». */
internal fun newestFirst(threads: List<WindThread>): List<WindThread> =
    threads.sortedByDescending { runCatching { java.time.OffsetDateTime.parse(it.at).toInstant().toEpochMilli() }.getOrDefault(0L) }
