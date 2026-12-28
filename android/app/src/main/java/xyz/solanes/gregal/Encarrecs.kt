package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/**
 * Encàrrecs d'un vent dins del seu xat (/api/winds/encarrecs): la feina
 * llarga que continua sola, fins a hores. Al final del fil, els que treballen
 * o esperen i els últims acabats, amb l'estat, el temps de feina, «Atura» i,
 * si es van quedar a mitges, «Reprèn». Els que ja no treballen es poden
 * eliminar per sempre. El mateix que la web (winds-encarrecs.js).
 */
@Serializable
data class WindEncarrec(
    val id: String = "", val wind: String = "", val goal: String = "", val state: String = "",
    val reason: String = "", val steps: Int = 0, @SerialName("active_s") val activeS: Long = 0,
    val updated: String = "", val resumable: Boolean = false,
    /** L'eina que corre ara (bash, edit…); buida mentre treballa vol dir que pensa. */
    @SerialName("now_tool") val nowTool: String = "",
    /** Sobre què treballa: l'ordre, el fitxer… (pot ser buit). */
    val now: String = "",
    /** Des de quan (ISO). */
    @SerialName("now_at") val nowAt: String = "",
    /** El servidor en té el rastre (GET /api/winds/encarrecs/trace). */
    val trace: Boolean = false,
    /** El fil on va néixer: si és l'obert, és el «treballant» del fil i no una targeta. */
    val thread: String = "",
    /** Quan va començar (ISO): el temps del «treballant». */
    val created: String = "",
)

@Serializable internal class EncarrecsDto(val items: List<WindEncarrec> = emptyList())

/** Un tros del rastre d'un encàrrec: els events posteriors a `after`, ja com els del flux d'un torn. */
data class EncarrecTracePage(
    val state: String = "", val running: Boolean = false, val seq: Int = 0,
    val events: List<GregalApi.WindStreamEvent.Trace> = emptyList(), val truncated: Boolean = false,
)

@Serializable internal class EncarrecTraceEventDto(val seq: Int = 0, val kind: String = "", val step: Int = 0, val id: String = "",
    val tool: String = "", val args: String = "", val text: String = "", val result: String = "", val ok: Boolean? = null)

@Serializable internal class EncarrecTraceDto(val id: String = "", val state: String = "", val running: Boolean = false, val seq: Int = 0,
    val events: List<EncarrecTraceEventDto> = emptyList(), val truncated: Boolean = false) {
    fun toPage() = EncarrecTracePage(state, running, maxOf(seq, events.maxOfOrNull { it.seq } ?: 0),
        events.filter { it.kind.isNotBlank() }.sortedBy { it.seq }.map {
            GregalApi.WindStreamEvent.Trace(it.kind, it.step.coerceAtLeast(0), it.id, it.tool.take(64), it.args, it.text, it.result, it.ok)
        }, truncated)
}

/**
 * El rastre d'un encàrrec que l'app ha anat llegint: [seq] és l'últim que té
 * (el proper `after`), [ended] que l'encàrrec ja ha acabat i res no hi corre.
 */
data class EncarrecTrace(val id: String, val seq: Int = 0, val trace: TurnTrace = TurnTrace(id.hashCode().toLong()), val ended: Boolean = false)

object EncarrecLogic {
    private const val RECENT_DONE = 3
    private const val RECENT_MS = 24 * 3600 * 1000L

    fun active(state: String) = state == "live" || state == "running" || state == "waiting"

    /** El que treballa (en directe o en segon pla) al fil obert: va al fil, on sortirà la resposta. */
    fun here(items: List<WindEncarrec>, thread: String): WindEncarrec? =
        if (thread.isBlank()) null else items.firstOrNull { (it.state == "live" || it.state == "running") && it.thread == thread }

    /** Quan va començar, en ms (0 si no se sap). */
    fun startedAt(e: WindEncarrec): Long = try { java.time.Instant.parse(e.created).toEpochMilli() } catch (_: Exception) { 0L }

