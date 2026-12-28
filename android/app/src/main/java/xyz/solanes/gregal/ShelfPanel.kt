package xyz.solanes.gregal

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.clickable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Search
import androidx.compose.ui.Alignment
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.net.URLEncoder
import java.text.DateFormat
import java.util.Date

internal fun shelfLabel(lang: String, key: String): String {
    val pair = when (key) {
        "skill-study" -> "Manual d’estudi desat" to "Study saved"
        "skill-save" -> "Skill desada des del xat" to "Skill saved in chat"
        "skill-cue" -> "Frase d’activació actualitzada" to "Trigger phrase updated"
        "skill-use" -> "Skill consultada" to "Skill opened"
        "skill-draft" -> "Esborrany preparat" to "Draft prepared"
        "skill-dismiss" -> "Esborrany retirat" to "Draft removed"
        "skill-good" -> "Ha funcionat" to "It worked"
        "skill-bad" -> "Ha fallat" to "It failed"
        "skill-report" -> "Revisió de skills" to "Skill review"
        "skill-auto-on" -> "Esborranys activats" to "Drafts enabled"
        "skill-auto-off" -> "Esborranys desactivats" to "Drafts disabled"
        "skill-semantic-on" -> "Cerca semàntica activada" to "Semantic search enabled"
        "skill-semantic-off" -> "Cerca semàntica desactivada" to "Semantic search disabled"
        "stable" -> "Consolidat" to "Established"
        "watch" -> "En seguiment" to "Following"
        "temporary" -> "Temporal" to "Temporary"
        "conflict" -> "Cal verificar" to "Needs verification"
        "pending" -> "Pendent" to "Pending"
        "archive" -> "Arxiva" to "Archive"
        "Activity" -> "Activitat" to "Activity"
        "Archive" -> "Arxivat" to "Archived"
        "Notes" -> "Notes" to "Notes"
        "pin" -> "Fixa" to "Pin"
        "unpin" -> "Desfixa" to "Unpin"
        "edit" -> "Edita" to "Edit"
        "restore" -> "Restaura" to "Restore"
        "delete" -> "Elimina definitivament" to "Delete permanently"
        "review" -> "Actualitza" to "Refresh"
        "expire" -> "Caducat" to "Expired"
        "update" -> "Actualitzat" to "Updated"
        "merge" -> "Fusionat" to "Merged"
        "duplicate" -> "Duplicat" to "Duplicate"
        "obsolete" -> "Obsolet" to "Obsolete"
        else -> key to key
    }
    return if (lang == "ca") pair.first else pair.second
}

private fun shelfDay(value: Long) = DateFormat.getDateInstance(DateFormat.SHORT).format(Date(value * 1000))
private fun shelfDate(value: Long) = DateFormat.getDateTimeInstance(DateFormat.SHORT, DateFormat.SHORT).format(Date(value * 1000))

@Composable
internal fun ShelfPanel(vm: GregalViewModel, lang: String, wind: String, trySkill: (String) -> Unit) {
    val origin by vm.conn.collectAsState()
    key(origin, wind) { ShelfContents(vm, lang, wind, origin, trySkill) }
}

