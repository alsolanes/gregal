package xyz.solanes.gregal

import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.*
import kotlinx.coroutines.flow.collect

internal const val ChatPageSize = 40

// Keep pages already read when the newest page is refreshed.
internal fun mergeChatPage(previous: List<GregalViewModel.PetMsg>, fresh: List<GregalViewModel.PetMsg>): List<GregalViewModel.PetMsg> {
    val first = fresh.firstOrNull() ?: return fresh
    val skip = first.pageStart - (previous.firstOrNull()?.pageStart ?: 0)
    if (skip <= 0 || first.id.isBlank()) return fresh
    val serverRows = previous.filterNot { it.kind == "doc" || it.kind == "queued" }
    return if (serverRows.getOrNull(skip)?.id == first.id) serverRows.take(skip) + fresh else fresh
}

private fun LazyListState.nearStart() = layoutInfo.totalItemsCount > 0 && firstVisibleItemIndex <= 6 &&
    (canScrollForward || !canScrollBackward)

// Absolute keys keep the visible row and its pixel offset when a page arrives.
@Composable
internal fun ChatPages(list: LazyListState, vm: GregalViewModel, group: Boolean, id: String, first: GregalViewModel.PetMsg?, lang: String, restoreBefore: Int? = null) {
    if (first == null || first.pageStart <= 0) return
    LaunchedEffect(list, first, id, restoreBefore) {
        snapshotFlow { list.nearStart() || (restoreBefore != null && first.pageStart > restoreBefore && !list.isScrollInProgress) }.collect { near ->
            if (near && !vm.loadEarlier(group, id, first)) {
                vm.notify(when (lang) {
                    "en" -> "Could not load older messages. Scroll up again to retry."
                    "es" -> "No se pudieron cargar los mensajes anteriores. Vuelve a subir para reintentar."
                    else -> "No s’han pogut carregar els missatges antics. Torna a pujar per reintentar-ho."
                })
            }
        }
    }
}

@Composable
internal fun rememberChatStart(list: LazyListState, total: Int): Int {
    var start by remember(list, total > 0) { mutableIntStateOf((total - ChatPageSize).coerceAtLeast(0)) }
    LaunchedEffect(list, start, total > 0) {
        if (start > 0) snapshotFlow { list.nearStart() }.collect { near ->
            if (near) start = (start - ChatPageSize).coerceAtLeast(0)
        }
    }
    return minOf(start, (total - ChatPageSize).coerceAtLeast(0))
}