    /** Algun que abans treballava en segon pla ara ja no treballa (acabat, aturat, encallat…). */
    fun justEnded(before: List<WindEncarrec>, now: List<WindEncarrec>): Boolean =
        before.any { b -> b.state == "running" && now.any { it.id == b.id && !active(it.state) } }

    /** Tots els que treballen o esperen, i els que necessiten atenció de les últimes 24 h (com a molt 3). Els acabats ja no es queden: la resposta del xat ja ho diu. */
    fun visible(items: List<WindEncarrec>, now: Long): List<WindEncarrec> {
        fun ms(s: String) = try { java.time.Instant.parse(s).toEpochMilli() } catch (_: Exception) { 0L }
        val on = items.filter { active(it.state) }
        fun paused(it: WindEncarrec) = it.state == "blocked" && it.resumable
        val off = items.filter { !active(it.state) && !paused(it) && it.state != "done" && now - ms(it.updated) < RECENT_MS }.take(RECENT_DONE)
        return on + items.filter(::paused) + off
    }

    fun spent(seconds: Long, lang: String): String {
        val s = seconds.coerceAtLeast(0)
        if (s < 60) return if (lang == "en") "under a minute" else "menys d’un minut"
        val h = s / 3600
        val m = (s % 3600 + 30) / 60
        return if (h > 0) "$h h" + (if (m > 0) " $m min" else "") else "$m min"
    }

    fun line(e: WindEncarrec, lang: String): String {
        val en = lang == "en"
        val st = when (e.state) {
            "live" -> if (en) "Working" else "Treballant"
            "running" -> if (en) "Working in the background" else "Treballant en segon pla"
            "waiting" -> if (en) "Waiting for you" else "Espera la teva resposta"
            "done" -> if (en) "Done" else "Fet"
            "blocked" -> when (e.reason) {
                "stuck", "tests", "test_pending", "unverified" -> if (en) "Paused" else "En pausa"
                else -> if (en) "Needs you" else "Et necessita"
            }
            "stopped" -> if (en) "Stopped" else "Aturat"
            "failed" -> if (en) "Could not finish" else "No ha pogut acabar"
            else -> e.state
        }
        val why = when (e.reason) {
            "budget" -> if (en) " · reached its time or step limit" else " · ha arribat al límit de temps o de passos"
            "stuck" -> if (en) " · repeated steps" else " · passos repetits"
            "test_pending" -> if (en) " · waiting for a test result" else " · pendent del resultat d’una prova"
            "tests" -> if (en) " · test still failing" else " · prova pendent de superar"
            "unverified" -> if (en) " · pending verification" else " · pendent de comprovar"
            else -> ""
        }
        // Els passos són les crides a eines i els compta el rastre, com a la resposta acabada (i la web).
        // e.steps són els passos del model, un altre número: no es mostra.
        return "$st$why · ${spent(e.activeS, lang)}"
    }

    /**
     * Què fa ara un encàrrec que treballa: el verb de l'eina i el que toca
     * («Executant: ./gradlew assembleDebug», «Editant: app/src/Main.kt») o
     * «Pensant…» sense eina. Null si no treballa (o espera la teva resposta).
     */
    fun nowLabel(e: WindEncarrec, lang: String): String? {
        if (!active(e.state) || e.state == "waiting") return null
        val tool = e.nowTool.trim()
        if (tool.isEmpty()) return traceCopy(lang, "thinking")
        val target = oneLine(e.now, 120)
        // El servidor dona l'objectiu, no els arguments: se'n fan uns perquè la família (i el verb) sigui la del rastre.
        val args = kotlinx.serialization.json.buildJsonObject {
            put(if (tool == "bash" || tool == "bash_background") "command" else "path", kotlinx.serialization.json.JsonPrimitive(e.now))
        }.toString()
        val family = if (tool == "glob" || tool == "ls") "list" else TurnTraceLogic.family(tool, args)
        return when {
            family == "tool" -> traceCopy(lang, "p_tool").replace("%s", tool) + if (target.isNotBlank()) ": $target" else ""
            target.isBlank() -> windProgressLabel(lang, WindLive(phase = "tool", tool = tool))
            else -> traceCopy(lang, "p_$family") + ": " + target
        }
    }

