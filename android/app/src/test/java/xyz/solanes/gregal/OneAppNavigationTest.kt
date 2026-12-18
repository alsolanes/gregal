package xyz.solanes.gregal

import android.app.Application
import android.content.Context
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/**
 * Una sola app amb selector Codi i Vents. La portada (Inici) és l'arrel,
 * una conversa de Codi s'obre a sobre del que hi havia i Enrere hi torna, i
 * hi ha un sol calaix, amb la carpeta de treball a la vista.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h1600dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class OneAppNavigationTest {
    @get:Rule val ui = createComposeRule()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    @Before fun clean() {
        app.getSharedPreferences("gregal", Context.MODE_PRIVATE).edit().clear().commit()
    }

    private fun vm(): GregalViewModel = GregalViewModel(app).also {
        it.attachPrefs(Prefs(app))
        it.setIdioma("ca")
        it.setConn(Conn("127.0.0.1", "9", ""))
    }

    private fun drawer(vm: GregalViewModel, project: String = "gregal") {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    val screen by vm.screen.collectAsState()
                    GregalDrawerContent(vm, "ca", screen, false, "casa:8097", project, "main", nav = { vm.go(it) }, close = {})
                }
            }
        }
    }

    @Test fun oneDrawerSwitchesBetweenWindsAndCode() {
        val vm = vm()
        drawer(vm)
        ui.onAllNodes(SemanticsMatcher.expectValue(SemanticsProperties.Role, Role.Tab)).assertCountEquals(2)
        val code = ui.onNodeWithText(tr("ca", "app.mode.code"))
        val winds = ui.onNodeWithText(tr("ca", "app.mode.vents"))
        code.performClick()
        code.assertIsSelected()
        ui.runOnIdle { assertEquals(Screen.Chat, vm.screen.value) }
        winds.performClick()
        winds.assertIsSelected()
        ui.runOnIdle { assertEquals(Screen.Company, vm.screen.value) }
        ui.onNodeWithText("Gregal Vents").assertDoesNotExist()
        ui.onNodeWithText("Gregal").assertExists()
    }

    @Test fun theWorkingFolderIsAlwaysInTheDrawerAndOpensTheFolderPicker() {
        val vm = vm()
        drawer(vm)
        ui.onNodeWithTag("drawer-folder").assertExists().performClick()
        ui.runOnIdle { assertEquals(Screen.Carpeta, vm.screen.value) }
    }

    @Test fun exploreIsInTheDrawerAndOpensOnTheHome() {
        val vm = vm()
        vm.go(Screen.Notes)
        drawer(vm)
        ui.onNodeWithText(ventsCopy("ca", "explore")).performScrollTo().performClick()
        ui.runOnIdle {
            assertEquals(Screen.Company, vm.screen.value)
            assertEquals("explore", vm.ventsPanel.value)
        }
    }

    @Test fun settingsIsOneRowAtTheFoot() {
        val vm = vm()
        drawer(vm)
        ui.onAllNodesWithContentDescription(tr("ca", "app.settings.title")).assertCountEquals(1)
        ui.onNodeWithContentDescription(tr("ca", "app.settings.title")).performClick()
        ui.runOnIdle { assertEquals(Screen.Settings, vm.screen.value) }
    }

    @Test fun theHomeIsTheOnlyRoot() {
        val vm = vm()
        vm.go(Screen.Company)
        vm.go(Screen.Chat)
        vm.resetBackStackForTest()
        assertTrue(vm.back())
        assertEquals(Screen.Company, vm.screen.value)
        assertFalse(vm.back())
    }

    @Test fun backWalksBackThroughCodeScreensToTheHome() {
        val vm = vm()
        vm.go(Screen.Company)
        vm.go(Screen.Sessions)
        vm.go(Screen.Chat)
        assertTrue(vm.back())
        assertEquals(Screen.Sessions, vm.screen.value)
        assertTrue(vm.back())
        assertEquals(Screen.Company, vm.screen.value)
    }

    @Test fun aTabFromTheCodeChatGoesHomeWithThatPartOpen() {
        val vm = vm()
        vm.go(Screen.Company)
        vm.go(Screen.Chat)
        vm.openTab(NavDest.Today)
        assertEquals(Screen.Company, vm.screen.value)
        assertEquals("today", vm.ventsPanel.value)
        assertEquals(emptyList<Screen>(), vm.backStack.value)
    }

    @Test fun theWindsTabOpensTheDirectory() {
        val vm = vm()
        vm.go(Screen.Chat)
        vm.openTab(NavDest.Winds)
        assertEquals(Screen.Company, vm.screen.value)
        assertEquals("directory", vm.ventsPanel.value)
    }

    @Test fun theHomeTabClosesPanelsAndAnOpenConversation() {
        val vm = vm()
        vm.openVentsChat("wind:mestral")
        vm.go(Screen.Chat)
        vm.openTab(NavDest.Home)
        assertEquals(Screen.Company, vm.screen.value)
        // Una petició d'un sol cop: la portada torna a Inici (la pestanya desada era una altra) i la buida.
        assertEquals("home", vm.ventsPanel.value)
        assertNull(vm.ventsOpen.value)
    }

    // Codi ja no és un mode: programar obre la carpeta damunt d'un xat amb un vent.
    @Test fun theCodeTabOpensTheFolderOverAWindChat() {
        val vm = vm()
        vm.go(Screen.Company)
        vm.openTab(NavDest.Code)
        assertEquals(Screen.Carpeta, vm.screen.value)
        assertTrue(vm.back())
        assertEquals(Screen.Company, vm.screen.value)
    }

    // Qui venia del mode Codi (simpleVents=false, l'última pantalla de Codi
    // desada) ara també comença a la portada.
    @Test fun oldModePreferencesAreIgnored() {
        app.getSharedPreferences("gregal", Context.MODE_PRIVATE).edit()
            .putBoolean("simpleVents", false).putString("lastCodeScreen", "Sessions").commit()
        val vm = vm()
        assertEquals(Screen.Company, vm.landing())
        vm.go(Screen.Company)
        assertFalse(vm.back())
    }
}
