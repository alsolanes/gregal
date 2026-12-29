package xyz.solanes.gregal

import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Build
import androidx.compose.material.icons.rounded.MenuBook
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.ForkRight
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.OpenInBrowser
import androidx.compose.material.icons.rounded.Lightbulb
import androidx.compose.material.icons.rounded.Schedule
import androidx.compose.material.icons.rounded.Science
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Terminal
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/*
 * El punt que respira mentre un vent treballa i, si el toques, el que ha anat
 * fent en aquest torn: el que ha pensat, cada eina amb els seus arguments i el
 * resultat, i el text que ha escrit. Les dades venen del flux del torn
 * (events `trace` i, amb un servidor antic, només `activity`); es desen a
 * memòria per missatge perquè «N passos» el torni a obrir després.
 */

enum class TraceKind { Thinking, Tool, Text }

/** Una cosa que ha fet el vent dins del torn. [text]: el raonament, el resultat de l'eina o el començament del text. */
data class TraceItem(
    val key: String,
    val kind: TraceKind,
    val tool: String = "",
    val args: String = "",
    val text: String = "",
    val state: StepState = StepState.Running,
    val step: Int = 0,
)

/** El rastre d'un torn. [rich]: el servidor envia `trace` (les eines de l'`activity` ja no compten). */
data class TurnTrace(val id: Long, val items: List<TraceItem> = emptyList(), val rich: Boolean = false, val seq: Int = 0) {
    /** Entrades desplegables. El comptador de passos només compta [tools]. */
    val steps: Int get() = items.count { it.kind != TraceKind.Text }
    /** Les crides a eines: el que diu «N passos», com la feina desada d'una resposta (i la web). */
    val tools: Int get() = items.count { it.kind == TraceKind.Tool }
    val running: TraceItem? get() = items.lastOrNull()?.takeIf { it.state == StepState.Running }
}

/**
 * La feina desada amb una resposta (servidor: winds_work.go): quant ha trigat,
 * quantes eines ha cridat i les últimes amb els arguments i el resultat
 * retallats. Fa que «Ha treballat 12s · 6 passos» surti també després de
 * tornar a obrir el xat o des d'un altre dispositiu.
 */
data class MsgWork(val ms: Long, val total: Int, val steps: List<MsgWorkStep> = emptyList())
data class MsgWorkStep(val tool: String, val args: String = "", val result: String = "", val failed: Boolean = false)

object TurnTraceLogic {
    /** El raonament que es guarda per bloc (el servidor ja en limita 8 KB per pas). */
    const val THINK_MAX = 8000
    /** El text de la resposta només s'ensenya per situar-se: el començament. */
    const val TEXT_PREVIEW = 140

    fun start(now: Long = System.currentTimeMillis()) = TurnTrace(now)

    /** On es desa el rastre d'una resposta acabada: el vent i el text de la resposta. */
    fun key(windId: String, reply: String): String = windId + "|" + reply.trim().hashCode()

    /** Un event del flux sobre el rastre. Torna la mateixa instància si no canvia res (no recompon). */
    fun reduce(t: TurnTrace, e: GregalApi.WindStreamEvent): TurnTrace = when (e) {
        is GregalApi.WindStreamEvent.Trace -> when (e.kind) {
            "thinking" -> thinking(t.copy(rich = true), e.text, e.step)
            "tool" -> toolStart(t.copy(rich = true), e)
            "tool_result" -> toolResult(t.copy(rich = true), e)
            else -> t
        }
        is GregalApi.WindStreamEvent.Activity -> when {
            t.rich -> t
            e.phase == "tool" && e.tool.isNotBlank() -> {
                val last = t.items.lastOrNull()
                if (last?.kind == TraceKind.Tool && last.state == StepState.Running && last.tool == e.tool) t
                else add(t, TraceItem("a${t.seq}", TraceKind.Tool, tool = e.tool, step = e.step))
            }
            e.phase == "tool_done" && e.tool.isNotBlank() -> {
                val i = t.items.indexOfFirst { it.kind == TraceKind.Tool && it.state == StepState.Running && it.tool == e.tool }
                if (i < 0) t else t.copy(items = t.items.toMutableList().also { it[i] = it[i].copy(state = StepState.Ok) })
            }
            else -> t
        }
        is GregalApi.WindStreamEvent.Token -> token(t, e.token)
        is GregalApi.WindStreamEvent.Phase -> close(t)
        else -> t
    }

    /**
     * Un event del rastre desat d'un encàrrec (GET /api/winds/encarrecs/trace).
     * Passa per [reduce], com el flux d'un torn, amb dues diferències: el
     * raonament d'un pas arriba sencer cada vegada que creix (substitueix el
     * d'aquell pas, no s'hi enganxa) i, com que un encàrrec fa molts trams, un
     * id de crida que ja hi és és una crida nova (el seu resultat va a l'última).
     */
    fun reduceStored(t: TurnTrace, e: GregalApi.WindStreamEvent.Trace): TurnTrace = when (e.kind) {
        "thinking" -> {
            val i = t.items.indexOfLast { it.kind == TraceKind.Thinking && it.step == e.step }
            val text = e.text.trimStart().take(THINK_MAX)
            when {
                i < 0 -> reduce(close(t), e)
                text.isBlank() || t.items[i].text == text -> t
                else -> t.copy(rich = true, items = t.items.toMutableList().also { it[i] = it[i].copy(text = text) })
            }
        }
        "tool" -> if (e.id.isNotBlank() && t.items.any { it.key == e.id }) reduce(t, e.copy(id = e.id + "~" + t.seq)) else reduce(t, e)
        "tool_result" -> {
            val key = t.items.lastOrNull { it.kind == TraceKind.Tool && (it.key == e.id || it.key.startsWith(e.id + "~")) }?.key
            reduce(t, if (key == null || key == e.id) e else e.copy(id = key))
        }
        else -> reduce(t, e)
    }

