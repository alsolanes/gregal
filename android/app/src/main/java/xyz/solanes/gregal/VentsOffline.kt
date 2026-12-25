package xyz.solanes.gregal

import android.content.Context
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.serializer
import java.io.File
import java.net.ConnectException
import java.net.NoRouteToHostException
import java.net.SocketTimeoutException
import java.net.UnknownHostException

/*
 * El servidor mana; el mòbil és la reserva (fase 1).
 *
 * Amb un servidor desat, els vents i les converses viuen allà. Aquí en
 * guardem una còpia per servidor (origen) perquè, si el servidor no respon,
 * l'app s'obri igualment amb el que hi havia:
 *  - la llista de vents i els últims missatges de cada xat;
 *  - una cua d'enviament: el que escrius sense connexió s'envia sol, en
 *    ordre, quan el servidor torna;
 *  - els propers recordatoris del servidor, perquè si a l'hora el servidor
 *    no respon l'avís surti igualment del mòbil (i no dues vegades quan torni).
 *
 * Res d'això respon sense el servidor: no hi ha cap model al mòbil en
 * aquesta fase. Tot és per origen: un altre servidor no veu res d'aquest.
 */

/** Un missatge escrit sense connexió, pendent d'enviar. */
data class OutboxItem(val wind: String, val text: String, val ts: Long, val session: String = "")

/** Un recordatori del servidor que el mòbil també vigila. */
data class MirroredReminder(val id: String, val wind: String, val name: String, val at: Long, val text: String)

/** El text d'una excepció de xarxa d'OkHttp/Java, que no s'ha d'ensenyar tal qual.
 *  Un error que el servidor ha contestat («HTTP 500: dial tcp …: connection
 *  refused», quan només ha caigut el model) no ho és: el servidor hi és. Pura. */
/**
 * «HTTP 404: {"error":"…"}» → «…»: el motiu del servidor en lloc de l'excepció crua amb el JSON.
 * Un text que no és així es torna tal qual.
 */
fun serverReasonText(text: String): String {
    val m = Regex("HTTP \\d{3}: (\\{.*\\})\\s*$", RegexOption.DOT_MATCHES_ALL).find(text) ?: return text
    val why = runCatching { org.json.JSONObject(m.groupValues[1]).optString("error") }.getOrNull().orEmpty().trim()
    return if (why.isEmpty()) text else text.substring(0, m.range.first) + why
}

fun rawNetworkError(text: String): Boolean = !SERVER_REPLY.containsMatchIn(text) && RAW_NET.containsMatchIn(text)

private val RAW_NET = Regex(
    "failed to connect to /|Unable to resolve host|Connection refused|ECONNREFUSED|SocketTimeoutException|timeout$|Software caused connection abort|Connection reset",
    RegexOption.IGNORE_CASE,
)

/** «HTTP 500: …»: el que l'API diu quan el servidor ha contestat amb un error. */
private val SERVER_REPLY = Regex("\\bHTTP \\d{3}\\b")

/** El servidor ha rebutjat la clau o la sessió («HTTP 401: …»), no un 401
 *  qualsevol dins del text: el port 8401 d'un «failed to connect» no ho és. Pura. */
fun isUnauthorized(message: String?): Boolean = message.orEmpty().startsWith("HTTP 401")

/**
 * La petició no ha sortit del mòbil: no s'ha pogut ni connectar. Més estricte
 * que [isUnreachable]: un tall posterior (EOF, connexió tallada, 502-504 d'un
 * proxy) pot arribar quan el servidor ja l'ha acceptada, i tornar-la a enviar
 * la duplicaria. Pura.
 */
fun neverSent(e: Throwable?): Boolean {
    var c = e
    var depth = 0
    while (c != null && depth++ < 6) {
        val m = c.message.orEmpty()
        // Una resposta del servidor: la petició hi ha arribat.
        if (c is StreamLost || c is ApiException || m.startsWith("HTTP ")) return false
        when (c) {
            is ConnectException, is NoRouteToHostException, is UnknownHostException -> return true
            is SocketTimeoutException -> if (m.contains("connect", true)) return true
        }
        if (m.contains("failed to connect", true) || m.contains("Unable to resolve host", true) ||
            m.contains("ECONNREFUSED") || m.contains("ENETUNREACH") || m.contains("EHOSTUNREACH")) return true
        c = c.cause
    }
    return false
}

