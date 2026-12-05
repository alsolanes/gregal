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
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.EventNote
import androidx.compose.material.icons.rounded.NotificationsActive
import androidx.compose.material.icons.rounded.TravelExplore
import androidx.compose.material3.Icon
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

/**
 * La portada d'inici de Vents, pensada com un assistent i no com un historial:
 * la salutació i «Què fem avui?», quatre començaments (organitzar, investigar,
 * vigilar, crear) que omplen el camp, el teu equip (Gregal i els vents de
 * sempre, fins a [StartWindsMax]) i l'activitat recent amb «Veure tot». El
 * compositor queda a baix, on arriba el polze; escriure-hi comença una
 * conversa nova amb Gregal.
 */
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
    news: Map<String, Int> = emptyMap(),
    bounce: WindArrival? = null,
    /** Els vents que treballen ara: porten un punt a la cara. */
    working: Set<String> = emptySet(),
    /** 168: els vents que t'esperen (una pregunta o un permís pendents): cara d'espera, amb la seva marca. */
    waiting: Set<String> = emptySet(),
    /** «Tots els vents · N»: el directori. Només surt si n'hi ha més dels que caben a la fila. */
    onAllWinds: (() -> Unit)? = null,
    /** «Veure tot» de l'activitat recent: la llista de xats. */
    onAllThreads: (() -> Unit)? = null,
) {
    val usual = startWinds(winds, threads)
    VentsOpening(
        lang, name, text, onText, busy, onPhoto = null, onDoc = null, onSend = onSend,
        modifier = modifier, halo = false,
        aboveComposer = aboveComposer,
        intro = { prefill ->
            val hello = askGreeting(lang, java.util.Calendar.getInstance().get(java.util.Calendar.HOUR_OF_DAY), name)
            Column(
                // Sense lluïssor, com la portada de Codi: l'atmosfera la porta la paleta.
                Modifier.fillMaxSize()
                    .verticalScroll(androidx.compose.foundation.rememberScrollState())
                    .padding(horizontal = 20.dp, vertical = 8.dp).testTag("start-home"),
            ) {
                Text(hello, color = Ink, style = GregalType.hero.copy(fontSize = GregalSize.display, lineHeight = 32.sp),
                    modifier = Modifier.testTag("start-greeting"))
                Text(startCopy(lang, "ask"), color = Muted, style = GregalType.title.copy(fontWeight = FontWeight.Normal))
                Spacer(Modifier.height(20.dp))
                StartActions(lang, prefill)
                Spacer(Modifier.height(22.dp))
                StartSection(startCopy(lang, "team"),
                    action = if (onAllWinds != null && winds.size > usual.size)
                        ((if (lang == "en") "All winds · " else "Tots els vents · ") + winds.size + " ›") to onAllWinds else null,
                    actionTag = "start-all-winds")
                StartFaces(lang, usual, news, bounce, working, waiting, onWind)
                if (threads.isNotEmpty()) {
                    Spacer(Modifier.height(16.dp))
                    StartSection(tr(lang, "app.vents.start.recent"),
                        action = onAllThreads?.let { startCopy(lang, "seeAll") to it }, actionTag = "start-see-all")
                    StartRecents(lang, titled = false) {
                        threads.take(StartRecentsMax).forEach { t ->
                            val wind = winds.firstOrNull { it.id == t.wind }
                            RecentRow(t.title.ifBlank { wind?.name ?: t.wind },
                                listOfNotNull(wind?.name, threadWhen(t.at, lang).ifBlank { null }).joinToString(" · "),
                                onClick = { onThread(t) }) {
                                if (wind != null) WindHalo(Color(wind.argb), wind.faceStyle, size = 28, online = false, showKit = false)
                            }
                        }
                    }
                }
                Spacer(Modifier.height(12.dp))
            }
        },
    )
}

/** Quantes converses recents surten a la portada: la resta, a «Veure tot». */
internal const val StartRecentsMax = 4

