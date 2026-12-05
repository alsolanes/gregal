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
        it.setSimpleVents(false)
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

    @Test fun theCodiDrawerHasOneRowPerPlaceAndNoWindsSection() {
        drawer(vm())
        // Amb Feina i Eines oberts, totes les files i les dues opcions del selector:
        // «Vents» només hi ha de ser una vegada.
        for (key in listOf("app.drawer.work", "app.nav.sectionTools")) ui.onNodeWithText(tr("ca", key)).performScrollTo().performClick()
        val labels = rowLabels()
        assertEquals("cap fila repetida: $labels", labels.distinct(), labels)
        ui.onNodeWithText("Els teus vents").assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "app.nav.ventet")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "nav.activity")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "graphs.title")).assertDoesNotExist()
        assertEquals(1, labels.count { it == tr("ca", "nav.automations") })
    }

    @Test fun notesStaysReachableFromCodiUnderTools() {
        val vm = vm()
        drawer(vm)
        // «Eines» va plegat: Notes hi és a dins.
        ui.onNodeWithText(tr("ca", "nav.notes")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "app.nav.sectionTools")).performScrollTo().performClick()
        ui.onNodeWithText(tr("ca", "nav.notes")).performScrollTo().performClick()
        ui.runOnIdle { assertEquals(Screen.Notes, vm.screen.value) }
    }

    // Barra neta (2026-12-04): la conversa nova, les converses i «Totes les
    // converses»; Feina i Eines plegats; cap fila «Xat» ni Preferències a la vista.
    @Test fun theCodiDrawerShowsConversationsWorkAndToolsFolded() {
        drawer(vm())
        for (key in listOf("nav.new", "nav.convs", "app.drawer.allConversations", "app.drawer.work", "app.nav.sectionTools"))
            ui.onNodeWithText(tr("ca", key)).assertExists()
        for (key in listOf("app.nav.chat", "nav.backlog", "app.carpeta.title", "prefs.title", "app.server.switch"))
            ui.onNodeWithText(tr("ca", key)).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "app.drawer.work")).performScrollTo().performClick()
        ui.onNodeWithText(tr("ca", "app.drawer.delegate")).assertExists()
        ui.onNodeWithText(tr("ca", "nav.backlog")).performScrollTo().performClick()
        ui.onNodeWithText(tr("ca", "nav.backlog")).assertIsSelected()
    }

    @Test fun allConversationsOpensTheList() {
        val vm = vm()
        drawer(vm)
        ui.onNodeWithText(tr("ca", "app.drawer.allConversations")).performClick()
        ui.runOnIdle { assertEquals(Screen.Sessions, vm.screen.value) }
        ui.onNodeWithText(tr("ca", "app.drawer.allConversations")).assertIsSelected()
    }

    // El peu és l'avatar: el seu menú porta Preferències i canviar de servidor.
    @Test fun theAvatarMenuHoldsPreferencesAndSwitchServer() {
        val vm = vm()
        drawer(vm)
        ui.onNodeWithTag("user-avatar").performClick()
        ui.onNodeWithText(tr("ca", "app.drawer.profile")).assertExists()
        ui.onNodeWithText(tr("ca", "app.server.switch")).assertExists()
        ui.onNodeWithText(tr("ca", "prefs.title")).performClick()
        ui.runOnIdle { assertEquals(Screen.Prefs, vm.screen.value) }
        ui.onNodeWithText(tr("ca", "app.server.switch")).assertDoesNotExist()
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