/**
 * Si es torna a enviar un torn que ha topat amb un tall de xarxa. Només amb la
 * mateixa clau d'idempotència: el servidor reconeix el torn si ja li havia
 * arribat i no el duplica. Tres intents: un túnel o un proxy que tanca una
 * connexió reaprofitada fallava sovint al primer, amb el servidor bé. Pura.
 */
fun retrySubmit(e: Throwable?, tries: Int): Boolean = tries < 3 && isUnreachable(e)

/** El servidor no s'ha pogut ni tocar: res no ha arribat a l'altra banda. */
fun isUnreachable(e: Throwable?): Boolean {
    var c = e
    var depth = 0
    while (c != null && depth++ < 6) {
        when (c) {
            is StreamLost -> return false
            is ConnectException, is NoRouteToHostException, is UnknownHostException -> return true
            // Només el temps d'espera de connexió: un torn llarg que ja corria no és «sense connexió».
            is SocketTimeoutException -> if ((c.message ?: "").contains("connect", true)) return true
        }
        val m = c.message.orEmpty()
        // L'emulador (i alguns NAT) accepten la connexió i la tanquen de seguida
        // quan al darrere no hi ha ningú: cap resposta, ni una capçalera.
        if (c is java.io.EOFException || m.contains("unexpected end of stream", true) ||
            m.contains("Connection reset", true) || m.contains("Connection closed by peer", true)) return true
        if (m.contains("failed to connect", true) || m.contains("Unable to resolve host", true) ||
            m.contains("ECONNREFUSED") || m.contains("ENETUNREACH") || m.contains("EHOSTUNREACH")) return true
        // Un proxy al davant que diu que el servidor no hi és.
        if (m.startsWith("HTTP 502") || m.startsWith("HTTP 503") || m.startsWith("HTTP 504")) return true
        c = c.cause
    }
    return false
}

/** Lògica pura (sense Android) per als tests de la JVM. */
object OfflineLogic {
    const val CHAT_KEEP = 60
    /** Falses alarmes que s'accepten en [ALARM_WINDOW_MS] abans de donar el servidor per perdut. */
    const val ALARM_LIMIT = 3
    const val ALARM_WINDOW_MS = 60_000L

    /**
     * Una crida ha fallat com si no hi hagués servidor i se li ha preguntat
     * si hi és. Si respon, l'error era d'un moment i l'app segueix connectada;
     * si respon però les crides fallen una vegada i una altra, no s'insisteix.
     * [alarms] són els moments de les comprovacions recents, aquesta inclosa.
     */
    fun staysOnline(serverAnswers: Boolean, alarms: List<Long>, now: Long): Boolean =
        serverAnswers && alarms.count { now - it < ALARM_WINDOW_MS } <= ALARM_LIMIT
    /** Un recordatori que no s'ha pogut confirmar en 12 h ja no s'avisa. */
    const val STALE_MS = 12 * 3600_000L
    /** Els ids avisats es recorden 3 dies (prou per deduplicar el que el servidor dispari tard). */
    const val SHOWN_KEEP_MS = 3 * 24 * 3600_000L
    /** Un episodi sense servidor més curt que això no mereix cap avís de «ja torno a ser aquí». */
    const val QUIET_MS = 20_000L

    /**
     * En tornar el servidor, si cal dir-ho: sempre que hi hagi missatges que
     * surten ara ([waiting]); si no, només si l'episodi ha durat de debò
     * ([awayMs]). Un tall de dos segons no és cap notícia i el popup sortia
     * molt sovint (el túnel, el WiFi que passa a dades).
     */
    fun announceBack(waiting: Int, awayMs: Long): Boolean = waiting > 0 || awayMs >= QUIET_MS

    fun encodeChat(msgs: List<GregalViewModel.PetMsg>, session: String = ""): String {
        val saved = msgs.filter { !it.streaming && it.kind != "queued" && it.text.isNotBlank() }.takeLast(CHAT_KEEP).map { m ->
            SavedMsg(m.from, m.text, m.speakerId, m.speakerName, m.ts, m.kind, m.parcial, m.id, m.doc)
        }
        return GregalJson.encodeToString(SavedPage.serializer(), SavedPage(session, saved))
    }

    fun decodeChat(raw: String?) = decodePage(raw)?.second

