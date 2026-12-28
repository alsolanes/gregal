package xyz.solanes.gregal

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import org.json.JSONArray
import org.json.JSONObject

/**
 * Vents de Gregal: companions personals amb nom de vent, color, cara i veu.
 *
 * El catàleg ve del backend (GET /api/winds); aquí hi ha el parseig
 * (testejat per WindModeTest) i els noms de vents suggerits per al creador.
 */

/**
 * Sondeig conscient del cicle de vida: `poll` corre només mentre la
 * pantalla és visible (STARTED). Abans cada pantalla tenia el seu
 * `LaunchedEffect { while(true) { …; delay(N) } }` que mai no s'aturava:
 * amb l'app en segon pla la ràdio seguia picant el servidor cada pocs
 * segons. Aquí el bucle es cancel·la en sortir de primer pla i es reprèn
 * (amb una passada immediata) en tornar-hi.
 */
@Composable
internal fun LifecyclePoll(vararg keys: Any?, poll: suspend () -> Unit) {
    val owner = LocalLifecycleOwner.current
    LaunchedEffect(owner, *keys) {
        owner.repeatOnLifecycle(Lifecycle.State.STARTED) {
            poll()
        }
    }
}

/**
 * Rellotge quiet: `now` només avança mentre `active` és cert. Un
 * `while(true) delay(1000)` que no acaba mai mantenia la UI recomposant
 * cada segon encara que res no es mogués (CapHero de nit, progrés d'un
 * torn aturat…). Aquí el tic-tac viu només mentre cal mesurar temps;
 * en repòs l'hora es congela i la composició queda quieta.
 */
@Composable
internal fun quietNow(active: Boolean): Long {
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    if (active) {
        LaunchedEffect(Unit) {
            while (true) {
                kotlinx.coroutines.delay(1000)
                now = System.currentTimeMillis()
            }
        }
    }
    return now
}

/** Un vent del catàleg: id, nom, color (#RRGGBB), rol de la UI i cara. */
data class Wind(
    val id: String,
    val name: String,
    val color: String,
    val role: String,
    val style: String = "pso",
    val persona: String = "",
    /** Especialitat dins una colla ("shopping", "frontend"…); objecte d'ofici per a la cara. */
    val specialty: String = "",
    /** L'objecte d'ofici que duu ("research", "tech"…): manen el specialty i la inferència del rol del servidor. */
    val kit: String = "",
    /** Colla a què pertany ("daily", "data", "software"); buit si és un vent propi. */
    val squad: String = "",
    /** "off": el vent no s'ofereix a fer seguiments pel seu compte. */
    val followups: String = "on",
    /** El paquet d'avatar propi ("cares", "esperit", "cap", "rosa"; buit és Cares): mana només amb el tema «free». */
    val avatar: String = "",
    /** La foto que la persona hi ha posat (/api/winds/photo?wind=…&v=…), o buit: la cara dibuixada. */
    val photo: String = "",
    /** A recreated wind can have the same ID as the one that owned a draft. */
    val created: String = "",
) {
    /** Color ARGB per a Compose. */
    val argb: Long get() = run {
        val hex = color.removePrefix("#")
        val v = if (hex.matches(Regex("[0-9a-fA-F]{6}"))) hex else "FF9F00"
        (0xFF000000L or v.toLong(16))
    }

    /** L'estil de cara per a WindFace; l'objecte d'ofici (kit) manen el specialty i la inferència del rol. */
    val faceStyle: WindStyle get() = windStyleOf(style).copy(kit = if (kit.isNotBlank()) kit else if (specialty.isNotBlank()) specialty else inferKit(role),
        pack = avatar, character = studioCharacter(name), bearing = windDirection(id, name), windId = windId(id, name))

    companion object {
        fun parse(raw: String): List<Wind> = parseRoster(JSONObject(raw))

        internal fun parseRoster(o: JSONObject): List<Wind> {
            val a = o.optJSONArray("winds") ?: JSONArray()
            return (0 until a.length()).mapNotNull { i ->
                val w = a.optJSONObject(i) ?: return@mapNotNull null
                Wind(w.optString("id"), w.optString("name"), w.optString("color"), w.optString("role"), w.optString("style").ifBlank { "pso" }, w.optString("persona"), w.optString("specialty"), w.optString("kit"), w.optString("squad"), w.optString("followups").ifBlank { "on" }, w.optString("avatar"), w.optString("photo"), w.optString("created"))
            }
        }
    }
}

