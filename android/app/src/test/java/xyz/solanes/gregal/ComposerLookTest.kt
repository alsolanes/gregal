package xyz.solanes.gregal

import android.app.Application
import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.*
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import androidx.test.core.app.ApplicationProvider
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
 * La caixa del xat al mòbil (360 dp): buida, amb text i treballant, en clar i
 * en fosc. Captures a `build/composer/`. També comprova que els controls no
 * surten de la pantalla i que el botó de la dreta té target tàctil sencer.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ComposerLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    @Suppress("UNUSED_PARAMETER")
    private fun show(pal: GregalPalette, content: @Composable () -> Unit) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Box(Modifier.fillMaxSize().background(Pagina)) {
                        Column(Modifier.fillMaxSize()) {
                            Spacer(Modifier.weight(1f))
                            content()
                        }
                    }
                }
            }
        }
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/composer/$name.png").also { it.parentFile?.mkdirs() }.outputStream()
            .use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    /** Totes les eines que el xat d'un vent passa avui al compositor. */
    private fun WithTools(pal: GregalPalette, text: String, busy: Boolean = false, tempesta: Boolean = false) {
        show(pal) {
            VentsComposer(
                "ca", TextFieldValue(text), {}, "Parla amb Xaloc…", canSend = text.isNotBlank(), busy = busy,
                accent = Color(0xFFEFA68F),
                st = ServerState(mode = "act", access = "edits", project = "botiga", branch = "main"),
                tempesta = tempesta, onTempesta = {},
                onAttachDoc = {}, onAttachImage = {}, onWorkspace = {},
                onVoiceTalk = {},
                onStop = if (busy) ({}) else null,
                workCount = 0,
            ) {}
        }
        ui.mainClock.advanceTimeBy(400)
    }

    @Test fun buidaEnClar() {
        WithTools(LightPal, "")
        save("buida-clar")
    }

    @Test fun ambTextEnFosc() {
        WithTools(DarkPal, "Prepara'm la comanda de la setmana")
        save("text-fosc")
    }

    @Test fun treballantEnFosc() {
        WithTools(DarkPal, "", busy = true)
        save("treballant-fosc")
    }

    @Test fun aFonsEnClar() {
        WithTools(LightPal, "", tempesta = true)
        save("a-fons-clar")
    }

    @Test fun bulbSharesTheSelectorRowInDarkChat() {
        val vm = GregalViewModel(app).also {
            it.attachPrefs(Prefs(app))
            it.setConn(Conn("127.0.0.1", "9", "", local = false))
        }
        show(DarkPal) {
            VentsComposer("ca", TextFieldValue(""), {}, "Parla amb Gregal…", canSend = false,
                modeSelector = { PersistentModePill(vm, "wind:gregal:1", "ca") },
                modelLabel = "HY 4.1 Flash", modelPicked = true, onModel = {},
                thinkOptions = listOf("default", "medium", "high"), think = "medium", onThink = {},
                onAttachDoc = {}, onVoiceTalk = {}) {}
        }
        ui.mainClock.advanceTimeBy(400)
        val mode = ui.onNodeWithTag("persistent-mode").assertIsDisplayed().getBoundsInRoot()
        val model = ui.onNodeWithTag("vents-model-chip").assertIsDisplayed().getBoundsInRoot()
        val bulb = ui.onNodeWithTag("vents-thinking-chip").assertIsDisplayed().getBoundsInRoot()
        assertTrue(mode.right - mode.left == 48.dp && mode.bottom - mode.top == 48.dp)
        assertTrue(mode.right <= model.left && model.right <= bulb.left && bulb.right <= 360.dp)
        assertTrue(mode.top == model.top && model.top == bulb.top)
        val talk = ui.onNodeWithTag("voice-talk").assertIsDisplayed().getBoundsInRoot()
        assertTrue(bulb.right <= talk.left && (mode.top + mode.bottom) == (talk.top + talk.bottom))
        save("bombeta-mitjana")
    }

    @Test fun elsControlsNoSurtenDeLaPantalla() {
        WithTools(DarkPal, "hola")
        ui.onNodeWithTag("vents-thinking-chip").assertDoesNotExist()
        val send = ui.onNodeWithContentDescription(tr("ca", "app.vents.send")).assertIsDisplayed().getBoundsInRoot()
        assertTrue("envia massa petit", send.right - send.left >= 40.dp && send.bottom - send.top >= 40.dp)
        assertTrue("envia surt de la pantalla", send.right <= 360.dp)
    }
}