@Composable
private fun ShelfContents(vm: GregalViewModel, lang: String, wind: String, origin: Conn, trySkill: (String) -> Unit) {
    val ca = lang == "ca"
    val scope = rememberCoroutineScope()
    var data by remember { mutableStateOf<JSONObject?>(null) }
    var busy by remember(wind) { mutableStateOf(false) }
    var error by remember(wind) { mutableStateOf(false) }
    fun request(action: String = "", id: String = "", text: String = "") {
        if (busy || vm._conn.value != origin) return
        busy = true
        error = false
        val epoch = vm.companionEpoch
        scope.launch {
            try {
                val result = withContext(Dispatchers.IO) {
                    val api = origin.api()
                    if (action.isEmpty()) api.get("/api/winds/shelf?compact=1&wind=" + URLEncoder.encode(wind, "UTF-8"))
                    else api.post(compactShelf, JSONObject().put("wind", wind).put("action", action).put("id", id).put("text", text))
                }
                if (vm.isCompanionOrigin(origin, epoch)) {
                    data = result
                    if (action.isNotEmpty()) {
                        val fresh = withContext(Dispatchers.IO) { origin.api().getWindProfile(wind) }
                        if (vm.isCompanionOrigin(origin, epoch) && vm._windProfile.value?.wind?.id == wind && fresh.wind.id == wind) {
                            vm._windProfile.value = fresh
                        }
                    }
                }
            } catch (_: Exception) { error = true } finally { busy = false }
        }
    }
    LaunchedEffect(origin, wind) { request() }
    if (busy || (data == null && !error)) LinearProgressIndicator(Modifier.fillMaxWidth())
    if (error) ShelfAction(if (ca) "No s’ha pogut completar. Torna a carregar" else "Could not complete. Reload", !busy) { request() }
    val current = data ?: return
    var cue by remember { mutableStateOf<JSONObject?>(null) }
    var improve by remember { mutableStateOf<JSONObject?>(null) }
    val search = remember { mutableStateOf("") }
    var manual by remember { mutableStateOf(false) }
    val documents = remember(origin, wind) { ShelfDocuments(origin.api(), wind) }
    ShelfBody(current, lang, busy, ::request, initial = "Skills", search = search, documents = documents,
        trySkill = { if (!busy && vm._conn.value == origin) trySkill(it) },
        editSkill = { manual = true; improve = it }, editCue = { cue = it }
    ) { manual = false; improve = it }
    cue?.let { note ->
        val epoch = remember(note) { vm.companionEpoch }
        SkillCueDialog(origin, lang, wind, note, { cue = null }) { updated ->
            cue = null
            if (vm.isCompanionOrigin(origin, epoch)) {
                error = false
                data = updated
            }
        }
    }
    improve?.let { note ->
        SkillEditor(origin, lang, wind, note, { improve = null }, startManual = manual, query = search.value) {
            improve = null
            search.value = ""
            if (note.has("Created")) request("skill-dismiss", note.getString("ID")) else request()
        }
    }
}

/** Secondary text of the librarian, in the app's small size. */
@Composable
private fun ShelfNote(text: String) = Text(text, color = Muted, style = GregalType.bodySmall)

/** A text button whose label lines up with the text above it. */
@Composable
private fun ShelfAction(label: String, enabled: Boolean, onClick: () -> Unit) =
    TextButton(onClick = onClick, enabled = enabled, contentPadding = PaddingValues(0.dp),
        modifier = Modifier.defaultMinSize(minWidth = 1.dp)) { Text(label) }