/**
 * Torn en directe d'un xat o d'una rotllana tal com l'observa l'app: l'última
 * fase del servidor, si ja arriba text i quantes veus han parlat. Només viu
 * mentre el torn és en marxa; la cara la tradueix amb windMoodOf.
 */
data class WindLive(
    val phase: String = "waiting", val writing: Boolean = false, val voices: Int = 1,
    val startedAt: Long = System.currentTimeMillis(), val lastEventAt: Long = startedAt,
    val tool: String = "", val step: Int = 0, val receivedText: Boolean = false, val speaker: String = "",
    /** Tempesta: l'estat de cada agent mentre treballen (buit en un torn normal). */
    val tempesta: List<TempestaAgent> = emptyList(),
    /** Els vents que l'eina wind consulta ara (163); buit si no en pregunta cap de concret. */
    val asking: List<Wind> = emptyList(),
    val draftChars: Int = 0,
) {
    val mood: WindMood get() = if (phase == "tool" && tool.isNotBlank()) {
        windMoodOf(state = "working", activity = tool, writing = writing, voices = voices)
    } else windMoodOf(phase = phase, writing = writing, voices = voices)
}

/** Only report server-observed stages; no fabricated percentages or queue position. */
internal fun windProgressLabel(lang: String, live: WindLive): String {
    val en = lang == "en"
    if (live.writing) return if (en) "Receiving the reply" else "Rebent la resposta"
    if (live.phase == "tool" && live.tool.lowercase() == "wind" && live.asking.isNotEmpty()) {
        return if (live.asking.size == 1) tr(lang, "app.vents.askingWind", live.asking[0].name)
        else tr(lang, "app.vents.askingWinds", live.asking.size)
    }
    if (live.phase == "tool") return when (live.tool.lowercase()) {
        "bash", "shell" -> if (en) "Running a command" else "Executant una ordre"
        "read", "read_file", "ls" -> if (en) "Reading the project" else "Llegint el projecte"
        "grep", "search", "search_files" -> if (en) "Searching the project" else "Cercant al projecte"
        "edit", "write", "patch", "write_file" -> if (en) "Updating files" else "Modificant fitxers"
        "web_search" -> if (en) "Searching the web" else "Cercant al web"
        "web_fetch" -> if (en) "Reading a source" else "Llegint una font"
        "browser", "viewer" -> if (en) "Browsing" else "Navegant"
        "publish" -> if (en) "Publishing the site" else "Publicant la web"
        "glob" -> if (en) "Listing project files" else "Llistant els fitxers del projecte"
        "remind", "remind_edit", "remind_list" -> if (en) "Scheduling a reminder" else "Programant un recordatori"
        "watch" -> if (en) "Setting up a watch" else "Preparant una vigilància"
        "calendar" -> if (en) "Checking the calendar" else "Mirant el calendari"
        "mail" -> if (en) "Checking mail" else "Mirant el correu"
        "wind", "delegate" -> if (en) "Asking a specialist" else "Consultant un especialista"
        else -> if (en) "Using a tool" else "Executant una eina"
    }
    return when (live.phase) {
        "waiting", "queued" -> if (en) "Waiting for the server" else "Esperant el servidor"
        "choosing" -> if (en) "Choosing who responds" else "Triant qui respon"
        "preparing" -> if (en) "Preparing the turn" else "Preparant el torn"
        "responding" -> if (en) "Receiving the reply" else "Rebent la resposta"
        "retry" -> if (en) "Retrying the model connection" else "Reintentant la connexió amb el model"
        "thinking", "model" -> if (en) "Waiting for the model's response" else "Esperant la resposta del model"
        "searching" -> if (en) "Searching the web" else "Cercant al web"
        "browsing" -> if (en) "Reading sources" else "Llegint fonts"
        "scheduling" -> if (en) "Scheduling a reminder" else "Programant un avís"
        "preparing_tool", "refocusing" -> TurnTraceLogic.nowLabel(lang, null, live)
        "tool_done" -> if (en) "Reviewing the result" else "Revisant el resultat"
        else -> if (en) "Turn in progress" else "Torn en curs"
    }
}

