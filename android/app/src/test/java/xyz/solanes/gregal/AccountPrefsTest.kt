package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.os.Looper
import androidx.test.core.app.ApplicationProvider
import java.net.ServerSocket
import java.time.Duration
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.LooperMode

/** L'aparença viatja amb el compte: un mòbil nou la recupera, i guanya l'últim canvi. */
@RunWith(RobolectricTestRunner::class)
@LooperMode(LooperMode.Mode.PAUSED)
class AccountPrefsTest {
    private val custom = AccountLook(
        tema = "fosc", paleta = "nit", accent = "salvia", idioma = "ca", glass = true, motion = false, capHome = true,
        chat = ChatLook(wallpaper = "marea", veil = 0.7f, bubbles = "color", text = "gran", dense = true,
            perWind = mapOf("tramuntana" to "alba", "llevant" to "photo")),
    )

    @Test fun `els valors per defecte no pugen i els triats fan el viatge d'anada i tornada`() {
        assertTrue("res tocat, res a pujar", AccountPrefs.encode(AccountLook()).values.all { it == null })
        val wire = AccountPrefs.encode(custom)
        assertEquals("fosc", wire[AccountPrefs.TEMA])
        assertEquals("ca", wire[AccountPrefs.IDIOMA])
        assertEquals("0.70", wire[AccountPrefs.XAT_VEL])
        assertEquals("la foto d'un vent és del mòbil", """{"tramuntana":"alba"}""", wire[AccountPrefs.XAT_FONS_VENTS])
        val back = AccountPrefs.apply(AccountLook(), wire)
        assertEquals(custom.copy(chat = custom.chat.copy(perWind = mapOf("tramuntana" to "alba"))), back)
    }

    @Test fun `la foto de fons no puja i un valor desconegut no espatlla res`() {
        val photo = AccountLook(chat = ChatLook(wallpaper = "photo"))
        assertFalse(AccountPrefs.encode(photo).containsKey(AccountPrefs.XAT_FONS))
        val same = AccountPrefs.apply(custom, mapOf(AccountPrefs.TEMA to "arc-de-sant-marti", AccountPrefs.PALETA to "inventada",
            AccountPrefs.XAT_FONS to "photo"))
        assertEquals(custom.tema, same.tema)
        assertEquals(custom.paleta, same.paleta)
        assertEquals(custom.chat.wallpaper, same.chat.wallpaper)
        // Esborrada al compte = el valor de sempre; les fotos pròpies dels vents es queden.
        val reset = AccountPrefs.apply(custom, AccountPrefs.keys.associateWith { null })
        assertEquals(AccountLook(chat = ChatLook(perWind = mapOf("llevant" to "photo"))), reset)
    }

    @Test fun `en entrar en un mobil nou mana el compte`() {
        val remote = mapOf(AccountPrefs.TEMA to ProfileEntry("fosc", 5000), AccountPrefs.IDIOMA to ProfileEntry("en", 5000))
        val plan = AccountPrefs.plan(AccountPrefs.encode(AccountLook()), emptyMap(), remote, now = 9000)
        assertEquals(mapOf(AccountPrefs.TEMA to "fosc", AccountPrefs.IDIOMA to "en"), plan.apply)
        assertTrue("res a pujar", plan.push.isEmpty())
        assertEquals(5000L, plan.times[AccountPrefs.TEMA])
    }

    @Test fun `guanya l'ultima escriptura clau per clau`() {
        val local = AccountPrefs.encode(AccountLook(tema = "clar", paleta = "calma", glass = true))
        val times = mapOf(AccountPrefs.TEMA to 3000L, AccountPrefs.PALETA to 8000L)
        val remote = mapOf(
            AccountPrefs.TEMA to ProfileEntry("fosc", 6000),     // el compte és més nou: s'aplica
            AccountPrefs.PALETA to ProfileEntry("grafit", 4000), // el mòbil és més nou: puja
        )
        val plan = AccountPrefs.plan(local, times, remote, now = 9000)
        assertEquals(mapOf(AccountPrefs.TEMA to "fosc"), plan.apply)
        assertEquals(ProfileEntry("calma", 8000), plan.push[AccountPrefs.PALETA])
        // El vidre, triat aquí i mai pujat: puja amb l'hora d'ara.
        assertEquals(ProfileEntry("1", 9000), plan.push[AccountPrefs.VIDRE])
        assertNull("igual al compte: res", plan.push[AccountPrefs.TEMA])
    }

