package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** La màquina de navegació, sense Robolectric ni ViewModel (F5). */
class NavigatorTest {

    private class Harness(start: Screen = Screen.Company, panelInitiallyOpen: Boolean = false, prefs: PrefsPage = PrefsPage.Index) {
        val screen = MutableStateFlow(start)
        val stack = MutableStateFlow<List<Screen>>(emptyList())
        val prefsPage = MutableStateFlow(prefs)
        var panelOpen = panelInitiallyOpen
        val nav = Navigator(screen, stack, prefsPage, { Screen.Company }, {
            if (panelOpen) { panelOpen = false; true } else false
        })
    }

    @Test
    fun `go apila i enrere desapila`() {
        val h = Harness()
        h.nav.go(Screen.Chat)
        h.nav.go(Screen.Work)
        assertEquals(Screen.Work, h.screen.value)
        assertTrue(h.nav.back())
        assertEquals(Screen.Chat, h.screen.value)
        assertTrue(h.nav.back())
        assertEquals(Screen.Company, h.screen.value)
        assertFalse(h.nav.back())
    }

    @Test
    fun `anar a la mateixa pantalla no apila`() {
        val h = Harness()
        h.nav.go(Screen.Chat)
        h.nav.go(Screen.Chat)
        assertEquals(listOf(Screen.Company), h.stack.value)
    }

    @Test
    fun `pairing no entra a l'historial`() {
        val h = Harness(start = Screen.Pairing)
        h.nav.go(Screen.Company)
        assertTrue(h.stack.value.isEmpty())
        h.nav.go(Screen.Chat)
        h.nav.go(Screen.Pairing)
        assertTrue(h.stack.value.isEmpty())
    }

    @Test
    fun `enrere tanca el panell abans de sortir de company`() {
        val h = Harness(panelInitiallyOpen = true)
        assertTrue(h.nav.back())
        assertEquals(Screen.Company, h.screen.value)
        assertFalse(h.panelOpen)
    }

    @Test
    fun `a preferencies enrere torna al pare abans de la pila`() {
        val h = Harness(start = Screen.Prefs, prefs = PrefsPage.Calendar)
        assertTrue(h.nav.back())
        assertEquals(PrefsPage.CalendarMail, h.prefsPage.value)
        assertEquals(Screen.Prefs, h.screen.value)
    }
}
