package xyz.solanes.gregal

import android.app.Notification
import android.content.Context

/**
 * Les feines llargues amb l'app tancada: encarregues una feina a un vent,
 * marxes, i el mòbil t'avisa quan acaba o quan et necessita (un permís, una
 * pregunta). Les feines de la colla ja ho diuen com a novetat del servidor;
 * les d'un vent sol (/api/winds/tasks) i els permisos pendents
 * (/api/winds/pending) no, i abans només se'n sabia res amb l'app oberta.
 *
 * El vigilant (WindWatch.kt) ho mira a cada passada: es desa quines feines
 * anaven en marxa i quins permisos ja han sonat, per servidor.
 */
object TaskWatchLogic {
    fun running(tasks: List<WindTask>): Set<String> = tasks.filter { it.running }.map { it.id }.toSet()

    /** Les que anaven en marxa a la passada anterior i ja no. Pura. */
    fun ended(before: Set<String>, tasks: List<WindTask>): List<WindTask> = tasks.filter { it.id in before && !it.running }

    /** Els permisos o preguntes que encara no han sonat. Pura. */
    fun newAsks(seen: Set<String>, asks: List<GregalApi.WindAsk>): List<GregalApi.WindAsk> = asks.filter { it.key !in seen }

    /** On porta l'avís: el fil de la feina si en té, si no la Feina. Pura. */
    fun targetOf(t: WindTask): String = when {
        t.thread.isBlank() -> "screen:feina"
        t.thread.startsWith("wind:") || t.thread.startsWith("rot:") -> t.thread
        else -> "rot:${t.thread}"
    }

    fun noticeKey(t: WindTask) = when (t.displayStatus) {
        "done" -> "app.feines.finished"
        "cancelled" -> "app.feines.stoppedNotice"
        "blocked", "budget", "stuck" -> "app.feines.pausedNotice"
        "interrupted" -> "app.feines.interruptedNotice"
        else -> "app.feines.failedNotice"
    }

    fun sentence(lang: String, t: WindTask): String = tr(lang, noticeKey(t), oneLine(t.task, 60))
}

object TaskWatch {
    private const val PREFS = "gregal_task_watch"
    private fun prefs(ctx: Context) = ctx.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

    /**
     * Una passada amb les feines del servidor [origin]. Amb l'app a primer
     * pla no sona (la Feina ja ho diu), però el que es desa avança igual.
     */
    fun tasks(ctx: Context, origin: String, tasks: List<WindTask>, notify: Boolean) {
        val key = "running_$origin"
        val before = prefs(ctx).getStringSet(key, emptySet()).orEmpty()
        prefs(ctx).edit().putStringSet(key, TaskWatchLogic.running(tasks)).apply()
        if (!notify || !WindNotifications.canNotify(ctx)) return
        val lang = Prefs(ctx).idioma
        for (t in TaskWatchLogic.ended(before, tasks)) {
            // The chat notice owns the exact destination, preload and quiet
            // preference. A generic task alert would overwrite its PendingIntent.
            if (t.id.startsWith("enc-") && t.session.isNotBlank() && (t.messageId.isNotBlank() || t.status == "done")) continue
            WindNotifications.ensureChannel(ctx)
            val target = TaskWatchLogic.targetOf(t)
            val body = t.result.ifBlank { t.detail }.trim()
            val b = Notification.Builder(ctx, WindNotifications.CHANNEL_ID)
                .setSmallIcon(R.drawable.ic_stat_gregal)
                .setContentTitle(TaskWatchLogic.sentence(lang, t))
                .setContentText(body.lineSequence().firstOrNull().orEmpty())
                .setStyle(Notification.BigTextStyle().bigText(body.take(600)))
                .setContentIntent(NotificationNavigation.pending(ctx, origin, target, t.messageId, t.session))
                .setAutoCancel(true)
                .setVisibility(Notification.VISIBILITY_PRIVATE)
                .setPublicVersion(Notification.Builder(ctx, WindNotifications.CHANNEL_ID)
                    .setSmallIcon(R.drawable.ic_stat_gregal).setContentTitle("Gregal").build())
            try { NotificationNavigation.post(ctx, origin, target, b, t.session) } catch (_: Exception) {}
        }
    }

    /** Una sola conversa pendent hi porta directament. Feina reuneix les de diversos fils. */
    fun asks(ctx: Context, origin: String, asks: List<GregalApi.WindAsk>, notify: Boolean) {
        val key = "asks_$origin"
        val seen = prefs(ctx).getStringSet(key, emptySet()).orEmpty()
        prefs(ctx).edit().putStringSet(key, asks.map { it.key }.toSet()).apply()
        // Resolts en un altre lloc: fora l'avís.
        if (asks.isEmpty() && seen.isNotEmpty()) GregalNotifications.needsYouDone(ctx, origin)
        if (notify && TaskWatchLogic.newAsks(seen, asks).isNotEmpty()) {
            val dest = asks.map { it.wind to it.thread }.distinct().singleOrNull()
            if (dest != null && dest.first.isNotBlank() && dest.second.startsWith("company-")) {
                GregalNotifications.needsYou(ctx, origin, "wind:${dest.first}", session = dest.second)
            } else GregalNotifications.needsYou(ctx, origin, "screen:feina")
        }
    }
}
