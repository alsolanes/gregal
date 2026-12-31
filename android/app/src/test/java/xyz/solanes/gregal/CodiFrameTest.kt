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

/** El marc d'una conversa de Codi: la capçalera flotant, les pastilles i l'anell de context. */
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

    @Test fun theTopBarHasTheMenuTheProjectAndTheBranch() {
        var menu = 0
        var project = 0
        var fresh = 0
        ui.setContent {
            CodiTheme(CodiClar) {
                CodiTopBar("codi-demo", "master", "ca", onMenu = { menu++ }, onProject = { project++ },
                    onNew = { fresh++ }, onRewind = {}, onGithub = {})
            }
        }
        ui.onNodeWithText("codi-demo").assertIsDisplayed()
        ui.onNodeWithText("master").assertIsDisplayed()
        ui.onNodeWithContentDescription(tr("ca", "app.vents.back")).assertDoesNotExist()
        ui.onNodeWithTag("code-menu").performClick()
        ui.onNodeWithTag("code-project-pill").performClick()
        ui.onNodeWithTag("code-new").performClick()
        assertEquals(1, menu)
        assertEquals(1, project)
        assertEquals(1, fresh)
    }

    @Test fun theProjectPillOpensTheProjectSheetWithHomeAndChats() {
        val touched = mutableListOf<String>()
        val chat = SessionInfo("xat-1", 2, "", "El login falla", "", current = true, workspace = "/p/botiga")
        ui.setContent {
            CodiTheme(CodiClar) {
                CodiProjectBody("ca", "botiga", "main", listOf(chat),
                    onHome = { touched += "home" },
                    onChat = { touched += "chat " + it.name },
                    onMode = { touched += "mode " + it.name })
            }
        }
        ui.onNodeWithText("Portada de Codi").assertIsDisplayed()
        ui.onNodeWithTag("code-project-home").performClick()
        ui.onNodeWithTag("code-project-chat-xat-1").performClick()
        assertEquals(listOf("home", "chat xat-1"), touched)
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