    /** En acabar el torn: res no queda «en marxa». */
    fun finish(t: TurnTrace): TurnTrace =
        if (t.items.none { it.state == StepState.Running }) t
        else t.copy(items = t.items.map {
            when {
                it.state != StepState.Running -> it
                it.kind == TraceKind.Tool && it.tool == "skill" -> it.copy(state = StepState.Failed)
                else -> it.copy(state = StepState.Ok)
            }
        })

    private fun add(t: TurnTrace, item: TraceItem): TurnTrace {
        val closed = close(t)
        return closed.copy(items = closed.items + item, seq = closed.seq + 1)
    }

    /** Tanca el bloc de pensament o de text obert (una eina en marxa no: la tanca el seu resultat). */
    private fun close(t: TurnTrace): TurnTrace {
        val last = t.items.lastOrNull() ?: return t
        if (last.kind == TraceKind.Tool || last.state != StepState.Running) return t
        return t.copy(items = t.items.dropLast(1) + last.copy(state = StepState.Ok))
    }

    private fun thinking(t: TurnTrace, text: String, step: Int): TurnTrace {
        if (text.isEmpty()) return t
        val last = t.items.lastOrNull()
        if (last?.kind == TraceKind.Thinking && last.state == StepState.Running) {
            if (last.text.length >= THINK_MAX) return t
            return t.copy(items = t.items.dropLast(1) + last.copy(text = (last.text + text).take(THINK_MAX)))
        }
        if (text.isBlank()) return t
        return add(t, TraceItem("k${t.seq}", TraceKind.Thinking, text = text.trimStart().take(THINK_MAX), step = step))
    }

    private fun toolStart(t: TurnTrace, e: GregalApi.WindStreamEvent.Trace): TurnTrace {
        val key = e.id.ifBlank { "c${t.seq}" }
        if (t.items.any { it.key == key }) return t
        return add(t, TraceItem(key, TraceKind.Tool, tool = e.tool, args = e.args, step = e.step))
    }

    private fun toolResult(t: TurnTrace, e: GregalApi.WindStreamEvent.Trace): TurnTrace {
        val i = t.items.indexOfLast { it.key == e.id && it.kind == TraceKind.Tool }
        if (i < 0) return t
        val item = t.items[i]
        val failed = e.ok == false || toolOutcome(item.tool, item.args, e.result).state == "failed"
        val next = item.copy(text = e.result, state = if (failed) StepState.Failed else StepState.Ok)
        return t.copy(items = t.items.toMutableList().also { it[i] = next })
    }

    private fun token(t: TurnTrace, token: String): TurnTrace {
        val last = t.items.lastOrNull()
        if (last?.kind == TraceKind.Text && last.state == StepState.Running) {
            if (last.text.length >= TEXT_PREVIEW) return t
            return t.copy(items = t.items.dropLast(1) + last.copy(text = (last.text + token).take(TEXT_PREVIEW)))
        }
        if (token.isBlank()) return t
        return add(t, TraceItem("w${t.seq}", TraceKind.Text, text = token.trimStart().take(TEXT_PREVIEW)))
    }

    /** La família d'una eina, per a la icona i el verb. */
    fun family(tool: String, args: String): String = toolChip(tool, args).icon

    /**
     * La línia del costat del punt: què fa ara, en poques paraules
     * («Llegint index.html», «Executant npm test», «Pensant…»).
     */
    // Keep progress consistent on the phone and in the notification shade.
    // Tool arguments can contain private paths, URLs or document titles.
    fun notificationLabel(lang: String, trace: TurnTrace?, live: WindLive): String {
        if (live.writing) return traceCopy(lang, "writing")
        if (live.phase == "tool") return windProgressLabel(lang, live.copy(asking = emptyList()))
        val run = trace?.running
        if (run?.kind == TraceKind.Tool) {
            return windProgressLabel(lang, WindLive(phase = "tool", tool = run.tool))
        }
        return nowLabel(lang, trace, live)
    }

    fun nowLabel(lang: String, trace: TurnTrace?, live: WindLive?, now: Long = System.currentTimeMillis()): String {
        if (live?.writing == true) return traceCopy(lang, "writing")
        val run = trace?.running
        if (run?.kind == TraceKind.Tool && run.args.isNotBlank()) return toolLine(lang, run.tool, run.args, running = true)
        if (live == null) return traceCopy(lang, "thinking")
        if (live.phase == "tool") return windProgressLabel(lang, live)
        windStallNote(lang, live, now)?.let { return it }
        return when (live.phase) {
            "preparing_tool" -> when (live.tool) {
                "write", "edit", "patch" -> if (lang == "en") "Preparing changes…" else "Preparant els canvis…"
                "browser" -> if (lang == "en") "Preparing the browser…" else "Preparant el navegador…"
                "publish" -> if (lang == "en") "Preparing publication…" else "Preparant la publicació…"
                "web_fetch", "web_search" -> if (lang == "en") "Preparing a search…" else "Preparant la cerca…"
                else -> if (lang == "en") "Preparing the next action…" else "Preparant el pas següent…"
            }
            "responding" -> traceCopy(lang, "writing")
            "refocusing" -> if (lang == "en") "Trying a different approach…" else "Provant un altre enfocament…"
            "waiting", "queued" -> traceCopy(lang, "waiting")
            "choosing" -> windProgressLabel(lang, live)
            "retry" -> traceCopy(lang, "retry")
            "searching", "browsing", "scheduling" -> windProgressLabel(lang, live)
            else -> {
                val last = trace?.items?.lastOrNull { it.kind == TraceKind.Tool }
                when (last?.state) {
                    StepState.Failed -> if (lang == "en") "Reviewing an error…" else "Revisant un error…"
                    StepState.Ok -> if (lang == "en") "Reviewing the result…" else "Revisant el resultat…"
                    else -> traceCopy(lang, "thinking")
                }
            }
        }
    }

