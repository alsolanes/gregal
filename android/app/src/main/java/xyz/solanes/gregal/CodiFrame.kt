package xyz.solanes.gregal

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Undo
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.KeyboardArrowUp
import androidx.compose.material.icons.rounded.Menu
import androidx.compose.material.icons.rounded.MoreHoriz
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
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
 * ocupa tota la pantalla (sense la barra de baix de l'app) i la capçalera és
 * la mateixa família flotant que la dels vents: botons rodons, la píndola del
 * projecte i la branca, sense filet ni fletxa enrere de navegador. El model i
 * el permís són al compositor, en dues pastilles.
 */

private val CodiBarTitle = TextStyle(fontFamily = Cala, fontSize = 16.sp, lineHeight = 20.sp, fontWeight = FontWeight.SemiBold, letterSpacing = (-0.1).sp)
private val CodiBarSub = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 11.5.sp, lineHeight = 15.sp)

/** L'accent del mode Codi (el mateix que el commutador Vents | Codi). */
internal val CodiTintDark = Color(0xFFB4B3FF)
internal val CodiTintLight = Color(0xFF5146B7)

@Composable
internal fun codiTint(): Color = if (LocalPal.current.dark) CodiTintDark else CodiTintLight

/**
 * La capçalera flotant de Codi: ☰ · píndola del projecte / Codi · branca · + · ⋯.
 * La píndola obre els xats del projecte i la portada de Codi; el ⋯ només té
 * les accions de la conversa (Desfés, GitHub). Per sortir es fa servir el gest
 * o botó del sistema, com a qualsevol pantalla de l'app.
 */
@Composable
fun CodiTopBar(
    title: String, branch: String, lang: String,
    onMenu: () -> Unit, onProject: () -> Unit, onNew: () -> Unit,
    onRewind: (() -> Unit)? = null, onGithub: (() -> Unit)? = null,
    projectOpen: Boolean = false,
    modifier: Modifier = Modifier,
) {
    val tint = codiTint()
    Row(
        modifier.fillMaxWidth().statusBarsPadding().padding(horizontal = 8.dp, vertical = 4.dp)
            .testTag("chat-top-bar"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        ChatCircleButton(Icons.Rounded.Menu, tr(lang, "app.nav.menu"), Modifier.testTag("code-menu"), onClick = onMenu)
        Row(
            Modifier.weight(1f).heightIn(min = 48.dp).floatingPill(RoundedCornerShape(50))
                .clickable(onClickLabel = tr(lang, "app.codi.openProject"), role = Role.Button, onClick = onProject)
                .padding(start = 7.dp, end = 8.dp, top = 4.dp, bottom = 4.dp)
                .testTag("code-project-pill"),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Box(Modifier.size(32.dp).clip(RoundedCornerShape(50)).background(tint.copy(alpha = .14f)), contentAlignment = Alignment.Center) {
                Icon(Icons.Rounded.Code, null, tint = tint, modifier = Modifier.size(18.dp))
            }
            Column(Modifier.weight(1f)) {
                val codeLabel = tr(lang, "app.mode.code")
                val showMode = title != codeLabel
                Text(title, style = CodiBarTitle, color = Ink, maxLines = 1, overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.semantics { heading() }.testTag(GregalTopBarTitle))
                if (showMode || branch.isNotBlank()) Row(Modifier.testTag("top-bar-subtitle"), verticalAlignment = Alignment.CenterVertically) {
                    if (showMode) Text(codeLabel, color = tint, fontFamily = Cala, fontSize = 11.5.sp,
                        lineHeight = 15.sp, fontWeight = FontWeight.Medium, maxLines = 1)
                    if (branch.isNotBlank()) {
                        if (showMode) Text(" · ", color = Muted, fontSize = 11.5.sp, lineHeight = 15.sp,
                            fontFamily = FontFamily.Monospace, maxLines = 1)
                        Text(branch, style = CodiBarSub, color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                }
            }
            Icon(if (projectOpen) Icons.Rounded.KeyboardArrowUp else Icons.Rounded.KeyboardArrowDown, null,
                tint = Faint, modifier = Modifier.size(18.dp))
        }
        ChatCircleButton(Icons.Rounded.Add, tr(lang, "nav.new"), Modifier.testTag("code-new"), onClick = onNew)
        if (onRewind != null || onGithub != null) {
            var more by remember { mutableStateOf(false) }
            Box {
                ChatCircleButton(Icons.Rounded.MoreHoriz, tr(lang, "app.vents.more"), Modifier.testTag("code-more")) { more = true }
                DropdownMenu(expanded = more, onDismissRequest = { more = false }, containerColor = SuperficieOpaca) {
                    if (onRewind != null) DropdownMenuItem(
                        text = {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                Icon(Icons.AutoMirrored.Rounded.Undo, null, tint = Muted, modifier = Modifier.size(20.dp))
                                Text(tr(lang, "rewind.title"), color = Ink, fontSize = GregalSize.body)
                            }
                        },
                        onClick = { more = false; onRewind() },
                        modifier = Modifier.testTag("code-rewind"),
                    )
                    if (onGithub != null) DropdownMenuItem(
                        text = {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                Icon(Icons.Rounded.Code, null, tint = Muted, modifier = Modifier.size(20.dp))
                                Text(tr(lang, "app.nav.github"), color = Ink, fontSize = GregalSize.body)
                            }
                        },
                        onClick = { more = false; onGithub() },
                        modifier = Modifier.testTag("code-github"),
                    )
                }
            }
        }
    }
}

/** Una pastilla del compositor (permís, model): icona, text curt i ⌄, amb un filet. */
@Composable
fun CodiPill(text: String, onClick: () -> Unit, modifier: Modifier = Modifier, icon: ImageVector? = null,
             tint: androidx.compose.ui.graphics.Color = Muted, enabled: Boolean = true, describe: String = text,
             compact: Boolean = false, chevron: Boolean = true, iconOnly: Boolean = false) {
    val shape = RoundedCornerShape(50)
    val box = if (iconOnly) Modifier.size(34.dp) else Modifier.height(34.dp).widthIn(max = 180.dp)
    Row(
        modifier.then(box).clip(shape)
            .background(if (enabled) SuperficieAlta.copy(alpha = .64f) else Color.Transparent, shape)
            .border(1.dp, Line, shape)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .semantics { contentDescription = describe }
            .padding(
                start = if (iconOnly) 0.dp else if (compact) 7.dp else if (icon != null) 9.dp else 12.dp,
                end = if (iconOnly) 0.dp else when { !chevron && compact -> 9.dp; !chevron -> 12.dp; compact -> 3.dp; else -> 6.dp },
            ),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(if (compact) 2.dp else 5.dp, Alignment.CenterHorizontally),
    ) {
        if (iconOnly) {
            Icon(icon ?: Icons.Rounded.KeyboardArrowDown, null, tint = if (enabled) tint else Faint,
                modifier = Modifier.size(17.dp))
        } else {
            if (icon != null) Icon(icon, null, tint = tint, modifier = Modifier.size(15.dp))
            Text(text, style = GregalType.bodySmall.copy(fontWeight = FontWeight.Medium), color = if (enabled) Tinta else Faint,
                maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
            if (chevron) Icon(Icons.Rounded.KeyboardArrowDown, null, tint = Faint, modifier = Modifier.size(16.dp))
        }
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

/** El permís amb una paraula per quan el compositor va just d'amplada. */
internal fun permTinyLabel(lang: String, mode: String, access: String): String =
    tr(lang, "app.perm.tiny." + permSelected(mode, access))
