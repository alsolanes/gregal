package xyz.solanes.gregal

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.MoreHoriz
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/*
 * El marc d'una conversa de Codi, com els agents de codi al mòbil: la conversa
 * ocupa tota la pantalla (sense la barra de baix de l'app), una capçalera baixa
 * amb Enrere, el projecte i la branca, i un filet a sota. El model i el permís
 * són al compositor, en dues pastilles.
 */

private val CodiBarTitle = TextStyle(fontFamily = Cala, fontSize = 16.sp, lineHeight = 20.sp, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.1).sp)
private val CodiBarSub = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 11.5.sp, lineHeight = 15.sp)

/** La capçalera: ← · projecte / branca · + · ⋯ (el calaix, amb Desfés i GitHub). */
@Composable
fun CodiTopBar(title: String, branch: String, lang: String, onBack: () -> Unit, onNew: () -> Unit, onMore: () -> Unit,
               modifier: Modifier = Modifier) {
    Row(
        modifier.fillMaxWidth().statusBarsPadding().height(52.dp).hairline(LineHi).padding(horizontal = 4.dp).testTag("chat-top-bar"),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Rounded.ArrowBack, tr(lang, "app.vents.back"), tint = Ink) }
        Column(Modifier.weight(1f).padding(start = 2.dp)) {
            Text(title, style = CodiBarTitle, color = Ink, maxLines = 1, overflow = TextOverflow.Ellipsis,
                modifier = Modifier.semantics { heading() }.testTag(GregalTopBarTitle))
            if (branch.isNotBlank()) Text(branch, style = CodiBarSub, color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis,
                modifier = Modifier.testTag("top-bar-subtitle"))
        }
        IconButton(onClick = onNew) { Icon(Icons.Rounded.Add, tr(lang, "nav.new"), tint = Ink, modifier = Modifier.size(22.dp)) }
        IconButton(onClick = onMore) { Icon(Icons.Rounded.MoreHoriz, tr(lang, "app.nav.menu"), tint = Ink, modifier = Modifier.size(22.dp)) }
    }
}

/** Un filet d'1 dp a sota. */
private fun Modifier.hairline(color: androidx.compose.ui.graphics.Color): Modifier = drawBehind {
    val y = size.height - 0.5.dp.toPx()
    drawLine(color, Offset(0f, y), Offset(size.width, y), 1.dp.toPx())
}

/** Una pastilla del compositor (permís, model): icona, text curt i ⌄, amb un filet. */
@Composable
fun CodiPill(text: String, onClick: () -> Unit, modifier: Modifier = Modifier, icon: ImageVector? = null,
             tint: androidx.compose.ui.graphics.Color = Muted, enabled: Boolean = true, describe: String = text,
             compact: Boolean = false) {
    val shape = RoundedCornerShape(50)
    Row(
        modifier.height(32.dp).widthIn(max = 180.dp).clip(shape).border(1.dp, LineHi, shape)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .semantics { contentDescription = describe }.padding(start = if (compact) 7.dp else if (icon != null) 9.dp else 12.dp,
                end = if (compact) 3.dp else 6.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(if (compact) 2.dp else 5.dp),
    ) {
        if (icon != null) Icon(icon, null, tint = tint, modifier = Modifier.size(15.dp))
        Text(text, style = GregalType.bodySmall.copy(fontWeight = FontWeight.Medium), color = if (enabled) Tinta else Faint,
            maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
        Icon(Icons.Rounded.KeyboardArrowDown, null, tint = Faint, modifier = Modifier.size(16.dp))
    }
}

/** Quant context porta la conversa: un anell petit al costat d'enviar (res si no se sap). */
@Composable
fun ContextRing(used: Int, window: Int, lang: String, modifier: Modifier = Modifier) {
    val pct = if (used <= 0 || window <= 0) 0 else contextPct(used, window)
    // Només quan comença a comptar: un anell gairebé buit semblava que carregava.
    if (pct < CONTEXT_RING_FROM) return
    val ink = Muted
    // Una pista ben visible: amb només l'arc, semblava que carregava.
    val track = Muted.copy(alpha = 0.28f)
    val warn = pct >= 80
    val red = Red
    Box(modifier.size(30.dp).semantics { contentDescription = tr(lang, "app.chat.contextUsed", pct) }.testTag("context-ring"),
        contentAlignment = Alignment.Center) {
        Canvas(Modifier.size(16.dp)) {
            val w = 2.dp.toPx()
            drawArc(track, 0f, 360f, false, style = Stroke(w))
            drawArc(if (warn) red else ink, -90f, 360f * pct.coerceIn(2, 100) / 100f, false, style = Stroke(w, cap = StrokeCap.Round))
        }
    }
}

/** Des de quin percentatge de context es veu l'anell. */
internal const val CONTEXT_RING_FROM = 20

/** El text curt d'una pastilla de permís (pur: testejable). */
internal fun permPillLabel(lang: String, mode: String, access: String): String =
    tr(lang, "app.perm.short." + permSelected(mode, access))
