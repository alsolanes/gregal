package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.*
import org.junit.Test

/** L'estudi «fes-te expert»: fases i progrés. */
class VentExpertTest {
    @Test fun fases() {
        val inactiu = GregalApi.VentExpert("a", "", "", 0, 8, 0, 0)
        assertFalse(inactiu.actiu); assertFalse(inactiu.exit)
        val cercant = GregalApi.VentExpert("a", "bàsquet", "cerca", 3, 8, 0, 0)
        assertTrue(cercant.actiu); assertFalse(cercant.exit)
        val aprenent = GregalApi.VentExpert("a", "bàsquet", "apren", 8, 8, 0, 0)
        assertTrue(aprenent.actiu)
        val fet = GregalApi.VentExpert("a", "bàsquet", "fet", 8, 8, 0, 0)
        assertFalse(fet.actiu); assertTrue(fet.exit)
        val error = GregalApi.VentExpert("a", "bàsquet", "error", 8, 8, 0, 0, "x")
        assertFalse(error.actiu); assertFalse(error.exit)
    }

    @Test fun progresCreixIAcabaAl100() {
        val zero = GregalApi.VentExpert("a", "t", "cerca", 0, 8, 0, 0).progres
        val mig = GregalApi.VentExpert("a", "t", "cerca", 4, 8, 0, 0).progres
        val fet = GregalApi.VentExpert("a", "t", "fet", 8, 8, 0, 0).progres
        assertTrue(zero >= 0f && zero < mig && mig < fet)
        assertEquals(1f, fet, 0.001f)
        // passos 0 → sense divisió per zero
        assertEquals(0f, GregalApi.VentExpert("a", "t", "cerca", 0, 0, 0, 0).progres, 0.001f)
    }
}