    fun decodePage(raw: String?): Pair<String, List<GregalViewModel.PetMsg>>? {
        if (raw.isNullOrBlank()) return null
        return try {
            // Older caches stored only the messages, without a thread.
            val page = if (raw.trimStart().startsWith("["))
                SavedPage("", GregalJson.decodeFromString(ListSerializer(SavedMsg.serializer()), raw))
            else GregalJson.decodeFromString(SavedPage.serializer(), raw)
            page.session to page.messages.map { o ->
                GregalViewModel.PetMsg(o.from, o.text, o.speakerId, o.speakerName, parcial = o.parcial, ts = o.ts, kind = o.kind, id = o.id, doc = o.doc)
            }
        } catch (_: Exception) { null }
    }

    /**
     * L'historial del servidor no du les targetes de document (només arriben pel flux): les de [before]
     * es queden a [fresh] darrere del missatge que les precedia, si aquest hi és; si no, és un altre fil i no s'hi posen.
     */
    fun withDocCards(before: List<GregalViewModel.PetMsg>, fresh: List<GregalViewModel.PetMsg>): List<GregalViewModel.PetMsg> {
        val out = fresh.toMutableList()
        before.forEachIndexed { i, card ->
            if (card.kind != "doc" || out.any { it.doc?.id == card.doc?.id }) return@forEachIndexed
            val anchor = before.subList(0, i).lastOrNull { it.kind != "doc" && it.kind != "queued" && !it.streaming } ?: return@forEachIndexed
            var at = out.indexOfLast { if (anchor.id.isNotBlank() && it.id.isNotBlank()) it.id == anchor.id else it.from == anchor.from && it.text == anchor.text }
            if (at < 0) return@forEachIndexed
            while (at + 1 < out.size && out[at + 1].kind == "doc") at++
            out.add(at + 1, card)
        }
        return out
    }

    fun encodeOutbox(items: List<OutboxItem>): String =
        GregalJson.encodeToString(ListSerializer(SavedOutbox.serializer()), items.map { SavedOutbox(it.wind, it.text, it.ts, it.session) })

    fun decodeOutbox(raw: String?): List<OutboxItem> = try {
        GregalJson.decodeFromString(ListSerializer(SavedOutbox.serializer()), raw ?: "[]").mapNotNull { o ->
            if (o.text.isBlank() || o.wind.isBlank()) null else OutboxItem(o.wind, o.text, o.ts, o.session)
        }.sortedBy { it.ts }
    } catch (_: Exception) { emptyList() }

    /** Afegeix a la cua conservant l'ordre d'escriptura (un reintent torna al seu lloc). */
    fun enqueue(items: List<OutboxItem>, item: OutboxItem): List<OutboxItem> =
        (items.filterNot { it.wind == item.wind && it.session == item.session && it.ts == item.ts } + item).sortedBy { it.ts }

    /** El següent a enviar de cada vent lliure: un per vent, el més antic. */
    fun nextToSend(items: List<OutboxItem>, busy: Set<String>): List<OutboxItem> =
        items.sortedBy { it.ts }.groupBy { it.wind }.filterKeys { it !in busy }.map { it.value.first() }

    /** L'historial que es mostra: el del servidor (o la còpia) i, al final, el que espera a sortir. */
    fun withQueued(history: List<GregalViewModel.PetMsg>, outbox: List<OutboxItem>, wind: String, session: String = ""): List<GregalViewModel.PetMsg> =
        history.filter { it.kind != "queued" } +
            outbox.filter { it.wind == wind && it.session == session }.sortedBy { it.ts }.map { GregalViewModel.PetMsg("user", it.text, ts = it.ts, kind = "queued") }

    fun encodeReminders(items: List<MirroredReminder>): String =
        GregalJson.encodeToString(ListSerializer(SavedReminder.serializer()), items.map { SavedReminder(it.id, it.wind, it.name, it.at, it.text) })

    fun decodeReminders(raw: String?): List<MirroredReminder> = try {
        GregalJson.decodeFromString(ListSerializer(SavedReminder.serializer()), raw ?: "[]").mapNotNull { o ->
            if (o.id.isBlank() || o.at <= 0) null else MirroredReminder(o.id, o.wind, o.name, o.at, o.text)
        }
    } catch (_: Exception) { emptyList() }

