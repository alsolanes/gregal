package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** 182 i 2026-12: el calaix només té el que no és a la barra de baix, i «Configuració» és una sola pàgina sense submenús. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class SettingsPageTest {
    @get:Rule val ui = createComposeRule()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    private fun vm(): GregalViewModel {
        val vm = GregalViewModel(app)
        vm.attachPrefs(Prefs(app))
        vm.go(Screen.Company)
        vm.resetBackStackForTest()
        return vm
    }

    private fun drawer(lang: String): GregalViewModel {
        val vm = vm()
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    val screen by vm.screen.collectAsState()
                    GregalDrawerContent(vm, lang, screen, true, "", "", "", nav = { vm.go(it) }, close = {})
                }
            }
        }
        return vm
    }

    private fun settings(lang: String): GregalViewModel {
        val vm = vm()
        vm.setIdioma(lang)
        vm.go(Screen.Settings)
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal) {
                MaterialTheme(colorScheme = LightPal.scheme()) { SettingsScreen(vm) {} }
            }
        }
        return vm
    }

    // positionInRoot: boundsInRoot is clipped to 0 for rows scrolled out of the drawer.
    private fun top(text: String) = ui.onNodeWithText(text).fetchSemanticsNode().positionInRoot.y

    @Test fun `the drawer puts chats and projects before tools and pins Settings at the foot`() {
        drawer("ca")
        // La barra del mòbil deixa Avui i Feina al calaix.
        for (gone in listOf("Converses", "Totes les converses", "Tots els vents")) ui.onNodeWithText(gone).assertDoesNotExist()
        val order = listOf("Nova conversa", "Xats", "Avui", "Feina", "Projectes", "Automatitzacions", "Desat", "Espai de treball")
        val tops = order.map(::top)
        for (i in 1 until order.size) assertTrue("${order[i - 1]} above ${order[i]}: $tops", tops[i - 1] < tops[i])
        // Configuració is pinned at the foot: scrolling to the last space leaves it below, where it was.
        val settings = ui.onNodeWithContentDescription("Configuració").fetchSemanticsNode().boundsInRoot.top
        ui.onNodeWithText("Desat").performScrollTo()
        assertEquals(settings, ui.onNodeWithContentDescription("Configuració").fetchSemanticsNode().boundsInRoot.top)
        assertTrue(top("Desat") < settings)
    }

    @Test fun `Settings is one row that opens the settings page instead of unfolding`() {
        val vm = drawer("ca")
        ui.onNodeWithText("Configuració i més").assertDoesNotExist()
        ui.onAllNodesWithContentDescription("Configuració").assertCountEquals(1)
        ui.onNodeWithContentDescription("Configuració").performClick()
        ui.runOnIdle { assertEquals(Screen.Settings, vm.screen.value) }
        // El calaix no desplega la pàgina: el seu títol és el mateix nom que la fila
        // («Configuració»), i el recompte d'una sola de més amunt ja ho cobreix.
        ui.onNodeWithText(tr("ca", "app.computer.name")).assertDoesNotExist()
        ui.onNodeWithContentDescription("Configuració").assertIsSelected()
    }

    @Test fun `in English the drawer row says Settings`() {
        drawer("en")
        ui.onNodeWithText("Settings & more").assertDoesNotExist()
        ui.onNodeWithContentDescription("Settings").assertExists()
    }

    @Test fun `each section of the page has a name and a line and opens what the drawer opened`() {
        val vm = settings("ca")
        fun open(title: String, about: String) {
            ui.onNodeWithText(about).performScrollTo().assertExists()
            ui.onNodeWithText(title).performScrollTo().performClick()
        }
        // Google, a dalt de tot.
        ui.onNodeWithTag("google-card").assertExists()
        // Només el que necessita espai obre una pàgina, i Enrere torna aquí.
        for (page in listOf(PrefsPage.Models, PrefsPage.Palette, PrefsPage.Chats, PrefsPage.Appearance, PrefsPage.Briefing)) {
            val label = if (page == PrefsPage.Models) tr("ca", "app.prefs.model") else page.title("ca")
            ui.onNodeWithText(label).performScrollTo().performClick()
            ui.runOnIdle {
                assertEquals(Screen.Prefs, vm.screen.value)
                assertEquals(page, vm.prefsPage.value)
                assertTrue(vm.back())
                assertEquals(Screen.Settings, vm.screen.value)
            }
        }
        for ((title, about, panel) in listOf(
            Triple(tr("ca", "app.computer.name"), tr("ca", "app.settings.computerAbout"), "computer"),
            Triple(guideIntro("ca").first, tr("ca", "app.settings.guideAbout"), "guide"),
        )) {
            open(title, about)
            ui.runOnIdle {
                assertEquals(Screen.Company, vm.screen.value)
                assertEquals(panel, vm.ventsPanel.value)
                vm.back()
            }
        }
        // Els vents i Programar ja tenen lloc propi (la barra i el calaix): aquí no es repeteixen.
        ui.onNodeWithText(tr("ca", "app.vents.myWinds")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "app.nav.sectionCode")).assertDoesNotExist()
        // El servidor és aquí: canviar-lo torna a la pantalla de connexió.
        ui.onNodeWithText(tr("ca", "app.server.switch")).performScrollTo().performClick()
        ui.runOnIdle { assertEquals(Screen.Pairing, vm.screen.value) }
    }

    @Test fun `account and connection come first, with where Gregal works, then connected accounts and the rest`() {
        settings("ca")
        ui.onNodeWithTag("settings-place").assertExists()
        ui.onNodeWithText(tr("ca", "app.place.help")).assertExists()
        val order = listOf(tr("ca", "app.settings.accountSection"), tr("ca", "app.server.switch"), tr("ca", "app.settings.connected"), "Aparença", "App")
        val tops = order.map(::top)
        for (i in 1 until order.size) assertTrue("${order[i - 1]} above ${order[i]}: $tops", tops[i - 1] < tops[i])
    }

    @Test fun `one-tap settings are chosen on the page itself`() {
        val vm = settings("ca")
        ui.onNodeWithTag("settings-theme").performScrollTo()
        ui.onNodeWithText(tr("ca", "prefs.theme.light")).performClick()
        ui.onNodeWithTag("settings-perm").performScrollTo()
        ui.onNodeWithText(tr("ca", "app.perm.fullShort")).performClick()
        ui.onNodeWithText(tr("ca", "app.perm.fullHelp")).assertExists()
        ui.onNodeWithTag("app-version").performScrollTo().assertExists()
        ui.runOnIdle {
            assertEquals("clar", vm.tema.value)
            assertEquals(Screen.Settings, vm.screen.value)
        }
    }

    @Test fun `the preferences index is the settings page`() {
        val vm = vm()
        vm.openPreferences()
        assertEquals(Screen.Settings, vm.screen.value)
        vm.openPreferences(PrefsPage.Palette)
        assertEquals(Screen.Prefs, vm.screen.value)
        // Cap submenú: la pàgina torna directament a Configuració.
        assertTrue(vm.back())
        assertEquals(Screen.Settings, vm.screen.value)
    }

    @Test fun `back from every section returns to the settings page`() {
        val vm = vm()
        vm.go(Screen.Settings)
        vm.openPreferences(PrefsPage.General)
        assertTrue(vm.back())
        assertEquals(Screen.Settings, vm.screen.value)
        for (panel in listOf("computer", "guide", "directory")) {
            vm.openVentsPanel(panel)
            assertTrue(vm.back())
            assertEquals(panel, Screen.Settings, vm.screen.value)
            assertEquals(null, vm.ventsPanel.value)
        }
        // La portada tanca el panell sola quan el full o el directori es tanquen amb Enrere.
        vm.openVentsPanel("directory")
        vm.closeVentsPanel()
        assertEquals(Screen.Settings, vm.screen.value)
        vm.openVentsPanel("local")
        vm.go(Screen.Automatitzacions)
        assertTrue(vm.back())
        assertEquals(Screen.Settings, vm.screen.value)
        for (s in listOf(Screen.Chat, Screen.Sessions, Screen.Carpeta, Screen.Work)) {
            vm.go(s)
            assertTrue(vm.back())
            assertEquals(Screen.Settings, vm.screen.value)
        }
    }

    // Revisió: triar un vent a «Els meus vents» tanca el directori; això no és Enrere.
    @Test fun `opening a conversation from a section of the page stays in the conversation`() {
        val vm = vm()
        vm.go(Screen.Settings)
        vm.openVentsPanel("directory")
        vm.openVentsChat("wind:teca")
        vm.closeVentsPanel()
        assertEquals(Screen.Company, vm.screen.value)
        assertEquals("wind:teca", vm.ventsOpen.value)
    }

    @Test fun `a panel opened from the winds home still closes onto the winds home`() {
        val vm = vm()
        vm.openVentsPanel("directory")
        vm.closeVentsPanel()
        assertEquals(Screen.Company, vm.screen.value)
        assertEquals(null, vm.ventsPanel.value)
    }

    @Test fun `the page texts exist in Catalan and English`() {
        for (key in listOf("app.settings.title", "app.settings.prefsAbout", "app.settings.computerAbout", "app.settings.localAbout",
            "app.settings.guideAbout", "app.settings.myWindsAbout", "app.settings.codeAbout", "app.settings.codeWork")) {
            assertTrue(key, STR_APP_CA.containsKey(key) && STR_APP_EN.containsKey(key))
        }
        assertEquals("Configuració", tr("ca", "app.settings.title"))
        assertEquals("Settings", tr("en", "app.settings.title"))
    }
}
