package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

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
    fun `l'Instrument (gregal) és el per defecte i Atmosfera hi continua`() {
        assertEquals(TemaPerDefecte, GregalTemes.first().id)
        assertEquals("gregal", temaPerId(null).id)
        assertEquals("gregal", temaPerId("no-existeix").id)
        // Qui la va triar s'hi queda: l'id no canvia.
        assertEquals("atmosfera", temaPerId("atmosfera").id)
        assertEquals(6, GregalTemes.size)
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
        // Sense tema triat: el de casa (gregal); Atmosfera només si la tries.
        assertEquals(DarkPal, paletteFor(null, "sistema", systemDark = true))
        assertEquals(LightPal, paletteFor(null, "sistema", systemDark = false))
        assertEquals(AtmosferaFosc, paletteFor("atmosfera", "sistema", systemDark = true))
        assertEquals(AtmosferaClar, paletteFor("atmosfera", "sistema", systemDark = false))
    }

    @Test
    fun `cada accent es llegeix damunt de cada tema i del seu botó`() {
        for (t in GregalTemes) for (fosc in listOf(true, false)) for (a in GregalAccents) {
            val p = t.perMode(fosc).withAccent(a.id)
            val c = contrast(p.sea, p.deepTop)
            assertTrue("${a.id} damunt de ${t.id} (fosc=$fosc): $c", c >= 4.5)
            val b = contrast(p.sendFg, p.sendBg)
            assertTrue("glif d'enviar ${a.id} a ${t.id} (fosc=$fosc): $b", b >= 4.5)
        }
    }

    @Test
    fun `l'accent del tema deixa la paleta intacta`() {
        for (t in GregalTemes) {
            assertEquals(t.fosc, t.fosc.withAccent("tema"))
            assertEquals(t.clar, t.clar.withAccent(null))
            assertEquals(t.clar, t.clar.withAccent("no-existeix"))
        }
        assertEquals(GregalAccents.size, GregalAccents.map { it.id }.toSet().size)
    }
}
