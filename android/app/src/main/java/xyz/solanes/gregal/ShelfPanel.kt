package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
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
