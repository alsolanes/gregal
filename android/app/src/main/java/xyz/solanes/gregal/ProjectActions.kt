package xyz.solanes.gregal

import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.Alignment
import androidx.compose.material.icons.rounded.Terminal
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.automirrored.rounded.Chat
import androidx.compose.material.icons.Icons
import androidx.compose.foundation.clickable
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.ui.platform.LocalContext
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

internal data class ProjectRef(val key: String, val name: String, val source: String, val url: String = "", val deployment: String = "") {
    val named get() = key.startsWith("named:")
    fun matches(thread: WindThread) = thread.project == key ||
        (source.isNotBlank() && thread.project == "folder:$source")
}

internal fun projectChats(project: ProjectRef, sessions: List<SessionInfo>): List<CodeInboxRow> {
    if (project.source.isBlank()) return emptyList()
    val root = project.source.trimEnd('/', '\\')
    if (root.isEmpty()) return emptyList()
    return codeInbox(sessions.filter { it.workspace.trimEnd('/', '\\') == root || projectOf(it).trimEnd('/', '\\') == root })
}

internal fun projectPrompt(p: ProjectRef, request: String, edit: Boolean, en: Boolean, point: String = "", memory: String = ""): String {
    val context = listOf(p.name, p.url, p.source, p.deployment).filter(String::isNotBlank).joinToString(" · ")
    val instruction = when {
        !edit -> if (en) "Analyze only. Do not edit or publish." else "Només analitza. No modifiquis ni publiquis res."
        p.named -> if (en) "Edit the source, test and stage a private draft with publish(name=${p.name}, preview=true, visibility=private). Do not activate it."
            else "Modifica el codi, prova’l i prepara un esborrany privat amb publish(name=${p.name}, preview=true, visibility=private). No l’activis."
        else -> if (en) "Edit and test the source. Show a preview without deploying."
            else "Modifica i prova el codi. Mostra una previsualització sense publicar."
    }
    val guard = if (en) "If the source folder is unclear, ask before editing." else "Si la carpeta d’origen no és clara, pregunta abans d’editar."
    val notes = if (memory.isBlank()) "" else (if (en) "Project notes · " else "Notes del projecte · ") + memory.trim()
    return listOf(request.trim(),context,point,notes,instruction,guard).filter(String::isNotBlank).joinToString("\n")

}

