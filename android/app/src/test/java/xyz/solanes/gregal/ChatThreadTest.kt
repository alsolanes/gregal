package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.*
import org.junit.Test

/** Les regles pures del fil de l'assistent (B1). */
class ChatThreadTest {
    // ─── Bombolla o superfície de lectura ────────────────────────────────

    @Test fun `resposta curta va en bombolla`() {
        assertEquals(ChatSurface.BUBBLE, chatSurfaceFor("Fet! T'he deixat l'itinerari a la carpeta."))
    }

    @Test fun `una taula va a la superficie de lectura`() {
        val t = "Preus:\n\n| Hotel | €/nit |\n|---|---|\n| Mar | 90 |\n| Port | 110 |\n"
        assertEquals(ChatSurface.READING, chatSurfaceFor(t))
    }

    @Test fun `mes de 900 caracters va a la superficie de lectura`() {
        assertEquals(ChatSurface.BUBBLE, chatSurfaceFor("a".repeat(READING_CHARS)))
        assertEquals(ChatSurface.READING, chatSurfaceFor("a".repeat(READING_CHARS + 1)))
    }

    // ─── Claus de la llista ──────────────────────────────────────────────

    @Test fun `la clau es l'id i nomes l'index si no n'hi ha`() {
        assertEquals("m:h-abc", threadItemKey("h-abc", 3))
        assertEquals("i:3", threadItemKey("", 3))
    }

    @Test fun `el torn que acaba d'arribar en directe conserva les claus de quan s'escrivia`() {
        val hist = listOf(CapMsg("cap", "abans", id = "m-0"), CapMsg("user", "hola", id = "m-1"), CapMsg("cap", "bon dia", id = "m-2"))
        assertEquals(listOf("m:m-0", CAP_KEY_ASKED, CAP_KEY_LIVE), capKeys(hist, "hola"))
    }

    @Test fun `la pregunta del Ventet puja a dalt nomes mentre respon`() {
        val ui = GregalViewModel.CapUi(asked = "hola")
        assertEquals(CAP_KEY_ASKED, capSentKey(ui.copy(busy = true)))
        assertNull(capSentKey(ui))
    }

    // ─── Ratxes i separadors ─────────────────────────────────────────────

    private val t0 = 1_762_850_000L // segons Unix

    @Test fun `el separador surt al primer missatge i despres de mitja hora`() {
        val s = threadSlots(listOf(
            ThreadEntry("cap", t0), ThreadEntry("cap", t0 + 29 * 60), ThreadEntry("cap", t0 + 29 * 60 + 31 * 60),
        ))
        assertEquals(t0 * 1000, s[0].separatorAt)
        assertNull(s[1].separatorAt)
        assertNotNull(s[2].separatorAt)
        // El separador trenca la ratxa: cua a l'anterior i aire a sobre.
        assertTrue(s[1].lastOfRun)
        assertTrue(s[2].firstOfRun)
    }

    // ─── Separador «Una novetat per a tu» ────────────────────────────────

    @Test fun `la novetat va davant del primer missatge despres de l'ultim vist`() {
        val ids = listOf("a", "b", "c", "d")
        val from = listOf("user", "cap", "cap", "cap")
        assertEquals(2, firstUnreadIndex(ids, from, "b"))
    }

    @Test fun `si tot ja s'havia vist no hi ha separador`() {
        assertNull(firstUnreadIndex(listOf("a", "b"), listOf("user", "cap"), "b"))
    }

    @Test fun `un missatge teu despres de la marca vol dir que hi eres`() {
        assertNull(firstUnreadIndex(listOf("a", "b", "c"), listOf("cap", "user", "cap"), "a"))
    }

    @Test fun `el missatge proactiu del contracte es una novetat`() {
        val fixture = java.io.File("../../docs/assistant-contract/fixtures/missatge-proactiu.json")
        if (!fixture.exists()) return
        // org.json no és disponible als tests purs: els dos camps, amb una expressió.
        val raw = fixture.readText()
        fun field(k: String) = Regex("\"" + k + """"\s*:\s*"([^"]*)"""").find(raw)!!.groupValues[1]
        val hist = listOf(CapMsg("user", "Prepara'm el viatge", id = "m-1"), CapMsg("cap", "Hi poso", id = "m-2"),
            CapMsg("cap", field("text"), id = field("id")))
        assertEquals(2, firstUnreadIndex(hist.map { it.id }, hist.map { it.from }, "m-2"))
        assertEquals(ChatSurface.BUBBLE, chatSurfaceFor(hist[2].text))
    }

    // ─── Resultats ───────────────────────────────────────────────────────
}
