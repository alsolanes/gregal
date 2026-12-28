package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class EncarrecsTest {
    private val now = System.currentTimeMillis()
    private fun iso(ms: Long) = java.time.Instant.ofEpochMilli(ms).toString()

    @Test fun pausaTecnicaNoDemanaCapDecisio() {
        val task = WindEncarrec(id = "a", state = "blocked", reason = "unverified", resumable = true)
        assertTrue(EncarrecLogic.line(task, "ca").startsWith("En pausa · pendent de comprovar"))
        assertTrue(EncarrecLogic.line(task.copy(reason = "stuck"), "ca").startsWith("En pausa · passos repetits"))
        val failing = task.copy(reason = "tests", updated = iso(now - 48 * 3600000L))
        assertTrue(EncarrecLogic.line(failing, "en").startsWith("Paused · test still failing"))
        assertEquals(listOf(failing), EncarrecLogic.visible(listOf(failing), now))
        val waiting = task.copy(reason = "test_pending")
        assertTrue(EncarrecLogic.line(waiting, "ca").startsWith("En pausa · pendent del resultat d’una prova"))
        assertTrue(EncarrecLogic.line(waiting, "en").startsWith("Paused · waiting for a test result"))
        assertEquals("resume", EncarrecLogic.action(waiting))
        assertEquals("resume", EncarrecLogic.action(task))
    }

    @Test fun esLlegeixDelServidor() {
        val dto = GregalJson.decodeFromString<EncarrecsDto>(
            """{"items":[{"id":"enc-1","wind":"xaloc","goal":"Fes-me un joc","state":"blocked","reason":"budget","steps":400,"legs":9,"active_s":28800,"created":"2026-12-09T10:00:00Z","updated":"2026-12-09T18:00:00Z","resumable":true}]}""",
        )
        val e = dto.items.single()
        assertEquals(28800L, e.activeS)
        assertTrue(e.resumable)
        assertEquals("resume", EncarrecLogic.action(e))
        assertEquals("Et necessita · ha arribat al límit de temps o de passos · 8 h", EncarrecLogic.line(e, "ca"))
    }

    @Test fun esVeuenElsQueTreballenIElsQueNecessitenAtencio() {
        val items = listOf(
            WindEncarrec(id = "a", state = "running", updated = iso(now - 3 * 86_400_000L)),
            WindEncarrec(id = "b", state = "done", updated = iso(now - 60_000)),
            WindEncarrec(id = "c", state = "failed", updated = iso(now - 3 * 86_400_000L)),
            WindEncarrec(id = "d", state = "failed", updated = iso(now - 60_000)),
            WindEncarrec(id = "e", state = "blocked", updated = iso(now - 60_000)),
        )
        // Els «done» no es queden; els que necessiten atenció, sí (i els vells, no).
        assertEquals(listOf("a", "d", "e"), EncarrecLogic.visible(items, now).map { it.id })
    }

    @Test fun elBotoSegonsLEstat() {
        assertEquals("stop", EncarrecLogic.action(WindEncarrec(state = "waiting")))
        assertNull(EncarrecLogic.action(WindEncarrec(state = "done")))
        assertNull(EncarrecLogic.action(WindEncarrec(state = "stopped", resumable = false)))
        assertEquals("1 h 5 min", EncarrecLogic.spent(3900, "ca"))
        assertEquals("under a minute", EncarrecLogic.spent(20, "en"))
    }
}
