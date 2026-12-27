package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp

/**
 * Les converses de Codi a la llista de Xats, al costat de les dels vents:
 * abans vivien en un altre mode, amb un altre calaix i una altra llista. Cada
 * fila diu en quina carpeta treballa, perquè és el que les distingeix.
 */
internal data class CodeInboxRow(val name: String, val title: String, val folder: String, val msgs: Int, val timestamp: Long, val current: Boolean)

/** L'últim tros d'una ruta («/home/a/gregal/» → «gregal»), o buit. Pura. */
internal fun folderName(path: String): String =
    path.trim().trimEnd('/', '\\').substringAfterLast('/').substringAfterLast('\\')

/** «2026-12-06T10:24:00Z» (o amb zona) en mil·lisegons; 0 si no se sap llegir. Pura. */
internal fun sessionMillis(at: String): Long =
    runCatching { java.time.OffsetDateTime.parse(at).toInstant().toEpochMilli() }.getOrNull()
        ?: runCatching { java.time.Instant.parse(at).toEpochMilli() }.getOrNull() ?: 0L

/**
 * Les converses de l'agent (no les dels vents, que ja hi són), sense les
 * subsessions ni les de carpetes esborrades, en l'ordre del servidor (la més
 * nova primer). [query] cerca pel títol, el nom o la carpeta. Pura.
 */
internal fun codeInbox(sessions: List<SessionInfo>, query: String = ""): List<CodeInboxRow> =
    sessions.asSequence()
        .filter { !it.missing && it.parent.isBlank() && it.look().kind == ConvKind.AGENT && it.msgs > 0 }
        .filter { matchesSession(it, query) }
        .map { CodeInboxRow(it.name, it.displayTitle(), folderName(projectOf(it)), it.msgs, sessionMillis(it.at), it.current) }
        .toList()

/** La secció «Codi» de Xats; [max] files i «Totes» porta a l'arbre per projectes. */
internal fun LazyListScope.codeChatRows(rows: List<CodeInboxRow>, lang: String, max: Int, onOpen: (String) -> Unit, onAll: () -> Unit,
    /** Converses de Codi amb un torn en marxa (GET /api/winds/working → code). */
    working: Set<String> = emptySet(), unread: Map<String, Int> = emptyMap()) {
    if (rows.isEmpty()) return
    val en = lang == "en"
    item(key = "code-hdr") { InboxHeader(tr(lang, "app.nav.sectionCode"), count = rows.size, lang = lang) }
    // One with something new is never left behind «more».
    items(rows.sortedByDescending { "code:" + it.name in unread }.take(max), key = { "code:" + it.name }) { r ->
        val where = if (r.folder.isNotBlank()) (if (en) "in " else "a ") + r.folder else ""
        // Una conversa de codi no és cap vent: el símbol de codi en un cercle
        // neutre, no un vent genèric sense cara que semblava trencat.
        ConversationRow(r.title, where, Sea, WindStyle(), timestamp = r.timestamp, onClick = { onOpen(r.name) }, lang = lang,
            busy = r.name in working, unreadCount = unread["code:" + r.name] ?: 0, avatar = { CodeChatAvatar() })
    }
    if (rows.size > max) item(key = "code-all") {
        ConversationRow(if (en) "All code conversations" else "Totes les converses de codi",
            (rows.size - max).toString() + (if (en) " more" else " més"), Muted, WindStyle(), onClick = onAll, lang = lang,
            avatar = { CodeChatAvatar() })
    }
}

/** L'avatar d'una conversa de codi a la llista de Xats: `</>` en un cercle neutre, de la mida d'una cara (44 dp). */
@Composable
internal fun CodeChatAvatar(size: Int = 30) {
    Box(
        Modifier.size(size.dp).clip(CircleShape).background(SuperficieAlta).testTag("code-chat-avatar"),
        contentAlignment = Alignment.Center,
    ) {
        Icon(Icons.Rounded.Code, null, tint = Tinta, modifier = Modifier.size((size / 2).dp))
    }
}

/** «Conversa de codi» al menú «+» i al filtre buit. */
/** Programar ara és un xat amb un vent a una carpeta (GregalViewModel.codeInVents). */
internal fun codeNewLabel(lang: String): String = if (lang == "en") "Code in a folder" else "Programar en una carpeta"