/**
 * El que val la pena dir a la persona mentre el vent treballa: cercar, llegir
 * fonts, programar un avís o fer servir una eina. Esperar el model, preparar el
 * torn o rebre la resposta no ho són: ja ho diuen la cara i «X hi pensa…».
 * null: no cal cap franja.
 */
internal fun windVisibleWork(lang: String, live: WindLive): String? {
    if (live.writing) return null
    if (live.phase == "tool") return windProgressLabel(lang, live)
    if (live.phase == "preparing_tool" || live.phase == "refocusing") return TurnTraceLogic.nowLabel(lang, null, live)
    return when (live.phase) {
        "searching", "browsing", "scheduling", "retry" -> windProgressLabel(lang, live)
        else -> null
    }
}

/**
 * Només si fa estona que no arriba res: «Sense novetats des de fa 35 s».
 * El servidor envia un batec cada 10 s, així que 30 s volen dir que tres
 * batecs seguits no han arribat: un tall de debò, no una eina lenta.
 */
internal const val WIND_STALL_SECONDS = 30

internal fun windStallNote(lang: String, live: WindLive, now: Long): String? {
    if (live.lastEventAt <= 0) return null
    val silent = (now - live.lastEventAt).coerceAtLeast(0) / 1000
    return if (silent >= WIND_STALL_SECONDS) (if (lang == "en") "No new activity for ${silent}s" else "Sense novetats des de fa ${silent}s") else null
}

internal fun windProgressTiming(lang: String, live: WindLive, now: Long): String {
    val elapsed = ((now - live.startedAt).coerceAtLeast(0) / 1000)
    val silent = ((now - live.lastEventAt).coerceAtLeast(0) / 1000)
    val time = "${elapsed / 60}:" + (elapsed % 60).toString().padStart(2, '0')
    val step = if (live.step > 0) (if (lang == "en") " · Step ${live.step}" else " · Pas ${live.step}") else ""
    val quiet = if (silent >= WIND_STALL_SECONDS) (if (lang == "en") " · No new activity for ${silent}s" else " · Sense novetats des de fa ${silent}s") else ""
    return time + step + quiet
}

internal fun WindNovetat.forThread(windId: String, thread: String): Boolean =
    wind == windId && (session.isBlank() || session == thread) && WindNotifications.targetOf(this) == "wind:$windId"

/**
 * Veus proactives (cor, recordatoris) que encara no has obert. Un vent hi és
 * fins que n'obres el xat. La primera vegada només compta l'últim dia, perquè
 * un historial vell no desperti tota la colla. Les llegides en un altre lloc
 * (fil obert al web o a un altre mòbil, «Avui») ja no compten (B7).
 */
object WindNewsLogic {
    const val FIRST_RUN_WINDOW = 86_400L
    fun unseen(novetats: List<WindNovetat>, seen: Map<String, Long>, floor: Long): Set<String> =
        pending(novetats, seen, floor).map { it.wind }.toSet()

    /**
     * Les mateixes veus que [unseen], però amb quants missatges pendents té
     * cadascuna: un punt al costat d'una fila diu «hi ha alguna cosa», un 3
     * diu quanta. El servidor ja envia un element per veu, així que comptar-los
     * no costa cap crida més.
     */
    fun unseenCounts(novetats: List<WindNovetat>, seen: Map<String, Long>, floor: Long): Map<String, Int> =
        pending(novetats, seen, floor).groupingBy { it.wind }.eachCount()

