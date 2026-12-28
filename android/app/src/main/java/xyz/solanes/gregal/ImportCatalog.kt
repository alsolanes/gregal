package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.*
import org.json.JSONArray
import org.json.JSONObject

internal const val importMaxBytes = 8L * 1024 * 1024
internal const val importMaxCards = 500

// Old servers and local folder picks have a body. Indexed profiles use
// opaque, account-scoped references until the user opens a specific file.
internal data class ImportCard(
    val name: String, val body: String, val folder: String, val learned: Boolean = false,
    val ref: String = "", val size: Long = 0, val description: String = "", val bundled: Boolean = false
) {
    fun request(digests: Map<String, String>): JSONObject = JSONObject().put("Name", name).also { item ->
        if (ref.isBlank()) item.put("Body", body)
        else {
            item.put("Ref", ref)
            digests[ref]?.let { item.put("Digest", it) }
        }
    }
}

internal fun importCards(list: JSONArray): List<ImportCard> = List(list.length()) { i ->
    val c = list.getJSONObject(i)
    ImportCard(c.getString("Name"), c.optString("Body"), c.optString("Category"), c.optBoolean("Learned"),
        c.optString("Ref"), c.optLong("Size"), c.optString("Description"), c.optBoolean("Bundled"))
}

internal fun personalCards(cards: List<ImportCard>): Set<Int> {
    val counts = cards.groupingBy { it.name }.eachCount()
    return cards.indices.filter { counts[cards[it].name] == 1 && (cards[it].learned || !cards[it].bundled) }.toSet()
}

internal fun importBatches(cards: List<ImportCard>, suggested: Set<Int>): List<Set<Int>> = buildList {
    if (cards.none { it.ref.isNotEmpty() }) return@buildList
    var bytes = 0L
    var batch = linkedSetOf<Int>()
    for (i in suggested.ifEmpty { cards.indices.toSet() }) {
        if (batch.size == importMaxCards || bytes + cards[i].size > importMaxBytes) {
            add(batch)
            batch = linkedSetOf()
            bytes = 0
        }
        bytes += cards[i].size
        batch.add(i)
    }
    if (batch.isNotEmpty()) add(batch)
}

@Composable
internal fun ImportBatches(lang: String, batches: List<Set<Int>>, cards: List<ImportCard>, choose: (Set<Int>) -> Unit) {
    if (batches.size <= 1) return
    var menu by remember { mutableStateOf(false) }
    Box {
        OutlinedButton(onClick = { menu = true }) {
            Text((if (lang == "en") "Select a batch" else "Selecciona un lot") + " · " + batches.size)
        }
        DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
            batches.forEachIndexed { index, batch ->
                DropdownMenuItem(text = {
                    Text("${index + 1} / ${batches.size} · ${importCount(batch.size)}\n" +
                        cards[batch.first()].name + " … " + cards[batch.last()].name)
                }, onClick = { menu = false; choose(batch) })
            }
        }
    }
}

internal class ProfileCatalog(private val source: String, private val revision: String, private val api: GregalApi) {
    private fun inspect(payload: JSONObject) = api.post("/api/winds/import-skills?inspect=1",
        payload.put("Source", source).put("Revision", revision))

    suspend fun open(ref: String): JSONObject = withContext(Dispatchers.IO) {
        inspect(JSONObject().put("Ref", ref))
    }

    suspend fun search(query: String, count: Int): Set<String> = withContext(Dispatchers.IO) {
        val result = mutableSetOf<String>()
        var cursor = 0
        do {
            ensureActive()
            val page = inspect(JSONObject().put("Query", query).put("Cursor", cursor))
            val refs = page.getJSONArray("matches")
            repeat(refs.length()) { result.add(refs.getString(it)) }
            val next = page.optInt("next")
            require(next == 0 || next in cursor + 1..count)
            cursor = next
        } while (cursor != 0)
        result
    }
}

// Compose lays out only the visible parts of a long preview. Preserve line
// breaks where possible and never separate the halves of a surrogate pair.
internal fun previewChunks(body: String): List<String> = buildList {
    var start = 0
    while (start < body.length) {
        var end = minOf(body.length, start + 3200)
        if (end < body.length) {
            val line = body.lastIndexOf('\n', end - 1)
            if (line > start + 2200) end = line + 1
            if (body[end - 1].isHighSurrogate()) end--
        }
        add(body.substring(start, end))
        start = end
    }
}

@Composable
internal fun ImportCardPreview(card: ImportCard, catalog: ProfileCatalog, lang: String, checked: Boolean,
                               read: (String) -> Unit, toggle: () -> Unit, close: () -> Unit) {
    fun t(ca: String, en: String) = if (lang == "en") en else ca
    var chunks by remember(card.ref) { mutableStateOf<List<String>?>(null) }
    var warning by remember(card.ref) { mutableStateOf(false) }
    var error by remember(card.ref) { mutableStateOf(false) }
    LaunchedEffect(catalog, card.ref) {
        try {
            val data = catalog.open(card.ref)
            val text = data.getString("body")
            warning = data.optBoolean("providerTools")
            read(data.getString("digest"))
            chunks = previewChunks(text)
        } catch (e: CancellationException) { throw e }
        catch (_: Exception) { error = true }
    }
    AlertDialog(onDismissRequest = close, title = { Text(card.name, maxLines = 2) }, text = {
        val content = chunks
        when {
            error -> Text(t("Torna a obrir el perfil i revisa la selecció.", "Reopen the profile and review your selection."))
            content == null -> LinearProgressIndicator(Modifier.fillMaxWidth())
            else -> LazyColumn(Modifier.heightIn(max = 420.dp)) {
                if (warning) item {
                    Text(t("Comprova les eines del proveïdor", "Check provider-specific tools"),
                        color = MaterialTheme.colorScheme.primary, modifier = Modifier.padding(bottom = 10.dp))
                }
                items(content.size) { i -> Text(content[i], style = MaterialTheme.typography.bodyMedium) }
            }
        }
    }, confirmButton = {
        TextButton(onClick = { toggle(); close() }, enabled = chunks != null) {
            Text(if (checked) t("Desmarca", "Deselect") else t("Selecciona", "Select"))
        }
    }, dismissButton = { TextButton(onClick = close) { Text(t("Tanca", "Close")) } })
}
