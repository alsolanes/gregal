package xyz.solanes.gregal

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

@Composable
internal fun CueAction(note: JSONObject, ca: Boolean, busy: Boolean, edit: (JSONObject) -> Unit) {
    val value = note.optString("Cue")
    Surface(shape = MaterialTheme.shapes.medium, color = Superficie, border = BorderStroke(1.dp, Line)) {
        FlowRow(Modifier.fillMaxWidth().clickable(enabled = !busy, role = Role.Button) { edit(note) }
            .heightIn(min = 48.dp).padding(horizontal = 12.dp, vertical = 12.dp),
            horizontalArrangement = Arrangement.SpaceBetween, verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(if (ca) "Frase d’activació" else "Trigger phrase", Modifier.padding(end = 10.dp), color = Ink)
            Text(if (value.isBlank()) { if (ca) "Afegeix" else "Add" } else "«$value»", color = Sea)
        }
    }
}

private val cueWord = Regex("[\\p{L}\\p{N}]+")

@Composable
internal fun SkillCueDialog(origin: Conn, lang: String, wind: String, note: JSONObject,
                            close: () -> Unit, saved: (JSONObject) -> Unit) {
    val dialog = remember(origin, wind, note) { SkillEditDialog(close) }
    GregalDialog(onDismissRequest = dialog::leave) {
        Surface(shape = MaterialTheme.shapes.extraLarge, color = SuperficieOpaca) {
            SkillCueForm(origin, lang, wind, note, dialog, saved)
        }
    }
}

@Composable
internal fun SkillCueForm(origin: Conn, lang: String, wind: String, note: JSONObject,
                          dialog: SkillEditDialog, saved: (JSONObject) -> Unit) {
    val ca = lang == "ca"
    val scope = rememberCoroutineScope()
    val name = trySkillName(note) ?: return
    val previous = note.optString("Cue")
    var phrase by remember(note) { mutableStateOf(previous) }
    var error by remember(note) { mutableStateOf("") }
    val text = phrase.trim()
    val valid = text.isEmpty() || (text.codePointCount(0, text.length) <= 96 && cueWord.findAll(text).take(2).count() == 2)
    val ready = !dialog.busy && valid && text != previous
    fun save() {
        if (!ready || dialog.busy) return
        dialog.busy = true
        error = ""
        val body = JSONObject().put("wind", wind).put("action", "skill-cue")
            .put("id", note.getString("ID")).put("text", text).put("previous", previous)
        scope.launch {
            try {
                saved(withContext(Dispatchers.IO) { origin.api().post(compactShelf, body) })
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                error = when {
                    e is ApiException && e.message?.startsWith("HTTP 409") == true -> if (ca)
                        "No s’ha desat. Comprova si la frase ja s’utilitza o si la fitxa ha canviat."
                    else "Not saved. Check if the phrase is taken or the skill has changed."
                    ca -> "No s’ha pogut desar. Revisa la connexió i torna-ho a provar."
                    else -> "Could not save. Check the connection and try again."
                }
            } finally { dialog.busy = false }
        }
    }
    ConfirmSkillDiscard(dialog, ca)
    Column(Modifier.fillMaxWidth().padding(22.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Text(if (ca) "Frase d’activació" else "Trigger phrase", style = MaterialTheme.typography.titleLarge, color = Ink)
        Column(Modifier.weight(1f, fill = false).verticalScroll(rememberScrollState()),
            verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text(if (ca) "Quan escriguis aquesta frase, el vent consultarà la skill $name."
                 else "When you use this phrase, the wind will look up the skill $name.", color = Muted)
            OutlinedTextField(phrase, {
                phrase = it
                error = ""
                dialog.dirty = it.trim() != previous
            }, Modifier.fillMaxWidth(), singleLine = true, readOnly = dialog.busy,
                label = { Text(if (ca) "Frase al xat" else "Phrase in chat") },
                placeholder = { Text(if (ca) "Per exemple, tancar el mes" else "For example, close the month") },
                supportingText = { Text(if (ca) "Dues paraules com a mínim i fins a 96 caràcters. Només s’aplica a aquesta versió."
                                         else "At least two words, up to 96 characters. Applies to this version only.") },
                isError = !valid || error.isNotEmpty())
            if (dialog.busy) LinearProgressIndicator(Modifier.fillMaxWidth())
            if (error.isNotBlank()) Text(error, color = MaterialTheme.colorScheme.error)
        }
        FlowRow(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
            TextButton(onClick = dialog::leave, enabled = !dialog.busy) { Text(if (ca) "Cancel·la" else "Cancel") }
            Button(onClick = ::save, enabled = ready) {
                Text(if (previous.isNotEmpty() && text.isEmpty()) { if (ca) "Treu la frase" else "Remove phrase" }
                     else if (ca) "Desa la frase" else "Save phrase")
            }
        }
    }
}