@Composable
internal fun ShelfBody(current: JSONObject, lang: String, busy: Boolean, request: (String, String, String) -> Unit,
                       initial: String = "Notes", search: MutableState<String> = remember { mutableStateOf("") },
                       trySkill: ((String) -> Unit)? = null, editSkill: ((JSONObject) -> Unit)? = null,
                       editCue: ((JSONObject) -> Unit)? = null, documents: ShelfDocuments? = null,
                       improve: (JSONObject) -> Unit) {
    val ca = lang == "ca"
    var section by remember { mutableStateOf(initial) }
    var menu by remember { mutableStateOf(false) }
    var query by search
    var filter by remember(section) { mutableStateOf("") }
    var limit by remember(section, filter, query) { mutableIntStateOf(8) }
    val catalog = remember(current, lang) { ShelfCatalog(current, lang) }
    val all = catalog.sections[section].orEmpty()
    var hits by remember(current, query) { mutableStateOf<Set<String>?>(null) }
    var searching by remember(current, query) { mutableStateOf(false) }
    var failed by remember(current, query) { mutableStateOf(false) }
    LaunchedEffect(documents, current, query, searching) {
        if (!searching || documents == null || query.isBlank()) return@LaunchedEffect
        failed = false
        try { hits = documents.search(query) }
        catch (e: CancellationException) { throw e }
        catch (_: Exception) { failed = true }
        finally { searching = false }
    }
    val learning = current.optJSONObject("Learning")
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Box {
            OutlinedButton(onClick = { menu = true }) {
                Text(shelfLabel(lang, section) + " · " + all.size)
                Icon(Icons.Rounded.ExpandMore, if (ca) "Apartats del Bibliotecari" else "Librarian sections")
            }
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                for ((name, items) in catalog.sections) {
                    DropdownMenuItem(text = { Text(shelfLabel(lang, name) + " · " + items.size) },
                        onClick = {
                            if (section !in listOf("Archive", "Skills") || name !in listOf("Archive", "Skills")) query = ""
                            section = name
                            menu = false
                        })
                }
                HorizontalDivider()
                DropdownMenuItem(enabled = !busy, text = { Text(if (ca) "Revisa i neteja ara" else "Review and clean now") },
                    onClick = { menu = false; request("review", "", "") })
            }
        }
        if (section == "Skills") Button(onClick = { improve(JSONObject()) }, enabled = !busy) {
            Text(if (ca) "Crea una skill" else "Create a skill")
        }
    }
    if (all.isNotEmpty() && section != "Activity") {
        OutlinedTextField(query, { query = it.take(128) }, singleLine = true, modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(16.dp),
            placeholder = { Text(if (ca) "Cerca per nom o tema" else "Search by name or topic") },
            leadingIcon = { Icon(Icons.Rounded.Search, null) },
            trailingIcon = { if (query.isNotEmpty()) IconButton(onClick = { query = "" }) {
                Icon(Icons.Rounded.Close, if (ca) "Esborra la cerca" else "Clear search")
            } })
    }
    if (section == "Skills" && learning != null && query.isBlank()) {
        LearningControls(learning, current.optBoolean("SemanticAvailable"), ca, busy, request) { improve(it) }
    }
    if (section == "Archive") Text(if (ca) "Pots recuperar les versions durant 30 dies." else "Restore versions for up to 30 days.", color = Muted)
    val kinds = all.map { it.optString("Kind") }.distinct()
    if (section == "Notes" && kinds.size > 1) FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        for (kind in kinds) {
            FilterChip(selected = filter == kind, onClick = { filter = if (filter == kind) "" else kind },
                label = { Text(shelfLabel(lang, kind)) })
        }
    }
    val rows = remember(catalog, section, query, filter, hits) { catalog.find(section, query, filter, hits.orEmpty()) }
    if (documents != null && query.isNotBlank() && all.any { it.optBoolean("Deferred") }) {
        when {
            searching -> LinearProgressIndicator(Modifier.fillMaxWidth())
            hits != null -> ShelfNote((if (ca) "Amb les instruccions" else "Including instructions") + " · " + rows.size)
            else -> TextButton(enabled = !busy, onClick = { searching = true }) {
                Text(if (ca) "Cerca dins les instruccions" else "Search inside instructions")
            }
        }
        if (failed) ShelfNote(if (ca) "No s’ha pogut cercar. Torna-ho a provar." else "Search failed. Try again.")
    }
    if (rows.isEmpty() && !searching) Text(when {
        query.isNotBlank() || filter.isNotEmpty() -> if (ca) "Cap coincidència. Prova un altre nom o tema." else "No matches. Try another name or topic."
        section == "Skills" -> if (ca) "Crea una skill per ensenyar un procediment a aquest vent." else "Create a skill to teach this wind a procedure."
        else -> if (ca) "Encara no hi ha entrades." else "No entries yet."
    }, color = Muted)
    for (n in rows.take(limit)) {
        if (section == "Activity") {
            Column {
                Text(catalog.event(n), color = Ink)
                Text(shelfDate(n.optLong("At")), color = Muted, style = MaterialTheme.typography.bodySmall)
            }
        } else key(n.optString("ID"), section) {
            ShelfItem(n, lang, section == "Archive", busy, request, editSkill, editCue, documents, query) { open ->
                if (learning != null && n.optJSONObject("Card") != null)
                    SkillQuality(current, learning, n, ca, section == "Archive", busy, request)
                if (section == "Skills") FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    val name = trySkillName(n)
                    if (trySkill != null && name != null) Button(onClick = { trySkill(name) }, enabled = !busy) {
                        Text(if (ca) "Prova al xat" else "Try in chat")
                    }
                    if (!n.optBoolean("Pinned")) TextButton(onClick = { open(improve) }, enabled = !busy) {
                        Text(if (ca) "Millora la skill" else "Improve skill")
                    }
                }
            }
        }
    }
    if (limit < rows.size) TextButton(onClick = { limit += 8 }) { Text(if (ca) "Mostra’n més" else "Show more") }
}

