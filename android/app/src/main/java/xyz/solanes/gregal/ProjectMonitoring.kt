package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.*
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.json.JSONObject
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter

internal fun monitoredKey(source: String): String? =
    source.takeIf { it.startsWith("project:named:") || it.startsWith("project:app:") }
        ?.removePrefix("project:")?.takeIf { it.substringAfter(':').isNotBlank() }

internal data class ProjectHealth(val checked: Long, val failures: Int, val issue: String) {
    fun label(en: Boolean): String = when {
        checked == 0L -> if (en) "Waiting for first check" else "Pendent de la primera comprovació"
        failures == 1 -> if (en) "Rechecking" else "Pendent de confirmar"
        issue == "paused" -> if (en) "Stopped manually" else "Aturada manualment"
        issue == "local" -> if (en) "Local files OK" else "Fitxers locals correctes"
        issue == "deployment" -> if (en) "Deployment failed" else "Ha fallat el desplegament"
        issue == "version" -> if (en) "Unexpected version" else "Versió inesperada"
        issue == "service" -> if (en) "Service unavailable" else "Servei sense resposta"
        issue == "missing" -> if (en) "Missing index.html" else "Falta index.html"
        failures >= 2 -> if (en) "Check domain and tunnel" else "Revisa el domini i el túnel"
        else -> if (en) "Responding" else "En servei"
    }
}

internal fun parseHealth(body: JSONObject): Map<String,ProjectHealth> {
    val items = body.getJSONObject("monitors")
    return items.keys().asSequence().associateWith { key ->
        val item = items.getJSONObject(key)
        ProjectHealth(item.optLong("checked"),item.optInt("failures"),item.optString("issue"))
    }
}

internal class ProjectMonitoring(private val conn: Conn) {
    private val lock = Mutex()
    var states by mutableStateOf<Map<String,ProjectHealth>?>(null)
        private set
    var stale by mutableStateOf(false)
        private set

    suspend fun refresh(key: String? = null, enabled: Boolean = false): Boolean = lock.withLock {
        try {
            states = withContext(Dispatchers.IO) {
                val path = "/api/project-monitor"
                val api = conn.api()
                parseHealth(if (key == null) api.get(path)
                    else api.post(path,JSONObject().put("project",key).put("enabled",enabled)))
            }
            stale = false
            true
        } catch(e: Exception) {
            if (e is CancellationException) throw e
            stale = true
            false
        }
    }
}

@Composable
internal fun MonitorRow(monitor: ProjectMonitoring, ref: ProjectRef, en: Boolean,
                        onError: () -> Unit, diagnose: (String) -> Unit) {
    val items = monitor.states ?: return
    val health = items[ref.key]
    val scope = rememberCoroutineScope()
    var busy by remember { mutableStateOf(false) }
    val issue = health?.label(en).orEmpty()
    val alert = (health?.failures ?: 0) >= 2
    Row(Modifier.fillMaxWidth().padding(horizontal=8.dp),verticalAlignment=Alignment.CenterVertically) {
        Column(Modifier.weight(1f)) {
            Text(if(en) "Availability alerts" else "Avisos de disponibilitat",color=Ink,style=GregalType.bodySmall)
            val stamp = health?.checked?.takeIf { it > 0 }?.let {
                Instant.ofEpochSecond(it).atZone(ZoneId.systemDefault()).format(DateTimeFormatter.ofPattern("dd/MM HH:mm"))
            }
            val detail = when {
                monitor.stale -> if(en) "Last check unavailable" else "No s’ha pogut actualitzar"
                health == null -> if(en) "Every 5 min · after two failures" else "Cada 5 min · avís després de dues fallades"
                else -> listOfNotNull(issue,stamp).joinToString(" · ")
            }
            Text(detail,color=if(alert) Red else Muted,style=GregalType.caption)
        }
        Switch(checked=health!=null,enabled=!busy,onCheckedChange={ value ->
            busy = true
            scope.launch {
                try { if (!monitor.refresh(ref.key,value)) onError() } finally { busy = false }
            }
        })
    }
    if (alert) TextButton(onClick={ diagnose(issue) }) {
        Text(if(en) "Ask Gregal to diagnose" else "Demana un diagnòstic a Gregal")
    }
}
