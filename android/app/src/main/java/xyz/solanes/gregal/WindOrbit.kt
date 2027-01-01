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
// The home ribbon
// settles on entry or when a different wind takes the lead.
@Composable
internal fun WindFlow(tint: Color, modifier: Modifier, busy: Boolean = false) {
    val motion = windMotionEnabled()
    val settling = remember { Animatable(1f) }
    val phase = if (motion && busy) rememberInfiniteTransition(label = "brisa").animateFloat(
        0f, tau, infiniteRepeatable(tween(5200, easing = LinearEasing)), label = "fase"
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
internal fun WindPickerRow(
    lang: String, winds: List<Wind>, selected: Wind?, news: Map<String, Int>, bounce: WindArrival?,
    working: Set<String>, waiting: Set<String>, pick: (Wind) -> Unit, open: (Wind, Rect) -> Unit, selectFirst: Boolean,
) {
    Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState())
        .padding(horizontal = 16.dp, vertical = 8.dp).testTag("start-faces"),
        horizontalArrangement = Arrangement.spacedBy(4.dp, Alignment.CenterHorizontally)) {
        winds.forEach { w -> key(w.id) {
            val center = w.id == selected?.id
            var face by remember { mutableStateOf(Rect.Zero) }
            val busy = w.id in working && w.id !in waiting
            val waits = w.id in waiting
            val state = if (waits) tr(lang, "winds.state.waiting") else if (busy) tr(lang, "winds.state.working") else ""
            Column(Modifier.width(68.dp).clip(GregalShape.large)
                .background(if (center) SeaSoft(.10f) else Color.Transparent)
                .clickable(role = Role.Button, onClickLabel = if (center || !selectFirst) {
                    if (lang == "en") "Open chat" else "Obre el xat"
                } else if (lang == "en") "Select" else "Tria") {
                    if (center || !selectFirst) open(w, face) else pick(w)
                }.semantics {
                    this.selected = center
                    stateDescription = state
                    contentDescription = listOf(w.name, w.role).filter { it.isNotBlank() }.joinToString(" · ")
                }.padding(vertical = 7.dp).testTag("start-wind-" + w.id), horizontalAlignment = Alignment.CenterHorizontally) {
                NewsBounce(bounce?.takeIf { it.wind == w.id }) {
                    Box(Modifier.onGloballyPositioned { face = it.boundsInRoot() }) {
                        WindHalo(Color(w.argb), w.faceStyle, size = 38,
                            mood = if (waits) WindMood.WAITING else if (busy) WindMood.THINKING else WindMood.IDLE,
                            online = false, showKit = false)
                        NewsBadge(news[w.id] ?: 0, Modifier.align(Alignment.TopEnd).testTag("start-wind-badge-" + w.id))
                        if (busy) Box(Modifier.align(Alignment.BottomEnd).size(12.dp).border(2.dp, Superficie, CircleShape)
                            .background(Color(w.argb), CircleShape).testTag("start-wind-busy-" + w.id))
                    }
                }
                Text(w.name, style = GregalType.caption, color = if (center) Ink else Muted, maxLines = 1, overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.padding(horizontal = 3.dp).padding(top = 4.dp))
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
