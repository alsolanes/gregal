package xyz.solanes.gregal

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

/**
 * «Webs i apps»: tot el que els vents han construït i serveixen, en un lloc. Al
 * mòbil, amb el servidor al darrere, és el que més es fa: demanar una web o un
 * APK, i després veure'n l'enllaç, si segueix en marxa i poder-lo obrir, copiar,
 * reiniciar o treure. Té tres coses: pàgines publicades (/share/…), apps que
 * corren al servidor (/apps/…) i túnels de Cloudflare.
 */

internal data class WebItem(
    val kind: String,        // "site" | "app" | "tunnel"
    val id: String,
    val name: String,
    val url: String,         // absoluta, o "" si encara no n'hi ha
    val status: String,      // running | starting | restarting | crashed | stopped | published | open…
    val detail: String = "",
    val hasApk: Boolean = false,
    val source: String = "",
    val updated: String = "",
)

internal data class WebsState(val items: List<WebItem> = emptyList(), val loaded: Boolean = false, val error: String = "")

internal fun activeProjectName(ws: WorkspacesInfo?): String {
    val path = ws?.current?.trim().orEmpty()
    if (path.isEmpty()) return ""
    return ws?.project?.takeIf { it.isNotBlank() }
        ?: path.replace('\\', '/').trimEnd('/').substringAfterLast('/').ifEmpty { path }
}

private val projectWords = Regex("\\s+")

internal fun matchesProjectQuery(query: String, vararg fields: String): Boolean =
    query.isBlank() || query.trim().split(projectWords).all { term -> fields.any { it.contains(term, ignoreCase = true) } }

private fun absUrl(base: String, u: String): String {
    val v = u.trim()
    return when {
        v.isEmpty() -> ""
        v.startsWith("http://") || v.startsWith("https://") -> v
        v.startsWith("/") -> base.trimEnd('/') + v
        else -> v
    }
}

/**
 * L'enllaç en una línia curta per a la targeta: sense esquema i, si és llarg, amb
 * el mig retallat (127.0.0.1:8197/share/…2b86c61/). El sencer és a «Obre» i «Copia l'enllaç».
 */
internal fun shortLink(url: String): String {
    val bare = url.substringAfter("://")
    if (bare.length <= 36) return bare
    val slash = bare.indexOf('/')
    if (slash < 0) return bare
    val next = bare.indexOf('/', slash + 1)
    val head = bare.substring(0, if (next < 0) slash + 1 else next + 1)
    val tail = bare.takeLast(8)
    return if (head.length + 1 + tail.length < bare.length) "$head…$tail" else bare
}

/** Les tres respostes del servidor, plegades en una sola llista (cap d'elles és obligatòria). */
internal fun parseWebs(base: String, shares: JSONObject?, apps: JSONObject?, powers: JSONObject?): List<WebItem> {
    val out = mutableListOf<WebItem>()
    shares?.optJSONArray("shares")?.let { a ->
        for (i in 0 until a.length()) {
            val x = a.optJSONObject(i) ?: continue
            if (x.optString("kind") != "site") continue
            val id = x.optString("id")
            out += WebItem("site", id, x.optString("title").ifBlank { id.take(8) },
                absUrl(base, x.optString("url").ifBlank { "/share/$id/" }), "published",
                detail = x.optInt("files").let { if (it > 0) "$it" else "" }, source = x.optString("source"), updated = x.optString("updated").ifBlank { x.optString("created") })
        }
    }
    apps?.optJSONArray("apps")?.let { a ->
        for (i in 0 until a.length()) {
            val x = a.optJSONObject(i) ?: continue
            out += WebItem("app", x.optString("id"), x.optString("name").ifBlank { x.optString("id") },
                absUrl(base, x.optString("url").ifBlank { x.optString("path") }), x.optString("status").ifBlank { "stopped" },
                detail = x.optString("command"), source = x.optString("dir"), updated = x.optString("created"))
        }
    }
    powers?.optJSONArray("tunnels")?.let { a ->
        for (i in 0 until a.length()) {
            val x = a.optJSONObject(i) ?: continue
            val url = x.optString("url")
            out += WebItem("tunnel", x.optString("name").ifBlank { url }, x.optString("name").ifBlank { url.removePrefix("https://") },
                url, x.optString("status").ifBlank { "open" }, detail = x.optString("target"))
        }
    }
    return out
}

