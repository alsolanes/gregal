package xyz.solanes.gregal

import android.content.Context
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import java.io.File
import java.nio.file.Files
import java.nio.file.StandardCopyOption

/** One short-lived page per thread, shared by the push service and a cold start. */
internal object NoticePage {
    private const val TTL = 15 * 60_000L
    private const val MAX_BYTES = 1024 * 1024

    private fun file(dir: File, origin: String, session: String): File {
        val digest = java.security.MessageDigest.getInstance("SHA-256")
            .digest("$origin/$session".toByteArray()).joinToString("") { "%02x".format(it) }
        return File(dir, digest)
    }

    private class Fetch(val id: String, val done: CompletableDeferred<Unit> = CompletableDeferred())
    private val pending = mutableMapOf<Pair<String, String>, Fetch>()

    // A turn finishing while the app is in the background already carries
    // its committed history in the SSE response. Reuse it on the IO worker,
    // before workFinished publishes the local notification. No second GET.
    fun rememberReply(ctx: Context, origin: String, wind: String, requested: String, reply: WindReply) {
        if (AppVisibility.foreground || reply.pending || reply.recent.isEmpty()) return
        val session = reply.confirmedThread(wind, requested) ?: return
        // A cache error must never turn a delivered POST into a failed send.
        runCatching {
            if (NotificationOrigins.remote(Prefs(ctx))?.id != origin) return
            val page = JsonObject(mapOf("session" to JsonPrimitive(session), "history" to JsonArray(reply.recent)))
            save(ctx.cacheDir, origin, session, reply.messageId, page.toString())
        }
    }

    // Both notification paths run on a worker. Register before posting so a
    // fast tap can join this GET. No network request delays the notification.
    fun postAndPrefetch(ctx: Context, origin: String, n: WindNovetat, post: () -> Unit) {
        if (n.session.isBlank() || n.messageId.isBlank() || !n.wind.matches(Regex("[a-zA-Z0-9_-]+")) ||
            noticeSession(n.wind, n.session, emptyList()) == null) return post()
        val key = origin to n.session
        val fetch = Fetch(n.messageId)
        synchronized(this) { pending.put(key, fetch)?.done?.complete(Unit) }
        try {
            post()
            val prefs = Prefs(ctx)
            val conn = NotificationOrigins.resolve(prefs, origin) ?: return
            if (conn.local || conn.notificationOrigin().id != origin) return
            val raw = conn.api().noticePage(n.wind, n.session) ?: return
            synchronized(this) {
                if (pending[key] === fetch && NotificationOrigins.remote(prefs)?.id == origin)
                    save(ctx.cacheDir, origin, n.session, n.messageId, raw)
            }
        } finally {
            synchronized(this) { if (pending[key] === fetch) pending.remove(key) }
            fetch.done.complete(Unit)
        }
    }

    suspend fun forTap(root: File, origin: String, session: String, id: String) = withContext(Dispatchers.IO) {
        val fetch = synchronized(this@NoticePage) { pending[origin to session]?.takeIf { it.id == id } }
        read(root, origin, session, id) ?: fetch?.let {
            withTimeoutOrNull(3_250L) { it.done.await() }
            read(root, origin, session, id)
        }
    }

    @Synchronized fun forget(root: File, origin: String, session: String) {
        pending.remove(origin to session)?.done?.complete(Unit)
        file(File(root, "notice-pages"), origin, session).delete()
    }

    @Synchronized fun save(root: File, origin: String, session: String, id: String, raw: String) {
        if (raw.toByteArray().size > MAX_BYTES || decode(raw, session, id) == null) return
        val dir = File(root, "notice-pages").apply { mkdirs() }
        // A killed worker must not leave the previous page half-written.
        val next = File.createTempFile("page-", ".tmp", dir)
        try {
            next.writeText(raw)
            Files.move(next.toPath(), file(dir, origin, session).toPath(),
                StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING)
        } finally {
            next.delete()
        }
        val now = System.currentTimeMillis()
        dir.listFiles()?.sortedByDescending { it.lastModified() }?.forEachIndexed { index, f ->
            if (index >= 8 || now - f.lastModified() > TTL) f.delete()
        }
    }

    private fun decode(raw: String, session: String, id: String): List<GregalViewModel.PetMsg>? {
        val page = GregalJson.decodeFromString<HistoryDto>(raw)
        if (session.isBlank() || page.session != session || id.isBlank()) return null
        val messages = page.messages()
        val at = messages.indexOfLast { it.id == id }
        if (at < 0) return null
        if (!page.busy) return messages
        // El servidor desa i avisa abans d'alliberar el torn. Una resposta
        // amb id ja és estable. No incloguis la cua provisional del següent.
        val anchor = messages[at]
        if (anchor.from != "pet" || anchor.text.isBlank() || anchor.kind == "progress") return null
        return messages.take(at + 1)
    }

    // An open thread can already have older pages or a local reply in progress.
    // Only extend it across a common, stable last message. Never roll it back.
    fun preview(previous: List<GregalViewModel.PetMsg>, page: List<GregalViewModel.PetMsg>, id: String): List<GregalViewModel.PetMsg>? {
        if (previous.any { it.id == id || it.streaming }) return null
        // Both callers append the current thread's outbox after the merge.
        val stable = previous.filterNot { it.kind == "queued" }
        if (stable.isEmpty()) return page
        val last = stable.last().id.takeIf { it.isNotBlank() } ?: return null
        val anchor = page.indexOfLast { it.id == last }
        if (anchor < 0 || page.indexOfFirst { it.id == id } <= anchor) return null
        return stable + page.drop(anchor + 1)
    }

    @Synchronized fun read(root: File, origin: String, session: String, id: String) = runCatching {
        val f = file(File(root, "notice-pages"), origin, session)
        if (System.currentTimeMillis() - f.lastModified() in 0..TTL && f.length() <= MAX_BYTES)
            decode(f.readText(), session, id) else null
    }.getOrNull()
}
