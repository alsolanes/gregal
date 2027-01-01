package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.activity.ComponentActivity
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.getBoundsInRoot
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * El compositor de Codi: el camp, els adjunts i els controls en una sola
 * targeta, amb captures a `build/codi-composer/`. Comprova també que els
 * controls cap no surt de la pantalla en un mòbil estret i que el botó
 * d'esborrar només surt quan hi ha text.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CodiComposerLookTest {
    @get:Rule val ui = createAndroidComposeRule<ComponentActivity>()

    private fun state() = ServerState(mode = "act", access = "edits", project = "botiga", branch = "main")

    @Composable
    private fun Composer(
        pal: GregalPalette,
        input: String,
        onInput: (String) -> Unit = {},
        busy: Boolean = false,
        sending: Boolean = false,
        voice: Boolean = true,
        pending: List<String> = emptyList(),
        st: ServerState = state(),
        model: String = "DeepSeek V4.1 Flash",
        onThink: (String) -> Unit = {},
        onPermissions: () -> Unit = {},
        onModel: () -> Unit = {},
        onSend: () -> Unit = {},
    ) {
        CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = pal.scheme()) {
                Box(Modifier.fillMaxSize().background(Pagina)) {
                    Column(Modifier.fillMaxSize()) {
                        Spacer(Modifier.weight(1f))
                        CodiComposer(
                            lang = "ca", input = input, onInput = onInput,
                            hint = "Explica què vols fer…",
                            st = st, model = model, pendingImgs = pending, onRemoveImage = {},
                            busy = busy, sending = sending, voiceAvailable = voice,
                            modePill = { NormalModeButton("Normal") {} },
                            modelMenu = {}, showModelMenu = false, onShowModelMenu = { if (it) onModel() },
                            showPlus = false, onShowPlus = {},
                            onOpenPermissions = onPermissions, onPickMode = {}, onThink = onThink,
                            onAttachImage = {}, onAttachDoc = {}, onCompare = {},
                            onSend = onSend, onInterrupt = {}, onStop = {}, onVoice = {},
                        )
                    }
                }
            }
        }
    }

    private fun save(name: String) {
        ui.waitForIdle()
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/codi-composer/$name.png").also { it.parentFile?.mkdirs() }.outputStream()
            .use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun bulbFollowsModelAndCyclesOnNarrowScreen() {
        var level by mutableStateOf("")
        ui.setContent {
            Composer(LightPal, "", st = state().copy(think = level, thinkOptions = listOf("default", "low", "high")),
                onThink = { level = it })
        }
        val model = ui.onNodeWithTag("model-pill").assertIsDisplayed().getBoundsInRoot()
        val bulb = ui.onNodeWithTag("vents-thinking-chip").assertIsDisplayed()
        val bounds = bulb.getBoundsInRoot()
        assertTrue(model.right <= bounds.left && model.top == bounds.top && bounds.right <= 360.dp)
        assertTrue(bounds.right - bounds.left >= 48.dp && bounds.bottom - bounds.top >= 48.dp)
        bulb.performClick()
        ui.runOnIdle { assertEquals("low", level) }
        bulb.performClick()
        ui.runOnIdle { assertEquals("high", level) }
        ui.mainClock.advanceTimeBy(1500)
        save("bombeta-alta")
        bulb.performClick()
        ui.runOnIdle { assertEquals("default", level) }
    }

    @Test @Config(qualifiers = "w320dp-h720dp-xhdpi")
    fun oneRowWithFullAccessAndLongModel() {
        var permissions = 0
        var opened = 0
        val st = state().copy(access = "full", usedTokens = 78000, contextWindow = 100000,
            thinkOptions = listOf("default", "high"))
        val name = "DeepSeek V4.1 Flash"
        ui.setContent {
            Composer(DarkPal, "", st = st, model = name, onPermissions = { permissions++ }, onModel = { opened++ })
        }
        val controls = listOf("composer-plus", "perm-button", "persistent-mode", "model-pill", "vents-thinking-chip")
            .map { ui.onNodeWithTag(it).assertIsDisplayed().getBoundsInRoot() } +
            ui.onNodeWithContentDescription(tr("ca", "app.chat.dictate")).assertIsDisplayed().getBoundsInRoot()
        assertTrue(controls.zipWithNext().all { (left, right) -> left.right <= right.left && left.top == right.top })
        assertTrue(controls.all { it.right <= 320.dp && it.bottom - it.top >= 48.dp })
        ui.onNodeWithContentDescription(permButtonLabel("ca", st)).performClick()
        ui.onNodeWithContentDescription("Tria el model, $name").performClick()
        ui.onNodeWithTag("context-ring").assertIsDisplayed()
        ui.runOnIdle { assertEquals(1, permissions); assertEquals(1, opened) }
        save("autonom-320")
    }

    @Test fun oneRowWithThinkingAndVoice() {
        ui.setContent {
            Composer(DarkPal, "", st = state().copy(access = "full", think = "high",
                thinkOptions = listOf("default", "high")), model = "Hy4.1 Flash")
        }
        ui.mainClock.advanceTimeBy(600)
        save("autonom-fosc")
    }

    @Test fun buitEnClar() {
        ui.setContent { Composer(LightPal, "") }
        save("buit-clar")
    }

    @Test fun ambTextEnFosc() {
        ui.setContent { Composer(DarkPal, "Prepara'm la migració de la base de dades i revisa els tests") }
        ui.onNodeWithContentDescription(tr("ca", "app.chat.clear")).assertIsDisplayed()
        save("text-fosc")
    }

    @Test fun multiliniaEnClar() {
        val text = "Canvia el login perquè accepti tokens caducats amb 30 s de marge.\n\n" +
            "Després afegeix un test que comprovi el cas límit i passa tota la suite."
        ui.setContent { Composer(LightPal, text) }
        save("multilinia-clar")
    }

    @Test fun treballantAmbCuaEnFosc() {
        ui.setContent { Composer(DarkPal, "Ara para i revisa el diff", busy = true, sending = true) }
        save("treballant-fosc")
    }

    @Test fun ambAdjuntsEnClar() {
        // Un píxel PNG transparent: prou per veure la miniatura.
        val png = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
        ui.setContent { Composer(LightPal, "Mira aquestes captures", pending = listOf(png, png)) }
        save("adjunts-clar")
    }

    @Test fun elBotoDesborrarBuidaElText() {
        var text by mutableStateOf("Esborra'm")
        ui.setContent { Composer(LightPal, text, onInput = { text = it }) }
        ui.onNodeWithTag("composer-clear").performClick()
        ui.runOnIdle { assertEquals("", text) }
    }

    @Test fun elCampCreixAmbLesLinies() {
        var text by mutableStateOf("")
        ui.setContent { Composer(LightPal, text, onInput = { text = it }) }
        val before = ui.onNodeWithTag("codi-composer").fetchSemanticsNode().boundsInRoot.height
        ui.onNodeWithTag("chat-composer-field").performTextInput("Una línia\nDues línies\nTres línies\nQuatre línies")
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(400)
        val after = ui.onNodeWithTag("codi-composer").fetchSemanticsNode().boundsInRoot.height
        assertTrue("el camp no creix: $before -> $after", after > before)
    }

    @Test fun ambContextAltIEnfocatTambeCapDins() {
        ui.setContent {
            Composer(LightPal, "Segueix amb el refactor", st = state().copy(usedTokens = 80_000, contextWindow = 100_000))
        }
        ui.onNodeWithTag("chat-composer-field").performClick()
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(400)
        save("context-alt-enfocat-clar")
        val send = ui.onNodeWithContentDescription(tr("ca", "app.chat.send")).assertIsDisplayed().getBoundsInRoot()
        assertTrue("envia surt de la pantalla", send.right <= 360.dp)
        ui.onNodeWithContentDescription(permButtonLabel("ca", state())).assertExists()
    }

    @Test fun elTextLlargEsPotAmpliarIPerEnviarEsTanca() {
        var text by mutableStateOf("Canvia el login perquè accepti tokens caducats amb 30 s de marge i afegeix-ne un test.")
        var sent = 0
        ui.setContent { Composer(LightPal, text, onInput = { text = it }, onSend = { sent++ }) }
        ui.onNodeWithTag("composer-expand").performClick()
        ui.waitForIdle()
        ui.onNodeWithTag("composer-fullscreen-field").assertExists()
        ui.onNodeWithTag("composer-fullscreen-field").performTextInput(" Amb més detall.")
        ui.onNodeWithTag("composer-fullscreen-send").performClick()
        ui.waitForIdle()
        ui.runOnIdle { assertEquals(1, sent) }
        ui.onNodeWithTag("composer-fullscreen-field").assertDoesNotExist()
    }

    @Test fun elsControlsNoSurtenDeLaPantalla() {
        ui.setContent { Composer(LightPal, "Hola") }
        val send = ui.onNodeWithContentDescription(tr("ca", "app.chat.send")).assertIsDisplayed().getBoundsInRoot()
        val plus = ui.onNodeWithTag("composer-plus").assertIsDisplayed().getBoundsInRoot()
        assertTrue("envia surt de la pantalla", send.right <= 360.dp)
        assertTrue("el + surt de la pantalla", plus.left >= 0.dp)
        assertTrue("envia massa petit", send.right - send.left >= 40.dp && send.bottom - send.top >= 40.dp)
    }
}