/** Una web amb nom (B11): <nom>.<domini> o /w/<nom>/, servida per l'amfitrió encara que l'ordinador estigui aturat. */
internal data class NamedWeb(
    val name: String,
    val host: String,        // el que es mostra: aliments.example.org o /w/aliments/
    val url: String,         // absoluta
    val visibility: String,  // public | lan | private
    val version: Int,        // activa (0 = encara cap)
    val state: String,       // live | draft | check_failed
    val problems: List<String> = emptyList(),
    val canUndo: Boolean = false,
    val latest: Int = version,
    val source: String = "",
    val updated: String = "",
    val history: List<WebRevision> = emptyList(),
)

internal fun NamedWeb.projectRef() = ProjectRef("named:$name", name, source, url,
    "active=v$version · latest=v$latest · visibility=$visibility")

internal data class NamedWebs(val sites: List<NamedWeb> = emptyList(), val canPublish: Boolean = false, val domain: String = "")

internal val WEB_VISIBILITIES = listOf("public", "lan", "private")

/** GET /api/webs → les webs amb nom del compte (camps opcionals: servidors antics no en tenen). */
internal fun parseNamedWebs(base: String, o: JSONObject?): NamedWebs {
    if (o == null) return NamedWebs()
    val out = mutableListOf<NamedWeb>()
    o.optJSONArray("sites")?.let { a ->
        for (i in 0 until a.length()) {
            val x = a.optJSONObject(i) ?: continue
            val name = x.optString("name")
            if (name.isBlank()) continue
            val probs = mutableListOf<String>()
            x.optJSONObject("check")?.optJSONArray("problems")?.let { p -> for (j in 0 until p.length()) probs += p.optString(j) }
            val vis = x.optString("visibility").takeIf { it in WEB_VISIBILITIES } ?: "private"
            val state = x.optString("state").takeIf { it in listOf("live", "draft", "check_failed") } ?: "draft"
            val latest = x.optInt("latest", x.optInt("version"))
            val versions = x.optJSONArray("versions")
            val records = (0 until (versions?.length() ?: 0)).mapNotNull { versions?.optJSONObject(it) }
            val history = records.filter { it.optInt("n") > 0 }.map {
                WebRevision(it.optInt("n"),it.optString("created"),it.optInt("files"))
            }.distinctBy { it.number }.sortedByDescending { it.number }
            val source = records.firstOrNull { it.optInt("n") == latest }?.optString("source").orEmpty()
            out += NamedWeb(name, x.optString("host").ifBlank { name }, absUrl(base, x.optString("url").ifBlank { x.optString("path") }),
                vis, x.optInt("version"), state, probs, x.optBoolean("canUndo"), latest, source, x.optString("updated"), history)
        }
    }
    return NamedWebs(out, o.optBoolean("canPublish"), o.optString("domain"))
}

private fun shareUrl(ctx: Context, url: String) {
    val send = Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, url)
    try { ctx.startActivity(Intent.createChooser(send, null).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) } catch (_: Exception) { }
}

