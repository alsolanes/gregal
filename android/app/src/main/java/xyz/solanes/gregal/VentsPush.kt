package xyz.solanes.gregal

import android.content.Context
import android.util.Log
import androidx.compose.material.icons.rounded.Notifications
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import kotlinx.coroutines.launch
import org.json.JSONObject

/*
 * Push de fons (B7): FCM amb identificador opac.
 *
 * El servidor envia {k:"novetat", id:"n-…"} i res més; aquí es llegeix el
 * contingut amb la sessió desada (GET /api/winds/novetats?id=…) i, si és
 * del compte i encara no s'ha anunciat (NoticeLedger, compartit amb el
 * sondeig), surt la notificació. Amb l'app oberta no sona res: el stream
 * (VentsStream) ja l'ha posat al fil.
 *
 * El transport FCM només existeix si l'APK s'ha compilat amb configuració
 * de Firebase (propietats gregal.fcm.*, mai al repositori): llavors hi ha
 * la classe xyz.solanes.gregal.fcm.FcmTransport. Sense ella (o sense GMS,
 * o si el servidor no té credencials) el mode és el de sempre: WindWatch
 * pregunta cada 15 minuts.
 */

/** Transport de push (FCM): obtenir el token del dispositiu. */
interface PushTransport {
    /** Torna el token o null si no n'hi ha (sense GMS, sense configuració…). Bloquejant. */
    fun token(ctx: Context): String?
}

object PushLogic {
    private val ID = Regex("^n-[0-9a-z]{4,64}$")

    /** L'id opac d'un missatge de dades vàlid, o null. Res més no se'n fa servir. */
    fun novetatId(data: Map<String, String>): String? =
        data["id"]?.takeIf { data["k"] == "novetat" && ID.matches(it) }

    /** Cal tornar a registrar el token? (nou token, nou origen o fa més de [REFRESH_MS]). */
    // `lastEnabled` és el que va contestar el servidor l'última vegada. Si era
    // fals (encara no tenia push), s'ha de tornar a provar a la propera
    // obertura: si no, el telèfon es queda sense avisos fins a 24 h.
    fun needsRegister(token: String, lastToken: String, origin: String, lastOrigin: String, lastAt: Long,
                      lastEnabled: Boolean, now: Long): Boolean =
        token.isNotBlank() && (token != lastToken || origin != lastOrigin || !lastEnabled || now - lastAt > REFRESH_MS)

    const val REFRESH_MS = 24 * 3600_000L
}

/** A sign-in can wake the app, the stream and FCM at once. One worker
 * serializes requests. A newer token or a change of server wins. */
internal class PushRegistrations {
    class Request(val origin: String, val fresh: String?)
    private var running: Request? = null
    private var pending: Request? = null
    // A disabled push server should be retried on the next launch, but
    // several startup callbacks can arrive just after the first POST.
    private var disabledAt: Long? = null

    @Synchronized fun acknowledged(enabled: Boolean, at: Long) {
        disabledAt = if (enabled) null else at
    }

    @Synchronized fun justAcknowledged(lastAt: Long, now: Long): Boolean =
        disabledAt == lastAt && now - lastAt in 0L until 30_000L

    @Synchronized fun begin(origin: String, fresh: String?): Request? {
        val active = running
        if (active == null) return Request(origin, fresh).also { running = it }
        when {
            pending?.origin == origin && fresh == null -> Unit
            active.origin == origin && (fresh == null || active.fresh == fresh) -> pending = null
            else -> pending = Request(origin, fresh)
        }
        return null
    }

    @Synchronized fun next(): Request? {
        running = pending
        pending = null
        return running
    }
}

object VentsPush {
    private const val PREFS = "gregal_push"
    private const val TRANSPORT = "xyz.solanes.gregal.fcm.FcmTransport"
    private const val TAG = "gregal-push"
    private val registrations = PushRegistrations()

    private fun prefs(ctx: Context) = ctx.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

