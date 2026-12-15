package xyz.solanes.gregal

import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.ui.text.input.TextFieldValue

/** A draft belongs to a single thread on a single connection. This store
 * lives in the ViewModel, is replaced on logout, and is never sent as chat history. */
internal class ThreadDrafts {
    data class Draft(val wind: String, val thread: String, val field: TextFieldValue, val at: Long)
    private val values = mutableStateMapOf<Pair<String, String>, Draft>()
    fun snapshot() = values.values.toList()
    fun read(wind: String, thread: String) = values[wind to thread]?.field
    fun remove(wind: String, thread: String) { values.remove(wind to thread) }

    fun save(wind: String, thread: String, value: TextFieldValue, now: Long = System.currentTimeMillis()) {
        val key = wind to thread
        if (value.text.isBlank()) return remove(wind, thread)
        // The IME composition is invalid after the editor leaves the screen.
        val existing = values[key]
        val edited = existing?.takeIf { it.field.text == value.text }?.at ?: now
        values[key] = Draft(wind, thread, value.copy(composition = null), edited)
    }
}

/** Empty threads have no server-side inbox item. Make them reachable without
 * creating a second item for drafts on existing threads. */
internal fun withThreadDrafts(
    rows: List<VentsInboxRow>, drafts: List<ThreadDrafts.Draft>, winds: List<Wind>,
    lang: String, current: (String) -> String,
): List<VentsInboxRow> {
    if (drafts.isEmpty()) return rows
    val byKey = rows.associateByTo(linkedMapOf()) { it.key }
    val members = winds.associateBy { it.id }
    for (d in drafts) {
        val w = members[d.wind] ?: continue
        val live = current(d.wind) == d.thread
        val key = if (live) "wind:${w.id}" else topicKey(w.id, d.thread)
        val old = byKey[key]
        val title = old?.takeIf { it.hasMessages && it.title != w.name }?.title ?: w.name
        val preview = topicTitle(d.field.text.take(280))
        val label = (if (lang == "en") "Draft" else "Esborrany") + " · " + preview
        val history = if (live) null else old?.history ?: WindThread(w.id, d.thread, title)
        byKey[key] = VentsInboxRow(key, title, label, listOf(w), maxOf(old?.timestamp ?: 0L, d.at),
            hasMessages = true, history = history, draft = true)
    }
    return byKey.values.sortedWith(compareByDescending<VentsInboxRow> { it.hasMessages }.thenByDescending { it.timestamp })
}
