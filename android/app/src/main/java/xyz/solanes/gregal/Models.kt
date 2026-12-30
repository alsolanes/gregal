package xyz.solanes.gregal

import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive

/** Model de dades de l'API de `gregal serve` (rutes /api/...). */

data class ChatMsg(
    val role: String,
    val text: String,
    val kind: String = "text",
    val at: Long = 0L,
    /** Només kind == "work": el treball plegable del torn (Work.kt). */
    val work: WorkGroup? = null,
    /** Només kind == "doc": el document viu que l'agent ha escrit (Docs.kt). */
    val doc: DocRef? = null,
    /** Identitat estable per a les claus de la llista (no canvia en editar-lo). */
    val id: Long = nextMsgId(),
)
// kind: text | activity | error | goal | work | doc — at: ms d'època (0 = sense segell)

private val msgSeq = java.util.concurrent.atomic.AtomicLong(1)
fun nextMsgId(): Long = msgSeq.getAndIncrement()

data class ParallelResult(
    val role: String,
    val provider: String,
    val model: String,
    val reply: String,
    val error: String = "",
)

data class GithubResult(val output: String = "", val error: String = "")

/** Estat del document office pujat al servidor (per id). */
data class OfficeDoc(val id: String = "", val name: String = "", val kind: String = "",
                     val text: String = "", val result: String = "", val error: String = "",
                     /** Ruta al servidor: és el que es dona a l'agent (@ruta). */
                     val path: String = "")

/** Proveïdor del servidor: key ve emmascarada ((buida) | ${VAR} | sí). */
data class ProviderInfo(val name: String = "", val url: String = "",
                        val key: String = "", val usedBy: String = "",
                        val hasApiKey: Boolean? = null, val keylessLocal: Boolean = false) {
    fun canListModels(): Boolean = hasKey() || keylessLocal
    // New servers resolve environment references; their boolean is authoritative.
    // Legacy masked literals are accepted, never unresolved ${VAR} references.
    fun hasKey(): Boolean = hasApiKey ?: (key.isNotBlank() && key.trim() != "(buida)" &&
        !key.contains("\${"))
}

/** Text visible d'un missatge del transcript (/api/resume): content string
 *  (cas normal) o per parts (missatges amb imatge: [{type:text,...},
 *  {type:image_url,...}]). Buit si és soroll (tool_calls sense text).
 *  Treballa sobre el JSON cru (com parseProviders): org.json no existeix
 *  als tests unitaris de la JVM. Pur, testeable. */
fun transcriptText(objJson: String): String {
    val ci = objJson.indexOf("\"content\"")
    if (ci < 0) return ""
    var i = objJson.indexOf(':', ci + 9)
    if (i < 0) return ""
    i++
    while (i < objJson.length && objJson[i].isWhitespace()) i++
    if (i >= objJson.length) return ""
    if (objJson[i] == '"') return unquoteJson(objJson, i)
    if (objJson[i] != '[') return ""
    // Array de parts: recull tots els "text" i marca les imatges.
    var d = 0
    var instr = false
    var esc = false
    var end = -1
    for (j in i until objJson.length) {
        val c = objJson[j]
        if (instr) {
            if (esc) esc = false else if (c == '\\') esc = true else if (c == '"') instr = false
        } else {
            when (c) {
                '"' -> instr = true
                '[' -> d++
                ']' -> { d--; if (d == 0) { end = j; break } }
            }
        }
    }
    if (end < 0) return ""
    val arr = objJson.substring(i, end + 1)
    val out = StringBuilder()
    val re = Regex("\"text\"\\s*:\\s*\"((?:[^\"\\\\]|\\\\.)*)\"")
    re.findAll(arr).forEach { m -> out.append(unescapeJson(m.groupValues[1])) }
    val imgs = Regex("\"type\"\\s*:\\s*\"image_url\"").findAll(arr).count()
    repeat(imgs) { out.append("🖼️") }
    return out.toString()
}

private fun unquoteJson(s: String, start: Int): String {
    val out = StringBuilder()
    var esc = false
    var i = start + 1
    while (i < s.length) {
        val c = s[i]
        if (esc) {
            when (c) {
                'n' -> out.append('\n')
                't' -> out.append('\t')
                'r' -> out.append('\r')
                'u' -> {
                    val hex = s.substring(i + 1, minOf(i + 5, s.length))
                    out.append(hex.toIntOrNull(16)?.toChar() ?: '?')
                    i += 4
                }
                else -> out.append(c)
            }
            esc = false
        } else {
            if (c == '\\') esc = true else if (c == '"') break else out.append(c)
        }
        i++
    }
    return out.toString()
}

private fun unescapeJson(s: String): String =
    s.replace("\\n", "\n").replace("\\t", "\t").replace("\\r", "\r")
        .replace("\\\"", "\"").replace("\\\\", "\\")
