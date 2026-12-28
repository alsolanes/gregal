package xyz.solanes.gregal

import android.app.Application
import android.os.Looper
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import java.util.concurrent.atomic.AtomicBoolean
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h800dp")
class WindLibraryCompactTest {
    @get:Rule val ui = createComposeRule()

    private val source = """{"id":"active-ada","wind":{"id":"ada","name":"Ada","created":"first"},"kind":"active","compact":true,"skillCount":1}"""
    private val target = """{"id":"active-iris","wind":{"id":"iris","name":"Iris","created":"second"},"kind":"active","compact":true,"skillCount":0}"""
    private val catalog = """{"items":[$source,$target]}"""
    private val headers = """"skillKeys":["r-1"],"skills":[{"Nom":"caixa","Titol":"Tancament","Descripcio":"Suma dels imports"}]"""
    private val detail = """{"items":[${source.dropLast(1)},"memory":"Acta privada","revision":"source-v1",$headers}]}"""
    private val document = """{"item":"active-ada","skill":"r-1","text":"Comprova el registre Q42"}"""

    private fun vm(server: GregalTestServer): GregalViewModel {
        val app = ApplicationProvider.getApplicationContext<Application>()
        return GregalViewModel(app).also {
            it.attachPrefs(Prefs(app))
            it.setIdioma("ca")
            it.setConn(server.conn())
        }
    }

    private fun waitFor(predicate: () -> Boolean) = ui.waitUntil(10000) {
        shadowOf(Looper.getMainLooper()).idle()
        predicate()
    }

    @Test fun libraryReadsOnlyTheRequestedSnapshotAndOneDocument() {
        GregalTestServer { path, _ ->
            when {
                path.contains("&skill=") -> document
                path.contains("&item=") -> detail
                else -> catalog
            }
        }.use { server ->
            val vm = vm(server)
            ui.setContent { CompositionLocalProvider(LocalPal provides LightPal) {
                MaterialTheme(colorScheme = LightPal.scheme()) { WindLibraryDialog(vm, "ca") {} }
            } }
            waitFor { ui.onAllNodesWithText("Ada").fetchSemanticsNodes().isNotEmpty() }
            assertTrue(server.requests.any { it.first.startsWith("GET /api/winds/library?compact=1 ") })
            assertFalse(server.requests.any { it.first.contains("&item=") })
            ui.onNodeWithText("Ada").performClick()
            waitFor { ui.onAllNodesWithText("Tancament").fetchSemanticsNodes().isNotEmpty() }
            assertTrue(server.requests.any { it.first.contains("&item=active-ada") })
            assertFalse(server.requests.any { it.first.contains("&skill=") })
            ui.onNodeWithText("Tancament").performScrollTo().performClick()
            waitFor { ui.onAllNodesWithText("Comprova el registre Q42", substring = true).fetchSemanticsNodes().isNotEmpty() }
            val opened = server.requests.single { it.first.contains("&skill=") }
            assertTrue(opened.first.contains("&name=caixa&skill=r-1"))
            assertFalse(server.requests.any { it.first.contains("active-iris") || it.first.startsWith("POST /api/winds/library") })
        }
    }

    @Test fun staleIdentifiersAndIncompleteHeadersNeverOpen() {
        GregalTestServer { path, _ ->
            when {
                path.contains("&skill=") -> document.replace("r-1", "r-2")
                path.contains("&item=") -> detail.replace("first", "new-wind")
                else -> catalog
            }
        }.use { server ->
            val api = server.conn().api()
            val summary = api.getWindLibrary().first()
            assertTrue(summary.summary && !summary.sameInformation(summary))
            assertTrue(runCatching { api.libraryDetail(summary) }.isFailure)
            val item = GregalApi.parseWindLibrary(detail).single()
            assertTrue(runCatching { api.librarySkill(item, item.skills.single()) }.isFailure)
            assertTrue(runCatching { GregalApi.parseWindLibrary(detail.replace("[\"r-1\"]", "[]")) }.isFailure)
        }
    }

