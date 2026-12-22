package xyz.solanes.gregal

import androidx.compose.runtime.collectAsState
import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.layout.width
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/**
 * Canviar de secció lliscant el dit: les seccions de la barra de baix (Inici,
 * Vents, Xats, Feines) segueixen l’ordre de la barra, i el gest de lliscar
 * també tanca una conversa.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentsSwipeSectionsTest {
    @get:Rule val ui = createComposeRule()
    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    private fun vm(): GregalViewModel = GregalViewModel(app).also {
        it.attachPrefs(Prefs(app))
        it.setIdioma("ca")
        it.setConn(Conn("127.0.0.1", "9", "", local = true))
    }

    private fun show(vm: GregalViewModel) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) { if (vm.screen.collectAsState().value == Screen.Feina) FeinaScreen(vm) {}
                    else CompanyScreen(vm) {} }
            }
        }
        ui.waitForIdle()
    }

    @Test fun `lliscar a l'esquerra passa a la seccio seguent i a la dreta torna`() {
        val vm = vm()
        show(vm)
        ui.onNodeWithTag("nav-home").assertIsSelected()
        ui.onRoot().performTouchInput { swipeRight() }
        ui.onNodeWithTag("nav-home").assertIsSelected()
        // Inici → Vents
        ui.onNodeWithTag("bottom-bar").performTouchInput { swipeLeft() }
        ui.waitForIdle()
        ui.onNodeWithTag("nav-winds").assertIsSelected()
        // Vents → Xats
        ui.onNodeWithTag("bottom-bar").performTouchInput { swipeLeft() }
        ui.waitForIdle()
        ui.onNodeWithTag("nav-chats").assertIsSelected()
        ui.onRoot().performTouchInput { swipeLeft() }
        ui.onNodeWithTag("nav-work").assertIsSelected()
        ui.onRoot().performTouchInput { swipeLeft() }
        ui.onNodeWithTag("nav-work").assertIsSelected()
        ui.onRoot().performTouchInput { swipeRight() }
        ui.onNodeWithTag("nav-chats").assertIsSelected()
        // Xats → Vents (cap a la dreta)
        ui.onNodeWithTag("bottom-bar").performTouchInput { swipeRight() }
        ui.waitForIdle()
        ui.onNodeWithTag("nav-winds").assertIsSelected()
    }

    @Test fun horizontalChildKeepsItsOwnGesture() {
        val actions = mutableListOf<Int>()
        ui.setContent {
            androidx.compose.foundation.layout.Box(Modifier.fillMaxSize().swipeSections { actions += it }) {
                androidx.compose.foundation.layout.Box(Modifier.fillMaxSize().horizontalScroll(rememberScrollState())) {
                    Text("contingut", Modifier.width(1200.dp))
                }
            }
        }
        ui.onRoot().performTouchInput { swipeLeft() }
        ui.waitForIdle()
        assertEquals(emptyList<Int>(), actions)
    }

    @Test fun `tocar la barra de baix tambe canvia de seccio`() {
        val vm = vm()
        show(vm)
        ui.onNodeWithTag("nav-chats").performClick()
        ui.waitForIdle()
        ui.onNodeWithTag("nav-chats").assertIsSelected()
        ui.onNodeWithTag("nav-home").performClick()
        ui.waitForIdle()
        ui.onNodeWithTag("nav-home").assertIsSelected()
    }

    @Test fun `lliscar cap a la dreta tanca la conversa oberta`() {
        val vm = vm()
        vm._winds.value = listOf(Wind("late", "Late", "#123456", "test"))
        vm.openVentsChat("wind:late")
        show(vm)
        ui.onRoot().performTouchInput { swipeUp() }
        ui.onRoot().performTouchInput { swipeLeft() }
        assertEquals("wind:late", vm.ventsOpen.value)
        ui.onRoot().performTouchInput { swipeRight() }
        ui.waitForIdle()
        assertEquals(null, vm.ventsOpen.value)
    }

    @Test fun `un lliscament horitzontal net dispara el gest`() {
        val dirs = mutableListOf<Int>()
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    androidx.compose.foundation.layout.Box(androidx.compose.ui.Modifier.fillMaxSize()
                        .testTag("swipe").swipeSections { dirs += it }) { Text("contingut") }
                }
            }
        }
        ui.onNodeWithTag("swipe").performTouchInput { swipeLeft() }
        ui.waitForIdle()
        assertEquals(listOf(-1), dirs)
        ui.onNodeWithTag("swipe").performTouchInput { swipeRight() }
        ui.waitForIdle()
        assertEquals(listOf(-1, 1), dirs)
    }
}
