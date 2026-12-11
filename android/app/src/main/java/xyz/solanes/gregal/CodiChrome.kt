package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ErrorOutline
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
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp

/**
 * Un error del torn en dues parts: un títol curt que es llegeix i, plegat, el
 * text cru (per copiar-lo o entendre'l). [friendlyError] ja hi posa la pista a
 * la primera línia quan la coneix; si no, el títol és genèric i tot va als detalls.
 */
internal fun splitError(text: String, lang: String): Pair<String, String> {
    val t = text.trim()
    val first = t.substringBefore('\n').trim()
    val rest = t.substringAfter('\n', "").trim()
    if (rest.isNotEmpty()) return first to rest
    val raw = first.length > 110 || Regex("(?i)^(error|agent|http|post|get|dial|exit)\\b|:\\s").containsMatchIn(first)
    return if (raw) tr(lang, "app.chat.errorTitle") to first else first to ""
}

@Composable
internal fun CodiErrorCard(text: String, lang: String) {
    val (title, detail) = remember(text, lang) { splitError(text, lang) }
    var open by remember(text) { mutableStateOf(false) }
    val red = Red
    Row(
        Modifier.fillMaxWidth().padding(vertical = 6.dp).clip(RoundedCornerShape(12.dp))
            .background(red.copy(alpha = 0.07f)).border(1.dp, red.copy(alpha = 0.28f), RoundedCornerShape(12.dp))
            .padding(horizontal = 14.dp, vertical = 10.dp).testTag("chat-error"),
        verticalAlignment = Alignment.Top,
    ) {
        Icon(Icons.Rounded.ErrorOutline, null, tint = red, modifier = Modifier.padding(top = 1.dp).size(18.dp))
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(title, style = GregalType.body, color = Ink, fontWeight = FontWeight.Medium)
            if (detail.isNotEmpty()) {
                Text(tr(lang, if (open) "app.chat.errorHide" else "app.chat.errorShow"), style = GregalType.caption, color = Faint,
                    modifier = Modifier.clip(RoundedCornerShape(6.dp)).clickable { open = !open }.padding(vertical = 2.dp))
                if (open) SelectionContainer {
                    Text(detail, style = GregalType.caption, color = Muted, fontFamily = FontFamily.Monospace,
                        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp)).background(Hover).padding(8.dp))
                }
            }
        }
    }
}

/** El dia, petit i gris al mig del fil: sense pastilla ni filets. */
@Composable
internal fun CodiDayDivider(label: String) {
    Text(label, style = GregalType.caption, color = Faint, textAlign = TextAlign.Center,
        modifier = Modifier.fillMaxWidth().padding(vertical = 10.dp))
}

/** Un avís sobre el compositor (la feina va a la cua, una altra sessió treballa): una línia gris. */
@Composable
internal fun CodiNotice(text: String) {
    Text(text, style = GregalType.caption, color = Muted, textAlign = TextAlign.Center,
        modifier = Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 4.dp))
}
