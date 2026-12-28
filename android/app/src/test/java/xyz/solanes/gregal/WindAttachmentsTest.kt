package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.text.input.TextFieldValue
import kotlinx.coroutines.Job
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode

class WindAttachmentsTest {
    private val key = "ada" to "a1"
    private val other = "ada" to "a2"

    @Test fun aLateImageAndDocumentCanOnlyBeConsumedByTheirOriginalThread() {
        val store = ThreadDrafts()
        val files = store.files
        lateinit var photo: (String?) -> Unit
        lateinit var document: (String?) -> Unit
        files.launch("pick", key)
        assertEquals(key, files.picked("pick"))
        assertNull(files.picked("pick"))
        files.add(key, true) { photo = it; Job() }
        files.add(key, false) { document = it; Job() }
        store.save("ada", "a1", TextFieldValue(""))
        assertEquals("a1", store.snapshot().single().thread)
        document("note.pdf")
        photo("![x](gregal-image:photo-1) @pic.jpg")
        assertNull(files.consume(other, "untouched"))
        assertNull(files.consume("" to "group:a1", "untouched"))
        assertEquals("![x](gregal-image:photo-1) @pic.jpg Only here @note.pdf ", files.consume(key, "Only here"))
        assertNull(files.consume(key, "again"))
        assertTrue(store.snapshot().isEmpty())
    }

    @Test fun removingAThreadOrDisconnectingAbortsPendingWorkAndForgetsThePicker() {
        val store = ThreadDrafts()
        val files = store.files
        val active = Job()
        val untouched = Job()
        lateinit var photo: (String?) -> Unit
        files.launch("pick", key)
        files.add(key, true) { photo = it; active }
        files.add(other, false) { untouched }
        store.remove("ada", "a1")
        assertTrue(active.isCancelled)
        assertFalse(untouched.isCancelled)
        assertNull(files.picked("pick"))
        photo("too late")
        assertNull(files.consume(key, ""))
        files.launch("pick", other)
        files.clear()
        assertTrue(untouched.isCancelled)
        assertNull(files.picked("pick"))
        assertTrue(files.threads().isEmpty())
    }
}

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@org.robolectric.annotation.GraphicsMode(org.robolectric.annotation.GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WindAttachmentStatusTest {
    @get:Rule val ui = createComposeRule()

    @Test fun homeWaitsForAFileAndOffersAnExplicitWayOutOnFailure() {
        val files = WindAttachments()
        val home = "" to "home"
        val controls = AttachmentActions(files, home, {}, {})
        val text = mutableStateOf("Notes")
        var sent = ""
        lateinit var done: (String?) -> Unit
        ui.setContent { CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = LightPal.scheme()) {
                VentsOpening("ca", "Iris", text.value, { text.value = it }, false,
                    onPhoto = controls.photo, onDoc = controls.document, attachments = controls,
                    onSend = { sent = it }, halo = false)
            }
        } }
        ui.onNodeWithTag("ask-attach").assertExists()
        ui.runOnIdle { files.add(home, true) { done = it; Job() } }
        ui.onNodeWithTag("ask-send").assertIsNotEnabled()
        ui.onNodeWithText("Pujant la foto…").assertExists()
        ui.runOnIdle { done(null) }
        ui.onNodeWithText("No s’ha pogut pujar").assertExists()
        ui.onNodeWithTag("ask-send").assertIsNotEnabled()
        ui.onNodeWithText("Treu el fitxer").performClick()
        ui.onNodeWithTag("ask-send").assertIsEnabled().performClick()
        ui.runOnIdle { assertEquals("Notes", sent) }
    }
}
