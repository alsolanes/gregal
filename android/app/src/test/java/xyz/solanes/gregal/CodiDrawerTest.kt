package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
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
import org.robolectric.annotation.LooperMode

/**
 * El calaix de Codi té un sol lloc per a cada cosa: sense la secció dels vents
 * (el selector Codi | Vents ja hi porta) i una sola fila d'automatització.
 * El que només hi havia a Activitat i a Grafs s'obre des d'Automatitzacions.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h1600dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CodiDrawerTest {
    @get:Rule val ui = createComposeRule()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    // Un servidor que no respon: les pantalles carreguen i no hi arriba res de real.
    private fun vm(local: Boolean = false): GregalViewModel = GregalViewModel(app).also {
        it.attachPrefs(Prefs(app))
        it.setIdioma("ca")
        it.setConn(Conn("127.0.0.1", "9", "", local = local))
    }

    private fun drawer(vm: GregalViewModel) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    val screen by vm.screen.collectAsState()
                    GregalDrawerContent(vm, "ca", screen, true, "", "", "", nav = { vm.go(it) }, close = {})
                }
            }
        }
    }

    private fun rowLabels(): List<String> =
        ui.onAllNodes(hasClickAction() and SemanticsMatcher.keyIsDefined(SemanticsProperties.Selected))
            .fetchSemanticsNodes().map { n ->
                n.config.getOrNull(SemanticsProperties.Text)?.joinToString("") { it.text }.orEmpty()
            }

    private fun openCode() = ui.onNodeWithText(tr("ca", "app.nav.sectionCode")).performScrollTo().performClick()

    @Test fun theDrawerHasOneRowPerPlace() {
        drawer(vm())
        // Amb Programar obert, totes les files: cap es repeteix.
        openCode()
        val labels = rowLabels()
        assertEquals("cap fila repetida: $labels", labels.distinct(), labels)
        ui.onNodeWithText(tr("ca", "app.nav.ventet")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "nav.activity")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "graphs.title")).assertDoesNotExist()
        assertEquals(1, labels.count { it == tr("ca", "nav.automations") })
    }

    // Abans Notes era dins d'«Eines», només al calaix de Codi: ara és a la vista per a tothom.
    @Test fun notesIsInTheDrawerWithoutUnfoldingAnything() {
        val vm = vm()
        drawer(vm)
        ui.onNodeWithText(tr("ca", "nav.notes")).performScrollTo().performClick()
        ui.runOnIdle { assertEquals(Screen.Notes, vm.screen.value) }
    }

    // Les eines (Docs, automatitzacions, Desat, Notes) van sota un sol títol:
    // abans queien després del bloc de Codi i semblaven converses.
    @Test fun toolsLiveUnderOneHeading() {
        drawer(vm())
        ui.onNodeWithText("Eines").assertExists()
        ui.onNodeWithText(tr("ca", "saved.title")).assertExists()
        ui.onNodeWithText(ventsCopy("ca", "explore")).performScrollTo().assertExists()
    }

    // Programar va plegat: encarregar i el backlog hi són a dins.
    @Test fun theCodeGroupHoldsDelegateAndBacklogFolded() {
        drawer(vm())
        for (key in listOf("app.drawer.delegate", "nav.backlog", "nav.new")) ui.onNodeWithText(tr("ca", key)).assertDoesNotExist()
        openCode()
        ui.onNodeWithText(tr("ca", "app.drawer.delegate")).assertExists()
        ui.onNodeWithText(tr("ca", "nav.backlog")).performScrollTo().performClick()
        ui.onNodeWithText(tr("ca", "nav.backlog")).assertIsSelected()
    }

    @Test fun codeConversationsOpensTheProjectTree() {
        val vm = vm()
        drawer(vm)
        openCode()
        ui.onNodeWithText("Converses de codi").performScrollTo().performClick()
        ui.runOnIdle { assertEquals(Screen.Sessions, vm.screen.value) }
        ui.onNodeWithText("Converses de codi").assertIsSelected()
    }

    // El peu: Configuració (el servidor hi és a dins) i tu (l'avatar porta al teu nom).
    @Test fun theFootHoldsSettingsAndYou() {
        val vm = vm()
        drawer(vm)
        ui.onNodeWithText(tr("ca", "app.settings.title")).assertExists()
        ui.onNodeWithText(tr("ca", "app.server.switch")).assertDoesNotExist()
        ui.onNodeWithTag("user-avatar").performClick()
        ui.runOnIdle {
            assertEquals(Screen.Prefs, vm.screen.value)
            assertEquals(PrefsPage.General, vm.prefsPage.value)
        }
    }

    @Test fun recentConversationsAreTheFiveNewestOfTheProjectPlusTheOpenOne() {
        val all = (1..8).map { SessionInfo("c$it", 2, "", workspace = if (it == 2) "C:/altre" else "C:/botiga", current = it == 8) }
        assertEquals(listOf("c1", "c3", "c4", "c5", "c6", "c8"), drawerRecentSessions(all, "C:/botiga/").map { it.name })
        assertEquals(listOf("c1", "c2", "c3", "c4", "c5"), drawerRecentSessions(all.map { it.copy(current = false) }, "").map { it.name })
    }

    // Una conversa d'una carpeta que ja no existeix no surt al calaix (obrir-la fallaria).
    @Test fun recentConversationsSkipFoldersThatNoLongerExist() {
        val all = listOf(
            SessionInfo("a", 2, "", workspace = "C:/botiga"),
            SessionInfo("b", 2, "", workspace = "C:/botiga", missing = true),
            SessionInfo("c", 2, "", workspace = "C:/botiga"),
        )
        assertEquals(listOf("a", "c"), drawerRecentSessions(all, "C:/botiga").map { it.name })
    }

    // Cap fila surt en blanc: un títol buit o que comença per un salt de línia cau a la primera línia amb text, al nom o a «sense títol».
    @Test fun drawerTitlesAreNeverBlank() {
        assertEquals("Segona", drawerSessionTitle(SessionInfo("n", 1, "", title = "\n  \nSegona\nres"), "ca"))
        assertEquals("conversa-x", drawerSessionTitle(SessionInfo("conversa-x", 1, "", title = "   "), "ca"))
        assertEquals(tr("ca", "app.sess.untitled"), drawerSessionTitle(SessionInfo(" ", 1, "", title = ""), "ca"))
    }

    // Una notificació d'un job obre Activitat: el calaix hi marca Automatitzacions.
    @Test fun automationsIsSelectedOnActivityAndGraphs() {
        val vm = vm()
        drawer(vm)
        for (s in listOf(Screen.Jobs, Screen.Flows, Screen.Automatitzacions)) {
            ui.runOnIdle { vm.go(s) }
            ui.onNodeWithText(tr("ca", "nav.automations")).assertIsSelected()
        }
    }

    private fun automations(vm: GregalViewModel) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    val screen by vm.screen.collectAsState()
                    when (screen) {
                        Screen.Jobs -> JobsScreen(vm) {}
                        Screen.Flows -> FlowsScreen(vm) {}
                        else -> AutomatitzacionsScreen(vm) {}
                    }
                }
            }
        }
        ui.runOnIdle { vm.go(Screen.Automatitzacions) }
    }
}