    // A conditional wait can finish early. Never print its target text, CSS
    // selector or a misleading countdown in the activity label.
    private fun browserWaitSeconds(action: Map<*, *>?): Int? {
        val seconds = (action?.get("seconds") as? Number)?.toDouble() ?: return null
        if (seconds !in 1.0..30.0 || seconds % 1 != 0.0 ||
            listOf("text", "gone", "selector").any { !action[it]?.toString().isNullOrBlank() }) return null
        return seconds.toInt()
    }

    /** Una crida en paraules: el verb de la seva família i el que toca. */
    private fun readName(args: String): String? {
        val fields = MiniJson.obj(args) ?: return null
        val action = fields["action"]?.toString()?.trim()?.lowercase()
        if (action == "search" || action == "save" || !fields["file"]?.toString().isNullOrBlank()) return null
        val name = (fields["name"] ?: fields["nom"]) as? String ?: return null
        return name.trim().takeIf { it.isNotBlank() }
    }

    /** Only completed reads count. Searches, attachments and writes have different meanings. */
    fun readLabel(lang: String, trace: TurnTrace): String? {
        val names = trace.items.asSequence()
            .filter { it.kind == TraceKind.Tool && it.tool == "skill" && it.state == StepState.Ok }
            .mapNotNull { readName(it.args) }.distinct().toList()
        if (names.isEmpty()) return null
        return (if (lang == "en") "Read " else "Ha consultat ") + oneLine(names.first(), 44) +
            if (names.size > 1) " +" + (names.size - 1) else ""
    }

    fun skillLine(lang: String, args: String, state: StepState): String {
        val en = lang == "en"
        val fields = MiniJson.obj(args)
        val action = fields?.get("action")?.toString()?.trim()?.lowercase()
        val name = oneLine((fields?.get("name") ?: fields?.get("nom")) as? String, 64)
        val suffix = if (name.isBlank()) "" else " · $name"
        if (state == StepState.Failed) return when (action) {
            "save" -> if (en) "Could not save the skill" else "No ha pogut desar la skill"
            "search" -> if (en) "Skill search failed" else "Ha fallat la cerca de skills"
            else -> if (en) "Could not read the instructions" else "No ha pogut consultar les instruccions"
        }
        val running = state == StepState.Running
        return when {
            action == "search" -> if (en) (if (running) "Searching skills" else "Searched skills")
                else (if (running) "Cercant skills" else "Ha cercat skills")
            action == "save" -> (if (en) (if (running) "Saving skill" else "Saved skill")
                else (if (running) "Desant la skill" else "Ha desat la skill")) + suffix
            !fields?.get("file")?.toString().isNullOrBlank() -> if (en) "Skill attachment" else "Adjunt de la skill"
            else -> (if (en) (if (running) "Reading instructions" else "Instructions read")
                else (if (running) "Consultant instruccions" else "Consulta d’instruccions")) + suffix
        }
    }