@Composable
internal fun ProjectChatDialog(vm: GregalViewModel, project: ProjectRef, lang: String, edit: Boolean, point: String = "", close: () -> Unit) {
    val en = lang == "en"
    val busy by vm.windBusy.collectAsState()
    val conn by vm.conn.collectAsState()
    val prefs = LocalContext.current.getSharedPreferences("project_notes", 0)
    val id = remember(conn, project.key) { coverKey(conn,project.key) }
    var notes by remember(id) { mutableStateOf(prefs.getString(id,"").orEmpty()) }
    var saved by remember(id) { mutableStateOf(notes) }
    val scope = rememberCoroutineScope()
    var syncing by remember(id) { mutableStateOf(true) }
    var revision by remember(id) { mutableStateOf<Long?>(null) }
    var problem by remember(id) { mutableStateOf("") }
    var serverCopy by remember(id) { mutableStateOf<String?>(null) }
    fun cache(value: String) {
        saved = value
        notes = value
        prefs.edit().putString(id,value).putBoolean("$id-synced",true).apply()
    }
    suspend fun sync(write: Boolean) {
        syncing = true
        problem = ""
        val body = JSONObject().put("project",project.key)
        if (write) body.put("revision",revision).put("notes",notes.trim())
        try {
            val result = withContext(Dispatchers.IO) { conn.api().post("/api/project-memory",body) }
            val remote = result.getString("notes")
            revision = result.getLong("revision")
            if (!write && notes != remote && (notes != saved || (saved.isNotEmpty() && !prefs.getBoolean("$id-synced",false)))) {
                serverCopy = remote
            } else {
                cache(remote)
                serverCopy = null
            }
        } catch(e: Exception) {
            if (e is CancellationException) throw e
            revision = null
            problem = if(en) "Sync unavailable or notes changed. Reload before saving."
                else "Sense connexió o amb canvis en un altre dispositiu. Recarrega abans de desar."
        } finally { syncing = false }
    }
    LaunchedEffect(id) { sync(false) }
    var expanded by remember(id) { mutableStateOf(false) }
    var request by remember(project, edit) { mutableStateOf(if (edit) "" else if (en) "Review the project, diagnose any issues and propose next steps." else "Revisa el projecte, diagnostica les incidències i proposa solucions.") }
    AlertDialog(onDismissRequest = close, title = { Text((if (edit) (if (en) "Changes to " else "Canvis a ") else (if (en) "Review " else "Revisa ")) + project.name) },
        text = {
            Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(project.source.ifBlank { project.url }, style = GregalType.caption)
                if (point.isNotEmpty()) Text(point,style=GregalType.caption)
                OutlinedTextField(request, { request = it }, modifier = Modifier.fillMaxWidth(), minLines = 3, maxLines = 7,
                    label = { Text(if (en) "Ask Gregal" else "Demana-ho a Gregal") })
                if (edit) Text(if (en) "Gregal will be asked to prepare a preview without publishing."
                    else "Demanarem a Gregal una previsualització sense publicar.", style = GregalType.caption)
                TextButton(onClick = { expanded = !expanded }) {
                    Text((if (en) "Project notes" else "Memòria del projecte") +
                        if (serverCopy != null) (if(en) " · review" else " · revisa") else if (problem.isNotEmpty()) " · local" else if (notes != saved) (if (en) " · unsaved" else " · pendent de desar") else if (saved.isBlank()) "" else (if (en) " · included" else " · inclosa"))
                }
                if (expanded) {
                    Text(if (en) "Stored on your server and included in new project requests. Avoid secrets."
                        else "Es desa al servidor i s’inclou a cada nova petició des del projecte. Evita-hi contrasenyes.", style = GregalType.caption)
                    if (syncing) LinearProgressIndicator(Modifier.fillMaxWidth())
                    if (problem.isNotEmpty()) {
                        Text(problem,style=GregalType.caption)
                        TextButton(enabled=!syncing,onClick={scope.launch { sync(false) }}) {Text(if(en) "Reload" else "Recarrega")}
                    }
                    serverCopy?.let { remote ->
                        Text((if(en) "Server notes · " else "Al servidor · ") + remote.ifEmpty { "—" })
                        TextButton(enabled=!syncing,onClick={ cache(remote); serverCopy = null }) {
                            Text(if(en) "Use server notes" else "Utilitza les del servidor")
                        }
                    }
                    OutlinedTextField(notes, { notes = it.take(2000) }, modifier = Modifier.fillMaxWidth(), enabled=!syncing, minLines=2,maxLines=5,
                        label = { Text(if(en) "Stack, design, deployment" else "Tecnologies, disseny, desplegament") })
                    TextButton(enabled = !syncing && revision != null && (notes != saved || serverCopy != null), onClick = {
                        scope.launch { sync(true) }
                    }) { Text(if (serverCopy!=null) (if(en) "Replace server notes" else "Substitueix les del servidor")
                        else (if(en) "Save notes" else "Desa la memòria")) }
                }
            }
        },
        dismissButton = { TextButton(onClick = close) { Text(tr(lang, "app.photo.cancel")) } },
        confirmButton = { Button(enabled = request.isNotBlank() && !syncing && serverCopy == null && notes == saved && "gregal" !in busy, onClick = {
            if (vm.startWindConversation("gregal", projectPrompt(project, request, edit, en, point, saved), project.key)) close()
            else vm.notify(if (en) "Check your connection or try again." else "Comprova la connexió o torna-ho a provar.")
        }) { Text(if (en) "Send" else "Envia") } })
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun ProjectThreads(vm: GregalViewModel, project: ProjectRef, lang: String, favorite: Boolean = false, toggle: (() -> Unit)? = null, extra: @Composable () -> Unit = {}, edit: () -> Unit) {
    val en = lang == "en"
    val conn by vm.conn.collectAsState()
    val threads by vm.windThreads.collectAsState()
    val sessions by vm.sessions.collectAsState()
    val winds by vm.winds.collectAsState()
    val linked = remember(project, threads) { threads.filter(project::matches) }
    val code = remember(project, sessions) { projectChats(project, sessions) }
    var open by remember(conn, project.key) { mutableStateOf(false) }
    val total = linked.size + code.size
    FlowRow(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
        if (toggle != null) {
            val label = if (favorite) (if (en) "Remove favorite" else "Treu dels preferits")
                else (if (en) "Add favorite" else "Afegeix als preferits")
            IconToggleButton(checked = favorite, onCheckedChange = { toggle() },
                modifier = Modifier.semantics { contentDescription = label }) {
                Text(if (favorite) "★" else "☆", color = if (favorite) Sea else Ink, style = MaterialTheme.typography.titleLarge)
            }
        }
        TextButton(onClick = edit) { Text(if (en) "Request changes" else "Demana canvis", color = Ink) }
        TextButton(onClick = { open = true }, modifier = Modifier.testTag("project-threads-${project.key}")) {
            Text(if (en) "Chats · $total" else "Xats · $total", color = Ink)
        }
        extra()
    }
    if (!open) return
    val scope = rememberCoroutineScope()
    var search by remember { mutableStateOf("") }
    var saving by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    fun link(thread: WindThread, key: String) {
        if (saving) return
        val origin = conn
        saving = true
        scope.launch {
            try {
                withContext(Dispatchers.IO) { origin.api().linkWindThread(thread, key) }
                if (origin == vm.conn.value) { vm.loadWindThreads(); open = false }
            } catch (e: Exception) {
                if (e is CancellationException) throw e
                error = e.message.orEmpty().ifBlank { tr(lang, "webs.error") }
            } finally { saving = false }
        }
    }
    fun windName(id: String) = winds.firstOrNull { it.id == id }?.name ?: id
    AlertDialog(onDismissRequest = { open = false }, title = { Text((if (en) "Chats about " else "Xats de ") + project.name) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(search, { search = it }, modifier = Modifier.fillMaxWidth(), singleLine = true,
                    placeholder = { Text(if (en) "Search chats" else "Cerca xats") })
                if (error.isNotBlank()) Text(error, color = Red)
                LazyColumn(Modifier.heightIn(max = 400.dp)) {
                    item { Text(if (en) "Linked chats" else "Xats vinculats", fontWeight = FontWeight.Bold) }
                    if (total == 0) item { Text(if (en) "No chats linked yet" else "Encara no hi ha xats vinculats", style = GregalType.caption) }
                    items(code.filter { matchesProjectQuery(search, it.title) }) { row ->
                        ProjectChatRow(row.title, tr(lang, "vnts.code"), Icons.Rounded.Terminal) { open = false; vm.resumeSession(row.name) }
                    }
                    items(linked.filter { matchesProjectQuery(search, it.title, it.wind) }) { thread ->
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            ProjectChatRow(thread.title.ifBlank { thread.name }, windName(thread.wind), Icons.AutoMirrored.Rounded.Chat, Modifier.weight(1f)) {
                                open = false; vm.resumeWindThread(thread.wind, thread.name)
                            }
                            TextButton(enabled = !saving, onClick = { link(thread, "") }) { Text(if (en) "Unlink" else "Desvincula") }
                        }
                    }
                    item { Text(if (en) "Link an existing chat" else "Vincula un xat existent", fontWeight = FontWeight.Bold, modifier = Modifier.padding(top = 12.dp)) }
                    items(threads.filter { it.project.isBlank() && matchesProjectQuery(search, it.title, it.wind) }) { thread ->
                        ProjectChatRow(thread.title.ifBlank { thread.name }, windName(thread.wind), Icons.Rounded.Add, enabled = !saving) { link(thread, project.key) }
                    }
                }
            }
        }, confirmButton = { TextButton(onClick = { open = false }) { Text(if (en) "Close" else "Tanca") } })
}