/** Llegeix la llista de GET /api/providers (pur, testeable). */
fun parseProviders(json: String): List<ProviderInfo> {
    val start = json.indexOf("\"providers\"")
    if (start < 0) return emptyList()
    val arrS = json.indexOf('[', start)
    if (arrS < 0) return emptyList()
    // Tanca l'array per balanceig (hi ha més camps després).
    var arrE = -1
    var d = 0
    var instr = false
    var esc = false
    for (i in arrS until json.length) {
        val c = json[i]
        if (instr) {
            if (esc) esc = false else if (c == '\\') esc = true else if (c == '"') instr = false
        } else {
            when (c) {
                '"' -> instr = true
                '[' -> d++
                ']' -> { if (--d == 0) { arrE = i; break } }
            }
        }
    }
    if (arrE <= arrS) return emptyList()
    return splitObjects(json.substring(arrS + 1, arrE)).map { o ->
        // used_by és array ["a/b"]: l'aplanem a text perquè parseFlat
        // talla pels carrers interiors.
        val flat = o.replace(Regex("\"used_by\"\\s*:\\s*\\[([^\\]]*)\\]")) { mr ->
            "\"used_by\":\"" + mr.groupValues[1].replace("\"", "").trim() + "\""
        }
        val m = parseFlat(flat)
        ProviderInfo(m["name"] ?: "", m["url"] ?: "", m["key"] ?: "",
            m["used_by"] ?: "", m["has_api_key"]?.toBooleanStrictOrNull(), m["keyless_local"] == "true")
    }
}

data class ServerState(
    val roles: List<String> = emptyList(),
    val currentRole: String = "",
    val mode: String = "",
    val model: String = "",
    val provider: String = "",
    val verify: String = "manual",
    val agentBusy: Boolean = false,
    val cwd: String = "",
    val project: String = "",
    val branch: String = "",
    // Mesurador de context (J4 de la web): el servidor estima el que ocupa la
    // conversa i diu la finestra del rol. contextWindow 0 = el rol no la
    // declara i el mesurador s'amaga, com a la web i al TUI.
    val usedTokens: Int = 0,
    /** Nom llegible del model (del catàleg models.dev) i nivell de raonament. */
    val modelName: String = "",
    val think: String = "",
    val thinkOptions: List<String> = emptyList(),
    val thinkEffective: String = "",
    val contextWindow: Int = 0,
    /** Mode permissiu del servidor: va lligat a l'Autonomia total. */
    val permissive: Boolean = false,
    /** Revisor de permisos (Preferències): un model decideix el que preguntaria. */
    val autoReview: Boolean = false,
    /** Permís d'Actua (agent/access.go): ask | edits | full. */
    val access: String = "edits",
    /** Darrers missatges de la conversa (user/assistant), per reprendre-la. */
    val transcript: List<ChatMsg> = emptyList(),
) {
    /** Percentatge de context ocupat (0 si el rol no declara finestra). */
    val ctxPct: Int get() = contextPct(usedTokens, contextWindow)
}

/** Pregunta de l'agent (`question_request`): espera tria de l'usuari. */
data class QuestionOption(val label: String, val description: String)
data class QuestionReq(
    val key: String,
    val callId: String,
    val query: String,
    val options: List<QuestionOption>,
)

/** Opcions de /api/question: [{label, description}, …] (el JSON de la llista, o null). */
fun parseQuestionOptions(arr: String?): List<QuestionOption> {
    if (arr.isNullOrBlank()) return emptyList()
    val items = try { GregalJson.parseToJsonElement(arr) as? kotlinx.serialization.json.JsonArray } catch (_: Exception) { null }
        ?: return emptyList()
    return items.filterIsInstance<kotlinx.serialization.json.JsonObject>().map { o ->
        QuestionOption(o.str("label"), o.str("description"))
    }
}

data class SessionInfo(val name: String, val msgs: Int, val moment: String,
                       val title: String = "", val at: String = "", val current: Boolean = false,
                       /** La carpeta del projecte on es va desar (buida a les converses antigues). */
                       val workspace: String = "",
                       /**
                        * El projecte on va a la llista (`project_dir`): el repo principal
                        * per a un worktree, buit si no és de cap. Null amb un servidor antic:
                        * llavors mana [workspace] (vegeu [projectOf]).
                        */
                       val projectDir: String? = null,
                       /** El nom de la conversa mare (una subsessió); buit si no en té. */
                       val parent: String = "",
                       val pinned: Boolean = false,
                       /** La carpeta de la conversa ja no existeix: obrir-la fallaria (com `missing` a la web). */
                       val missing: Boolean = false) {
    /**
     * El títol que es veu: la primera línia amb text (un títol que comença per
     * un salt de línia sortia en blanc a les files d'una sola línia), o el nom.
     */
    fun displayTitle(): String =
        title.lineSequence().map { it.trim() }.firstOrNull { it.isNotEmpty() } ?: name.trim()
}

/** Tipus d'una conversa a la llista: xat amb un vent, rotllana o agent. */
enum class ConvKind { WIND, GROUP, AGENT }

/** Com es presenta una conversa: el tipus i un títol llegible. */
data class ConvLook(val kind: ConvKind, val title: String)

