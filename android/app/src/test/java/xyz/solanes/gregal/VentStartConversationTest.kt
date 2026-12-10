package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.os.Looper
import androidx.test.core.app.ApplicationProvider
import java.net.ServerSocket
import java.util.Collections
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.LooperMode

/**
 * Escriure des de la portada d'inici comença una conversa nova: primer es crea
 * la sessió del vent i el missatge va a aquella sessió, no al fil d'abans.
 */
@RunWith(RobolectricTestRunner::class)
@LooperMode(LooperMode.Mode.PAUSED)
class VentStartConversationTest {

    @Test fun `una conversa nova crea la sessio abans d'enviar-hi el missatge`() {
        Server().use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "token", "alice"))
            // Sense accents: el servidor de prova llegeix el cos per caràcters, no per bytes.
            vm.startWindConversation("gregal", "Que faig dissabte?")
            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
            fun chat() = server.requests.firstOrNull { it.startsWith("POST /api/winds/chat") }
            var opened = false
            while (chat() == null && System.nanoTime() < deadline) {
                shadowOf(Looper.getMainLooper()).idle()
                // Com la pantalla: en obrir-se la conversa, en carrega el fil.
                if (!opened && vm.ventsOpen.value == "wind:gregal") { opened = true; vm.loadWindChat("gregal") }
                Thread.sleep(5)
            }
            val created = server.requests.indexOfFirst { it.startsWith("POST /api/winds/sessions") }
            val sent = server.requests.indexOfFirst { it.startsWith("POST /api/winds/chat") }
            assertTrue("s'ha de crear la sessió: ${server.requests}", created >= 0)
            assertTrue("el missatge s'ha d'enviar després: ${server.requests}", sent > created)
            assertTrue("a la sessió nova: ${server.requests[sent]}", server.requests[sent].contains("session=company-gregal-s9"))
            // El fil que s'obre és el nou: cap càrrega de l'historial abans de crear la sessió
            // ni d'una altra sessió (abans, la conversa s'obria amb el fil antic).
            server.requests.forEachIndexed { i, r ->
                if (r.startsWith("GET /api/winds/chat?")) {
                    assertTrue("historial carregat abans de la sessió: $r", i > created)
                    assertTrue("historial d'una altra sessió: $r", r.contains("session=company-gregal-s9"))
                }
            }
        }
    }

    @Test fun `el xat s'obre amb la teva bombolla abans que el servidor respongui`() {
        Server().use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "token", "alice"))
            // El toc: sense cap idle del looper, com el fotograma del gest.
            assertTrue(vm.startWindConversation("gregal", "Que faig dissabte?"))
            assertEquals("wind:gregal", vm.ventsOpen.value)
            val mine = vm.windChat.value["gregal"].orEmpty()
            assertEquals("la bombolla ja hi és", 1, mine.size)
            assertEquals("user", mine[0].from)
            assertEquals("Que faig dissabte?", mine[0].text)
            // I no es duplica quan el servidor confirma: el fil acaba amb una sola pregunta.
            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
            while (server.requests.none { it.startsWith("POST /api/winds/chat") } && System.nanoTime() < deadline) {
                shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5)
            }
            repeat(20) { shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5) }
            assertEquals(1, vm.windChat.value["gregal"].orEmpty().count { it.from == "user" && it.text == "Que faig dissabte?" })
        }
    }

    @Test fun `tocar un vent a la portada repren el seu ultim fil, no en crea un de nou`() {
        Server().use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "token", "alice"))
            vm.loadWindThreads()
            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
            while (vm.windThreads.value.isEmpty() && System.nanoTime() < deadline) { shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5) }
            vm.openWindFromHome("gregal")
            shadowOf(Looper.getMainLooper()).idle()
            assertEquals("wind:gregal", vm.ventsOpen.value)
            vm.loadWindChat("gregal")
            fun history() = server.requests.firstOrNull { it.startsWith("GET /api/winds/chat?") }
            while (history() == null && System.nanoTime() < deadline) { shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5) }
            assertTrue("el fil més nou de Gregal: ${server.requests}", history().orEmpty().contains("session=company-gregal-s3"))
            // Un vent sense converses obre el seu xat de sempre.
            vm.openWindFromHome("xaloc")
            shadowOf(Looper.getMainLooper()).idle()
            assertEquals("wind:xaloc", vm.ventsOpen.value)
            Thread.sleep(200)
            shadowOf(Looper.getMainLooper()).idle()
            assertTrue("cap sessió nova buida: ${server.requests}", server.requests.none { it.startsWith("POST /api/winds/sessions") })
        }
    }

    /** Desa la primera línia de cada petició; la sessió nova i el torn tenen resposta, la resta un JSON buit. */
    private class Server : AutoCloseable {
        private val socket = ServerSocket(0)
        val port: Int get() = socket.localPort
        val requests: MutableList<String> = Collections.synchronizedList(mutableListOf())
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
            repeat(length) { reader.read() }
            requests += line
            val out = client.getOutputStream()
            fun json(body: String) = out.write(("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: ${body.toByteArray().size}\r\nConnection: close\r\n\r\n" + body).toByteArray())
            when {
                line.startsWith("POST /api/winds/sessions") -> json("""{"wind":"gregal","name":"company-gregal-s9","sessions":[]}""")
                line.startsWith("POST /api/winds/chat/stream") -> {
                    out.write("HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nConnection: close\r\n\r\n".toByteArray())
                    out.write("event: done\ndata: {\"reply\":\"D'acord\",\"wind\":\"gregal\",\"history\":[]}\n\n".toByteArray())
                }
                line.startsWith("GET /api/winds/threads") -> json("""{"threads":[
                    {"wind":"gregal","name":"company-gregal-s3","title":"Viatge","at":"2026-11-24T10:00:00Z","msgs":4},
                    {"wind":"gregal","name":"company-gregal-s1","title":"Sopar","at":"2026-11-20T10:00:00Z","msgs":2}]}""")
                line.startsWith("POST /api/winds/chat") -> json("""{"reply":"D'acord","wind":"gregal","history":[]}""")
                else -> json("{}")
            }
            out.flush()
        }

        override fun close() { socket.close(); acceptor.join(1000) }
    }
}