@Composable
private fun ShelfItem(n: JSONObject, lang: String, archived: Boolean, busy: Boolean, send: (String, String, String) -> Unit, editSkill: ((JSONObject) -> Unit)?,
                      editCue: ((JSONObject) -> Unit)?, documents: ShelfDocuments?, query: String,
                      details: @Composable (((JSONObject) -> Unit) -> Unit) -> Unit) {
    val ca = lang == "ca"
    val pinned = n.optBoolean("Pinned")
    val id = n.optString("ID")
    val text = n.optString("Text")
    var edit by remember { mutableStateOf("") }
    var draft by remember(text) { mutableStateOf(text) }
    val due = n.optLong(if (archived) "Until" else "Due")
    val card = n.optJSONObject("Card")
    var expanded by remember { mutableStateOf(false) }
    val title = shelfTitle(n).ifBlank { shelfLabel(lang, n.optString("Kind")) }
    val hint = card?.optString("Descripcio").orEmpty().ifBlank { text.lineSequence().firstOrNull { it.isNotBlank() }.orEmpty() }
    Surface(shape = RoundedCornerShape(18.dp), color = Superficie, border = BorderStroke(1.dp, Line)) {
        Column {
            Row(Modifier.fillMaxWidth().clickable(role = Role.Button, onClickLabel = if (expanded) {
                if (ca) "Plega" else "Collapse"
            } else if (ca) "Mostra els detalls" else "Show details") { expanded = !expanded }.padding(16.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text(title, color = Ink, fontWeight = FontWeight.SemiBold)
                    if (hint.isNotBlank() && (!expanded || card != null))
                        Text(hint, color = Muted, maxLines = if (expanded) Int.MAX_VALUE else 2, overflow = TextOverflow.Ellipsis)
                    if (pinned) Text(if (ca) "Fixat" else "Pinned", color = Sea, style = MaterialTheme.typography.labelMedium)
                }
                Icon(if (expanded) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null, tint = Muted)
            }
            if (expanded) Column(Modifier.padding(start = 16.dp, end = 16.dp, bottom = 8.dp),
                verticalArrangement = Arrangement.spacedBy(6.dp)) {
                if (!archived && editCue != null && trySkillName(n) != null)
                    CueAction(n, ca, busy, editCue)
                val scope = rememberCoroutineScope()
                var reader by remember { mutableStateOf<String?>(null) }
                var loading by remember { mutableStateOf(false) }
                var failed by remember { mutableStateOf(false) }
                fun open(action: (JSONObject) -> Unit) {
                    if (loading || busy) return
                    if (!n.optBoolean("Deferred")) { action(n); return }
                    loading = true
                    failed = false
                    scope.launch {
                        try { action(requireNotNull(documents).full(n, archived)) }
                        catch (e: CancellationException) { throw e }
                        catch (_: Exception) { failed = true }
                        finally { loading = false }
                    }
                }
                if (card != null && (n.optBoolean("Deferred") || text.length > 768)) {
                    Text(text.take(768), color = Tinta, maxLines = 4, overflow = TextOverflow.Ellipsis)
                    TextButton(onClick = { open { reader = it.getString("Text") } }, enabled = !busy && !loading) {
                        Text(if (ca) "Llegeix-ho tot" else "Read in full")
                    }
                    reader?.let { ShelfReader(title, it, query, ca) { reader = null } }
                } else SelectionContainer { Text(text, color = Tinta) }
                if (loading) LinearProgressIndicator(Modifier.fillMaxWidth())
                if (failed) ShelfAction(if (ca) "Versió no disponible. Torna a carregar" else "Revision unavailable. Reload", !busy) {
                    send("", "", "")
                }
                val about = listOfNotNull(
                    n.optLong("Checked").takeIf { it > 0 }?.let { (if (ca) "Revisat " else "Reviewed ") + shelfDay(it) },
                    due.takeIf { it > 0 }?.let { (if (archived || n.optString("Kind") == "temporary") (if (ca) "Fins al " else "Until ") else (if (ca) "Propera revisió " else "Next review ")) + shelfDay(it) },
                    n.optString("Source").ifBlank { null }).joinToString(" · ")
                for (line in listOf(about, n.optString("Reason"))) if (line.isNotBlank()) SelectionContainer { ShelfNote(line) }
                details(::open)
                val actions = if (archived) listOf("restore", "delete") else listOfNotNull(if (pinned) "unpin" else "pin", "edit", if (!pinned) "review" else null, "archive")
                var manage by remember(id) { mutableStateOf(false) }
                if (!archived && card != null) TextButton(onClick = { manage = !manage }) {
                    Text(if (ca) "Gestiona" else "Manage")
                    Icon(if (manage) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null)
                }
                if (archived || card == null || manage) FlowRow(horizontalArrangement = Arrangement.spacedBy(20.dp)) {
                    for (action in actions) ShelfAction(shelfLabel(lang, action), !busy) {
                        when {
                            action == "edit" && card != null && editSkill != null -> open(editSkill)
                            action in listOf("edit", "delete") -> edit = action
                            else -> send(action, id, "")
                        }
                    }
                }
            }
        }
    }
    if (edit.isNotEmpty()) AlertDialog(onDismissRequest = { edit = "" },
        title = { Text(shelfLabel(lang, edit)) },
        text = { if (edit == "edit") OutlinedTextField(draft, { draft = it }) else Text(text.take(200)) },
        confirmButton = { TextButton(onClick = { send(edit, id, draft); edit = "" }, enabled = !busy && (edit != "edit" || draft.isNotBlank() && draft != text)) { Text(if (ca) "Confirma" else "Confirm") } },
        dismissButton = { TextButton(onClick = { edit = "" }) { Text(if (ca) "Cancel·la" else "Cancel") } })
}

