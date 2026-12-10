package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onAllNodesWithTag
import androidx.compose.ui.test.onFirst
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
import xyz.solanes.gregal.data.GregalApi.VentStreamEvent
import java.io.File

/**
 * El punt del xat d'un vent: hi és mentre treballa, un toc obre el rastre i un
 * altre el tanca; en acabar desapareix i la resposta duu «N passos». Les
 * captures van a android/output/ (fora de git) per mirar-les.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class TurnTraceUiTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val wind = Vent("mestral", "Mestral", "#A8CDE2", "web")
    private lateinit var vm: GregalViewModel

    @Suppress("UNCHECKED_CAST")
    private fun <T> flow(name: String) = when (name) {
        "_windChat" -> vm.vents.windChat
        "_windBusy" -> vm.vents.windBusy
        "_windLive" -> vm.vents.windLive
        "_windTrace" -> vm.vents.windTrace
        "_windTraceDone" -> vm.vents.windTraceDone
        else -> error("camp desconegut: $name")
    } as MutableStateFlow<T>

    private val history = listOf(
        GregalViewModel.PetMsg("user", "Fes-me una pàgina per a la botiga i prova-la", ts = 1_764_000_000_000L),
    )

    private val working = listOf(
        VentStreamEvent.Trace("thinking", 1, text = "La persona vol una pàgina senzilla. Primer miro què hi ha a la carpeta i si ja hi ha un index.html; després escric la pàgina i la provo amb npm test."),
        VentStreamEvent.Trace("tool", 1, "t1", "glob", """{"pattern":"web/**"}"""),
        VentStreamEvent.Trace("tool_result", 1, "t1", "glob", result = "web/index.html\nweb/styles.css", ok = true),
        VentStreamEvent.Trace("tool", 2, "t2", "read", """{"path":"web/index.html"}"""),
        VentStreamEvent.Trace("tool_result", 2, "t2", "read", result = "<!doctype html>\n<html lang=\"ca\">\n  <head><title>Botiga</title></head>\n  <body>…</body>\n</html>", ok = true),
        VentStreamEvent.Trace("tool", 3, "t3", "write", """{"path":"web/index.html","content":"<!doctype html>\n<html lang=\"ca\">\n<body>\n<h1>Botiga</h1>\n</body>\n</html>"}"""),
        VentStreamEvent.Trace("tool_result", 3, "t3", "write", result = "ok: 6 línies", ok = true),
        VentStreamEvent.Trace("tool", 4, "t4", "bash", """{"command":"npm test"}"""),
    )

    private fun traceOf(events: List<VentStreamEvent>) = events.fold(TurnTraceLogic.start(42L)) { t, e -> TurnTraceLogic.reduce(t, e) }

    private fun open(dark: Boolean = false, chat: List<GregalViewModel.PetMsg> = history, busy: Boolean = true, trace: TurnTrace? = traceOf(working),
                     live: VentLive = VentLive(phase = "tool", tool = "bash", step = 4)) {
        // Sense posició desada el fil salta al final en obrir-se: aquí no cal (i en un test fa curses).
        ChatPositions.saved["wind:" + wind.id] = 0 to 0
        vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply { setConn(Conn("127.0.0.1", "9", "t")) }
        flow<Map<String, List<GregalViewModel.PetMsg>>>("_windChat").value = mapOf(wind.id to chat)
        if (busy) {
            flow<Set<String>>("_windBusy").value = setOf(wind.id)
            flow<Map<String, VentLive>>("_windLive").value = mapOf(wind.id to live)
            if (trace != null) flow<Map<String, TurnTrace>>("_windTrace").value = mapOf(wind.id to trace)
        }
        val pal = if (dark) DarkPal else LightPal
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) { VentConversation(vm, "ca", wind, onBack = {}) }
            }
        }
        ui.mainClock.advanceTimeBy(800)
    }

    private fun finish(reply: String, trace: TurnTrace?) {
        ui.runOnIdle {
            flow<Map<String, TurnTrace>>("_windTrace").value = emptyMap()
            if (trace != null) flow<Map<String, TurnTrace>>("_windTraceDone").value = mapOf(TurnTraceLogic.key(wind.id, reply) to TurnTraceLogic.finish(trace))
            flow<Map<String, List<GregalViewModel.PetMsg>>>("_windChat").value = mapOf(wind.id to history + GregalViewModel.PetMsg("pet", reply, ts = 1_764_000_060_000L))
            flow<Set<String>>("_windBusy").value = emptySet()
            flow<Map<String, VentLive>>("_windLive").value = emptyMap()
        }
        ui.mainClock.advanceTimeBy(800)
    }

    /** Un toc: l'estat que canvia el clic s'aplica (amb el rellotge aturat no ho fa ningú més). */
    private fun tap(node: androidx.compose.ui.test.SemanticsNodeInteraction) {
        node.performClick()
        ui.runOnIdle { androidx.compose.runtime.snapshots.Snapshot.sendApplyNotifications() }
        ui.mainClock.advanceTimeBy(500)
    }

    private fun save(name: String) {
        ui.mainClock.advanceTimeBy(400)
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("../output/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun `mentre treballa hi ha el punt i la seva linia, i el toc obre i tanca el rastre`() {
        open()
        ui.onNodeWithTag("wind-work-dot", useUnmergedTree = true).assertExists()
        ui.onNodeWithText("Executant npm test", useUnmergedTree = true).assertExists()
        ui.onNodeWithTag("turn-trace").assertDoesNotExist()
        save("vents-punt-1-treballant")

        tap(ui.onNodeWithTag("wind-typing"))
        ui.onNodeWithTag("turn-trace").assertExists()
        ui.onAllNodesWithTag("trace-tool").assertCountEquals(4)
        ui.onAllNodesWithTag("trace-thinking").assertCountEquals(1)
        save("vents-punt-2-obert")

        // Una eina es desplega: arguments i resultat.
        tap(ui.onAllNodesWithTag("trace-tool")[1])
        ui.onNodeWithText("path: web/index.html", useUnmergedTree = true).assertExists()
        save("vents-punt-3-eina")

        tap(ui.onNodeWithTag("wind-typing"))
        ui.onNodeWithTag("turn-trace").assertDoesNotExist()
    }

    @Test fun `en directe, el que arriba de nou hi entra sol`() {
        open(trace = traceOf(working.take(2)))
        tap(ui.onNodeWithTag("wind-typing"))
        ui.onAllNodesWithTag("trace-tool").assertCountEquals(1)
        ui.runOnIdle { flow<Map<String, TurnTrace>>("_windTrace").value = mapOf(wind.id to traceOf(working)) }
        ui.mainClock.advanceTimeBy(500)
        ui.onAllNodesWithTag("trace-tool").assertCountEquals(4)
    }

    @Test fun `en acabar el punt marxa i la resposta du n passos que torna a obrir el rastre`() {
        open()
        val reply = "Fet: la pàgina és a web/index.html i els tests passen."
        finish(reply, traceOf(working + VentStreamEvent.Trace("tool_result", 4, "t4", "bash", result = "4 passing", ok = true)))
        ui.onNodeWithTag("wind-work-dot", useUnmergedTree = true).assertDoesNotExist()
        ui.onNodeWithTag("wind-typing").assertDoesNotExist()
        ui.onNodeWithText("5 passos", useUnmergedTree = true).assertExists()
        save("vents-punt-4-acabat")
        tap(ui.onNodeWithTag("turn-steps"))
        save("vents-punt-5-acabat-obert")
        ui.onNodeWithTag("turn-trace").assertExists()
        save("vents-punt-5-acabat-obert")
    }

    @Test fun `una resposta sense passos no du res`() {
        open(trace = traceOf(listOf(VentStreamEvent.Token("Hola"))), live = VentLive(phase = "thinking"))
        ui.onNodeWithText("Pensant…", useUnmergedTree = true).assertExists()
        finish("Hola!", traceOf(listOf(VentStreamEvent.Token("Hola"))).takeIf { it.steps > 0 })
        ui.onNodeWithTag("turn-steps").assertDoesNotExist()
        ui.onNodeWithTag("wind-typing").assertDoesNotExist()
    }

    @Test fun `fosc obert`() {
        open(dark = true)
        tap(ui.onNodeWithTag("wind-typing"))
        tap(ui.onAllNodesWithTag("trace-thinking").onFirst())
        save("vents-punt-6-fosc-pensament")
    }
}
