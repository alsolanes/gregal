package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** La safata «Avui» pintada amb dades d'exemple, en fosc i en clar (build/avui/avui-*.png). */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h1500dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class AvuiTrayUiTest {
    @get:Rule val ui = createComposeRule()

    private val winds = listOf(
        Wind("xaloc", "Xaloc", "#EFA68F", "agenda"),
        Wind("gregal", "Gregal", "#4F5BE8", "notícies"),
        Wind("garbi", "Garbí", "#29BCA3", "casa"),
    )

    private fun sample() = AvuiView(
        date = "2026-11-10",
        now = listOf(
            AvuiCard("c1", "xaloc", "Xaloc", "brief", "now", "Truca al dentista abans de les 12",
                why = "Ho vas apuntar dilluns i encara és obert", days = 2,
                actions = listOf(AvuiAction("Més detalls", "Explica'm més"), AvuiAction("Recorda-m'ho demà", "Recorda-m'ho demà"))),
            AvuiCard("c2", "garbi", "Garbí", "feina:r1", "now", "La comparativa de neveres és a punt",
                why = "Tres models per sota de 900 €", actions = listOf(AvuiAction("Explica'm el resultat", "Explica'm"))),
        ),
        fyi = listOf(
            AvuiCard("c3", "gregal", "Gregal", "heart", "fyi", "Plourà a partir de les 17 h",
                why = "Agafa paraigua si surts tard", held = true, feedback = "useful"),
        ),
        ahead = listOf(
            AvuiCard("c4", "xaloc", "Xaloc", "brief", "ahead", "Divendres sopar a casa de la Marta",
                why = "Compra el vi dijous"),
        ),
        done = listOf(AvuiCard("c0", "xaloc", "Xaloc", "remind", "now", "Paga la quota", state = "done")),
        held = 2,
        settings = AvuiSettings("22:00", "08:00", "calm", ""),
    )

    @Test fun fetTreuLaTargetaIElsBotonsDecideixen() {
        var view by mutableStateOf(sample())
        val acts = mutableListOf<Pair<String, String>>()
        val runs = mutableListOf<String>()
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides false, LocalPal provides DarkPal) {
                AvuiTray("ca", view, winds, false,
                    onAct = { id, a -> acts += id to a; view = AvuiLogic.apply(view, id, a) },
                    onRun = { c, a -> runs += c.wind + ":" + a.prompt }, onSettings = { _, _ -> }, onRetry = {})
            }
        }
        ui.onAllNodesWithTag("avui-done", useUnmergedTree = true)[0].performClick()
        ui.waitForIdle()
        assertEquals("c1" to "done", acts.single())
        ui.onNodeWithText("Truca al dentista abans de les 12").assertDoesNotExist()
        ui.onNodeWithText("2 fetes avui").assertExists()
        // El resum de dalt també el porta: aquí es prova el de la targeta de la safata.
        ui.onNode(hasText("Explica'm el resultat") and hasAnyAncestor(hasTestTag("avui-card-c2"))).performClick()
        assertEquals(listOf("garbi:Explica'm"), runs)
    }

    @Test fun laTargetaDiuLOficiDelVentQueHiPortaLaNovetat() {
        // La cara de la targeta d'Avui és de 30 dp i no porta l'eina de l'ofici:
        // un vent del paquet sense rol es reconeix per l'especialitat traduïda.
        val oreig = Wind("oreig", "Oreig", "#EFA68F", "", specialty = "music")
        val view = AvuiView("2026-11-10",
            listOf(AvuiCard("c9", "oreig", "Oreig", "brief", "now", "Concert de nit al pavelló", why = "Porta la jaqueta")),
            emptyList(), emptyList(), emptyList(), 0, AvuiSettings())
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides false, LocalPal provides DarkPal) {
                AvuiTray("ca", view, winds + oreig, false,
                    onAct = { _, _ -> }, onRun = { _, _ -> }, onSettings = { _, _ -> }, onRetry = {})
            }
        }
        ui.onNode(hasText("música") and hasAnyAncestor(hasTestTag("avui-card-c9")), useUnmergedTree = true).assertExists()
        ui.onNode(hasText("Oreig") and hasAnyAncestor(hasTestTag("avui-card-c9")), useUnmergedTree = true).assertExists()
    }

    @Test fun laVigilanciaPausadaEsRepren() {
        val pausa = AvuiCard("p1", "xaloc", "Xaloc", "pausa", "now", "He deixat de mirar: preus del lloguer",
            actions = listOf(AvuiAction("Torna a mirar-ho", "Torna a vigilar: preus del lloguer")))
        val acts = mutableListOf<Pair<String, String>>()
        val runs = mutableListOf<String>()
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides false, LocalPal provides LightPal) {
                AvuiTray("ca", AvuiView("2026-11-10", listOf(pausa), emptyList(), emptyList(), emptyList(), 0, AvuiSettings()),
                    winds, false, onAct = { id, a -> acts += id to a }, onRun = { c, _ -> runs += c.id },
                    onSettings = { _, _ -> }, onRetry = {})
            }
        }
        // El xip de sempre només ho demanaria al xat, que no la pot reprendre.
        ui.onNodeWithText("Torna a mirar-ho").assertDoesNotExist()
        ui.onNodeWithTag("avui-resume").assertTextEquals("Torna-hi").performClick()
        assertEquals("p1" to "resume", acts.single())
        assertTrue(runs.isEmpty())
    }
}