    /** Quanta estona fa que hi és: «40 s», «2 min» (null sense hora). */
    fun since(nowAt: String, now: Long, lang: String): String? {
        if (nowAt.isBlank()) return null
        val at = try { java.time.Instant.parse(nowAt).toEpochMilli() } catch (_: Exception) { return null }
        val s = ((now - at) / 1000).coerceAtLeast(0)
        return if (s < 60) "$s s" else spent(s, lang)
    }

    /** La línia del punt: què fa i des de quan («Executant: npm test · des de fa 40 s»). */
    fun nowLine(e: WindEncarrec, lang: String, now: Long): String? {
        val label = nowLabel(e, lang) ?: return null
        val t = since(e.nowAt, now, lang) ?: return label
        return label + if (lang == "en") " · for $t" else " · des de fa $t"
    }

    /**
     * Un tros nou del rastre sobre el que ja es tenia, pel mateix camí que els
     * events `trace` d'un torn en directe (TurnTraceLogic.reduceStored).
     * Si s'ha de començar de nou ([restart]), torna el rastre buit (seq 0)
     * perquè es torni a demanar des del principi.
     */
    fun merge(cur: EncarrecTrace?, id: String, page: EncarrecTracePage): EncarrecTrace {
        if (restart(cur, page)) return EncarrecTrace(id)
        val base = cur ?: EncarrecTrace(id)
        var t = base.trace
        for (e in page.events) t = TurnTraceLogic.reduceStored(t, e)
        val seq = maxOf(base.seq, page.seq)
        return if (t === base.trace && seq == base.seq) base else base.copy(seq = seq, trace = t)
    }

    /**
     * Cal tornar a llegir el rastre des del principi: s'han perdut events
     * (`truncated`) o el comptador del servidor ha tornat enrere (s'ha
     * reiniciat, o havia oblidat l'encàrrec i l'ha reprès de zero).
     */
    fun restart(cur: EncarrecTrace?, page: EncarrecTracePage): Boolean =
        page.truncated || cur != null && page.seq < cur.seq

    /** L'encàrrec ha acabat: res del rastre no queda «en marxa». */
    fun end(t: EncarrecTrace): EncarrecTrace = if (t.ended) t else t.copy(ended = true, trace = TurnTraceLogic.finish(t.trace))

    /** L'acció del botó: "stop" si treballa, "resume" si es pot reprendre, null si cap. */
    fun action(e: WindEncarrec): String? = when {
        active(e.state) -> "stop"
        e.resumable -> "resume"
        else -> null
    }

    /** Es pot eliminar: ja no treballa ni espera (el que corre s'atura primer; el servidor respon 409). */
    fun removable(e: WindEncarrec): Boolean = !active(e.state)
}

/**
 * La franja dels encàrrecs. Un que treballa diu, a sota, què fa ara i des de
 * quan, amb el punt que respira del torn en directe; un toc obre el seu rastre
 * (TurnTracePanel, el mateix que el d'un torn): el que pensa, cada eina amb
 * els arguments i el resultat. Un d'acabat el torna a obrir amb «N passos».
 * [streamShown]: aquest xat ja segueix el torn en directe (`live`) i el seu
 * punt ja hi és; aquí no es repeteix.
 */
