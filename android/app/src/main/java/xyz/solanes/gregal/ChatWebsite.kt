package xyz.solanes.gregal

import java.net.URI
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

/** Only a named site's root on this Gregal server can request an owner's ticket.
 * The message and the clipboard keep the original, ticket-free link. */
internal data class ChatWebsite private constructor(val name: String, val path: String, val preview: Boolean) {
    companion object {
        private val root = Regex("""/(wp|w|share)/([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)/?""")
        private val legacy = Regex("[0-9a-f]{40}")
        private val ticket = Regex("gregal_ticket=[0-9a-f]{40}")

        private fun trusted(href: String, bases: Array<out String>): URI? {
            val uri = runCatching { URI(href) }.getOrNull() ?: return null
            if (uri.rawUserInfo != null || uri.rawFragment != null || href.startsWith("//")) return null
            if (href.startsWith("/")) return uri
            if (uri.scheme?.lowercase() !in setOf("http", "https") || uri.host.isNullOrBlank()) return null
            return uri.takeIf { bases.any { base -> FileLinks.sameServer(href, base) } }
        }

        fun from(href: String, vararg bases: String): ChatWebsite? {
            val uri = trusted(href, bases) ?: return null
            if (uri.rawQuery != null) return null
            val (kind, name) = root.matchEntire(uri.rawPath ?: return null)?.destructured ?: return null
            if (legacy.matches(name) || name.startsWith("xn--")) return null
            return ChatWebsite(name, "/$kind/$name/", kind == "wp")
        }
    }

    fun target(reply: String, base: String): String? {
        val uri = trusted(reply, arrayOf(base)) ?: return null
        if (uri.rawPath != path) return null
        val query = uri.rawQuery
        if (query != null && !ticket.matches(query) || preview && query == null) return null
        return base.trimEnd('/') + path + (query?.let { "?$it" } ?: "")
    }

    fun open(api: GregalApi): String? {
        val body = JSONObject().put("preview", preview).put("chat_path", path)
        return target(api.post("/api/webs/$name/open", body).optString("url"), api.base)
    }
}

internal fun GregalViewModel.openChatWebsite(scope: CoroutineScope, href: String, open: (String) -> Unit): Boolean {
    val source = conn.value
    val api = source.api()
    val site = ChatWebsite.from(href, api.base, baseUrlOf(source.host, source.port)) ?: return false
    scope.launch {
        val target = try {
            withContext(Dispatchers.IO) { site.open(api.forProbe()) }
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            null
        }
        if (conn.value != source) return@launch
        // A public site can belong to another account. A draft can never be opened anonymously.
        val url = target ?: if (!site.preview) api.base.trimEnd('/') + site.path else null
        if (url == null || runCatching { open(url) }.isFailure) notify(appText("app.chat.openSiteError"))
    }
    return true
}
