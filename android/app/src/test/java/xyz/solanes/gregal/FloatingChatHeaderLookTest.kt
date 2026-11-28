package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.text.input.TextFieldValue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/**
 * El xat d'un vent amb la capçalera flotant (tornar, pastilla amb cara i nom,
 * «…») i «A fons» com a icona dins del compositor. Captures a `build/chat-look/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h640dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class FloatingChatHeaderLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    // Tocar «A fons» diu què fa amb una línia que se'n va sola.
    @Test fun deepTellsWhatItDoesThenGoes() {
        ui.setContent {
            var on by remember { mutableStateOf(false) }
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                VentsComposer("ca", TextFieldValue(""), {}, "Escriu…", canSend = false,
                    accent = Color(0xFFEFA68F), tempesta = on, onTempesta = { on = !on }) {}
            }
        }
        ui.mainClock.advanceTimeBy(300)
        ui.onNodeWithTag("tempesta-toggle").performClick()
        ui.onNodeWithText("diversos vents", substring = true).assertExists()
        ui.mainClock.advanceTimeBy(3000)
        ui.onNodeWithTag("tempesta-hint").assertDoesNotExist()
        ui.onNodeWithTag("tempesta-toggle").performClick()
        ui.onNodeWithText("A fons desactivat").assertExists()
    }
}