/**
 * El servidor titula les converses dels vents «Company — Garbí» i les
 * rotllanes «Rotllana — debat-de-viatge-a220a724…». A la llista es mostra el
 * nom del vent o el tema de la rotllana, sense prefix ni identificador.
 */
fun SessionInfo.look(): ConvLook {
    val t = displayTitle().trim()
    fun human(raw: String): String {
        val bare = raw.replace(Regex("-[0-9a-f]{10,}$"), "")
        return if (bare.contains(' ') || !bare.contains('-')) bare
        else bare.replace('-', ' ').replaceFirstChar { it.uppercase() }
    }
    fun after(prefix: String) = t.substringAfter(prefix).trim().trimStart('—', '-', ' ')
    return when {
        t.startsWith("Company ") -> ConvLook(ConvKind.WIND, after("Company"))
        t.startsWith("Rotllana ") -> ConvLook(ConvKind.GROUP, human(after("Rotllana")))
        else -> ConvLook(ConvKind.AGENT, t)
    }
}

/** Graf del projecte (.gregal/flows): resum, node i detall per a la UI. */
data class FlowSummary(val name: String, val slug: String, val desc: String, val steps: Int)
data class FlowNode(val id: String, val kind: String, val title: String,
                    val task: String, val tool: String, val text: String) {
    fun label(): String = title.ifBlank { id }
    fun detail(): String = when (kind) {
        "agent" -> task
        "tool" -> tool
        else -> text
    }.take(160)
}
data class FlowEdge(val from: String, val to: String, val when_: String)
data class FlowDetail(val name: String, val desc: String,
                      val nodes: List<FlowNode>, val edges: List<FlowEdge>)
data class FlowStep(val node: String, val title: String, val error: String, val ms: Long)

/** Seccions estil ChatGPT: Avui, Ahir, Setmana, Mes, Abans (com convs.js). */
fun convGroup(at: String, now: Long = System.currentTimeMillis()): String {
    return try {
        val t = java.time.Instant.parse(at).toEpochMilli()
        val day = 86400000L
        val startToday = now - (now % day)
        val d = ((startToday - (t - (t % day))) / day).toInt()
        when {
            d <= 0 -> "today"
            d == 1 -> "yesterday"
            d < 7 -> "week"
            d < 30 -> "month"
            else -> "older"
        }
    } catch (_: Exception) {
        "older"
    }
}

fun convGroupLabel(g: String, lang: String): String = when (g) {
    "today" -> tr(lang, "app.sess.today")
    "yesterday" -> tr(lang, "app.sess.yesterday")
    "week" -> tr(lang, "app.sess.week")
    "month" -> tr(lang, "app.sess.month")
    else -> tr(lang, "app.sess.older")
}

data class LiveEvent(val kind: String, val text: String)

data class ActiveAgent(
    val id: Int,
    val task: String,
    val startedAt: String,
    val role: String,
    val mode: String,
    val project: String,
    val events: List<LiveEvent>,
    /** Claus de les aprovacions i preguntes que el torn encara espera (null: servidor antic). */
    val pending: List<String>? = null,
)

/** Resposta d'un torn de xat amb un vent: text + avisos reals programats.
 *  parcial = el backend s'ha quedat sense pressupost: el client ofereix
 *  «continua» per reprendre la resposta pel mateix fil. */
/** remindAt: moments exactes (ms) dels avisos programats en aquest torn. */
data class WindReply(val text: String, val reminds: List<String> = emptyList(), val parcial: Boolean = false, val remindAt: List<Long> = emptyList(), val actions: List<WindTurnAction> = emptyList(),
    /** El vent ha obert un xat en aquest torn (un grup, o el d'un altre vent): l'app hi va. */
    val chat: WindChatJump? = null,
    /** Missatge desat al fil. Pot ser una espera, sense resultat final encara. */
    val messageId: String = "",
    val pending: Boolean = false,
    val session: String = "",
    val skillBrief: String = "",
) {
    // Keep at most one page until the caller can store the notification.
    // Do not include the history in toString, equality or copies.
    internal var recent: List<JsonElement> = emptyList()

    internal fun confirmedThread(wind: String, requested: String): String? =
        session.takeIf { it.isNotBlank() && (requested.isBlank() || it == requested) &&
            noticeSession(wind, it, emptyList()) == it }
}

/** Un xat obert pel vent: [link] és `rot:<id>` o `wind:<id>`; [message], el que la persona hi volia dir. */
data class WindChatJump(val link: String, val name: String, val message: String)

/** Prova d'una acció real del torn (l'eina remind cridada): avís o seguiment, amb l'id per desfer-lo. */
data class WindTurnAction(val id: String, val kind: String, val atIso: String, val text: String)

