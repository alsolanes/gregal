package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.shadows.ShadowLooper

/** Un encàrrec que es va quedar a mitges es pot eliminar per sempre, no només reprendre. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class EncarrecRemoveUiTest {
    @get:Rule val ui = createComposeRule()

    private val stopped = WindEncarrec(id = "enc-1", wind = "xaloc", goal = "Una web de receptes", state = "stopped", resumable = true)

    private fun strip(item: WindEncarrec, removed: MutableList<String>, acted: MutableList<String>) = ui.setContent {
        CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
            MaterialTheme(colorScheme = LightPal.scheme()) {
                EncarrecsStrip(listOf(item), "ca", Color.Blue, onRemove = { removed += it.id }) { _, act -> acted += act }
            }
        }
    }

    @Test fun aStoppedTaskIsDeletedOnlyAfterConfirming() {
        val removed = mutableListOf<String>()
        val acted = mutableListOf<String>()
        strip(stopped, removed, acted)
        ui.onNodeWithTag("encarrec-resume").assertExists()
        ui.onNodeWithTag("encarrec-remove").performClick()
        ui.onNodeWithText("«Una web de receptes» s'elimina per sempre", substring = true).assertExists()
        ui.onNodeWithText("Cancel·la").performClick()
        assertEquals(emptyList<String>(), removed)
        ui.onNodeWithTag("encarrec-remove").performClick()
        ui.onNodeWithTag("encarrec-remove-confirm").performClick()
        assertEquals(listOf("enc-1"), removed)
        assertEquals(emptyList<String>(), acted)
    }

    @Test fun aWorkingTaskMustBeStoppedFirst() {
        strip(stopped.copy(state = "running"), mutableListOf(), mutableListOf())
        ui.onNodeWithTag("encarrec-stop").assertExists()
        ui.onNodeWithTag("encarrec-remove").assertDoesNotExist()
    }

    private fun remove(server: GregalTestServer): GregalViewModel {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply { setConn(server.conn()) }
        vm._encarrecs.value = mapOf("xaloc" to listOf(stopped))
        vm.removeEncarrec("xaloc", "enc-1")
        assertTrue("la targeta marxa de seguida", vm.encarrecs.value["xaloc"].orEmpty().isEmpty())
        ui.waitUntil(10_000) {
            ShadowLooper.idleMainLooper()
            server.requests.toList().any { it.first.startsWith("GET /api/winds/encarrecs?wind=xaloc") }
        }
        assertTrue(server.requests.toString(), server.requests.toList().any { it.first.startsWith("DELETE /api/winds/tasks?id=enc-1 ") })
        return vm
    }

    @Test fun deletingCallsTheServerAndTheCardLeavesAtOnce() {
        GregalTestServer { _, _ -> """{"ok":true,"items":[]}""" }.use { remove(it) }
    }

    @Test fun withoutConnectionTheCardComesBackWhereItWas() {
        GregalTestServer(status = { _, _ -> 503 }) { _, _ -> "{}" }.use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply { setConn(server.conn()) }
            val list = listOf(stopped.copy(id = "enc-0"), stopped, stopped.copy(id = "enc-2"))
            vm._encarrecs.value = mapOf("xaloc" to list)
            vm.removeEncarrec("xaloc", "enc-1")
            assertEquals(listOf("enc-0", "enc-2"), vm.encarrecs.value["xaloc"].orEmpty().map { it.id })
            ui.waitUntil(10_000) { ShadowLooper.idleMainLooper(); vm.encarrecs.value["xaloc"] == list }
        }
    }

    @Test fun aReadThatWasOnItsWayDoesNotBringTheCardBack() {
        GregalTestServer { r, _ ->
            if (r.startsWith("DELETE")) """{"ok":true}"""
            else """{"items":[{"id":"enc-1","wind":"xaloc","state":"stopped"},{"id":"enc-2","wind":"xaloc","state":"done"}]}"""
        }.use { server ->
            val vm = remove(server)
            ui.waitUntil(10_000) { ShadowLooper.idleMainLooper(); vm.encarrecs.value["xaloc"].orEmpty().isNotEmpty() }
            assertEquals(listOf("enc-2"), vm.encarrecs.value["xaloc"].orEmpty().map { it.id })
        }
    }

    @Test fun ifTheServerRefusesTheCardComesBack() {
        GregalTestServer(status = { r, _ -> if (r.startsWith("DELETE")) 409 else 200 }) { _, _ ->
            """{"items":[{"id":"enc-1","wind":"xaloc","state":"running"}]}"""
        }.use { server ->
            val vm = remove(server)
            ui.waitUntil(10_000) { ShadowLooper.idleMainLooper(); vm.encarrecs.value["xaloc"].orEmpty().any { it.id == "enc-1" } }
        }
    }
}
