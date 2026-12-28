package xyz.solanes.gregal

import android.app.Application
import android.content.Context
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** Les converses de Codi a Xats, amb la carpeta on treballen (abans en un altre mode). */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h1600dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CodeInboxTest {
    @get:Rule val ui = createComposeRule()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    @Before fun clean() {
        app.getSharedPreferences("gregal", Context.MODE_PRIVATE).edit().clear().commit()
    }

    private val sessions = listOf(
        SessionInfo("s3", 12, "", "Login rebutja tokens caducats", "2026-12-06T10:00:00Z", workspace = "/home/anna/botiga"),
        SessionInfo("w1", 4, "", "Company Mestral", "2026-12-06T09:00:00Z", workspace = "/home/anna/botiga"),
        SessionInfo("s2", 3, "", "Fill", "2026-12-06T08:00:00Z", workspace = "/home/anna/botiga", parent = "s3"),
        SessionInfo("s1", 5, "", "Tests del parser", "2026-12-05T08:00:00Z", workspace = "C:\\dev\\web", missing = true),
        SessionInfo("s0", 0, "", "Buida", "2026-12-05T07:00:00Z", workspace = "/home/anna/botiga"),
        SessionInfo("s9", 7, "", "Migració", "2026-12-04T07:00:00Z", workspace = "/srv/wt/feat", projectDir = "/home/anna/api"),
    )

    @Test fun onlyTheAgentsOwnTopLevelConversationsThatStillExist() {
        // Ni les dels vents (ja hi són), ni subsessions, ni carpetes esborrades, ni buides.
        assertEquals(listOf("s3", "s9"), codeInbox(sessions).map { it.name })
    }

    @Test fun eachRowSaysItsFolderAndTheProjectWinsOverAWorktree() {
        val rows = codeInbox(sessions)
        assertEquals("botiga", rows[0].folder)
        assertEquals("api", rows[1].folder)
    }

    @Test fun theSearchFindsByTitleOrFolder() {
        assertEquals(listOf("s3"), codeInbox(sessions, "tokens").map { it.name })
        assertEquals(listOf("s9"), codeInbox(sessions, "api").map { it.name })
    }

    @Test fun folderNamesAndTimesAreRead() {
        assertEquals("botiga", folderName("/home/anna/botiga/"))
        assertEquals("web", folderName("C:\\dev\\web"))
        assertEquals("", folderName(" "))
        assertEquals(1796551200000L, sessionMillis("2026-12-06T10:00:00Z"))
        assertEquals(1796551200000L, sessionMillis("2026-12-06T11:00:00+01:00"))
        assertEquals(0L, sessionMillis("ahir"))
    }

    private val sessionsJson = """[
        {"name":"s3","msgs":12,"title":"Login rebutja tokens caducats","at":"2026-12-06T10:00:00Z","workspace":"/home/anna/botiga"},
        {"name":"w1","msgs":4,"title":"Company Mestral","at":"2026-12-06T09:00:00Z","workspace":"/home/anna/botiga"}
    ]"""

    private fun idleUntil(done: () -> Boolean) {
        val deadline = System.nanoTime() + 10_000_000_000L
        while (!done() && System.nanoTime() < deadline) {
            org.robolectric.Shadows.shadowOf(android.os.Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(200))
            ui.waitForIdle()
            Thread.sleep(5)
        }
    }

    private fun chats(server: FakeGregal): GregalViewModel {
        val vm = GregalViewModel(app)
        vm.attachPrefs(Prefs(app))
        vm.setIdioma("ca")
        vm.setConn(Conn("127.0.0.1", server.port, "t"))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) { CompanyScreen(vm) {} }
            }
        }
        ui.runOnIdle { vm.openVentsPanel("chats") }
        idleUntil { ui.onAllNodesWithText("Login rebutja tokens caducats").fetchSemanticsNodes().isNotEmpty() }
        return vm
    }

    private fun server() = FakeGregal { path ->
        when {
            path.startsWith("/api/sessions") -> sessionsJson
            path.startsWith("/api/resume") -> """{"transcript":[{"role":"user","content":"hola"}],"msgs":1}"""
            else -> "{}"
        }
    }

    @Test fun theChatsListShowsCodeConversationsWithTheirFolderAndOpensThem() {
        server().use { server ->
            val vm = chats(server)
            ui.onNodeWithText("Login rebutja tokens caducats").assertExists()
            ui.onNodeWithText("a botiga").assertExists()
            // La del vent (Company Mestral) no surt dues vegades com a conversa de codi.
            ui.onNodeWithText("Company Mestral").assertDoesNotExist()
            ui.onNodeWithText("Login rebutja tokens caducats").performClick()
            idleUntil { vm.screen.value == Screen.Chat && server.requests.any { it.startsWith("POST /api/resume") } }
            assertTrue(server.requests.any { it.startsWith("POST /api/resume") })
            assertEquals(Screen.Chat, vm.screen.value)
        }
    }

    @Test fun windChatsAppearAboveCodeSessions() {
        FakeGregal { path ->
            when {
                path == "/api/winds" -> """{"winds":[{"id":"brisa","name":"Brisa","color":"#A8CDE2","role":"recerca"}]}"""
                path.startsWith("/api/sessions") -> sessionsJson
                else -> "{}"
            }
        }.use { server ->
            chats(server)
            idleUntil { ui.onAllNodesWithText("Brisa").fetchSemanticsNodes().isNotEmpty() }
            val wind = ui.onNodeWithText("Brisa").fetchSemanticsNode().boundsInRoot
            val code = ui.onNodeWithText("Login rebutja tokens caducats").fetchSemanticsNode().boundsInRoot
            assertTrue("Vents before code", wind.bottom <= code.top)
        }
    }

    @Test fun theCodeFilterLeavesOnlyCodeConversations() {
        server().use { server ->
            chats(server)
            ui.onNodeWithContentDescription("Més filtres").performClick()
            ui.onNodeWithText(ventsCopy("ca", "code")).performClick()
            ui.onNodeWithText("Login rebutja tokens caducats").assertExists()
            ui.onNodeWithText(tr("ca", "app.shared.section")).assertDoesNotExist()
        }
    }

    @Test fun anActiveNoticeLeavesCreateTouchable() {
        server().use { server ->
            val vm = chats(server)
            val notice = "S’ha actualitzat la llista"
            ui.runOnIdle { vm._notice.value = notice }
            idleUntil { ui.onAllNodesWithText(notice).fetchSemanticsNodes().isNotEmpty() }
            val add = ui.onNodeWithContentDescription(tr("ca", "app.vents.create"))
            val bar = ui.onNodeWithTag("inbox-notice").assertIsDisplayed().fetchSemanticsNode().boundsInRoot
            assertTrue("The whole notice must sit above Create", bar.bottom <= add.fetchSemanticsNode().boundsInRoot.top)
            add.performClick()
            ui.onNodeWithText(codeNewLabel("ca")).assertIsDisplayed()
            ui.onNodeWithText("Importa un agent").assertExists()
        }
    }

    // Programar ja no obre una conversa de Codi: un xat amb un vent i, a sobre, la carpeta.
    @Test fun thePlusMenuCodesWithAWindInAFolder() {
        server().use { server ->
            val vm = chats(server)
            ui.onNodeWithContentDescription(tr("ca", "app.vents.create")).performClick()
            ui.onNodeWithText(codeNewLabel("ca")).performClick()
            idleUntil { vm.screen.value == Screen.Carpeta }
            assertTrue(server.requests.none { it.startsWith("POST /api/new") })
            assertEquals(Screen.Carpeta, vm.screen.value)
        }
    }
}
