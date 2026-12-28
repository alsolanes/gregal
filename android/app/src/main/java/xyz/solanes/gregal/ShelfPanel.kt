package xyz.solanes.gregal

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.net.URLEncoder
import java.text.DateFormat
import java.util.Date

internal fun shelfLabel(lang: String, key: String): String {
    val pair = when (key) {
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
        "Notes" -> "Coneixement" to "Knowledge"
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
internal fun ShelfPanel(vm: GregalViewModel, lang: String, wind: String) {
    val ca = lang == "ca"
    val scope = rememberCoroutineScope()
    val origin by vm.conn.collectAsState()
    var data by remember(origin, wind) { mutableStateOf<JSONObject?>(null) }
    var busy by remember(wind) { mutableStateOf(false) }
    var error by remember(wind) { mutableStateOf(false) }
    fun request(action: String = "", id: String = "", text: String = "") {
        if (busy) return
        busy = true
        error = false
        val origin = vm._conn.value
        val epoch = vm.companionEpoch
        scope.launch {
            try {
                val result = withContext(Dispatchers.IO) {
                    val api = origin.api()
                    if (action.isEmpty()) api.get("/api/winds/shelf?wind=" + URLEncoder.encode(wind, "UTF-8"))
                    else api.post("/api/winds/shelf", JSONObject().put("wind", wind).put("action", action).put("id", id).put("text", text))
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
    if (data == null && !busy && !error) {
        OutlinedButton(onClick = { request() }) { Text(if (ca) "Obre el Bibliotecari" else "Open librarian") }
        return
    }
    Text(if (ca) "Bibliotecari" else "Librarian", style = GregalType.heading, color = Ink)
    ShelfNote(if (ca) "Les notes fixades es conserven. Pots recuperar les arxivades durant 30 dies." else "Pinned notes are protected. Archived notes can be restored for 30 days.")
    if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
    if (error) ShelfAction(if (ca) "No s’ha pogut completar. Torna a carregar" else "Could not complete. Reload", !busy) { request() }
    var improve by remember(origin, wind) { mutableStateOf<JSONObject?>(null) }
    improve?.let { note ->
        SkillEditor(origin, lang, wind, note, { improve = null }) {
            improve = null
            if (note.has("Created")) request("skill-dismiss", note.getString("ID")) else request()
        }
    }
    data?.let { shelf -> ShelfBody(shelf, lang, busy, ::request) { improve = it } }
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
private fun ShelfCard(content: @Composable ColumnScope.() -> Unit) =
    Surface(shape = RoundedCornerShape(18.dp), color = Superficie, border = BorderStroke(1.dp, Line), modifier = Modifier.fillMaxWidth()) {
        Column(Modifier.padding(start = 16.dp, end = 16.dp, top = 14.dp, bottom = 6.dp), verticalArrangement = Arrangement.spacedBy(6.dp), content = content)
    }

@Composable
internal fun ShelfBody(data: JSONObject, lang: String, busy: Boolean, request: (String, String, String) -> Unit, improve: (JSONObject) -> Unit) {
    val ca = lang == "ca"
    var section by remember { mutableStateOf("Notes") }
    var filter by remember(section) { mutableStateOf("") }
    var limit by remember(section, filter) { mutableIntStateOf(8) }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
        Button(onClick = { request("review", "", "") }, enabled = !busy) { Text(if (ca) "Revisa i neteja ara" else "Review and clean now") }
        ShelfAction(if (ca) "Crea una skill" else "Create a skill", !busy) { improve(JSONObject()) }
    }
    val learning = data.optJSONObject("Learning")
    if (learning != null) LearningControls(learning, data.optBoolean("SemanticAvailable"), ca, busy, request, improve)
    FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        for (name in listOf("Notes", "Archive", "Activity")) {
            FilterChip(selected = section == name, onClick = { section = name },
                label = { Text(shelfLabel(lang, name) + " · " + (data.optJSONArray(name)?.length() ?: 0)) })
        }
    }
    val sourceRows = data.optJSONArray(section)
    val all = (0 until (sourceRows?.length() ?: 0)).mapNotNull { sourceRows?.optJSONObject(it) }
    val kinds = all.map { it.optString("Kind") }.distinct()
    if (section == "Notes" && kinds.size > 1) FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        for (kind in kinds) {
            FilterChip(selected = filter == kind, onClick = { filter = if (filter == kind) "" else kind },
                label = { Text(shelfLabel(lang, kind)) })
        }
    }
    val rows = all.filter { filter.isEmpty() || filter == it.optString("Kind") }
    if (rows.isEmpty()) ShelfNote(if (ca) "No hi ha entrades." else "No entries yet.")
    for (n in rows.take(limit)) {
        if (section == "Activity") ShelfNote(shelfDate(n.optLong("At")) + " · " + shelfLabel(lang, n.optString("Action")))
        else key(n.optString("ID"), section) {
            ShelfCard {
                val skill = n.optJSONObject("Card") != null
                ShelfItem(n, lang, section == "Archive", busy, request) {
                    if (learning != null && skill) SkillQuality(data, learning, n, ca, section == "Archive", busy, request)
                    if (section == "Notes" && skill && !n.optBoolean("Pinned"))
                        ShelfAction(if (ca) "Millora la skill" else "Improve skill", !busy) { improve(n) }
                }
            }
        }
    }
    if (limit < rows.size) ShelfAction(if (ca) "Mostra’n més" else "Show more", true) { limit += 8 }
}

@Composable
private fun ShelfItem(n: JSONObject, lang: String, archived: Boolean, busy: Boolean, send: (String, String, String) -> Unit,
                      extra: @Composable () -> Unit) {
    val ca = lang == "ca"
    val pinned = n.optBoolean("Pinned")
    val id = n.optString("ID")
    val text = n.optString("Text")
    var edit by remember { mutableStateOf("") }
    var draft by remember { mutableStateOf(text) }
    val due = n.optLong(if (archived) "Until" else "Due")
    Text(listOfNotNull(n.optJSONObject("Card")?.optString("Titol"), shelfLabel(lang, n.optString("Kind")),
        if (pinned) (if (ca) "Fixat" else "Pinned") else null).joinToString(" · "), color = Ink, fontWeight = FontWeight.SemiBold)
    SelectionContainer { Text(text, color = Tinta) }
    val about = listOfNotNull(
        n.optLong("Checked").takeIf { it > 0 }?.let { (if (ca) "Revisat " else "Reviewed ") + shelfDay(it) },
        due.takeIf { it > 0 }?.let { (if (archived || n.optString("Kind") == "temporary") (if (ca) "Fins al " else "Until ") else (if (ca) "Propera revisió " else "Next review ")) + shelfDay(it) },
        n.optString("Source").ifBlank { null }).joinToString(" · ")
    for (line in listOf(about, n.optString("Reason"))) if (line.isNotBlank()) SelectionContainer { ShelfNote(line) }
    extra()
    val actions = if (archived) listOf("restore", "delete") else listOfNotNull(if (pinned) "unpin" else "pin", "edit", if (!pinned) "review" else null, "archive")
    FlowRow(horizontalArrangement = Arrangement.spacedBy(20.dp)) {
        for (action in actions) ShelfAction(shelfLabel(lang, action), !busy) {
            if (action in listOf("edit", "delete")) edit = action else send(action, id, "")
        }
    }
    if (edit.isNotEmpty()) AlertDialog(onDismissRequest = { edit = "" },
        title = { Text(shelfLabel(lang, edit)) },
        text = { if (edit == "edit") OutlinedTextField(draft, { draft = it }) else Text(text.take(200)) },
        confirmButton = { TextButton(onClick = { send(edit, id, draft); edit = "" }, enabled = !busy && (edit != "edit" || draft.isNotBlank() && draft != text)) { Text(if (ca) "Confirma" else "Confirm") } },
        dismissButton = { TextButton(onClick = { edit = "" }) { Text(if (ca) "Cancel·la" else "Cancel") } })
}

@Composable
internal fun SkillEditor(conn: Conn, lang: String, wind: String, note: JSONObject, close: () -> Unit, seed: String = "", saved: () -> Unit) {
    val ca = lang == "ca"
    val scope = rememberCoroutineScope()
    val prepared = note.has("Created")
    val id = if (prepared) "" else note.optString("ID")
    var brief by remember { mutableStateOf(seed) }
    var name by remember { mutableStateOf(if (prepared) note.optString("Name") else "") }
    var description by remember { mutableStateOf(if (prepared) note.optString("Description") else "") }
    var body by remember { mutableStateOf(if (prepared) note.optString("Body") else "") }
    var generated by remember { mutableStateOf(prepared) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf(false) }
    fun run() {
        busy = true; error = false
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
                        val raw = "---\nname: $name\ndescription: $description\n---\n$body"
                        val batch = agentBatch(listOf(ImportCard(name, raw, "")), "", setOf(wind), false).put("Confirm", true)
                        val result = withContext(Dispatchers.IO) { api.importAgent(batch) }
                        require(result.getInt("Count") == 1)
                    } else {
                        val payload = JSONObject().put("wind", wind).put("id", id).put("action", "edit").put("text", body)
                        withContext(Dispatchers.IO) { api.post("/api/winds/shelf", payload) }
                    }
                    saved()
                }
            } catch (e: Exception) { error = true } finally { busy = false }
        }
    }
    AlertDialog(onDismissRequest = { if (!busy) close() },
        title = { Text(if (ca) "Esborrany de skill" else "Skill draft") },
        text = {
            Column(Modifier.verticalScroll(rememberScrollState())) {
                if (!generated) {
                    Text(if (ca) "El model rebrà la petició i, si escau, la skill actual." else "The model receives your request and the current skill if editing.")
                    OutlinedTextField(brief, { brief = it }, enabled = !busy, label = { Text(if (ca) "Què vols ensenyar o canviar?" else "What should it learn or change?") })
                } else {
                    OutlinedTextField(name, { name = it }, singleLine = true, enabled = !busy && id.isEmpty(), label = { Text(if (ca) "Nom" else "Name") })
                    OutlinedTextField(description, { description = it }, singleLine = true, enabled = !busy && id.isEmpty(), label = { Text(if (ca) "Quan cal fer-la servir" else "When to use it") })
                    if (id.isNotEmpty()) Text(note.optString("Text"), color = Muted)
                    OutlinedTextField(body, { body = it }, enabled = !busy, label = { Text(if (ca) "Instruccions" else "Instructions") })
                }
                if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
                if (error) Text(if (ca) "Revisa el nom, la connexió i la versió actual." else "Check the name, connection and current version.")
            }
        },
        confirmButton = {
            val ready = if (!generated) brief.isNotBlank() else body.isNotBlank() && description.isNotBlank() && (id.isNotEmpty() || name.matches(Regex("[a-z0-9_-]+")))
            TextButton(onClick = { run() }, enabled = !busy && ready) {
                Text(if (generated) { if (ca) "Desa la skill" else "Save skill" } else if (ca) "Genera" else "Generate")
            }
        },
        dismissButton = { TextButton(onClick = close, enabled = !busy) { Text(if (ca) "Cancel·la" else "Cancel") } })
}

