package xyz.solanes.gregal

import java.time.Instant

/**
 * Only compare dates from the same clock. A phone can receive the whole
 * transcript hours later, or have a different system time from the server.
 * Calls are serialized on the view model thread. One clock per run.
 */
internal class RunClock(private val run: RunV2) {
    private var start = millis(run.startedAt)
    private var finish = millis(run.finishedAt)
    private var done = 0L
    private var waiting = 0L
    private var waited = 0L
    private var last = 0L

    private fun millis(s: String) = if (s.isBlank()) 0L else runCatching {
        Instant.parse(s).toEpochMilli().coerceAtLeast(0L)
    }.getOrDefault(0L)

    fun observe(e: DurableEvent) {
        if (e.runId != run.id || e.id in 1..last) return
        if (e.id > last) last = e.id
        when (e.kind) {
            "run_started" -> start = millis(e.at).takeIf { it > 0L } ?: start
            "approve_request", "question_request" -> if (waiting == 0L) waiting = millis(e.at)
            "approve_timeout", "question_timeout", "approve_resolved", "question_resolved" -> {
                val at = millis(e.at)
                if (waiting >= start && start > 0L && at >= waiting) waited += at - waiting
                waiting = 0L
            }
            "done" -> done = millis(e.at)
            "run_completed", "run_failed", "run_cancelled" -> finish = millis(e.at).takeIf { it > 0L } ?: finish
        }
    }

    /** The run snapshot also works when the last event has left the log. */
    fun snapshot(current: RunV2) {
        if (current.id != run.id) return
        if (start == 0L) start = millis(current.startedAt)
        if (finish == 0L) finish = millis(current.finishedAt)
    }

    fun applyTo(group: WorkGroup): WorkGroup {
        val end = finish.takeIf { it > 0L } ?: done
        if (group.runId != run.id || start <= 0L || end < start) return group
        val pending = if (waiting in start..end) end - waiting else 0L
        return group.copy(started = start, ended = end, waitMs = (waited + pending).coerceIn(0L, end - start))
    }
}
