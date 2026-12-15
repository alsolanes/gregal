package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

/** L'accent clar (groc pàl·lid) sobre bombolla CLARA no es llegeix:
 *  el helper l'ha d'enfosquir; el fosc (Sea) ha de quedar intacte.
 *  Sobre bombolla FOSCA és al revés: el clar ja es llegeix, el molt
 *  fosc s'ha d'aclarir. */
class LinkColorTest {
    @Test fun linksToTheResultAreNotShownAsSources() {
        val text = "http://127.0.0.1:1245/share/far/ https://example.test/p/abcdef0012345678/web/ " +
            "https://gregal.test/share/far/ https://example.test/w/data/ " +
            "```gregal-web\n{\"url\":\"/share/far/\"}\n```"
        assertEquals(listOf("https://example.test/w/data/"), messageLinks(text).map { it.url })
        assertTrue(isLocalPreview("http://127.0.0.1:7891/index.html"))
        assertFalse(isLocalPreview("https://127.0.0.1.example.org/"))
    }

    // --- Enllaços copiables: extracció del text del missatge ---

    @Test
    fun treuElQueLaProsaEnganxaAlFinalDeLAdreca() {
        assertEquals("https://example.org/x", trimUrlTail("https://example.org/x)."))
        assertEquals("https://example.org/x?a=1", trimUrlTail("https://example.org/x?a=1,"))
        assertEquals("https://ca.wikipedia.org/wiki/Roure", trimUrlTail("https://ca.wikipedia.org/wiki/Roure"))
    }

    @Test
    fun elNomCurtEsElDominiSenseWww() {
        assertEquals("example.org", linkHost("https://www.example.org/a/b?c=1"))
        assertEquals("ca.wikipedia.org", linkHost("https://ca.wikipedia.org/wiki/Roure#Història"))
        assertEquals("127.0.0.1:8097", linkHost("http://user:pw@127.0.0.1:8097/x"))
    }

    @Test
    fun recullEnllacosMarkdownIAdrecesCruesSenseRepetir() {
        val text = """
            Mira [aquesta font](https://example.org/a) i també https://example.org/b.
            Repeteixo https://example.org/a i tanco amb [una altra](https://example.org/c).
        """.trimIndent()
        val links = messageLinks(text)
        assertEquals(listOf("https://example.org/a", "https://example.org/b", "https://example.org/c"), links.map { it.url })
        assertEquals("aquesta font", links[0].label)
        assertEquals("example.org", links[1].label)
    }

    @Test
    fun lesImatgesNoSonenEnllacosIMaiMésDeSis() {
        val imatge = "![portada](https://cdn.example.org/p.png)"
        assertTrue(messageLinks(imatge).isEmpty())
        val molts = (1..9).joinToString(" ") { "https://example.org/$it" }
        assertEquals(6, messageLinks(molts).size)
    }

    @Test
    fun elCodiNoComptaComAEnllac() {
        val text = "```\ncurl https://example.org/api\n```\nAra sí: https://example.org/real"
        assertEquals(listOf("https://example.org/real"), messageLinks(text).map { it.url })
    }
}