@Composable
@OptIn(ExperimentalLayoutApi::class)
internal fun NamedWebRow(lang: String, w: NamedWeb, ctx: Context, canPublish: Boolean, review: () -> Unit, stage: () -> Unit, conn: Conn? = null, act: (String, String, JSONObject) -> Unit) {
    var askPublic by remember { mutableStateOf(false) }
    var publish by remember(w.name, w.latest, w.visibility) { mutableStateOf(false) }
    val en = lang == "en"
    val draft = w.latest > 0 && w.latest != w.version
    val dot = when (w.state) { "live" -> Green; "check_failed" -> Red; else -> Sand }
    Column(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).background(StudioPaper)
            .border(1.dp, Line, RoundedCornerShape(20.dp)).padding(14.dp).testTag("web-named"),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        ProjectBanner(w.name, "named:"+w.name, conn, lang, w.version, w.updated, "Web")
        val date = coverDate(w.updated)
        if (date.isNotEmpty()) Text((if (en) "Updated " else "Actualitzada el ") + date, color = Muted, fontSize = GregalSize.caption)
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(Modifier.size(9.dp).clip(CircleShape).background(dot))
            Text(w.host, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, maxLines = 2, overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f))
            Text(tr(lang, "webs.vis." + w.visibility), color = Muted, fontSize = GregalSize.caption)
        }
        Text(tr(lang, "webs.version") + " " + (if (w.version > 0) w.version.toString() else "–") + " · " + tr(lang, "webs.state." + w.state),
            color = Muted, fontSize = GregalSize.caption)
        if (draft) {
            Text(if (en) "Preview · v${w.latest}" else "Previsualització · v${w.latest}", color = Sea, style = GregalType.bodySmall)
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                ProjectOpen(if (en) "Preview" else "Previsualitza") {
                    act(w.name, "open", JSONObject().put("preview", true).put("version", w.latest))
                }
                if (canPublish) WebAction(if (en) "Publish" else "Publica") { publish = true }
            }
        }
        if (w.problems.isNotEmpty()) Text(w.problems.joinToString("; "), color = Red, fontSize = GregalSize.label, maxLines = 3, overflow = TextOverflow.Ellipsis)
        FlowRow(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            if (w.version > 0) {
                ProjectOpen(tr(lang, "webs.open")) { act(w.name, "open", JSONObject()) }
                WebAction(if (lang == "en") "Analyze" else "Analitza", review)
                WebAction(tr(lang, "webs.share")) { shareUrl(ctx, w.url) }
            }
            if (canPublish) WebAction(if (en) "New draft" else "Nou esborrany", stage)
            if (w.canUndo) WebAction(tr(lang, "webs.undo")) { act(w.name, "undo", JSONObject()) }
        }
        if (publish) {
            var visibility by remember { mutableStateOf(w.visibility) }
            AlertDialog(onDismissRequest = { publish = false },
                title = { Text(if (en) "Publish ${w.name} · v${w.latest}?" else "Publicar ${w.name} · v${w.latest}?") },
                text = {
                    Column {
                        Text(if (en) "Choose who can access this version. The server will check it first."
                            else "Tria qui hi podrà accedir. El servidor comprovarà la versió abans d’activar-la.")
                        WEB_VISIBILITIES.reversed().forEach { option ->
                            Row(Modifier.fillMaxWidth().clickable { visibility = option }, verticalAlignment = Alignment.CenterVertically) {
                                RadioButton(visibility == option, onClick = { visibility = option })
                                Text(tr(lang, "webs.vis.$option"))
                            }
                        }
                        if (visibility == "public") Text(tr(lang, "webs.public.confirm"), color = Red)
                    }
                }, dismissButton = { TextButton(onClick = { publish = false }) { Text(tr(lang, "app.photo.cancel")) } },
                confirmButton = { Button(onClick = {
                    publish = false
                    act(w.name, "activate", JSONObject().put("version", w.latest).put("visibility", visibility))
                }) { Text(if (en) "Publish" else "Publica") } })
        }
        // Visibilitat: es canvia sense tornar a publicar. Fer-la pública es confirma.
        if (w.version > 0) Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            for (v in WEB_VISIBILITIES) {
                val on = v == w.visibility
                Text(tr(lang, "webs.vis.$v"), color = if (on) Superficie else Ink, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium,
                    modifier = Modifier.clip(RoundedCornerShape(10.dp)).background(if (on) Ink else Ink.copy(alpha = .07f))
                        .clickable(enabled = !on) {
                            if (v == "public") askPublic = true
                            else act(w.name, "visibility", JSONObject().put("visibility", v))
                        }
                        .padding(horizontal = 10.dp, vertical = 6.dp).testTag("web-vis-$v"))
            }
        }
    }
    if (askPublic) AlertDialog(
        onDismissRequest = { askPublic = false },
        text = { Text(tr(lang, "webs.public.confirm")) },
        confirmButton = { TextButton(onClick = { askPublic = false; act(w.name, "visibility", JSONObject().put("visibility", "public")) }) { Text(tr(lang, "webs.vis.public")) } },
        dismissButton = { TextButton(onClick = { askPublic = false }) { Text(tr(lang, "btn.close")) } },
    )
}

