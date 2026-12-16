package xyz.solanes.gregal

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.Groups
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.LayoutDirection
import kotlinx.coroutines.launch
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** Selector de Codi i Vents, compartit pel calaix i el menú de conversa.
 *  Dues meitats iguals, com un control segmentat. [ventsDot] posa un punt a
 *  «Vents» mentre algun vent treballa o té novetats. */
@Composable
internal fun ModeSwitcher(lang: String, current: AppArea, ventsDot: Boolean, onSelect: (AppArea) -> Unit, modifier: Modifier = Modifier) {
    val motion = windMotionEnabled()
    val scope = rememberCoroutineScope()
    val select by rememberUpdatedState(onSelect)
    var selected by remember(current) { mutableStateOf(current) }
    val slider = remember(current) { Animatable(if (current == AppArea.Code) 1f else 0f) }
    val track = SuperficieAlta
    val thumb = if (LocalPal.current.dark) Ink.copy(alpha = .14f) else Superficie
    val ventsTint = if (LocalPal.current.dark) Color(0xFF63D8C8) else StudioTeal
    val codeTint = if (LocalPal.current.dark) Color(0xFFB4B3FF) else Color(0xFF5146B7)
    val outline = Ink.copy(alpha = if (LocalPal.current.dark) .09f else .07f)
    fun choose(area: AppArea) {
        if (!motion || selected == current && area == current) {
            select(area)
            return
        }
        if (area == selected) return
        selected = area
        // El toc es veu ja al primer fotograma. Compose prepara el nou
        // espai quan l'indicador ha arribat i el calaix encara el tapa.
        // Un altre toc redirigeix la mateixa molla i cancel·la el primer.
        scope.launch {
            slider.animateTo(if (area == AppArea.Code) 1f else 0f, tween(160, easing = FastOutSlowInEasing))
            if (area == selected && area != current) select(area)
        }
    }
    Row(
        modifier.selectableGroup().clip(RoundedCornerShape(50)).background(track).padding(3.dp).drawBehind {
            val gap = 2.dp.toPx()
            val width = ((size.width - gap) / 2f).coerceAtLeast(0f)
            val fraction = if (layoutDirection == LayoutDirection.Ltr) slider.value else 1f - slider.value
            val x = fraction * (width + gap)
            val radius = CornerRadius(size.height / 2f)
            val rect = Size(width, size.height)
            val accent = if (selected == AppArea.Vents) ventsTint else codeTint
            drawRoundRect(androidx.compose.ui.graphics.lerp(thumb, accent, .13f), Offset(x, 0f), rect, radius)
            drawRoundRect(outline, Offset(x, 0f), rect, radius,
                style = androidx.compose.ui.graphics.drawscope.Stroke(1.dp.toPx()))
        },
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(2.dp),
    ) {
        ModeChoice(lang, AppArea.Vents, selected == AppArea.Vents, ventsDot, Modifier.weight(1f)) { choose(AppArea.Vents) }
        ModeChoice(lang, AppArea.Code, selected == AppArea.Code, false, Modifier.weight(1f)) { choose(AppArea.Code) }
    }
}

@Composable
private fun ModeChoice(lang: String, area: AppArea, selected: Boolean, dot: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val label = tr(lang, if (area == AppArea.Vents) "app.mode.vents" else "app.mode.code")
    Row(
        modifier.clip(CircleShape).selectable(selected, role = Role.Tab, onClick = onClick)
            .heightIn(min = 48.dp).padding(horizontal = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp, Alignment.CenterHorizontally),
    ) {
        Icon(if (area == AppArea.Vents) Icons.Rounded.Groups else Icons.Rounded.Code, null,
            tint = when {
                !selected -> Muted
                area == AppArea.Vents -> if (LocalPal.current.dark) Color(0xFF63D8C8) else StudioTeal
                else -> if (LocalPal.current.dark) Color(0xFFB4B3FF) else Color(0xFF5146B7)
            }, modifier = Modifier.size(22.dp))
        Text(label, color = if (selected) Ink else Muted, fontSize = GregalSize.body,
            maxLines = 1, overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
            fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Medium)
        if (dot) {
            val desc = tr(lang, "app.mode.ventsAttention")
            Box(Modifier.size(7.dp).clip(CircleShape).background(Sea).semantics { contentDescription = desc })
        }
    }
}

@Composable
internal fun Modifier.segmentChoice(active: Boolean, onClick: () -> Unit): Modifier {
    val target = if (active) SeaSoft(0.22f) else androidx.compose.ui.graphics.Color.Transparent
    val fill = if (windMotionEnabled()) animateColorAsState(target, tween(160), label = "segment").value else target
    return clip(RoundedCornerShape(16.dp)).background(fill)
        .selectable(selected = active, role = Role.Tab, onClick = onClick)
        .heightIn(min = 48.dp)
}
