package xyz.solanes.gregal

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Job
import java.util.UUID

/** An empty wind is reserved for home and group editors. A pending upload
 * lives with the connection, never with an Activity or a captured text field. */
internal typealias AttachmentTarget = Pair<String, String>
internal class WindAttachments {
    data class Item(
        val key: AttachmentTarget, val image: Boolean, val at: Long = System.currentTimeMillis(),
        val ticket: Any = Any(), val finished: Boolean = false, val result: String? = null,
    )
    private val pending = mutableStateListOf<Item>()
    private val jobs = mutableMapOf<Any, Job>()
    private val pickers = mutableMapOf<String, AttachmentTarget>()

    fun launch(id: String, key: AttachmentTarget) { pickers[id] = key }
    fun picked(id: String) = pickers.remove(id)
    fun forDraft(key: AttachmentTarget) = pending.filter { it.key == key }
    fun threads() = pending.filter { it.key.first.isNotBlank() }.distinctBy { it.key }

    fun add(key: AttachmentTarget, image: Boolean, upload: ((String?) -> Unit) -> Job) {
        val item = Item(key, image)
        pending.add(item)
        val job = upload { result ->
            jobs.remove(item.ticket)
            val index = pending.indexOf(item)
            if (index >= 0) pending[index] = item.copy(finished = true, result = result?.takeIf { it.isNotBlank() })
        }
        if (item in pending) jobs[item.ticket] = job
    }

    fun consume(key: AttachmentTarget, text: String): String? {
        val ready = forDraft(key).filter { it.result != null }
        if (ready.isEmpty()) return null
        pending.removeAll(ready.toSet())
        return ready.fold(text) { draft, item ->
            val ref = requireNotNull(item.result)
            if (item.image) (ref + " " + draft).trim() else appendDocMention(draft, ref)
        }
    }

    fun discard(item: Item) {
        if (pending.remove(item)) jobs.remove(item.ticket)?.cancel()
    }
    fun clear(key: AttachmentTarget? = null) {
        pending.filter { key == null || it.key == key }.forEach(::discard)
        pickers.entries.removeAll { key == null || it.value == key }
    }
}

internal class AttachmentActions(
    private val owner: WindAttachments, private val key: AttachmentTarget,
    val photo: () -> Unit, val document: () -> Unit,
) {
    val blocked get() = owner.forDraft(key).isNotEmpty()

    @Composable
    fun Status(lang: String) {
        val jobs = owner.forDraft(key).filter { it.result == null }
        val item = jobs.firstOrNull { it.finished } ?: jobs.firstOrNull() ?: return
        val en = lang == "en"
        val status = when {
            item.finished -> if (en) "Upload failed" else "No s’ha pogut pujar"
            item.image -> if (en) "Uploading photo…" else "Pujant la foto…"
            else -> if (en) "Uploading document…" else "Pujant el document…"
        }
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp).testTag("upload-status")
            .semantics { liveRegion = LiveRegionMode.Polite }, verticalAlignment = Alignment.CenterVertically) {
            Text(status + if (jobs.size > 1) " (+${jobs.size - 1})" else "",
                Modifier.weight(1f), color = Ink, style = GregalType.body)
            TextButton(onClick = { owner.discard(item) }) {
                Text(if (item.finished) {
                    if (en) "Remove file" else "Treu el fitxer"
                } else if (en) "Cancel" else "Cancel·la", color = Sea)
            }
        }
    }
}

@Composable
internal fun rememberAttachments(
    vm: GregalViewModel, key: AttachmentTarget, text: () -> String, onChange: (String) -> Unit,
): AttachmentActions {
    val owner = vm.windDrafts.files
    // Capture the destination on tap. The picker may return after a rotation,
    // a change of thread or logout. A new connection has no such ticket.
    val picker = rememberSaveable { UUID.randomUUID().toString() }
    fun receive(image: Boolean, uris: List<android.net.Uri>) {
        val destination = owner.picked(picker) ?: return
        if (owner !== vm.windDrafts.files) return
        uris.forEach { uri ->
            owner.add(destination, image) { done -> vm.uploadForDraft(uri, image, done) }
        }
    }
    val photo = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { receive(true, listOfNotNull(it)) }
    val docs = rememberLauncherForActivityResult(ActivityResultContracts.GetMultipleContents()) { receive(false, it) }
    val ready = owner.forDraft(key).filter { it.result != null }
    val current by rememberUpdatedState(text)
    LaunchedEffect(owner, key, ready) {
        if (ready.isNotEmpty() && owner === vm.windDrafts.files) owner.consume(key, current())?.let(onChange)
    }
    return AttachmentActions(owner, key,
        { owner.launch(picker, key); photo.launch("image/*") },
        { owner.launch(picker, key); docs.launch("*/*") })
}