/** Un xat del projecte: de què va a dalt i amb qui a sota. */
@Composable
private fun ProjectChatRow(title: String, who: String, icon: ImageVector, modifier: Modifier = Modifier, enabled: Boolean = true, onClick: () -> Unit) {
    Row(modifier.fillMaxWidth().clickable(enabled = enabled, onClick = onClick).padding(vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Icon(icon, null, tint = Muted, modifier = Modifier.size(20.dp))
        Column(Modifier.weight(1f)) {
            Text(title, color = Ink, fontSize = GregalSize.body, maxLines = 2, overflow = TextOverflow.Ellipsis)
            Text(who, color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}

internal fun draftBody(name: String, dir: String) = JSONObject().put("name", name.trim().lowercase())
    .put("dir", dir.trim()).put("preview", true).put("visibility", "private")

@Composable
internal fun StageWebsite(lang: String, initial: ProjectRef, close: () -> Unit, stage: (JSONObject) -> Unit) {
    val en = lang == "en"
    var name by remember(initial) { mutableStateOf(if (initial.named) initial.name else "") }
    var dir by remember(initial) { mutableStateOf(initial.source) }
    AlertDialog(onDismissRequest = close, title = { Text(if (en) "Private draft" else "Esborrany privat") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                OutlinedTextField(name, { name = it }, modifier = Modifier.fillMaxWidth(), readOnly = initial.named, singleLine = true,
                    label = { Text(if (en) "Site name" else "Nom de la web") })
                OutlinedTextField(dir, { dir = it }, modifier = Modifier.fillMaxWidth(), label = { Text(if (en) "Web folder" else "Carpeta web") })
                Text(if (en) "Choose the finished folder containing index.html. All eligible files will be included. The live site stays unchanged."
                    else "Tria la carpeta final amb index.html. S’hi inclouran tots els fitxers admesos. La web publicada es mantindrà igual.", style = GregalType.bodySmall)
            }
        }, dismissButton = { TextButton(onClick = close) { Text(tr(lang, "app.photo.cancel")) } },
        confirmButton = { Button(enabled = name.isNotBlank() && dir.isNotBlank(), onClick = {
            stage(draftBody(name, dir)); close()
        }) { Text(if (en) "Prepare" else "Prepara") } })
}
