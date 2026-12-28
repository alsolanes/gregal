package xyz.solanes.gregal

import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.ui.text.input.TextFieldValue

/** A draft belongs to a single thread on a single connection. This store
 * lives in the ViewModel, is replaced on logout, and is never sent as chat history. */
internal class ThreadDrafts {
    val instance = java.util.UUID.randomUUID().toString()
    val files = WindAttachments()
    val uploadGate = kotlinx.coroutines.sync.Mutex()
    val home = androidx.compose.runtime.mutableStateOf("")
    val homeRecipient = androidx.compose.runtime.mutableStateOf<HomeRecipient?>(null)
    val cap = androidx.compose.runtime.mutableStateOf("")
    data class Recovery(val recipient: HomeRecipient, val name: String, val text: String)
    private val recoveries = androidx.compose.runtime.mutableStateListOf<Recovery>()
    fun availableRecovery(): Recovery? = recoveries.firstOrNull()?.takeIf {
        home.value.isBlank() && files.forDraft("" to "home").isEmpty()
    }
    fun restoreHome(recipient: HomeRecipient, name: String, failed: String) {
        val lost = Recovery(recipient, name, failed)
        recoveries.add(lost)
        if (homeRecipient.value == recipient && availableRecovery() === lost) recoverHome(lost)
    }
    fun recoverHome(item: Recovery) {
        if (availableRecovery() !== item) return
        recoveries.removeAt(0)
        homeRecipient.value = item.recipient
        home.value = item.text
    }

    data class Draft(val wind: String, val thread: String, val field: TextFieldValue, val at: Long)
    private val values = mutableStateMapOf<Pair<String, String>, Draft>()
    // A one-shot request from Skills can reach an already mounted editor.
    // Scope it like a draft so it can never cross a thread or an account.
    private val skills = mutableStateMapOf<Pair<String, String>, String>()
    fun prepareSkill(wind: String, thread: String, name: String) { skills[wind to thread] = name }
    fun pendingSkill(wind: String, thread: String) = skills[wind to thread]
    fun takeSkill(wind: String, thread: String, lang: String, text: String): TextFieldValue? {
        val name = skills.remove(wind to thread) ?: return null
        val draft = skillStarter(lang, name, text)
        if (draft == text) return null
        return TextFieldValue(draft, androidx.compose.ui.text.TextRange(draft.length))
    }
    // Unlike a queued follow-up, a redirect only applies to the turn that
    // was live at the time. Rejected redirects belong to the same draft,
    // even if the user has left the editor before the response arrives.
    data class Redirect(val key: Pair<String, String>, val text: String, val missed: Boolean = false, val at: Long = System.currentTimeMillis()) {
        fun prependTo(value: TextFieldValue): TextFieldValue {
            val combined = if (value.text.isEmpty()) text else text + "\n" + value.text
            return TextFieldValue(combined, androidx.compose.ui.text.TextRange(combined.length))
        }
    }
    private val redirects = mutableStateMapOf<Pair<String, String>, Redirect>()
    fun redirect(wind: String, thread: String) = redirects[wind to thread]
    fun beginRedirect(wind: String, thread: String, text: String): Redirect? {
        val key = wind to thread
        if (key in redirects) return null
        return Redirect(key, text).also { redirects[key] = it }
    }
    fun finishRedirect(request: Redirect, rejected: Boolean) {
        if (redirects[request.key] !== request) return
        if (rejected) redirects[request.key] = request.copy(missed = true)
        else redirects.remove(request.key)
    }
    fun restoreRedirect(request: Redirect, value: TextFieldValue): TextFieldValue {
        if (!request.missed || redirects[request.key] !== request) return value
        redirects.remove(request.key)
        return request.prependTo(value)
    }

    fun snapshot(): List<Draft> {
        val drafts = values.filterKeys { it.first.isNotEmpty() }.toMutableMap()
        for ((key, r) in redirects) if (r.missed) {
            drafts[key] = Draft(key.first, key.second, r.prependTo(drafts[key]?.field ?: TextFieldValue("")), r.at)
        }
        val attachments = files.threads().filterNot { it.key in drafts }.map {
            Draft(it.key.first, it.key.second, TextFieldValue(""), it.at)
        }
        return drafts.values + attachments
    }
    fun read(wind: String, thread: String) = values[wind to thread]?.field
    fun remove(wind: String, thread: String) {
        values.remove(wind to thread)
        skills.remove(wind to thread)
        redirects.remove(wind to thread)
        files.clear(wind to thread)
    }

    fun save(wind: String, thread: String, value: TextFieldValue, now: Long = System.currentTimeMillis()) {
        val key = wind to thread
        if (value.text.isBlank()) { values.remove(key); return }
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
        val preview = if (d.field.text.isEmpty()) { if (lang == "en") "Attachment" else "Fitxer adjunt" } else topicTitle(d.field.text.take(280))
        val label = (if (lang == "en") "Draft" else "Esborrany") + " · " + preview
        val history = if (live) null else old?.history ?: WindThread(w.id, d.thread, title)
        byKey[key] = VentsInboxRow(key, title, label, listOf(w), maxOf(old?.timestamp ?: 0L, d.at),
            hasMessages = true, history = history, draft = true)
    }
    return byKey.values.sortedWith(compareByDescending<VentsInboxRow> { it.hasMessages }.thenByDescending { it.timestamp })
}
