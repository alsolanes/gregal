package xyz.solanes.gregal

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.ui.test.*
import android.graphics.Bitmap
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import java.io.File
import org.robolectric.annotation.GraphicsMode
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class WindTeamTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val host = Wind("gregal", "Gregal", "#B6DF40", "Assistent")
    private val peer = Wind("x", "Xaloc", "#EF9266", "Música")
    private val team = listOf(host, peer)

    @Test fun streamAndStoredReplyHaveTheSameAvatar() {
        val token = streamingReply("Bon", peer.id, team)
        assertTrue(token.streaming)
        assertEquals(peer, resolveWindMessage(token, team).wind)
        assertEquals(peer, directSpeaker(token.copy(streaming = false, kind = "guest"), host, team))
        assertEquals(host, directSpeaker(GregalViewModel.PetMsg("pet", "Hola"), host, team))
        assertNull(directSpeaker(token.copy(from = "user"), host, team))
        val unknown = token.copy(speakerId = "gone", text = "Gregal: prova")
        assertNull(resolveWindMessage(unknown, team).wind)
        assertEquals(unknown.text, resolveWindMessage(unknown, team).message.text)
    }

    @Test fun multipleMentionsDoNotForceOneSpeaker() {
        assertEquals(listOf(peer, host), mentionedWinds("@Xaloc i @Gregal, debateu-ho", team))
        assertEquals(listOf(peer), mentionedWinds("@Xaloc i @xaloc", team))
        assertTrue(mentionedWinds("correu@Xaloc.cat", team).isEmpty())
    }

    @Test fun chooseThenOpen() {
        var selected by mutableStateOf(host.id)
        var opened = ""
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides false) {
                MaterialTheme {
                    VentsStartPage("ca", "Alba", team, emptyList(), "", {}, false, {},
                        onWind = { w, _ -> opened = w.id }, onThread = {},
                        selectedId = selected, onSelect = { selected = it.id })
                }
            }
        }
        ui.onNodeWithTag("start-wind-x").performClick().assertIsSelected()
        assertEquals("", opened)
        ui.onNodeWithText("Parla amb Xaloc…").assertExists()
        ui.onNodeWithTag("start-wind-x").performClick()
        assertEquals("x", opened)
    }

    @Test fun realGroupThreadShowsTheSpeakerOfEachTurn() {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext())
        vm.setConn(Conn("127.0.0.1", "9", "test"))
        val rot = Rotllana("equip", "Escapada al Delta", team.map { it.id })
        val chats = vm.rotllanaChat as MutableStateFlow<Map<String, List<GregalViewModel.PetMsg>>>
        chats.value = mapOf(rot.id to listOf(
            GregalViewModel.PetMsg("user", "Em prepareu una ruta pel Delta?"),
            GregalViewModel.PetMsg("pet", "I tant! Quants dies hi vols passar?", host.id, host.name),
            GregalViewModel.PetMsg("user", "Dos dies, sense presses."),
            GregalViewModel.PetMsg("pet", "Jo faria la volta a la Tancada en bici el primer dia.", peer.id, peer.name),
            GregalViewModel.PetMsg("pet", "Agafo la idea d’en Xaloc. Reservem el segon dia per veure la posta de sol al Trabucador.", host.id, host.name)
        ))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DotsDark, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DotsDark.scheme()) {
                    RotllanaConversation(vm, "ca", rot, team, onBack = {})
                }
            }
        }
        ui.onAllNodesWithTag("speaker-gregal", useUnmergedTree = true).assertCountEquals(2)
        ui.onNodeWithTag("speaker-x", useUnmergedTree = true).assertIsDisplayed()
        val view = ui.activity.window.decorView
        val image = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(image)) }
        File("build/vents-start-faces/team.png").also { it.parentFile?.mkdirs() }.outputStream().use {
            image.compress(Bitmap.CompressFormat.PNG, 100, it)
        }
    }

    @Test fun giveFloorAndReturnToGroup() {
        var target by mutableStateOf("")
        ui.setContent { MaterialTheme { TeamTurnPicker("ca", team, target) { target = it } } }
        ui.onNodeWithTag("turn-team").assertIsSelected()
        ui.onNodeWithTag("turn-x").performClick().assertIsSelected()
        ui.onNodeWithTag("turn-team").performClick().assertIsSelected()
        assertEquals("", target)
    }
}
