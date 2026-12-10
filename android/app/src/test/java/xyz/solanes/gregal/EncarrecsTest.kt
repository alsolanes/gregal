package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class EncarrecsTest {
    private val now = System.currentTimeMillis()
    private fun iso(ms: Long) = java.time.Instant.ofEpochMilli(ms).toString()

    @Test fun esLlegeixDelServidor() {
        val dto = GregalJson.decodeFromString<EncarrecsDto>(
            """{"items":[{"id":"enc-1","wind":"xaloc","goal":"Fes-me un joc","state":"blocked","reason":"budget","steps":400,"legs":9,"active_s":28800,"created":"2026-12-09T10:00:00Z","updated":"2026-12-09T18:00:00Z","resumable":true}]}""",
        )
        val e = dto.items.single()
        assertEquals(28800L, e.activeS)
        assertTrue(e.resumable)
        assertEquals("resume", EncarrecLogic.action(e))
        assertEquals("Et necessita · ha arribat al límit de temps o de passos · 8 h · 400 passos", EncarrecLogic.line(e, "ca"))
    }

    @Test fun esVeuenElsQueTreballenIElsQueNecessitenAtencio() {
        val items = listOf(
            VentEncarrec(id = "a", state = "running", updated = iso(now - 3 * 86_400_000L)),
            VentEncarrec(id = "b", state = "done", updated = iso(now - 60_000)),
            VentEncarrec(id = "c", state = "failed", updated = iso(now - 3 * 86_400_000L)),
            VentEncarrec(id = "d", state = "failed", updated = iso(now - 60_000)),
            VentEncarrec(id = "e", state = "blocked", updated = iso(now - 60_000)),
        )
        // Els «done» no es queden; els que necessiten atenció, sí (i els vells, no).
        assertEquals(listOf("a", "d", "e"), EncarrecLogic.visible(items, now).map { it.id })
    }

    @Test fun elBotoSegonsLEstat() {
        assertEquals("stop", EncarrecLogic.action(VentEncarrec(state = "waiting")))
        assertNull(EncarrecLogic.action(VentEncarrec(state = "done")))
        assertNull(EncarrecLogic.action(VentEncarrec(state = "stopped", resumable = false)))
        assertEquals("1 h 5 min", EncarrecLogic.spent(3900, "ca"))
        assertEquals("under a minute", EncarrecLogic.spent(20, "en"))
    }
}
