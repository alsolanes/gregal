package xyz.solanes.gregal

import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import org.json.JSONArray
import org.json.JSONObject

/*
 * Tempesta (winds_tempesta.go): «A fons» fa que diversos vents treballin la
 * mateixa pregunta alhora, cadascun des d'un angle, i en surt una sola
 * resposta. Aquí, l'estat de cada agent mentre treballen.
 */

data class TempestaAgent(val index: Int, val angle: String, val ca: String, val en: String, val model: String, val state: String,
                         val descCa: String = "", val descEn: String = "",
                         /** Què fa ara mateix (només una colla que treballa) i quants passos porta; buit/0 si el servidor no ho envia. */
                         val nowCa: String = "", val nowEn: String = "", val steps: Int = 0) {
    fun label(lang: String) = (if (lang == "en") en else ca).ifBlank { angle }
    /** Què fa l'agent; buit en una rotllana o amb un servidor que no l'envia. */
    fun desc(lang: String) = if (lang == "en") descEn else descCa
    fun now(lang: String) = if (lang == "en") nowEn else nowCa

    companion object {
        /** L'esdeveniment «tempesta»: {agents:[{index, angle, ca, en, desc_ca?, desc_en?, now_ca?, now_en?, steps?, model, state}]}. */
        fun listOf(data: String): List<TempestaAgent> = try {
            fromJson(JSONObject(data).optJSONArray("agents"))
        } catch (_: Exception) { emptyList() }

        /** Els agents d'una llista JSON; també els de /api/winds/crew/status (mateix format que l'esdeveniment). */
        fun fromJson(arr: JSONArray?): List<TempestaAgent> =
            if (arr == null) emptyList() else (0 until arr.length()).mapNotNull { i ->
                arr.optJSONObject(i)?.let {
                    TempestaAgent(it.optInt("index", i), it.optString("angle"), it.optString("ca").ifBlank { it.optString("label") },
                        it.optString("en").ifBlank { it.optString("label") }, it.optString("model").substringAfterLast('/'), it.optString("state", "working"),
                        it.optString("desc_ca"), it.optString("desc_en"), it.optString("now_ca"), it.optString("now_en"), it.optInt("steps", 0))
                }
            }
    }
}

/** Progrés d'una colla que el servidor ha dit per sondeig (crewStatus), sense el pas ni el running. */
data class CrewProgress(val round: Int = 0, val maxRounds: Int = 0, val elapsedS: Int = 0, val idleS: Int = 0,
                        val agents: List<TempestaAgent> = emptyList(), val files: List<String> = emptyList())

/** Passada de silenci a partir de la qual ho diem: un model lent no ha de semblar mort, ni un de mort viu. */
internal const val CREW_IDLE_NOTE_S = 120

/**
 * Les línies de la capçalera de progrés d'una colla: «Volta 2 de 6 · 5 min [· sense senyal fa 3 min]» i,
 * si hi ha fitxers, «3 fitxers: a.html, b.css, c.js». Cada part que no es sap es salta; sense res, llista buida.
 */
internal fun crewProgressCaption(lang: String, round: Int, maxRounds: Int, elapsedS: Int, idleS: Int, files: List<String>): List<String> {
    val head = buildList {
        if (round > 0) add(if (maxRounds > 0) tr(lang, "app.crew.prog.roundOf", round, maxRounds) else tr(lang, "app.crew.prog.round", round))
        if (elapsedS > 0) add(if (elapsedS < 60) tr(lang, "app.crew.prog.lessMin") else tr(lang, "app.crew.prog.min", elapsedS / 60))
        if (idleS >= CREW_IDLE_NOTE_S) add(tr(lang, "app.crew.prog.idle", idleS / 60))
    }.joinToString(" · ")
    val names = files.map { it.substringAfterLast('/').substringAfterLast('\\') }.filter { it.isNotBlank() }
    val filesLine = if (names.isEmpty()) "" else
        tr(lang, if (names.size == 1) "app.crew.prog.file1" else "app.crew.prog.files", names.size, names.takeLast(3).joinToString(", "))
    return listOf(head, filesLine).filter { it.isNotEmpty() }
}

/** Els models d'«A fons» (/api/winds/tempesta/models): "provider/model" per agent i síntesi, "" = automàtic. */
object TempestaModels {
    val SLOTS = listOf("direct", "sources", "skeptic", "synth")

    fun parse(body: String): Map<String, String> = parseSlots(body, SLOTS)

    fun parseSlots(body: String, slots: List<String>): Map<String, String> {
        val m = JSONObject(body).optJSONObject("models") ?: JSONObject()
        return slots.associateWith { m.optString(it) }
    }

    fun payload(slot: String, model: String): String = JSONObject().put("slot", slot).put("model", model).toString()
}

