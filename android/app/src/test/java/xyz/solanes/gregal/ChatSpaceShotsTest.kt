package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.text.input.TextFieldValue
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * Captures de l'espai dels xats a `build/espai/`: Codi amb autonomia total,
 * el compositor dels vents amb projecte i la llista de Xats amb converses de
 * codi. Només dibuixa (les comprovacions són a ChatSpaceTest).
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ChatSpaceShotsTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    private fun vm(): GregalViewModel = GregalViewModel(app).also {
        it.attachPrefs(Prefs(app))
        it.setIdioma("ca")
        it.setConn(Conn("127.0.0.1", "9", "", local = true))
    }

    @Suppress("UNCHECKED_CAST")
    private fun GregalViewModel.put(field: String, value: Any) {
        if (field == "_msgs") {
            (chat.msgs as MutableStateFlow<Any>).value = value
            return
        }
        if (field == "_state") {
            (connection.state as MutableStateFlow<Any>).value = value
            return
        }
        val f = GregalViewModel::class.java.getDeclaredField(field).apply { isAccessible = true }
        (f.get(this) as MutableStateFlow<Any>).value = value
    }

    private fun show(content: @Composable () -> Unit) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) { GregalBg { content() } }
            }
        }
        ui.mainClock.advanceTimeBy(800)
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/espai/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun codiAmbAutonomiaTotal() {
        val vm = vm()
        vm.put("_msgs", listOf(
            ChatMsg("user", "Per què falla el login amb tokens caducats?"),
            ChatMsg("assistant", "He afegit 30 s de tolerància a `auth/token.go` i un test que ho cobreix. Els tests passen."),
        ))
        vm.put("_state", ServerState(mode = "act", access = "full", autoReview = true, project = "botiga", branch = "main"))
        show { ChatScreen(vm) {} }
        save("codi-autonomia")
    }

    @Test fun compositorDelsVentsAmbProjecte() {
        show {
            Box(Modifier.fillMaxSize().background(Pagina)) {
                Column(Modifier.align(androidx.compose.ui.Alignment.BottomCenter)) {
                    VentsComposer("ca", TextFieldValue(""), {}, "Parla amb Xaloc…", canSend = false,
                        accent = Color(0xFFEFA68F), st = ServerState(project = "botiga", branch = "main"),
                        onAttachDoc = {}, onWorkspace = {}) {}
                }
            }
        }
        save("vents-compositor")
    }

    @Test fun llistaDeXatsAmbCodi() {
        val rows = listOf(
            CodeInboxRow("s3", "Login rebutja tokens caducats", "botiga", 12, 1_796_551_200_000L, false),
            CodeInboxRow("s9", "Migració de la base de dades", "api", 7, 1_796_400_000_000L, false),
        )
        show {
            LazyColumn(Modifier.fillMaxSize().background(Pagina)) {
                item { ConversationRow("Xaloc", "Fet: la web de la botiga", Color(0xFFEFA68F), VentStyle(), onClick = {}) }
                codeChatRows(rows, "ca", max = 5, onOpen = {}, onAll = {})
            }
        }
        save("xats-codi")
    }
}
