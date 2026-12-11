package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** El «treballant» del fil: un sol lloc, i els comptes coincideixen (com la web). */
class WorkingIndicatorTest {
    private val live = WindEncarrec(id = "e1", state = "live", thread = "fil-1", steps = 57, activeS = 1560, trace = true, created = "2026-12-11T10:00:00Z")
    private val other = WindEncarrec(id = "e2", state = "running", thread = "fil-2", steps = 3, activeS = 60)

    @Test fun `el que treballa al fil obert va al fil, no a la franja`() {
        assertEquals("e1", EncarrecLogic.here(listOf(other, live), "fil-1")?.id)
        assertEquals("e2", EncarrecLogic.here(listOf(other, live), "fil-2")?.id)
        assertNull("un fil sense feina", EncarrecLogic.here(listOf(other, live), "fil-3"))
        assertNull("sense fil conegut, la targeta de sempre", EncarrecLogic.here(listOf(live), ""))
        assertNull("acabat no és «treballant»", EncarrecLogic.here(listOf(live.copy(state = "done")), "fil-1"))
        assertEquals(java.time.Instant.parse("2026-12-11T10:00:00Z").toEpochMilli(), EncarrecLogic.startedAt(live))
        assertEquals(0L, EncarrecLogic.startedAt(other))
    }

    @Test fun `amb rastre, la línia no porta un segon compte de passos`() {
        assertEquals("Treballant · 26 min", EncarrecLogic.line(live, "ca"))
        assertEquals("Treballant en segon pla · 1 min · 3 passos", EncarrecLogic.line(other, "ca"))
    }

    @Test fun `un pas és una crida a una eina, i al costat el temps`() {
        val t = TurnTrace(1, listOf(
            TraceItem("a", TraceKind.Thinking, text = "penso"),
            TraceItem("b", TraceKind.Tool, tool = "bash"),
            TraceItem("c", TraceKind.Thinking, text = "més"),
        ))
        assertEquals(1, t.tools)
        assertEquals("4m 10s · 1 pas", TurnTraceLogic.workingExtra("ca", 250_000, t.tools))
        assertEquals("els primers segons, res", "", TurnTraceLogic.workingExtra("ca", 2_000, 0))
        assertEquals("12s · 3 steps", TurnTraceLogic.workingExtra("en", 12_000, 3))
    }
}
