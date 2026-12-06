package xyz.solanes.gregal

import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items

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
internal fun LazyListScope.codeChatRows(rows: List<CodeInboxRow>, lang: String, max: Int, onOpen: (String) -> Unit, onAll: () -> Unit) {
    if (rows.isEmpty()) return
    val en = lang == "en"
    item(key = "code-hdr") { InboxHeader(tr(lang, "app.nav.sectionCode"), count = rows.size, lang = lang) }
    items(rows.take(max), key = { "code:" + it.name }) { r ->
        val where = if (r.folder.isNotBlank()) (if (en) "in " else "a ") + r.folder else ""
        ConversationRow(r.title, where, Sea, WindStyle(), timestamp = r.timestamp, onClick = { onOpen(r.name) }, lang = lang)
    }
    if (rows.size > max) item(key = "code-all") {
        ConversationRow(if (en) "All code conversations" else "Totes les converses de codi",
            (rows.size - max).toString() + (if (en) " more" else " més"), Muted, WindStyle(), onClick = onAll, lang = lang)
    }
}

/** «Conversa de codi» al menú «+» i al filtre buit. */
internal fun codeNewLabel(lang: String): String = if (lang == "en") "Code conversation" else "Conversa de codi"
