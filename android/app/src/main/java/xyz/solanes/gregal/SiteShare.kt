package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.net.URI

internal fun siteIsLoopback(url: String): Boolean {
    val host = runCatching { URI(url).host?.lowercase()?.trim('[', ']') }.getOrNull() ?: return false
    return host == "localhost" || host == "::1" || host.startsWith("127.") && host.all { it.isDigit() || it == '.' }
}

internal data class SiteCopyPlan(val files: List<String>, val days: Int, val public: Boolean, val confirm: String)
internal data class SiteCopyLink(val link: String, val id: String = "", val public: Boolean = false)

internal object SiteCopy {
    fun plan(json: JSONObject): SiteCopyPlan {
        val array = json.getJSONArray("paths")
        val files = List(array.length()) { array.getString(it) }
        val confirm = json.getString("confirm")
        val days = json.getInt("days")
        require(files.isNotEmpty() && days in 1..365 && confirm.matches(Regex("[a-f0-9]{64}")))
        return SiteCopyPlan(files, days, json.optBoolean("public"), confirm)
    }

    fun receipt(json: JSONObject, base: String): SiteCopyLink {
        val id = json.getString("id")
        require(id.matches(Regex("[a-f0-9]{40}")))
        val path = "/share/$id/"
        require(json.getString("path") == path)
        val public = json.optBoolean("public")
        val link = if (public) json.getString("url") else base.trimEnd('/') + path
        val uri = URI(link)
        require(uri.scheme in setOf("https", "http") && !uri.host.isNullOrBlank() && uri.userInfo == null &&
            uri.rawPath.endsWith(path) && !uri.rawPath.contains("/p/") && uri.query == null && uri.fragment == null)
        return SiteCopyLink(link, id, public)
    }

    fun request(spec: WebSpec, confirm: String = ""): JSONObject {
        require(spec.scoped)
        return JSONObject().put("kind", "preview").put("preview_path", spec.url)
            .put("title", spec.title).put("confirm", confirm)
    }
}

/** A read-only review precedes the only action that can create a share.
 * Server changes dismiss it. The review hash binds the bytes and file names. */
