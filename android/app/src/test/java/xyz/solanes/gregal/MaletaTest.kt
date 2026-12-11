package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Test

class MaletaTest {
    @Test
    fun `la mida es llegeix en unitats`() {
        assertEquals("0 B", midaLlegible(0))
        assertEquals("999 B", midaLlegible(999))
        assertEquals("1 kB", midaLlegible(1_000))
        assertEquals("1,2 kB", midaLlegible(1_234))
        assertEquals("1,5 MB", midaLlegible(1_500_000))
        assertEquals("2 GB", midaLlegible(2_000_000_000))
    }
}
