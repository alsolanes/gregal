package xyz.solanes.gregal

import android.content.Context
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalContext
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.compose.ui.platform.LocalLifecycleOwner
import java.security.MessageDigest
import xyz.solanes.gregal.GregalViewModel.PetMsg

// Absolute row is a paging hint. Only restore an offset against the same message.
internal data class ReadPoint(val absolute: Int, val pixels: Int, val message: String)
internal data class ReadAnchor(val index: Int, val pixels: Int = 0)

private fun digestReading(value: String) = MessageDigest.getInstance("SHA-256")
    .digest(value.toByteArray()).joinToString("") { "%02x".format(it) }

private fun PetMsg.readIdentity() = digestReading(id.ifBlank { "$from:$ts:$speakerId:$text" })

internal fun readingAnchor(rows: List<PetMsg>, saved: ReadPoint?, notice: String?): ReadAnchor {
    if (rows.isEmpty()) return ReadAnchor(0)
    if (!notice.isNullOrBlank()) {
        val at = rows.indexOfFirst { it.id == notice }
        if (at >= 0) return ReadAnchor(at)
    }
    if (saved != null && notice == null) {
        val index = saved.absolute - rows.first().pageStart
        if (rows.getOrNull(index)?.readIdentity() == saved.message) return ReadAnchor(index, saved.pixels)
        val moved = rows.indexOfFirst { it.readIdentity() == saved.message }
        if (moved >= 0) return ReadAnchor(moved, saved.pixels)
    }
    // A user turn still waiting for its answer should show the question.
    return ReadAnchor(rows.lastIndex)
}

private class ReadingStore(context: Context, key: String) {
    private val prefs = context.getSharedPreferences("wind-reading", Context.MODE_PRIVATE)
    private val name = digestReading(key)

    fun read(): ReadPoint? {
        val fields = prefs.getString(name, null)?.split(':') ?: return null
        if (fields.size != 3) return null
        return ReadPoint(fields[0].toIntOrNull() ?: return null, fields[1].toIntOrNull() ?: return null, fields[2])
    }

    fun save(list: LazyListState, rows: List<PetMsg>) {
        if (rows.isEmpty() || list.layoutInfo.visibleItemsInfo.isEmpty()) return
        val index = list.firstVisibleItemIndex
        val absolute = index + rows.first().pageStart
        if (list.layoutInfo.visibleItemsInfo.none { it.key == absolute && it.index == index }) return
        if (!list.canScrollForward) {
            prefs.edit().remove(name).apply()
            return
        }
        val row = rows.getOrNull(index) ?: return
        if (row.streaming && row.id.isBlank()) return
        val value = "$absolute:${list.firstVisibleItemScrollOffset}:${row.readIdentity()}"
        prefs.edit().putString(name, value).apply()
    }
}

/** Both chat types use absolute integer keys and the same header inset. */
@Composable
internal fun rememberWindReading(
    vm: GregalViewModel, lang: String, group: Boolean, id: String, thread: String, rows: List<PetMsg>,
    openRuns: MutableList<Int>, ready: Boolean, busy: Boolean,
): Pair<LazyListState, ChatFollowState> {
    val target = if (group) "rot:$id" else "wind:$id"
    val conn by vm.conn.collectAsState()
    val context = LocalContext.current
    val store = remember(conn, target, thread) {
        ReadingStore(context, "${conn.notificationOrigin().id}:${target.length}:$target:$thread")
    }
    val request by MessageFocus.request.collectAsState()
    val notice = request?.takeIf { it.target == target && !MessageFocusLogic.expired(it, System.currentTimeMillis()) }
    val saved = remember(store) { store.read() }
    // When the typing placeholder becomes a real bubble it still occupies the same row.
    val pendingRow = remember(store) {
        if (busy && rows.lastOrNull()?.from == "user") rows.size + rows.first().pageStart else null
    }
    val base = rows.firstOrNull()?.pageStart ?: 0
    val anchor = remember(store, base, rows.size, rows.lastOrNull()?.id, notice, ready) {
        readingAnchor(rows, saved, notice?.messageId)
    }
    val list = remember(store) { LazyListState(anchor.index, anchor.pixels) }
    val follow = rememberChatFollow(list, target,
        rows.indexOfLast { it.from == "user" }.takeIf { it >= 0 }?.plus(base), busy && rows.isNotEmpty())
    val current by key(store) { rememberUpdatedState(rows) }
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    DisposableEffect(store, lifecycle) {
        fun save() {
            if (MessageFocus.request.value?.target != target) store.save(list, current)
        }
        val observer = LifecycleEventObserver { _, event -> if (event == Lifecycle.Event.ON_STOP) save() }
        lifecycle.addObserver(observer)
        onDispose { lifecycle.removeObserver(observer); save() }
    }
    fun reveal(index: Int) {
        val run = debateRunStart(rows, index)
        if (run >= 0 && base + run !in openRuns) openRuns.add(base + run)
    }
    var focused by remember(store) { mutableStateOf(false) }
    ChatMessageFocus(target, list, rows) { index ->
        focused = true
        follow.readAt(ReadAnchor(index))
        reveal(index)
    }
    val earlier = saved?.absolute?.takeIf { notice == null && !focused && it < base && ready && follow.sends == 0 }
    ChatPages(list, vm, group, id, rows.firstOrNull(), lang, earlier)
    LaunchedEffect(list, ready, anchor, base, notice, focused) {
        if (!ready || focused || notice != null || follow.stick || follow.dragged || follow.armed ||
            follow.sends > 0 || list.isScrollInProgress) return@LaunchedEffect
        if (pendingRow != null && pendingRow == anchor.index + base && saved == null) return@LaunchedEffect
        reveal(anchor.index)
        if (pendingRow == null || saved != null) follow.readAt(anchor)
        list.requestScrollToItem(anchor.index, anchor.pixels)
    }
    return list to follow
}