internal fun webCopy(lang: String, key: String): String {
    val en = lang == "en"
    return when (key) {
        "title" -> if (en) "Sites and apps" else "Webs i apps"
        "sites" -> if (en) "Published" else "Publicat"
        "apps" -> if (en) "Running on the server" else "En marxa al servidor"
        "tunnels" -> if (en) "Cloudflare tunnels" else "Túnels de Cloudflare"
        "open" -> if (en) "Open" else "Obre"
        "copy" -> if (en) "Copy link" else "Copia l’enllaç"
        "copied" -> if (en) "Link copied" else "Enllaç copiat"
        "unpublish" -> if (en) "Unpublish" else "Despublica"
        "restart" -> if (en) "Restart" else "Reinicia"
        "stop" -> if (en) "Stop" else "Atura"
        "start" -> if (en) "Start" else "Engega"
        "remove" -> if (en) "Remove" else "Treu"
        "refresh" -> if (en) "Refresh" else "Actualitza"
        "empty" -> if (en) "Nothing published yet. Ask a wind: “build me a page and publish it”, or “make me an app and send me the APK”."
        else "Encara no hi ha res publicat. Demana-ho a un vent: «fes-me una web i publica-la» o «fes-me una app i passa’m l’APK»."
        "loading" -> if (en) "Loading…" else "Carregant…"
        "running" -> if (en) "running" else "en marxa"
        "starting" -> if (en) "starting" else "arrencant"
        "restarting" -> if (en) "restarting" else "reiniciant"
        "crashed" -> if (en) "crashed" else "s’ha interromput"
        "stopped" -> if (en) "stopped" else "aturada"
        "published" -> if (en) "published" else "publicada"
        "opened" -> if (en) "open" else "oberta"
        else -> key
    }
}

private fun statusColor(status: String, ok: Color, bad: Color, mid: Color): Color = when (status) {
    "running", "published", "open" -> ok
    "crashed" -> bad
    else -> mid
}

private fun copyToClipboard(ctx: Context, text: String) {
    val cm = ctx.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager ?: return
    cm.setPrimaryClip(ClipData.newPlainText("Gregal", text))
}

