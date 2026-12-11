package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

/** Una adreça sola al text és un enllaç que s'obre, com al web (md.js). */
class MdBareLinkTest {
    private fun links(s: String) = parseInline(s).filterIsInstance<Seg.Link>().map { it.label to it.url }

    @Test fun `adreca normal i puntuacio de final de frase fora`() {
        assertEquals(listOf("https://example.com/a" to "https://example.com/a"), links("mira https://example.com/a."))
        assertEquals(listOf("https://example.com" to "https://example.com"), links("https://example.com, i més"))
    }

    @Test fun `despres de dos punts o entre parentesis`() {
        assertEquals(listOf("https://example.com" to "https://example.com"), links("web:https://example.com"))
        assertEquals(listOf("https://example.com" to "https://example.com"), links("(https://example.com)"))
    }

    @Test fun `www sense esquema obre per https`() {
        assertEquals(listOf("www.example.com/x" to "https://www.example.com/x"), links("ves a www.example.com/x"))
        assertTrue(links("www.foo").isEmpty())
    }

    @Test fun `no dins d'una altra paraula o adreca`() {
        assertTrue(links("a@www.foo.com").isEmpty())
        assertTrue(links("xhttps://example.com").isEmpty())
    }
}