@Composable
internal fun SkillEditor(conn: Conn, lang: String, wind: String, note: JSONObject, close: () -> Unit, seed: String = "", startManual: Boolean = false, query: String = "", saved: () -> Unit) {
    val dialog = remember(conn, wind) { SkillEditDialog(close) }
    GregalDialog(onDismissRequest = dialog::leave) {
        Surface(shape = MaterialTheme.shapes.extraLarge, color = SuperficieOpaca) {
            SkillEditorForm(conn, lang, wind, note, dialog, seed, startManual, query, saved)
        }
    }
}

internal class SkillEditDialog(val close: () -> Unit) {
    var busy by mutableStateOf(false)
    var dirty by mutableStateOf(false)
    var discard by mutableStateOf(false)
    fun leave() {
        if (!busy) { if (dirty) discard = true else close() }
    }
}

@Composable
internal fun ConfirmSkillDiscard(dialog: SkillEditDialog, ca: Boolean) {
    if (dialog.discard) AlertDialog(onDismissRequest = { dialog.discard = false },
        title = { Text(if (ca) "Vols descartar els canvis?" else "Discard changes?") },
        confirmButton = { TextButton(onClick = dialog.close) { Text(if (ca) "Descarta" else "Discard") } },
        dismissButton = { TextButton(onClick = { dialog.discard = false }) { Text(if (ca) "Continua editant" else "Keep editing") } })
}

