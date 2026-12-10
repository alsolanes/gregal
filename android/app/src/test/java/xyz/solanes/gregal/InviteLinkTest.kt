package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.os.Looper
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.junit4.createAndroidComposeRule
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

/** L'enllaç d'una invitació porta el servidor i el codi: obre l'app a punt per crear el compte. */
@RunWith(RobolectricTestRunner::class)
class InviteLinkTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val code = "0123456789abcdef0123456789abcdef"

    @Test fun `l'enllac compartit i el que obre l'app porten el servidor i el codi`() {
        assertEquals(InviteLink(ServerAddress("https://gregal.example.org", ""), code),
            InviteLinks.parse("https://gregal.example.org/invite#$code"))
        assertEquals(InviteLink(ServerAddress("192.168.1.20", "8097"), code),
            InviteLinks.parse("http://192.168.1.20:8097/invite#code=${code.uppercase()}"))
        assertEquals(InviteLink(ServerAddress("https://gregal.example.org", ""), code),
            InviteLinks.parse("gregal://invite?server=https%3A%2F%2Fgregal.example.org&code=$code"))
        assertEquals(InviteLink(ServerAddress("192.168.1.20", "8097"), code),
            InviteLinks.parse("gregal://invite?server=http%3A%2F%2F192.168.1.20%3A8097&code=$code"))
        assertNull("sense codi", InviteLinks.parse("https://gregal.example.org/invite"))
        assertNull("un altre camí", InviteLinks.parse("https://gregal.example.org/other#$code"))
        assertNull("http fora de casa", InviteLinks.parse("http://gregal.example.org/invite#$code"))
        assertNull("codi dolent", InviteLinks.parse("gregal://invite?server=https%3A%2F%2Fgregal.example.org&code=xyz"))
        assertNull("un altre esquema", InviteLinks.parse("gregal://connexions?server=x&code=$code"))
        assertNull(InviteLinks.parse("carla@gregal.example.org"))
    }

    @Test fun `obrir l'enllac posa l'app al servidor i crea el compte amb el codi`() {
        RegisterServer().use { server ->
            val app = ApplicationProvider.getApplicationContext<Application>()
            val prefs = Prefs(app)
            val vm = GregalViewModel(app)
            vm.attachPrefs(prefs)
            vm.openInvite(InviteLinks.parse("gregal://invite?server=http%3A%2F%2F127.0.0.1%3A${server.port}&code=$code")!!)
            ui.setContent {
                CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                    MaterialTheme(colorScheme = DarkPal.scheme()) { PairingScreen(vm, prefs, intro = true) }
                }
            }
            val lang = vm.idioma.value
            // Sense benvinguda: directe a crear el compte, amb el servidor i el codi posats.
            ui.onNodeWithTag("pair-invite").assertExists()
            ui.onNodeWithText(tr(lang, "app.pair.inviteFor", "127.0.0.1:${server.port}")).assertExists()
            ui.onNodeWithText(code).assertExists()
            ui.onNodeWithText(tr(lang, "app.pair.user")).performScrollTo().performTextInput("carla")
            ui.onNodeWithText(tr(lang, "app.pair.password")).performScrollTo().performTextInput("secret-pass")
            ui.onNodeWithText(tr(lang, "app.pair.createAccount")).performScrollTo().performClick()
            ui.waitUntil(5_000) { shadowOf(Looper.getMainLooper()).idle(); server.registers.isNotEmpty() }
            val body = JSONObject(server.registers.first())
            assertEquals(code, body.getString("code"))
            assertEquals("carla", body.getString("name"))
            ui.waitUntil(5_000) { shadowOf(Looper.getMainLooper()).idle(); Prefs(app).token == "tok-carla" }
            assertEquals("127.0.0.1", Prefs(app).host)
            assertNull("la invitació ja ha fet la seva feina", vm.pendingInvite.value)
        }
    }

    @Test fun `la invitacio demana l'enllac amb l'adreca del mobil i en porta el QR`() {
        RegisterServer().use { server ->
            val inv = GregalApi("http://127.0.0.1:${server.port}", "admin").createInvitation("https://gregal.example.org")
            assertEquals(code, inv.code)
            assertEquals("https://gregal.example.org/invite#$code", inv.link)
            assertEquals(listOf("101", "010", "101"), inv.qr)
            assertEquals("https://gregal.example.org", JSONObject(server.invitations.first()).getString("server"))
        }
    }

    /** /api/register i /api/login d'un servidor amb comptes, i /api/server/invitations; la resta, 404. */
    private inner class RegisterServer : AutoCloseable {
        private val socket = ServerSocket(0)
        val port: Int get() = socket.localPort
        val registers = CopyOnWriteArrayList<String>()
        val invitations = CopyOnWriteArrayList<String>()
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
                line.startsWith("POST /api/register") -> { registers += String(raw); "200 OK" to """{"name":"carla"}""" }
                line.startsWith("POST /api/login") -> "200 OK" to """{"token":"tok-carla","user":"carla","admin":false,"roots":[]}"""
                line.startsWith("POST /api/server/invitations") -> {
                    invitations += String(raw)
                    "200 OK" to """{"code":"$code","expires":"2026-12-09T18:00:00Z","link":"https://gregal.example.org/invite#$code","qr":["101","010","101"]}"""
                }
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
