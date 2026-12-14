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

internal data class ProjectHealth(val checked: Long, val failures: Int, val issue: String, val diagnosis: JSONObject? = null) {
    fun repairLabel(en: Boolean): String? {
        if (failures < 2 || diagnosis == null) return null
        return when (diagnosis.optString("action")) {
            "restart" -> if (en) "Restart service" else "Reinicia el servei"
            "restore" -> {
                val n = diagnosis.optInt("version")
                if (n <= 0) return null
                val access = tr(if (en) "en" else "ca", "webs.vis." + diagnosis.optString("visibility"))
                if (en) "Restore v$n · $access" else "Recupera la v$n · $access"
            }
            else -> null
        }
    }

    fun reason(en: Boolean): String = when (diagnosis?.optString("cause")) {
        "crash" -> if (en) "The process stopped. Restart uses the saved command." else "El procés s’ha aturat. El reinici utilitza l’ordre desada."
        "port" -> if (en) "Process running, port not responding." else "El procés està en marxa però el port no respon."
        "retry" -> if (en) "Automatic restart in progress." else "Reinici automàtic en curs."
        "directory" -> if (en) "The service folder is unavailable." else "No es pot obrir la carpeta del servei."
        "candidate" -> if (en) "A different version failed verification. Check its assets." else "Una altra versió ha fallat la verificació. Revisa’n els recursos."
        "missing" -> if (en) "The active version has no index.html." else "Falta index.html a la versió activa."
        "http" -> if (en) "Unexpected HTTP response. Review routing." else "Resposta HTTP inesperada. Revisa la ruta."
        "unreachable" -> if (en) "Cannot reach the public address. Check the tunnel and domain." else "Adreça pública inaccessible. Revisa el túnel i el domini."
        else -> ""
    }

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
        ProjectHealth(item.optLong("checked"),item.optInt("failures"),item.optString("issue"),body.optJSONObject("diagnoses")?.optJSONObject(key))
    }
}

internal class ProjectMonitoring(private val conn: Conn) {
    private val lock = Mutex()
    var states by mutableStateOf<Map<String,ProjectHealth>?>(null)
        private set
    var stale by mutableStateOf(false)
        private set

    suspend fun repair(key: String, health: ProjectHealth): Boolean = lock.withLock {
        val body = JSONObject().put("project",key).put("checked",health.checked).put("diagnosis",health.diagnosis)
        withContext(Dispatchers.IO) { conn.api().post("/api/project-repair",body).getBoolean("verified") }
    }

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
    var result by remember(ref.key) { mutableStateOf("") }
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
    if (alert && health != null) {
        val reason = health.reason(en)
        if (reason.isNotBlank()) Text(reason,style=GregalType.bodySmall,color=Ink)
        health.repairLabel(en)?.let { label ->
            Button(enabled=!busy && !monitor.stale, onClick={
                busy = true
                result = ""
                scope.launch {
                    try {
                        result = if (monitor.repair(ref.key,health)) {
                            if(en) "Verified · available again" else "Verificat · torna a estar disponible"
                        } else if(en) "Action applied. Recovery not verified." else "Acció aplicada. Recuperació pendent de verificar."
                    } catch (e: Exception) {
                        if (e is CancellationException) throw e
                        result = if(en) "Repair not confirmed. Review current status." else "Reparació sense confirmar. Revisa l’estat actual."
                    } finally {
                        busy = false
                    }
                    monitor.refresh()
                }
            }) { Text(label) }
        }
        TextButton(enabled=!busy,onClick={ diagnose("$issue · $reason") }) {
            Text(if(en) "Investigate in chat" else "Investiga-ho al xat")
        }
    }
    if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
    if (result.isNotBlank()) Text(result,style=GregalType.bodySmall,color=Ink)
}
