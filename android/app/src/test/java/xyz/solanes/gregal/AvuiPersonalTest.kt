package xyz.solanes.gregal

import java.time.ZonedDateTime
import org.junit.Assert.*
import org.junit.Test

class AvuiPersonalTest {
    private val now = ZonedDateTime.parse("2026-03-29T10:00:00+02:00[Europe/Madrid]")

    @Test fun nightUsesLocalClockAndTerminalUpdate() {
        fun task(id: String, hours: Long, status: String = "done") = WindTask(id, id, "", "", 0,
            now.minusHours(hours).toInstant().toEpochMilli(), status, emptyList(), emptyList(), "", "")
        val work = dailyWork(listOf(task("a", 11), task("b", 12), task("c", 2), task("d", 3),
            task("e", 4, "failed"), task("f", -1, "failed"), task("g", 5, "running")), now, setOf("feina:d"))
        assertEquals(listOf("a"), work.night.map { it.id })
        assertEquals(listOf("e"), work.incidents.map { it.id })
    }

    @Test fun projectsUseDistinctDaysAndFullPaths() {
        fun session(name: String, days: Long, root: String = "/a") = SessionInfo(name, 2, "",
            "Web", now.minusDays(days).toInstant().toString(), workspace = "$root/web")
        val projects = dailyProjects(listOf(session("s1", 2), session("s2", 1), session("s3", 1),
            session("s4", 3, "/b"), session("s5", 8), session("s6", 0).copy(missing = true)), now)
        assertEquals(listOf("s2", "s4"), projects.map { it.latest.name })
        assertEquals(listOf(2, 1), projects.map { it.days })
        assertEquals("Bon dia, Anna", dailyGreeting("ca", " Anna Roca", 10))
        assertEquals("Bon vespre", dailyGreeting("ca", "", 22))
    }
}
