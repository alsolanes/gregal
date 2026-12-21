package xyz.solanes.gregal

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.clipRect
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Popup
import kotlin.math.cos
import kotlin.math.sin
import kotlinx.coroutines.delay

// Auto i per defecte no prometen un esforç concret.
internal fun thinkingRays(level: String) = when (level) {
    "low" -> 1
    "medium" -> 3
    "high" -> 5
    "max" -> 7
    else -> 0
}

@Composable
internal fun ThinkingButton(lang: String, level: String, options: List<String>, tint: Color, onChange: (String) -> Unit) {
    if (options.isEmpty()) return
    val title = tr(lang, "app.think.title")
    val label = tr(lang, "app.think.$level")
    var taps by remember(options) { mutableIntStateOf(0) }
    Box(contentAlignment = Alignment.Center) {
        IconButton(
            onClick = {
                onChange(options[(options.indexOf(level) + 1) % options.size])
                taps++
            },
            modifier = Modifier.size(48.dp).testTag("vents-thinking-chip").semantics {
                contentDescription = title
                stateDescription = label
            },
        ) {
            ThinkingBulb(level, if (level == "default" || level == "no") Muted else tint)
        }
        if (taps > 0) {
            LaunchedEffect(taps) {
                delay(1200)
                taps = 0
            }
            val offset = with(LocalDensity.current) { (-36).dp.roundToPx() }
            Popup(alignment = Alignment.TopCenter, offset = IntOffset(0, offset)) {
                Text(label, color = Superficie, fontSize = GregalSize.caption,
                    modifier = Modifier.testTag("vents-thinking-feedback").background(Ink, CircleShape)
                        .padding(horizontal = 12.dp, vertical = 6.dp))
            }
        }
    }
}

@Composable
private fun ThinkingBulb(level: String, tint: Color) {
    val rays = thinkingRays(level)
    val fill by animateFloatAsState(
        targetValue = if (rays == 0) 0f else (rays + 1) / 8f,
        animationSpec = tween(if (LocalWindMotion.current) 180 else 0),
        label = "thinking-fill",
    )
    Canvas(Modifier.size(26.dp)) {
        val unit = size.minDimension / 24f
        val centre = Offset(12f, 11f) * unit
        fun line(a: Offset, b: Offset) =
            drawLine(tint, a, b, 1.8f * unit, cap = StrokeCap.Round)
        val radius = 5.4f * unit
        clipRect(top = centre.y + radius - 2f * radius * fill) {
            drawCircle(tint, radius, centre)
        }
        if (level == "auto") drawCircle(tint, 1.8f * unit, centre)
        if (rays > 0) {
            for (i in -(rays / 2)..(rays / 2)) {
                val angle = i * (Math.PI / 6)
                val dir = Offset(sin(angle).toFloat(), -cos(angle).toFloat()) * unit
                line(centre + dir * 8f, centre + dir * 10f)
            }
        }
        drawCircle(tint, radius, centre, style = Stroke(1.8f * unit))
        line(Offset(9.5f, 19f) * unit, Offset(14.5f, 19f) * unit)
        line(Offset(11f, 21.7f) * unit, Offset(13f, 21.7f) * unit)
        if (level == "no") line(Offset(4f, 4f) * unit, Offset(20f, 20f) * unit)
    }
}