/** Veu proactiva d'un vent apuntada pel servidor (cor, recordatori). */
data class WindNovetat(val ts: Long, val wind: String, val name: String, val source: String, val text: String,
    /** Id del recordatori que l'ha fet sonar (buit per a la resta de veus). */
    val job: String = "",
    /** Id de la targeta de la safata «Avui» que en va sortir (l'avís hi posa Fet / Més tard). */
    val card: String = "",
    /** Va arribar en hores tranquil·les o en mode tranquil: no fa sonar el mòbil, espera a la safata. */
    val quiet: Boolean = false,
    /** El missatge del fil que és aquesta novetat: obrir-la porta a aquest missatge, no a una còpia. */
    val messageId: String = "",
    /** Id opac de la novetat (B7): dedup push + sondeig i lectura per id. */
    val id: String = "",
    /** Compte que la va provocar: l'app no avisa mai d'un altre compte. */
    val owner: String = "",
    /** Ja llegida (en aquest o en un altre dispositiu). */
    val read: Boolean = false,
    /** La conversa de Codi (nom desat) d'un torn acabat o que espera: l'avís hi porta. */
    val conversation: String = "",
    /** El fil del vent on és el missatge (company-<vent>[-s…]): tocar l'avís obre aquest fil. */
    val session: String = "")

/** Una decisió d'una targeta d'«Avui»: obre la conversa amb el vent i li diu [prompt], o reprèn el fil [thread] si en porta. */
data class AvuiAction(val label: String, val prompt: String, val thread: String = "")

/**
 * Una targeta de la safata «Avui»: tot el que un vent diu pel seu compte
 * (resum del matí, vigilància, recordatori, feina acabada) amb una decisió.
 * [state]: open | done | dismissed (i «later» localment, mentre s'amaga).
 */
data class AvuiCard(
    val id: String,
    val wind: String,
    val windName: String,
    val source: String,
    /** now | fyi | ahead */
    val section: String,
    val title: String,
    val why: String = "",
    val body: String = "",
    val actions: List<AvuiAction> = emptyList(),
    val state: String = "open",
    /** useful | notuseful | buit */
    val feedback: String = "",
    val saved: Boolean = false,
    val held: Boolean = false,
    val created: Long = 0L,
    /** Dies que fa que és oberta (0: d'avui). */
    val days: Int = 0,
)

data class WindInterest(
    val id: String, val name: String, val topic: String, val confirmed: Boolean,
    val extended: Boolean, val strength: Int, val question: String, val next: Long,
)

data class AgendaChange(val id: String, val topic: String, val action: String)

data class AvuiSettings(
    val quietFrom: String = "22:00",
    val quietTo: String = "08:00",
    /** calm | normal */
    val level: String = "normal",
    val tune: String = "",
    /** On ets, per al temps de dalt (un nom de ciutat). */
    val place: String = "",
    /** El que segueixes: id, kind (team | other), name i, si cal, el vent que ho mira. */
    val follows: List<AvuiFollow> = emptyList(),
    val agendaLimit: Int? = null,
    val interests: List<WindInterest> = emptyList(),
    val agendaChange: AgendaChange? = null,
    val newLimit: Int? = null,
) {
    val calm: Boolean get() = level == "calm"
}

/** El que surt avui a la safata: tres seccions, el que ja s'ha fet i quantes veus han esperat en silenci. */
data class AvuiView(
    val date: String,
    val now: List<AvuiCard>,
    val fyi: List<AvuiCard>,
    val ahead: List<AvuiCard>,
    val done: List<AvuiCard>,
    val held: Int,
    val settings: AvuiSettings,
    /** El temps, el calendari i el que segueixes, a dalt de tot (VentsAvuiGlance.kt). */
    val glance: AvuiGlance = AvuiGlance(),
) {
    val all: List<AvuiCard> get() = now + fyi + ahead
    /** Les que encara demanen alguna cosa (la insígnia de la pestanya). */
    val openCount: Int get() = all.count { it.state == "open" }
}

/** Job programat del servidor (butlletins desatesos). */
/** Missatges programats i estadístiques dels vents. */
data class ProgramatReminder(val id: String, val windName: String, val at: String, val text: String)
data class ProgramatHeart(val wind: String, val windName: String, val nextAt: String, val lastStatus: String)
data class ProgramatStats(val windName: String, val beats: Int, val spoke: Int, val silent: Int, val reminders: Int, val lastAt: String)
data class WindsProgramats(val reminders: List<ProgramatReminder>, val hearts: List<ProgramatHeart>, val stats: List<ProgramatStats>)

data class JobItem(
    val id: String = "",
    val name: String = "",
    val prompt: String = "",
    val kind: String = "manual", // daily | interval | event | remind | manual
    val time: String = "08:00",
    val intervalH: Double = 24.0,
    val enabled: Boolean = true,
    val notify: Boolean = true,
    val lastStatus: String = "",
    val nextDue: String = "",
    /** Última execució i franja següent en RFC 3339 (per a l'alarma d'Android). */
    val lastAt: String = "",
    val nextDueAt: String = "",
    /** Dies d'una feina diària (0 = diumenge … 6 = dissabte); buit, cada dia. */
    val days: List<Int> = emptyList(),
    /** Vent de la feina (rutina, cor…); buit si no és de cap vent. */
    val wind: String = "",
)