    fun toolLine(lang: String, tool: String, args: String, running: Boolean): String {
        val en = lang == "en"
        if (tool == "todowrite" || tool == "todoread") {
            return when {
                tool == "todoread" -> if (en) "Checking the plan" else "Consulta del pla"
                running -> if (en) "Updating the plan" else "Actualitzant el pla"
                else -> if (en) "Plan updated" else "Pla actualitzat"
            }
        }
        if (tool == "skill") return skillLine(lang, args, if (running) StepState.Running else StepState.Ok)
        if (tool == "glob" && MiniJson.obj(args)?.get("pattern") in setOf("**/*", "**", "*")) {
            return if (en) (if (running) "Listing project files" else "Listed project files")
            else (if (running) "Llistant els fitxers del projecte" else "Ha llistat els fitxers del projecte")
        }
        if (tool in setOf("edit", "write", "read", "patch") && MiniJson.obj(args)?.get("path") == null) {
            return when {
                tool == "read" && en -> if (running) "Reading a file" else "File read"
                tool == "read" -> if (running) "Llegint un fitxer" else "Lectura del fitxer"
                en -> if (running) "Updating a file" else "File change"
                else -> if (running) "Modificant un fitxer" else "Canvi al fitxer"
            }
        }
        if (tool == "publish") {
            val preview = MiniJson.obj(args)?.get("preview") == true
            return when {
                preview && en -> if (running) "Preparing a private preview" else "Private preview"
                preview -> if (running) "Preparant una vista prèvia" else "Vista prèvia privada"
                en -> if (running) "Publishing the site" else "Site publication"
                else -> if (running) "Publicant la web" else "Publicació de la web"
            }
        }
        if (tool == "browser") {
            val browser = MiniJson.obj(args).orEmpty()
            return when (browser["action"]) {
                "wait" -> {
                    val duration = browserWaitSeconds(browser)?.let { " · $it s" }.orEmpty()
                    if (en) (if (running) "Waiting for the page" else "Page wait") + duration
                    else (if (running) "Esperant la pàgina" else "Espera a la pàgina") + duration
                }
                "reload" -> if (en) "Reloading the page" else "Recàrrega de la pàgina"
                "batch" -> {
                    val steps = browser["steps"] as? List<*>
                    val wait = steps?.mapNotNull { it as? Map<*, *> }?.singleOrNull { it["action"] == "wait" }
                    val seconds = browserWaitSeconds(wait)
                    val label = if (en) "Browser checks" else "Proves al navegador"
                    if (seconds == null) label
                    else label + (if (en) " · $seconds s wait" else " · espera de $seconds s")
                }
                "screenshot" -> if (en) "Page screenshot" else "Captura de la pàgina"
                "open", "tab_new" -> if (en) "Opening the page" else "Obertura de la pàgina"
                "click" -> if (en) "Page interaction" else "Clic a la pàgina"
                "eval", "read", "text", "find" -> if (en) "Inspecting the page" else "Inspecció de la pàgina"
                "type", "fill" -> if (en) "Entering text on the page" else "Escriptura a la pàgina"
                "close" -> if (en) "Closing the browser" else "Tancament del navegador"
                else -> if (en) "Browser" else "Navegador"
            }
        }
        if (tool == "bash") {
            val cmd = (MiniJson.obj(args)?.get("command") as? String).orEmpty().trim()
            if (webRead.matches(cmd)) {
                return if (en) (if (running) "Reading the web page" else "Read the web page")
                else (if (running) "Llegint la pàgina web" else "Lectura de la pàgina web")
            }
            val actions = exploreTool(tool, args)
            if (!actions.isNullOrEmpty() && actions.all { it.kind == "list" }) {
                val folder = actions.singleOrNull()?.target?.trimEnd('/', '\\')
                    ?.substringAfterLast('/')?.substringAfterLast('\\')
                    ?.takeIf { it.isNotBlank() && it !in setOf(".", "..") && ", " !in it && it.length <= 42 }
                return when {
                    folder == null && en -> if (running) "Listing project files" else "Listed project files"
                    folder == null -> if (running) "Llistant els fitxers del projecte" else "Ha llistat els fitxers del projecte"
                    en -> (if (running) "Inspecting the folder " else "Inspected the folder ") + folder
                    else -> (if (running) "Consultant la carpeta " else "Ha consultat la carpeta ") + folder
                }
            }
        }
        val chip = toolChip(tool, args, lang)
        // Llistar una carpeta és mirar, no llegir.
        val family = if (tool == "glob" || tool == "ls") "list" else chip.icon
        val verb = traceCopy(lang, (if (running) "p_" else "s_") + family)
        return when {
            chip.icon == "tool" -> traceCopy(lang, if (running) "p_tool" else "s_tool").replace("%s", tool)
            tool == "write" && running -> (if (en) "Writing " else "Escrivint ") + chip.text
            tool == "write" -> (if (en) "Wrote " else "Ha escrit ") + chip.text
            chip.text.isBlank() -> verb
            tool == "bash" && (chip.text.length > 48 || chip.text.contains(":\\") || chip.text.contains("://")) ->
                if (en) "Command in the project" else "Ordre al projecte"
            else -> "$verb ${chip.text}"
        }
    }

    /** La feina desada com un rastre acabat (només eines: el raonament no es desa). */
    fun fromWork(key: String, w: MsgWork): TurnTrace = TurnTrace(
        id = key.hashCode().toLong(),
        items = w.steps.mapIndexed { i, s ->
            TraceItem("w$i", TraceKind.Tool, tool = s.tool, args = s.args, text = s.result,
                state = if (s.failed) StepState.Failed else StepState.Ok)
        },
        rich = true,
    )

    /** «12s», «3m 05s», «1h 02m» (com elapsed a winds-trace.js). */
    fun elapsed(ms: Long): String {
        val s = (ms.coerceAtLeast(0) / 1000)
        return when {
            s < 60 -> "${s}s"
            s < 3600 -> "${s / 60}m ${(s % 60).toString().padStart(2, '0')}s"
            else -> "${s / 3600}h ${(s % 3600 / 60).toString().padStart(2, '0')}m"
        }
    }

    // Keep commands that also write or run another operation labelled as commands.
    private val webRead = Regex("""(?:curl(?:\.exe)?\s+)(?:(?:-[fsLS]+|--location|--silent|--fail)\s+)*["']?https?://[^\s;&|`<>]+["']?""")

    /** «Ha treballat 12s · 6 passos»: la línia plegada d'una resposta acabada. */
    fun workedLabel(lang: String, ms: Long, steps: Int): String {
        val label = stepsLabel(lang, steps)
        return if (ms < 1000) label else label + " · " + elapsed(ms)
    }

    /** El que va al costat de «què fa»: des de quan (a partir de 5 s) i quants passos n'hi ha. */
    fun workingExtra(lang: String, ms: Long, steps: Int, draftChars: Int = 0): String =
        listOfNotNull(
            elapsed(ms).takeIf { ms >= 5_000 },
            stepsLabel(lang, steps).takeIf { steps > 0 },
            draftChars.takeIf { it >= 200 }?.let {
                if (lang == "en") "$it characters" else "$it caràcters"
            },
        ).joinToString(" · ")

