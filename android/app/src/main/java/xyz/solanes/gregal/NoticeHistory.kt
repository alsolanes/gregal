package xyz.solanes.gregal

import kotlinx.coroutines.delay

/** Fetch the newest page first. A notice can race the history endpoint.
 * Only request the full transcript for an older, paged-out message. */
internal suspend fun noticeHistory(
    target: String,
    full: Boolean,
    current: () -> Boolean,
    fetch: suspend (Boolean) -> Pair<String, List<GregalViewModel.PetMsg>>,
): Pair<String, List<GregalViewModel.PetMsg>> {
    val focus = MessageFocus.request.value?.takeIf { it.target == target }
    var page = fetch(full)
    if (focus == null || full) return page
    // Scrolling to the cached reply consumes the focus before the server
    // necessarily has that reply. A newer tap still supersedes these reads.
    fun stillNeeded() = current() && MessageFocus.request.value.let { it == null || it === focus } &&
        !MessageFocusLogic.expired(focus, System.currentTimeMillis()) &&
        page.second.none { it.id == focus.messageId }
    for (wait in listOf(250L, 600L, 1200L)) {
        if (!stillNeeded()) return page
        delay(wait)
        if (!stillNeeded()) return page
        page = fetch(false)
    }
    return if (stillNeeded() && (page.second.firstOrNull()?.pageStart ?: 0) > 0) fetch(true) else page
}