/** El cor d'un vent: kind event amb id wind-…, que tria el backend (amb
 *  comptes, un per compte). El cor antic no porta wind: el seu id és wind-<vent>. */
fun JobItem.isHeartbeatOf(windId: String): Boolean =
    kind == "event" && id.startsWith("wind-") && (wind == windId || id == "wind-$windId")

/** Dies d'una rutina en paraules: «feiners», «caps de setmana», «dl, dj»; buit si és cada dia. */
fun jobDaysLabel(days: List<Int>, lang: String): String {
    if (days.isEmpty()) return ""
    val set = days.toSet()
    val en = lang == "en"
    return when {
        set == setOf(1, 2, 3, 4, 5) -> if (en) "Weekdays" else "Feiners"
        set == setOf(0, 6) -> if (en) "Weekends" else "Caps de setmana"
        else -> {
            val names = if (en) listOf("Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat") else listOf("dg", "dl", "dt", "dc", "dj", "dv", "ds")
            days.filter { it in 0..6 }.joinToString(", ") { names[it] }
        }
    }
}

/** Execució d'un job (output en markdown per al render ric). */
data class RunItem(
    val id: String,
    val jobId: String,
    val jobName: String,
    val startedAt: String,
    val finishedAt: String,
    val status: String,
    val output: String,
    val error: String,
) {
    /** Error de connexió traduït a humà (runs vells amb text cru del servidor). */
    val errorAmic: String get() = friendlyRunError(error)
}

/** Quan es pot oferir «sempre en aquest projecte» a una aprovació de Codi. Pura. */
object ApproveLogic {
    /** [autoApproveAllowed] null: servidor antic (sí). Una pregunta forçada (navegador, publicar) es pregunta sempre. */
    fun canRemember(autoApproveAllowed: Boolean?, forced: Boolean): Boolean = !forced && autoApproveAllowed != false
}

data class ApproveReq(
    val key: String, val callId: String, val name: String, val args: String,
    /** Es pot recordar per al projecte: el servidor ho permet (auto_approve_allowed) i no és una pregunta forçada. */
    val canRemember: Boolean = true,
    /** Per què es pregunta (navegador: «acció irreversible»…), si el servidor ho diu. */
    val reason: String = "",
)

data class CheckpointInfo(val seq: Int, val op: String, val path: String, val at: String)

/** Parseja la llista de /api/checkpoints (pura: testeable sense servidor ni
 *  org.json — els unit tests JVM no tenen el stub d'Android).
 *  Només entén la forma del servidor: array d'objectes plans amb valors
 *  string (amb escapaments \" \\ /) o enters. Prou per a checkpoints. */
fun parseCheckpoints(json: String): List<CheckpointInfo> {
    val objs = splitObjects(json.trim().removePrefix("[").removeSuffix("]"))
    return objs.map { o ->
        val m = parseFlat(o)
        CheckpointInfo(m["seq"]?.toIntOrNull() ?: 0, m["op"] ?: "", m["path"] ?: "", m["at"] ?: "")
    }
}

private fun splitObjects(s: String): List<String> {
    val out = mutableListOf<String>()
    var depth = 0
    var instr = false
    var esc = false
    var start = -1
    for (i in s.indices) {
        val c = s[i]
        if (instr) {
            if (esc) esc = false else if (c == '\\') esc = true else if (c == '"') instr = false
        } else {
            when (c) {
                '"' -> instr = true
                '{' -> { if (depth++ == 0) start = i }
                '}' -> { if (--depth == 0 && start >= 0) { out.add(s.substring(start, i + 1)); start = -1 } }
            }
        }
    }
    return out
}

private fun parseFlat(obj: String): Map<String, String> {
    val m = mutableMapOf<String, String>()
    var i = obj.indexOf('{') + 1
    while (i < obj.length) {
        while (i < obj.length && (obj[i].isWhitespace() || obj[i] == ',' || obj[i] == '}')) i++
        if (i >= obj.length || obj[i] != '"') break
        val (key, ni) = readStr(obj, i)
        i = ni
        while (i < obj.length && (obj[i].isWhitespace() || obj[i] == ':')) i++
        if (i < obj.length && obj[i] == '"') {
            val (v, nj) = readStr(obj, i)
            m[key] = v
            i = nj
        } else {
            val j = i
            while (i < obj.length && obj[i] !in ",}") i++
            m[key] = obj.substring(j, i).trim()
        }
    }
    return m
}

private fun readStr(s: String, from: Int): Pair<String, Int> {
    val b = StringBuilder()
    var i = from + 1
    while (i < s.length) {
        val c = s[i]
        if (c == '\\' && i + 1 < s.length) {
            b.append(s[i + 1])
            i += 2
        } else if (c == '"') {
            return b.toString() to i + 1
        } else {
            b.append(c)
            i++
        }
    }
    return b.toString() to i
}

/** Esdeveniment SSE del servidor. */
data class SseEvent(val name: String, val data: String)

