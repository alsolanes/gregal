package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.json.JSONArray
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h800dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ProfileNoticeTest {
    @get:Rule val ui = createComposeRule()

    @Test fun partialSelectionPreservesHiddenRowsAndLearnedOnlyAddsVisibleSkills() {
        val selected = androidx.compose.runtime.mutableStateOf(setOf(0, 2))
        val filter = androidx.compose.runtime.mutableStateOf(listOf(0, 1))
        ui.setContent { CompositionLocalProvider(LocalPal provides LightPal) {
            MaterialTheme {
                ImportSelection("ca", filter.value, selected.value, setOf(0, 2)) { selected.value = it }
            }
        } }
        ui.onNodeWithText("Visibles · 1 de 2").assert(SemanticsMatcher.expectValue(
            androidx.compose.ui.semantics.SemanticsProperties.ToggleableState,
            androidx.compose.ui.state.ToggleableState.Indeterminate
        )).performClick()
        ui.onNodeWithText("Visibles · 2 de 2").assertIsOn().performClick()
        ui.onNodeWithText("Visibles · 0 de 2").assertIsOff()
        ui.runOnIdle { assertEquals(setOf(2), selected.value) }
        ui.onNodeWithText("Desmarca-ho tot").performClick()
        ui.onNodeWithText("Tria les apreses").performClick()
        ui.runOnIdle {
            assertEquals(setOf(0), selected.value)
            filter.value = emptyList()
        }
        ui.onNodeWithText("Visibles · 0 de 0").assertIsNotEnabled()
        ui.onNodeWithText("Desmarca-ho tot").performClick()
        ui.runOnIdle { assertTrue(selected.value.isEmpty()) }
    }

    @Test fun onlyAReceiptLinksAnAgentAndNoticingNeverReadsSkills() {
        val profiles = ProfileOffers()
        profiles.load(JSONArray("""[
           {"ID":"ada","Name":"ada","Label":"Hermes · ada","Revision":"a","Count":1},
           {"ID":"iris","Name":"iris","Label":"Hermes · iris","Revision":"i","Count":5,"Wind":"nord"},
           {"ID":"m","Name":"Mar","Label":"Hermes · Mar","Revision":"m","Count":0},null,{}
        ]"""))
        var opened: AgentOffer? = null
        ui.setContent { CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = LightPal.scheme()) {
                ProfileNotice(Conn("localhost", "1", ""), "ca", profiles, listOf(
                    Wind("nord","Nord","#123456",""), Wind("ada","Ada","#123456","")
                )) { opened = it }
            }
        } }
        ui.onNodeWithText("Hi ha canvis al perfil vinculat a Nord.").assertExists()
        ui.onNodeWithText("Crea un vent").assertDoesNotExist()
        ui.onNodeWithText("Revisa les skills").performClick()
        ui.runOnIdle {
            assertEquals("nord", opened?.linked)
            assertFalse(requireNotNull(opened).create)
            opened = null
        }
        ui.onNodeWithContentDescription("Següent perfil · 1 de 3").performClick()
        ui.onNodeWithText("1 skill disponible. Ja tens un vent anomenat Ada.").assertExists()
        ui.onNodeWithText("Crea un vent").assertExists()
        ui.onNodeWithText("Importa skills").performClick()
        ui.runOnIdle {
            assertEquals("", opened?.linked)
            assertEquals("ada", opened?.id)
            assertFalse(requireNotNull(opened).create)
            val actual = requireNotNull(profiles.current)
            profiles.dismissed(actual.copy(revision = "old"))
            assertEquals(3, profiles.size)
            profiles.dismissed(actual)
        }
        ui.onNodeWithContentDescription("Següent perfil · 2 de 2").assertExists()
        ui.onNodeWithText("Importa skills").assertDoesNotExist()
        ui.onNodeWithText("Crea un vent").performClick()
        ui.runOnIdle { assertTrue(requireNotNull(opened).create) }
    }
}