@Composable
internal fun EncarrecsStrip(
    items: List<WindEncarrec>, lang: String, accent: Color,
    wind: Wind? = null,
    traces: Map<String, EncarrecTrace> = emptyMap(),
    open: List<String> = emptyList(),
    onToggle: (WindEncarrec) -> Unit = {},
    streamShown: Boolean = false,
    onRemove: (WindEncarrec) -> Unit = {},
    onAct: (WindEncarrec, String) -> Unit,
) {
    if (items.isEmpty()) return
    var removing by remember { mutableStateOf<WindEncarrec?>(null) }
    removing?.let { e ->
        AlertDialog(
            onDismissRequest = { removing = null }, containerColor = SuperficieOpaca,
            title = { Text(tr(lang, "app.encarrec.removeTitle"), color = Ink) },
            text = { Text(tr(lang, "app.encarrec.removeAsk", oneLine(e.goal, 80)), color = Muted) },
            confirmButton = {
                TextButton(onClick = { removing = null; onRemove(e) }, modifier = Modifier.testTag("encarrec-remove-confirm")) {
                    Text(tr(lang, "app.encarrec.remove"), color = Red)
                }
            },
            dismissButton = { TextButton(onClick = { removing = null }) { Text(tr(lang, "act.cancel"), color = Muted) } },
        )
    }
    // L'estona («des de fa 40 s») avança sola només mentre n'hi ha un que treballa.
    val now = quietNow(items.any { EncarrecLogic.active(it.state) })
    Column(Modifier.fillMaxWidth().padding(vertical = 6.dp).testTag("encarrecs"), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        for (e in items) {
            val shape = RoundedCornerShape(14.dp)
            val trace = traces[e.id]?.trace
            val isOpen = e.id in open
            Column(Modifier.fillMaxWidth().clip(shape).background(Superficie).border(1.dp, Line, shape)
                .padding(horizontal = 12.dp, vertical = 8.dp).testTag("encarrec")) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    val dot = when (e.state) {
                        "live", "running" -> accent
                        "done" -> Color(0xFF3FA66B)
                        "failed" -> Color(0xFFD65A5A)
                        "waiting", "blocked" -> Color(0xFFD9A441)
                        else -> Muted
                    }
                    Box(Modifier.size(8.dp).clip(CircleShape).background(dot))
                    Column(Modifier.weight(1f)) {
                        Text(e.goal.ifBlank { if (lang == "en") "Task" else "Encàrrec" }, color = Ink, fontSize = GregalSize.small,
                            fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        Text(EncarrecLogic.line(e, lang), color = Muted, fontSize = GregalSize.caption, maxLines = 2)
                    }
                    EncarrecLogic.action(e)?.let { act ->
                        val label = when (act) { "stop" -> if (lang == "en") "Stop" else "Atura"; else -> if (lang == "en") "Resume" else "Reprèn" }
                        Text(label, color = accent, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold,
                            modifier = Modifier.clip(RoundedCornerShape(50)).background(SuperficieAlta).clickable { onAct(e, act) }
                                .padding(horizontal = 12.dp, vertical = 6.dp).testTag("encarrec-$act"))
                    }
                    if (EncarrecLogic.removable(e)) IconButton(onClick = { removing = e }, modifier = Modifier.testTag("encarrec-remove")) {
                        Icon(Icons.Rounded.Close, tr(lang, "app.encarrec.remove") + ": " + e.goal, tint = Muted, modifier = Modifier.size(18.dp))
                    }
                }
                val nowLine = EncarrecLogic.nowLine(e, lang, now)
                if (streamShown && e.state == "live") {
                    // El torn en directe ja ensenya el seu punt i el seu rastre al fil.
                } else if (nowLine != null && wind != null) {
                    // Treballa: el punt i què fa ara, com en un torn en directe.
                    WindWorkDot(lang, wind, accent, icon = activityIcon(trace, null, e.nowTool), label = nowLine, open = isOpen, onToggle = { onToggle(e) },
                        modifier = Modifier.padding(top = 4.dp).testTag("encarrec-now"))
                    if (isOpen) TurnTracePanel(lang, accent, trace ?: TurnTrace(e.id.hashCode().toLong()), live = true)
                } else if (trace != null && trace.steps > 0) {
                    // Espera o ha acabat: «N passos» torna a obrir el que ha fet.
                    TurnStepsChip(lang, accent, trace.tools, open = isOpen, trace = trace) { onToggle(e) }
                    if (isOpen) TurnTracePanel(lang, accent, trace, live = false)
                }
            }
        }
    }
}
