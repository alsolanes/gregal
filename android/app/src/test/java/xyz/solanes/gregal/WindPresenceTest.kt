package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import androidx.compose.ui.unit.dp
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** 088: el vent present a la cantonada del xat, amb l'humor del seu estat. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WindPresenceTest {
    // v2: amb el vent ocupat, el GregalWorkStrip consulta el servidor a Dispatchers.IO; la v1 hi
    // continuava els efectes, i el scrollToItem del xat mesurava fora del fil principal mentre la prova dibuixava.
    @get:Rule val ui =createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val xaloc = Wind("xaloc", "Xaloc", "#EFA68F", "Música i concerts")

    @Test fun theMoodFollowsTheChatState() {
        assertEquals(WindMood.SEARCHING, windPresenceMood("winds.state.working", WindMood.SEARCHING))
        // Treballant sempre és un humor de feina, perquè l'aura hi surti.
        assertEquals(WindMood.WORKING, windPresenceMood("winds.state.working", WindMood.TALKING))
        assertEquals(WindMood.WORKING, windPresenceMood("winds.state.working", null))
        assertTrue(windShowsAura(windPresenceMood("winds.state.working", null), WindPresenceSize))
        assertEquals(WindMood.WAITING, windPresenceMood("winds.state.waiting", WindMood.SEARCHING))
        assertEquals(WindMood.DONE, windPresenceMood("winds.state.done", null))
        assertEquals(WindMood.IDLE, windPresenceMood(null, null))
        assertFalse(windShowsAura(windPresenceMood("winds.state.done", null), WindPresenceSize))
    }

    private fun vmWith(msgs: Int): GregalViewModel {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        vm.setConn(Conn("127.0.0.1", "9", "t"))
        val chats = vm.windChat as MutableStateFlow<Map<String, List<GregalViewModel.PetMsg>>>
        chats.value = mapOf(xaloc.id to List(msgs) { i -> GregalViewModel.PetMsg(if (i % 2 == 0) "user" else "pet", "Missatge $i") })
        val rots = vm.rotllanaChat as MutableStateFlow<Map<String, List<GregalViewModel.PetMsg>>>
        rots.value = mapOf("colla" to listOf(GregalViewModel.PetMsg("user", "Hola colla")))
        return vm
    }

    private fun show(motion: Boolean = false, content: @androidx.compose.runtime.Composable () -> Unit) = ui.setContent {
        CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides motion) {
            MaterialTheme(colorScheme = LightPal.scheme()) { content() }
        }
    }

    @Test fun theWindSitsInTheHeaderOfItsChat() {
        val vm = vmWith(2)
        show { WindConversation(vm, "ca", xaloc, onBack = {}) }
        ui.onNodeWithTag("wind-presence").assertIsDisplayed()
        // Al costat del nom, dalt: mai a sobre de l'última resposta ni del camp.
        val face = ui.onNodeWithTag("wind-presence").getBoundsInRoot()
        val slot = ui.onNodeWithTag("chat-header-face", useUnmergedTree = true).getBoundsInRoot()
        org.junit.Assert.assertTrue("face $face slot $slot", face.top < ChatHeaderInset && face.top >= slot.top - 1.dp && face.left >= slot.left - 1.dp)
    }

    @Test fun aRotllanaHasNoCornerWind() {
        val vm = vmWith(2)
        show { RotllanaConversation(vm, "ca", Rotllana("colla", "Colla", listOf("xaloc")), listOf(xaloc), onBack = {}) }
        ui.onNodeWithText("Hola colla").assertExists()
        ui.onNodeWithTag("wind-presence").assertDoesNotExist()
    }
}
