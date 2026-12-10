package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test

/** El canvi de pantalla té direcció: la pila d'enrere diu si anem endavant o tornem. */
class ScreenTransitionTest {
    @Test
    fun laPilaQueCreixVaEndavant() {
        assertEquals(NavDirection.Forward, navDirection(0, 1))
        assertEquals(NavDirection.Forward, navDirection(2, 3))
    }

    @Test
    fun laPilaQueDecreixTornaEnrere() {
        assertEquals(NavDirection.Back, navDirection(1, 0))
        assertEquals(NavDirection.Back, navDirection(3, 2))
    }
}
