package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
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

private fun shelfDate(value: Long) = DateFormat.getDateTimeInstance(DateFormat.SHORT, DateFormat.SHORT).format(Date(value * 1000))

@Composable
internal fun ShelfPanel(vm: GregalViewModel, lang: String, wind: String) {
    val ca = lang == "ca"
    val scope = rememberCoroutineScope()
    var data by remember(wind) { mutableStateOf<JSONObject?>(null) }
    var busy by remember(wind) { mutableStateOf(false) }
    var error by remember(wind) { mutableStateOf(false) }
    var section by remember(wind) { mutableStateOf("Notes") }
    var filter by remember(wind, section) { mutableStateOf("") }
    var limit by remember(wind, section, filter) { mutableIntStateOf(8) }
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
    Text(if (ca) "Les notes fixades es conserven. Pots recuperar les arxivades durant 30 dies." else "Pinned notes are protected. Archived notes can be restored for 30 days.", color = Muted)
    if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
    if (error) TextButton(onClick = { request() }, enabled = !busy) { Text(if (ca) "No s’ha pogut completar. Torna a carregar" else "Could not complete. Reload") }
    val origin by vm.conn.collectAsState()
    var improve by remember(origin, wind) { mutableStateOf<JSONObject?>(null) }
    TextButton(onClick = { improve = JSONObject() }, enabled = !busy) {
        Text(if (ca) "Crea una skill" else "Create a skill")
    }
    improve?.let { note ->
        SkillEditor(origin, lang, wind, note, { improve = null }) { improve = null; request() }
    }
    Button(onClick = { request("review") }, enabled = !busy) { Text(if (ca) "Revisa i neteja ara" else "Review and clean now") }
    FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        for (name in listOf("Notes", "Archive", "Activity")) {
            FilterChip(selected = section == name, onClick = { section = name },
                label = { Text(shelfLabel(lang, name) + " · " + (data?.optJSONArray(name)?.length() ?: 0)) })
        }
    }
    val sourceRows = data?.optJSONArray(section)
    val all = (0 until (sourceRows?.length() ?: 0)).mapNotNull { sourceRows?.optJSONObject(it) }
    if (section == "Notes") FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        for (kind in all.map { it.optString("Kind") }.distinct()) {
            FilterChip(selected = filter == kind, onClick = { filter = if (filter == kind) "" else kind },
                label = { Text(shelfLabel(lang, kind)) })
        }
    }
    val rows = all.filter { filter.isEmpty() || filter == it.optString("Kind") }
    if (rows.isEmpty()) Text(if (ca) "No hi ha entrades." else "No entries yet.", color = Muted)
    for (n in rows.take(limit)) {
        if (section == "Activity") {
            Text(shelfDate(n.optLong("At")) + " · " + shelfLabel(lang, n.optString("Action")) + " · " + n.optString("ID").take(6), color = Muted)
        } else key(n.optString("ID"), section) {
            ShelfItem(n, lang, section == "Archive", busy, ::request)
            if (section == "Notes" && n.optJSONObject("Card") != null && !n.optBoolean("Pinned")) {
                TextButton(onClick = { improve = n }, enabled = !busy) {
                    Text(if (ca) "Millora la skill" else "Improve skill")
                }
            }
        }
    }
    if (limit < rows.size) TextButton(onClick = { limit += 8 }) { Text(if (ca) "Mostra’n més" else "Show more") }
}

@Composable
private fun ShelfItem(n: JSONObject, lang: String, archived: Boolean, busy: Boolean, send: (String, String, String) -> Unit) {
    val ca = lang == "ca"
    val pinned = n.optBoolean("Pinned")
    val id = n.optString("ID")
    val text = n.optString("Text")
    var edit by remember { mutableStateOf("") }
    var draft by remember { mutableStateOf(text) }
    val due = n.optLong(if (archived) "Until" else "Due")
    HorizontalDivider()
    Text(listOfNotNull(n.optJSONObject("Card")?.optString("Titol"), shelfLabel(lang, n.optString("Kind")),
        if (pinned) (if (ca) "Fixat" else "Pinned") else null, id.take(6)).joinToString(" · "), color = Ink)
    SelectionContainer { Text(text, color = Tinta) }
    if (n.optLong("Checked") > 0) Text((if (ca) "Revisat " else "Reviewed ") + shelfDate(n.optLong("Checked")), color = Muted)
    if (due > 0) Text((if (archived || n.optString("Kind") == "temporary") (if (ca) "Fins al " else "Until ") else (if (ca) "Revisió " else "Review ")) + shelfDate(due), color = Muted)
    for (field in listOf("Reason", "Source")) if (n.optString(field).isNotBlank()) SelectionContainer { Text(n.getString(field), color = Muted) }
    val actions = if (archived) listOf("restore", "delete") else listOfNotNull(if (pinned) "unpin" else "pin", "edit", if (!pinned) "review" else null, "archive")
    FlowRow {
        for (action in actions) TextButton(enabled = !busy, onClick = {
            if (action in listOf("edit", "delete")) edit = action else send(action, id, "")
        }) { Text(shelfLabel(lang, action)) }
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
    val id = note.optString("ID")
    var brief by remember { mutableStateOf(seed) }
    var name by remember { mutableStateOf("") }
    var description by remember { mutableStateOf("") }
    var body by remember { mutableStateOf("") }
    var generated by remember { mutableStateOf(false) }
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
