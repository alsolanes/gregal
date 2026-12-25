package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/** Feina ensenya el que t'espera (els permisos pendents) i no només les feines de la colla. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class FeinaScreenTest {
    @get:Rule val ui = createComposeRule()

    @Test fun aRepeatedStepIsPausedAndDoesNotLookLikeACrash() {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply {
            setConn(Conn("127.0.0.1", "9", "t"))
            attachPrefs(Prefs(ApplicationProvider.getApplicationContext()))
            setIdioma("ca")
        }
        fun <T> flow(name: String) = GregalViewModel::class.java.getDeclaredField(name).apply { isAccessible = true }.get(vm) as kotlinx.coroutines.flow.MutableStateFlow<T>
        flow<List<WindTask>?>("_windTasks").value = listOf(WindTask("enc-test", "Prepara el resum", "", "wind:brisa", 0, 0,
            "failed", emptyList(), emptyList(), "", "stuck", state = "blocked"))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) { FeinaScreen(vm) {} }
            }
        }
        ui.onNodeWithText("En pausa").assertExists()
        ui.onNodeWithText("En pausa per repetició", useUnmergedTree = true).assertExists()
        ui.onNodeWithText("stuck").assertDoesNotExist()
    }

    @Test fun aPendingApprovalShowsUnderWaitingForYou() {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        vm.attachPrefs(Prefs(ApplicationProvider.getApplicationContext())); vm.setIdioma("ca")
        vm.handleWindAskEvent(GregalApi.WindStreamEvent.Ask(GregalApi.WindAsk("k1", "approve", name = "bash", kind = "delete",
            what = "rm \"C:/tmp/vell/pendent.txt\"", detail = "cd \"C:/tmp/vell\" && rm -f pendent.txt")))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) { FeinaScreen(vm) {} }
            }
        }
        ui.onNodeWithTag(GregalTopBarTitle, useUnmergedTree = true).assertTextEquals("Feina")
        ui.onNodeWithText("T'espera").assertExists()
        ui.onNodeWithText("Vols que esborri pendent.txt?").assertExists()
        ui.onNodeWithText("Elimina").assertExists()
        // «Fet» heads a lazy section further down: scroll the list to it.
        ui.onNode(hasScrollToNodeAction()).performScrollToNode(hasText("Fet"))
        ui.onNodeWithText("Fet").assertExists()
    }

    // 153: com al web (136), la feina en marxa és una targeta amb la cara de qui la porta, que s'obre al lloc.
    @Test fun aRunningTaskIsACardWithItsOwnersFaceThatOpensInPlace() {
        val xaloc = Wind("xaloc", "Xaloc", "#EFA68F", "Música")
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply { setConn(Conn("127.0.0.1", "9", "t")); attachPrefs(Prefs(ApplicationProvider.getApplicationContext())); setIdioma("ca") }
        fun <T> flow(name: String) = GregalViewModel::class.java.getDeclaredField(name).apply { isAccessible = true }.get(vm) as kotlinx.coroutines.flow.MutableStateFlow<T>
        flow<List<Wind>>("_winds").value = listOf(xaloc)
        flow<List<WindTask>?>("_windTasks").value = listOf(WindTask("t1", "Prepara la llista de concerts", "/w", "rotllana-1", 0, 0, "running",
            listOf("Xaloc", "Gregal"), listOf("concerts.md"), "Cercant sales", ""))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) { FeinaScreen(vm) {} }
            }
        }
        val card = hasAnyAncestor(hasTestTag("feina-card"))
        ui.onNode(hasText("Prepara la llista de concerts") and card, useUnmergedTree = true).assertExists()
        ui.onNode(hasText("En marxa") and card, useUnmergedTree = true).assertExists()
        ui.onNode(SemanticsMatcher.expectValue(WindFaceKey, androidx.compose.ui.graphics.Color(xaloc.argb)) and card, useUnmergedTree = true).assertExists()
        ui.onNodeWithText("concerts.md").assertDoesNotExist()
        ui.onNode(hasTestTag("feina-card-head")).performClick()
        ui.onNodeWithText("concerts.md").assertExists()
        ui.onNodeWithText("Cercant sales").assertExists()
        ui.onNodeWithText("Xaloc · Gregal").assertExists()
        ui.onNodeWithText("Obre el fil").performClick()
        assertEquals("rot:rotllana-1", vm.ventsOpen.value)
    }

    // Feina és una part de l'app, a la barra de baix, amb la insígnia del que t'espera i del que corre.
    @Test fun workIsADestinationWithItsBadge() {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply { setConn(Conn("127.0.0.1", "9", "t")) }
        fun <T> flow(name: String) = GregalViewModel::class.java.getDeclaredField(name).apply { isAccessible = true }.get(vm) as kotlinx.coroutines.flow.MutableStateFlow<T>
        flow<List<WindTask>?>("_windTasks").value = listOf(
            WindTask("t1", "Una web", "/w", "r1", 0, 0, "running", emptyList(), emptyList(), "", ""),
            WindTask("t2", "Un informe", "/w", "r2", 0, 0, "done", emptyList(), emptyList(), "", ""))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) { FeinaScreen(vm) {} }
            }
        }
        ui.onNodeWithTag("nav-chats").assertIsSelected()
        ui.onNodeWithTag("feina-screen").assertExists()
        assertEquals(1, feinaBadge(0, vm.windTasks.value))
        ui.onNodeWithTag("nav-chats").performClick()
        ui.runOnIdle {
            assertEquals(Screen.Company, vm.screen.value)
            assertEquals("chats", vm.ventsPanel.value)
        }
    }

    @Test fun theWorkTabOpensWorkAndBackGoesHome() {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        vm.go(Screen.Company)
        vm.go(Screen.Notes)
        vm.openTab(NavDest.Work)
        assertEquals(Screen.Feina, vm.screen.value)
        assertEquals(emptyList<Screen>(), vm.backStack.value)
        assertEquals(true, vm.back())
        assertEquals(Screen.Company, vm.screen.value)
    }

    @Test fun theBadgeCountsWhatWaitsForYouAndWhatRuns() {
        val running = WindTask("a", "", "", "", 0, 0, "running", emptyList(), emptyList(), "", "")
        assertEquals(0, feinaBadge(0, null))
        assertEquals(3, feinaBadge(2, listOf(running, running.copy(id = "b", status = "done"))))
    }

    // Una feina que ha fallat (o que es va quedar a mitges) es pot treure del tauler; la que corre, no.
    @Test fun aFailedTaskCanBeRemovedFromTheBoard() {
        // The screen polls the board: the server keeps the failed task until it gets the DELETE.
        var removed = false
        val failed = """{"id":"enc-enc-1","task":"Arregla la web","workspace":"/w","thread":"wind:xaloc","created":"2026-12-10T08:00:00Z","updated":"2026-12-10T08:00:00Z","status":"failed","agents":{"xaloc":"Xaloc"},"files":[],"error":"errors anteriors"}"""
        FakeGregal { path ->
            when {
                path.startsWith("/api/winds/tasks?summary=1") -> if (removed) """{"tasks":[]}""" else """{"tasks":[$failed]}"""
                path.startsWith("/api/winds/tasks?id=") -> { removed = true; """{"ok":true}""" }
                else -> """{}"""
            }
        }.use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply {
                setConn(Conn("127.0.0.1", server.port, "t")); attachPrefs(Prefs(ApplicationProvider.getApplicationContext())); setIdioma("ca")
            }
            fun <T> flow(name: String) = GregalViewModel::class.java.getDeclaredField(name).apply { isAccessible = true }.get(vm) as kotlinx.coroutines.flow.MutableStateFlow<T>
            flow<List<WindTask>?>("_windTasks").value = listOf(
                WindTask("enc-enc-1", "Arregla la web", "/w", "wind:xaloc", 0, 0, "failed", listOf("Xaloc"), emptyList(), "", "errors anteriors"),
                WindTask("t2", "Un joc", "/w", "r2", 0, 0, "running", emptyList(), emptyList(), "", ""))
            ui.setContent {
                CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                    MaterialTheme(colorScheme = LightPal.scheme()) { FeinaScreen(vm) {} }
                }
            }
            ui.onNodeWithTag("feines-list").performScrollToNode(hasText("Arregla la web"))
            ui.onAllNodesWithTag("feina-remove").assertCountEquals(1)
            ui.onNodeWithTag("feina-remove").performClick()
            ui.onNodeWithText("Treure aquesta feina?").assertExists()
            ui.onNodeWithTag("feina-remove-confirm").performClick()
            ui.waitUntil(5_000) { server.requests.any { it.startsWith("DELETE /api/winds/tasks?id=enc-enc-1") } }
            ui.waitUntil(5_000) { ui.onAllNodesWithText("Arregla la web").fetchSemanticsNodes().isEmpty() }
        }
    }
}
