package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject

internal data class AgentOffer(
    val id: String, val revision: String, val label: String, val count: Int,
    val create: Boolean = true, val linked: String = "", val name: String = "",
)

/** Only the server receipt establishes a link. A matching name is a hint. */
internal class ProfileOffers {
    private var entries by mutableStateOf(emptyList<AgentOffer>())
    var index by mutableIntStateOf(0)
        private set
    val current get() = entries.getOrNull(index)
    val size get() = entries.size
    fun load(data: JSONArray?) {
        val old = current
        entries = (0 until (data?.length() ?: 0)).mapNotNull { i ->
            val o = data?.optJSONObject(i) ?: return@mapNotNull null
            val id = o.optString("ID")
            if (id.isBlank() || o.optString("Revision").isBlank()) return@mapNotNull null
            AgentOffer(id, o.optString("Revision"), o.optString("Label"), o.optInt("Count"),
                linked = o.optString("Wind"), name = o.optString("Name"))
        }.distinctBy { it.id }.sortedByDescending { it.linked.isNotEmpty() }
        index = old?.let { entries.indexOf(it).coerceAtLeast(0) } ?: 0
    }
    fun next() { if (size > 1) index = (index + 1) % size }
    fun dismissed(offer: AgentOffer) {
        if (current != offer) return
        entries = entries - offer
        if (index >= size) index = 0
    }
}

@Composable
internal fun rememberProfileOffers(conn: Conn, importing: Boolean): ProfileOffers {
    val state = remember(conn) { ProfileOffers() }
    LaunchedEffect(conn, importing) {
        if (importing) return@LaunchedEffect
        val data = withContext(Dispatchers.IO) { runCatching {
            conn.api().get("/api/winds/import-skills?offers=1")
        }.getOrNull() }
        if (data != null) state.load(data.optJSONArray("offers"))
    }
    return state
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun ProfileNotice(conn: Conn, lang: String, state: ProfileOffers, winds: List<Wind>, open: (AgentOffer) -> Unit) {
    val src = state.current ?: return
    val scope = rememberCoroutineScope()
    var busy by remember(conn, src) { mutableStateOf(false) }
    var error by remember(conn, src) { mutableStateOf(false) }
    val linked = src.linked.isNotBlank()
    val similar = winds.firstOrNull { src.name.isNotBlank() && shelfFold(it.name) == shelfFold(src.name) }
    val target = winds.firstOrNull { it.id == src.linked }?.name ?: src.linked
    fun t(ca: String, en: String) = if (lang == "en") en else ca
    val count = importCount(src.count) + t(if (src.count == 1) " disponible" else " disponibles", " available")
    val note = when {
        error -> t("No s’ha pogut descartar. Torna-ho a provar.", "Could not dismiss this profile. Try again.")
        linked -> t("Hi ha canvis al perfil vinculat a $target.", "The linked profile changed for $target.")
        src.count == 0 -> t("He trobat aquest agent al servidor.", "I found this agent on the server.")
        similar != null -> count + t(". Ja tens un vent anomenat ", ". You already have a wind named ") + similar.name + "."
        else -> count + t(" al servidor.", " on the server.")
    }
    OutlinedCard(Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 6.dp), shape = GregalShape.lg) {
        Column(Modifier.padding(start = 14.dp, end = 6.dp, bottom = 4.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(src.label, Modifier.weight(1f), fontWeight = FontWeight.SemiBold)
                if (state.size > 1) {
                    val number = (state.index + 1).toString() + t(" de ", " of ") + state.size
                    TextButton(onClick = state::next, enabled = !busy, modifier = Modifier.semantics {
                        contentDescription = t("Següent perfil", "Next profile") + " · " + number
                    }) {
                        Text(number)
                        Icon(Icons.Rounded.ChevronRight, null, modifier = Modifier.size(16.dp))
                    }
                }
                IconButton(enabled = !busy, onClick = {
                    busy = true
                    scope.launch {
                        val ok = withContext(Dispatchers.IO) { runCatching {
                            conn.api().importAgent(JSONObject().put("Source", src.id).put("Revision", src.revision).put("Dismiss", true))
                        }.isSuccess }
                        if (ok) state.dismissed(src) else error = true
                        busy = false
                    }
                }) { Icon(Icons.Rounded.Close, t("Descarta", "Dismiss"), tint = Muted, modifier = Modifier.size(18.dp)) }
            }
            Text(note, color = Muted, style = MaterialTheme.typography.bodyMedium, modifier = Modifier.padding(end = 8.dp))
            FlowRow(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                val choices = when {
                    linked -> listOf(false)
                    src.count == 0 -> listOf(true)
                    similar != null -> listOf(false, true)
                    else -> listOf(true, false)
                }
                for (create in choices) TextButton(enabled = !busy, onClick = { open(src.copy(create = create)) }) {
                    Text(when {
                        create -> t("Crea un vent", "Create a wind")
                        linked -> t("Revisa les skills", "Review skills")
                        else -> t("Importa skills", "Import skills")
                    })
                }
            }
        }
    }
}
