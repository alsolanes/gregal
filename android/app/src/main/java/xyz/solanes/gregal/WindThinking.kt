package xyz.solanes.gregal

import android.content.Context

// The cycle belongs to the account and model. The selected level also belongs to the thread.
internal class WindThinking(context: Context, conn: Conn, wind: String, thread: String, model: String = "") {
    private val prefs = context.getSharedPreferences("wind-thinking", Context.MODE_PRIVATE)
    private val account = "${conn.notificationOrigin().id}:${conn.user.length}:${conn.user}"
    private val legacy = digest("$account:${wind.length}:$wind:$thread")
    private val threadPrefix = "choice:$legacy:"
    private val key = threadPrefix + digest(model)
    private val hiddenKey = "hidden:" + digest("$account:$model")

    private fun digest(value: String) = java.security.MessageDigest.getInstance("SHA-256")
        .digest(value.toByteArray()).joinToString("") { "%02x".format(it) }

    fun read(): String {
        // Keep the previous thread preference for its first model only.
        prefs.getString(legacy, null)?.let {
            prefs.edit().remove(legacy).putString(key, it).apply()
        }
        return prefs.getString(key, null) ?: "default"
    }

    fun set(level: String) {
        prefs.edit().apply {
            remove(legacy)
            if (level == "default") remove(key) else putString(key, level)
        }.apply()
    }

    fun clearThread() {
        prefs.edit().apply {
            remove(legacy)
            prefs.all.keys.filter { it.startsWith(threadPrefix) }.forEach { remove(it) }
        }.apply()
    }

    fun cycle(available: List<String>): List<String> {
        val hidden = prefs.getStringSet(hiddenKey, emptySet()).orEmpty()
        val visible = available.filter { it == "default" || it !in hidden }
        // A server update can remove all previously selected levels.
        return if (visible.size > 1) visible else available
    }

    fun saveCycle(available: List<String>, selected: Set<String>) {
        val hidden = available.filter { it != "default" && it !in selected }.toSet()
        prefs.edit().apply {
            if (hidden.isEmpty()) remove(hiddenKey) else putStringSet(hiddenKey, hidden)
        }.apply()
        if (read() in hidden) set("default")
    }
}

internal fun GregalViewModel.turnThinking(source: Conn, wind: String, thread: String, model: String): String {
    val ref = model.ifBlank { windsModel.value.ifBlank { workModel.value } }
    val levels = modelMeta.value.windThinking[ref] ?: return ""
    val choice = WindThinking(appContext, source, wind, thread, ref)
    return choice.read().takeIf { it != "default" && it in choice.cycle(levels) }.orEmpty()
}
