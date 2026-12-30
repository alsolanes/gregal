package xyz.solanes.gregal

import java.time.Instant
import org.junit.Assert.*
import org.junit.Test

class RunClockTest {
    private val start = Instant.parse("2026-03-15T22:46:47.405871827Z")
    private fun time(seconds: Long) = start.plusSeconds(seconds).toString()
    private val run = RunV2(id = 7)
    private val group = WorkGroup(runId = 7L, started = start.toEpochMilli() - 3_600_000L)
    private val phone = start.plusSeconds(7 * 3600L).toEpochMilli()

    @Test fun delayedDeliveryUsesServerDatesAndSeparatesTimeWaitingForInput() {
        val clock = RunClock(run)
        val events = listOf(
            DurableEvent(1, runId = 7, kind = "run_started", at = time(0)),
            DurableEvent(2, runId = 7, kind = "approve_request", at = time(1173)),
            DurableEvent(3, runId = 8, kind = "run_completed", at = time(1200)),
            DurableEvent(4, runId = 7, kind = "approve_timeout", at = time(2973)),
            DurableEvent(5, runId = 7, kind = "run_completed", at = time(4506)),
        )
        events.forEach(clock::observe)
        events.forEach(clock::observe)
        val w = clock.applyTo(group).close(phone, false)
        val duration = w.ended - w.started
        assertEquals(4506000L, duration)
        assertEquals(1800000L, w.waitMs)
        assertEquals("Ha treballat 45m 06s · 30m 00s esperant resposta", workSummary(w, duration, "ca"))
        assertEquals("Worked for 45m 06s · 30m 00s waiting for input", workSummary(w, duration, "en"))
        assertEquals("Ha treballat 45m 06s · 30m 00s esperant resposta", workSummary(w.copy(waitMs = 1800001L), 4505831L, "ca"))
        assertEquals("Ha treballat <1s", workSummary(w.copy(waitMs = 0L), 110L, "ca"))
        assertFalse(w.running)
    }

    @Test fun cancellationWhileWaitingAndFallbackToSnapshot() {
        val clock = RunClock(run.copy(startedAt = time(0)))
        clock.observe(DurableEvent(1, runId = 7, kind = "question_request", at = time(10)))
        clock.observe(DurableEvent(2, runId = 7, kind = "question_resolved", at = time(20)))
        clock.observe(DurableEvent(3, runId = 7, kind = "approve_request", at = time(28)))
        clock.snapshot(RunV2(8, finishedAt = time(3600)))
        assertSame(group, clock.applyTo(group))
        clock.snapshot(run.copy(state = "cancelled", finishedAt = time(41)))
        val w = clock.applyTo(group).close(phone, true, true)
        assertEquals(41000L, w.ended - w.started)
        assertEquals(23000L, w.waitMs)
        assertTrue(w.stopped)
    }

    @Test fun olderEventsAndBadTimestampsKeepTheLocalClock() {
        for (startAt in listOf("", "not a date", "0001-01-01T00:00:00Z", time(90))) {
            val clock = RunClock(run.copy(startedAt = startAt))
            clock.observe(DurableEvent(1, runId = 7, kind = "run_failed", at = time(15)))
            assertSame(group, clock.applyTo(group))
            assertEquals(phone, clock.applyTo(group).close(phone, true).ended)
        }
    }

    @Test fun completionDuringReattachCanUseDoneAndNeverAnotherRun() {
        val clock = RunClock(run.copy(startedAt = time(0)))
        clock.observe(DurableEvent(1, runId = 7, kind = "done", at = time(25)))
        val changed = group.copy(runId = 9)
        assertSame(changed, clock.applyTo(changed))
        assertEquals(start.toEpochMilli() + 25000L, clock.applyTo(group).close(phone, false).ended)
    }
}
