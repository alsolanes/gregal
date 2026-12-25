package xyz.solanes.gregal

import android.app.Application
import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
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
 * Captures de Vents a `build/vents/`: la llista de converses (amb un vent que
 * treballa i un que t'espera) i una conversa amb una aprovació, en fosc i en
 * clar. Només dibuixa: serveixen per comparar el disseny abans i després.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentsShotsTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()
    private val gregal = Wind("gregal", "Gregal", "#7FB2E5", "El teu assistent")
    private val xaloc = Wind("xaloc", "Xaloc", "#EFA68F", "Música i concerts")
    private val mestral = Wind("mestral", "Mestral", "#A8CDE2", "Viatges")
    private lateinit var vm: GregalViewModel

    private fun <T> flow(name: String) = GregalViewModel::class.java.getDeclaredField(name)
        .apply { isAccessible = true }.get(vm) as MutableStateFlow<T>

    private val ask = GregalApi.WindAsk("k1", "approve", name = "bash", kind = "delete", wind = "xaloc",
        what = "rm -rf ~/Baixades/entrades-antigues", reason = "Fora del projecte")

    private fun setUp() {
        vm = GregalViewModel(app).also {
            it.attachPrefs(Prefs(app))
            it.setIdioma("ca")
            it.setConn(Conn("127.0.0.1", "9", "", local = true))
        }
        val t = 1_796_551_200_000L
        flow<List<Wind>>("_winds").value = listOf(gregal, xaloc, mestral)
        flow<Map<String, List<GregalViewModel.PetMsg>>>("_windChat").value = mapOf(
            "gregal" to listOf(GregalViewModel.PetMsg("user", "Organitza'm la setmana", ts = t),
                GregalViewModel.PetMsg("pet", "Fet: dilluns gimnàs, dimecres sopar amb la Marta.", ts = t + 60_000)),
            "xaloc" to listOf(GregalViewModel.PetMsg("user", "Neteja les entrades velles dels concerts", ts = t + 120_000),
                GregalViewModel.PetMsg("pet", "Esborro les entrades que ja han passat.", ts = t + 130_000)),
            "mestral" to listOf(GregalViewModel.PetMsg("user", "Busca vols a Lisboa per al pont", ts = t + 200_000)),
        )
        flow<Set<String>>("_windBusy").value = setOf("mestral")
        flow<List<GregalApi.WindAsk>>("_windAsks").value = listOf(ask)
    }

    private fun show(dark: Boolean, content: @Composable () -> Unit) {
        // La paleta que l'app fa servir amb el tema de casa (MainActivity → codiPaletteFor).
        val pal = if (dark) CodiFosc else CodiClar
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false, LocalAvatarTheme provides "pelut") {
                MaterialTheme(colorScheme = pal.scheme()) { GregalBg { content() } }
            }
        }
        ui.mainClock.advanceTimeBy(800)
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/vents/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    private fun studioData() {
        val people = listOf(gregal.copy(role = "Generalista"), Wind("tramuntana", "Tramuntana", "#BB8DF4", "Idees i continguts"),
            mestral.copy(role = "Aprenentatge"), xaloc.copy(role = "Música"), Wind("ponent", "Ponent", "#6BD9AE", "Codi i servidors"))
        val now = java.time.OffsetDateTime.now()
        flow<String>("_usuari").value = "Anna"
        flow<List<Wind>>("_winds").value = people
        flow<Set<String>>("_windBusy").value = emptySet()
        flow<List<GregalApi.WindAsk>>("_windAsks").value = emptyList()
        flow<List<WindThread>>("_windThreads").value = listOf(
            WindThread("gregal", "company-gregal", "Portada del refugi", now.toString(), 4),
            WindThread("tramuntana", "company-tramuntana", "Textos del refugi", now.minusHours(1).toString(), 3),
            WindThread("gregal", "reserves", "App de reserves", now.minusHours(2).toString(), 6),
            WindThread("mestral", "company-mestral", "Aprendre Python", now.minusHours(3).toString(), 5),
            WindThread("xaloc", "company-xaloc", "Música per al vídeo", now.minusDays(1).toString(), 2))
    }

    @Test fun studioCompact() {
        val now = java.time.OffsetDateTime.now()
        val cards = (1..12).map {
            val title = when (it) {
                1 -> "Confirma la reserva del refugi"
                2 -> "Revisa la nova portada"
                else -> "Recordatori $it"
            }
            AvuiCard("rem$it", "gregal", "Gregal", "remind", "now", title)
        }
        val events = listOf("Reunió de projecte", "Dinar", "Visita al refugi", "Concert").mapIndexed { i, title ->
            AvuiEvent(now.plusHours(i + 1L).toString(), "", title, "")
        }
        val view = AvuiView(now.toLocalDate().toString(), cards, emptyList(), emptyList(), emptyList(), 0,
            AvuiSettings(place = "Girona"), AvuiGlance(events = events,
                weather = AvuiWeather("Girona", 14.0, 9.0, 17.0, 0.0, emptyList(), 1, "07:40", "17:30")))
        show(false) {
            AvuiTray("ca", view, listOf(gregal), false, { _, _ -> }, { _, _ -> }, { _, _ -> }, {}, greeting = "Bon dia, Anna")
        }
        ui.mainClock.advanceTimeBy(600)
        save("studio-compact")
    }

    @Test fun studioNearby() {
        val now = java.time.OffsetDateTime.now()
        val news = AvuiFollow("local", "local_news", "Notícies locals · Girona",
            title = "La biblioteca amplia l’horari de cap de setmana", at = now.minusHours(1).toString(),
            detail = "La sala d’estudi també obrirà els dissabtes a la tarda.", url = "https://example.org/biblioteca")
        val view = AvuiView(now.toLocalDate().toString(), emptyList(), emptyList(), emptyList(), emptyList(),
            0, AvuiSettings(place = "Girona", follows = listOf(news)),
            AvuiGlance(weather = AvuiWeather("Girona", 14.0, 9.0, 17.0, 0.0, emptyList(), 1, "07:40", "17:30"),
                follows = listOf(news)))
        show(false) {
            AvuiTray("ca", view, emptyList(), false, { _, _ -> }, { _, _ -> }, { _, _ -> }, {}, greeting = "Bon dia, Anna")
        }
        ui.mainClock.advanceTimeBy(600)
        save("studio-nearby")
    }

    @Test fun studioChats() {
        setUp()
        vm.openTab(NavDest.Chats)
        show(false) { VentsHome(vm, "ca", openDrawer = {}, openPet = {}) }
        ui.runOnUiThread { studioData() }
        ui.mainClock.advanceTimeBy(900)
        ui.runOnUiThread {
            val now = java.time.ZonedDateTime.now()
            val night = now.toLocalDate().minusDays(1).atTime(23, 45).atZone(now.zone).toInstant().toEpochMilli()
            flow<String>("_usuari").value = "Anna"
            flow<List<WindTask>?>("_windTasks").value = listOf(WindTask("night", "Còpia de seguretat", "", "wind:gregal",
                night, night, "done", listOf("Gregal"), emptyList(), "S’han desat 18 fitxers", ""))
            flow<List<SessionInfo>>("_sessions").value = listOf(1L, 3L).map {
                SessionInfo("s$it", 5, "", "Millores al formulari de reserves", now.minusDays(it).toInstant().toString(), workspace = "/srv/refugi")
            }
            flow<AvuiView?>("_avui").value = AvuiView(java.time.LocalDate.now().toString(),
                listOf(AvuiCard("review", "gregal", "Gregal", "test", "now", "Revisa la web del refugi")),
                emptyList(), emptyList(), emptyList(), 0, AvuiSettings())
        }
        ui.mainClock.advanceTimeBy(300)
        save("studio-chats")
        ui.mainClock.autoAdvance = true
        ui.runOnUiThread { vm.openVentsPanel(NavDest.Today) }
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(600)
        save("studio-today")
        ui.onNodeWithText("Mentre dormies").assertExists()
        ui.onNodeWithText("Reprèn refugi").assertExists()
        ui.onNodeWithText("Revisa la web del refugi").assertExists()
        ui.onNodeWithTag("avui-date", useUnmergedTree = true).assertExists()
        ui.runOnUiThread { ui.activity.onBackPressedDispatcher.onBackPressed() }
        ui.mainClock.advanceTimeBy(600)
        ui.onNodeWithTag("nav-chats").assertExists()
    }

    @Test fun theInboxStartsWithWhoWaitsAndWhoWorks() {
        setUp()
        vm.openTab(NavDest.Chats)
        show(false) { VentsHome(vm, "ca", openDrawer = {}, openPet = {}) }
        ui.runOnUiThread { studioData() }
        ui.mainClock.advanceTimeBy(900)
        ui.runOnUiThread {
            flow<List<GregalApi.WindAsk>>("_windAsks").value = listOf(GregalApi.WindAsk(key = "a1", type = "question", wind = "xaloc",
                name = "Xaloc", query = "Quin dia reservo la sala?", options = listOf("Dijous" to "", "Divendres" to "")))
            flow<List<WindTask>?>("_windTasks").value = listOf(WindTask("web", "Prova la web del refugi al mòbil", "", "wind:gregal",
                System.currentTimeMillis(), System.currentTimeMillis(), "running", listOf("Gregal"), emptyList(), "", ""))
        }
        ui.mainClock.advanceTimeBy(300)
        save("studio-inbox-active")
        ui.onNodeWithText("Quin dia reservo la sala?").assertExists()
        ui.onNodeWithTag("feina-card").assertExists()
    }

    @Test fun studioDirectory() {
        setUp()
        vm.openVentsPanel("directory")
        show(false) { VentsHome(vm, "ca", openDrawer = {}, openPet = {}) }
        ui.runOnUiThread { studioData() }
        ui.mainClock.advanceTimeBy(900)
        save("studio-directory")
    }

    @Test fun historyWaitsForExplicitConfirmation() {
        val site = NamedWeb("refugi", "example.org", "https://example.org", "private", 2, "live",
            history = listOf(WebRevision(2,"",2), WebRevision(1,"",1)))
        var activated = 0
        show(false) {
            SiteHistory(site, Conn("127.0.0.1","9","",local=true), "ca", true, {}) { activated = it }
        }
        ui.mainClock.autoAdvance = true
        ui.onNodeWithText("Activa v1").performClick()
        check(activated == 0)
        ui.onNodeWithText("Publica").performClick()
        check(activated == 1)
    }

    @Test fun studioProjectDraft() {
        val site = NamedWeb("refugi", "example.org/share/refugi", "https://example.org/share/refugi/",
            "private", 2, "live", latest = 3, source = "/srv/refugi")
        val calls = mutableListOf<Pair<String, org.json.JSONObject>>()
        show(false) {
            NamedWebRow("ca", site, app, true, {}, {}) { _, action, body -> calls += action to body }
        }
        ui.mainClock.autoAdvance = true
        ui.waitForIdle()
        save("studio-project-draft")
        ui.onNodeWithText("Previsualitza").performClick()
        check(calls.single().first == "open" && calls.single().second.getBoolean("preview"))
        ui.onNodeWithText("Publica").performClick()
        check(calls.size == 1)
        ui.onNode(androidx.compose.ui.test.hasText("Publica") and
            androidx.compose.ui.test.hasAnyAncestor(androidx.compose.ui.test.isDialog())).performClick()
        check(calls.last().first == "activate" && calls.last().second.getInt("version") == 3)
        check(calls.last().second.getString("visibility") == "private")
    }

    @Test fun studioProjects() {
        setUp()
        show(false) { WebsScreen(vm) {} }
        ui.runOnUiThread {
            studioData()
            flow<WebsState>("_webs").value = WebsState(listOf(
                WebItem("site", "refugi", "Refugi", "https://example.org/share/refugi", "published")), loaded = true)
        }
        ui.mainClock.advanceTimeBy(900)
        save("studio-projects")
    }

    private fun inici(dark: Boolean) {
        setUp()
        show(dark) { VentsHome(vm, "ca", openDrawer = {}, openPet = {}) }
        save("inici-" + if (dark) "fosc" else "clar")
    }

    private fun aprovacio(dark: Boolean) {
        setUp()
        flow<Set<String>>("_windBusy").value = setOf("xaloc")
        show(dark) { WindConversation(vm, "ca", xaloc, onBack = {}) }
        save("aprovacio-" + if (dark) "fosc" else "clar")
    }

    private fun xats(dark: Boolean) {
        setUp()
        vm.openVentsPanel("chats")
        show(dark) { VentsHome(vm, "ca", openDrawer = {}, openPet = {}) }
        save("xats-" + if (dark) "fosc" else "clar")
    }

    @Test fun xatsFosc() = xats(true)
    @Test fun xatsClar() = xats(false)
    @Test fun iniciFosc() = inici(true)
    @Test fun iniciClar() = inici(false)
    @Test fun aprovacioFosc() = aprovacio(true)
    @Test fun aprovacioClar() = aprovacio(false)
}