@Composable
internal fun SiteShareDialog(
    lang: String, spec: WebSpec, conn: Conn?, base: String, onDismiss: () -> Unit,
    onCopy: (String) -> Unit, onShare: (String) -> Unit,
) {
    val en = lang == "en"
    val scope = rememberCoroutineScope()
    var plan by remember(spec, conn) { mutableStateOf<SiteCopyPlan?>(null) }
    var shared by remember(spec, conn) {
        mutableStateOf(if (spec.published && spec.access != "private")
            SiteCopyLink(base.trimEnd('/') + spec.url, public = spec.access == "public") else null)
    }
    var busy by remember { mutableStateOf(false) }
    var failed by remember { mutableStateOf(false) }
    var copied by remember { mutableStateOf(false) }
    var attempt by remember { mutableIntStateOf(0) }
    val canPrepare = spec.scoped && conn != null
    suspend fun run(action: suspend () -> Unit) {
        if (busy) return
        busy = true
        failed = false
        try { action() }
        catch (e: CancellationException) { throw e }
        catch (_: Exception) { failed = true }
        finally { busy = false }
    }
    LaunchedEffect(spec, conn, attempt) {
        if (canPrepare && shared == null && conn != null) run {
            plan = withContext(Dispatchers.IO) { SiteCopy.plan(conn.api().post("/api/shares/site", SiteCopy.request(spec))) }
        }
    }
    GregalDialog(onDismissRequest = { if (!busy) onDismiss() }) {
        Surface(color = Superficie, shape = RoundedCornerShape(24.dp), modifier = Modifier.fillMaxWidth().testTag("site-share")) {
            Column(Modifier.verticalScroll(rememberScrollState()).padding(20.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp)) {
                val ready = shared
                val review = plan
                Text(if (en) "Share site" else "Comparteix la web", color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.Bold)
                Text(spec.title, color = Ink, fontWeight = FontWeight.SemiBold)
                when {
                    ready != null -> {
                        val hint = when {
                            siteIsLoopback(ready.link) -> if (en) "This link works on the server computer or through a forwarded port. Other devices on Wi-Fi need a reachable address."
                                else "Aquest enllaç funciona a l’ordinador del servidor o amb un port redirigit. Els altres dispositius de la xarxa necessiten una adreça accessible."
                            spec.access == "lan" -> if (en) "For devices on the server’s local network." else "Per als dispositius de la mateixa xarxa local que el servidor."
                            ready.public -> if (en) "Anyone with the link can open it." else "Qualsevol persona amb l’enllaç hi pot entrar."
                            else -> if (en) "Recipients need access to the server." else "Qui rebi l’enllaç ha de poder accedir al servidor."
                        }
                        Text(hint, color = Muted, fontSize = GregalSize.small)
                        if (ready.id.isNotBlank() && review != null) Text(
                            if (en) "Snapshot expires in ${review.days} days." else "La còpia caduca d’aquí a ${review.days} dies.",
                            color = Ink, fontSize = GregalSize.small)
                        Text(ready.link, color = Ink, fontSize = GregalSize.small, modifier = Modifier.fillMaxWidth()
                            .background(SuperficieAlta, RoundedCornerShape(12.dp)).padding(12.dp).testTag("site-share-link"))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            OutlinedButton(onClick = { onCopy(ready.link); copied = true }, enabled = !busy) {
                                Text(if (copied) (if (en) "Copied" else "Copiat") else (if (en) "Copy" else "Copia"), color = Ink)
                            }
                            Button(onClick = { onShare(ready.link) }, enabled = !busy) { Text(if (en) "Share" else "Comparteix") }
                        }
                        if (ready.id.isNotBlank() && conn != null) TextButton(enabled = !busy, onClick = {
                            scope.launch { run {
                                withContext(Dispatchers.IO) { conn.api().deleteShare(ready.id) }
                                onDismiss()
                            } }
                        }) { Text(if (en) "Disable this link" else "Desactiva aquest enllaç", color = Red) }
                    }
                    !canPrepare -> Text(if (en) "Open a new preview from the updated server. The private link stays in Gregal."
                        else "Obre una vista prèvia nova amb el servidor actualitzat. L’enllaç privat queda dins de Gregal.", color = Muted)
                    review != null && !failed -> {
                        Text(if (en) "Review the files. A separate copy will be available for ${review.days} days. Later edits stay private."
                            else "Revisa els fitxers. La còpia estarà disponible durant ${review.days} dies. Els canvis posteriors quedaran en privat.", color = Muted, fontSize = GregalSize.small)
                        Text(if (review.public) {
                            if (en) "Anyone with this link can open the copy on the internet." else "Qualsevol persona amb l’enllaç podrà obrir la còpia per internet."
                        } else {
                            if (en) "Anyone with the link who can reach the server can open the copy." else "Qualsevol persona amb l’enllaç i accés al servidor podrà obrir la còpia."
                        }, color = Ink, fontSize = GregalSize.small)
                        Column(Modifier.fillMaxWidth().heightIn(max = 160.dp).background(SuperficieAlta, RoundedCornerShape(12.dp))
                            .verticalScroll(rememberScrollState()).padding(12.dp)) {
                            for (name in review.files) Text(name, color = Ink, fontSize = GregalSize.small)
                        }
                        Button(enabled = !busy, onClick = {
                            scope.launch { run {
                                shared = withContext(Dispatchers.IO) {
                                    SiteCopy.receipt(requireNotNull(conn).api().post("/api/shares/site", SiteCopy.request(spec, review.confirm)), base)
                                }
                            } }
                        }, modifier = Modifier.fillMaxWidth().testTag("site-share-confirm")) {
                            Text(if (en) "Create link for this copy" else "Crea l’enllaç de la còpia")
                        }
                    }
                }
                if (busy) LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea)
                if (failed) {
                    Text(if (en) "Could not complete the request. Check the connection and the latest version in Webs & apps."
                        else "No s’ha pogut completar la petició. Comprova la connexió i la darrera versió a Webs i apps.", color = Red, fontSize = GregalSize.small)
                    if (shared == null) TextButton(onClick = { plan = null; attempt++ }) {
                        Text(if (en) "Review files again" else "Revisa de nou els fitxers", color = Ink)
                    }
                }
                TextButton(onClick = onDismiss, enabled = !busy) { Text(if (en) "Close" else "Tanca", color = Muted) }
            }
        }
    }
}