@Composable
internal fun SkillEditorForm(conn: Conn, lang: String, wind: String, note: JSONObject, dialog: SkillEditDialog,
                             seed: String = "", startManual: Boolean = false, query: String = "", saved: () -> Unit) {
    val ca = lang == "ca"
    val scope = rememberCoroutineScope()
    val prepared = note.has("Created")
    val id = if (prepared) "" else note.optString("ID")
    var brief by remember { mutableStateOf(seed) }
    val initial = note.optJSONObject("Card")?.takeIf { startManual && id.isNotEmpty() }
    var name by remember { mutableStateOf(if (prepared) note.optString("Name") else initial?.optString("Nom").orEmpty()) }
    var description by remember { mutableStateOf(if (prepared) note.optString("Description") else initial?.optString("Descripcio").orEmpty()) }
    var body by remember { mutableStateOf(when {
        prepared -> note.optString("Body")
        initial != null -> note.optString("Text")
        else -> ""
    }) }
    var generated by remember { mutableStateOf(prepared || initial != null) }
    var error by remember { mutableStateOf("") }
    val busy = dialog.busy
    fun edited() {
        dialog.dirty = true
        error = ""
    }
    fun manual() {
        if (busy) return
        val card = note.optJSONObject("Card")
        name = card?.optString("Nom").orEmpty()
        description = card?.optString("Descripcio").orEmpty()
        body = if (id.isEmpty()) brief.trim() else note.optString("Text")
        error = ""
        generated = true
    }
    fun run() {
        if (dialog.busy) return
        dialog.busy = true
        error = ""
        scope.launch {
            try {
                val api = conn.api()
                if (!generated) {
                    val payload = JSONObject().put("Wind", wind).put("ID", id).put("Brief", brief)
                    val d = withContext(Dispatchers.IO) { api.post("/api/winds/skill-draft", payload) }
                    name = d.getString("Name"); description = d.getString("Description")
                    body = d.getString("Body"); generated = true
                } else {
                    if (id.isEmpty()) {
                        val slug = windSkillSlug(name)
                        val raw = "---\nname: $slug\ndescription: " + description.trim() + "\n---\n" + body.trim()
                        val batch = agentBatch(listOf(ImportCard(slug, raw, "")), "", setOf(wind), false).put("Confirm", true)
                        val result = withContext(Dispatchers.IO) { api.importAgent(batch) }
                        if (result.optInt("Count") != 1) {
                            error = if (ca) "No s’ha desat. Comprova si el nom ja existeix." else "Not saved. Check if this name is taken."
                            return@launch
                        }
                    } else {
                        val payload = JSONObject().put("wind", wind).put("id", id).put("action", "edit").put("text", body)
                        withContext(Dispatchers.IO) { api.post(compactShelf, payload) }
                    }
                    saved()
                }
            } catch (e: Exception) {
                error = when {
                    e is ApiException && e.message?.startsWith("HTTP 409") == true -> if (ca)
                        "No s’ha desat. La fitxa ha canviat. Copia els teus canvis abans de tornar-la a obrir."
                    else "Not saved. This entry changed. Copy your edits before reopening it."
                    ca -> "No s’ha pogut completar. Revisa la connexió i torna-ho a provar."
                    else -> "Could not complete the request. Check the connection and try again."
                }
            } finally { dialog.busy = false }
        }
    }
    ConfirmSkillDiscard(dialog, ca)
    Column(Modifier.fillMaxWidth().padding(22.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Text(when {
            startManual -> if (ca) "Edita la skill" else "Edit skill"
            else -> if (ca) "Esborrany de skill" else "Skill draft"
        }, style = MaterialTheme.typography.titleLarge, color = Ink)
        Column(Modifier.weight(1f, fill = false).verticalScroll(rememberScrollState()),
            verticalArrangement = Arrangement.spacedBy(10.dp)) {
            if (!generated) {
                Text(if (ca) "El model rebrà la petició i, si escau, la skill actual." else "The model receives your request and the current skill if editing.")
                OutlinedTextField(brief, { brief = it; edited() }, enabled = !busy, minLines = 3,
                    label = { Text(if (ca) "Què vols ensenyar o canviar?" else "What should it learn or change?") })
                TextButton(onClick = ::manual, enabled = !busy) {
                    Text(if (ca) "Escriu-la a mà" else "Write manually")
                }
            } else {
                val slug = windSkillSlug(name)
                val invalid = id.isEmpty() && name.isNotEmpty() && !validWindSkillName(slug)
                OutlinedTextField(name, { name = it; edited() }, singleLine = true,
                    enabled = !busy && id.isEmpty(), isError = invalid,
                    label = { Text(if (ca) "Nom" else "Name") },
                    supportingText = {
                        if (invalid) Text(if (ca) "Fes servir lletres, números i guions. Màxim 160 caràcters." else "Use letters, numbers and dashes. Up to 160 characters.")
                        else if (slug.isNotEmpty() && name != slug) Text(slug)
                    })
                OutlinedTextField(description, { description = it; edited() }, singleLine = true,
                    enabled = !busy && id.isEmpty(), label = { Text(if (ca) "Quan cal fer-la servir" else "When to use it") })
                ShelfInstructions(body, query, ca, !busy) { body = it; edited() }
                if (id.isNotEmpty() && note.optString("Text") != body) {
                    var show by remember { mutableStateOf(false) }
                    TextButton(onClick = { show = !show }) { Text(if (ca) "Versió actual" else "Current version") }
                    if (show) ShelfReader(name, note.optString("Text"), query, ca) { show = false }
                }
            }
            if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
        }
        if (error.isNotBlank()) Text(error, color = MaterialTheme.colorScheme.error)
        FlowRow(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
            TextButton(onClick = dialog::leave, enabled = !busy) { Text(if (ca) "Cancel·la" else "Cancel") }
            val ready = when {
                !generated -> brief.isNotBlank()
                id.isEmpty() -> validWindSkill(name, description, body)
                else -> body.isNotBlank() && body != note.optString("Text")
            }
            Button(onClick = ::run, enabled = !busy && ready) {
                Text(if (generated) { if (ca) "Desa la skill" else "Save skill" } else if (ca) "Genera" else "Generate")
            }
        }
    }
}

@Composable
private fun DraftPreview(draft: JSONObject, index: Int, count: Int, ca: Boolean, busy: Boolean,
                         next: () -> Unit, review: () -> Unit, dismiss: () -> Unit) {
    Surface(Modifier.fillMaxWidth(), shape = RoundedCornerShape(16.dp),
        color = Sea.copy(alpha = 0.065f), border = BorderStroke(1.dp, Sea.copy(alpha = 0.22f))) {
        Column(Modifier.padding(horizontal = 16.dp, vertical = 12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                val position = if (count > 1) " · ${index + 1} / $count" else ""
                Text((if (ca) "Per revisar" else "To review") + position,
                    modifier = Modifier.weight(1f), color = Sea, style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold)
                if (count > 1) TextButton(onClick = next, enabled = !busy) {
                    Text(if (ca) "Següent" else "Next")
                }
            }
            Text(draft.optString("Name"), color = Ink, fontWeight = FontWeight.SemiBold, maxLines = 2,
                overflow = TextOverflow.Ellipsis)
            Text(draft.optString("Description"), color = Muted, maxLines = 2, overflow = TextOverflow.Ellipsis)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Button(enabled = !busy, onClick = review) { Text(if (ca) "Revisa l’esborrany" else "Review draft") }
                TextButton(enabled = !busy, onClick = dismiss) { Text(if (ca) "Descarta" else "Dismiss") }
            }
        }
    }
}