/** Descoberta del contracte compartit del servei. */
data class ServiceHealth(
    val status: String = "",
    val protocol: String = "",
    val instanceId: String = "",
    val capabilities: Map<String, Boolean> = emptyMap(),
    /** Com es pot trobar el servidor, si el servidor ho diu. */
    val net: ServerNetInfo? = null,
) {
    /** La cua v2 només s'activa quan el servidor anuncia les dues peces. */
    fun supportsV2RunsEvents(): Boolean =
        status == "ok" && capabilities["runs"] == true && capabilities["events"] == true

    /**
     * Interaccions v2 només són segures si el servidor conserva el payload
     * estructurat (key/call_id/options), no només el text d'activitat.
     * Mantinguem la via legacy sencera mentre aquesta capacitat no hi sigui.
     */
    fun supportsV2Interactive(): Boolean =
        status == "ok" && capabilities["runs"] == true &&
            capabilities["durable_events"] == true &&
            (capabilities["events"] == true || capabilities["event_stream"] == true) &&
            capabilities["interactive_events"] == true
}

/** On més es pot trobar el servidor: la IP de la LAN i el domini del túnel. */
data class ServerNetInfo(
    val publicHost: String = "",
    val lanIps: List<String> = emptyList(),
)

data class RunV2(
    val id: Long = 0L,
    val state: String = "",
    val session: String = "",
    val workspace: String = "",
    val error: String = "",
    /** Cursor del registre en el moment d'encuar (només submitRun). */
    val cursor: Long = 0L,
    val startedAt: String = "",
    val finishedAt: String = "",
)

data class DurableEvent(
    val id: Long = 0L,
    val sessionId: String = "",
    val runId: Long = 0L,
    val kind: String = "",
    val text: String = "",
    /** JSON estructurat d'una aprovació/pregunta, si el servidor l'envia. */
    val payload: String = "",
    val at: String = "",
)

/** Extreu el payload d'una interacció durable en qualsevol forma compatible. */
fun structuredInteractivePayload(eventJson: String): String {
    fun objectOf(text: String): JsonObject? =
        try { GregalJson.parseToJsonElement(text) as? JsonObject } catch (_: Exception) { null }
    val e = objectOf(eventJson) ?: return ""
    fun objectWithKey(value: JsonElement?): JsonObject? {
        val o = when {
            value is JsonObject -> value
            value is JsonPrimitive && value.isString -> objectOf(value.content)
            else -> null
        } ?: return null
        for (key in listOf("payload", "interaction", "data")) {
            objectWithKey(o[key])?.let { return it }
        }
        return o.takeIf { it.str("key").isNotBlank() }
    }
    for (key in listOf("payload", "data", "details", "interaction", "meta")) {
        objectWithKey(e[key])?.let { return it.toString() }
    }
    if (e.str("key").isNotBlank()) {
        val out = linkedMapOf<String, JsonElement>("key" to JsonPrimitive(e.str("key")))
        for (key in listOf("call_id", "name", "args", "query", "options")) {
            e[key]?.let { out[key] = it }
        }
        return JsonObject(out).toString()
    }
    return objectWithKey(JsonPrimitive(e.str("text")))?.toString() ?: ""
}

data class EventsPage(
    val events: List<DurableEvent> = emptyList(),
    val cursor: Long = 0L,
    val next: Long = 0L,
)

/** Parser SSE pur (testeable sense Android). */
object SseParser {
    /**
     * Consumeix un tros de text i retorna els events complets (separats per
     * línia en blanc). `carry` és el resto incomplet de la crida anterior.
     */
    fun feed(chunk: String, carry: String): Pair<List<SseEvent>, String> {
        val buf = carry + chunk
        val events = mutableListOf<SseEvent>()
        var ev = ""
        var data = StringBuilder()
        var start = 0
        var i = 0
        var lastEnd = 0
        while (i < buf.length) {
            val nl = buf.indexOf('\n', i)
            if (nl < 0) break
            val line = buf.substring(i, nl).trimEnd('\r')
            i = nl + 1
            if (line.isEmpty()) {
                if (ev.isNotEmpty() && data.isNotEmpty()) {
                    events += SseEvent(ev, data.toString())
                }
                ev = ""
                data = StringBuilder()
                lastEnd = i
            } else if (line.startsWith("event:")) {
                ev = line.substringAfter("event:").trim()
            } else if (line.startsWith("data:")) {
                data.append(line.substringAfter("data:").trim())
            }
        }
        start = lastEnd
        return events to buf.substring(start)
    }
}

