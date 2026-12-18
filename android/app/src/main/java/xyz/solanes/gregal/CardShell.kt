package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.CompareArrows
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.Event
import androidx.compose.material.icons.rounded.Insights
import androidx.compose.material.icons.rounded.MailOutline
import androidx.compose.material.icons.rounded.Restaurant
import androidx.compose.material.icons.rounded.Share
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

/**
 * Una sola forma per a totes les targetes del xat: el mateix marc (radi del
 * tema, vora fina, mateix marge) i, a dalt, de quin tipus és amb una icona i
 * les accions a la dreta. Abans cada targeta tenia el seu radi (12 a 20), el seu
 * títol (15 a 20 sp) i només algunes deien què eren.
 */
internal enum class CardKind(val key: String, val icon: ImageVector) {
    Recipe("app.card.kind.recipe", Icons.Rounded.Restaurant),
    Plan("app.card.kind.plan", Icons.Rounded.Event),
    Compare("app.card.kind.compare", Icons.AutoMirrored.Rounded.CompareArrows),
    Facts("app.card.kind.facts", Icons.Rounded.Insights),
    Mail("app.card.kind.mail", Icons.Rounded.MailOutline),
    Message("app.card.kind.message", Icons.Rounded.ChatBubbleOutline),
}

@Composable
internal fun CardHeader(kind: CardKind, lang: String, actions: @Composable RowScope.() -> Unit = {}) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Box(Modifier.size(28.dp).clip(GregalShape.small).background(Sea.copy(alpha = .14f)), contentAlignment = Alignment.Center) {
            Icon(kind.icon, null, tint = Sea, modifier = Modifier.size(16.dp))
        }
        Spacer(Modifier.width(10.dp))
        Text(tr(lang, kind.key), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
        actions()
    }
}

@Composable
internal fun CardShell(tag: String, kind: CardKind?, lang: String, actions: @Composable RowScope.() -> Unit = {},
    top: @Composable () -> Unit = {}, content: @Composable ColumnScope.() -> Unit) {
    val shape = GregalShape.large
    Column(Modifier.fillMaxWidth().padding(vertical = 6.dp).clip(shape).background(Superficie).border(1.dp, Line, shape).testTag(tag)) {
        if (kind != null) Box(Modifier.padding(start = 14.dp, end = 6.dp, top = 10.dp, bottom = 2.dp)) { CardHeader(kind, lang, actions) }
        top()
        Column(Modifier.padding(horizontal = 16.dp, vertical = 14.dp), verticalArrangement = Arrangement.spacedBy(10.dp), content = content)
    }
}

/** Un esborrany partit: les línies de capçalera (Per a, Assumpte…) i el text. */
internal data class DraftParts(val fields: List<Pair<String, String>>, val body: String, val mail: Boolean)

private val draftField = Regex("^\\**\\s*(Per a|Para|To|A|Cc|CC|Assumpte|Asunto|Subject|Tema)\\s*\\**\\s*:\\s*\\**\\s*(.+?)\\s*\\**$")
private val mailFields = setOf("per a", "para", "to", "assumpte", "asunto", "subject", "cc")
private val greeting = Regex("^(Hola|Bon dia|Bona tarda|Benvolgu|Estimad|Dear|Hi|Hello|Buenos días|Querid)", RegexOption.IGNORE_CASE)

internal fun draftParts(text: String): DraftParts {
    val lines = text.trim().lines()
    val fields = mutableListOf<Pair<String, String>>()
    var i = 0
    while (i < lines.size) {
        val m = draftField.matchEntire(lines[i].trim()) ?: break
        fields += m.groupValues[1] to m.groupValues[2]
        i++
    }
    val body = lines.drop(i).joinToString("\n").trim()
    val mail = fields.any { it.first.lowercase() in mailFields } || greeting.containsMatchIn(body)
    return DraftParts(fields, body, mail)
}

/**
 * L'esborrany d'un correu o d'un missatge (kind «draft»): una targeta amb les
 * dades de capçalera a part i Copia i Comparteix a dalt. Abans sortia com una
 * resposta qualsevol i calia triar el text a mà.
 */
@Composable
internal fun DraftCard(text: String, lang: String, onCopy: (() -> Unit)?, onShare: (() -> Unit)?) {
    val parts = remember(text) { draftParts(text) }
    val actions: @Composable RowScope.() -> Unit = {
        if (onCopy != null) IconButton(onClick = onCopy, modifier = Modifier.size(36.dp).testTag("draft-copy")) {
            Icon(Icons.Rounded.ContentCopy, tr(lang, "app.vents.copy"), tint = Muted, modifier = Modifier.size(18.dp))
        }
        if (onShare != null) IconButton(onClick = onShare, modifier = Modifier.size(36.dp).testTag("draft-share")) {
            Icon(Icons.Rounded.Share, tr(lang, "app.vents.share"), tint = Muted, modifier = Modifier.size(18.dp))
        }
    }
    CardShell("draft-card", if (parts.mail) CardKind.Mail else CardKind.Message, lang, actions, top = {
        if (parts.fields.isNotEmpty()) Column(Modifier.padding(horizontal = 16.dp)) {
            for ((label, value) in parts.fields) {
                Row(Modifier.fillMaxWidth().padding(vertical = 8.dp)) {
                    Text("$label: ", color = Muted, fontSize = GregalSize.small)
                    Text(value, color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.Medium)
                }
                HorizontalDivider(color = Line)
            }
        }
    }) {
        SelectionContainer { Text(parts.body, style = GregalType.chatBody, color = Tinta) }
    }
}