    /** El transport compilat a l'APK, si n'hi ha. */
    val transport: PushTransport? by lazy {
        try { Class.forName(TRANSPORT).getDeclaredConstructor().newInstance() as? PushTransport } catch (_: Throwable) { null }
    }

    /** Push actiu per al servidor desat ara: el servidor té FCM i aquest dispositiu hi és registrat. */
    fun active(ctx: Context): Boolean {
        val origin = NotificationOrigins.remote(Prefs(ctx))?.id ?: return false
        val p = prefs(ctx)
        return transport != null && p.getString("origin", "") == origin && p.getBoolean("enabled", false)
    }

    /** Registra el token al servidor desat si cal. No bloqueja: fil propi. */
    fun ensureRegistered(ctx: Context, fresh: String? = null) {
        // Traça sense secrets: mai el token, només si hi és i què ha fallat.
        // Sense això, un push que no arriba no deixa cap rastre al telèfon.
        val t = transport ?: run { Log.i(TAG, "push: sense transport FCM en aquesta APK"); return }
        val app = ctx.applicationContext
        val origin = NotificationOrigins.remote(Prefs(app))?.id ?: return
        val first = registrations.begin(origin, fresh) ?: return
        Thread {
            var request: PushRegistrations.Request? = first
            while (request != null) {
                try {
                    register(app, t, request)
                } catch (e: Exception) {
                    Log.i(TAG, "push: registre pendent " + e.javaClass.simpleName)
                } finally {
                    request = registrations.next()
                }
            }
        }.start()
    }

    private fun register(app: Context, t: PushTransport, request: PushRegistrations.Request) {
        val p = Prefs(app)
        val origin = request.origin
        val conn = NotificationOrigins.resolve(p, origin) ?: return
        if (conn.notificationOrigin().id != origin) return
        val token = request.fresh ?: t.token(app)
        if (token.isNullOrBlank() || NotificationOrigins.remote(p)?.id != origin) return
        val sp = prefs(app)
        // El servidor ja va dir que podia enviar en un registre
        // anterior: si el telèfon té els avisos bloquejats, s'ha de
        // demanar el permís a cada obertura, no pas esperar 24 h.
        if (sp.getString("origin", "") == origin && sp.getBoolean("enabled", false) && !NotifPermission.granted(app)) {
            NotifPermission.requestFor(app, NotifAskReason.PUSH)
        }
        val lastAt = sp.getLong("at", 0L)
        val now = System.currentTimeMillis()
        val lastToken = sp.getString("token", "").orEmpty()
        val lastOrigin = sp.getString("origin", "").orEmpty()
        if (token == lastToken && origin == lastOrigin && registrations.justAcknowledged(lastAt, now)) return
        if (!PushLogic.needsRegister(token, lastToken, origin, lastOrigin, lastAt, sp.getBoolean("enabled", false), now)) {
            Log.i(TAG, "push: token ja registrat en aquest servidor")
            return
        }
        val api = conn.api()
        val r = api.post("/api/v2/push", JSONObject().put("token", token).put("platform", "android"))
        if (NotificationOrigins.remote(p)?.id != origin) return
        val ok = r.optBoolean("enabled", false)
        val at = System.currentTimeMillis()
        sp.edit().putString("token", token).putString("origin", origin)
            .putLong("at", at).putBoolean("enabled", ok).apply()
        registrations.acknowledged(ok, at)
        Log.i(TAG, "push: registrat al servidor (enabled=" + ok + ")")
        // El servidor ja pot avisar: és el moment de demanar el permís
        // del telèfon (una sola vegada). Sense permís, Android 13+
        // llença tots els avisos en silenci i no hi ha cap error.
        if (ok) { NotifPermission.requestFor(app, NotifAskReason.PUSH) }
    }

    /** FCM ha rotat el token. */
    fun onNewToken(ctx: Context, token: String) = ensureRegistered(ctx, token)

