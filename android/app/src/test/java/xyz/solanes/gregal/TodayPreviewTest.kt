package xyz.solanes.gregal

import java.time.ZonedDateTime
import org.junit.Assert.assertEquals
import org.junit.Test

class TodayPreviewTest {
    private val now = ZonedDateTime.parse("2026-12-13T10:00:00Z")
    private val item = AvuiCard("one", "gregal", "Gregal", "test", "now", "Revisa la web")
    private val view = AvuiView("2026-12-13", listOf(item), listOf(item.copy(title = "Novetat")),
        emptyList(), emptyList(), 0, AvuiSettings(), AvuiGlance(events = listOf(
            AvuiEvent("2026-12-13T08:00:00Z", "2026-12-13T09:00:00Z", "Passada", ""),
            AvuiEvent("2026-12-13T12:00:00Z", "2026-12-13T13:00:00Z", "Dinar", ""),
            AvuiEvent("2026-12-13T11:00:00Z", "2026-12-13T11:30:00Z", "Reunió", ""))))

    @Test fun nearbyPreviewExpiresAndKeepsPrioritiesFirst() {
        val local = AvuiFollow("news", "local_news", "Girona", title = "Exposició", at = now.minusHours(71).toString())
        val day = view.copy(fyi = emptyList(), glance = AvuiGlance(follows = listOf(local)))
        assertEquals("Revisa la web", todayPreviewText("ca", day, now))
        assertEquals("Exposició", todayPreviewText("ca", day.copy(now = emptyList()), now))
        assertEquals("Obre el resum del dia", todayPreviewText("ca", day.copy(now = emptyList()), now.plusHours(2)))
    }

    @Test fun priorityThenCalendarThenNews() {
        assertEquals("Revisa la web", todayPreviewText("ca", view, now))
        val done = view.copy(now = listOf(item.copy(state = "done")))
        assertEquals("11:00 · Reunió", todayPreviewText("ca", done, now))
        assertEquals("Novetat", todayPreviewText("ca", done, now.plusHours(4)))
        assertEquals("Obre el resum del dia", todayPreviewText("ca", view, now.plusDays(1)))
    }
}