    fun stepsLabel(lang: String, n: Int): String =
        when (n) {
            0 -> if (lang == "en") "Reasoning" else "Raonament"
            1 -> traceCopy(lang, "step1")
            else -> traceCopy(lang, "steps").replace("%d", n.toString())
        }
}

/** Els textos del punt i del rastre. */
internal fun traceCopy(lang: String, key: String): String {
    val en = lang == "en"
    return when (key) {
        "thinking" -> if (en) "Preparing a response…" else "Preparant la resposta…"
        "writing" -> if (en) "Writing…" else "Escrivint…"
        "waiting" -> if (en) "Waiting…" else "Esperant…"
        "retry" -> if (en) "Retrying…" else "Reintentant…"
        "thought" -> if (en) "Model reasoning" else "Raonament del model"
        "wrote" -> if (en) "Wrote" else "Ha escrit"
        "args" -> if (en) "Arguments" else "Arguments"
        "result" -> if (en) "Result" else "Resultat"
        "noResult" -> if (en) "No output" else "Sense sortida"
        "empty" -> if (en) "Nothing yet" else "Encara res"
        "show" -> if (en) "Show what it's doing" else "Mostra què fa"
        "hide" -> if (en) "Hide what it's doing" else "Amaga què fa"
        "open" -> if (en) "open" else "obert"
        "closed" -> if (en) "closed" else "tancat"
        "failed" -> if (en) "failed" else "ha fallat"
        "worked" -> if (en) "Worked" else "Ha treballat"
        "workedFor" -> if (en) "Worked for %s" else "Ha treballat %s"
        "step1" -> if (en) "1 step" else "1 pas"
        "steps" -> if (en) "%d steps" else "%d passos"
        "p_read" -> if (en) "Reading" else "Llegint"
        "s_read" -> if (en) "Read" else "Ha llegit"
        "p_list" -> if (en) "Looking at" else "Mirant"
        "s_list" -> if (en) "Looked at" else "Ha mirat"
        "p_edit" -> if (en) "Editing" else "Editant"
        "s_edit" -> if (en) "Edited" else "Ha editat"
        "p_run" -> if (en) "Running" else "Executant"
        "s_run" -> if (en) "Ran" else "Ha executat"
        "p_test" -> if (en) "Running" else "Executant"
        "s_test" -> if (en) "Ran" else "Ha executat"
        "p_git" -> if (en) "Running" else "Executant"
        "s_git" -> if (en) "Ran" else "Ha executat"
        "p_search" -> if (en) "Searching" else "Cercant"
        "s_search" -> if (en) "Searched" else "Ha cercat"
        "p_web" -> if (en) "Looking up" else "Consultant"
        "s_web" -> if (en) "Looked up" else "Ha consultat"
        "p_browser" -> if (en) "Browsing" else "Navegant"
        "s_browser" -> if (en) "Browsed" else "Ha navegat"
        "p_tool" -> if (en) "Using %s" else "Fent servir %s"
        "s_tool" -> if (en) "Used %s" else "Ha fet servir %s"
        else -> key
    }
}

private fun traceIcon(item: TraceItem): ImageVector = when (item.kind) {
    TraceKind.Thinking -> Icons.Rounded.Lightbulb
    TraceKind.Text -> Icons.Rounded.ChatBubbleOutline
    TraceKind.Tool -> when (TurnTraceLogic.family(item.tool, item.args)) {
        "read" -> Icons.Rounded.Description
        "edit" -> Icons.Rounded.Edit
        "run" -> Icons.Rounded.Terminal
        "test" -> Icons.Rounded.Science
        "git" -> Icons.Rounded.ForkRight
        "search" -> Icons.Rounded.Search
        "web" -> Icons.Rounded.Language
        "browser" -> Icons.Rounded.OpenInBrowser
        else -> Icons.Rounded.Build
    }
}

/** El punt: un cercle petit de l'accent que respira, amb un halo que s'esvaeix. Quiet si no hi ha moviment. */
@Composable
internal fun WorkPulse(accent: Color, modifier: Modifier = Modifier, dot: Int = 9) {
    val motion = windMotionEnabled()
    val pulse = if (motion) rememberInfiniteTransition(label = "work-dot").animateFloat(
        0f, 1f, infiniteRepeatable(tween(1600, easing = FastOutSlowInEasing), RepeatMode.Restart), label = "pulse") else null
    Canvas(modifier.size((dot * 2).dp)) {
        val r = dot.dp.toPx() / 2
        val p = pulse?.value
        if (p != null) {
            drawCircle(accent.copy(alpha = .32f * (1f - p)), radius = r * (1f + 1.1f * p))
            drawCircle(accent.copy(alpha = .78f + .22f * (1f - p)), radius = r)
        } else {
            drawCircle(accent.copy(alpha = .16f), radius = r * 1.7f)
            drawCircle(accent, radius = r)
        }
    }
}

/**
 * Mentre el vent treballa: el punt i, al costat, què fa ara. Un toc obre el
 * rastre a sota; un altre el tanca. Fa molt poc lloc i és on creixerà la resposta.
 */
internal fun activityIcon(trace: TurnTrace?, live: WindLive?, fallbackTool: String = ""): ImageVector {
    if (live?.writing == true) return Icons.Rounded.Edit
    val current = trace?.running
    if (current?.kind == TraceKind.Tool && current.args.isNotBlank()) return traceIcon(current)
    return when (live?.phase) {
        "responding" -> Icons.Rounded.Edit
        "waiting", "queued", "scheduling" -> Icons.Rounded.Schedule
        "searching" -> Icons.Rounded.Search
        "browsing" -> Icons.Rounded.Language
        "tool", "preparing_tool" -> traceIcon(TraceItem("", TraceKind.Tool, live.tool))
        else -> when {
            fallbackTool.isNotBlank() -> traceIcon(TraceItem("", TraceKind.Tool, fallbackTool))
            current != null -> traceIcon(current)
            else -> Icons.Rounded.Lightbulb
        }
    }
}

