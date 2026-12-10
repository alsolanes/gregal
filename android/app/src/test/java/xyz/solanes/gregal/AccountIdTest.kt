package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.os.Looper
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.performTextInput
import androidx.test.core.app.ApplicationProvider
import java.net.ServerSocket
import java.util.concurrent.CopyOnWriteArrayList
import kotlin.concurrent.thread
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

/** «carla@gregal.example.org»: el servidor surt del que va després de l'@ i només cal la contrasenya. */
@RunWith(RobolectricTestRunner::class)
class AccountIdTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    @Test fun `la mateixa regla que l'escriptori`() {
        assertEquals(AccountAddress("carla", ServerAddress("https://gregal.example.org", "")), AccountId.parse("carla@gregal.example.org"))
        assertEquals("https://gregal.example.org", AccountId.parse(" carla@gregal.example.org ")!!.server.let { baseUrlOf(it.host, it.port) })
        // A casa: http i el port 8097; amb port, el seu.
        assertEquals(ServerAddress("192.168.1.20", "8097"), AccountId.parse("pau@192.168.1.20")!!.server)
        assertEquals("http://192.168.1.20:8097", AccountId.parse("pau@192.168.1.20")!!.server.let { baseUrlOf(it.host, it.port) })
        assertEquals(ServerAddress("192.168.1.20", "9000"), AccountId.parse("pau@192.168.1.20:9000")!!.server)
        assertEquals(ServerAddress("nas.local", "8097"), AccountId.parse("pau@nas.local")!!.server)
        assertEquals(ServerAddress("100.100.1.2", "8097"), AccountId.parse("pau@100.100.1.2")!!.server)
        assertEquals(ServerAddress("https://gregal.example.org", "8443"), AccountId.parse("carla@https://gregal.example.org:8443/")!!.server)
        assertEquals("192.168.1.20:8097", AccountId.parse("pau@192.168.1.20")!!.serverLabel)
        // No són comptes.
        assertNull("una adreça sola", AccountId.parse("gregal.example.org"))
        assertNull("una URL amb usuari", AccountId.parse("https://carla@gregal.example.org"))
        assertNull(AccountId.parse("@gregal.example.org"))
        assertNull(AccountId.parse("carla@"))
        assertNull(AccountId.parse("car la@gregal.example.org"))
        assertNull("http fora de casa", AccountId.parse("carla@http://gregal.example.org"))
        assertNull("amb camí", AccountId.parse("carla@gregal.example.org/x"))
    }

    @Test fun `escrivint el compte, l'app prova el servidor i entra amb la contrasenya sola`() {
        LoginServer().use { server ->
            val app = ApplicationProvider.getApplicationContext<Application>()
            val prefs = Prefs(app)
            prefs.target = Prefs.TARGET_REMOTE
            val vm = GregalViewModel(app)
            vm.attachPrefs(prefs)
            ui.setContent {
                CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                    MaterialTheme(colorScheme = DarkPal.scheme()) { PairingScreen(vm, prefs, intro = false) }
                }
            }
            val lang = vm.idioma.value
            ui.onNodeWithTag("pair-host").performTextInput("carla@127.0.0.1:${server.port}")
            ui.onNodeWithText(tr(lang, "app.pair.asAccount", "carla", "127.0.0.1:${server.port}")).assertExists()
            // Ni usuari ni pestanyes: només la contrasenya.
            ui.onAllNodesWithText(tr(lang, "app.pair.user")).fetchSemanticsNodes().let { assertEquals(0, it.size) }
            ui.onAllNodesWithText(tr(lang, "app.pair.tabKey")).fetchSemanticsNodes().let { assertEquals(0, it.size) }
            ui.waitUntil(5_000) { ui.onAllNodesWithText(tr(lang, "app.pair.probe.locked")).fetchSemanticsNodes().isNotEmpty() }
            ui.onNodeWithTag("pair-password").performScrollTo().performTextInput("secret-pass")
            ui.onNodeWithText(tr(lang, "app.pair.login")).performScrollTo().assertIsDisplayed().performClick()
            ui.waitUntil(5_000) { server.logins.isNotEmpty() }
            val body = JSONObject(server.logins.first())
            assertEquals("carla", body.getString("user"))
            assertEquals("secret-pass", body.getString("password"))
            // entra() continua a Dispatchers.Main: el rellotge de Compose no el mou, el looper sí.
            ui.waitUntil(5_000) { shadowOf(Looper.getMainLooper()).idle(); Prefs(app).token == "tok-carla" }
            assertEquals("127.0.0.1", Prefs(app).host)
            assertEquals(server.port.toString(), Prefs(app).port)
            assertEquals("carla", Prefs(app).usuari)
        }
    }

    /** /api/health → 401 (un Gregal amb comptes); /api/login → un token; la resta, 404. */
    private class LoginServer : AutoCloseable {
        private val socket = ServerSocket(0)
        val port: Int get() = socket.localPort
        val logins = CopyOnWriteArrayList<String>()
        private val acceptor = thread(isDaemon = true) {
            while (!socket.isClosed) {
                val client = try { socket.accept() } catch (_: Exception) { break }
                thread(isDaemon = true) { client.use { answer(it) } }
            }
        }

        private fun answer(client: java.net.Socket) {
            val reader = client.getInputStream().bufferedReader()
            val line = reader.readLine() ?: return
            var length = 0
            while (true) {
                val header = reader.readLine() ?: break
                if (header.isEmpty()) break
                if (header.startsWith("Content-Length:", ignoreCase = true)) length = header.substringAfter(':').trim().toInt()
            }
            val raw = CharArray(length).also { var n = 0; while (n < length) { val r = reader.read(it, n, length - n); if (r < 0) break; n += r } }
            val (status, body) = when {
                line.startsWith("GET /api/health") -> "401 Unauthorized" to """{"error":"cal token"}"""
                line.startsWith("POST /api/login") -> { logins += String(raw); "200 OK" to """{"token":"tok-carla","user":"carla","admin":false,"roots":[]}""" }
                else -> "404 Not Found" to "{}"
            }
            val out = body.toByteArray()
            client.getOutputStream().apply {
                write("HTTP/1.1 $status\r\nContent-Type: application/json\r\nContent-Length: ${out.size}\r\nConnection: close\r\n\r\n".toByteArray())
                write(out)
                flush()
            }
        }

        override fun close() {
            socket.close()
            acceptor.join(1000)
        }
    }
}
