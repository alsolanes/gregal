package xyz.solanes.gregal

import android.content.ContentResolver
import android.net.Uri
import android.provider.DocumentsContract
import android.provider.DocumentsContract.Document
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.ui.Alignment
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import kotlinx.coroutines.*
import org.json.JSONArray
import org.json.JSONObject

internal fun agentBatch(cards: List<ImportCard>, name: String, winds: Set<String>, shared: Boolean, personaOnly: Boolean = false,
                        digests: Map<String, String> = emptyMap()): JSONObject {
    require(cards.isNotEmpty() || (personaOnly && winds.isEmpty() && !shared))
    val items = JSONArray()
    cards.forEach { items.put(it.request(digests)) }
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

@Composable
internal fun AgentImport(vm: GregalViewModel, conn: Conn, lang: String, offer: AgentOffer? = null,
                         openSkills: ((Wind) -> Unit)? = null, close: () -> Unit) {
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
    var suggested by remember { mutableStateOf(emptySet<Int>()) }
    val inspector = remember(conn, profile, revision) { ProfileCatalog(profile, revision, conn.api()) }
    val digests = remember(inspector) { mutableMapOf<String, String>() }
    val batches = remember(cards, suggested) { importBatches(cards, suggested) }
    var targets by remember { mutableStateOf(emptySet<String>()) }
    var target by remember { mutableIntStateOf(if (offer?.create == false) 1 else 0) }
    var name by remember { mutableStateOf("") }
    var query by remember { mutableStateOf("") }
    var expanded by remember { mutableIntStateOf(-1) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var preview by remember { mutableStateOf<JSONObject?>(null) }
    var reviewedBatch by remember { mutableStateOf<JSONObject?>(null) }
    val scroll = rememberLazyListState()
    var receipt by remember { mutableStateOf<JSONObject?>(null) }
    var voiceOpen by remember { mutableStateOf(false) }
    LaunchedEffect(loaded, preview, scan, receipt) { scroll.scrollToItem(0) }
    fun load(read: () -> List<ImportCard>) {
        if (busy) return
        busy = true
        scope.launch {
            try {
                cards = withContext(Dispatchers.IO) { read() }
                selected = emptySet(); suggested = emptySet(); expanded = -1; query = ""
                error = if (cards.isEmpty()) t("No hi ha cap SKILL.md.", "No SKILL.md found.") else ""
            } catch (e: Exception) {
                error = t("No s’ha pogut llegir. Tria una carpeta de skills més petita.", "Cannot read this folder. Choose a smaller skills folder.")
            } finally { busy = false }
        }
    }
    fun choose(src: JSONObject) {
        if (busy) return
        profile = src.getString("ID")
        val linked = src.optString("Wind").takeIf { id -> id.isNotBlank() && winds.any { it.id == id } }
        target = if (linked != null || (offer?.create == false && src.optString("ID") == offer.id)) 1 else 0
        targets = setOfNotNull(linked)
        persona = ""; revision = ""; loaded = false; voiceOpen = false
        name = src.optString("Name")
        copyPersona = false
        busy = true
        scope.launch {
            try {
                val data = withContext(Dispatchers.IO) { conn.api().get("/api/winds/import-skills?source=$profile&index=1") }
                revision = data.optString("revision", src.optString("Revision", offer?.revision.orEmpty()))
                persona = data.optString("persona")
                val list = data.optJSONArray("items") ?: JSONArray()
                cards = importCards(list)
                loaded = cards.isNotEmpty() || persona.isNotBlank()
                if (cards.isEmpty()) target = 0
                suggested = if (src.optBoolean("Hermes") && (target == 0 || linked != null)) personalCards(cards) else emptySet()
                selected = suggested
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
    val chosen = remember(cards, selected) { selected.sorted().map { cards[it] } }
    val indexed = remember(cards) { cards.any { it.ref.isNotEmpty() } }
    var search by remember(inspector, query) { mutableStateOf(false) }
    var searching by remember(inspector, query) { mutableStateOf(false) }
    var matches by remember(inspector, query) { mutableStateOf(emptySet<String>()) }
    var searchError by remember(inspector, query) { mutableStateOf(false) }
    LaunchedEffect(inspector, query, search) {
        if (!search || query.isBlank()) return@LaunchedEffect
        searching = true
        searchError = false
        try {
            matches = inspector.search(query.trim(), cards.size)
        } catch (e: CancellationException) { throw e }
        catch (_: Exception) { searchError = true }
        finally { searching = false; search = false }
    }
    val visible = remember(cards, query, matches) { matchingImportCards(cards, query, matches) }
    val learned = remember(cards) { cards.indices.filter { cards[it].learned }.toSet() }
    val issue = when {
        chosen.size > importMaxCards || chosen.sumOf { it.size } > importMaxBytes ->
            t("Màxim 500 skills i 8 MiB. Tria un lot més petit.", "Maximum 500 skills and 8 MiB. Select a smaller batch.")
        chosen.distinctBy { it.name }.size < chosen.size ->
            t("Tria una sola versió de cada nom.", "Select only one version of each name.")
        else -> ""
    }
    val expandedCard = cards.getOrNull(expanded)?.takeIf { it.ref.isNotBlank() }
    if (expandedCard != null && !busy && preview == null) {
        val i = expanded
        ImportCardPreview(expandedCard, inspector, lang, i in selected,
            read = { digests[expandedCard.ref] = it },
            toggle = { selected = if (i in selected) selected - i else selected + i },
            close = { expanded = -1 })
    }
    val opened = cards.isNotEmpty() || loaded
    val personaOnly = chosen.isEmpty() && target == 0 && copyPersona && persona.isNotBlank() && profile.isNotBlank()
    val ready = (chosen.isNotEmpty() || personaOnly) && issue.isEmpty() && when (target) {
        0 -> name.isNotBlank() && name.trim().codePointCount(0, name.trim().length) <= 80
        1 -> targets.size in 1..50 && targets.all { id -> winds.any { it.id == id } }
        else -> true
    }
    fun submit() {
        if (busy || receipt != null || !ready) return
        val confirm = preview != null
        val body = if (confirm) JSONObject(requireNotNull(reviewedBatch).toString()).put("Confirm", true)
            else agentBatch(chosen, name, if (target == 1) targets else emptySet(), target == 2, personaOnly, digests)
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
                if (!confirm) {
                    result.optString("Review").takeIf { it.isNotBlank() }?.let { body.put("Review", it) }
                    reviewedBatch = body
                    preview = result
                }
                else {
                    receipt = result
                    vm.loadWinds()
                }
            } catch (e: Exception) {
                if (e is ApiException && e.message?.startsWith("HTTP 409:") == true) {
                    preview = null
                    reviewedBatch = null
                    vm.loadWinds()
                    error = t("Ha canviat el perfil o el destí. Torna a triar l’agent i revisa la selecció.", "The profile or destination changed. Choose the agent and review the selection again.")
                } else error = if (confirm) t("Comprova l’equip abans de repetir la importació.", "Check the team before trying again.")
                    else t("Revisa la selecció i la connexió al servidor.", "Check the selection and server connection.")
            } finally { busy = false }
        }
    }
    val saved = receipt
    if (saved != null) {
        val id = saved.optString("Wind").ifBlank { targets.singleOrNull().takeIf { target == 1 }.orEmpty() }
        val destination = winds.firstOrNull { it.id == id }
        ImportReceipt(lang, saved.optInt("Count"), destination, target == 0, close,
            talk = { close(); vm.openWindFromHome(id) },
            skills = if (openSkills != null && destination != null) ({ close(); openSkills(destination) }) else null,
            reload = vm::loadWinds, noticePending = saved.optBoolean("NoticePending"))
        return
    }
    Dialog(onDismissRequest = { if (!busy) close() }) {
        Surface(shape = MaterialTheme.shapes.extraLarge) {
            Column(Modifier.fillMaxWidth().heightIn(max = 680.dp).padding(20.dp)) {
                val review = preview
                Text(t("Importa un agent", "Import an agent"), style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.SemiBold)
                val step = if (review != null) 3 else if (opened) 2 else 1
                Text("$step / 3  ·  " + when (step) {
                    1 -> t("Origen", "Source")
                    2 -> t("Destí i skills", "Destination and skills")
                    else -> t("Revisió", "Review")
                }, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                LazyColumn(Modifier.weight(1f, fill = false).padding(vertical = 10.dp), state = scroll,
                    verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    item("plan") { Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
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
                        Text(t("Còpies noves", "New copies") + " · " + review.optInt("Count"),
                            color = MaterialTheme.colorScheme.primary, fontWeight = FontWeight.SemiBold)
                        ImportNote(t("No es copien converses, memòria ni adjunts.", "Chats, memory and attachments are excluded."))
                        review.optJSONArray("ExternalTools")?.let { list ->
                            ImportNames(t("Comprova les eines del proveïdor", "Check provider-specific tools"),
                                List(list.length()) { list.getString(it) })
                        }
                        for (key in listOf("Changed", "Skipped")) review.optJSONArray(key)?.let { list ->
                            val label = if (key == "Skipped") t("Ja hi són", "Already present") else t("Versions que es conservaran", "Versions kept unchanged")
                            ImportNames(label, List(list.length()) { list.getString(it) })
                        }
                        if (target == 0 && copyPersona) {
                            Text(t("Instruccions de personalitat", "Profile instructions"), style = MaterialTheme.typography.labelLarge)
                            Text(persona, style = MaterialTheme.typography.bodyMedium)
                        }
                        ImportNames(t("Selecció", "Selected"), chosen.map { it.name })
                    } else if (!opened) {
                        ImportNote(if (sources.isEmpty()) t("No he trobat agents accessibles en aquest servidor.", "No accessible agents found on this server.")
                             else t("Agents detectats. Tria quin vols importar.", "Detected agents. Choose one to import."))
                        ImportGroup {
                            sources.forEach { src ->
                                ImportSource(src.getString("Label") + " · " + importCount(src.optInt("Count"))) { choose(src) }
                                HorizontalDivider(color = Line)
                            }
                            ImportSource(t("Torna a buscar", "Search again")) { scan++ }
                        }
                        var manual by remember { mutableStateOf(false) }
                        TextButton(onClick = { manual = !manual }) { Text(t("Altres opcions", "Other options")) }
                        if (manual) ImportGroup {
                            ImportSource(t("Tria una carpeta del mòbil", "Choose a folder on this phone")) { picker.launch(null) }
                        }
                    } else {
                        if (cards.isNotEmpty()) ImportHeading(t("Per a qui?", "Who is it for?"))
                        if (cards.isNotEmpty()) FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                            listOf(t("Vent nou","New wind"), t("Vents","Winds"), t("Compte","Account")).forEachIndexed { i, label ->
                                FilterChip(selected = target == i, onClick = { target = i }, label = { Text(label) })
                            }
                        }
                        if (target == 2) Text(t("Disponibles per a tots els meus vents i Codi.", "Available to all my winds and Codi."))
                        if (target == 0) OutlinedTextField(name, { name = it }, singleLine = true,
                            label = { Text(t("Nom del vent","Wind name")) }, modifier = Modifier.fillMaxWidth())
                        if (target == 0 && persona.isNotEmpty()) {
                            ImportCheck(t("Copia les instruccions de personalitat", "Copy personality instructions"), copyPersona, {
                                copyPersona = it
                                if (it) voiceOpen = true
                            })
                            TextButton(onClick = { voiceOpen = !voiceOpen }) {
                                Text(if (voiceOpen) t("Amaga SOUL.md", "Hide SOUL.md") else t("Revisa SOUL.md", "Review SOUL.md"))
                            }
                            if (voiceOpen) OutlinedTextField(persona, { persona = it }, maxLines = 6, label = { Text("SOUL.md") })
                        }
                        if (target == 1) ImportGroup {
                            winds.forEach { w ->
                                ImportCheck(w.name, w.id in targets, { targets = if (it) targets + w.id else targets - w.id })
                            }
                        }
                        if (cards.isNotEmpty()) {
                            HorizontalDivider()
                            ImportNote(t("Revisa les instruccions i els possibles secrets abans d’importar.", "Check instructions for secrets before importing."))
                            ImportBatches(lang, batches, cards) { selected = it; query = "" }
                            OutlinedTextField(query, { query = it.take(128) }, label = { Text(t("Cerca skills", "Search skills")) },
                                singleLine = true, modifier = Modifier.fillMaxWidth())
                            if (indexed && query.isNotBlank()) {
                                TextButton(enabled = !searching, onClick = { search = true }) {
                                    Text(t("Cerca dins les instruccions", "Search inside instructions"))
                                }
                                if (searching) LinearProgressIndicator(Modifier.fillMaxWidth())
                                if (searchError) Text(t("Reobre el perfil i torna-ho a provar.", "Reopen the profile and try again."),
                                    color = MaterialTheme.colorScheme.error)
                            }
                            ImportSelection(lang, visible, selected, learned) { selected = it }
                            if (visible.isEmpty() && !searching) Text(t("Cap coincidència", "No matches"), color = Muted)
                        }
                    }
                    } }
                    if (!busy && opened && review == null) items(visible.size, key = { "skill-" + visible[it] }) { k ->
                        val i = visible[k]
                        ImportSkillRow(cards[i], i in selected, expanded == i,
                            onCheck = { selected = if (it) selected + i else selected - i },
                            onExpand = { expanded = if (expanded == i) -1 else i })
                    }
                }
                if (opened && !busy && review == null && cards.isNotEmpty()) {
                    val hidden = selected.size - visible.count { it in selected }
                    val suffix = if (hidden == 0) "" else " · " + hidden + t(if (hidden == 1) " oculta" else " ocultes", " hidden")
                    Text(t("Selecció", "Selected") + " · " + selected.size + " / " + cards.size + suffix,
                        style = MaterialTheme.typography.labelMedium, color = Muted)
                    if (issue.isNotEmpty()) Text(issue, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.error)
                }
                if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
                if (error.isNotBlank()) Text(error, color = MaterialTheme.colorScheme.error)
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    TextButton(enabled = !busy, onClick = { if (preview != null) { preview = null; reviewedBatch = null; error = "" } else if (opened) { loaded = false; expanded = -1; selected = emptySet(); suggested = emptySet(); cards = emptyList(); persona = ""; profile = ""; copyPersona = false; target = 0; targets = emptySet(); error = "" } else close() }) {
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

@Composable
private fun ImportNames(label: String, names: List<String>) {
    if (names.isEmpty()) return
    var show by remember(names) { mutableStateOf(false) }
    if (names.size > 5) {
        TextButton(onClick = { show = !show }) {
            Text(label + " · " + names.size + if (show) "  ▴" else "  ▾")
        }
        if (!show) return
    } else Text(label, style = MaterialTheme.typography.labelLarge)
    Text(names.joinToString(), style = MaterialTheme.typography.bodyMedium)
}

internal fun importCount(count: Int) = if (count == 1) "1 skill" else "$count skills"

internal fun matchingImportCards(cards: List<ImportCard>, query: String, matches: Set<String> = emptySet()): List<Int> {
    val term = foldNote(query)
    return if (term.isEmpty()) cards.indices.toList() else cards.indices.filter { i ->
        val c = cards[i]
        c.ref in matches || term in foldNote(c.folder + " " + c.name + " " + c.description) || c.body.contains(query.trim(), true)
    }
}

@Composable
internal fun ImportSkillRow(card: ImportCard, checked: Boolean, expanded: Boolean, onCheck: (Boolean) -> Unit, onExpand: () -> Unit) {
    Column(Modifier.fillMaxWidth()) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Checkbox(checked, onCheck, modifier = Modifier.semantics { contentDescription = card.name })
            TextButton(onClick = onExpand, modifier = Modifier.weight(1f).testTag("preview-" + card.name)) {
                Column(Modifier.fillMaxWidth()) {
                    Text(card.name, maxLines = 2, overflow = TextOverflow.Ellipsis)
                    val summary = listOf(card.folder, card.description).filter { it.isNotBlank() }.joinToString(" · ")
                    if (summary.isNotEmpty()) Text(summary, color = Muted, style = MaterialTheme.typography.bodySmall,
                        maxLines = 2, overflow = TextOverflow.Ellipsis)
                }
            }
        }
        if (expanded && card.ref.isEmpty()) Text(card.body, style = MaterialTheme.typography.bodySmall)
    }
}

@Composable
internal fun ImportReceipt(lang: String, count: Int, wind: Wind?, created: Boolean, close: () -> Unit,
                           talk: () -> Unit, skills: (() -> Unit)?, reload: () -> Unit, noticePending: Boolean = false) {
    val en = lang == "en"
    Dialog(onDismissRequest = close) {
        Surface(shape = MaterialTheme.shapes.extraLarge) {
            LazyColumn(Modifier.fillMaxWidth().padding(22.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                item {
                    Text(if (created) (if (en) "Wind created" else "Vent creat")
                        else if (en) "Import complete" else "Importació feta", style = MaterialTheme.typography.titleLarge)
                }
                if (wind != null) item {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        WindHalo(androidx.compose.ui.graphics.Color(wind.argb), wind.faceStyle, size = 52, mood = WindMood.HAPPY)
                        Column {
                            Text(wind.name, fontWeight = FontWeight.SemiBold)
                            Text(importCount(count), color = Muted)
                        }
                    }
                    Button(onClick = talk, modifier = Modifier.fillMaxWidth()) {
                        Text(if (en) "Open chat" else "Obre el xat")
                    }
                    if (skills != null) OutlinedButton(onClick = skills, modifier = Modifier.fillMaxWidth()) {
                        Text(if (en) "Open skills" else "Obre les skills")
                    }
                } else item {
                    Text(importCount(count))
                    if (created) TextButton(onClick = reload) { Text(if (en) "Refresh team" else "Actualitza l’equip") }
                }
                if (noticePending) item {
                    Text(if (en) "Imported. The profile notice may reappear." else "Importació feta. L’avís del perfil podria tornar a aparèixer.", color = Muted)
                }
                item { TextButton(onClick = close, modifier = Modifier.fillMaxWidth()) { Text(if (en) "Close" else "Tanca") } }
            }
        }
    }
}
