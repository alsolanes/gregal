package xyz.solanes.gregal

import android.app.Application
import android.content.Context
import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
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
import java.io.File

/**
 * La llista de converses amb projectes plegables i subsessions niuades, com
 * la barra lateral web. Captures a `build/session-tree/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class SessionTreeUiTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    // Final del dia d'avui, no l'hora real: «fa 6 hores» ha de ser avui també de matinada.
    private val now = java.time.ZonedDateTime.now().withHour(23).withMinute(0).withSecond(0).withNano(0)
    private fun at(hours: Long) = now.minusHours(hours).toInstant().toString()
    /** El «when» del servidor (dia-mes hora:minut), que és el que llegeix `ago`. */
    private fun moment(hours: Long) = now.minusHours(hours).format(java.time.format.DateTimeFormatter.ofPattern("dd-MM HH:mm"))

    // Com /api/sessions: la més nova primer.
    private val sessions = listOf(
        SessionInfo("proves", 6, moment(1), "Proves del carret", at(1), workspace = "C:/dev/botiga/.gregal/worktrees/nou",
            projectDir = "C:/dev/botiga", parent = "carret"),
        SessionInfo("pagament", 3, moment(2), "Test del pagament amb targeta", at(2), workspace = "C:/dev/botiga/.gregal/worktrees/nou",
            projectDir = "C:/dev/botiga", parent = "proves"),
        SessionInfo("carret", 14, moment(3), "Afegir el carret a la botiga", at(3), current = true, workspace = "C:/dev/botiga",
            projectDir = "C:/dev/botiga"),
        SessionInfo("serp", 9, moment(5), "Joc de la serp", at(5), workspace = "C:/dev/jocs", projectDir = "C:/dev/jocs"),
        SessionInfo("canelons", 4, moment(6), "Recepta de canelons", at(6), workspace = "C:/Users/ada", projectDir = ""),
        SessionInfo("notes", 2, moment(30), "Notes de la reunió", at(30), projectDir = "", pinned = true),
        SessionInfo("antiga", 7, moment(24 * 10), "Conversa antiga", at(24 * 10)),
    )

    private lateinit var vm: GregalViewModel
    private val lang get() = vm.idioma.value

    private fun show(pal: GregalPalette = DarkPal): GregalViewModel {
        vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        // Lluny de qualsevol servidor de desenvolupament al port per defecte.
        (vm.conn as MutableStateFlow).value = Conn("127.0.0.1", "1", "")
        (vm.idioma as MutableStateFlow).value = "ca"
        (vm.sessions as MutableStateFlow).value = sessions
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) { SessionsScreen(vm) {} }
            }
        }
        ui.mainClock.advanceTimeBy(600)
        return vm
    }

    private fun save(name: String) {
        // Sense servidor, la càrrega deixa un avís de connexió a sobre de la llista.
        vm.clearNotice()
        ui.onAllNodesWithContentDescription("Dismiss").fetchSemanticsNodes().forEach { _ ->
            ui.onAllNodesWithContentDescription("Dismiss")[0].performClick()
        }
        ui.mainClock.advanceTimeBy(600)
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/session-tree/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    private fun top(tag: String) = ui.onNodeWithTag(tag, useUnmergedTree = true).fetchSemanticsNode().boundsInRoot.top
    private fun left(tag: String) = ui.onNodeWithTag(tag, useUnmergedTree = true).fetchSemanticsNode().boundsInRoot.left

    @Test fun projectsOnTopSubsessionsNestedAndTheRestBelowEachOnce() {
        show()
        save("dark")
        // El projecte d'ara surt obert; l'altre, plegat amb el compte.
        ui.onNodeWithText("botiga").assertExists()
        ui.onNodeWithText("jocs").assertExists()
        ui.onNodeWithText("Joc de la serp").assertDoesNotExist()
        assertTrue(top("project-c:/dev/botiga") < top("conv-carret"))
        assertTrue(top("conv-carret") < top("conv-proves"))
        assertTrue(top("conv-proves") < top("conv-pagament"))
        assertTrue(top("conv-pagament") < top("project-c:/dev/jocs"))
        assertTrue(top("project-c:/dev/jocs") < top("conv-notes"))
        assertTrue(top("conv-notes") < top("conv-canelons"))
        // Cada subsessió, un graó més endins que la mare.
        assertTrue(left("conv-carret") < left("conv-proves"))
        assertTrue(left("conv-proves") < left("conv-pagament"))
        // Cap conversa surt dues vegades (la llista és mandrosa: les de sota no es componen).
        sessions.forEach { assertTrue(ui.onAllNodesWithTag("conv-" + it.name, useUnmergedTree = true).fetchSemanticsNodes().size <= 1) }
        ui.onNodeWithText(tr(lang, "app.sess.pinned")).assertExists()
        ui.onNodeWithText(tr(lang, "app.sess.today")).assertExists()
    }

    @Test fun lightTheme() {
        show(LightPal)
        ui.onNodeWithTag("project-c:/dev/jocs").performClick()
        ui.mainClock.advanceTimeBy(600)
        save("light-jocs-open")
        ui.onNodeWithText("Joc de la serp").assertExists()
    }

    @Test fun foldingAMotherHidesItsSubsessionsAndIsRemembered() {
        show()
        ui.onNodeWithTag("twist-carret", useUnmergedTree = true).performClick()
        ui.mainClock.advanceTimeBy(600)
        save("dark-carret-folded")
        ui.onNodeWithTag("conv-proves").assertDoesNotExist()
        ui.onNodeWithTag("conv-pagament").assertDoesNotExist()
        ui.onNodeWithText("2").assertExists()
        // Una altra obertura (instància nova sobre les mateixes preferències) ho recorda.
        val prefs = ApplicationProvider.getApplicationContext<Application>()
            .getSharedPreferences(SessionFolds.PREFS, Context.MODE_PRIVATE)
        val again = SessionFolds(prefs)
        assertFalse(again.groupOpen("carret"))
        assertTrue(again.projectOpen("c:/dev/botiga"))
        assertFalse(again.projectOpen("c:/dev/jocs"))
    }

    @Test fun searchOpensWhatItFinds() {
        show()
        ui.onNode(hasSetTextAction()).performTextInput("serp")
        ui.mainClock.advanceTimeBy(600)
        ui.onNodeWithText("Joc de la serp").assertExists()
        ui.onNodeWithTag("conv-carret").assertDoesNotExist()
    }
}