    /** Clau d'una novetat pendent: l'id (B7) o, en un servidor antic, vent i hora. */
    fun keys(novetats: List<WindNovetat>, seen: Map<String, Long>, floor: Long): Set<String> =
        pending(novetats, seen, floor).map(::key).toSet()

    /** Les pendents que no hi eren a la lectura d'abans; cap si encara no n'hi havia hagut cap ([known] null). */
    fun arrived(novetats: List<WindNovetat>, seen: Map<String, Long>, floor: Long, known: Set<String>?): List<WindNovetat> =
        if (known == null) emptyList() else pending(novetats, seen, floor).filter { key(it) !in known }

    internal fun pending(novetats: List<WindNovetat>, seen: Map<String, Long>, floor: Long) =
        novetats.filter { !it.read && it.wind.isNotBlank() && it.ts > maxOf(seen[it.session.ifBlank { it.wind }] ?: 0L, floor) }

    private fun key(n: WindNovetat) = n.id.ifBlank { n.wind + ":" + n.ts }
}

/**
 * El text de la insígnia: 1-9 tal qual, «9+» a partir de deu, i buit si no hi
 * ha res pendent (les files sense res pendent no duen insígnia).
 */
/** The row of the chat list where a notice can be read: a code conversation, a topic or the chat of its wind. */
internal fun noticeRowKey(n: WindNovetat, shownThread: String): String = when {
    n.conversation.isNotBlank() -> "code:" + n.conversation
    n.session.isBlank() || n.session == shownThread -> "wind:" + n.wind
    else -> topicKey(n.wind, n.session)
}

internal fun unreadBadge(n: Int): String = when {
    n <= 0 -> ""
    n > 9 -> "9+"
    else -> n.toString()
}

/** Cossos de les peticions POST /api/winds i /api/winds/chat. */
object WindRequests {
    /** Un [avatar] buit no s'envia: el servidor conserva el que tenia el vent. */
    fun save(name: String, color: String, role: String, style: String = "pso", persona: String = "", id: String = "", avatar: String = ""): String =
        JSONObject().put("name", name).put("color", color).put("role", role).put("style", style)
            .put("persona", persona).apply { if (id.isNotEmpty()) put("id", id); if (avatar.isNotEmpty()) put("avatar", avatar) }.toString()

    /** [tempesta]: diversos vents alhora i una sola resposta (winds_tempesta.go).
     *  [autonomous]: «Treballa sol», sense demanar permís per a cada pas (WindAutonomy). Només s'envia quan és cert.
     *  [model]: el model triat al compositor per a aquest xat («provider/model»); buit = el per defecte
     *  dels vents, i llavors no s'envia (un servidor antic rebutja els camps que no coneix). */
    fun chat(windId: String, message: String, tempesta: Boolean = false, autonomous: Boolean = false, model: String = ""): String =
        JSONObject().put("wind", windId).put("message", message).apply {
            if (tempesta) put("tempesta", true)
            if (autonomous) put("autonomous", true)
            if (model.isNotBlank()) put("model", model)
        }.toString()

    /** Reprèn l'última resposta parcial del vent (sense text nou). */
    fun chatContinue(windId: String): String =
        JSONObject().put("wind", windId).put("message", "").put("continue", true).toString()
}

/** Plantilles de feina (estil Redde): el tema i la manera de ser ja vénen
 *  fets; l'usuari hi posa el nom i la carona. Textos a AppStrings
 *  (app.vents.tpl.<id>.*), paritat ca/en. */
object WindTemplates {
    data class Template(val id: String, val color: String, val style: String)

    val all = listOf(
        Template("recerca", "#A8CDE2", "pso"),
        Template("escriptura", "#E8AEC2", "pto"),
        Template("codi", "#BFCFA4", "esn"),
        Template("casa", "#EFC69A", "bsn"),
        Template("plans", "#EACF87", "msn"),
    )
}