    /**
     * Ha arribat un push. Bloquejant (es crida des del fil del servei de
     * FCM). Només fa xarxa amb la sessió desada i només avisa si toca.
     */
    fun onMessage(ctx: Context, data: Map<String, String>) {
        if (data["k"] == "push_test") {
            PushProbe.receive(ctx.applicationContext, data)
            return
        }
        val id = PushLogic.novetatId(data) ?: return
        val app = ctx.applicationContext
        val p = Prefs(app)
        val origin = NotificationOrigins.remote(p)?.id ?: return
        // App oberta: el stream ja la posa al fil; cap notificació, ni ara ni
        // després (el sondeig la trobarà apuntada).
        if (AppVisibility.foreground) { NoticeLedger.mark(app, origin, listOf(id)); return }
        val n = try {
            AvuiJson.novetat(GregalApi(baseUrlOf(p.host, p.port), p.token).get("/api/winds/novetats?id=$id").toString())
        } catch (_: Throwable) { null } ?: return // d'un altre compte (404), esborrada o sense xarxa
        // A new pairing or opening the app while fetching invalidates this notification.
        if (NotificationOrigins.remote(p)?.id != origin) return
        if (n.quiet || AppVisibility.foreground) {
            NoticeLedger.mark(app, origin, NoticeDedupe.keys(n))
            return
        }
        val fresh = NoticeLedger.claim(app, origin, listOf(n), p.usuari)
        if (fresh.isEmpty() || !WindNotifications.canNotify(app)) return
        WindNotifications.veu(app, fresh.first(), origin)
    }
}

/** Estat del push per a Preferències: què arriba i com, sense configuració amagada. */
enum class PushState { ACTIVE, NOT_CONFIGURED, APP_ONLY, SERVER_ONLY, UNKNOWN, BLOCKED, LOCAL, REQUESTABLE }

object PushStatusLogic {
    /** [serverMode]: "fcm" | "polling" | "" (servidor antic o sense resposta). */
    // `notifGranted`: el permís del telèfon. És el cas que enganya —tot
    // muntat i cap avís—, així que mana sobre tota la resta.
    fun state(appHasFcm: Boolean, serverMode: String, notifGranted: Boolean = true,
        requestable: Boolean = false, local: Boolean = false): PushState = when {
        !notifGranted && requestable -> PushState.REQUESTABLE
        !notifGranted -> PushState.BLOCKED
        local -> PushState.LOCAL
        serverMode.isBlank() -> if (appHasFcm) PushState.UNKNOWN else PushState.NOT_CONFIGURED
        serverMode == "fcm" && appHasFcm -> PushState.ACTIVE
        serverMode == "fcm" -> PushState.SERVER_ONLY
        appHasFcm -> PushState.APP_ONLY
        else -> PushState.NOT_CONFIGURED
    }

    fun text(lang: String, s: PushState): String {
        val en = lang == "en"
        return when (s) {
            PushState.ACTIVE -> if (en) "Push notifications are configured" else "Els avisos en segon pla estan configurats"
            PushState.BLOCKED -> if (en) "Notifications are blocked on the phone: allow them in Android settings" else "El telèfon té les notificacions bloquejades: permet-les als ajustos d'Android"
            PushState.NOT_CONFIGURED -> if (en) "Push not configured: foreground connection and periodic checks" else "Push no configurat: connexió de primer pla i comprovació periòdica"
            PushState.SERVER_ONLY -> if (en) "Push not configured in this app build: periodic checks" else "Push no configurat en aquesta app: comprovació periòdica"
            PushState.APP_ONLY -> if (en) "This server checks periodically for new replies" else "L’app comprova periòdicament si hi ha respostes al servidor"
            PushState.LOCAL -> if (en) "Task and reminder notifications on this phone" else "Avisos de tasques i recordatoris en aquest mòbil"
            PushState.REQUESTABLE -> if (en) "Tap to get notified when a task finishes" else "Toca per rebre un avís quan acabi una tasca"
            PushState.UNKNOWN -> if (en) "Push status unknown: periodic checks" else "Estat del push desconegut: comprovació periòdica"
        }
    }

