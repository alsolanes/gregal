package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.assertIsNotEnabled
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.longClick
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.performSemanticsAction
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.text.input.TextFieldValue
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/**
 * Al xat d'un vent es pot triar qui respon (com a OpenCode al mòbil), sense tocar el model per
 * defecte; els enllaços crus s'obren i el codi es copia d'un toc.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class VentsChatModelTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    private fun show(content: @Composable () -> Unit) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) { content() }
            }
        }
    }

    @Test fun thinkingIsScopedToThreadAndAccount() {
        val conn = Conn("example.org", "443", "demo", "a")
        val choice = WindThinking(app, conn, "gregal", "s1")
        choice.set("high")
        assertEquals("high", WindThinking(app, conn, "gregal", "s1").read())
        assertEquals("default", WindThinking(app, conn, "gregal", "s2").read())
        assertEquals("default", WindThinking(app, conn.copy(user = "b"), "gregal", "s1").read())
        choice.set("default")
        assertEquals("default", choice.read())
    }

    @Test fun cycleIsPerModelButLevelIsPerThread() {
        val conn = Conn("example.org", "443", "demo", "alex")
        val levels = listOf("default", "auto", "no", "low", "medium", "high", "max")
        val visible = listOf("default", "low", "high", "max")
        val one = WindThinking(app, conn, "gregal", "s1", "p/a")
        val two = WindThinking(app, conn, "gregal", "s2", "p/a")
        val other = WindThinking(app, conn, "gregal", "s1", "p/b")
        val user = WindThinking(app, conn.copy(user = "b"), "gregal", "s1", "p/a")
        one.set("medium")
        other.set("high")
        two.set("low")
        one.saveCycle(levels, visible.toSet())
        assertEquals(visible, two.cycle(levels))
        assertEquals(levels, other.cycle(levels))
        assertEquals(levels, user.cycle(levels))
        assertEquals("default", one.read())
        assertEquals("high", other.read())
        assertEquals(listOf("default", "no"), one.cycle(listOf("default", "no")))
        one.set("max")
        one.clearThread()
        assertEquals("default", one.read())
        assertEquals("default", other.read())
        assertEquals("low", two.read())
        assertEquals(visible, one.cycle(levels))
    }

    @Test fun longPressEditsTheCycleWithoutAdvancing() {
        val all = listOf("default", "low", "max")
        var visible by mutableStateOf(all)
        var level by mutableStateOf("default")
        var edit by mutableStateOf(false)
        show {
            ThinkingButton("ca", level, visible, Sea, { level = it }, { edit = true })
            if (edit) ThinkingCycleDialog("ca", "Model", all, visible, { edit = false }) { selected ->
                visible = all.filter { it in selected }
                edit = false
            }
        }
        val bulb = ui.onNodeWithTag("vents-thinking-chip")
        bulb.performTouchInput { longClick() }
        ui.runOnIdle { assertEquals("default", level) }
        ui.onNodeWithTag("thinking-option-low").performClick()
        ui.onNodeWithTag("thinking-option-max").performClick()
        ui.onNodeWithTag("thinking-save").assertIsNotEnabled()
        ui.onNodeWithTag("thinking-option-max").performClick()
        ui.onNodeWithTag("thinking-save").performClick()
        bulb.performClick()
        ui.runOnIdle { assertEquals("max", level) }
        bulb.performClick()
        ui.runOnIdle { assertEquals("default", level) }
    }

    @Test fun ordersAdvertisedEffortsWithoutAddingUnsupportedOnes() {
        val meta = parseModelMeta("""{"vents_think_options":{"p/a":["max","unknown","default","high","low","low"]}}""")
        assertEquals(listOf("default", "low", "high", "max"), meta.windThinking["p/a"])
    }

    @Test fun bulbOnlyShowsIncreasingEffortForExplicitLevels() {
        assertEquals(listOf(0, 1, 3, 5, 7), listOf("no", "low", "medium", "high", "max").map(::thinkingRays))
        for (level in listOf("default", "auto", "unknown")) assertEquals(0, thinkingRays(level))
    }

    @Test fun onlyAdvertisedThinkingLevelsAreOffered() {
        val meta = parseModelMeta("""{"vents_think_options":{"p/a":["default","auto","high"],"p/b":null}}""")
        assertTrue("p/b" !in meta.windThinking)
        assertTrue(parseModelMeta("{}").windThinking.isEmpty())
        var level by androidx.compose.runtime.mutableStateOf("default")
        show {
            VentsComposer("ca", TextFieldValue("Hola"), {}, "Escriu", true,
                modelLabel = "Model Pro", onModel = {}, onAttachDoc = {},
                thinkOptions = meta.windThinking.getValue("p/a"), think = level, onThink = { level = it }) {}
        }
        val button = ui.onNodeWithTag("vents-thinking-chip")
        val model = ui.onNodeWithTag("vents-model-chip").fetchSemanticsNode().boundsInRoot
        val bulb = button.fetchSemanticsNode().boundsInRoot
        assertTrue(model.right <= bulb.left && model.top == bulb.top)
        val feedback = ui.onNodeWithTag("vents-thinking-feedback")
        feedback.assertDoesNotExist()
        for (next in listOf("auto", "high", "default")) {
            button.performClick()
            ui.runOnIdle { assertEquals(next, level) }
            feedback.assertTextEquals(tr("ca", "app.think.$next"))
        }
        ui.mainClock.advanceTimeBy(1500)
        feedback.assertDoesNotExist()
    }

    @Test fun `the chat request carries the picked model only when there is one`() {
        assertFalse(JSONObject(WindRequests.chat("xaloc", "hola")).has("model"))
        assertEquals("zen/fast", JSONObject(WindRequests.chat("xaloc", "hola", model = "zen/fast")).getString("model"))
    }

    @Test fun `a bare address in a reply is a link`() {
        val segs = parseInline("Mira https://example.org/guia, i ja està.")
        val link = segs.filterIsInstance<Seg.Link>().single()
        assertEquals("https://example.org/guia", link.url)
        // La coma i el punt de la prosa no formen part de l'adreça.
        assertTrue(segs.filterIsInstance<Seg.Text>().any { it.t.startsWith(",") })
        assertTrue(parseInline("[docs](https://example.com/docs)").filterIsInstance<Seg.Link>().single().label == "docs")
    }

    @Test fun `the model is always visible and opens the picker`() {
        var opened = 0
        val picked = androidx.compose.runtime.mutableStateOf(false)
        show {
            var field by androidx.compose.runtime.remember { androidx.compose.runtime.mutableStateOf(TextFieldValue("")) }
            VentsComposer("ca", field, { field = it }, "Parla amb Xaloc…", canSend = field.text.isNotBlank(),
                modelLabel = "Fake Pro", modelPicked = picked.value, onModel = { opened++ }) {}
        }
        ui.onNodeWithTag("vents-model-chip").assertExists()
        ui.onNodeWithTag("vents-composer-field").performClick()
        ui.onNodeWithText("Fake Pro").assertExists()
        picked.value = true
        ui.waitForIdle()
        ui.onNodeWithTag("vents-model-chip").performClick()
        assertEquals(1, opened)
        ui.onNodeWithText("Fake Pro").assertExists()
        // Dins de la pastilla del camp, no en una fila a sobre: el xat arriba fins al camp.
        val bar = ui.onNodeWithTag("vents-composer-bar").fetchSemanticsNode().boundsInRoot
        val chip = ui.onNodeWithTag("vents-model-chip", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        assertTrue("$chip fora de $bar", chip.top >= bar.top && chip.bottom <= bar.bottom)
        val editor = ui.onNodeWithTag("vents-composer-field", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        assertTrue("El selector tapa el text $editor $chip", editor.bottom <= chip.top)
        assertTrue("Camp massa estret $editor $bar", editor.width > bar.width * .80f)
    }

    @Test fun sendingReturnsTheScreenToTheConversation() {
        var sent = ""
        show {
            var field by androidx.compose.runtime.remember { androidx.compose.runtime.mutableStateOf(TextFieldValue("")) }
            VentsComposer("ca", field, { field = it }, "Parla amb Gregal…", canSend = field.text.isNotBlank(),
                modelLabel = "Model de prova", onModel = {}) {
                sent = field.text
                field = TextFieldValue("")
            }
        }
        ui.onNodeWithTag("vents-composer-field", useUnmergedTree = true).performTextInput("Comprova la web")
        ui.onNodeWithTag("vents-model-chip").assertExists()
        ui.onNodeWithTag("vents-send").performClick()
        ui.waitForIdle()
        assertEquals("Comprova la web", sent)
        ui.onNodeWithTag("vents-model-chip").assertExists()
    }

    @Test fun dismissingKeyboardKeepsPickedModelAndDraft() {
        var keyboardOpen by mutableStateOf(false)
        show {
            CompositionLocalProvider(LocalKeyboardOpen provides keyboardOpen) {
                VentsComposer("ca", TextFieldValue("Esborrany"), {}, "Parla…", canSend = true,
                    modelLabel = "Fake Pro", modelPicked = true, onModel = {}) {}
            }
        }
        val editor = ui.onNodeWithTag("vents-composer-field")
        val chip = ui.onNodeWithTag("vents-model-chip")
        chip.assertExists()
        editor.performSemanticsAction(SemanticsActions.RequestFocus)
        keyboardOpen = true
        ui.waitForIdle()
        chip.assertExists()
        keyboardOpen = false
        ui.waitForIdle()
        chip.assertExists()
        ui.onNodeWithText("Esborrany").assertExists()
        editor.performSemanticsAction(SemanticsActions.RequestFocus)
        ui.onNodeWithText("Fake Pro").assertExists()
    }

    @Test fun `picking a model in the dialog is for this chat only`() {
        val vm = GregalViewModel(app).also { it.attachPrefs(Prefs(app)); it.setIdioma("ca"); it.setConn(Conn("127.0.0.1", "9", "", local = true)) }
        fun <T> flow(name: String) = GregalViewModel::class.java.getDeclaredField(name).apply { isAccessible = true }.get(vm) as MutableStateFlow<T>
        flow<Map<String, List<String>>>("_models").value = mapOf("fals" to listOf("fake", "fake-pro"))
        flow<List<ProviderInfo>>("_providers").value = listOf(ProviderInfo("fals", hasApiKey = true))
        flow<String>("_workModel").value = "fals/fake"
        show { WindChatModelDialog(vm, "ca", "xaloc", "Xaloc") {} }
        ui.onNodeWithTag("vents-model-default").assertExists()
        // La fila ensenya el nom llegible, no l'identificador cru.
        ui.onNodeWithText("Fake Pro").performClick()
        assertEquals("fals/fake-pro", vm.windChatModel.value["xaloc"])
        assertEquals("", vm.windsModel.value)
        vm.setWindChatModel("xaloc", "")
        assertTrue(vm.windChatModel.value.isEmpty())
    }

    @Test fun `a code block in a reply has a copy button`() {
        show { CopyableCode("npm install --save gregal-demo", "ca", dark = false) }
        ui.onNodeWithTag("code-copy").performClick()
        val clip = app.getSystemService(android.content.ClipboardManager::class.java).primaryClip
        assertEquals("npm install --save gregal-demo", clip?.getItemAt(0)?.text?.toString())
    }
}
