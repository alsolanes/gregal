package xyz.solanes.gregal

import androidx.compose.animation.core.*
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlin.math.*

private const val tau = 6.2831855f
// Only the small active status loop runs continuously. The home ribbon
// settles on entry or when a different wind takes the lead.
@Composable
internal fun WindFlow(tint: Color, modifier: Modifier, compact: Boolean = false, busy: Boolean = false) {
    val motion = windMotionEnabled()
    val settling = remember { Animatable(1f) }
    val phase = if (motion && busy) rememberInfiniteTransition(label = "brisa").animateFloat(
        0f, tau, infiniteRepeatable(tween(if (compact) 2100 else 5200, easing = LinearEasing)), label = "fase"
    ) else null
    LaunchedEffect(tint, motion, busy) {
        if (!motion || busy) return@LaunchedEffect
        settling.snapTo(0f)
        settling.animateTo(1f, tween(740, easing = LinearOutSlowInEasing))
    }
    val line = remember { Path() }
    val dark = LocalPal.current.dark
    val accent = lerp(tint, Ink, if (dark) .11f else .20f)
    val wash = remember(accent, dark) {
        val sea = if (dark) Color(0xFF66CFC2) else Color(0xFF178782)
        val sky = if (dark) Color(0xFF90B9FC) else Color(0xFF4078B8)
        Brush.horizontalGradient(0f to sea.copy(alpha = 0f), .19f to sea, .5f to accent,
            .81f to sky, 1f to sky.copy(alpha = 0f))
    }
    Canvas(modifier) {
        val t = phase?.value ?: 0f
        val w = size.width
        val h = size.height
        if (compact) {
            if (busy) {
                val angle = 360f * t / tau
                val stroke = Stroke(width = 1.65.dp.toPx(), cap = StrokeCap.Round)
                drawArc(accent, angle, 106f, false, alpha = .78f, style = stroke)
                drawArc(accent, angle + 180f, 68f, false, alpha = .38f, style = stroke)
            }
            return@Canvas
        }
        val rise = if (motion && !busy) (1f - settling.value) * .12f else 0f
        val drift = .042f * sin(t) + rise
        val stroke = Stroke(width = .78.dp.toPx(), cap = StrokeCap.Round)
        for (i in -4..4) {
            val spread = i * .023f
            line.rewind()
            line.moveTo(0f, h * (.52f - spread))
            line.cubicTo(.20f * w, h * (.65f + drift), .23f * w, h * (.09f + spread - drift),
                w * .5f, h * (.42f + spread * .73f))
            line.cubicTo(.70f * w, h * (.76f + spread + drift), .79f * w, h * (.14f - drift),
                w, h * (.32f - spread))
            drawPath(line, wash, alpha = .38f - abs(i) * .035f, style = stroke)
        }
    }
}

@Composable
internal fun WindOrbit(
    lang: String, winds: List<Wind>, selected: Wind?, news: Map<String, Int>, bounce: WindArrival?,
    working: Set<String>, waiting: Set<String>, pick: (Wind) -> Unit, open: (Wind, Rect) -> Unit, selectFirst: Boolean,
    height: androidx.compose.ui.unit.Dp = 266.dp,
) {
    val motion = windMotionEnabled()
    val active = selected != null && selected.id in working && selected.id !in waiting
    BoxWithConstraints(Modifier.fillMaxWidth().height(height).testTag("start-faces"), contentAlignment = Alignment.Center) {
        val cell = minOf(116.dp, (maxWidth - 12.dp) / winds.size.coerceAtLeast(1))
        WindFlow(if (selected == null) Sea else Color(selected.argb), Modifier.fillMaxSize(), busy = active)
        Row(verticalAlignment = Alignment.CenterVertically) {
            winds.forEach { w -> key(w.id) {
                val center = w.id == selected?.id
                val focus = animateFloatAsState(if (center) 1f else 0f,
                    if (motion) tween(270, easing = FastOutSlowInEasing) else snap(), label = "wind focus")
                val faceSize = (cell.value.toInt() - 18).coerceIn(34, if (height < 150.dp) 60 else 78)
                var face by remember { mutableStateOf(Rect.Zero) }
                val waits = w.id in waiting
                val busy = w.id in working && !waits
                val state = if (waits) tr(lang, "winds.state.waiting") else if (busy) tr(lang, "winds.state.working") else ""
                Column(Modifier.width(cell).clip(GregalShape.large)
                    .clickable(role = Role.Button, onClickLabel = if (center || !selectFirst) {
                        if (lang == "en") "Open chat" else "Obre el xat"
                    } else if (lang == "en") "Select" else "Tria") {
                        if (center || !selectFirst) open(w, face) else pick(w)
                    }.semantics {
                        this.selected = center
                        stateDescription = state
                        contentDescription = listOf(w.name, w.role).filter { it.isNotBlank() }.joinToString(" · ")
                    }.testTag("start-wind-" + w.id), horizontalAlignment = Alignment.CenterHorizontally) {
                    NewsBounce(bounce?.takeIf { it.wind == w.id }) {
                        Box(Modifier.onGloballyPositioned { face = it.boundsInRoot() }) {
                            Box(Modifier.graphicsLayer {
                                scaleX = .74f + .26f * focus.value
                                scaleY = scaleX
                                translationY = (1f - focus.value) * 7.dp.toPx()
                            }) {
                                CompositionLocalProvider(LocalWindMotion provides (motion && (busy || center))) {
                                    WindHalo(Color(w.argb), w.faceStyle, size = faceSize,
                                        mood = if (waits) WindMood.WAITING else if (busy) WindMood.THINKING else WindMood.IDLE,
                                        online = false, showKit = false)
                                }
                            }
                            NewsBadge(news[w.id] ?: 0, Modifier.align(Alignment.TopEnd).testTag("start-wind-badge-" + w.id))
                            if (busy) Box(Modifier.align(Alignment.BottomEnd).size(12.dp).border(2.dp, Superficie, CircleShape)
                                .background(Color(w.argb), CircleShape).testTag("start-wind-busy-" + w.id))
                        }
                    }
                    Text(w.name, style = GregalType.caption, color = if (center) Ink else Muted,
                        fontWeight = if (center) androidx.compose.ui.text.font.FontWeight.SemiBold else null,
                        maxLines = 1, overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.background(if (center) Sea.copy(alpha = .11f) else Color.Transparent, CircleShape)
                            .padding(horizontal = 9.dp, vertical = 4.dp))
                }
            } }
        }
    }
}

@Composable
internal fun TeamTurnPicker(lang: String, members: List<Wind>, target: String, onPick: (String) -> Unit) {
    Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).selectableGroup().padding(horizontal = 12.dp),
        horizontalArrangement = Arrangement.spacedBy(4.dp)) {
        for (w in listOf<Wind?>(null) + members) {
            val id = w?.id.orEmpty()
            val selected = target == id
            Row(Modifier.clip(CircleShape).selectable(selected, role = Role.RadioButton) { onPick(id) }
                .heightIn(min = 48.dp).testTag("turn-" + id.ifBlank { "team" }),
                verticalAlignment = Alignment.CenterVertically) {
                Row(Modifier.background(if (selected) Sea.copy(alpha = .14f) else Color.Transparent, CircleShape)
                    .padding(horizontal = 10.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                    if (w != null) WindFace(24, accent = Color(w.argb), style = w.faceStyle)
                    Text(w?.name ?: if (lang == "en") "Team" else "Equip", color = if (selected) Sea else Ink,
                        style = GregalType.bodySmall)
                }
            }
        }
    }
}
