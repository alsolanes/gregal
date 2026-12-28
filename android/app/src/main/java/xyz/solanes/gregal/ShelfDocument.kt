package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.ArrowForward
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.net.URLEncoder
import java.text.Normalizer

internal const val compactShelf = "/api/winds/shelf?compact=1"

internal class ShelfDocuments(private val api: GregalApi, private val wind: String) {
    private fun encode(value: String) = URLEncoder.encode(value, "UTF-8")

    suspend fun full(note: JSONObject, archived: Boolean): JSONObject = withContext(Dispatchers.IO) {
        if (!note.optBoolean("Deferred")) return@withContext note
        val id = note.getString("ID")
        val name = note.getJSONObject("Card").getString("Nom")
        val path = "/api/winds/shelf?wind=" + encode(wind) + "&name=" + encode(name) + "&entry=" + encode(id)
        val data = api.get(path + if (archived) "&archive=1" else "")
        val text = data.getString("Text")
        require(data.getString("ID") == id && text.isNotBlank())
        JSONObject(note.toString()).put("Text", text).put("Deferred", false)
    }

    suspend fun search(term: String): Set<String> = withContext(Dispatchers.IO) {
        val req = JSONObject().put("wind", wind).put("text", term.trim())
        val ids = api.post("/api/winds/shelf?search=1", req).getJSONArray("IDs")
        buildSet { repeat(ids.length()) { add(ids.getString(it)) } }
    }
}

private val nonSpacing = Regex("\\p{Mn}+")
private fun foldedDocument(value: String) =
    Normalizer.normalize(value, Normalizer.Form.NFD).replace(nonSpacing, "").lowercase()

// Keep offsets in the original UTF-16 text even if a decomposed accent was
// removed by the search. Markup and pagination must never alter saved text.
private fun firstDocumentHit(body: String, query: String): IntRange? {
    val term = foldedDocument(query.trim())
    if (term.isEmpty()) return null
    val flat = foldedDocument(body)
    val hit = flat.indexOf(term)
    if (hit < 0) return null
    val end = hit + term.length
    if (flat.length == body.length) return hit until end
    var i = 0
    var offset = 0
    var start = 0
    while (i < body.length) {
        val next = i + Character.charCount(body.codePointAt(i))
        val size = if (body[i].code < 128) 1 else foldedDocument(body.substring(i, next)).length
        if (offset >= end && size > 0) break
        if (offset <= hit && offset + size > hit) start = i
        offset += size
        i = next
    }
    return start until i
}

internal class ShelfPages(body: String, query: String) {
    private val range = firstDocumentHit(body, query)
    private val cut = range?.let { pos ->
        val line = body.lastIndexOf('\n', pos.first - 1) + 1
        if (pos.first - line <= 200) line else pos.first
    } ?: 0
    private val before = previewChunks(body.substring(0, cut))
    val first = before.size
    val chunks = (before + previewChunks(body.substring(cut))).ifEmpty { listOf("") }
    val hit = range?.let { (it.first - cut)..(it.last - cut) }?.takeIf { it.last < chunks[first].length }
}

@Composable
internal fun ShelfReader(title: String, body: String, query: String, ca: Boolean, close: () -> Unit) {
    val pages = remember(body, query) { ShelfPages(body, query) }
    val scroll = rememberLazyListState(initialFirstVisibleItemIndex = pages.first)
    AlertDialog(onDismissRequest = close, title = { Text(title, maxLines = 2) }, text = {
        val style = SpanStyle(background = MaterialTheme.colorScheme.primaryContainer,
            color = MaterialTheme.colorScheme.onPrimaryContainer)
        LazyColumn(Modifier.heightIn(max = 440.dp), state = scroll) {
            items(pages.chunks.size) { i ->
                SelectionContainer {
                    Text(buildAnnotatedString {
                        append(pages.chunks[i])
                        if (i == pages.first) pages.hit?.let { addStyle(style, it.first, it.last + 1) }
                    }, style = MaterialTheme.typography.bodyMedium)
                }
            }
        }
    }, confirmButton = { TextButton(onClick = close) { Text(if (ca) "Tanca" else "Close") } })
}

@Composable
internal fun ShelfInstructions(body: String, query: String, ca: Boolean, enabled: Boolean, change: (String) -> Unit) {
    val pages = remember { if (body.length > 5000) ShelfPages(body, query) else null }
    val parts = remember { pages?.chunks?.toMutableStateList() }
    var page by remember { mutableIntStateOf(pages?.first ?: 0) }
    if (parts != null) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween) {
            IconButton(onClick = { page-- }, enabled = enabled && page > 0) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, if (ca) "Fragment anterior" else "Previous part")
            }
            Text((if (ca) "Fragment " else "Part ") + (page + 1) + " / " + parts.size)
            IconButton(onClick = { page++ }, enabled = enabled && page < parts.lastIndex) {
                Icon(Icons.AutoMirrored.Rounded.ArrowForward, if (ca) "Fragment següent" else "Next part")
            }
        }
    }
    key(page) {
        OutlinedTextField(parts?.get(page) ?: body, { value ->
            if (parts == null) change(value)
            else {
                parts[page] = value
                change(parts.joinToString(""))
            }
        }, enabled = enabled, minLines = 4, maxLines = 10,
            label = { Text(if (ca) "Instruccions" else "Instructions") })
    }
}
