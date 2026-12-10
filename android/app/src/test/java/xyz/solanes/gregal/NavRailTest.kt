package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.content.Context
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** En ample, la barra d'icones de 52 px a l'esquerra fa de barra de baix. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w900dp-h700dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class NavRailTest {
    @get:Rule val ui = createComposeRule()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    @Before fun clean() {
        app.getSharedPreferences("gregal", Context.MODE_PRIVATE).edit().clear().commit()
    }

    private val picked = mutableListOf<String>()
    private val fallback = mutableListOf<String>()
    private var settings = 0

    /** Una pantalla amb barra de baix (com Inici o Feina) o sense (com Notes). */
    private fun frame(withBar: () -> Boolean) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    WideNavFrame("ca", onSelect = { fallback += it }, onSettings = { settings++ }) {
                        if (withBar()) GregalBottomBar("ca", NavDest.Work, onSelect = { picked += it }, work = 3, unread = 2)
                    }
                }
            }
        }
    }

    @Test fun onAWideScreenTheRailReplacesTheBottomBar() {
        frame { true }
        ui.onNodeWithTag("nav-rail").assertExists()
        ui.onNodeWithTag("bottom-bar").assertDoesNotExist()
        NavDest.all.forEach { ui.onNodeWithTag("rail-$it").assertExists() }
        ui.onNodeWithContentDescription("Feina").assertIsSelected()
        ui.onNodeWithContentDescription("Inici").assertIsNotSelected()
    }

    @Test fun theRailCarriesTheScreensBadgesAndActions() {
        frame { true }
        ui.onNodeWithTag("rail-badge-work", useUnmergedTree = true).assertExists()
        ui.onNodeWithTag("rail-badge-chats", useUnmergedTree = true).assertExists()
        ui.onNodeWithTag("rail-badge-today", useUnmergedTree = true).assertDoesNotExist()
        ui.onNodeWithContentDescription("Xats").performClick()
        ui.runOnIdle { assertEquals(listOf("chats"), picked); assertEquals(emptyList<String>(), fallback) }
    }

    @Test fun settingsIsAtTheFootOfTheRail() {
        frame { true }
        ui.onNodeWithTag("rail-settings").performClick()
        ui.runOnIdle { assertEquals(1, settings) }
    }

    @Test fun onAScreenWithoutABarTheRailStaysAndGoesToTheDestination() {
        var bar by mutableStateOf(true)
        frame { bar }
        ui.runOnIdle { bar = false }
        ui.onNodeWithTag("nav-rail").assertExists()
        ui.onNodeWithContentDescription("Feina").assertIsNotSelected()
        ui.onNodeWithContentDescription("Avui").performClick()
        ui.runOnIdle { assertEquals(listOf("today"), fallback); assertEquals(emptyList<String>(), picked) }
    }

    @Test @Config(qualifiers = "w393dp-h800dp") fun onANarrowScreenTheBottomBarStays() {
        frame { true }
        ui.onNodeWithTag("bottom-bar").assertExists()
        ui.onNodeWithTag("nav-rail").assertDoesNotExist()
    }
}