/** Construeix la base URL normalitzada. */
fun baseUrlOf(host: String, port: String): String {
    val h = host.trim().trimEnd('/').ifEmpty { "127.0.0.1" }
    val p = port.trim()
    // Un servidor a internet va per HTTPS al port de sempre (443), darrere
    // del proxy: «https://vents.exemple.cat» no ha de convertir-se en
    // «https://vents.exemple.cat:8097». El port per defecte (8097) només val
    // per a l'http de casa.
    val scheme = when {
        h.startsWith("https://", ignoreCase = true) -> "https"
        h.startsWith("http://", ignoreCase = true) -> "http"
        isPublicDomain(h) -> "https"
        else -> "http"
    }
    val bare = h.substringAfter("://")
    if (bare.substringAfterLast(']').contains(':')) return "$scheme://$bare" // ja porta port
    return if (scheme == "https") {
        if (p.isEmpty() || p == "8097" || p == "443") "https://$bare" else "https://$bare:$p"
    } else {
        "http://$bare:" + p.ifEmpty { "8097" }
    }
}

/**
 * Un nom de domini públic (vents.exemple.cat), no una adreça IP ni un nom de
 * la xarxa de casa (localhost, pc.local, nas.lan): a aquests no se'ls pot
 * demanar HTTPS, a un domini públic sí.
 */
internal fun isPublicDomain(host: String): Boolean {
    val h = host.substringAfter("://").substringBefore('/').substringBefore(':').lowercase()
    if (h.isEmpty() || !h.contains('.') || h == "localhost") return false
    if (h.all { it.isDigit() || it == '.' }) return false
    val tld = h.substringAfterLast('.')
    return tld !in setOf("local", "lan", "home", "internal", "localdomain", "arpa") && tld.any { it.isLetter() }
}

/** Qui hi ha darrere la connexio (GET /api/me). */
data class MeInfo(
    val user: String = "",
    val home: String = "",
    val admin: Boolean = false,
    val roots: List<String> = emptyList(),
    /** Servidor sense comptes: no hi ha nom de compte. */
    val local: Boolean = false,
    /** La foto de l'avatar (/api/profile/photo?v=…), o buit sense foto. */
    val photo: String = "",
)

/**
 * Tradueix un error de connexió del proveïdor (text cru que desa el servidor)
 * a una frase que una persona entén: què ha passat i què fer-hi. La mateixa
 * taula existeix al backend Go i a la web. Res conegut es toca.
 */
fun friendlyRunError(raw: String): String {
    val e = raw.trim()
    if (e.isEmpty()) return e
    val l = e.lowercase()
    val host = hostDeError(e)
    return when {
        "no such host" in l || "dns" in l ->
            if (host.isNotEmpty()) "No s'ha pogut arribar al proveïdor: el dispositiu no resol l'adreça $host. Comprova que hi ha internet i torna-ho a provar."
            else "No s'ha pogut arribar al proveïdor: no es resol la seva adreça. Comprova que hi ha internet i torna-ho a provar."
        "connection refused" in l -> "No s'ha pogut arribar al proveïdor (connexió refusada). Pot ser un tall puntual: torna-ho a provar més tard."
        "context deadline exceeded" in l || "client.timeout" in l || "timeout" in l -> "El proveïdor ha trigat massa a respondre. Torna-ho a provar: si continua així, pot estar saturat."
        "certificate" in l || "x509" in l -> "El proveïdor presenta un certificat que no es confia. Comprova la data/hora del dispositiu."
        "401" in l || "unauthorized" in l -> "El proveïdor ha rebutjat la clau (401). Revisa la clau API a la configuració."
        "429" in l || "too many requests" in l -> "El proveïdor ha limitat les peticions (429). Espera una mica i torna-ho a provar."
        "no route to host" in l || "network is unreachable" in l -> "No hi ha ruta cap al servidor. Comprova que hi ha internet i torna-ho a provar."
        l == "eof" || l.endsWith("eof") -> "La connexió amb el proveïdor s'ha tallat a mig camí. Torna-ho a provar."
        else -> e
    }
}

/** Extreu l'host de l'error de transport ("dial tcp: lookup HOST:"). */
private fun hostDeError(e: String): String {
    val i = e.indexOf("lookup ")
    if (i < 0) return ""
    val rest = e.substring(i + "lookup ".length)
    val end = rest.indexOfFirst { it == ':' || it == ' ' }
    return if (end > 0) rest.substring(0, end) else rest
}


/**
 * Nom curt del servidor desat per a la capçalera («Mòbil» o el domini):
 * una IP literal, localhost o el loopback de l'emulador no són un nom i
 * queden buits perquè la UI mostri «Servidor».
 */
internal fun displayServerName(host: String): String {
    val bare = host.trim().substringAfter("://").substringBefore('/').substringBefore('@').substringBefore(':').lowercase()
    if (bare.isEmpty() || bare == "localhost" || bare == "localhost.localdomain") return ""
    if (bare == "127.0.0.1" || bare == "::1" || bare == "[::1]") return ""
    if (bare.all { it.isDigit() || it == '.' } && bare.any { it.isDigit() }) return ""
    if (bare.all { it.isDigit() || it == '.' || it == ':' || it == '[' || it == ']' }) return ""
    return host.trim().substringAfter("://").substringBefore('/').substringBefore('@').substringBefore(':')
}

/**
 * El mode que es veu (com la web i el TUI, agent/access.go): Pregunta
 * ("chat"), Planifica ("plan") o Actua ("act"). inspect es mostra com a
 * Pregunta; goal com a Planifica; code, autonomous i debug com a Actua.
 */
