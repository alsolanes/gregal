package xyz.solanes.gregal

import android.content.ContentResolver
import android.net.Uri
import android.provider.DocumentsContract
import android.provider.DocumentsContract.Document
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import kotlinx.coroutines.*
import org.json.JSONArray
import org.json.JSONObject

internal data class ImportCard(val name: String, val body: String, val folder: String, val learned: Boolean = false)

internal fun agentBatch(cards: List<ImportCard>, name: String, winds: Set<String>, shared: Boolean, personaOnly: Boolean = false): JSONObject {
    require(cards.isNotEmpty() || (personaOnly && winds.isEmpty() && !shared))
    val items = JSONArray()
    cards.forEach { items.put(JSONObject().put("Name", it.name).put("Body", it.body)) }
    val body = JSONObject().put("Items", items)
    return when {
        shared -> body.put("Shared", true)
        winds.isNotEmpty() -> body.put("Winds", JSONArray(winds.toList()))
        else -> body.put("Create", name.trim().also { require(it.isNotBlank()) })
    }
}

private fun readAgentFolder(resolver: ContentResolver, tree: Uri): List<ImportCard> {
    val result = mutableListOf<ImportCard>()
    val visited = mutableSetOf<String>()
    var total = 0
    fun scan(id: String, folder: String, depth: Int) {
        if (!visited.add(id)) return
        require(depth <= 12 && visited.size <= 3000)
        val children = DocumentsContract.buildChildDocumentsUriUsingTree(tree, id)
        val columns = arrayOf(Document.COLUMN_DOCUMENT_ID, Document.COLUMN_DISPLAY_NAME, Document.COLUMN_MIME_TYPE)
        requireNotNull(resolver.query(children, columns, null, null, null)).use { rows ->
            while (rows.moveToNext()) {
                val child = rows.getString(0) ?: continue
                val label = rows.getString(1) ?: continue
                if (label.startsWith(".")) continue
                if (rows.getString(2) == Document.MIME_TYPE_DIR) scan(child, "$folder/$label", depth + 1)
                else if (label == "SKILL.md") {
                    val uri = DocumentsContract.buildDocumentUriUsingTree(tree, child)
                    val body = requireNotNull(resolver.openInputStream(uri)).use { stream ->
                        val buffer = ByteArray(262145)
                        var n = 0
                        while (n < buffer.size) {
                            val count = stream.read(buffer, n, buffer.size - n)
                            if (count <= 0) break
                            n += count
                        }
                        total += n
                        require(n < buffer.size && total <= 8388608 && result.size < 500)
                        buffer.decodeToString(0, n)
                    }
                    result.add(ImportCard(folder.substringAfterLast('/'), body, folder.trimStart('/')))
                }
            }
        }
    }
    scan(DocumentsContract.getTreeDocumentId(tree), "", 0)
    return result.sortedBy { it.name }
}

internal data class AgentOffer(val id: String, val revision: String, val label: String, val count: Int, val create: Boolean = true)

