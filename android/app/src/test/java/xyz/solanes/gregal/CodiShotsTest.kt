package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import androidx.compose.ui.unit.dp
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/** Captures del mode Codi per a la revisió visual: la portada buida i el raonament (només amb GREGAL_SHOTS). */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CodiShotsTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private fun shot(name: String, pal: GregalPalette, tap: String? = null, content: @Composable () -> Unit) {
        val dir = System.getenv("GREGAL_SHOTS") ?: return
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme(), typography = gregalTypography(), shapes = gregalShapes()) {
                    Box(Modifier.background(Pagina).fillMaxSize().testTag("shot")) { content() }
                }
            }
        }
        ui.mainClock.advanceTimeBy(1200)
        tap?.let { ui.onNodeWithTag(it).performClick(); ui.mainClock.advanceTimeBy(600) }
        val r = ui.onNodeWithTag("shot", useUnmergedTree = true).fetchSemanticsNode().boundsInWindow
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        val cut = Bitmap.createBitmap(bmp, r.left.toInt(), r.top.toInt(), r.width.toInt(), r.height.toInt())
        File(dir).mkdirs()
        File(dir, "$name.png").outputStream().use { cut.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    /** El compositor tal com el pinta ChatScreen en repòs: la caixa, el text d'ajuda i el botó. */
    @Composable
    private fun composer(m: Modifier) = Surface(
        m.padding(horizontal = 12.dp, vertical = 8.dp), shape = CodiComposerShape, color = PillDark, border = BorderStroke(1.dp, LineHi),
    ) {
        Row(Modifier.padding(horizontal = 14.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(tr("ca", "app.chat.composerCode"), color = Muted, style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f))
            SendStopButton(busy = false, canSend = false, voice = true, lang = "ca", onSend = {}, onStop = {}, onVoice = {})
        }
    }

    private fun interests(name: String, pal: GregalPalette) = shot(name, pal, tap = "avui-interests") {
        AvuiTray("ca", AvuiView("2026-12-26", emptyList(), emptyList(), emptyList(), emptyList(), 0,
            AvuiSettings(agendaLimit = 3, interests = listOf(
                WindInterest("j", "Xaloc", "concerts de jazz a prop", true, false, 4, "Quins concerts hi ha aquest mes?", 1_798_700_000),
                WindInterest("r", "Gregal", "rutes de muntanya fàcils", false, true, 2, "", 0)))), emptyList(), false,
            onAct = { _, _ -> }, onRun = { _, _ -> }, onSettings = { _, _ -> }, onRetry = {})
    }

    @Test fun interestsDark() = interests("interessos-dark", DarkPal)
    @Test fun interestsLight() = interests("interessos-light", LightPal)

    private fun forecast(name: String, pal: GregalPalette) = shot(name, pal, tap = "avui-forecast") {
        val codes = listOf(2, 61, 3, 0, 1, 80, 2)
        val weather = AvuiWeather("Girona", 12.0, 4.0, 14.0, 1.4, listOf("23"), 2, "08:14", "17:27", 10.0, 9.0,
            (0..11).map { ForecastHour("%02d:00".format((19 + it) % 24), 12 - it * .6, if (it > 4) 35.0 + it else 0.0, 8.0 + it, codes[it % 7]) },
            (0..6).map { ForecastDay("2026-12-%02d".format(20 + it), 3.0 + it % 3, 12.0 + it % 4, it * 11.0, 20.0 + it * 5, 1.0 + it % 2, codes[it]) })
        AvuiTray("ca", AvuiView("2026-12-26", emptyList(), emptyList(), emptyList(), emptyList(), 0, AvuiSettings(place = "Girona"), AvuiGlance(weather = weather)),
            emptyList(), false, onAct = { _, _ -> }, onRun = { _, _ -> }, onSettings = { _, _ -> }, onRetry = {})
    }

    @Test fun forecastDark() = forecast("previsio-dark", DarkPal)
    @Test fun forecastLight() = forecast("previsio-light", LightPal)

    private fun opening(name: String, pal: GregalPalette) = shot(name, pal) {
        val now = java.time.Instant.parse("2026-12-11T20:00:00Z").toEpochMilli()
        fun chat(id: String, title: String, at: String, dir: String) = SessionInfo(id, 4, "", title, at, workspace = dir)
        val chats = listOf(
            chat("a", "El login rebutja tokens caducats", "2026-12-11T19:40:00Z", "/p/botiga").copy(current = true),
            chat("b", "Formulari de reserves", "2026-12-11T09:12:00Z", "/p/refugi-web"),
            chat("c", "Pagament amb targeta", "2026-12-10T11:05:00Z", "/p/botiga"),
            chat("d", "Migració de la base de dades", "2026-12-04T11:05:00Z", "/p/api"),
        )
        Column(Modifier.fillMaxSize()) {
            CodiHomeBar("ca", {}, {}, {})
            CodiHome("ca", codiProjects(chats, emptyList(), "/p/botiga"), "main", true, {}, {}, {}, Modifier.weight(1f), nowMs = now)
            composer(Modifier.fillMaxWidth())
        }
    }

    private fun thinking(name: String, pal: GregalPalette) = shot(name, pal, tap = "work-thinking") {
        Column(Modifier.fillMaxWidth().padding(12.dp)) {
            val steps = listOf(
                WorkStep("t", StepKind.Think, "Raonament", detail = "Primer miro com està feta la mitjana; si la llista és buida cal un ValueError abans de dividir."),
                WorkStep("1", StepKind.Tool, "Llegeix", "calc.py", tool = "read", args = """{"path":"calc.py"}"""),
            )
            CodiWorkGroup(WorkGroup(steps, started = System.currentTimeMillis() - 7000), Activity("model", "Pensant", System.currentTimeMillis()), "", "ca")
        }
    }

    @Test fun openingDark() = opening("codi-opening-fosc", CodiFosc)
    @Test fun openingLight() = opening("codi-opening-clar", CodiClar)
    @Test fun thinkingDark() = thinking("codi-thinking-fosc", CodiFosc)
    @Test fun thinkingLight() = thinking("codi-thinking-clar", CodiClar)

    @Test fun bibliotecariClar() = shot("bibliotecari-clar", LightPal) { librarian() }
    @Test fun bibliotecariFosc() = shot("bibliotecari-fosc", DarkPal) { librarian() }

    @Composable
    private fun librarian() = Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        ShelfBody(org.json.JSONObject("""{"Notes":[
            {"ID":"a1","Kind":"stable","Pinned":true,"Text":"El refugi obre de maig a octubre.","Checked":1766700000,"Due":1767700000,"Source":"Conversa del 12 de desembre"},
            {"ID":"b2","Kind":"temporary","Card":{"Titol":"publica-web"},"Text":"1. Comprova els enllaços.\n2. Puja els canvis.","Due":1767700000}],
            "Learning":{"Drafts":[{"ID":"d1","Name":"copia","Description":"x"}],"Quality":{"b2":{"Uses":4,"Passed":3,"Helpful":2}},"Advice":{"b2":"recheck"}}}"""),
            "ca", false, { _, _, _ -> }) {}
    }

    @Test fun menuModelClar() = shot("menu-model-clar", LightPal) { modelMenu() }
    @Test fun menuModelFosc() = shot("menu-model-fosc", DarkPal) { modelMenu() }

    @Composable
    private fun modelMenu() = Column {
        ModelMenuContent("ca", listOf(ProviderInfo(name = "casa", key = "sí"), ProviderInfo(name = "nuvol", key = "sí")),
            mapOf("casa" to listOf("mistral-nano", "qwen-coder"), "nuvol" to listOf("deepseek-v4.1-flash")),
            ServerState(provider = "casa", model = "mistral-nano", thinkOptions = listOf("default", "no", "low", "high"), thinkEffective = "low"),
            ModelMeta(caps = mapOf("casa/mistral-nano" to ModelCaps(true, true))), {}, {}, {}, {})
    }

    @Test fun importaAgentClar() = shot("importa-agent-clar", LightPal) { importAgent() }
    @Test fun importaAgentFosc() = shot("importa-agent-fosc", DarkPal) { importAgent() }

    @Composable
    private fun importAgent() = Column(Modifier.padding(vertical = 20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        val profiles = androidx.compose.runtime.remember {
            ProfileOffers().apply {
                load(org.json.JSONArray("""[
                    {"ID":"a","Revision":"1","Label":"Hermes · casa","Count":4},
                    {"ID":"b","Revision":"2","Label":"Hermes · feina","Count":2}
                ]"""))
            }
        }
        ProfileNotice(Conn("localhost", "1", ""), "ca", profiles, emptyList()) {}
        Column(Modifier.padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            ImportNote("Agents detectats. Tria quin vols importar.")
            ImportGroup { ImportSource("Hermes · casa") {}; ImportSource("Hermes · feina") {} }
            ImportGroup {
                ImportSelection("ca", listOf(0, 1), setOf(0), emptySet()) {}
                ImportCheck("publica-web", true, {}, help = "web", open = {})
                ImportCheck("copia", false, {}, open = {})
            }
            ImportHeading("On les vols?")
            ImportGroup { ImportChoice("Un vent nou", true) {}; ImportChoice("Vents concrets", false) {} }
            ImportList("Ja hi són", listOf("copia"))
        }
    }
}
