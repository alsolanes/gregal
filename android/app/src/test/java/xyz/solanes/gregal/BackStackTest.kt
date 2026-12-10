package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

/** Enrere ha de tirar enrere: pila de pantalles al ViewModel. */
@RunWith(RobolectricTestRunner::class)
class BackStackTest {

    private fun vm(): GregalViewModel {
        val app = androidx.test.core.app.ApplicationProvider.getApplicationContext<android.app.Application>()
        val v = GregalViewModel(app)
        // Com si acabéssim de connectar en mode Vents: aterrem als Vents
        // (en mode Codi l'arrel és el xat: DrawerModeSwitchTest).
        v.go(Screen.Company)
        // La pila queda neta (go(Company) des de Pairing apila Pairing → netegem).
        v.resetBackStackForTest()
        return v
    }

    @Test
    fun goApilaIEnrereDesapila() {
        val v = vm()
        v.go(Screen.Chat)
        v.go(Screen.Work)
        assertEquals(Screen.Work, v.screen.value)
        assertTrue(v.back())            // Work → Chat
        assertEquals(Screen.Chat, v.screen.value)
        assertTrue(v.back())            // Chat → Company (arrel)
        assertEquals(Screen.Company, v.screen.value)
        assertFalse(v.back())           // ja a l'arrel sense pila → pot sortir
    }

    @Test
    fun goALaMatesPantallaNoApila() {
        val v = vm()
        v.go(Screen.Chat)
        v.go(Screen.Chat)
        // El primer go apila l'origen (Company); el segon, que no canvia
        // res, no ha d'apilar res més.
        assertEquals(listOf(Screen.Company), v.backStack.value)
    }

    @Test
    fun desDArrelVentsEnrereNoFaRes() {
        val v = vm()
        assertFalse(v.back())
        assertEquals(Screen.Company, v.screen.value)
    }

    @Test
    fun connectingNeverAddsPairingToNavigationHistory() {
        val app = androidx.test.core.app.ApplicationProvider.getApplicationContext<android.app.Application>()
        val v = GregalViewModel(app)
        v.go(Screen.Company)
        assertTrue(v.backStack.value.isEmpty())
        assertFalse(v.back())
    }

    @Test
    fun newChatPreservesWhereTheUserCameFrom() {
        val v = vm()
        v.go(Screen.Work)
        v.newChat()
        assertTrue(v.back())
        assertEquals(Screen.Work, v.screen.value)
    }

    @Test
    fun openingVentsPanelBackClosesPanelBeforeLeavingCompany() {
        val v = vm()
        v.openVentsPanel("chats")
        assertEquals(Screen.Company, v.screen.value)
        assertEquals("chats", v.ventsPanel.value)
        assertTrue(v.back())
        assertEquals(Screen.Company, v.screen.value)
        assertEquals(null, v.ventsPanel.value)
        assertFalse(v.back())
    }
    @Test
    fun ventsXatObertEnrereElTanca() {
        val v = vm()
        v.openVentsChat("wind:tramuntana")
        assertEquals("wind:tramuntana", v.ventsOpen.value)
        v.openVentsChat(null)
        assertEquals(null, v.ventsOpen.value)
    }

    @Test
    fun aTextDocumentInTheWebEditorGoesBackLikeTheOtherDocuments() {
        // El WebView no navega mai (docPageKeeps): Enrere és el de l'app, com per a una presentació o un full.
        for (kind in listOf("doc", "deck", "sheet")) {
            val v = vm()
            v.go(Screen.Chat)
            v.openDoc(DocRef("d1", "Carta", kind, "mine"))
            assertEquals(Screen.Docs, v.screen.value)
            assertTrue(v.back())
            assertEquals(Screen.Chat, v.screen.value)
        }
    }
}
