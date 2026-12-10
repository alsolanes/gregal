package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.*
import org.junit.Test

/** El text en directe i els blocs estables: el que fa que el xat no es
 *  repinti sencer a cada tros que arriba del servidor. */
class LiveTextTest {
    @Test fun `els blocs acabats no es refan quan creix l'ultim`() {
        // Una línia en blanc de debò: splitMd la converteix en dos blocs Inline.
        val first = "Primer paràgraf.\n\nSegon paràgraf.\n"
        val a = liveBlocks(emptyList(), first)
        assertEquals(2, a.size)
        // Arriba més text al segon paràgraf: el primer ha de ser el mateix objecte.
        val b = liveBlocks(a, first + " I encara més.")
        assertEquals(2, b.size)
        assertSame(a[0], b[0])
        assertNotSame(a[1], b[1])
    }

    @Test fun `un bloc de codi tancat es queda quiet`() {
        val a = liveBlocks(emptyList(), "Mira:\n\n```py\nx = 1\n```\n\nI després")
        assertTrue(a.any { it is Rich.Code })
        val b = liveBlocks(a, "Mira:\n\n```py\nx = 1\n```\n\nI després, més text")
        assertEquals(a.size, b.size)
        assertSame(a[0], b[0])
        assertSame(a[1], b[1])
    }

    @Test fun `si el text es escurça es refa tot`() {
        val a = liveBlocks(emptyList(), "Un.\n\nDos.")
        val b = liveBlocks(a, "Un.")
        assertEquals(1, b.size)
        assertEquals(Rich.Inline(listOf(Seg.Text("Un."))), b[0])
    }

    @Test fun `sense res previ torna el parse sencer`() {
        assertEquals(richBlocksLive("Hola"), liveBlocks(emptyList(), "Hola"))
    }
}
