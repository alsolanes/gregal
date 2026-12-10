package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * La barra de baixada integrada (TransferBar): el que pinta ha de ser el que
 * arriba de debò. Sense mida del servidor no s'inventa cap percentatge; en
 * acabar, la barra queda plena.
 */
class TransferTest {
    @Test fun `el percentatge es limita a 0-1`() {
        assertEquals(0f, Transfer("a.apk", pct = -1).fraction)
        assertEquals(0.42f, Transfer("a.apk", pct = 42).fraction)
        assertEquals(1f, Transfer("a.apk", pct = 100).fraction)
        assertEquals(1f, Transfer("a.apk", pct = 130).fraction)
    }

    @Test fun `sense mida del servidor la barra es indeterminada, no una mentida`() {
        assertTrue(Transfer("a.apk", pct = -1, bytes = 120_000).indeterminate)
        assertFalse(Transfer("a.apk", pct = 3).indeterminate)
        // En acabar, encara que no hi hagi hagut mida, deixa de ser una ona.
        assertFalse(Transfer("a.apk", pct = -1, done = true).indeterminate)
        assertFalse(Transfer("a.apk", pct = -1, error = "HTTP 404").indeterminate)
    }

    @Test fun `en acabar be la barra queda plena`() {
        val t = Transfer("a.apk", pct = 100, done = true)
        assertEquals(1f, t.fraction)
        assertFalse(t.indeterminate)
    }

    @Test fun `els bytes es llegeixen com a la maleta`() {
        assertEquals("62,7 MB", midaLlegible(62_700_000))
        assertEquals("1,2 MB", midaLlegible(1_200_000))
        assertEquals("900 B", midaLlegible(900))
    }
}