    /** Avisos programats de la llista d'automatitzacions (només els d'un sol tret amb hora). */
    fun remindersOf(items: List<WindAutomation>): List<MirroredReminder> = items
        .filter { it.enabled && it.kind in setOf("reminder", "followup", "task") && it.repeat == "once" }
        .mapNotNull { a ->
            JobSchedule.parseInstant(a.nextAt)?.let { MirroredReminder(a.id, a.wind, a.windName, it, a.title) }
        }

    /**
     * Fusiona una llista nova amb la desada. Amb `wind` buit la llista és
     * sencera i substitueix; amb un vent, només en substitueix els seus.
     */
    fun mergeReminders(cur: List<MirroredReminder>, fresh: List<MirroredReminder>, wind: String?): List<MirroredReminder> {
        val kept = when (wind) {
            null -> cur.filterNot { c -> fresh.any { it.id == c.id } }
            "" -> emptyList()
            else -> cur.filter { it.wind != wind }
        }
        return (kept + fresh).distinctBy { it.id }.sortedBy { it.at }.takeLast(64)
    }

    /** Sense servidor: els que ja toquen, no gaire vells i encara no avisats. */
    fun dueOffline(items: List<MirroredReminder>, shown: Map<String, Long>, now: Long): List<MirroredReminder> =
        items.filter { it.at <= now && it.at > now - STALE_MS && it.id !in shown }.sortedBy { it.at }

    /** Amb servidor: el que ja ha passat ho ha fet el servidor; fora de la llista. */
    fun pruneOnline(items: List<MirroredReminder>, now: Long): List<MirroredReminder> = items.filter { it.at > now }

    /** Les veus del servidor d'un recordatori que el mòbil ja ha avisat no tornen a sonar. */
    fun notYetShown(novetats: List<WindNovetat>, shown: Map<String, Long>): List<WindNovetat> =
        novetats.filter { it.job.isBlank() || it.job !in shown }

    fun pruneShown(shown: Map<String, Long>, now: Long): Map<String, Long> =
        shown.filterValues { it > now - SHOWN_KEEP_MS }

    private val shownSerializer = MapSerializer(String.serializer(), Long.serializer())

    fun encodeShown(shown: Map<String, Long>): String = GregalJson.encodeToString(shownSerializer, shown)

    fun decodeShown(raw: String?): Map<String, Long> = try {
        GregalJson.decodeFromString(shownSerializer, raw ?: "{}")
    } catch (_: Exception) { emptyMap() }
}

// La forma dels fitxers desats (la mateixa d'abans: les còpies velles es llegeixen igual).

@Serializable
internal class SavedMsg(
    val from: String = "", val text: String = "",
    @SerialName("speaker_id") val speakerId: String = "",
    @SerialName("speaker_name") val speakerName: String = "",
    val ts: Long = 0L, val kind: String = "", val parcial: Boolean = false, val id: String = "",
    val doc: DocRef? = null,
)

@Serializable
internal class SavedPage(val session: String, val messages: List<SavedMsg>)

@Serializable
internal class SavedOutbox(val wind: String = "", val text: String = "", val ts: Long = 0L, val session: String = "")

@Serializable
internal class SavedReminder(val id: String = "", val wind: String = "", val name: String = "", val at: Long = 0L, val text: String = "")

/** La còpia d'un servidor (origen) al mòbil: fitxers petits al directori privat de l'app. */
class VentsOfflineStore(private val dir: File) {
    private fun file(name: String) = File(dir, name)

    private fun read(name: String): String? = synchronized(LOCK) {
        try { file(name).takeIf { it.isFile }?.readText() } catch (_: Exception) { null }
    }

    private fun write(name: String, text: String) = synchronized(LOCK) {
        try {
            dir.mkdirs()
            val tmp = file("$name.tmp")
            tmp.writeText(text)
            if (!tmp.renameTo(file(name))) { file(name).delete(); tmp.renameTo(file(name)) }
        } catch (_: Exception) {}
    }

    private fun safe(id: String) = id.replace(Regex("[^A-Za-z0-9_-]"), "_").take(80)

    fun saveWinds(raw: String) = write("winds.json", raw)
    fun windsRaw(): String? = read("winds.json")
    /** Quan es va desar la llista (ms), 0 si no n'hi ha. */
    fun savedAt(): Long = synchronized(LOCK) { file("winds.json").takeIf { it.isFile }?.lastModified() ?: 0L }

