package xyz.solanes.gregal

import android.app.Notification
import android.app.NotificationManager
import android.content.Context
import android.os.SystemClock
import java.util.UUID
import java.util.concurrent.atomic.AtomicReference
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

internal enum class PushCheck {
    READY, REQUESTING, WAITING, RECEIVED, CHANNEL_BLOCKED, NO_TOKEN, BUSY, FAILED, EXPIRED;

    val running get() = this == REQUESTING || this == WAITING

    fun text(en: Boolean): String = when (this) {
        READY -> if (en) "Send a test notification to this phone only" else "Envia un avís de prova només a aquest mòbil"
        REQUESTING -> if (en) "Contacting the server…" else "Contactant amb el servidor…"
        WAITING -> if (en) "Waiting for this phone to receive the notification…" else "Esperant que l’avís arribi al mòbil…"
        RECEIVED -> if (en) "Test notification received on this phone" else "Avís de prova rebut en aquest mòbil"
        CHANNEL_BLOCKED -> if (en) "Enable the Vents notification channel and try again" else "Activa el canal d’avisos de Vents i torna-ho a provar"
        NO_TOKEN -> if (en) "Check your connection and Google Play services" else "Comprova la connexió i els serveis de Google Play"
        BUSY -> if (en) "Wait 15 seconds before trying again" else "Espera 15 segons abans de repetir la prova"
        FAILED -> if (en) "Could not send the test notification" else "No s’ha pogut enviar l’avís de prova"
        EXPIRED -> if (en) "No notification received in 30 seconds" else "No ha arribat cap avís en 30 segons"
    }
}

// A notification sent by FCM can beat the server's HTTP response. Install
// the challenge before the request, and consume it at most once.
internal class PushChallenge(val origin: String, val id: String, val started: Long) {
    val result = CompletableDeferred<PushCheck>()
    fun matches(source: String, data: Map<String, String>, now: Long) =
        data["k"] == "push_test" && data["id"] == id && source == origin &&
            now - started in 0 until 30_000L && !result.isCompleted
}

internal object PushProbe {
    private val pending = AtomicReference<PushChallenge?>()

    suspend fun run(context: Context, conn: Conn, stage: (PushCheck) -> Unit): PushCheck {
        val ctx = context.applicationContext
        val origin = conn.notificationOrigin().id
        if (conn.local || origin != NotificationOrigins.remote(Prefs(ctx))?.id) return PushCheck.FAILED
        if (!canPost(ctx)) return PushCheck.CHANNEL_BLOCKED
        val token = withContext(Dispatchers.IO) { VentsPush.transport?.token(ctx) }
        if (token.isNullOrBlank()) return PushCheck.NO_TOKEN
        if (origin != NotificationOrigins.remote(Prefs(ctx))?.id) return PushCheck.FAILED
        val probe = PushChallenge(origin, UUID.randomUUID().toString().replace("-", ""), SystemClock.elapsedRealtime())
        if (!pending.compareAndSet(null, probe)) return PushCheck.BUSY
        try {
            val accepted = withContext(Dispatchers.IO) { conn.api().testNotification(token, probe.id) }
            if (!accepted) return PushCheck.FAILED
            stage(PushCheck.WAITING)
            val remaining = 30_000L - (SystemClock.elapsedRealtime() - probe.started)
            return withTimeoutOrNull(remaining.coerceAtLeast(1)) { probe.result.await() } ?: PushCheck.EXPIRED
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (probe.result.isCompleted) return probe.result.await()
            if (e is ApiException && e.message?.startsWith("HTTP 429:") == true) return PushCheck.BUSY
            return PushCheck.FAILED
        } finally {
            pending.compareAndSet(probe, null)
        }
    }

    private fun canPost(ctx: Context): Boolean {
        WindNotifications.ensureChannel(ctx)
        val manager = ctx.getSystemService(NotificationManager::class.java)
        return WindNotifications.canNotify(ctx) && manager.areNotificationsEnabled() &&
            manager.getNotificationChannel(WindNotifications.CHANNEL_ID)?.importance != NotificationManager.IMPORTANCE_NONE
    }

    fun receive(ctx: Context, data: Map<String, String>) {
        val probe = pending.get() ?: return
        val origin = NotificationOrigins.remote(Prefs(ctx))?.id ?: return
        if (!probe.matches(origin, data, SystemClock.elapsedRealtime()) || !pending.compareAndSet(probe, null)) return
        val result = try {
            if (canPost(ctx)) post(ctx) else PushCheck.CHANNEL_BLOCKED
        } catch (_: Exception) { PushCheck.CHANNEL_BLOCKED }
        probe.result.complete(result)
    }

    private fun post(ctx: Context): PushCheck {
        val lang = Prefs(ctx).idioma
        val notice = Notification.Builder(ctx, WindNotifications.CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_stat_gregal)
            .setContentTitle(PushStatusLogic.title(lang))
            .setContentText(PushCheck.RECEIVED.text(lang == "en"))
            .setVisibility(Notification.VISIBILITY_PRIVATE)
            .setTimeoutAfter(30_000)
            .setAutoCancel(true)
            .build()
        ctx.getSystemService(NotificationManager::class.java).notify("gregal-push-test", 1, notice)
        return PushCheck.RECEIVED
    }
}
