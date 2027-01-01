package xyz.solanes.gregal

import android.app.Application
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.getUnclippedBoundsInRoot
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import androidx.core.view.WindowInsetsCompat
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Assert.assertEquals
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
 * L'espai dels xats: res fix que no calgui. A Codi, cap pastilla «Autonomia
 * total» (la diu el cadenat, que surt en tocar el camp); la barra de baix fora mentre escrius;
 * als vents, la carpeta al «+» i la franja de «Treballa sol» només treballant;
 * i a Xats, les converses de codi amb el símbol de codi, no amb un vent.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ChatSpaceTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    private fun vm(): GregalViewModel = GregalViewModel(app).also {
        it.attachPrefs(Prefs(app))
        it.setIdioma("ca")
        it.setConn(Conn("127.0.0.1", "9", "", local = true))
    }

    @Suppress("UNCHECKED_CAST")
    private fun GregalViewModel.put(field: String, value: Any) {
        val f = GregalViewModel::class.java.getDeclaredField(field).apply { isAccessible = true }
        (f.get(this) as MutableStateFlow<Any>).value = value
    }

    private val conversa = listOf(
        ChatMsg("user", "Per què falla el login amb tokens caducats?"),
        ChatMsg("assistant", "He afegit 30 s de tolerància a `auth/token.go`. Els tests passen."),
    )

    private fun show(keyboard: Boolean? = null, content: @Composable () -> Unit) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false, LocalKeyboardOpen provides keyboard) {
                MaterialTheme(colorScheme = DarkPal.scheme()) { GregalBg { content() } }
            }
        }
        ui.mainClock.advanceTimeBy(800)
    }

    // --- Codi: sense la pastilla d'autonomia total ---

    @Test fun `a Codi l'autonomia total no fa pastilla sobre el camp, la diu la del permis`() {
        val vm = vm()
        vm.put("_msgs", conversa)
        val st = ServerState(mode = "act", access = "full", autoReview = true)
        vm.put("_state", st)
        show { ChatScreen(vm) {} }
        ui.onNodeWithText(tr("ca", "app.perm.full")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "prefs.reviewer")).assertDoesNotExist()
        // El compositor té sempre les dues files: el permís hi és, curt, en una pastilla.
        ui.onNodeWithTag("chat-composer-controls").assertExists()
        ui.onNodeWithText(tr("ca", "app.perm.short.full"), useUnmergedTree = true).assertExists()
        // I sencer (amb el revisor) per a qui no hi veu, a un toc del diàleg.
        ui.onNodeWithContentDescription(permButtonLabel("ca", st)).assertExists()
        assertTrue(permButtonLabel("ca", st).contains(tr("ca", "app.perm.full")))
        assertTrue(permButtonLabel("ca", st).contains(tr("ca", "prefs.reviewer")))
        ui.onNodeWithTag("perm-button").assertExists()
    }

    @Test fun `els xips de Codi nomes son els que es desfan d'un toc`() {
        assertEquals(emptyList<String>(), codeModeChips("act"))
        assertEquals(emptyList<String>(), codeModeChips(""))
        assertEquals(listOf("special"), codeModeChips("goal"))
        assertEquals(listOf("special"), codeModeChips("debug"))
        assertEquals(listOf("readonly"), codeModeChips("chat"))
        // Només lectura no porta el revisor al cadenat (no s'hi aplica).
        assertFalse(permButtonLabel("ca", ServerState(mode = "chat", autoReview = true)).contains(tr("ca", "prefs.reviewer")))
    }

    // --- La barra de baix, fora mentre escrius ---

    @Test fun `la barra de baix nomes surt sense teclat ni cerca`() {
        assertTrue(bottomBarShown(keyboardOpen = false))
        assertFalse(bottomBarShown(keyboardOpen = true))
        assertFalse(bottomBarShown(keyboardOpen = false, searching = true))
        assertFalse(imeShown(null))
        assertFalse(imeShown(WindowInsetsCompat.Builder().build()))
        assertTrue(imeShown(WindowInsetsCompat.Builder().setVisible(WindowInsetsCompat.Type.ime(), true).build()))
    }

    @Test fun `escrivint a Codi la barra de baix se'n va i el camp hi queda`() {
        val vm = vm()
        vm.put("_msgs", conversa)
        show(keyboard = true) { ChatScreen(vm) {} }
        ui.onNodeWithTag("bottom-bar").assertDoesNotExist()
        ui.onNodeWithTag("chat-composer-area").assertExists()
    }

    @Test fun `a Codi no hi ha barra de baix ni sense teclat`() {
        val vm = vm()
        vm.put("_msgs", conversa)
        show(keyboard = false) { ChatScreen(vm) {} }
        ui.onNodeWithTag("bottom-bar").assertDoesNotExist()
    }

    @Test fun `el fil de Codi passa per sota la barra superior`() {
        val vm = vm()
        vm.put("_msgs", conversa)
        show { ChatScreen(vm) {} }
        val list = ui.onNodeWithTag("chat-list").getUnclippedBoundsInRoot()
        val bar = ui.onNodeWithTag("chat-top-bar").getUnclippedBoundsInRoot()
        assertTrue("la llista comença sota la barra: list=$list bar=$bar", list.top < bar.bottom)
        assertEquals(0f, list.top.value, .5f)
    }

    @Test fun `els xats sempre passen per sota la capcalera`() {
        val bars = PaddingValues(top = 56.dp, bottom = 80.dp)
        val (outer, inner) = chatListPadding(bars, frosted = false)
        assertEquals(0f, outer.calculateTopPadding().value, .01f)
        assertEquals(56f, inner.calculateTopPadding().value, .01f)
        assertEquals(80f, outer.calculateBottomPadding().value, .01f)
        assertEquals(0f, inner.calculateBottomPadding().value, .01f)
    }

    @Test fun `escrivint als Vents la barra de baix se'n va`() {
        val vm = vm()
        show(keyboard = true) { CompanyScreen(vm) {} }
        ui.onNodeWithTag("bottom-bar").assertDoesNotExist()
    }

    // --- Vents: la carpeta al «+», «Treballa sol» només treballant ---

    @Test fun `el compositor dels vents no porta la fila de la carpeta`() {
        show {
            VentsComposer("ca", TextFieldValue(""), {}, "Parla amb Xaloc…", canSend = false,
                st = ServerState(project = "botiga", branch = "main"), onAttachDoc = {}, onWorkspace = {}) {}
        }
        ui.onNodeWithText("botiga · main").assertDoesNotExist()
        // Continua al «+» → Carpeta, amb el projecte i la branca.
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("vents-composer-field").performClick()
        ui.onNodeWithContentDescription(tr("ca", "app.mode.more")).performClick()
        ui.waitForIdle()
        ui.onNodeWithText("botiga · main").assertExists()
    }

    @Test fun `la franja de treballa sol nomes surt treballant`() {
        assertTrue(autonomyStripShown(autonomous = true, working = true))
        assertFalse(autonomyStripShown(autonomous = true, working = false))
        assertFalse(autonomyStripShown(autonomous = false, working = true))
    }

    // --- Xats: les converses de codi amb el símbol de codi ---

    @Test fun `a Xats les converses de codi porten el simbol de codi`() {
        val rows = listOf(
            CodeInboxRow("s3", "Login rebutja tokens caducats", "botiga", 12, 1_796_551_200_000L, false),
            CodeInboxRow("s9", "Migració", "api", 7, 1_796_400_000_000L, false),
        )
        show {
            LazyColumn(Modifier.fillMaxSize()) {
                item { ConversationRow("Xaloc", "Fet", Color(0xFFEFA68F), WindStyle(), onClick = {}) }
                codeChatRows(rows, "ca", max = 5, onOpen = {}, onAll = {})
            }
        }
        assertEquals(2, ui.onAllNodesWithTag("code-chat-avatar", useUnmergedTree = true).fetchSemanticsNodes().size)
    }
}