fun uiModeOf(mode: String): String = when (mode) {
    "chat", "inspect" -> "chat"
    "plan", "goal" -> "plan"
    else -> "act"
}

/** Els tres permisos d'Actua, en l'ordre del menú. */
val ACCESSES = listOf("ask", "edits", "full")

/** «Només lectura»: el primer permís del menú, el més prudent (mode chat). */
const val READ_ONLY = "readonly"

/** El menú de permisos del compositor de Codi: només lectura i els tres d'Actua. */
val PERM_CHOICES = listOf(READ_ONLY) + ACCESSES

/** El permís que el menú marca: només lectura si el mode és de lectura; si no, el d'Actua. */
fun permSelected(mode: String, access: String): String = if (uiModeOf(mode) == "chat") READ_ONLY else access

/**
 * El que cal enviar en triar un permís, en ordre (com la web): només lectura
 * → mode chat; qualsevol altre des de només lectura → primer mode act i
 * després el permís; si no, només el permís.
 */
fun permSteps(mode: String, pick: String): List<Pair<String, String>> = when {
    pick == READ_ONLY -> listOf("mode" to "chat")
    uiModeOf(mode) == "chat" -> listOf("mode" to "act", "access" to pick)
    else -> listOf("access" to pick)
}

/** «Planifica primer»: encès → plan; apagat → act. */
fun planFirstTarget(mode: String): String = if (uiModeOf(mode) == "plan") "act" else "plan"


// --- Carpeta de treball (on treballen els vents) ---

/** Un projecte recordat pel servidor (/api/workspaces). */
data class WorkspaceInfo(
    val path: String = "",
    val name: String = "",
    val last: Long = 0L,
    /** La carpeta ja no hi és al disc: es pot oblidar però no obrir. */
    val missing: Boolean = false,
)

/** On treballa la sessió ara mateix i quins projectes té a mà. */
data class WorkspacesInfo(
    val current: String = "",
    val project: String = "",
    val branch: String = "",
    val list: List<WorkspaceInfo> = emptyList(),
    val stack: String = "",
)

// --- Previsualització de la feina (webs fetes pels vents) ---

/** Un fitxer HTML de la carpeta de treball que es pot obrir al mòbil. */
data class PreviewWeb(val path: String = "", val name: String = "", val size: Long = 0, val mtime: String = "")

/** Resposta de /api/preview: on es treballa i què s'hi pot veure. */
data class PreviewInfo(
    val root: String = "",
    val base: String = "",
    val index: String = "",
    val webs: List<PreviewWeb> = emptyList(),
)

/** Un subdirectori del navegador de carpetes (/api/dirs). */
data class DirEntry(val name: String, val path: String, val git: Boolean = false)

/** Contingut d'una carpeta al navegador: subdirectoris, pare i arrels. */
data class DirsInfo(
    val path: String = "",
    val name: String = "",
    val git: Boolean = false,
    val parent: String = "",
    val home: String = "",
    val roots: List<String> = emptyList(),
    val dirs: List<DirEntry> = emptyList(),
    val hidden: Int = 0,
    val truncated: Boolean = false,
)

/**
 * El camí com el vol veure una persona: la carpeta de casa com a `~` i, si
 * és molt llarg, el principi mossegat. Serveix per a la targeta de la carpeta
 * actual, on l'espai és just i el que importa és el final del camí.
 */
fun camiCurt(path: String, home: String = "", maxim: Int = 42): String {
    if (path.isBlank()) return ""
    var p = path
    if (home.isNotBlank() && p.startsWith(home)) p = "~" + p.removePrefix(home)
    if (p.length <= maxim) return p
    // Sense el separador final, que si no seria l'únic tall i deixaria «…/».
    val cua = p.trimEnd('/', '\\').takeLast(maxim - 1)
    // Tallat per un separador es llegeix com a carpetes senceres, no com un tros de nom.
    val tall = cua.indexOfFirst { it == '/' || it == '\\' }
    return "…" + if (tall > 0) cua.substring(tall) else cua
}


/**
 * Comprova el que el servidor tornarà a comprovar (internal/web/serve.go,
 * `providerAction` `add`): nom amb lletres, digits, guions i guions baixos,
 * i URL http(s). Es fa aquí perquè l'error surti a l'instant, sense anar i
 * tornar, i perquè el botó no es pugui prémer amb dades impossibles.
 * Torna la clau del missatge, o null si tot està bé.
 */
fun problemaProveidor(nom: String, url: String): String? {
    val n = nom.trim()
    if (n.isEmpty()) return "app.setup.errName"
    if (!Regex("^[A-Za-z0-9_-]+$").matches(n)) return "app.setup.errNameChars"
    val u = url.trim().trimEnd('/')
    if (u.isEmpty()) return "app.setup.errUrl"
    if (!u.startsWith("http://") && !u.startsWith("https://")) return "app.setup.errUrlScheme"
    return null
}