/** Textos de la portada (purs: testejables). */
internal fun startCopy(lang: String, key: String): String {
    val en = lang == "en"
    return when (key) {
        "ask" -> if (en) "What shall we do today?" else "Què fem avui?"
        "team" -> if (en) "Your team" else "El teu equip"
        "seeAll" -> if (en) "See all" else "Veure tot"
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

@Composable
private fun StartActions(lang: String, prefill: (String) -> Unit) {
    val p = LocalPal.current
    val acts = startActions(lang)
    val looks = mapOf(
        "organize" to (Icons.Rounded.EventNote to p.sea), "research" to (Icons.Rounded.TravelExplore to p.onada),
        "watch" to (Icons.Rounded.NotificationsActive to p.sand), "create" to (Icons.Rounded.AutoAwesome to p.lila),
    )
    Column(Modifier.fillMaxWidth().testTag("start-actions"), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        acts.chunked(2).forEach { row ->
            Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                row.forEach { a ->
                    val (icon, tint) = looks.getValue(a.key)
                    // Compactes (icona al costat): les quatre caben en dues files baixes i
                    // l'equip i les recents queden a la vista.
                    Row(
                        Modifier.weight(1f).fillMaxHeight().clip(GregalShape.lg).background(Superficie)
                            .border(1.dp, Line, GregalShape.lg)
                            .clickable(role = Role.Button, onClickLabel = a.title) { prefill(a.prefill) }
                            .padding(horizontal = 12.dp, vertical = 12.dp).testTag("start-action-" + a.key),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(10.dp),
                    ) {
                        Box(Modifier.size(32.dp).background(tint.copy(alpha = if (p.dark) .16f else .12f), CircleShape), contentAlignment = Alignment.Center) {
                            Icon(icon, null, tint = tint, modifier = Modifier.size(18.dp))
                        }
                        Column(Modifier.weight(1f)) {
                            Text(a.title, color = Ink, style = GregalType.heading.copy(fontSize = GregalSize.body, lineHeight = 19.sp), maxLines = 1, overflow = TextOverflow.Ellipsis)
                            Text(a.sub, color = Muted, style = GregalType.caption, maxLines = 2)
                        }
                    }
                }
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
                .padding(horizontal = 8.dp, vertical = 8.dp).testTag(actionTag))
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

@Composable
private fun StartFaces(lang: String, winds: List<Wind>, news: Map<String, Int>, bounce: WindArrival?, working: Set<String>,
    waiting: Set<String>, onWind: (Wind, Rect) -> Unit) {
    val clock = if (windMotionEnabled()) rememberInfiniteTransition(label = "start-breath").animateFloat(0f, StartFaceBreathPeriod,
        infiniteRepeatable(tween((StartFaceBreathPeriod * 1000).toInt(), easing = LinearEasing)), label = "t") else null
    val list = rememberLazyListState()
    LazyRow(
        Modifier.fillMaxWidth().testTag("start-faces")
            // Les vores s'esvaeixen només cap on queden cares: així se sap que la fila continua.
            .graphicsLayer { compositingStrategy = CompositingStrategy.Offscreen }.drawWithContent {
                drawContent()
                val edge = 28.dp.toPx() / size.width
                val left = if (list.canScrollBackward) Color.Transparent else Color.Black
                val right = if (list.canScrollForward) Color.Transparent else Color.Black
                drawRect(Brush.horizontalGradient(0f to left, edge to Color.Black, 1f - edge to Color.Black, 1f to right),
                    blendMode = BlendMode.DstIn)
            },
        state = list,
        flingBehavior = rememberSnapFlingBehavior(list, SnapPosition.Start),
        contentPadding = PaddingValues(horizontal = 12.dp, vertical = 6.dp),
        // Cinc cares de 60 dp han de cabre a 360 dp sense lliscar.
        horizontalArrangement = Arrangement.spacedBy(4.dp, Alignment.CenterHorizontally),
    ) {
        itemsIndexed(winds, key = { _, w -> w.id }) { i, w ->
            var face by remember { mutableStateOf(Rect.Zero) }
            val busy = w.id in working
            val waits = w.id in waiting
            val state = if (waits) tr(lang, "winds.state.waiting") else if (busy) tr(lang, "winds.state.working") else ""
            Column(
                // Sense la pastilla de l'ofici: el nom sol, i l'ofici per al lector de pantalla.
                Modifier.widthIn(min = 60.dp, max = 84.dp).clip(RoundedCornerShape(12.dp)).clickable(role = Role.Button) { onWind(w, face) }
                    .semantics { stateDescription = state; if (w.role.isNotBlank()) contentDescription = w.name + " · " + w.role }
                    .padding(vertical = 4.dp).testTag("start-wind-" + w.id),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(4.dp),
            ) {
                NewsBounce(bounce?.takeIf { it.wind == w.id }) {
                    Box(Modifier.onGloballyPositioned { face = it.boundsInRoot() }.graphicsLayer {
                        clock?.let { c -> startFaceBreath(c.value, i).let { scaleX = it; scaleY = it } }
                    }) {
                        WindHalo(Color(w.argb), w.faceStyle, size = 40, mood = if (waits) WindMood.WAITING else WindMood.IDLE, online = false, showKit = false, clay = true)
                        NewsBadge(news[w.id] ?: 0, Modifier.align(Alignment.TopEnd).testTag("start-wind-badge-" + w.id))
                        if (busy) Box(Modifier.align(Alignment.BottomEnd).padding(4.dp).size(12.dp)
                            .border(2.dp, Superficie, CircleShape).padding(2.dp).background(Color(w.argb), CircleShape)
                            .testTag("start-wind-busy-" + w.id))
                    }
                }
                Text(w.name, color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}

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
    // La de la portada fa 48 dp (WindHalo de 40); la de la capçalera, 38 al mig del forat de 44.
    WindFace(size = 48, accent = accent, style = style, clay = true, modifier = Modifier.align(Alignment.TopStart).graphicsLayer {
        val root = perch.root
        if (!root.isSpecified) { alpha = 0f; return@graphicsLayer }
        val start = from.center - root
        val end = if (perch.header.isSpecified) perch.header + Offset(22.dp.toPx(), 22.dp.toPx()) - root else start
        val f = flight.value
        val half = 24.dp.toPx()
        translationX = start.x + (end.x - start.x) * f - half
        translationY = start.y + (end.y - start.y) * f - half
        scaleX = 1f + (38f / 48f - 1f) * f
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
internal fun RecentRow(title: String, detail: String, onClick: () -> Unit, lead: @Composable () -> Unit = {}) {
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
    }
}

/** «Avui 10:24», «Ahir» o «18-11» per a la marca RFC 3339 d'una conversa (pura: testejable). */
internal fun threadWhen(at: String, lang: String, nowMs: Long = System.currentTimeMillis()): String {
    val ms = runCatching { java.time.OffsetDateTime.parse(at).toInstant().toEpochMilli() }.getOrNull() ?: return ""
    val day = dayLabel(ms, nowMs, lang)
    return if (dayKey(ms) == dayKey(nowMs)) day + " " + hourMinute(ms) else day
}

/** Les recents de la més nova a la més vella per l'instant, no pel text: «09:00+01:00» és abans que «08:30Z». */
internal fun newestFirst(threads: List<WindThread>): List<WindThread> =
    threads.sortedByDescending { runCatching { java.time.OffsetDateTime.parse(it.at).toInstant().toEpochMilli() }.getOrDefault(0L) }
