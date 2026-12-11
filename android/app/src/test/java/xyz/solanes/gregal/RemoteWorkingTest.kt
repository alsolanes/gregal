package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class RemoteWorkingTest {
    @Test fun `les claus son les de la llista de converses`() {
        val r = RemoteWorking(winds = setOf("xaloc"), rotllanes = setOf("casa"))
        assertTrue(r.has("wind:xaloc"))
        assertTrue(r.has("rot:casa"))
        assertFalse(r.has("wind:casa"))
    }

    @Test fun `quan algu treballa es mira mes sovint`() {
        assertEquals(4_000L, RemoteWorkingLogic.delayMs(RemoteWorking(code = setOf("conv"))))
        assertEquals(15_000L, RemoteWorkingLogic.delayMs(RemoteWorking()))
        // Un servidor antic sense la ruta: no es martelleja.
        assertEquals(15_000L, RemoteWorkingLogic.delayMs(null))
    }

    @Test fun `les converses que acaben es tornen a llegir`() {
        val before = RemoteWorking(winds = setOf("xaloc", "mestral"), rotllanes = setOf("casa"))
        val now = RemoteWorking(winds = setOf("mestral"))
        assertEquals(setOf("wind:xaloc", "rot:casa"), RemoteWorkingLogic.finished(before, now))
    }

    @Test fun `la resposta del servidor es llegeix sencera`() {
        val dto = GregalJson.decodeFromString<WorkingDto>("""{"winds":["a"],"rotllanes":["r"],"code":["2026-12-11-app"]}""")
        assertEquals(listOf("2026-12-11-app"), dto.code)
        // Servidor sense «code»: buit, no error.
        assertEquals(emptyList<String>(), GregalJson.decodeFromString<WorkingDto>("""{"winds":[],"rotllanes":[]}""").code)
    }
}