/** Els desplegats sobre SharedPreferences: es desen, es recuperen i es revelen. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class SessionFoldsTest {
    private val prefs get() = ApplicationProvider.getApplicationContext<Application>()
        .getSharedPreferences(SessionFolds.PREFS, Context.MODE_PRIVATE)

    private val items = listOf(
        SessionInfo("filla", 1, "", projectDir = "C:/botiga", parent = "mare"),
        SessionInfo("mare", 1, "", projectDir = "C:/botiga"),
        SessionInfo("altra", 1, "", projectDir = "C:/jocs"),
    )

    @Test fun theCurrentProjectOpensByItselfAndStaysOpen() {
        val f = SessionFolds(prefs)
        assertTrue(f.projectOpen("c:/botiga", "C:/botiga/"))
        assertFalse(f.projectOpen("c:/jocs", "C:/botiga"))
        f.keepCurrentOpen("C:/botiga")
        // Canviar de projecte no plega el d'abans.
        assertTrue(SessionFolds(prefs).projectOpen("c:/botiga", "C:/jocs"))
        f.toggleProject("c:/botiga", "C:/botiga")
        assertFalse(SessionFolds(prefs).projectOpen("c:/botiga", "C:/botiga"))
    }

    @Test fun revealOpensTheProjectAndMothersOnlyOncePerConversation() {
        val f = SessionFolds(prefs)
        f.toggleGroup("mare")
        assertFalse(f.groupOpen("mare"))
        f.reveal(items, "filla")
        assertTrue(f.groupOpen("mare"))
        assertTrue(f.projectOpen("c:/botiga"))
        f.toggleGroup("mare")
        // La mateixa conversa no la torna a obrir, ni després de tancar l'app.
        f.reveal(items, "filla")
        SessionFolds(prefs).reveal(items, "filla")
        assertFalse(SessionFolds(prefs).groupOpen("mare"))
        assertEquals(false, SessionFolds(prefs).projectOpen("c:/jocs"))
    }
}
