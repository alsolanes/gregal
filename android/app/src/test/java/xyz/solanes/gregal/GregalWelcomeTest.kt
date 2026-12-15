package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.TextFieldValue
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp")
class GregalWelcomeTest {
    @get:Rule val ui = createComposeRule()

    @Test fun startFromAnIdeaThenEditIt() {
        var draft by mutableStateOf("")
        ui.setContent {
            MaterialTheme {
                if (draft.isEmpty()) GregalWelcome("ca", Color.Yellow, {}) { draft = it }
                else GregalDraftGuide("ca", draft, Modifier) {}
            }
        }
        for (idea in gregalStarters(false)) {
            ui.onNodeWithTag("gregal-starter-" + idea.key).assertIsDisplayed().performClick()
            ui.onNodeWithTag("draft-guide").assertIsDisplayed()
            ui.onNodeWithTag("gregal-welcome").assertDoesNotExist()
            ui.runOnIdle {
                assertEquals(idea.draft, draft)
                assertTrue(draft.endsWith(' '))
                draft += "una prova"
            }
            ui.onNodeWithText(idea.label).assertIsDisplayed()
            ui.runOnIdle { draft = "" }
        }
    }

    @Test fun openingAnotherThreadNeverReplacesOrDuplicatesAnUnsentDraft() {
        val store = ThreadDrafts()
        val g = Wind("gregal", "Gregal", "#0a7777", "Vent")
        val field = TextFieldValue("La fira de llibres", TextRange(4))
        store.save(g.id, "nou", field, 1234)
        val empty = withThreadDrafts(emptyList(), store.snapshot(), listOf(g), "ca") { "nou" }
        assertEquals(1, empty.size)
        assertTrue(empty.single().draft)
        assertEquals("wind:gregal", empty.single().key)
        assertEquals("Esborrany · La fira de llibres", empty.single().preview)
        val thread = WindThread(g.id, "nou", "Web del barri")
        val older = topicInbox(emptyList(), listOf(thread), listOf(g), "") { "altre" }
        val decorated = withThreadDrafts(older, store.snapshot(), listOf(g), "ca") { "altre" }
        assertEquals(1, decorated.size)
        assertEquals(thread, decorated.single().history)
        assertEquals("Web del barri", decorated.single().title)
        assertEquals(field, store.read(g.id, "nou"))
        assertNull(store.read(g.id, "altre"))
        assertNull(store.read("ponent", "nou"))
        store.save(g.id, "nou", field.copy(selection = TextRange(1)), 2345)
        assertEquals(1234L, store.snapshot().single().at)
        store.save(g.id, "nou", TextFieldValue(""), 2346)
        assertTrue(store.snapshot().isEmpty())
    }
}
