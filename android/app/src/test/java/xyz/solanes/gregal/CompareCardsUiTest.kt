package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** Les comparacions com a fitxes horitzontals (CompareCards.kt): fila amb imant o pàgines per lliscar. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h2000dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CompareCardsUiTest {
    @get:Rule val ui = createComposeRule()
    private val fence = "```"

    private val two = """{"title":"Node o Deno","items":[
        {"name":"Node.js","facts":{"Preu":"Gratuït, de codi obert i amb una comunitat enorme que el manté des de fa anys","Tipus":"Runtime"}},
        {"name":"Deno","facts":{"Preu":"Gratuït","Tipus":"Runtime"},"pick":true}],"verdict":"Deno per començar de zero."}"""

    private val six = """{"title":"Llums","items":[${listOf("Aplic", "Bombeta", "Candela", "Disc", "Espelma", "Fanal")
        .joinToString(",") { """{"name":"$it","facts":{"Llum":"$it lm"}}""" }}],"verdict":"Totes fan llum."}"""

    private val parties = """{"title":"Programes electorals","items":[
        {"name":"Partit Blau","images":["https://e.invalid/blau-logo.png","https://e.invalid/blau-cap.jpg"],"url":"https://blau.example/programa","points":["Habitatge públic","Menys impostos a la feina","Més trens de rodalies"]},
        {"name":"Partit Verd","images":["https://e.invalid/verd.png"],"points":["Energia solar als terrats","Transport gratuït","Escola de 0 a 3 anys"]},
        {"name":"Partit Groc","points":["Sanitat sense llistes d'espera","Policia de proximitat","Turisme amb límits"]}],
        "verdict":"Resum de cada programa a partir de les seves fonts.","sources":[{"name":"Blau","url":"https://blau.example/programa"}]}"""

    private fun block(json: String) = "Aquí ho tens:\n\n${fence}gregal-compare\n$json\n$fence\n"

    private fun show(motion: Boolean = false, pal: GregalPalette = DarkPal, content: @Composable () -> Unit) {
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides motion, LocalPal provides pal) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Box(Modifier.fillMaxWidth().background(pal.surface).testTag("shot")) { content() }
                }
            }
        }
    }

    private fun card(json: String) = (richBlocks(block(json)).filterIsInstance<Rich.Card>().single().card as RichCard.Compare)

    @Test fun partiesSwipeOneCardPerPageWithDots() {
        show { RichCardBlock(card(parties), Sea, "ca") }
        ui.onNodeWithTag("compare-pager").assertExists()
        ui.onNodeWithTag("compare-row").assertDoesNotExist()
        val dots = ui.onAllNodesWithTag("compare-dot")
        dots.assertCountEquals(3)
        dots[0].assertIsSelected()
        ui.onNodeWithText("Habitatge públic").assertIsDisplayed()
        ui.onNodeWithTag("compare-pager").performTouchInput { swipeLeft() }
        ui.waitForIdle()
        dots[1].assertIsSelected()
        ui.onNodeWithText("Energia solar als terrats").assertIsDisplayed()
        ui.onNodeWithTag("compare-pager").performTouchInput { swipeLeft() }
        ui.waitForIdle()
        dots[2].assertIsSelected()
        ui.onNodeWithText("Turisme amb límits").assertIsDisplayed()
        ui.onNodeWithTag("compare-pager").performTouchInput { swipeRight() }
        ui.waitForIdle()
        dots[1].assertIsSelected()
        // Un toc a un punt hi porta.
        dots[0].performClick()
        ui.waitForIdle()
        dots[0].assertIsSelected()
        ui.onNodeWithText("Resum de cada programa a partir de les seves fonts.").assertIsDisplayed()
        ui.onNodeWithTag("compare-pick").assertDoesNotExist()
    }

    @Test fun aCodeChatAnswerShowsTheRow() {
        show { AssistantResponse(block(two), "ca") }
        ui.onNodeWithTag("compare-row").assertExists()
        ui.onNodeWithText("Deno").assertIsDisplayed()
    }
}
