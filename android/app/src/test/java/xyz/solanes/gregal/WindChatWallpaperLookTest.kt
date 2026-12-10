package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/**
 * El xat d'un vent amb fons, les bombolles agrupades, «Del color del vent» i
 * la franja de «Treballa sol» amb «Atura». Captures a `build/chat-look/wind-*.png`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h720dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WindChatWallpaperLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val accent = Color(0xFFEFA68F)
    private val thread = listOf(
        GregalViewModel.PetMsg("user", "Fes-me una web per a la botiga de ceràmica", ts = 1_765_000_000L),
        GregalViewModel.PetMsg("user", "Amb la galeria de peces i un formulari", ts = 1_765_000_010L),
        GregalViewModel.PetMsg("pet", "Som-hi. Faré la pàgina d'inici, la galeria i el contacte, i te la deixo per provar.", ts = 1_765_000_030L),
        GregalViewModel.PetMsg("pet", "**Fet:**\n\n- Inici amb la història del taller\n- Galeria de 12 peces\n- Formulari que envia al teu correu", ts = 1_765_000_400L),
    )

    @Composable
    private fun Chat(pal: GregalPalette, look: ChatLook, working: Boolean) {
        CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = pal.scheme()) {
                Box(Modifier.fillMaxSize().background(windWash(accent, pal.page))) {
                    val id = ChatLooks.wallpaperFor(look, "xaloc")
                    if (id != "none") ChatWallpaper(id, accent, null, look.veil)
                    CompositionLocalProvider(LocalChatLook provides look, LocalChatOnWallpaper provides (id != "none" && id != "photo")) {
                        Column(Modifier.fillMaxSize()) {
                            VentsChatHeader("ca", "Xaloc", "", accent, WindStyle(), WindMood.IDLE, onBack = {}, onProfile = {},
                                onSessions = {}, onWallpaper = {}, autonomous = true, onAutonomy = {})
                            Column(Modifier.weight(1f).padding(horizontal = 12.dp)) {
                                thread.forEachIndexed { i, m ->
                                    val first = i == 0 || thread[i - 1].from != m.from
                                    val last = i == thread.lastIndex || thread[i + 1].from != m.from
                                    Column(Modifier.padding(top = chatRowGap(i, first, look.dense))) {
                                        WindBubble(m, accent, tail = last, showMeta = last)
                                    }
                                }
                            }
                            AutonomyStrip("ca", accent, working = working, onStop = {}, onOff = {})
                            VentsComposer("ca", TextFieldValue(""), {}, "Parla amb Xaloc…", canSend = false,
                                busy = working, accent = accent, onStop = {}) {}
                        }
                    }
                }
            }
        }
    }

    private fun shot(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        java.io.File("build/chat-look/$name.png").also { it.parentFile!!.mkdirs() }.outputStream().use {
            bmp.compress(Bitmap.CompressFormat.PNG, 100, it)
        }
    }

    @Test fun fonsBombollesIAturaSempreALaVista() {
        var look by mutableStateOf(ChatLook(wallpaper = "marea"))
        var pal by mutableStateOf(LightPal)
        var working by mutableStateOf(true)
        ui.mainClock.autoAdvance = false
        ui.setContent { Chat(pal, look, working) }
        ui.mainClock.advanceTimeBy(600)
        ui.onNodeWithTag("chat-wallpaper-marea").assertExists()
        ui.onNodeWithTag("autonomy-stop").assertIsDisplayed().assertHasClickAction()
        ui.onNodeWithTag("chat-header-autonomous", useUnmergedTree = true).assertExists()
        shot("wind-marea-light")

        for ((name, l) in listOf(
            "wind-nit-dark" to ChatLook(wallpaper = "nit", bubbles = "color"),
            "wind-posta-dark-gran" to ChatLook(wallpaper = "posta", text = "gran"),
            "wind-sorra-dark-compacte" to ChatLook(wallpaper = "sorra", dense = true),
        )) {
            pal = DarkPal; look = l
            ui.mainClock.advanceTimeBy(600)
            shot(name)
        }
        // Sense torn en marxa, la franja ofereix desactivar-ho en lloc d'aturar.
        working = false; pal = LightPal; look = ChatLook(wallpaper = "alba", bubbles = "color")
        ui.mainClock.advanceTimeBy(600)
        ui.onNodeWithTag("autonomy-stop").assertDoesNotExist()
        ui.onNodeWithTag("autonomy-off").assertIsDisplayed()
        shot("wind-alba-light-idle")
    }

    @Test fun elMenuDelXatPortaFonsITreballaSol() {
        ui.setContent { Chat(LightPal, ChatLook(), working = false) }
        ui.onNodeWithTag("chat-more").performClick()
        ui.onNodeWithTag("chat-menu-wallpaper").assertIsDisplayed()
        ui.onNodeWithTag("chat-menu-autonomous").assertIsDisplayed()
    }
}
