package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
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
 * si es van quedar a mitges, «Reprèn». El mateix que la web (winds-encarrecs.js).
 */
@Serializable
data class VentEncarrec(
    val id: String = "", val wind: String = "", val goal: String = "", val state: String = "",
    val reason: String = "", val steps: Int = 0, @SerialName("active_s") val activeS: Long = 0,
    val updated: String = "", val resumable: Boolean = false,
)

@Serializable internal class EncarrecsDto(val items: List<VentEncarrec> = emptyList())

object EncarrecLogic {
    private const val RECENT_DONE = 3
    private const val RECENT_MS = 24 * 3600 * 1000L

    fun active(state: String) = state == "live" || state == "running" || state == "waiting"

    /** Tots els que treballen o esperen, i els que necessiten atenció de les últimes 24 h (com a molt 3). Els acabats ja no es queden: la resposta del xat ja ho diu. */
    fun visible(items: List<VentEncarrec>, now: Long): List<VentEncarrec> {
        fun ms(s: String) = try { java.time.Instant.parse(s).toEpochMilli() } catch (_: Exception) { 0L }
        val on = items.filter { active(it.state) }
        val off = items.filter { !active(it.state) && it.state != "done" && now - ms(it.updated) < RECENT_MS }.take(RECENT_DONE)
        return on + off
    }

    fun spent(seconds: Long, lang: String): String {
        val s = seconds.coerceAtLeast(0)
        if (s < 60) return if (lang == "en") "under a minute" else "menys d’un minut"
        val h = s / 3600
        val m = (s % 3600 + 30) / 60
        return if (h > 0) "$h h" + (if (m > 0) " $m min" else "") else "$m min"
    }

    fun line(e: VentEncarrec, lang: String): String {
        val en = lang == "en"
        val st = when (e.state) {
            "live" -> if (en) "Working" else "Treballant"
            "running" -> if (en) "Working in the background" else "Treballant en segon pla"
            "waiting" -> if (en) "Waiting for you" else "Espera la teva resposta"
            "done" -> if (en) "Done" else "Fet"
            "blocked" -> if (en) "Needs you" else "Et necessita"
            "stopped" -> if (en) "Stopped" else "Aturat"
            "failed" -> if (en) "Could not finish" else "No ha pogut acabar"
            else -> e.state
        }
        val why = when (e.reason) {
            "budget" -> if (en) " · reached its time or step limit" else " · ha arribat al límit de temps o de passos"
            "stuck" -> if (en) " · got stuck" else " · s’ha encallat"
            else -> ""
        }
        return "$st$why · ${spent(e.activeS, lang)} · ${e.steps}" + if (en) " steps" else " passos"
    }

    /** L'acció del botó: "stop" si treballa, "resume" si es pot reprendre, null si cap. */
    fun action(e: VentEncarrec): String? = when {
        active(e.state) -> "stop"
        e.resumable -> "resume"
        else -> null
    }
}

@Composable
internal fun EncarrecsStrip(items: List<VentEncarrec>, lang: String, accent: Color, onAct: (VentEncarrec, String) -> Unit) {
    if (items.isEmpty()) return
    Column(Modifier.fillMaxWidth().padding(vertical = 6.dp).testTag("encarrecs"), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        for (e in items) {
            val shape = RoundedCornerShape(14.dp)
            Row(Modifier.fillMaxWidth().clip(shape).background(Superficie).border(1.dp, Line, shape).padding(horizontal = 12.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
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
            }
        }
    }
}