private fun openUrl(ctx: Context, url: String) {
    try { ctx.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) } catch (_: Exception) { }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WebsScreen(vm: GregalViewModel, onMenu: () -> Unit) {
    val lang by vm.idioma.collectAsState()
    val st by vm.webs.collectAsState()
    val workspace by vm.workspaces.collectAsState()
    val activeName = activeProjectName(workspace)
    val ctx = LocalContext.current
    val scope = rememberCoroutineScope()
    // Webs amb nom (B11): les porta /api/webs, sense passar pel ViewModel.
    val conn by vm.conn.collectAsState()
    var named by remember(conn) { mutableStateOf(NamedWebs()) }
    val monitor = remember(conn) { ProjectMonitoring(conn) }
    val focused by vm.focusedProject.collectAsState()
    LaunchedEffect(focused) { if (focused.isNotBlank()) monitor.refresh() }
    DisposableEffect(vm) { onDispose { vm.clearProjectFocus() } }
    LifecyclePoll(conn, LocalOffline.current) { while (true) { monitor.refresh(); delay(60_000) } }
    var query by remember(conn) { mutableStateOf("") }
    val en = lang == "en"
    var conversation by remember(conn) { mutableStateOf<Pair<ProjectRef, Boolean>?>(null) }
    var visual by remember(conn) { mutableStateOf<NamedWeb?>(null) }
    var point by remember(conn) { mutableStateOf("") }
    visual?.let { site ->
        val ref = site.projectRef()
        VisualPreview(conn, ref, site.latest, site.latest != site.version, en, { visual = null }) {
            point = it
            conversation = ref to true
        }
    }
    var historySite by remember(conn) { mutableStateOf<NamedWeb?>(null) }
    var staging by remember(conn) { mutableStateOf<ProjectRef?>(null) }
    var sending by remember(conn) { mutableStateOf(false) }
    conversation?.let { (project, edit) ->
        ProjectChatDialog(vm, project, lang, edit, point) {
            conversation = null
            point = ""
        }
    }
    val pins = remember(conn) { ctx.getSharedPreferences("project_pins_" + coverKey(conn,"pins"),0) }
    var favorites by remember(conn) { mutableStateOf(pins.getStringSet("keys",emptySet()).orEmpty().toSet()) }
    fun toggle(key: String) {
        favorites = if (key in favorites) favorites - key else favorites + key
        pins.edit().putStringSet("keys",favorites).apply()
    }
    @Composable fun monitorControls(ref: ProjectRef) {
        MonitorRow(monitor,ref,en, { vm.notify(if(en) "Could not change alerts" else "No s’han pogut canviar els avisos") }) { issue ->
            conversation = ref.copy(deployment=listOf(ref.deployment,issue).joinToString(" · ")) to false
        }
    }
    val websites = remember(named,query,favorites,focused) {
        named.sites.filter { if (focused.isNotEmpty()) focused == "named:"+it.name else matchesProjectQuery(query,it.name,it.host,it.url) }
            .sortedWith(projectOrder(favorites, { "named:"+it.name }, { it.updated }))
    }
    val entries = remember(st.items,query,favorites,focused) {
        st.items.filter { if (focused.isNotEmpty()) focused == it.kind+":"+it.id else matchesProjectQuery(query,it.name,it.url) }
            .sortedWith(projectOrder(favorites, { it.kind+":"+it.id }, { it.updated }))
    }
    val reloadNamed: suspend () -> Unit = {
        val api = conn.api()
        withContext(Dispatchers.IO) { runCatching { api.get("/api/webs") }.getOrNull() }
            ?.let { named = parseNamedWebs(api.base, it) }
    }
    val namedAction: (String, String, JSONObject) -> Unit = action@{ name, action, body ->
        if (sending) return@action
        sending = true
        scope.launch {
            try {
                val api = conn.api()
                val path = if (action == "stage") "/api/webs" else "/api/webs/" + Uri.encode(name) + "/" + action
                val out = withContext(Dispatchers.IO) { api.post(path, body) }
                if (conn != vm.conn.value) return@launch
                when (action) {
                    "open" -> openUrl(ctx, absUrl(api.base, out.optString("url")))
                    "stage" -> {
                        query = name
                        vm.notify(if (en) "Private draft prepared" else "Esborrany privat preparat")
                    }
                    "activate" -> vm.notify(out.optString("receipt").ifBlank {
                        if (out.optBoolean("ok")) (if (en) "Published" else "Publicada") else tr(lang, "webs.error")
                    })
                }
                reloadNamed()
            } catch (e: Exception) {
                if (e is kotlinx.coroutines.CancellationException) throw e
                if (conn == vm.conn.value) vm.notify(tr(lang, "webs.error") + e.message.orEmpty())
            } finally { sending = false }
        }
    }
    historySite?.let { site ->
        SiteHistory(site,conn,lang,named.canPublish,{ historySite = null }) { version ->
            namedAction(site.name,"activate",restoreBody(version))
        }
    }
    staging?.let { project ->
        StageWebsite(lang, project, { staging = null }) { body -> namedAction(body.getString("name"), "stage", body) }
    }
    // Es refresca en entrar i cada 10 s mentre es mira: una app que arrenca o peta es nota.
    // En segon pla no pica: només mentre la pantalla és visible.
    LifecyclePoll(conn) { while (true) { vm.loadWebs(); reloadNamed(); delay(10_000) } }
    val typing = rememberKeyboardOpen()
    LaunchedEffect(conn) { vm.loadWindThreads(); vm.loadWorkspaces(); vm.loadSessions(quiet = true) }
    val folder = workspace?.current?.takeIf { it.isNotBlank() }?.let { ProjectRef("folder:$it", activeName, it) }
    Scaffold(containerColor = StudioPaper, snackbarHost = { NoticeHost(vm) }, bottomBar = {
        if (bottomBarShown(typing)) GregalBottomBar(lang, NavDest.Projects, vm::openTab)
    }, topBar = {
        GregalTopBar(navLabel(lang, NavDest.Projects), lang, onMenu = onMenu,
            actions = {
                IconButton(onClick = { vm.go(Screen.Carpeta) }) { Icon(Icons.Rounded.Add, if (en) "New project" else "Nou projecte", tint = Sea) }
                IconButton(onClick = { vm.loadWebs(); vm.loadWorkspaces(); scope.launch { reloadNamed() } }) { Icon(Icons.Rounded.Refresh, webCopy(lang, "refresh"), tint = Ink) } })
    }) { pad ->
        Column(Modifier.fillMaxSize().padding(pad)) {
            if (focused.isEmpty() && activeName.isNotBlank() && !typing) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 6.dp)
                    .clip(RoundedCornerShape(16.dp)).background(Sea.copy(alpha = .08f))
                    .clickable { vm.go(Screen.Carpeta) }.padding(14.dp).testTag("projects-active-folder"),
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Box(Modifier.width(90.dp)) {
                        ProjectBanner("", folder?.key ?: "folder:$activeName", conn, lang, compact = true)
                    }
                    Column(Modifier.weight(1f)) {
                        Text(if (en) "Working folder" else "Carpeta activa", color = Muted, fontSize = 12.sp)
                        workspace?.stack?.takeIf { it.isNotBlank() }?.let { Text(it, color = Sea, fontSize = 12.sp) }
                        Text(activeName, color = Ink, maxLines = 1, overflow = TextOverflow.Ellipsis, fontWeight = FontWeight.SemiBold)
                    }
                    Text(if (en) "Change" else "Canvia", color = Sea)
                }
            }
            if (sending) LinearProgressIndicator(Modifier.fillMaxWidth())
            if (focused.isEmpty() && folder != null && !typing) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
                    Box(Modifier.weight(1f)) {
                        ProjectThreads(vm, folder, lang) { conversation = folder to true }
                    }
                    if (named.canPublish) TextButton(onClick = { staging = folder }) { Text(if (en) "Draft" else "Esborrany", color = Ink) }
                }
            }
            if (focused.isNotEmpty()) {
                TextButton(onClick = { query = ""; vm.clearProjectFocus() }) {
                    Text(if (en) "← All projects" else "← Tots els projectes")
                }
            } else if (named.sites.isNotEmpty() || st.items.isNotEmpty() || query.isNotEmpty()) {
                OutlinedTextField(query, { query = it }, singleLine = true,
                    placeholder = { Text(if (en) "Search by name or URL" else "Cerca per nom o adreça") },
                    shape = RoundedCornerShape(18.dp), modifier = Modifier.fillMaxWidth().padding(16.dp))
            }
            val unread = st.loaded && entries.isEmpty() && websites.isEmpty() && st.error.isNotBlank()
            if (st.error.isNotBlank() && !unread) Text(tr(lang, "webs.error") + errorText(lang, st.error), color = Red, modifier = Modifier.padding(16.dp))
            if (!st.loaded) Text(webCopy(lang, "loading"), color = Muted, modifier = Modifier.padding(20.dp))
            else if (unread) {
                if (LocalOffline.current) OfflineBoard(vm, lang)
                else ErrorBoard(tr(lang, "app.ui.errorTitle"), errorText(lang, st.error), lang, onRetry = { vm.loadWebs() })
            }
            else if (entries.isEmpty() && websites.isEmpty()) {
                Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(24.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                    if (query.isBlank()) {
                        WindFace(size = 132, style = WindStyle(windId = "ponent"))
                        Text(if (en) "No publications yet" else "Encara no has publicat res", color = Ink, fontSize = 22.sp, fontWeight = FontWeight.Bold)
                    }
                    Text(if (query.isBlank()) {
                        if (en) "Published websites and apps will appear here with their links."
                        else "Aquí veuràs les webs i les aplicacions que publiquis, amb els seus enllaços."
                    } else if (en) "No results" else "Cap resultat",
                        color = Muted, fontSize = GregalSize.body, lineHeight = 20.sp, textAlign = androidx.compose.ui.text.style.TextAlign.Center,
                        modifier = Modifier.padding(vertical = 18.dp).testTag("webs-empty"))
                    if (query.isBlank()) androidx.compose.material3.Button(
                        onClick = { vm.go(Screen.Carpeta) }
                    ) { Text(if (en) "Choose or create a folder" else "Tria o crea una carpeta") }
                }
            }
            else LazyColumn(Modifier.fillMaxSize().testTag("webs-list"), contentPadding = PaddingValues(start = 16.dp, end = 16.dp, bottom = 110.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)) {
                if (websites.isNotEmpty()) {
                    item(key = "h-named") {
                        Text(tr(lang, "webs.list"), color = Muted, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold,
                            modifier = Modifier.padding(start = 4.dp, top = 14.dp))
                    }
                    items(websites, key = { "named:" + it.name }) { w ->
                        val ref = w.projectRef()
                        NamedWebRow(lang, w, ctx, named.canPublish, { conversation = ref to false }, { staging = ref }, conn, namedAction)
                        if (w.version > 0) monitorControls(ref)
                        Row(Modifier.fillMaxWidth(),horizontalArrangement=Arrangement.SpaceEvenly) {
                            if (w.version > 0 && w.history.any { it.number != w.version }) {
                                TextButton(onClick = { historySite = w }) { Text("Versions · ${w.history.size}") }
                            }
                            if (w.latest > 0) TextButton(onClick = { visual = w }) {
                                Text(if (en) "Visual edit · v${w.latest}" else "Edició visual · v${w.latest}")
                            }
                        }
                        ProjectThreads(vm, ref, lang, ref.key in favorites, { toggle(ref.key) }) { conversation = ref to true }
                    }
                }
                for ((kind, title) in listOf("site" to "sites", "app" to "apps", "tunnel" to "tunnels")) {
                    val group = entries.filter { it.kind == kind }
                    if (group.isEmpty()) continue
                    item(key = "h-$kind") {
                        Text(webCopy(lang, title), color = Muted, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold,
                            modifier = Modifier.padding(start = 4.dp, top = 14.dp))
                    }
                    items(group, key = { it.kind + ":" + it.id }) { w ->
                        val ref = ProjectRef(w.kind + ":" + w.id, w.name, w.source, w.url)
                        WebRow(lang, w, ctx, vm)
                        if (w.kind == "app") monitorControls(ref)
                        ProjectThreads(vm, ref, lang, ref.key in favorites, { toggle(ref.key) }) { conversation = ref to true }
                    }
                }
            }
        }
    }
}