@Composable
private fun LearningControls(l: JSONObject, semantic: Boolean, ca: Boolean, busy: Boolean,
                             request: (String, String, String) -> Unit, review: (JSONObject) -> Unit) {
    val drafts = remember(l) { reviewableDrafts(l) }
    var selected by remember { mutableStateOf("") }
    if (drafts.isNotEmpty()) {
        val index = drafts.indexOfFirst { it.optString("ID") == selected }.coerceAtLeast(0)
        val draft = drafts[index]
        DraftPreview(draft, index, drafts.size, ca, busy,
            next = { selected = drafts[(index + 1) % drafts.size].getString("ID") },
            review = { review(draft) }, dismiss = { request("skill-dismiss", draft.getString("ID"), "") })
    }
    var open by remember { mutableStateOf(false) }
    TextButton(onClick = { open = !open }) {
        Text(if (ca) "Configura l’aprenentatge" else "Learning settings")
        Icon(if (open) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null)
    }
    if (!open) return
    ShelfNote(if (ca) "Envia al model un resum filtrat de les tasques complexes. Revisa cada esborrany abans de desar-lo."
         else "Send a filtered summary of complex tasks to the model. Review each draft before saving.")
    FilterChip(selected = l.optBoolean("Automatic"), enabled = !busy, onClick = {
        request(if (l.optBoolean("Automatic")) "skill-auto-off" else "skill-auto-on", "", "")
    }, label = { Text(if (ca) "Esborranys automàtics" else "Automatic drafts") })
    if (semantic || l.optBoolean("Semantic")) {
        ShelfNote(if (ca) "Envia la cerca i els noms i descripcions de les skills pròpies al proveïdor de vectors configurat."
             else "Send the search and wind skill names and descriptions to the configured embedding provider.")
        FilterChip(selected = l.optBoolean("Semantic"), enabled = !busy, onClick = {
            request(if (l.optBoolean("Semantic")) "skill-semantic-off" else "skill-semantic-on", "", "")
        }, label = { Text(if (ca) "Cerca semàntica" else "Semantic search") })
    }
    val uses = l.optInt("RecentUses")
    val proposed = l.optInt("RecentDrafts")
    val changes = l.optInt("RecentChanges")
    if (l.optLong("Reviewed") > 0) {
        val summary = listOfNotNull(
            skillCount(uses, ca, "ús", "usos", "use", "uses"),
            skillCount(proposed, ca, "esborrany", "esborranys", "draft", "drafts"),
            skillCount(changes, ca, "canvi", "canvis", "change", "changes")
        ).joinToString(" · ").ifEmpty { if (ca) "Sense activitat" else "No activity" }
        ShelfNote(shelfDay(l.optLong("Reviewed")) + " · 24 h · " + summary)
    }
    TextButton(enabled = !busy, onClick = { request("skill-report", "", "") }) {
        Text(if (ca) "Revisa les skills" else "Review skills")
    }
}

