package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/** «A fons» a l'Android: què fa cada agent al xat i el selector de models a Preferències. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class TempestaUiTest {
    @get:Rule val ui = createComposeRule()

    private fun show(content: @androidx.compose.runtime.Composable () -> Unit) = ui.setContent {
        CompositionLocalProvider(LocalPal provides LightPal) { MaterialTheme(colorScheme = LightPal.scheme()) { content() } }
    }

    @Test fun cadaAgentILaSintesiTenenSelectorAmbAutomatic() {
        val picked = mutableListOf<Pair<String, String>>()
        val chosen = mapOf("direct" to "", "sources" to "zen/glm-5.3-flash", "skeptic" to "", "synth" to "")
        show { TempestaModelsSection("ca", chosen, mapOf("zen" to listOf("glm-5.3-flash", "deepseek-v4.1-flash"))) { s, m -> picked += s to m } }
        listOf("Directe", "Fonts", "Advocat del diable", "Síntesi").forEach { ui.onNodeWithText(it).assertExists() }
        ui.onNodeWithText("Busca fonts oficials i actuals.").assertExists()
        ui.onAllNodesWithText("Automàtic").assertCountEquals(3)
        ui.onNodeWithTag("tempesta-model-direct").performClick()
        ui.onNodeWithText("zen/deepseek-v4.1-flash").performClick()
        ui.onNodeWithTag("tempesta-model-sources").performClick()
        ui.onNodeWithTag("tempesta-option-auto").performClick()
        assertEquals(listOf("direct" to "zen/deepseek-v4.1-flash", "sources" to ""), picked)
    }

    /** Amb equip: un model per al pla (el cap) i un per a la feina (els treballadors). */
    @Test fun ambEquipTriaElModelDelPlaIElDeLaFeina() {
        val picked = mutableListOf<Pair<String, String>>()
        val chosen = mapOf("chief" to "zen/glm-5.3-flash", "worker" to "")
        show {
            TempestaModelsSection("ca", chosen, mapOf("zen" to listOf("glm-5.3-flash", "deepseek-v4.1-flash")),
                slots = GabinetModels.SLOTS, keys = "app.gabinet", tags = "gabinet") { s, m -> picked += s to m }
        }
        listOf("Pla i revisió", "Feina").forEach { ui.onNodeWithText(it).assertExists() }
        ui.onNodeWithText("Cada treballador fa la seva part. Hi va bé un model ràpid.").assertExists()
        ui.onNodeWithTag("gabinet-model-worker").performClick()
        ui.onNodeWithText("zen/deepseek-v4.1-flash").performClick()
        ui.onNodeWithTag("gabinet-model-chief").performClick()
        ui.onNodeWithTag("gabinet-option-auto").performClick()
        assertEquals(listOf("worker" to "zen/deepseek-v4.1-flash", "chief" to ""), picked)
        assertEquals(mapOf("chief" to "zen/x", "worker" to ""), GabinetModels.parse("""{"models":{"chief":"zen/x","direct":"zen/y"}}"""))
    }
}