    fun title(lang: String): String = if (lang == "en") "Background notifications" else "Avisos en segon pla"
}

/** Fila de Preferències amb l'estat del push del servidor actual. */
@androidx.compose.runtime.Composable
internal fun PushStatusRow(conn: Conn, lang: String) {
    val ctx = androidx.compose.ui.platform.LocalContext.current
    var mode by androidx.compose.runtime.remember(conn) { androidx.compose.runtime.mutableStateOf("") }
    val scope = androidx.compose.runtime.rememberCoroutineScope()
    var supported by androidx.compose.runtime.remember(conn) { androidx.compose.runtime.mutableStateOf(false) }
    var probe by androidx.compose.runtime.remember(conn) { androidx.compose.runtime.mutableStateOf(PushCheck.READY) }
    androidx.compose.runtime.LaunchedEffect(conn) {
        val info = if (conn.local) null else kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
            try { conn.api().get("/api/v2/push") } catch (_: Exception) { null }
        }
        mode = if (conn.local) "polling" else info?.optString("mode").orEmpty()
        supported = info?.optBoolean("test") == true
    }
    fun status(transport: String): PushState {
        val granted = NotifPermission.granted(ctx)
        val enabled = androidx.core.app.NotificationManagerCompat.from(ctx).areNotificationsEnabled()
        val requestable = NotifPermissionPolicy.shouldAsk(android.os.Build.VERSION.SDK_INT, granted,
            NotifAskReason.WATCH, NotifPermission.state(ctx))
        return PushStatusLogic.state(VentsPush.transport != null, transport, granted && enabled, requestable, conn.local)
    }
    val owner = androidx.compose.ui.platform.LocalLifecycleOwner.current
    var state by androidx.compose.runtime.remember(conn, mode) { androidx.compose.runtime.mutableStateOf(status(mode)) }
    androidx.compose.runtime.DisposableEffect(owner, conn, mode) {
        val observer = androidx.lifecycle.LifecycleEventObserver { _, event ->
            if (event == androidx.lifecycle.Lifecycle.Event.ON_RESUME) state = status(mode)
        }
        owner.lifecycle.addObserver(observer)
        onDispose { owner.lifecycle.removeObserver(observer) }
    }
    val canTest = state == PushState.ACTIVE && supported
    val en = lang == "en"
    SettingsRow(
        androidx.compose.material.icons.Icons.Rounded.Notifications, PushStatusLogic.title(lang),
        if (canTest) probe.text(en) else PushStatusLogic.text(lang, state),
        // Bloquejades: la fila porta als ajustos del telèfon, que és l'únic
        // lloc on es pot arreglar un permís denegat.
        onClick = if (state == PushState.REQUESTABLE) {
            { NotifPermission.requestFor(ctx, NotifAskReason.USER); Unit }
        } else if (state == PushState.BLOCKED) {
            {   try {
                    ctx.startActivity(
                        android.content.Intent(android.provider.Settings.ACTION_APP_NOTIFICATION_SETTINGS)
                            .putExtra(android.provider.Settings.EXTRA_APP_PACKAGE, ctx.packageName)
                            .addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK),
                    )
                } catch (_: Exception) {
                } }
        } else null,
        trailing = if (!canTest) null else ({
            if (probe.running) {
                androidx.compose.material3.CircularProgressIndicator()
            } else {
                androidx.compose.material3.OutlinedButton(onClick = {
                    if (!probe.running) {
                        probe = PushCheck.REQUESTING
                        scope.launch {
                            probe = try {
                                PushProbe.run(ctx, conn) { probe = it }
                            } catch (e: kotlinx.coroutines.CancellationException) {
                                throw e
                            } catch (_: Exception) { PushCheck.FAILED }
                        }
                    }
                }) { androidx.compose.material3.Text(if (en) "Test" else "Prova") }
            }
        }),
    )
}