private fun skillCount(n: Int, ca: Boolean, single: String, plural: String, one: String, many: String): String? {
    if (n <= 0) return null
    return "$n " + if (ca) (if (n == 1) single else plural) else (if (n == 1) one else many)
}

@Composable
private fun SkillQuality(data: JSONObject, l: JSONObject, note: JSONObject, ca: Boolean, archived: Boolean,
                         busy: Boolean, request: (String, String, String) -> Unit) {
    val id = note.getString("ID")
    l.optJSONObject("Quality")?.optJSONObject(id)?.let { q ->
        val stats = listOfNotNull(
            skillCount(q.optInt("Uses"), ca, "ús", "usos", "use", "uses"),
            skillCount(q.optInt("Passed"), ca, "prova correcta", "proves correctes", "check passed", "checks passed"),
            skillCount(q.optInt("Failed"), ca, "prova fallida", "proves fallides", "check failed", "checks failed"),
            skillCount(q.optInt("Helpful"), ca, "vot positiu", "vots positius", "positive vote", "positive votes"),
            skillCount(q.optInt("Problems"), ca, "vot negatiu", "vots negatius", "negative vote", "negative votes"),
            skillCount(q.optInt("Corrections"), ca, "correcció", "correccions", "edit", "edits"),
        )
        if (stats.isNotEmpty()) ShelfNote(stats.joinToString(" · "))
        if (q.optLong("Verified") > 0) ShelfNote((if (ca) "Verificada " else "Verified ") + shelfDate(q.optLong("Verified")))
    }
    if (archived) return
    val advice = when (l.optJSONObject("Advice")?.optString(id)) {
        "duplicate" -> if (ca) "Compara les instruccions duplicades abans d’arxivar." else "Compare duplicate instructions before archiving."
        "study" -> if (ca) "Cal reforçar aquest tema. Revisa els passos i les proves." else "Study this topic and review the steps and checks."
        "recheck" -> if (ca) "Torna a comprovar si continua vigent." else "Check whether this still applies."
        else -> ""
    }
    if (advice.isNotEmpty()) ShelfNote(advice)
    if (l.optJSONObject("Advice")?.optString(id) == "duplicate" &&
        !note.optBoolean("Pinned")) {
        var confirm by remember { mutableStateOf(false) }
        ShelfAction(if (ca) "Consolida" else "Consolidate", !busy) { confirm = true }
        if (confirm) AlertDialog(onDismissRequest = { confirm = false },
            title = { Text(if (ca) "Arxiva aquesta còpia i conserva l’altra?" else "Archive this copy and keep the other?") },
            confirmButton = { TextButton(onClick = { confirm = false; request("skill-consolidate", id, "") }) { Text(if (ca) "Arxiva" else "Archive") } })
    }
    var open by remember(id) { mutableStateOf(false) }
    var target by remember(id) { mutableStateOf<JSONObject?>(null) }
    ShelfAction(if (ca) "Valora o comparteix" else "Rate or share", true) { open = !open }
    if (!open) return
    FlowRow(horizontalArrangement = Arrangement.spacedBy(20.dp)) {
        ShelfAction(if (ca) "Ha funcionat" else "It worked", !busy) { request("skill-good", id, "") }
        ShelfAction(if (ca) "Ha fallat" else "It failed", !busy) { request("skill-bad", id, "") }
        val recipients = data.optJSONArray("Recipients")
        for (i in 0 until (recipients?.length() ?: 0)) {
            val wind = recipients?.optJSONObject(i) ?: continue
            ShelfAction((if (ca) "Copia a " else "Copy to ") + wind.optString("Name"), !busy) { target = wind }
        }
    }
    target?.let { to ->
        AlertDialog(onDismissRequest = { target = null },
            title = { Text((if (ca) "Vols copiar la skill completa a " else "Copy the entire skill to ") + to.optString("Name") + "?") },
            confirmButton = { TextButton(onClick = { target = null; request("skill-copy", id, to.getString("ID")) }) { Text(if (ca) "Copia" else "Copy") } },
            dismissButton = { TextButton(onClick = { target = null }) { Text(if (ca) "Cancel·la" else "Cancel") } })
    }
}
