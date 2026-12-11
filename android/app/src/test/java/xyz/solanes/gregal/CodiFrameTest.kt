package xyz.solanes.gregal

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** El marc d'una conversa de Codi: la capçalera baixa, les pastilles i l'anell de context. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CodiFrameTest {
    @get:Rule val ui = createComposeRule()

    @Test fun thePermissionPillSaysItInWords() {
        assertEquals("Només lectura", permPillLabel("ca", "chat", "full"))
        assertEquals("Demana permís", permPillLabel("ca", "act", "ask"))
        assertEquals("Full auto", permPillLabel("en", "act", "full"))
    }

    @Test fun theTopBarHasBackTheProjectAndTheBranch() {
        var back = 0
        ui.setContent { CodiTheme(CodiClar) { CodiTopBar("codi-demo", "master", "ca", onBack = { back++ }, onNew = {}, onMore = {}) } }
        ui.onNodeWithText("codi-demo").assertIsDisplayed()
        ui.onNodeWithText("master").assertIsDisplayed()
        ui.onNodeWithContentDescription(tr("ca", "app.vents.back")).performClick()
        assertEquals(1, back)
    }

    @Test fun theContextRingOnlyShowsOnceItCounts() {
        ui.setContent { CodiTheme(CodiFosc) { ContextRing(used = 1_000, window = 100_000, lang = "ca") } }
        ui.onNodeWithTag("context-ring").assertDoesNotExist()
    }

    @Test fun aFullishContextShowsTheRing() {
        ui.setContent { CodiTheme(CodiFosc) { ContextRing(used = 60_000, window = 100_000, lang = "ca") } }
        ui.onNodeWithTag("context-ring").assertIsDisplayed()
    }
}
