package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Codi fa servir la paleta de l'app, amb el seu accent, i el text s'hi llegeix. */
class CodiPaletteTest {
    @Test fun codeUsesTheAppPaletteAndKeepsTheChosenAccent() {
        assertEquals(DarkPal, codiPaletteFor(TemaPerDefecte, DarkPal))
        assertEquals(LightPal, codiPaletteFor(TemaPerDefecte, LightPal))
        val mar = DarkPal.withAccent("mar")
        assertEquals(mar, codiPaletteFor(TemaPerDefecte, mar))
        assertNotEquals(DarkPal.sea, mar.sea)
        val other = GregalTemes.first { it.id != TemaPerDefecte }
        assertEquals(other.fosc, codiPaletteFor(other.id, other.fosc))
    }

    @Test fun theBrandBlueIsTheAccentAndEverythingReads() {
        assertEquals(DarkPal.sea, CodiFosc.sea)
        assertEquals(LightPal.sea, CodiClar.sea)
        // El botó d'enviar: l'accent amb el seu glif, llegible en tots dos modes.
        assertTrue(contrast(CodiFosc.sendBg, CodiFosc.sendFg) > 4.5f)
        assertTrue(contrast(CodiClar.sendBg, CodiClar.sendFg) > 4.5f)
        assertTrue(contrast(CodiClar.muted, CodiClar.page) > 4.5f)
        assertTrue(contrast(CodiFosc.muted, CodiFosc.page) > 4.5f)
        assertTrue(contrast(CodiFosc.ink, CodiFosc.userBubble) > 7f)
        assertTrue(contrast(CodiClar.ink, CodiClar.userBubble) > 7f)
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