@Composable
private fun WebRow(lang: String, w: WebItem, ctx: Context, vm: GregalViewModel) {
    val ok = Green; val bad = Red; val mid = Sand
    var pending by remember(w.id) { mutableStateOf<String?>(null) }
    pending?.let { action ->
        AlertDialog(onDismissRequest = { pending = null },
            title = { Text(webCopy(lang, action) + " · " + w.name + "?") },
            dismissButton = { TextButton(onClick = { pending = null }) { Text(tr(lang, "app.photo.cancel")) } },
            confirmButton = { Button(onClick = { pending = null; vm.webAction(w, action) }) {
                Text(webCopy(lang, action))
            } })
    }
    Column(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).background(StudioPaper)
            .border(1.dp, Line, RoundedCornerShape(20.dp)).padding(14.dp).testTag("web-" + w.kind),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        val connection by vm.conn.collectAsState()
        val tag = when (w.kind) {
            "app" -> projectTech(w.detail.lowercase())
            "site" -> "Web"
            else -> if (lang == "en") "Tunnel" else "Túnel"
        }
        ProjectBanner(w.name, w.kind + ":" + w.id, connection, lang, stamp = w.updated, badge = tag)
        val date = coverDate(w.updated)
        if (date.isNotEmpty()) {
            val label = if (w.kind == "app") (if (lang == "en") "Created " else "Creada el ")
                else (if (lang == "en") "Updated " else "Actualitzada el ")
            Text(label + date, color = Muted, fontSize = GregalSize.caption)
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(Modifier.size(9.dp).clip(CircleShape).background(statusColor(w.status, ok, bad, mid)))
            Text(webCopy(lang, if (w.status == "open") "opened" else w.status), color = Muted, fontSize = GregalSize.caption)
        }
        // Un túnel ja es diu com el seu enllaç: repetir-lo no diu res.
        val link = shortLink(w.url)
        if (w.url.isNotBlank() && link != w.name) Text(link, color = Sea, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.clickable { openUrl(ctx, w.url) })
        if (w.detail.isNotBlank() && w.kind != "site") Text(w.detail, color = Muted, fontSize = GregalSize.label, maxLines = 1, overflow = TextOverflow.Ellipsis)
        Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if (w.url.isNotBlank()) {
                ProjectOpen(webCopy(lang, "open")) { openUrl(ctx, w.url) }
                WebAction(webCopy(lang, "copy")) { copyToClipboard(ctx, w.url); vm.notify(webCopy(lang, "copied")) }
            }
            when (w.kind) {
                "site" -> WebAction(webCopy(lang, "unpublish")) { pending = "unpublish" }
                "app" -> {
                    if (w.status == "running" || w.status == "starting" || w.status == "restarting") {
                        WebAction(webCopy(lang, "restart")) { vm.webAction(w, "restart") }
                        WebAction(webCopy(lang, "stop")) { vm.webAction(w, "stop") }
                    } else WebAction(webCopy(lang, "restart")) { vm.webAction(w, "restart") }
                    WebAction(webCopy(lang, "remove")) { pending = "remove" }
                }
            }
        }
    }
}

@Composable
private fun WebAction(label: String, onClick: () -> Unit) {
    Text(label, color = Ink, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium,
        modifier = Modifier.clip(RoundedCornerShape(10.dp)).background(Ink.copy(alpha = .07f)).clickable(onClick = onClick)
            .heightIn(min = 48.dp).padding(horizontal = 12.dp, vertical = 14.dp))
}



internal fun <T> projectOrder(favorites: Set<String>, key: (T) -> String, date: (T) -> String): Comparator<T> =
    compareByDescending<T> { key(it) in favorites }.thenByDescending {
        runCatching { java.time.Instant.parse(date(it)) }.getOrNull()
    }