    @Test fun onlyConfirmedInformationIsWrittenAndAChangedVersionCannotBeSent() {
        val changed = AtomicBoolean(true)
        val assigned = AtomicBoolean(false)
        val loseReadback = AtomicBoolean(true)
        val updated = target.replace("skillCount\":0", "skillCount\":1")
        GregalTestServer { path, _ ->
            when {
                path.startsWith("POST /api/winds/library") -> {
                    assigned.set(true)
                    """{"ok":true}"""
                }
                path.contains("item=active-ada") -> if (changed.get()) detail.replace("source-v1", "source-v2") else detail
                path.contains("item=active-iris") -> if (assigned.get())
                    """{"items":[${updated.dropLast(1)},"revision":"b2",$headers}]}"""
                    else """{"items":[${target.dropLast(1)},"revision":"b1"}]}"""
                path.startsWith("GET /api/winds/library") -> when {
                    !assigned.get() -> catalog
                    loseReadback.getAndSet(false) -> "{}"
                    else -> catalog.replace(target, updated)
                }
                path.startsWith("GET /api/winds") -> """{"winds":[{"id":"ada","name":"Ada"},{"id":"iris","name":"Iris"}]}"""
                else -> "{}"
            }
        }.use { server ->
            val vm = vm(server)
            val item = GregalApi.parseWindLibrary(detail).single()
            val wind = GregalApi.parseWindLibrary(catalog).last().wind
            var result: Boolean? = null
            fun assign() {
                result = null
                vm.assignWindLibrary(item, wind, false, true) { result = it }
                waitFor { result != null }
            }
            assign()
            assertEquals(false, result)
            assertFalse(assigned.get())
            changed.set(false)
            assign()
            assertEquals(false, result)
            assertTrue(assigned.get())
            // The assignment reached the server. Confirm by reading the
            // destination after a lost response, without another POST.
            assign()
            assertEquals(true, result)
            val writes = server.requests.filter { it.first.startsWith("POST /api/winds/library") }
            val req = JSONObject(writes.single().second)
            assertEquals("source-v1", req.getString("review"))
            assertEquals("second", req.getString("targetCreated"))
            assertTrue(req.getBoolean("knowledge"))
            assertFalse(req.getBoolean("memory"))
            assertFalse(server.requests.any { it.first.contains("&skill=") })
        }
    }

    @Test fun changingTheSourceShowsARefreshActionAndSuccessOpensTheVerifiedDestination() {
        val edited = AtomicBoolean(false)
        val written = AtomicBoolean(false)
        val updated = target.replace("skillCount\":0", "skillCount\":1")
        GregalTestServer { path, _ ->
            when {
                path.startsWith("POST /api/winds/library") -> {
                    written.set(true)
                    """{"ok":true}"""
                }
                path.contains("&item=active-ada") -> if (edited.get()) detail.replace("source-v1", "source-v2") else detail
                path.contains("&item=active-iris") -> if (written.get())
                    """{"items":[${updated.dropLast(1)},"revision":"b2",$headers}]}"""
                else """{"items":[${target.dropLast(1)},"revision":"b1"}]}"""
                path.startsWith("GET /api/winds/library") -> if (written.get()) catalog.replace(target, updated) else catalog
                path.startsWith("GET /api/winds") -> """{"winds":[{"id":"ada","name":"Ada"},{"id":"iris","name":"Iris"}]}"""
                else -> "{}"
            }
        }.use { server ->
            val owner = vm(server)
            ui.setContent { CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) { WindLibraryDialog(owner, "ca") {} }
            } }
            fun tap(label: String) {
                waitFor { ui.onAllNodesWithText(label).fetchSemanticsNodes().isNotEmpty() }
                ui.onNodeWithText(label).performClick()
            }
            fun assign() {
                tap("Ada")
                tap(tr("ca", "app.library.assign"))
                val confirm = tr("ca", "app.library.confirm")
                ui.onNodeWithText(confirm).assertIsNotEnabled()
                tap("Iris")
                ui.onNodeWithText(confirm).assertIsNotEnabled()
                tap(tr("ca", "app.library.knowledgeOption") + " · 1")
                tap(confirm)
            }
            assign()
            edited.set(true)
            tap(tr("ca", "app.library.confirm"))
            tap("Actualitza la llista")
            assertFalse(written.get())
            waitFor { !owner.windLibrary.value.loading }
            assign()
            tap(tr("ca", "app.library.confirm"))
            tap(tr("ca", "app.library.success"))
            waitFor { ui.onAllNodesWithText("Tancament").fetchSemanticsNodes().isNotEmpty() }
            ui.onNodeWithText("Iris").assertExists()
            val writes = server.requests.filter { it.first.startsWith("POST /api/winds/library") }
            assertEquals("source-v2", JSONObject(writes.single().second).getString("review"))
        }
    }
}