@Composable
private fun LearningControls(l: JSONObject, semantic: Boolean, ca: Boolean, busy: Boolean,
                             request: (String, String, String) -> Unit, review: (JSONObject) -> Unit) {
    var open by remember { mutableStateOf(false) }
    val drafts = l.optJSONArray("Drafts")
    val count = drafts?.length() ?: 0
    ShelfAction(if (ca) "Aprenentatge · $count " + (if (count == 1) "esborrany" else "esborranys") else "Learning · $count " + (if (count == 1) "draft" else "drafts"), true) { open = !open }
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
    if (l.optLong("Reviewed") > 0) ShelfNote(shelfDate(l.optLong("Reviewed")) +
        if (ca) " · 24 h · $uses usos · $proposed esborranys · $changes canvis"
        else " · 24 h · $uses uses · $proposed drafts · $changes edits")
    ShelfAction(if (ca) "Revisa les skills" else "Review skills", !busy) { request("skill-report", "", "") }
    for (i in 0 until count) {
        val draft = drafts?.optJSONObject(i) ?: continue
        ShelfCard {
            Text(draft.optString("Name"), color = Ink, fontWeight = FontWeight.SemiBold)
            Text(draft.optString("Description"), color = Tinta)
            FlowRow(horizontalArrangement = Arrangement.spacedBy(20.dp)) {
                ShelfAction(if (ca) "Revisa l’esborrany" else "Review draft", !busy) { review(draft) }
                ShelfAction(if (ca) "Descarta" else "Dismiss", !busy) { request("skill-dismiss", draft.getString("ID"), "") }
            }
        }
    }
}

@Composable
private fun SkillQuality(data: JSONObject, l: JSONObject, note: JSONObject, ca: Boolean, archived: Boolean,
                         busy: Boolean, request: (String, String, String) -> Unit) {
    val id = note.getString("ID")
    l.optJSONObject("Quality")?.optJSONObject(id)?.let { q ->
        val stats = listOf("Uses", "Passed", "Failed", "Helpful", "Problems", "Corrections")
        val labels = if (ca) listOf("usos", "proves correctes", "proves fallides", "vots positius", "vots negatius", "correccions")
                     else listOf("uses", "checks passed", "checks failed", "positive votes", "negative votes", "edits")
        ShelfNote(stats.mapIndexedNotNull { i, k -> q.optInt(k).takeIf { it > 0 }?.let { "$it " + labels[i] } }.joinToString(" · "))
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
