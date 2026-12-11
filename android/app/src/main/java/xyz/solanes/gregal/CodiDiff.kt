package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** Una línia del diff d'una edició: afegida (+), treta (−), context ( ) o un salt (…). */
data class DiffLine(val kind: Char, val num: Int?, val text: String)

private val DIFF_FENCE = Regex("```diff\\r?\\n([\\s\\S]*?)\\r?\\n?```")
private val DIFF_ROW = Regex("^([+\\- ])(\\d+)\\|(.*)$")

/**
 * El diff que torna una edició (`edit`, `patch`, `write` de tools/seguiment.go):
 * un bloc ```diff amb una línia per canvi, «+12|text», «-12|text», « 12|text»
 * i «…» entre trossos. Null si la sortida no en porta (un error, una versió
 * antiga del servidor): llavors es mostra la sortida tal qual.
 */
fun parseToolDiff(output: String): List<DiffLine>? {
    val body = DIFF_FENCE.find(output)?.groupValues?.get(1) ?: return null
    val out = body.split('\n').map { it.trimEnd('\r') }.filter { it.isNotEmpty() }.map { l ->
        DIFF_ROW.find(l)?.let { m -> DiffLine(m.groupValues[1][0], m.groupValues[2].toInt(), m.groupValues[3]) }
            ?: DiffLine('…', null, l.removePrefix("…").trim().removeSurrounding("(", ")"))
    }
    return out.takeIf { rows -> rows.any { it.kind == '+' || it.kind == '-' } }
}

private val DiffText = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 12.sp, lineHeight = 19.sp)

/** El diff amb números de línia i fons verd i vermell, desplaçable en horitzontal. */
@Composable
internal fun CodiDiff(lines: List<DiffLine>, framed: Boolean = true) {
    val pal = LocalPal.current
    val numWidth = remember(lines) { ((lines.maxOfOrNull { it.num ?: 0 } ?: 0).toString().length * 8 + 14).dp }
    // Dins de la targeta dels fitxers, a tota l'amplada i sense una altra vora.
    val frame = if (framed) Modifier.padding(top = 4.dp, bottom = 6.dp).clip(RoundedCornerShape(8.dp))
        .border(1.dp, pal.line, RoundedCornerShape(8.dp)) else Modifier
    Column(Modifier.fillMaxWidth().then(frame).background(pal.codiFons).testTag("tool-diff")) {
        Column(Modifier.heightIn(max = 420.dp).verticalScroll(rememberScrollState())
            .horizontalScroll(rememberScrollState()).padding(vertical = 6.dp)) {
            lines.forEach { l ->
                val (bg, ink) = when (l.kind) {
                    '+' -> pal.diffAdd to pal.diffAddInk
                    '-' -> pal.diffDel to pal.diffDelInk
                    '…' -> pal.hover to pal.faint
                    else -> Color.Transparent to pal.faint
                }
                Row(Modifier.widthIn(min = 360.dp).background(bg)) {
                    Text(l.num?.toString().orEmpty(), style = DiffText, color = ink.copy(alpha = 0.8f), textAlign = TextAlign.End,
                        modifier = Modifier.width(numWidth).padding(end = 8.dp))
                    Text(if (l.kind == '…') "" else l.kind.toString(), style = DiffText, color = ink, modifier = Modifier.width(14.dp))
                    Text(if (l.kind == '…') l.text.ifEmpty { "⋯" } else l.text, style = DiffText,
                        color = if (l.kind == ' ' || l.kind == '…') pal.muted else pal.text, softWrap = false,
                        modifier = Modifier.padding(end = 14.dp))
                }
            }
        }
    }
}
