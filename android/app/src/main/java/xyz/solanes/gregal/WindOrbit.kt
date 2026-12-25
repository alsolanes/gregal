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
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlin.math.*

private const val tau = 6.2831855f
private val xs = FloatArray(96) { cos(tau * it / 96) }
private val ys = FloatArray(96) { sin(tau * it / 96) }

// Només es repinta el Canvas. Les cares i el text no es recomponen a cada fotograma.
@Composable
internal fun WindFlow(tint: Color, modifier: Modifier, compact: Boolean = false, busy: Boolean = false) {
    val phase = if (windMotionEnabled()) rememberInfiniteTransition(label = "vent").animateFloat(
        0f, tau, infiniteRepeatable(tween(if (busy) 6000 else 16000, easing = LinearEasing)), label = "fase"
    ) else null
    val line = remember { Path() }
    val ink = lerp(tint, Ink, if (LocalPal.current.dark) .05f else .23f)
    Canvas(modifier) {
        val t = phase?.value ?: 0f
        val count = if (compact) 12 else 36
        val rx = size.width * .35f
        val ry = size.height * .34f
        val spinX = cos(t)
        val spinY = sin(t)
        val stroke = androidx.compose.ui.graphics.drawscope.Stroke(.72.dp.toPx())
        for (j in 0 until count) {
            line.rewind()
            val p = tau * j / count + t
            val cp = cos(p)
            val sp = sin(p)
            val ct = cos(p + t)
            val st = sin(p + t)
            for (k in xs.indices) {
                val n = 3 * k % xs.size
                val wave = ys[n] * ct + xs[n] * st
                val r = .97f + .13f * (ys[n] * spinX - xs[n] * spinY) + .21f * (xs[n] * cp - ys[n] * sp)
                val x = center.x + rx * (r * xs[k] + .07f * wave)
                val y = center.y + ry * (r * ys[k] + .16f * wave)
                if (k == 0) line.moveTo(x, y) else line.lineTo(x, y)
            }
            line.close()
            drawPath(line, ink, alpha = .31f + .14f * sp,
                style = stroke)
        }
    }
}

@Composable
internal fun WindOrbit(
    lang: String, winds: List<Wind>, selected: Wind, news: Map<String, Int>, bounce: WindArrival?,
    working: Set<String>, waiting: Set<String>, pick: (Wind) -> Unit, open: (Wind, Rect) -> Unit, selectFirst: Boolean,
    height: androidx.compose.ui.unit.Dp = 266.dp,
) {
    val motion = windMotionEnabled()
    val axis = winds.indexOfFirst { it.id == selected.id }
    BoxWithConstraints(Modifier.fillMaxWidth().height(height).testTag("start-faces"), contentAlignment = Alignment.Center) {
        val width = minOf(maxWidth, 354.dp)
        WindFlow(if (selected.id == "gregal") Color(0xFFB7EB43) else Color(selected.argb),
            Modifier.width(width).fillMaxHeight(), busy = selected.id in working)
        winds.forEachIndexed { index, w -> key(w.id) {
            val center = index == axis
            val slot = if (index == 0) axis else index
            val count = winds.size - 1
            val angle = when (count) {
                1 -> 0f
                2 -> (slot - 1) * tau / 2
                // Amb un nombre parell, mig pas: ningú no queda just a sobre ni a sota del del mig.
                else -> (slot - 1) * tau / count - tau / 4 + if (count % 2 == 0) tau / count / 2 else 0f
            }
            val anim = if (motion) tween<androidx.compose.ui.unit.Dp>(470) else snap()
            val dx = animateDpAsState(if (center) 0.dp else (width / 2 - 43.dp) * cos(angle), anim, label = "x")
            val dy = animateDpAsState(if (center) (if (count > 1 && count % 2 == 1) 12.dp else 0.dp) else (height / 2 - 42.dp) * sin(angle), anim, label = "y")
            var face by remember { mutableStateOf(Rect.Zero) }
            val busy = w.id in working
            val waits = w.id in waiting
            val state = if (waits) tr(lang, "winds.state.waiting") else if (busy) tr(lang, "winds.state.working") else ""
            Column(Modifier.offset { androidx.compose.ui.unit.IntOffset(dx.value.roundToPx(), dy.value.roundToPx()) }
                .width(86.dp).clip(GregalShape.large)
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
                        WindHalo(Color(w.argb), w.faceStyle, size = if (center) 54 else 38,
                            mood = if (waits) WindMood.WAITING else if (busy) WindMood.THINKING else WindMood.IDLE,
                            online = false, showKit = false)
                        NewsBadge(news[w.id] ?: 0, Modifier.align(Alignment.TopEnd).testTag("start-wind-badge-" + w.id))
                        if (busy) Box(Modifier.align(Alignment.BottomEnd).size(12.dp).border(2.dp, Superficie, CircleShape)
                            .background(Color(w.argb), CircleShape).testTag("start-wind-busy-" + w.id))
                    }
                }
                Text(w.name, style = GregalType.caption, color = Ink, maxLines = 1, overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.background(Pagina, CircleShape).padding(horizontal = 5.dp, vertical = 1.dp))
            }
        } }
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