    @Test fun `un altre compte comenca sense hores`() {
        val sp = ApplicationProvider.getApplicationContext<Application>().getSharedPreferences("t_meta", 0)
        val times = AccountPrefsTimes(sp)
        times.save("https://gregal.example.org|carla", mapOf(AccountPrefs.TEMA to 42L))
        assertEquals(mapOf(AccountPrefs.TEMA to 42L), times.forOwner("https://gregal.example.org|carla"))
        assertTrue(times.forOwner("https://gregal.example.org|pau").isEmpty())
        assertTrue("i tornar-hi no recupera les velles", times.forOwner("https://gregal.example.org|carla").isEmpty())
    }

    @Test fun `en connectar s'aplica el compte i un canvi al mobil s'hi desa`() {
        ProfileServer(mapOf(AccountPrefs.TEMA to ProfileEntry("fosc", 5000), AccountPrefs.PALETA to ProfileEntry("nit", 5000),
            AccountPrefs.IDIOMA to ProfileEntry("en", 5000))).use { server ->
            val app = ApplicationProvider.getApplicationContext<Application>()
            val prefs = Prefs(app)
            val vm = GregalViewModel(app)
            vm.attachPrefs(prefs)
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "token", "carla"))
            runSync(vm)
            assertEquals("fosc", vm.tema.value)
            assertEquals("nit", vm.temaApp.value)
            assertEquals("en", vm.idiomaChoice.value)
            assertEquals("i queda desat al mòbil", "fosc", Prefs(app).tema)
            assertTrue("aplicar el compte no torna a pujar res", server.posted.isEmpty())

            vm.setTema("clar")
            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(5)
            while (server.posted.isEmpty() && System.nanoTime() < deadline) {
                shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(100)); Thread.sleep(5)
            }
            val sent = JSONObject(server.posted.first()).getJSONObject("prefs")
            assertEquals("clar", sent.getJSONObject(AccountPrefs.TEMA).getString("v"))
            assertTrue("amb una hora més nova que la del compte", sent.getJSONObject(AccountPrefs.TEMA).getLong("t") > 5000)
            assertFalse("només el que ha canviat", sent.has(AccountPrefs.PALETA))
        }
    }

    private fun runSync(vm: GregalViewModel) = kotlinx.coroutines.runBlocking { vm.syncAccountLook() }

    /** Un /api/profile de mentida: GET torna [stored]; cada POST es guarda a [posted]. */
    private class ProfileServer(private val stored: Map<String, ProfileEntry>) : AutoCloseable {
        private val socket = ServerSocket(0)
        val port: Int get() = socket.localPort
        val posted = java.util.concurrent.CopyOnWriteArrayList<String>()
        private val acceptor = thread(isDaemon = true) {
            while (!socket.isClosed) {
                val client = try { socket.accept() } catch (_: Exception) { break }
                thread(isDaemon = true) { client.use { answer(it) } }
            }
        }

        private fun body(): String {
            val prefs = JSONObject()
            stored.forEach { (k, e) -> prefs.put(k, JSONObject().put("v", e.v ?: JSONObject.NULL).put("t", e.t)) }
            return JSONObject().put("prefs", prefs).toString()
        }

        private fun answer(client: java.net.Socket) {
            val input = client.getInputStream()
            val reader = input.bufferedReader()
            val line = reader.readLine() ?: return
            var length = 0
            while (true) {
                val header = reader.readLine() ?: break
                if (header.isEmpty()) break
                if (header.startsWith("Content-Length:", ignoreCase = true)) length = header.substringAfter(':').trim().toInt()
            }
            val raw = CharArray(length).also { var n = 0; while (n < length) { val r = reader.read(it, n, length - n); if (r < 0) break; n += r } }
            val ok = line.contains(" /api/profile ")
            if (ok && line.startsWith("POST")) posted += String(raw)
            val out = (if (ok) body() else "{}").toByteArray()
            client.getOutputStream().apply {
                write(("HTTP/1.1 ${if (ok) "200 OK" else "404 Not Found"}\r\nContent-Type: application/json\r\n" +
                    "Content-Length: ${out.size}\r\nConnection: close\r\n\r\n").toByteArray())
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
