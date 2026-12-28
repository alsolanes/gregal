package xyz.solanes.gregal

import android.app.Application
import android.graphics.Bitmap
import android.os.Looper
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.hasClickAction
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.performSemanticsAction
import androidx.test.core.app.ApplicationProvider
import org.junit.Assume.assumeTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * Totes les pantalles amb dades d'un servidor de debò, a `build/gallery/`, per
 * revisar el disseny d'una passada. Només corre amb GREGAL_GALLERY=host:port.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class GalleryTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    @Composable private fun page(s: Screen, vm: GregalViewModel, pal: GregalPalette) = when (s) {
        Screen.Chat -> CodiTheme(pal) { ChatScreen(vm) {} }
        Screen.Sessions -> CodiTheme(pal) { SessionsScreen(vm) {} }
        Screen.Work -> CodiTheme(pal) { WorkScreen(vm) {} }
        Screen.Carpeta -> CodiTheme(pal) { CarpetaScreen(vm) {} }
        Screen.Company -> CompanyScreen(vm) {}
        Screen.Ventet -> VentetScreen(vm) {}
        Screen.Backlog -> BacklogScreen(vm) {}
        Screen.Jobs -> JobsScreen(vm) {}
        Screen.Office -> OfficeScreen(vm, {}) {}
        Screen.Flows -> FlowsScreen(vm) {}
        Screen.Automatitzacions -> AutomatitzacionsScreen(vm) {}
        Screen.Desat -> DesatScreen(vm) {}
        Screen.Activitat -> WindActivityScreen(vm) {}
        Screen.Notes -> NotesScreen(vm) {}
        Screen.Webs -> WebsScreen(vm) {}
        Screen.Docs -> DocScreen(vm) {}
        Screen.Prefs -> PrefsScreen(vm) {}
        Screen.Settings -> SettingsScreen(vm) {}
        Screen.Feina -> FeinaScreen(vm) {}
        Screen.Retro -> RetroScreen(vm, {}) {}
        else -> Unit
    }

    private fun gallery(name: String, pal: GregalPalette) {
        val at = System.getenv("GREGAL_GALLERY").orEmpty()
        assumeTrue(at.contains(':'))
        val lang = System.getenv("GREGAL_GALLERY_LANG") ?: "ca"
        // Pantalla estreta i lletra gran: on primer es tallen els textos.
        System.getenv("GREGAL_GALLERY_FONT")?.toFloatOrNull()?.let {
            org.robolectric.RuntimeEnvironment.setQualifiers("+w360dp-h740dp")
            org.robolectric.RuntimeEnvironment.setFontScale(it)
        }
        val app = ApplicationProvider.getApplicationContext<Application>()
        val vm = GregalViewModel(app).also {
            it.attachPrefs(Prefs(app))
            it.setIdioma(lang)
            it.setConn(Conn(at.substringBefore(':'), at.substringAfter(':'), "", local = System.getenv("GREGAL_GALLERY_REMOTE") == null))
        }
        app.getSharedPreferences("gregal_guide", 0).edit().putBoolean("seen", true).apply()
        val now = mutableStateOf(Screen.Chat)
        val instead = mutableStateOf<(@Composable () -> Unit)?>(null)
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalOffline provides vm.offline.collectAsState().value, LocalWindMotion provides false, LocalAvatarTheme provides "pelut") {
                MaterialTheme(colorScheme = pal.scheme(), typography = gregalTypography(), shapes = gregalShapes()) { GregalBg { key(now.value, instead.value) { instead.value?.invoke() ?: page(now.value, vm, pal) } } }
            }
        }
        fun shoot(file: String, s: Screen, other: (@Composable () -> Unit)? = null, before: () -> Unit = {}) {
            instead.value = other
            vm._screen.value = s
            now.value = s
            before()
            repeat(20) { Thread.sleep(80); shadowOf(Looper.getMainLooper()).idle(); ui.mainClock.advanceTimeBy(120) }
            // Un diàleg o un full viu en una finestra pròpia: es captura la de sobre de tot.
            val view = android.view.inspector.WindowInspector.getGlobalWindowViews().last()
            val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
            ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
            File("build/gallery/$name-$file.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
        }
        // GREGAL_GALLERY_DIALOGS=1 (or a list of pages): what each button opens on top of its page. Every
        // button is pressed, so point GREGAL_GALLERY at a server that refuses writes.
        System.getenv("GREGAL_GALLERY_DIALOGS")?.let { only ->
            val seen = mutableSetOf<String>()
            fun windows() = android.view.inspector.WindowInspector.getGlobalWindowViews().size
            fun press(page: String, s: Screen, other: (@Composable () -> Unit)? = null, before: () -> Unit = {}) {
                if (only != "1" && page !in only.split(',')) return
                shoot("sota-$page", s, other, before)
                val base = windows()
                fun buttons() = ui.onAllNodes(hasClickAction()).fetchSemanticsNodes().map { n ->
                    (n.config.getOrNull(SemanticsProperties.ContentDescription).orEmpty() + n.config.getOrNull(SemanticsProperties.Text).orEmpty().map { it.text }).joinToString(" ").take(40)
                }
                for (label in buttons().distinct().filter { it.isNotBlank() && seen.add(it) }.take(16)) runCatching {
                    val at2 = buttons().indexOf(label)
                    if (at2 < 0) return@runCatching
                    ui.onAllNodes(hasClickAction())[at2].performSemanticsAction(SemanticsActions.OnClick)
                    repeat(6) { Thread.sleep(50); shadowOf(Looper.getMainLooper()).idle(); ui.mainClock.advanceTimeBy(150) }
                    if (windows() > base) shoot("$page-" + label.replace(Regex("[^\\p{L}0-9]+"), "-"), now.value, instead.value)
                    shoot("sota-$page", Screen.Settings); shoot("sota-$page", s, other, before)
                }
            }
            shoot("Esborra", Screen.Notes, { ConfirmDelete(lang, "Sopar de dissabte", {}) {} })
            press("Codi", Screen.Chat); press("Feina", Screen.Work); press("Sessions", Screen.Sessions)
            for (d in listOf(NavDest.Today, NavDest.Chats, NavDest.Winds)) press("Vents-$d", Screen.Company) { vm.openVentsChat(null); vm.openTab(d) }
            press("Vents-xat", Screen.Company) { vm.openTab(NavDest.Chats); vm.openVentsChat("wind:mestral") }
            shoot("sota-Nota", Screen.Notes) // les notes han d'haver carregat per obrir-ne una
            press("Nota", Screen.Notes) { vm.notes.value?.notes?.firstOrNull()?.let { vm.openNote(it.id) } }
            press("Persistent", Screen.Feina, { PersistentScreen(vm.conn.value, lang) {} })
            for (s in listOf(Screen.Automatitzacions, Screen.Desat, Screen.Activitat, Screen.Webs, Screen.Docs, Screen.Backlog, Screen.Jobs, Screen.Flows, Screen.Feina, Screen.Notes, Screen.Carpeta)) press(s.name, s)
            for (p in PrefsPage.entries) if (p != PrefsPage.Index) press("Prefs-$p", Screen.Prefs) { vm.openPreferences(p) }
            return
        }
        for (s in Screen.entries.filter { it !in setOf(Screen.Pairing, Screen.Goals, Screen.Preview, Screen.Ventet) }) {
            shoot(s.name, s) { if (s == Screen.Activitat) vm.loadWindActivity() }
        }
        for (p in PrefsPage.entries) if (p != PrefsPage.Index) shoot("Prefs-$p", Screen.Prefs) { vm.openPreferences(p) }
        for (d in listOf(NavDest.Today, NavDest.Chats, NavDest.Winds)) shoot("Vents-$d", Screen.Company) { vm.openTab(d) }
        shoot("Vents-xat", Screen.Company) { vm.openTab(NavDest.Chats); vm.openVentsChat("wind:mestral") }
        shoot("Vents-explore", Screen.Company) { vm.openVentsChat(null); vm.openVentsPanel("explore") }
        shoot("Vents-guide", Screen.Company) { vm.openVentsPanel("guide") }
        shoot("Calaix", Screen.Company, { GregalDrawerContent(vm, lang, Screen.Company, false, "casa", "botiga", "main", {}) {} })
        shoot("Calaix-Codi", Screen.Chat, { CodiTheme(pal) { GregalDrawerContent(vm, lang, Screen.Chat, false, "casa", "botiga", "main", {}) {} } })
        shoot("Persistent", Screen.Feina, { PersistentScreen(vm.conn.value, lang) {} })
        shoot("Persistent-nova", Screen.Feina, { PersistentScreen(vm.conn.value, lang, "") {} })
        ui.onNode(androidx.compose.ui.test.hasTestTag("persistent-more")).performSemanticsAction(SemanticsActions.OnClick)
        shoot("Persistent-opcions", Screen.Feina, instead.value)
        vm.winds.value.firstOrNull { it.id == "mestral" }?.let { w -> shoot("Perfil", Screen.Company, { WindProfileDialog(vm, lang, w) {} }) }
        shoot("Nota", Screen.Notes) { vm.notes.value?.notes?.firstOrNull()?.let { vm.openNote(it.id) } }
        shoot("Doc", Screen.Docs) { vm.docs.value.firstOrNull()?.let { vm.openDoc(it) } }
    }

    @Test fun light() = gallery("clar", CodiClar)
    @Test fun dark() = gallery("fosc", CodiFosc)
}
