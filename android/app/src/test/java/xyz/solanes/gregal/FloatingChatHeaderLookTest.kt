package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.text.input.TextFieldValue
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/**
 * El xat d'un vent amb la capçalera flotant (tornar, pastilla amb cara i nom,
 * «…») i «A fons» al «+» del compositor: encès, un xip a sobre de la barra el
 * treu d'un toc. Captures a `build/chat-look/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h640dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class FloatingChatHeaderLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    // «A fons» viu al «+»; encès, el xip de sobre la barra ho diu i el treu.
    @Test fun deepTurnsOnFromThePlusMenuAndTheChipTurnsItOff() {
        val deep = mutableStateOf(false)
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                VentsComposer("ca", TextFieldValue(""), {}, "Escriu…", canSend = false,
                    accent = Color(0xFFEFA68F), tempesta = deep.value, onTempesta = { deep.value = !deep.value }) {}
            }
        }
        ui.mainClock.advanceTimeBy(300)
        // A la barra no hi ha cap icona d'«A fons»: només el «+» el pot encendre.
        ui.onAllNodesWithText(tr("ca", "app.tempesta.title")).assertCountEquals(0)
        ui.onNodeWithTag("vents-composer-field").performClick()
        ui.onNodeWithContentDescription(tr("ca", "app.mode.more")).performClick()
        ui.onNodeWithText(tr("ca", "app.tempesta.title")).assertIsDisplayed().performClick()
        ui.runOnIdle { assertTrue(deep.value) }
        ui.mainClock.advanceTimeBy(300)
        ui.onNodeWithTag("tempesta-chip").assertIsDisplayed().performClick()
        ui.runOnIdle { assertFalse(deep.value) }
    }
}
