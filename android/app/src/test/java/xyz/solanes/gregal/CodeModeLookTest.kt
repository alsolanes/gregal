package xyz.solanes.gregal

import android.app.Application
import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.assertIsSelected
import androidx.compose.ui.test.assertTextEquals
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * El mode Codi és una part de l'app com les altres: la barra de baix hi és
 * també dins d'una conversa (abans només a la portada buida, i el toc a Codi
 * et deixava a l'última conversa sense camí de tornada) i la capçalera és la
 * de la resta de pantalles. Captures a `build/code-mode/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CodeModeLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    // Un servidor que no respon: res de real hi arriba.
    private fun vm(): GregalViewModel = GregalViewModel(app).also {
        it.attachPrefs(Prefs(app))
        it.setIdioma("ca")
        it.setConn(Conn("127.0.0.1", "9", "", local = true))
    }

    private fun GregalViewModel.putMsgs(list: List<ChatMsg>) {
        val f = GregalViewModel::class.java.getDeclaredField("_msgs").apply { isAccessible = true }
        (f.get(this) as MutableStateFlow<List<ChatMsg>>).value = list
    }

    private fun GregalViewModel.putField(name: String, value: Any) {
        val f = GregalViewModel::class.java.getDeclaredField(name).apply { isAccessible = true }
        (f.get(this) as MutableStateFlow<Any>).value = value
    }

    private val conversa = listOf(
        ChatMsg("user", "Per què falla el login amb tokens caducats?"),
        ChatMsg("assistant", "El middleware compara `exp` amb l'hora local sense marge. He afegit 30 s de tolerància a `auth/token.go` i un test que ho cobreix.\n\n```go\nif now.After(exp.Add(30 * time.Second)) {\n    return ErrExpired\n}\n```\n\nEls tests passen."),
        ChatMsg("user", "Perfecte, fes-ne el commit"),
    )

    private fun show(pal: GregalPalette, content: @Composable () -> Unit) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) { GregalBg { content() } }
            }
        }
        ui.mainClock.advanceTimeBy(800)
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/code-mode/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    // Com els agents de codi al mòbil: la conversa ocupa tota la pantalla, sense la
    // barra de baix de l'app; s'hi torna amb el gest o amb la píndola del projecte.
    @Test fun `una conversa de Codi ocupa tota la pantalla`() {
        val vm = vm()
        vm.putMsgs(conversa)
        show(CodiFosc) { ChatScreen(vm) {} }
        save("codi-conversa-fosc")
        ui.onNodeWithTag("bottom-bar").assertDoesNotExist()
        ui.onNodeWithTag("chat-composer-area").assertExists()
        // Sense projecte, «Codi»; el model és a la seva pastilla del compositor.
        ui.onNodeWithTag(GregalTopBarTitle, useUnmergedTree = true).assertTextEquals("Codi")
        ui.onNodeWithTag("model-pill").assertExists()
        ui.onNodeWithTag("perm-button").assertExists()
    }

    @Test fun `el titol es el projecte obert, o Codi`() {
        assertEquals("botiga", codeChatTitle("ca", "botiga"))
        assertEquals("botiga", codeChatTitle("ca", "/home/anna/botiga/"))
        assertEquals("botiga", codeChatTitle("ca", "C:\\dev\\botiga"))
        assertEquals("Codi", codeChatTitle("ca", " "))
        assertEquals("Code", codeChatTitle("en", ""))
    }

    @Test fun `la teva bombolla es la mateixa que als Vents`() {
        assertEquals(DarkPal.ink.copy(alpha = .10f), userBubbleColor(DarkPal))
        assertEquals(LightPal.ink.copy(alpha = .06f), userBubbleColor(LightPal))
    }

    @Test fun `la portada de Codi tampoc porta la barra de baix`() {
        val vm = vm()
        show(CodiFosc) { ChatScreen(vm) {} }
        save("codi-portada-fosc")
        ui.onNodeWithTag("bottom-bar").assertDoesNotExist()
    }

    @Test fun `la portada de Codi en clar`() {
        val vm = vm()
        show(CodiClar) { ChatScreen(vm) {} }
        save("codi-portada-clar")
        ui.onNodeWithTag("model-pill").assertExists()
    }

    @Test fun `la pindola del projecte obre el full amb la portada i els xats`() {
        val vm = vm()
        vm.putMsgs(conversa)
        vm.putField("_state", ServerState(project = "/p/botiga", branch = "main", cwd = "/p/botiga"))
        vm.putField("_sessions", listOf(SessionInfo("s1", 2, "", "El login falla", "2026-12-31T10:00:00Z", workspace = "/p/botiga")))
        show(CodiClar) { ChatScreen(vm) {} }
        ui.onNodeWithText("botiga").assertExists()
        ui.onNodeWithText("main").assertExists()
        ui.onNodeWithTag("code-project-pill").performClick()
        ui.mainClock.autoAdvance = true
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(800)
        ui.onNodeWithTag("code-project-sheet").assertExists()
        ui.onNodeWithText("Portada de Codi").assertExists()
        ui.onNodeWithText("El login falla").assertExists()
        ui.onNodeWithTag("code-project-home").performClick()
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(500)
        ui.onNodeWithTag("codi-home").assertExists()
    }

    @Test fun `conversa de Codi en clar`() {
        val vm = vm()
        vm.putMsgs(conversa)
        show(CodiClar) { ChatScreen(vm) {} }
        save("codi-conversa-clar")
        ui.onNodeWithTag("bottom-bar").assertDoesNotExist()
    }

    // La referència: l'inici dels Vents, amb la mateixa barra.
    @Test fun `els vents de referencia`() {
        val vm = vm()
        show(DarkPal) { CompanyScreen(vm) {} }
        save("vents-fosc")
        ui.onNodeWithTag("bottom-bar").assertExists()
    }
}
