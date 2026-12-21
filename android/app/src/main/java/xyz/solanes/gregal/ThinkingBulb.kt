package xyz.solanes.gregal

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.unit.dp
import kotlin.math.cos
import kotlin.math.sin

// Auto i per defecte no prometen un esforç concret.
internal fun thinkingRays(level: String) = when (level) {
    "low" -> 1
    "medium" -> 3
    "high" -> 5
    "max" -> 7
    else -> 0
}

@Composable
internal fun ThinkingBulb(level: String, tint: Color) {
    val rays = thinkingRays(level)
    Canvas(Modifier.size(20.dp)) {
        val unit = size.minDimension / 24f
        val centre = Offset(12f, 11f) * unit
        fun line(a: Offset, b: Offset) =
            drawLine(tint, a, b, 1.8f * unit, cap = StrokeCap.Round)
        if (rays > 0) {
            drawCircle(tint.copy(alpha = 0.1f + rays * 0.1f), 5.4f * unit, centre)
            for (i in -(rays / 2)..(rays / 2)) {
                val angle = i * (Math.PI / 6)
                val dir = Offset(sin(angle).toFloat(), -cos(angle).toFloat()) * unit
                line(centre + dir * 8f, centre + dir * 10f)
            }
        }
        drawCircle(tint, 5.4f * unit, centre, style = Stroke(1.8f * unit))
        line(Offset(9.5f, 19f) * unit, Offset(14.5f, 19f) * unit)
        line(Offset(11f, 21.7f) * unit, Offset(13f, 21.7f) * unit)
        if (level == "no") line(Offset(4f, 4f) * unit, Offset(20f, 20f) * unit)
    }
}
