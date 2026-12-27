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

    private fun lines(v: AvuiView, at: ZonedDateTime = now) = todayLines("ca", v, at).map { listOf(it.time, it.text).filter(String::isNotBlank).joinToString(" · ") }

    @Test fun decisionsComeFirstThenTheCalendarThenNews() {
        assertEquals(listOf("Revisa la web", "11:00 · Reunió", "12:00 · Dinar"), lines(view))
        val done = view.copy(now = listOf(item.copy(state = "done")))
        assertEquals(listOf("11:00 · Reunió", "12:00 · Dinar", "Novetat"), lines(done))
        assertEquals(listOf("Novetat"), lines(done, now.plusHours(4)))
        // El resum d'un altre dia no es fa passar per avui.
        assertEquals(emptyList<String>(), lines(view, now.plusDays(1)))
    }

    @Test fun nearbyNewsExpires() {
        val local = AvuiFollow("news", "local_news", "Girona", title = "Exposició", at = now.minusHours(71).toString())
        val day = view.copy(now = emptyList(), fyi = emptyList(), glance = AvuiGlance(follows = listOf(local)))
        assertEquals(listOf("Exposició"), lines(day))
        assertEquals(emptyList<String>(), lines(day, now.plusHours(2)))
    }

    @Test fun theWeatherSaysOnlyTheRainStillToCome() {
        fun day(vararg rain: String) = view.copy(now = emptyList(), fyi = emptyList(), glance = AvuiGlance(
            AvuiWeather("Girona", 13.6, 8.0, 15.0, 1.0, rain.toList(), 3, "", "")))
        assertEquals(listOf("14°, no plourà"), lines(day()))
        assertEquals(listOf("14°, no plourà"), lines(day("07")))
        assertEquals(listOf("14°, pluja a partir de les 16 h"), lines(day("07", "16", "17")))
    }
}