    fun saveChat(wind: String, msgs: List<GregalViewModel.PetMsg>, session: String = "") = write("chat-${safe(wind)}.json", OfflineLogic.encodeChat(msgs, session))
    fun chatPage(wind: String) = OfflineLogic.decodePage(read("chat-${safe(wind)}.json"))
    fun chat(wind: String) = chatPage(wind)?.second
    fun forgetChat(wind: String, session: String) = synchronized(LOCK) {
        if (chatPage(wind)?.first == session) file("chat-${safe(wind)}.json").delete()
    }

    fun outbox(): List<OutboxItem> = OfflineLogic.decodeOutbox(read("outbox.json"))
    fun saveOutbox(items: List<OutboxItem>) = write("outbox.json", OfflineLogic.encodeOutbox(items))

    fun reminders(): List<MirroredReminder> = OfflineLogic.decodeReminders(read("reminders.json"))
    fun saveReminders(items: List<MirroredReminder>) = write("reminders.json", OfflineLogic.encodeReminders(items))

    fun shown(): Map<String, Long> = OfflineLogic.decodeShown(read("shown.json"))
    fun saveShown(m: Map<String, Long>) = write("shown.json", OfflineLogic.encodeShown(m))

    companion object { private val LOCK = Any() }
}

object VentsOffline {
    fun store(ctx: Context, originId: String): VentsOfflineStore =
        VentsOfflineStore(File(ctx.filesDir, "vents-offline/" + originId.replace(Regex("[^A-Za-z0-9_-]"), "_")))

    /** La còpia del servidor desat (la que vigila el WindWatch), o null si no n'hi ha. */
    fun savedServer(ctx: Context): VentsOfflineStore? =
        NotificationOrigins.remote(Prefs(ctx))?.let { store(ctx, it.id) }
}

/**
 * Per què ha fallat un torn, en paraules de persona. Abans tot error deia
 * «Torn interromput… revisa la feina desada», també quan faltava la clau del
 * proveïdor i no hi havia res a revisar. Buit = el missatge genèric.
 */
fun turnFailureText(lang: String, error: String): String {
    val e = error.lowercase()
    val en = lang == "en"
    return when {
        "http 401" in e || "api key" in e || "unauthorized" in e || "invalid_api_key" in e ->
            if (en) "The model provider rejected the request: the API key is missing or wrong. Tap the message box, then the model, and pick the provider to fix the key."
            else "El proveïdor del model no ha acceptat la petició: falta la clau d'API o no és bona. Toca el quadre d'escriure, després el model, i tria el proveïdor per arreglar-la."
        "http 402" in e || "insufficient" in e || "quota" in e || "credit" in e ->
            if (en) "The model provider account is out of credit or quota. Tap the message box, then the model, and pick another one to continue."
            else "El compte del proveïdor no té saldo o ha esgotat la quota. Toca el quadre d'escriure, després el model, i tria'n un altre per continuar."
        // 409: el fil ja treballa (una colla, un altre torn). El servidor diu per què; abans sortia
        // «Torn interromput… no l'he repetit», com si s'hagués trencat alguna cosa.
        "http 409" in e -> {
            val why = error.substringAfter("HTTP 409", "").trimStart(':', ' ').trim().take(200)
            (if (why.isNotEmpty()) why.trimEnd('.') + ". " else if (en) "This conversation is already working. " else "Aquesta conversa ja està treballant. ") +
                (if (en) "Your message was not sent: send it again when it finishes." else "El teu missatge no s'ha enviat: torna'l a enviar quan acabi.")
        }
        "http 429" in e || "rate limit" in e ->
            if (en) "The model provider is limiting requests right now. Try again in a minute."
            else "El proveïdor del model està limitant les peticions ara mateix. Torna-ho a provar d'aquí a un minut."
        // Una altra resposta del servidor (400 model desconegut, 404 conversa que no hi és, 500 amb el motiu):
        // el motiu en paraules, no «Torn interromput… revisa la feina desada». Sense resposta (xarxa), el genèric.
        Regex("^HTTP [45]\\d\\d").containsMatchIn(error.trim()) ->
            friendlyError(serverReasonText(error.trim()).substringAfter(": ", "").ifBlank { error.trim() }, lang)
        else -> ""
    }
}
