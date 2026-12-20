package xyz.solanes.gregal

import android.content.Context
import java.io.File

/** One short-lived page per thread, shared by the push service and a cold start. */
internal object NoticePage {
    private const val TTL = 15 * 60_000L
    private const val MAX_BYTES = 1024 * 1024

    private fun file(dir: File, origin: String, session: String): File {
        val digest = java.security.MessageDigest.getInstance("SHA-256")
            .digest("$origin/$session".toByteArray()).joinToString("") { "%02x".format(it) }
        return File(dir, digest)
    }

    fun prefetch(ctx: Context, origin: String, n: WindNovetat) {
        if (n.session.isBlank() || n.messageId.isBlank() || !n.wind.matches(Regex("[a-zA-Z0-9_-]+"))) return
        val session = noticeSession(n.wind, n.session, emptyList()) ?: return
        val prefs = Prefs(ctx)
        val conn = NotificationOrigins.resolve(prefs, origin) ?: return
        if (conn.local || conn.notificationOrigin().id != origin) return
        val raw = conn.api().noticePage(n.wind, session) ?: return
        if (NotificationOrigins.remote(prefs)?.id == origin)
            save(ctx.cacheDir, origin, session, n.messageId, raw)
    }

    @Synchronized fun save(root: File, origin: String, session: String, id: String, raw: String) {
        if (raw.toByteArray().size > MAX_BYTES || decode(raw, session, id) == null) return
        val dir = File(root, "notice-pages").apply { mkdirs() }
        file(dir, origin, session).writeText(raw)
        val now = System.currentTimeMillis()
        dir.listFiles()?.sortedByDescending { it.lastModified() }?.forEachIndexed { index, f ->
            if (index >= 8 || now - f.lastModified() > TTL) f.delete()
        }
    }

    private fun decode(raw: String, session: String, id: String): List<GregalViewModel.PetMsg>? {
        val page = GregalJson.decodeFromString<HistoryDto>(raw)
        if (session.isBlank() || page.session != session || page.busy || id.isBlank()) return null
        return page.messages().takeIf { messages -> messages.any { it.id == id } }
    }

    // An open thread can already have older pages or a local reply in progress.
    // Only extend it across a common, stable last message. Never roll it back.
    fun preview(previous: List<GregalViewModel.PetMsg>, page: List<GregalViewModel.PetMsg>, id: String): List<GregalViewModel.PetMsg>? {
        if (previous.isEmpty()) return page
        if (previous.any { it.id == id || it.streaming || it.kind == "queued" }) return null
        val last = previous.last().id.takeIf { it.isNotBlank() } ?: return null
        val anchor = page.indexOfLast { it.id == last }
        if (anchor < 0 || page.indexOfFirst { it.id == id } <= anchor) return null
        return previous + page.drop(anchor + 1)
    }

    @Synchronized fun read(root: File, origin: String, session: String, id: String) = runCatching {
        val f = file(File(root, "notice-pages"), origin, session)
        if (System.currentTimeMillis() - f.lastModified() in 0..TTL && f.length() <= MAX_BYTES)
            decode(f.readText(), session, id) else null
    }.getOrNull()
}
