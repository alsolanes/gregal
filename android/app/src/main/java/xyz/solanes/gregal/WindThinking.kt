package xyz.solanes.gregal

import android.content.Context

/** El fil, no el vent, és el propietari de la preferència. */
internal class WindThinking(context: Context, conn: Conn, wind: String, thread: String) {
    private val prefs = context.getSharedPreferences("wind-thinking", Context.MODE_PRIVATE)
    private val key = java.security.MessageDigest.getInstance("SHA-256")
        .digest("${conn.notificationOrigin().id}:${conn.user.length}:${conn.user}:${wind.length}:$wind:$thread".toByteArray())
        .joinToString("") { "%02x".format(it) }

    fun read() = prefs.getString(key, null) ?: "default"
    fun set(level: String) {
        prefs.edit().apply {
            if (level == "default") remove(key) else putString(key, level)
        }.apply()
    }
}

internal fun GregalViewModel.turnThinking(source: Conn, wind: String, thread: String, model: String): String {
    val ref = model.ifBlank { windsModel.value.ifBlank { workModel.value } }
    val levels = modelMeta.value.windThinking[ref] ?: return ""
    return WindThinking(appContext, source, wind, thread).read().takeIf { it != "default" && it in levels }.orEmpty()
}