/**
 * L'objecte d'ofici que duu un vent propi, endevinat del seu rol — les
 * mateixes paraules clau que el servidor (winds_kit.go), en català i anglès.
 * Conservador: si res no encaixa, cap objecte. Així el preview del creador i
 * la llista mostren la pilota o la proveta abans que el servidor digui res.
 */
object WindKit {
    private val keywords = linkedMapOf(
        "security" to listOf("seguretat", "security", "hack", "vulnerab", "privacitat", "privacy"),
        "music" to listOf("música", "musica", "music", "canç", "song", "disc", "concert", "banda", "guitarra"),
        "sports" to listOf("esport", "sport", "futbol", "fútbol", "football", "basket", "bàsquet", "pilota", "lliga", "barça", "barca", "goal", "partit"),
        "books" to listOf("llibre", "libro", "book", "novel", "lectura", "reading", "literatura", "poesia"),
        "shopping" to listOf("compress", "compra", "shopping", "botiga", "preu", "price"),
        "organisation" to listOf("organitza", "organiza", "organi", "agenda", "calendar", "planific"),
        "research" to listOf("recerca", "research", "ciència", "ciencia", "science", "experiment", "lab", "provet", "descobr", "discover", "investig"),
        "tech" to listOf("tecnolog", "technolog", "tech", "novetat", "gadget", "digital", "internet", "informàt", "informàtica", "software", "xip", "chip"),
        "frontend" to listOf("codi", "code", "programa", "program", "desenvolup", "develop", "app", "web", "frontend"),
        "security" to listOf("seguretat", "security", "hack", "vulnerab", "privacitat", "privacy"),
        "ml" to listOf("machine learning", "aprenentatge", "learning", "intel·ligència artificial", "inteligència artificial", "intel·ligencia", "model de llenguatge", "llm"),
        "testing" to listOf("testeig", "testing", "qualitat de codi", "qa "),
        "delivery" to listOf("entrega", "delivery", "enviaments", "shipping"),
    )

    /** El kit de l'ofici del rol, o "" si cap encaixa. */
    fun of(role: String): String {
        val r = " " + role.trim().lowercase() + " "
        for ((kit, words) in keywords) for (w in words) if (w in r) return kit
        return ""
    }
}

/** L'objecte d'ofici d'un vent propi segons el seu rol (vegeu WindKit). */
internal fun inferKit(role: String): String = WindKit.of(role)

/** Noms de vents suggerits al creador, amb color i cara proposades (paleta PICO-8). */
object WindSuggestions {
    data class Suggestion(val name: String, val color: String, val role: String, val style: String)

    val all = listOf(
        Suggestion("Marinada", "#EFC69A", "calma i benestar", "bsn"),
        Suggestion("Xaloc", "#EFA68F", "música i descobertes", "eto"),
        Suggestion("Tramuntana", "#A8CDE2", "idees i curiositat", "pso"),
        Suggestion("Mestral", "#BFCFA4", "aprendre plegats", "esn"),
        Suggestion("Llebeig", "#E8AEC2", "històries i cultura", "pto"),
        Suggestion("Gregal", "#C1B4DE", "el dia a dia", "mso"),
        Suggestion("Ponent", "#EACF87", "llibres i tardes", "msn"),
        Suggestion("Migjorn", "#9ED3C5", "natura i escapades", "bss"),
    )
}

/** Una rotllana: un xat de grup amb els vents que l'usuari triï. */
data class Rotllana(
    val id: String,
    val name: String,
    val members: List<String>,
)

/** Cossos de les peticions de rotllanes. */
object RotllanaRequests {
    fun save(name: String, members: List<String>): String =
        JSONObject().put("name", name).put("members", JSONArray(members)).toString()

    fun chat(rotllanaId: String, message: String, wind: String = ""): String =
        JSONObject().put("rotllana", rotllanaId).put("message", message).put("wind", wind).toString()

