package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** La paleta de Codi: neutra, només amb el tema de casa, i la tinta es llegeix. */
class CodiPaletteTest {
    @Test fun onlyTheHomeThemeTurnsNeutralInCode() {
        assertEquals(CodiFosc, codiPaletteFor(TemaPerDefecte, DarkPal))
        assertEquals(CodiClar, codiPaletteFor(TemaPerDefecte, LightPal))
        val other = GregalTemes.first { it.id != TemaPerDefecte }
        assertEquals(other.fosc, codiPaletteFor(other.id, other.fosc))
    }

    @Test fun theCodePaletteIsGreyAndTheInkReadsOnIt() {
        // Neutre: cap to blau (r = g = b, amb una mica de càlid com a màxim).
        for (c in listOf(CodiFosc.deepTop, CodiFosc.surface, CodiClar.surfaceHi)) {
            assertTrue(c.blue <= c.red + 0.01f)
        }
        assertNotEquals(CodiFosc.sea, DarkPal.sea)
        // El botó d'enviar: la tinta damunt del fons, amb contrast de sobres.
        assertTrue(contrast(CodiFosc.sendBg, CodiFosc.sendFg) > 12f)
        assertTrue(contrast(CodiClar.sendBg, CodiClar.sendFg) > 12f)
        assertTrue(contrast(CodiClar.muted, CodiClar.page) > 4.5f)
        assertTrue(contrast(CodiFosc.muted, CodiFosc.page) > 4.5f)
    }

    private fun lum(c: androidx.compose.ui.graphics.Color): Float {
        fun ch(v: Float) = if (v <= 0.03928f) v / 12.92f else Math.pow(((v + 0.055f) / 1.055f).toDouble(), 2.4).toFloat()
        return 0.2126f * ch(c.red) + 0.7152f * ch(c.green) + 0.0722f * ch(c.blue)
    }
    private fun contrast(a: androidx.compose.ui.graphics.Color, b: androidx.compose.ui.graphics.Color): Float {
        val x = lum(a); val y = lum(b)
        return (maxOf(x, y) + 0.05f) / (minOf(x, y) + 0.05f)
    }
}
