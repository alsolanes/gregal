package xyz.solanes.gregal

import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onAllNodesWithTag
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

/** La portada de Codi: cada toc porta on diu. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class CodiHomeUiTest {
    @get:Rule val ui = createComposeRule()

    private val touched = mutableListOf<String>()

    private fun show() = ui.setContent {
        val chats = listOf(SessionInfo("a", 2, "", "El login falla", "", workspace = "/p/botiga"),
            SessionInfo("b", 2, "", "Formulari", "", workspace = "/p/web"))
        CompositionLocalProvider(LocalPal provides CodiClar) {
            CodiHome("ca", codiProjects(chats, emptyList(), "/p/botiga"), "main", false,
                { touched += "projecte " + it.name }, { touched += "xat " + it.name }, { touched += "carpeta" })
        }
    }

    @Test fun tappingAChatResumesIt() {
        show()
        ui.onNodeWithText("Formulari").performClick()
        assertEquals(listOf("xat b"), touched)
    }

    @Test fun tappingAProjectOpensItAndTheLastRowOpensAFolder() {
        show()
        ui.onNodeWithTag("codi-project-web").performClick()
        ui.onNodeWithTag("codi-folder").performClick()
        assertEquals(listOf("projecte web", "carpeta"), touched)
    }

    @Test fun aProjectIconReplacesTheFolder() {
        val chats = listOf(SessionInfo("a", 2, "", "El login falla", "", workspace = "/p/botiga"))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides CodiClar) {
                CodiHome("ca", codiProjects(chats, emptyList(), "/p/botiga"), "main", false,
                    {}, {}, {}, icons = mapOf("/p/botiga" to ImageBitmap(1, 1)))
            }
        }
        assertEquals(1, ui.onAllNodesWithTag("project-icon", useUnmergedTree = true).fetchSemanticsNodes().size)
    }
}