    /** Reprèn l'última resposta parcial de la rotllana (qui parla: wind). */
    fun chatContinue(rotllanaId: String, wind: String = ""): String =
        JSONObject().put("rotllana", rotllanaId).put("message", "").put("wind", wind).put("continue", true).toString()

    fun parse(raw: String): List<Rotllana> {
        val o = JSONObject(raw)
        val a = o.optJSONArray("rotllanes") ?: JSONArray()
        return (0 until a.length()).mapNotNull { i ->
            val r = a.optJSONObject(i) ?: return@mapNotNull null
            val m = r.optJSONArray("members") ?: JSONArray()
            Rotllana(r.optString("id"), r.optString("name"), (0 until m.length()).map { m.optString(it) })
        }
    }
}

/** Un vent que ja existeix i encaixa amb l'encàrrec (porta la seva memòria). */
data class CrewReuse(val id: String, val name: String, val role: String, val why: String)

/** Un especialista nou per a l'encàrrec, amb color, cara i ofici propis. */
data class CrewNew(val name: String, val role: String, val kit: String, val persona: String, val why: String, val color: String, val style: String) {
    val wind: Wind get() = Wind("", name, color, role, style, specialty = kit)
    fun json(): JSONObject = JSONObject().put("name", name).put("role", role).put("kit", kit)
        .put("persona", persona).put("why", why).put("color", color).put("style", style)
}

/** Proposta de colla per a un encàrrec (POST /api/winds/crew/propose). */
data class CrewProposal(val plan: String, val reuse: List<CrewReuse>, val create: List<CrewNew>) {
    companion object {
        fun parse(o: JSONObject): CrewProposal {
            val r = o.optJSONArray("reuse") ?: JSONArray()
            val c = o.optJSONArray("create") ?: JSONArray()
            return CrewProposal(
                o.optString("plan"),
                (0 until r.length()).mapNotNull { i -> r.optJSONObject(i)?.let { CrewReuse(it.optString("id"), it.optString("name"), it.optString("role"), it.optString("why")) } },
                (0 until c.length()).mapNotNull { i -> c.optJSONObject(i)?.let {
                    CrewNew(it.optString("name"), it.optString("role"), it.optString("kit"), it.optString("persona"), it.optString("why"), it.optString("color"), it.optString("style"))
                } },
            )
        }
    }
}

/** Una conversa amb un vent, de la llista de recents (`/api/winds/threads`). `at` és RFC 3339. */
@kotlinx.serialization.Serializable
data class WindThread(
    val wind: String, val name: String, val title: String = "", val at: String = "", val msgs: Int = 0,
    val project: String = "", val requests: Int = 0,
    @kotlinx.serialization.SerialName("web_title") val webTitle: String = "",
)

/** Una sessió (fil) d'un vent: títol, missatges i marca de temps, com les converses del xat general. */
data class WindSessionInfo(
    val name: String,
    val title: String,
    val msgs: Int,
    val whenText: String,
    val current: Boolean,
)

/**
 * On va la ratlla «Nous» de cada vent: el primer dels missatges que no havies
 * vist en obrir-lo. Es fixa una sola vegada per obertura i amb el fil que torna
 * el servidor (la còpia del mòbil encara no té les novetats); les recàrregues
 * de després (en acabar un torn, en tornar la xarxa) no la mouen.
 */
internal class WindNewMarks {
    private val unread = mutableMapOf<String, Int>()
    val at = kotlinx.coroutines.flow.MutableStateFlow<Map<String, Int>>(emptyMap())
    fun opened(id: String, unread: Int) {
        if (unread > 0) this.unread[id] = unread else this.unread -= id
        at.value -= id
    }
    fun pending(id: String) = id in unread
    /** [serverCount]: els missatges del fil del servidor, sense els que esperen a sortir. */
    fun fromServer(id: String, serverCount: Int) {
        val n = unread.remove(id) ?: return
        at.value += id to (serverCount - n).coerceAtLeast(0)
    }
    fun settle(id: String) { unread -= id }
}