/**
 * Pla amb el bo, feina amb els ràpids (/api/winds/gabinet/models): el model
 * del cap de gabinet, que reparteix la feina i ajunta el resultat, i el dels
 * treballadors, que fan cada part sense raonament ocult. "" = automàtic.
 */
object GabinetModels {
    val SLOTS = listOf("chief", "worker")

    fun parse(body: String): Map<String, String> = TempestaModels.parseSlots(body, SLOTS)
}

/** Preferències › Models › «A fons»: un selector per a cada agent i la síntesi, amb «Automàtic». */
@Composable
internal fun TempestaModelsSection(lang: String, chosen: Map<String, String>, models: Map<String, List<String>>,
    slots: List<String> = TempestaModels.SLOTS, keys: String = "app.tempesta", tags: String = "tempesta", onPick: (slot: String, model: String) -> Unit) {
    val all = models.toSortedMap().flatMap { (provider, ids) -> ids.distinct().map { "$provider/$it" } }
    Column(Modifier.fillMaxWidth().padding(horizontal = 12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(tr(lang, "$keys.help"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
        slots.forEach { slot ->
            val current = chosen[slot].orEmpty()
            var open by remember { mutableStateOf(false) }
            Row(Modifier.fillMaxWidth().padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    Text(tr(lang, "$keys.$slot"), color = Ink, fontSize = GregalSize.body)
                    Text(tr(lang, "$keys.${slot}Help"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
                }
                Box {
                    OutlinedButton(onClick = { open = true }, modifier = Modifier.widthIn(max = 170.dp).testTag("$tags-model-$slot")) {
                        Text(current.ifBlank { tr(lang, "$keys.auto") }, fontSize = GregalSize.small, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                    DropdownMenu(open, { open = false }) {
                        GregalMenuItem(tr(lang, "$keys.auto"), { open = false; onPick(slot, "") },
                            checked = current.isBlank(), modifier = Modifier.testTag("$tags-option-auto"))
                        if (current.isNotBlank() && current !in all) {
                            GregalMenuItem(current, {}, checked = true, enabled = false,
                                help = if (lang == "en") "Not listed" else "Fora del catàleg")
                        }
                        all.forEach { m ->
                            GregalMenuItem(m, { open = false; onPick(slot, m) }, checked = m == current)
                        }
                    }
                }
            }
        }
    }
}

/** Títol del tauler: quants hi treballen, o que ja ho ajunten. */
internal fun tempestaHeadline(lang: String, agents: List<TempestaAgent>): String {
    val n = agents.size
    val working = agents.count { it.state == "working" }
    return when {
        working > 0 -> if (lang == "en") "$n winds are on it at once" else "$n vents hi treballen alhora"
        else -> if (lang == "en") "Merging what they found" else "Ajuntant el que han trobat"
    }
}

@Composable
internal fun TempestaPanel(lang: String, agents: List<TempestaAgent>) {
    if (agents.isEmpty()) return
    val shape = RoundedCornerShape(12.dp)
    val pulse by rememberInfiniteTransition(label = "tempesta").animateFloat(1f, .35f, infiniteRepeatable(tween(600), RepeatMode.Reverse), label = "dot")
    val motion = LocalWindMotion.current
    Column(Modifier.padding(start = 48.dp, end = 16.dp, top = 2.dp, bottom = 8.dp).widthIn(max = 420.dp).clip(shape).background(Superficie)
        .border(1.dp, Line, shape).padding(horizontal = 12.dp, vertical = 10.dp).testTag("tempesta-panel"),
        verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(tempestaHeadline(lang, agents), color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold)
        agents.forEach { a ->
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                val dot = when (a.state) { "done" -> Green; "failed" -> Red; else -> Sea }
                Box(Modifier.size(8.dp).alpha(if (a.state == "working" && motion) pulse else 1f).clip(CircleShape).background(dot))
                Text(a.label(lang), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold)
                Text(a.model, color = Faint, fontSize = GregalSize.label, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                Text(when (a.state) {
                    "done" -> "✓"
                    "failed" -> if (lang == "en") "failed" else "no ha pogut"
                    else -> if (lang == "en") "working" else "treballant"
                }, color = if (a.state == "done") Green else Muted, fontSize = GregalSize.caption)
            }
            // Treballant, «què fa ara» val més que la descripció fixa; amb els passos al costat, discret.
            val line = (if (a.state == "working") a.now(lang).takeIf { it.isNotBlank() } else null) ?: a.desc(lang)
            val shown = if (a.steps > 0) listOf(line, tr(lang, "app.work.steps", a.steps)).filter { it.isNotBlank() }.joinToString(" · ") else line
            shown.takeIf { it.isNotBlank() }?.let {
                Text(it, color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp,
                    modifier = Modifier.padding(start = 16.dp).offset(y = (-4).dp).testTag("tempesta-desc"))
            }
        }
    }
}
