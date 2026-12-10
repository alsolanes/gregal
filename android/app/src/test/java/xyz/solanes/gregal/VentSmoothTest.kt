package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test

/** 139: el vent del xat canvia d'estat suau, sense reiniciar-se a cada eina. */
class VentSmoothTest {
    @Test fun aWorkMoodHoldsWhileToolsSwitchQuickly() {
        val hold = VentMoodHold(VentMood.IDLE, 0L)
        assertEquals(VentMood.SEARCHING, hold.at(0L, VentMood.SEARCHING))
        // Una altra eina abans de 1,2 s: continua l'animació que anava.
        assertEquals(VentMood.SEARCHING, hold.at(300L, VentMood.READING))
        assertEquals(900L, hold.waitFor(300L))
        // Torna a la de abans dins el marge: res pendent.
        assertEquals(VentMood.SEARCHING, hold.at(600L, VentMood.SEARCHING))
        assertEquals(0L, hold.waitFor(600L))
        assertEquals(VentMood.SEARCHING, hold.at(900L, VentMood.WRITING))
        assertEquals(VentMood.SEARCHING, hold.at(1199L, VentMood.WRITING))
        assertEquals(VentMood.WRITING, hold.at(1200L, VentMood.WRITING))
        // L'estat nou també es manté.
        assertEquals(VentMood.WRITING, hold.at(1500L, VentMood.DONE))
        assertEquals(VentMood.DONE, hold.at(2400L, VentMood.DONE))
        // Fora de la feina canvia de seguida.
        assertEquals(VentMood.WAITING, hold.at(2450L, VentMood.WAITING))
    }
}
