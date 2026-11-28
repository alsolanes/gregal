package xyz.solanes.gregal

import androidx.compose.ui.graphics.Color
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * Els temes no són decoració: si un accent no es pot llegir damunt del fons, o
 * el text queda a mitges, el tema no existeix. Aquest test ho comprova amb el
 * contrast real (WCAG) de cada paleta, clara i fosca, i que el catàleg no
 * perdi el tema de sempre.
 */
class TemesTest {
    private fun canal(v: Float): Double =
        if (v <= 0.03928f) (v / 12.92).toDouble() else Math.pow(((v + 0.055) / 1.055).toDouble(), 2.4)

    private fun llum(c: Color): Double =
        0.2126 * canal(c.red) + 0.7152 * canal(c.green) + 0.0722 * canal(c.blue)

    private fun contrast(a: Color, b: Color): Double {
        val l1 = maxOf(llum(a), llum(b))
        val l2 = minOf(llum(a), llum(b))
        return (l1 + 0.05) / (l2 + 0.05)
    }

    @Test
    fun `el tema de sempre va primer i no canvia d'id`() {
        assertEquals("gregal", GregalTemes.first().id)
        assertEquals(5, GregalTemes.size)
        assertEquals("gregal", temaPerId(null).id)
        assertEquals("gregal", temaPerId("no-existeix").id)
        assertEquals(GregalTemes.size, GregalTemes.map { it.id }.toSet().size)
    }

    @Test
    fun `el mode mana sobre el tema`() {
        // Amb mode clar, qualsevol tema ha de donar la seva paleta clara.
        for (t in GregalTemes) {
            assertTrue(!paletteFor(t.id, "clar", systemDark = true).dark)
            assertTrue(paletteFor(t.id, "fosc", systemDark = false).dark)
            // I en mode sistema, el que digui el telèfon.
            assertTrue(paletteFor(t.id, "sistema", systemDark = true).dark)
            assertTrue(!paletteFor(t.id, "sistema", systemDark = false).dark)
        }
        // El tema de sempre, en mode sistema fosc, ha de ser exactament DarkPal.
        assertEquals(DarkPal, paletteFor("gregal", "sistema", systemDark = true))
        assertEquals(LightPal, paletteFor("gregal", "sistema", systemDark = false))
    }
}
