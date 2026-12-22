package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** 109: al xat d'un vent el vent és un de sol, assegut a la capçalera al costat del nom. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WindFlightTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val xaloc = Wind("xaloc", "Xaloc", "#EFA68F", "Música i concerts")

    // On era cada xat viu a tot el procés: cada prova obre el seu pel final i no deixa
    // a les altres classes el xat de Xaloc pujat a dalt.

    private fun vmWith(msgs: Int): GregalViewModel {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        vm.setConn(Conn("127.0.0.1", "9", "t"))
        val chats = vm.windChat as MutableStateFlow<Map<String, List<GregalViewModel.PetMsg>>>
        chats.value = mapOf(xaloc.id to List(msgs) { i -> GregalViewModel.PetMsg(if (i % 2 == 0) "user" else "pet", "Missatge $i") })
        val rots = vm.rotllanaChat as MutableStateFlow<Map<String, List<GregalViewModel.PetMsg>>>
        rots.value = mapOf("colla" to List(4) { i -> GregalViewModel.PetMsg(if (i % 2 == 0) "user" else "pet", "Colla $i", speakerId = "xaloc", speakerName = "Xaloc") })
        return vm
    }

    private fun show(motion: Boolean = false, content: @androidx.compose.runtime.Composable () -> Unit) = ui.setContent {
        CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides motion) {
            MaterialTheme(colorScheme = LightPal.scheme()) { content() }
        }
    }

    private fun facesOf(w: Wind) = ui.onAllNodes(SemanticsMatcher.expectValue(WindFaceKey, Color(w.argb)), useUnmergedTree = true)

    private fun scrollUp() = ui.onNode(hasScrollToIndexAction()).performScrollToIndex(0)
    private fun scrollDown() = ui.onNode(hasScrollToIndexAction()).performTouchInput { repeat(20) { swipeUp() } }

    @Test fun aWindChatKeepsOneHeaderAndIdentifiesEachReplyRun() {
        val vm = vmWith(6)
        (vm.windBusy as MutableStateFlow<Set<String>>).value = setOf(xaloc.id)
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.Ask(GregalApi.WindAsk("wa1", "approve", name = "write", what = "write a/b.txt", wind = "xaloc")))
        show { WindConversation(vm, "ca", xaloc, onBack = {}) }
        ui.waitForIdle()
        ui.onNodeWithTag("wind-typing").assertDoesNotExist()
        ui.onNodeWithTag("approve-card").assertExists()
        ui.onAllNodesWithTag("wind-presence", useUnmergedTree = true).assertCountEquals(1)
        val replies = ui.onAllNodesWithTag("wind-byline", useUnmergedTree = true).fetchSemanticsNodes()
        assertTrue(replies.isNotEmpty())
        ui.onAllNodesWithTag("speaker-xaloc", useUnmergedTree = true).assertCountEquals(replies.size)
        facesOf(xaloc).assertCountEquals(1 + replies.size)
    }

    @Test fun aRotllanaKeepsTheFaceInItsHeader() {
        val vm = vmWith(2)
        show { RotllanaConversation(vm, "ca", Rotllana("colla", "Colla", listOf("xaloc")), listOf(xaloc), onBack = {}) }
        ui.onNodeWithText("Colla 3").assertExists()
        ui.onNodeWithTag("wind-presence").assertDoesNotExist()
        // Una a la capçalera i, en grup, la petita al costat del nom a cada ratxa de respostes (145).
        val faces = facesOf(xaloc).fetchSemanticsNodes()
        assertEquals(1, faces.count { it.boundsInRoot.top < with(ui.density) { ChatHeaderInset.toPx() } })
        assertEquals(ui.onAllNodesWithTag("wind-byline", useUnmergedTree = true).fetchSemanticsNodes().size, faces.size - 1)
    }

    private fun tapOpensProfile(up: Boolean) {
        val vm = vmWith(40)
        show { WindConversation(vm, "ca", xaloc, onBack = {}) }
        scrollDown(); ui.waitForIdle()
        if (up) { scrollUp(); ui.waitForIdle() }
        ui.onNode(isDialog()).assertDoesNotExist()
        ui.onNodeWithTag("wind-presence").performClick()
        ui.waitForIdle()
        ui.onNode(isDialog()).assertExists()
    }

    @Test fun tappingTheFaceOpensTheProfileAtTheEnd() = tapOpensProfile(up = false)
    @Test fun tappingTheFaceOpensTheProfileHigherUp() = tapOpensProfile(up = true)
}