@Composable
internal fun ActivitySymbol(accent: Color, icon: ImageVector) {
    val thinking = icon == Icons.Rounded.Lightbulb
    val tint = if (LocalPal.current.dark) ChatMint else if (thinking) Sea else accent
    Box(Modifier.size(32.dp).testTag("wind-work-dot"), contentAlignment = Alignment.Center) {
        val ink = if (LocalPal.current.dark) androidx.compose.ui.graphics.lerp(tint, Ink, .16f) else windNameColor(tint, Ink)
        androidx.compose.animation.Crossfade(icon, animationSpec = tween(if (windMotionEnabled()) 200 else 0),
            label = "activity-icon") { symbol ->
            Icon(symbol, null, tint = ink, modifier = Modifier.size(19.dp))
        }
    }
}

@Composable
internal fun WindWorkDot(
    lang: String, wind: Wind, accent: Color, label: String, open: Boolean, onToggle: () -> Unit,
    /** El vent a qui pregunta ara (163): la seva cara va al costat de l'etiqueta. */
    asking: Wind? = null,
    modifier: Modifier = Modifier,
    /** Al costat, discret: des de quan i quants passos («4m 10s · 12 passos»). */
    extra: String = "",
    icon: ImageVector = Icons.Rounded.Lightbulb,
) {
    Row(
        modifier.clip(RoundedCornerShape(24.dp))
            .clickable(onClick = onToggle)
            .semantics(mergeDescendants = true) {
                contentDescription = listOf(wind.name, label, extra).filter { it.isNotBlank() }.joinToString(". ")
                stateDescription = traceCopy(lang, if (open) "open" else "closed")
                role = Role.Button
            }
            .heightIn(min = 48.dp).padding(end = 8.dp, top = 3.dp, bottom = 3.dp).testTag("wind-typing"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        ActivitySymbol(accent, icon)
        if (asking != null) WindFace(size = 32, accent = Color(asking.argb), style = asking.faceStyle, clay = true,
            modifier = Modifier.testTag("wind-asking-face"))
        Column(Modifier.weight(1f, fill = false).padding(horizontal = 4.dp)) {
            Text(label, color = if (LocalPal.current.dark) ChatMint else Ink, style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold,
                maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.testTag("wind-work-label"))
            if (extra.isNotEmpty()) Text(extra, color = Muted, style = GregalType.caption,
                modifier = Modifier.testTag("wind-work-extra"))
        }
        Icon(Icons.Rounded.KeyboardArrowDown, traceCopy(lang, if (open) "hide" else "show"),
            tint = if (LocalPal.current.dark) ChatMint else windNameColor(accent, Ink), modifier = Modifier.size(19.dp).rotate(if (open) 180f else 0f))
    }
}

/**
 * El «treballant» del fil, on sortirà la resposta (com la web): el punt del color
 * del vent que respira (la cara ja és a la capçalera: un sol cop per xat), què fa
 * ara, des de quan i quants passos (un toc els obre), i
 * «Atura» discret a la dreta. Un sol lloc: ni targeta a dalt ni un segon compte.
 */
@Composable
internal fun WindWorkingRow(
    lang: String, wind: Wind, accent: Color, label: String, startedAt: Long, steps: Int,
    open: Boolean, onToggle: () -> Unit, onStop: (() -> Unit)?, asking: Wind? = null,
    draftChars: Int = 0, icon: ImageVector = Icons.Rounded.Lightbulb,
) {
    val now = quietNow(true)
    val extra = TurnTraceLogic.workingExtra(lang, now - startedAt, steps, draftChars)
    Row(Modifier.fillMaxWidth().testTag("wind-working"), verticalAlignment = Alignment.CenterVertically) {
        WindWorkDot(lang, wind, accent, label, open, onToggle, asking = asking, extra = extra, icon = icon,
            modifier = Modifier.weight(1f))
        if (onStop != null) {
            var sent by remember { mutableStateOf(false) }
            Text(if (lang == "en") "Stop" else "Atura", color = Muted, style = GregalType.caption,
                modifier = Modifier.clip(RoundedCornerShape(50)).clickable(enabled = !sent) { sent = true; onStop() }
                    .padding(horizontal = 12.dp, vertical = 16.dp).testTag("wind-working-stop"))
        }
    }
}

/** Sota una resposta acabada: «N passos», que torna a obrir el que va fer en aquell torn. */
@Composable
internal fun TurnStepsChip(lang: String, accent: Color, steps: Int, open: Boolean,
    /** Amb la feina desada: «Ha treballat 12s · N passos» en lloc de només «N passos». */
    workedMs: Long? = null, trace: TurnTrace? = null, onToggle: () -> Unit) {
    val read = remember(lang, trace) { trace?.let { TurnTraceLogic.readLabel(lang, it) } }
    val label = if (read != null) "$read · " + TurnTraceLogic.stepsLabel(lang, steps) else if (workedMs != null) TurnTraceLogic.workedLabel(lang, workedMs, steps) else TurnTraceLogic.stepsLabel(lang, steps)
    Row(
        Modifier.padding(start = 4.dp).clip(RoundedCornerShape(10.dp)).clickable(onClick = onToggle)
            .semantics(mergeDescendants = true) {
                contentDescription = label + ". " + traceCopy(lang, if (open) "hide" else "show")
                role = Role.Button
            }
            .heightIn(min = 48.dp).padding(horizontal = 8.dp, vertical = 5.dp).testTag("turn-steps"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(5.dp),
    ) {
        Icon(if (read == null) Icons.Rounded.Build else Icons.Rounded.MenuBook, null, tint = windNameColor(accent, Ink), modifier = Modifier.size(16.dp))
        Text(label, color = Muted, style = GregalType.caption, maxLines = 2,
            modifier = Modifier.weight(1f, fill = false), overflow = TextOverflow.Ellipsis)
        Icon(Icons.Rounded.KeyboardArrowDown, null, tint = Faint, modifier = Modifier.size(13.dp).rotate(if (open) 180f else 0f))
    }
}

/**
 * El rastre del torn, en ordre: el que ha pensat (plegat), cada eina amb la
 * seva icona i com ha anat (es desplega: arguments i resultat) i el text. En
 * directe, el que arriba de nou hi entra sol i la llista baixa fins al final.
 */
@Composable
internal fun TurnTracePanel(lang: String, accent: Color, trace: TurnTrace, live: Boolean, modifier: Modifier = Modifier) {
    val openItems = remember(trace.id) { mutableStateListOf<String>() }
    val scroll = rememberScrollState()
    var expanded by remember(trace.id) { mutableStateOf(false) }
    val thoughts = remember(trace.items) { trace.items.filter { it.kind == TraceKind.Thinking && it.text.isNotBlank() } }
    val actions = remember(trace.items) { trace.items.filter { it.kind == TraceKind.Tool } }
    val earlier = (actions.size - 6).coerceAtLeast(0)
    if (live && !expanded) LaunchedEffect(actions.size) {
        if (openItems.isEmpty() && !scroll.isScrollInProgress) scroll.animateScrollTo(scroll.maxValue)
    }
    val rail = windNameColor(accent, Ink).copy(alpha = .24f)
    Column(
        modifier.padding(start = 22.dp, top = 4.dp, bottom = 2.dp).widthIn(max = 520.dp).fillMaxWidth()
            .drawBehind {
                val x = if (layoutDirection == androidx.compose.ui.unit.LayoutDirection.Ltr) 0f else size.width
                drawLine(rail, Offset(x, 0f), Offset(x, size.height), 1.5.dp.toPx())
            }
            .heightIn(max = 340.dp).verticalScroll(scroll).animateContentSize()
            .padding(vertical = 6.dp).testTag("turn-trace"),
    ) {
        if (thoughts.isEmpty() && actions.isEmpty()) Text(
            if (live) (if (lang == "en") "Actions will appear here" else "Aquí veuràs les accions") else traceCopy(lang, "empty"),
            color = Muted, style = GregalType.caption,
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 6.dp))
        // The live row owns the current state. The panel is an action log,
        // with one disclosure for all model notes. Never repeat the reply.
        if (thoughts.isNotEmpty()) {
            val id = "reasoning-group"
            val open = id in openItems
            val group = TraceItem(id, TraceKind.Thinking, state = StepState.Ok, text = if (open)
                thoughts.joinToString("\n\n") { it.text.trim() } else "…")
            TraceRow(lang, accent, group, open) { if (open) openItems.remove(id) else openItems.add(id) }
        }
        if (earlier > 0) {
            val label = when {
                expanded -> if (lang == "en") "Show latest steps" else "Mostra els últims passos"
                earlier == 1 -> if (lang == "en") "Show 1 earlier step" else "Mostra 1 pas anterior"
                else -> if (lang == "en") "Show $earlier earlier steps" else "Mostra $earlier passos anteriors"
            }
            val failures = if (expanded) 0 else actions.take(earlier).count { it.state == StepState.Failed }
            val hint = if (failures == 0) "" else if (failures == 1) " · 1 error" else " · $failures errors"
            Row(Modifier.fillMaxWidth().clickable { expanded = !expanded }.heightIn(min = 48.dp)
                .padding(horizontal = 12.dp).testTag("trace-earlier"), verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Icon(Icons.Rounded.KeyboardArrowDown, null, tint = Muted, modifier = Modifier.size(15.dp).rotate(if (expanded) 180f else 0f))
                Text(label + hint, color = Muted, style = GregalType.caption)
            }
        }
        val groups = remember(lang, actions, expanded) {
            groupTraceActions(lang, if (expanded) actions else actions.takeLast(6))
        }
        groups.forEachIndexed { index, group ->
            val item = group.first()
            val open = item.key in openItems
            TraceRow(lang, accent, item, open, group, index > 0, index < groups.lastIndex) {
                if (open) openItems.remove(item.key) else openItems.add(item.key)
            }
        }
    }
}

/** Collapse adjacent successes with identical captions, keeping every set
 * of arguments and results. An error or active step always has its own row. */
internal fun groupTraceActions(lang: String, actions: List<TraceItem>): List<List<TraceItem>> {
    val groups = mutableListOf<MutableList<TraceItem>>()
    var previous: String? = null
    for (item in actions) {
        val title = if (item.state == StepState.Ok) TurnTraceLogic.toolLine(lang, item.tool, item.args, false) else null
        if (title != null && previous == title && groups.last().first().tool == item.tool) groups.last().add(item)
        else groups.add(mutableListOf(item))
        previous = title
    }
    return groups
}

@Composable
private fun TraceRow(lang: String, accent: Color, item: TraceItem, open: Boolean, group: List<TraceItem> = listOf(item),
    before: Boolean = false, after: Boolean = false, onToggle: () -> Unit) {
    val expandable = when (item.kind) {
        TraceKind.Thinking -> item.text.isNotBlank()
        TraceKind.Tool -> group.any { it.args.isNotBlank() || it.text.isNotBlank() }
        TraceKind.Text -> false
    }
    val title = when (item.kind) {
        TraceKind.Thinking -> traceCopy(lang, "thought")
        TraceKind.Text -> traceCopy(lang, "wrote")
        TraceKind.Tool -> when {
            item.state == StepState.Failed -> when (item.tool) {
                "skill" -> TurnTraceLogic.skillLine(lang, item.args, item.state)
                "publish" -> if (lang == "en") "Publication failed" else "No ha pogut publicar"
                else -> "Error · " + summarizeTool(item.tool, item.args, lang).label
            }
            item.state == StepState.Running -> if (lang == "en") "Current step details" else "Detalls del pas en curs"
            else -> TurnTraceLogic.toolLine(lang, item.tool, item.args, running = item.state == StepState.Running)
        }
    }
    // Keep model notes folded until explicitly requested, even while streaming.
    val preview = when (item.kind) {
        TraceKind.Thinking -> ""
        TraceKind.Text -> "«" + oneLine(item.text, 90) + "»"
        TraceKind.Tool -> ""
    }
    val tone = when {
        item.kind != TraceKind.Tool -> Muted
        item.state == StepState.Failed -> Red
        item.state == StepState.Running -> windNameColor(accent, Ink)
        else -> Green
    }
    val line = LineHi
    Column(
        Modifier.fillMaxWidth().then(if (expandable) Modifier.clickable(role = Role.Button, onClick = onToggle) else Modifier)
            .padding(horizontal = 12.dp).drawBehind {
                val x = if (layoutDirection == androidx.compose.ui.unit.LayoutDirection.Ltr) 14.dp.toPx() else size.width - 14.dp.toPx()
                if (before) drawLine(line, Offset(x, 0f), Offset(x, 10.dp.toPx()), 1.dp.toPx())
                if (after) drawLine(line, Offset(x, 38.dp.toPx()), Offset(x, size.height), 1.dp.toPx())
            }.padding(vertical = 10.dp).testTag("trace-${item.kind.name.lowercase()}"),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(Modifier.align(Alignment.Top).size(28.dp).background(tone.copy(alpha = .12f), RoundedCornerShape(50)),
                contentAlignment = Alignment.Center) {
                Icon(traceIcon(item), null, tint = tone, modifier = Modifier.size(16.dp))
            }
            Text(title, color = if (item.kind == TraceKind.Tool) Ink else Muted, style = GregalType.bodySmall,
                maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
            if (group.size > 1) Text("×${group.size}", color = Muted, style = GregalType.caption)
            when (item.state) {
                StepState.Running -> WorkPulse(tone, Modifier.testTag("trace-active"))
                StepState.Ok -> if (item.kind == TraceKind.Tool) Icon(Icons.Rounded.Check, null, tint = tone, modifier = Modifier.size(16.dp))
                StepState.Failed -> Icon(Icons.Rounded.Close, traceCopy(lang, "failed"), tint = Red, modifier = Modifier.size(14.dp))
            }
            if (expandable) Icon(Icons.Rounded.KeyboardArrowDown, traceCopy(lang, if (open) "hide" else "show"),
                tint = Muted, modifier = Modifier.size(15.dp).rotate(if (open) 180f else 0f))
        }
        if (preview.isNotBlank()) Text(preview, color = Faint, style = GregalType.caption, fontStyle = FontStyle.Italic,
            maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.padding(start = 23.dp, top = 1.dp))
        if (open && item.kind == TraceKind.Thinking) Text(item.text.trim(), color = Muted, style = GregalType.caption,
            modifier = Modifier.padding(start = 23.dp, top = 3.dp))
        if (open && item.kind == TraceKind.Tool) Column(Modifier.padding(start = 36.dp, top = 4.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            for ((index, step) in group.withIndex()) {
                if (group.size > 1) Text("${index + 1} / ${group.size}", color = Muted, style = GregalType.caption)
                if (step.tool == "skill") {
                    Text(if (lang == "en") "Skill contents are private." else "El contingut de la skill és privat.",
                        style = GregalType.caption, color = Muted)
                    continue
                }
                if (step.args.isNotBlank()) TraceBlock(traceCopy(lang, "args"), prettyArgs(step.args, lang))
                if (step.state != StepState.Running) {
                    val out = toolOutputShown(step.tool, step.text).trim()
                    val note = toolOutcome(step.tool, step.args, step.text, lang).note
                    TraceBlock(traceCopy(lang, "result") + if (note.isNotBlank()) " · $note" else "",
                        out.ifBlank { traceCopy(lang, "noResult") }.take(1600), failed = step.state == StepState.Failed)
                }
            }
        }
    }
}

@Composable
private fun TraceBlock(label: String, body: String, failed: Boolean = false) {
    Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Text(label, color = if (failed) Red else Faint, style = GregalType.caption)
        Text(body, color = Muted, style = GregalType.caption, fontFamily = FontFamily.Monospace,
            maxLines = 14, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp)).background(SuperficieAlta)
                .padding(horizontal = 8.dp, vertical = 6.dp))
    }
}
