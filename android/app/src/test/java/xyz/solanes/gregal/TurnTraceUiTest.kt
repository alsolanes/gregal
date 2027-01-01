package xyz.solanes.gregal

import android.app.Application
import androidx.compose.ui.test.performTextInput
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.height
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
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
import androidx.compose.ui.test.hasScrollToIndexAction
import androidx.compose.ui.test.performScrollToIndex
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipe
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import xyz.solanes.gregal.GregalApi.WindStreamEvent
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
    private val viewport = androidx.compose.runtime.mutableStateOf(851.dp)
    private val wind = Wind("mestral", "Mestral", "#A8CDE2", "web")
    private lateinit var vm: GregalViewModel

    private inline fun <reified T> fixtureField(name: String): T =
        GregalViewModel::class.java.getDeclaredField(name).apply { isAccessible = true }.get(vm) as T

    private fun <T> flow(name: String): MutableStateFlow<T> = fixtureField(name)

    private val history = listOf(
        GregalViewModel.PetMsg("user", "Fes-me una pàgina per a la botiga i prova-la", ts = 1_764_000_000_000L),
    )

    private val working = listOf(
        WindStreamEvent.Trace("thinking", 1, text = "La persona vol una pàgina senzilla. Primer miro què hi ha a la carpeta i si ja hi ha un index.html; després escric la pàgina i la provo amb npm test."),
        WindStreamEvent.Trace("tool", 1, "t1", "glob", """{"pattern":"web/**"}"""),
        WindStreamEvent.Trace("tool_result", 1, "t1", "glob", result = "web/index.html\nweb/styles.css", ok = true),
        WindStreamEvent.Trace("tool", 2, "t2", "read", """{"path":"web/index.html"}"""),
        WindStreamEvent.Trace("tool_result", 2, "t2", "read", result = "<!doctype html>\n<html lang=\"ca\">\n  <head><title>Botiga</title></head>\n  <body>…</body>\n</html>", ok = true),
        WindStreamEvent.Trace("tool", 3, "t3", "write", """{"path":"web/index.html","content":"<!doctype html>\n<html lang=\"ca\">\n<body>\n<h1>Botiga</h1>\n</body>\n</html>"}"""),
        WindStreamEvent.Trace("tool_result", 3, "t3", "write", result = "ok: 6 línies", ok = true),
        WindStreamEvent.Trace("tool", 4, "t4", "bash", """{"command":"npm test"}"""),
    )

    private fun traceOf(events: List<WindStreamEvent>) = events.fold(TurnTraceLogic.start(42L)) { t, e -> TurnTraceLogic.reduce(t, e) }

    private fun open(dark: Boolean = false, chat: List<GregalViewModel.PetMsg> = history, busy: Boolean = true, trace: TurnTrace? = traceOf(working),
                     live: WindLive = WindLive(phase = "tool", tool = "bash", step = 4)) {
        vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply { setConn(Conn("127.0.0.1", "9", "t")) }
        flow<Map<String, List<GregalViewModel.PetMsg>>>("_windChat").value = mapOf(wind.id to chat)
        if (busy) {
            flow<Set<String>>("_windBusy").value = setOf(wind.id)
            flow<Map<String, WindLive>>("_windLive").value = mapOf(wind.id to live)
            if (trace != null) flow<Map<String, TurnTrace>>("_windTrace").value = mapOf(wind.id to trace)
        }
        val pal = if (dark) DarkPal else LightPal
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) { Box(Modifier.height(viewport.value)) { WindConversation(vm, "ca", wind, onBack = {}) } }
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
            flow<Map<String, WindLive>>("_windLive").value = emptyMap()
        }
        ui.mainClock.advanceTimeBy(800)
    }

    /** Un toc: l'estat que canvia el clic s'aplica (amb el rellotge aturat no ho fa ningú més). */
    private fun tap(node: androidx.compose.ui.test.SemanticsNodeInteraction) {
        node.performClick()
        ui.runOnIdle { androidx.compose.runtime.snapshots.Snapshot.sendApplyNotifications() }
        ui.mainClock.advanceTimeBy(500)
    }

    @Test fun darkChatKeepsActivityVisibleAndModelVisibleAtRest() {
        open(dark = true, chat = listOf(history.first().copy(text = "Bon dia")),
            trace = traceOf(working.take(1)), live = WindLive(phase = "thinking"))
        val icon = ui.onNodeWithTag("wind-work-dot", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        val label = ui.onNodeWithTag("wind-work-label", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        val model = ui.onNodeWithTag("vents-model-chip", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        val mode = ui.onNodeWithTag("persistent-mode", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        org.junit.Assert.assertTrue("mode $mode, model $model", mode.right <= model.left && mode.top == model.top &&
            mode.width > 0 && model.width > 0)
        org.junit.Assert.assertTrue(icon.right <= label.left)
        save("vents-chat-dark")
    }

    @Test fun resizedViewportLeavesTheDraftAndLastMessageAboveTheKeyboard() {
        open(dark = true, chat = List(25) { history.first().copy(text = "Missatge $it") }, busy = false)
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("vents-composer-field").performTextInput("Bon dia")
        viewport.value = 390.dp
        ui.waitForIdle()
        ui.mainClock.advanceTimeBy(800)
        val bar = ui.onNodeWithTag("vents-composer-bar", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        val last = ui.onNodeWithText("Missatge 24", useUnmergedTree = true).fetchSemanticsNode().boundsInRoot
        org.junit.Assert.assertTrue(last.bottom <= bar.top && last.height > 0 && bar.bottom <= 390 * ui.density.density)
        save("vents-chat-resized")
    }

    @Test fun missatgesSotaLaCapcaleraFlotant() {
        open(chat = List(25) { history.first().copy(text = "Missatge $it de la conversa de prova") }, busy = false)
        val header = ui.onNodeWithTag("chat-header")
        val top = header.fetchSemanticsNode().boundsInRoot
        val list = ui.onNode(hasScrollToIndexAction())
        val bar = ui.onNodeWithTag("vents-composer-bar", useUnmergedTree = true)
        val bottom = bar.fetchSemanticsNode().boundsInRoot
        val last = ui.onNodeWithText("Missatge 24 de la conversa de prova", useUnmergedTree = true)
        org.junit.Assert.assertTrue(last.fetchSemanticsNode().boundsInRoot.bottom <= bottom.top)
        org.junit.Assert.assertTrue(list.fetchSemanticsNode().boundsInRoot.bottom >= bottom.bottom)
        list.performScrollToIndex(0)
        ui.mainClock.advanceTimeBy(600)
        fun firstY() = ui.onNodeWithText("Missatge 0 de la conversa de prova", useUnmergedTree = true)
            .fetchSemanticsNode().boundsInRoot.top
        org.junit.Assert.assertTrue(firstY() >= top.bottom)
        list.performTouchInput {
            swipe(center, center.copy(y = center.y - top.height * .85f), durationMillis = 900)
        }
        ui.mainClock.advanceTimeBy(500)
        org.junit.Assert.assertEquals(top, header.fetchSemanticsNode().boundsInRoot)
        org.junit.Assert.assertEquals(bottom, bar.fetchSemanticsNode().boundsInRoot)
        org.junit.Assert.assertTrue(firstY() < top.bottom)
        save("vents-capcalera-flotant")
    }

    private fun save(name: String) {
        ui.mainClock.advanceTimeBy(400)
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("../output/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun longTraceShowsLatestStepsAndNamesHiddenErrors() {
        val t = TurnTraceLogic.fromWork("trace", MsgWork(1000, 9,
            listOf(MsgWorkStep("skill", "{}", failed = true)) + (1..8).map { MsgWorkStep("read", """{"path":"$it.html"}""") }))
        open(trace = t)
        tap(ui.onNodeWithTag("wind-typing"))
        ui.onAllNodesWithTag("trace-tool").assertCountEquals(6)
        ui.onNodeWithText("Mostra 3 passos anteriors · 1 error", useUnmergedTree = true).assertExists()
        ui.onNodeWithText("Ha llegit 8.html", useUnmergedTree = true).assertExists()
        tap(ui.onNodeWithTag("trace-earlier"))
        ui.onAllNodesWithTag("trace-tool").assertCountEquals(9)
        ui.onNodeWithText("No ha pogut consultar les instruccions", useUnmergedTree = true).assertExists()
    }

    @Test fun openDetailsHaveOnlyOneLiveThinkingLabel() {
        val t = traceOf(working.dropLast(1) + WindStreamEvent.Trace("thinking", 4, text = "Final check"))
        open(trace = t, live = WindLive(phase = "thinking"))
        tap(ui.onNodeWithTag("wind-typing"))
        ui.onAllNodesWithTag("trace-thinking").assertCountEquals(1)
        ui.onNodeWithText("Raonament del model", useUnmergedTree = true).assertExists()
        ui.onNodeWithText("Final check", useUnmergedTree = true).assertDoesNotExist()
        ui.onAllNodesWithTag("trace-tool").assertCountEquals(3)
    }

    @Test fun thinkingBeforeFirstActionIsNeverDuplicated() {
        open(trace = traceOf(working.take(1)), live = WindLive(phase = "thinking"))
        tap(ui.onNodeWithTag("wind-typing"))
        ui.onNodeWithText("Preparant la resposta…", useUnmergedTree = true).assertExists()
        ui.onNodeWithText("Raonament del model", useUnmergedTree = true).assertExists()
    }

    @Test fun liveTurnAndBackgroundTrackingShareOneProgressRow() {
        open()
        ui.runOnIdle {
            val threads = fixtureField<MutableMap<String, String>>("selectedWindThreads")
            threads[wind.id] = "same"
            val job = WindEncarrec(id = "job", wind = wind.id, thread = "same", state = "live", goal = "Web")
            flow<Map<String, List<WindEncarrec>>>("_encarrecs").value = mapOf(wind.id to listOf(job))
        }
        ui.mainClock.advanceTimeBy(800)
        ui.onAllNodesWithTag("wind-typing").assertCountEquals(1)
        ui.onNodeWithTag("wind-working-stop").assertDoesNotExist()
        ui.onNodeWithText("Executant npm test", useUnmergedTree = true).assertExists()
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
        finish(reply, traceOf(working + WindStreamEvent.Trace("tool_result", 4, "t4", "bash", result = "4 passing", ok = true)))
        ui.onNodeWithTag("wind-work-dot", useUnmergedTree = true).assertDoesNotExist()
        ui.onNodeWithTag("wind-typing").assertDoesNotExist()
        ui.onNodeWithText("4 passos", useUnmergedTree = true).assertExists()
        save("vents-punt-4-acabat")
        tap(ui.onNodeWithTag("turn-steps"))
        save("vents-punt-5-acabat-obert")
        ui.onNodeWithTag("turn-trace").assertExists()
        save("vents-punt-5-acabat-obert")
    }

    @Test fun `una resposta sense passos no du res`() {
        open(trace = traceOf(listOf(WindStreamEvent.Token("Hola"))), live = WindLive(phase = "thinking"))
        ui.onNodeWithText("Preparant la resposta…", useUnmergedTree = true).assertExists()
        finish("Hola!", traceOf(listOf(WindStreamEvent.Token("Hola"))).takeIf { it.steps > 0 })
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
