package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** 2026-12: Google a dalt de Configuració, cap submenú sota Configuració i una benvinguda d'un sol vent. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class SimpleSettingsTest {
    @get:Rule val ui = createComposeRule()

    private fun show(content: @androidx.compose.runtime.Composable () -> Unit) = ui.setContent {
        CompositionLocalProvider(LocalPal provides LightPal) { MaterialTheme(colorScheme = LightPal.scheme()) { content() } }
    }

    private val offered = ConnexionsState(catalogue = listOf(ConnexioCatalogue("google", "google", "oauth", available = true)), loaded = true)

    @Test fun withoutAnAccountGoogleIsOneButton() {
        var connects = 0
        show { GoogleCardContent("ca", offered, "", Modifier, onNoGoogle = {}, onConnect = { connects++ }) { _, _ -> } }
        ui.onNodeWithText("Connecta amb Google").assertIsDisplayed()
        ui.onNodeWithTag("google-connect").performClick()
        assertEquals(1, connects)
    }

    @Test fun connectedItSaysWhichAccountAndWhatItMayDo() {
        val acc = ConnexioItem("con-g", "google", "google", "anna@example.org", "connected",
            capabilities = listOf("read"), allowed = listOf("read"), effective = listOf("read"))
        val actions = mutableListOf<String>()
        show { GoogleCardContent("ca", offered.copy(items = listOf(acc)), "", Modifier, onNoGoogle = {}, onConnect = {}) { _, a -> actions += a } }
        ui.onNodeWithText("anna@example.org").assertIsDisplayed()
        ui.onNodeWithText("Pot llegir").assertIsDisplayed()
        ui.onNodeWithTag("google-connect").assertDoesNotExist()
        ui.onNodeWithTag("google-grantActions").performClick()
        ui.onNodeWithTag("google-disconnect").performClick()
        assertEquals(listOf("grantActions", "disconnect"), actions)
    }

    @Test fun aServerWithoutGoogleSaysWhatIsMissingAndTheWayWithout() {
        var without = 0
        show { GoogleCardContent("ca", ConnexionsState(loaded = true), "", Modifier, onNoGoogle = { without++ }, onConnect = {}) { _, _ -> } }
        ui.onNodeWithTag("google-connect").assertDoesNotExist()
        ui.onNodeWithTag("google-none").performClick()
        assertEquals(1, without)
    }

    @Test fun onThisDeviceGoogleAsksToConnectTheServerNotToConfigureAnything() {
        var server = 0
        show { GoogleCardContent("ca", ConnexionsState(loaded = true), "", Modifier, onNoGoogle = {}, onConnect = {}, onConnectServer = { server++ }) { _, _ -> } }
        ui.onNodeWithText("Google es connecta al teu servidor", substring = true).assertIsDisplayed()
        ui.onNodeWithText("client_id", substring = true).assertDoesNotExist()
        ui.onNodeWithTag("google-none").assertDoesNotExist()
        ui.onNodeWithTag("google-server").performClick()
        assertEquals(1, server)
    }

    @Test fun everyPageIsOneStepFromConfiguracio() {
        val deeper = PrefsPage.entries.filter { it != PrefsPage.Index && it.parent != PrefsPage.Index }
        assertEquals("only the calendar and email without Google go one level further", setOf(PrefsPage.Calendar, PrefsPage.Mail), deeper.toSet())
        assertTrue(deeper.all { it.parent.parent == PrefsPage.Index })
    }

    @Test fun theWelcomeIsOneWindThatHopsInAndCanBeSkipped() {
        var done = 0
        ui.mainClock.autoAdvance = false
        show { CompositionLocalProvider(LocalWindMotion provides true) { FolkIntro("ca", play = true, onDone = { done++ }) } }
        ui.mainClock.advanceTimeByFrame()
        ui.onNodeWithTag("folk-intro").assertExists()
        ui.onNodeWithTag("folk-intro-skip").assertExists()
        ui.mainClock.advanceTimeBy(3_000)
        ui.waitForIdle()
        assertEquals("about a second and a half, then what follows", 1, done)
        ui.onNodeWithTag("folk-intro-skip").assertDoesNotExist()
    }

    @Test fun withoutMotionTheWelcomeStandsStillAndMovesOn() {
        var done = 0
        show { FolkIntro("ca", play = false, onDone = { done++ }) }
        ui.waitForIdle()
        assertEquals(1, done)
        ui.onNodeWithTag("folk-intro-skip").assertDoesNotExist()
    }
}