@Composable
internal fun ProfileNotice(conn: Conn, lang: String, open: (AgentOffer) -> Unit) {
    var offer by remember(conn) { mutableStateOf<AgentOffer?>(null) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(conn) {
        offer = withContext(Dispatchers.IO) { runCatching {
            val src = conn.api().get("/api/winds/import-skills?offers=1").optJSONArray("offers")?.optJSONObject(0)
            src?.let { AgentOffer(it.getString("ID"), it.getString("Revision"), it.getString("Label"), it.getInt("Count")) }
        }.getOrNull() }
    }
    val src = offer ?: return
    val ca = lang == "ca"
    ProfileNoticeCard(src, lang, open = { offer = null; open(it) }) {
        offer = null
        scope.launch {
            val ok = withContext(Dispatchers.IO) { runCatching {
                conn.api().importAgent(JSONObject().put("Source", src.id).put("Revision", src.revision).put("Dismiss", true))
            }.isSuccess }
            if (!ok) offer = src
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun ProfileNoticeCard(src: AgentOffer, lang: String, open: (AgentOffer) -> Unit, dismiss: () -> Unit) {
    val ca = lang == "ca"
    Box(Modifier.padding(horizontal = 16.dp)) {
        ImportGroup {
            Text(if (src.count == 0) (if (ca) "He trobat l’agent " else "I found the agent ") + src.label else (if (ca) "He trobat " else "I found ") + src.count + (if (ca) " skills de " else " skills from ") + src.label,
                Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp), color = Ink, fontSize = GregalSize.body)
            FlowRow(Modifier.padding(horizontal = 4.dp)) {
                TextButton(onClick = { open(src) }) { Text(if (ca) "Crea un vent" else "Create a wind") }
                if (src.count > 0) TextButton(onClick = { open(src.copy(create = false)) }) { Text(if (ca) "Importa skills" else "Import skills") }
                TextButton(onClick = dismiss) { Text(if (ca) "Descarta" else "Dismiss", color = Muted) }
            }
        }
    }
}

@Composable
internal fun AgentImport(vm: GregalViewModel, conn: Conn, lang: String, offer: AgentOffer? = null, close: () -> Unit) {
    fun t(ca: String, en: String) = if (lang == "en") en else ca
    val scope = rememberCoroutineScope()
    val resolver = LocalContext.current.contentResolver
    val winds by vm.winds.collectAsState()
    var sources by remember { mutableStateOf(emptyList<JSONObject>()) }
    var scan by remember { mutableIntStateOf(0) }
    var scanning by remember { mutableStateOf(true) }
    var loaded by remember { mutableStateOf(false) }
    var revision by remember { mutableStateOf("") }
    var profile by remember { mutableStateOf("") }
    var persona by remember { mutableStateOf("") }
    var copyPersona by remember { mutableStateOf(false) }
    var cards by remember { mutableStateOf(emptyList<ImportCard>()) }
    var selected by remember { mutableStateOf(emptySet<Int>()) }
    var targets by remember { mutableStateOf(emptySet<String>()) }
    var target by remember { mutableIntStateOf(if (offer?.create == false) 1 else 0) }
    var name by remember { mutableStateOf("") }
    var query by remember { mutableStateOf("") }
    var expanded by remember { mutableIntStateOf(-1) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var preview by remember { mutableStateOf<JSONObject?>(null) }
    var reviewedBatch by remember { mutableStateOf<JSONObject?>(null) }
    val scroll = rememberScrollState()
    fun load(read: () -> List<ImportCard>) {
        if (busy) return
        busy = true
        scope.launch {
            try {
                cards = withContext(Dispatchers.IO) { read() }
                selected = emptySet(); expanded = -1; query = ""
                error = if (cards.isEmpty()) t("No hi ha cap SKILL.md.", "No SKILL.md found.") else ""
            } catch (e: Exception) {
                error = t("No s’ha pogut llegir. Tria una carpeta de skills més petita.", "Cannot read this folder. Choose a smaller skills folder.")
            } finally { busy = false }
        }
    }
    fun choose(src: JSONObject) {
        if (busy) return
        profile = src.getString("ID")
        persona = ""; revision = ""; loaded = false
        name = src.optString("Name")
        copyPersona = false
        busy = true
        scope.launch {
            try {
                val data = withContext(Dispatchers.IO) { conn.api().get("/api/winds/import-skills?source=$profile") }
                revision = data.optString("revision", src.optString("Revision", offer?.revision.orEmpty()))
                persona = data.optString("persona")
                val list = data.optJSONArray("items") ?: JSONArray()
                cards = List(list.length()) { i -> list.getJSONObject(i).let { ImportCard(it.getString("Name"), it.getString("Body"), it.optString("Category"), it.optBoolean("Learned")) } }
                loaded = cards.isNotEmpty() || persona.isNotBlank()
                if (cards.isEmpty()) target = 0
                selected = if (src.optBoolean("Hermes") && target == 0) cards.indices.filter {
                    cards[it].learned || !list.getJSONObject(it).optBoolean("Bundled")
                }.toSet() else emptySet()
                expanded = -1; query = ""
                error = if (cards.isEmpty() && persona.isBlank()) t("Cap skill disponible.", "No skills available.") else ""
            } catch (e: Exception) {
                error = t("No es pot obrir el perfil.", "Cannot open this profile.")
            } finally { busy = false }
        }
    }
    LaunchedEffect(conn, scan) {
        scanning = true; error = ""
        val result = withContext(Dispatchers.IO) { runCatching { conn.api().get("/api/winds/import-skills") } }
        if (result.isFailure) error = t("No s’ha pogut consultar el servidor.", "Could not reach the server.")
        val list = result.getOrNull()?.optJSONArray("sources")
        sources = if (list == null) emptyList() else List(list.length()) { list.getJSONObject(it) }
        scanning = false
        if (scan == 0 && offer != null) sources.firstOrNull { it.optString("ID") == offer.id }?.let { choose(it) }
    }
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocumentTree()) { uri ->
        if (uri != null) { profile = ""; persona = ""; copyPersona = false; name = ""; load { readAgentFolder(resolver, uri) } }
    }
    val chosen = selected.map { cards[it] }
    val opened = cards.isNotEmpty() || loaded
    val personaOnly = chosen.isEmpty() && target == 0 && copyPersona && persona.isNotBlank() && profile.isNotBlank()
    val ready = (chosen.isNotEmpty() || personaOnly) && when (target) { 0 -> name.isNotBlank(); 1 -> targets.isNotEmpty(); else -> true }
    fun submit() {
        val confirm = preview != null
        val body = if (confirm) JSONObject(requireNotNull(reviewedBatch).toString()).put("Confirm", true)
            else agentBatch(chosen, name, if (target == 1) targets else emptySet(), target == 2, personaOnly)
        if (!confirm && profile.isNotBlank()) {
            body.put("Source", profile)
            if (revision.isNotBlank()) body.put("Revision", revision)
            if (target == 0 && copyPersona) body.put("Persona", persona)
        }
        busy = true; error = ""
        scope.launch {
            try {
                val result = withContext(Dispatchers.IO) { conn.api().importAgent(body) }
                if (vm.conn.value != conn) return@launch
                if (!confirm) { reviewedBatch = body; preview = result; scroll.scrollTo(0) }
                else {
                    vm.loadWinds()
                    vm.notify(if (result.optBoolean("PersonaOnly")) t("Vent creat", "Wind created") else t("Skills importades", "Skills imported") + " · " + result.getInt("Count"))
                    close()
                }
            } catch (e: Exception) {
                error = if (confirm) t("Comprova l’equip abans de repetir la importació.", "Check the team before trying again.")
                    else t("Revisa la selecció i la connexió al servidor.", "Check the selection and server connection.")
            } finally { busy = false }
        }
    }
    Dialog(onDismissRequest = { if (!busy) close() }) {
        Surface(shape = MaterialTheme.shapes.extraLarge, color = SuperficieOpaca) {
            Column(Modifier.fillMaxWidth().heightIn(max = 680.dp).padding(20.dp)) {
                Text(t("Importa un agent", "Import an agent"), style = MaterialTheme.typography.titleLarge)
                Column(Modifier.weight(1f, fill = false).verticalScroll(scroll).padding(vertical = 12.dp),
                    verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    val review = preview
                    if (scanning) {
                        ImportNote(t("Buscant agents d’Hermes…", "Looking for Hermes agents…"))
                    } else if (busy) {
                        ImportNote(t("Un moment…", "One moment…"))
                    } else if (review != null) {
                        Text(when (target) {
                            0 -> name
                            1 -> winds.filter { it.id in targets }.joinToString { it.name }
                            else -> t("Tots els meus vents i Codi", "All my winds and Codi")
                        }, style = MaterialTheme.typography.titleMedium)
                        ImportNote(t("Còpies noves", "New copies") + ": " + review.optInt("Count"))
                        if (chosen.isNotEmpty()) ImportList(t("S’importarà", "To import"), chosen.map { it.name })
                        if (target == 0 && copyPersona) ImportList(t("Instruccions de personalitat", "Personality instructions"), listOf(persona))
                        for (key in listOf("Skipped", "Changed")) review.optJSONArray(key)?.takeIf { it.length() > 0 }?.let { list ->
                            ImportList(if (key == "Skipped") t("Ja hi són", "Already present") else t("Versions que es conservaran", "Versions kept unchanged"),
                                List(list.length()) { list.getString(it) })
                        }
                        ImportNote(t("No es copien converses, memòria ni adjunts.", "Chats, memory and attachments are excluded."))
                    } else if (!opened) {
                        ImportNote(if (sources.isEmpty()) t("No he trobat agents accessibles en aquest servidor.", "No accessible agents found on this server.")
                             else t("Agents detectats. Tria quin vols importar.", "Detected agents. Choose one to import."))
                        if (sources.isNotEmpty()) ImportGroup {
                            sources.forEach { src -> ImportSource(src.getString("Label")) { choose(src) } }
                        }
                        ImportGroup {
                            ImportSource(t("Tria una carpeta del mòbil", "Choose a folder on this phone")) { picker.launch(null) }
                            ImportSource(t("Torna a buscar", "Search again")) { scan++ }
                        }
                    } else {
                        ImportNote(t("Revisa les instruccions i els possibles secrets abans d’importar.", "Check instructions for secrets before importing."))
                        if (cards.isNotEmpty()) {
                            if (cards.size > 6) OutlinedTextField(query, { query = it }, Modifier.fillMaxWidth(), label = { Text(t("Cerca", "Search")) },
                                singleLine = true, shape = RoundedCornerShape(16.dp))
                            val visible = cards.indices.filter { cards[it].folder.contains(query,true) || cards[it].name.contains(query,true) || cards[it].body.contains(query,true) }
                            ImportGroup {
                                ImportCheck(t("Totes", "All"), visible.isNotEmpty() && selected.containsAll(visible),
                                    { selected = if (it) selected + visible else selected - visible.toSet() },
                                    help = "${selected.size} " + t("de", "of") + " ${cards.size}")
                                HorizontalDivider(color = Line)
                                visible.forEach { i ->
                                    ImportCheck(cards[i].name, i in selected, { selected = if (it) selected + i else selected - i },
                                        help = cards[i].folder.takeIf { it != cards[i].name }.orEmpty(), opened = expanded == i,
                                        openLabel = t("Mostra ", "Show ") + cards[i].name, open = { expanded = if (expanded == i) -1 else i })
                                    if (expanded == i) ImportNote(cards[i].body, Modifier.padding(start = 16.dp, end = 16.dp, bottom = 12.dp))
                                }
                            }
                            if (cards.any { it.learned }) TextButton(onClick = { selected = cards.indices.filter { cards[it].learned }.toSet() }) { Text(t("Tria només les apreses", "Select only learned ones")) }
                            ImportHeading(t("On les vols?", "Where should they go?"))
                            ImportGroup {
                                listOf(t("Un vent nou","A new wind"),t("Vents concrets","Selected winds"),t("Tots els meus vents i Codi","All my winds and Codi")).forEachIndexed { i, label ->
                                    ImportChoice(label, target == i) { target = i }
                                }
                            }
                        }
                        if (target == 0) OutlinedTextField(name, { name = it }, Modifier.fillMaxWidth(), singleLine = true,
                            shape = RoundedCornerShape(16.dp), label = { Text(t("Nom del vent","Wind name")) })
                        if (target == 0 && persona.isNotEmpty()) {
                            ImportGroup {
                                ImportCheck(t("Copia les instruccions de personalitat", "Copy personality instructions"), copyPersona, { copyPersona = it })
                            }
                            if (copyPersona) OutlinedTextField(persona, { persona = it }, Modifier.fillMaxWidth(), maxLines = 6,
                                shape = RoundedCornerShape(16.dp), label = { Text(t("Instruccions", "Instructions")) })
                        }
                        if (target == 1) ImportGroup {
                            winds.forEach { w -> ImportCheck(w.name, w.id in targets, { targets = if (it) targets + w.id else targets - w.id }) }
                        }
                    }
                }
                if (busy || scanning) LinearProgressIndicator(Modifier.fillMaxWidth())
                if (error.isNotBlank()) Text(error, color = MaterialTheme.colorScheme.error)
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    TextButton(enabled = !busy, onClick = { if (preview != null) { preview = null; reviewedBatch = null } else if (opened) { loaded = false; selected = emptySet(); cards = emptyList(); persona = ""; profile = ""; copyPersona = false } else close() }) {
                        Text(if (!opened) t("Cancel·la","Cancel") else t("Torna","Back"))
                    }
                    if (opened) Button(enabled = ready && !busy && ((preview?.optInt("Count") ?: 1) > 0 || preview?.optBoolean("PersonaOnly") == true), onClick = { submit() }) {
                        Text(if (preview == null) t("Revisa","Review") else t("Importa","Import"))
                    }
                }
            }
        }
    }
}
