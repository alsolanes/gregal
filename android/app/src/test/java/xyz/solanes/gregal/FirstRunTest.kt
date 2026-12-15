package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import java.util.concurrent.CopyOnWriteArrayList
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h720dp")
class FirstRunTest {
    @get:Rule val ui = createComposeRule()

    @Test fun bothOriginsAreExplicit() {
        val actions = mutableListOf<String>()
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    OriginWelcome("ca", false, { actions.add("phone") }, { actions.add("server") })
                }
            }
        }
        ui.onNodeWithTag("welcome-logo").assertIsDisplayed()
        assertTrue(actions.isEmpty())
        ui.onNodeWithTag("start-phone").assertIsDisplayed().performClick()
        ui.onNodeWithTag("start-server").assertIsDisplayed().performClick()
        assertEquals(listOf("phone", "server"), actions)
    }

    @Test fun oldProfilesKeepTheirOrigin() {
        val app = ApplicationProvider.getApplicationContext<Application>()
        val prefs = Prefs(app)
        assertFalse(prefs.hasOrigin)
        prefs.localToken = "fixture"
        assertTrue(prefs.hasOrigin)
        prefs.localToken = ""
        prefs.save("example.org", "443", "fixture", "member")
        assertTrue(prefs.hasOrigin)
        assertEquals(Prefs.TARGET_REMOTE, prefs.target)
        prefs.target = Prefs.TARGET_LOCAL
        assertEquals(Prefs.TARGET_LOCAL, prefs.target)
    }

    @Test fun customProviderSavesOnce() = saveProvider(custom = true)
    @Test fun catalogKeyAlsoSelectsTheDefaultModel() = saveProvider(custom = false)

    @Test fun rejectedKeyNeverPersists() = saveProvider(false, "rejected")

    @Test fun qrAcceptsOnlyPrivateAddressesAndOneTimeTickets() {
        val ticket = "a".repeat(48)
        assertNotNull(PhonePairLink.parse("gregal://pair/192.168.5.4/8097#$ticket"))
        for (host in listOf("127.0.0.1", "172.32.0.1", "0.0.0.0", "10.0.0.256", "010.0.0.1", "user@example.org")) {
            assertNull(PhonePairLink.parse("gregal://pair/$host/8097#$ticket"))
        }
        assertNull(PhonePairLink.parse("gregal://pair/10.0.0.1/99999#$ticket"))
        assertNull(PhonePairLink.parse("gregal://pair/10.0.0.1/8097#short"))
    }

    private fun saveProvider(custom: Boolean, status: String = "available") {
        val posts = CopyOnWriteArrayList<JSONObject>()
        GregalTestServer { request, body ->
            when {
                request.startsWith("POST /api/providers ") -> {
                    posts.add(JSONObject(body))
                    """{"msg":"ok","status":"$status"}"""
                }
                request.startsWith("GET /api/providers ") -> """{"catalog":[{"name":"demo","label":"Demo","local":false}],"providers":[]}"""
                else -> "{}"
            }
        }.use { server ->
            val app = ApplicationProvider.getApplicationContext<Application>()
            val vm = GregalViewModel(app)
            vm.attachPrefs(Prefs(app))
            vm.setConn(server.conn().copy(local = true))
            val lang = vm.idioma.value
            var done = false
            ui.setContent {
                CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                    MaterialTheme(colorScheme = DarkPal.scheme()) {
                        ModelWelcome(vm, lang, true) { done = true }
                    }
                }
            }
            ui.waitUntil(10000) { ui.onAllNodesWithText("Demo").fetchSemanticsNodes().isNotEmpty() }
            if (custom) {
                ui.onNodeWithText(tr(lang, "app.setup.newProvider"), substring = true).performScrollTo().performClick()
                ui.onNodeWithText(tr(lang, "app.setup.name")).performTextInput("work")
                ui.onNodeWithText(tr(lang, "app.setup.url")).performTextInput("https://example.org/v1")
            }
            ui.onNodeWithText(tr(lang, "app.menu.keyPlaceholder")).performTextInput("fixture-key")
            ui.onNodeWithText(tr(lang, if (custom) "app.setup.add" else "app.setup.save")).performScrollTo().assertIsEnabled().performClick()
            ui.waitUntil(10000) {
                org.robolectric.Shadows.shadowOf(android.os.Looper.getMainLooper()).idle()
                done || vm.provMsg.value.isNotBlank() && !vm.providerSetupBusy.value
            }
            if (status == "rejected") {
                assertFalse(done)
                assertEquals(listOf("check_key"), posts.map { it.getString("action") })
                return
            }
            assertTrue(vm.provMsg.value, done)
            assertEquals(if (custom) listOf("add") else listOf("check_key", "key", "preset"), posts.map { it.getString("action") })
            assertEquals("fixture-key", posts.first().getString("key"))
            assertTrue(posts.all { it.getString("name") == if (custom) "work" else "demo" })
        }
    }
}
