package xyz.solanes.gregal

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
class WindStartConversationTest {
    @Test fun maintenanceIsNeverQueuedOnThePhoneOrOnAnotherConnection() {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        val phone = Conn("", "", "", local = true)
        vm.setConn(phone)
        org.junit.Assert.assertFalse(vm.runMaintenance(phone, "gregal", "company-gregal", "test"))
        org.junit.Assert.assertFalse(vm.runMaintenance(Conn("other", "80", ""), "gregal", "company-gregal", "test"))
        assertTrue(vm.windChat.value.isEmpty())
    }

    @Test fun newChatCreatesJustOneThreadWithoutSendingOrNamingIt() {
        Server().use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "token", "alice"))
            vm.newVentsChat("gregal")
            vm.newVentsChat("gregal")
            assertTrue(vm.startingThread("gregal"))
            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
            while (vm.startingThread("gregal") && System.nanoTime() < deadline) {
                shadowOf(Looper.getMainLooper()).idle()
                Thread.sleep(5)
            }
            assertEquals("wind:gregal", vm.ventsOpen.value)
            assertEquals("company-gregal-s9", vm.openWindThread("gregal"))
            assertEquals(1, server.requests.count { it.startsWith("POST /api/winds/sessions") })
            assertTrue(server.requests.none { it.startsWith("POST /api/winds/chat") })
            vm.windDrafts.save("gregal", "company-gregal-s9", androidx.compose.ui.text.input.TextFieldValue("text"))
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "other", "bob"))
            assertTrue(vm.windDrafts.snapshot().isEmpty())
        }
    }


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
            // Sense esquelet: taparia el que acabes d'escriure.
            assertTrue("gregal" !in vm.windChatLoading.value)
            // Enviat des de la portada: el xat ha de seguir la resposta (FollowChatJump).
            assertEquals("wind:gregal", vm.jumpSent.value)
            // I no es duplica quan el servidor confirma: el fil acaba amb una sola pregunta.
            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
            while (server.requests.none { it.startsWith("POST /api/winds/chat") } && System.nanoTime() < deadline) {
                shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5)
            }
            repeat(20) { shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5) }
            assertEquals(1, vm.windChat.value["gregal"].orEmpty().count { it.from == "user" && it.text == "Que faig dissabte?" })
        }
    }

    @Test fun `si la sessio nova no es pot crear, la bombolla no es queda i el text torna`() {
        Server(failSessions = true).use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "token", "alice"))
            var back = ""
            assertTrue(vm.startWindConversation("gregal", "Que faig dissabte?") { back = it })
            assertEquals(1, vm.windChat.value["gregal"].orEmpty().size)
            val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
            while (back.isEmpty() && System.nanoTime() < deadline) { shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5) }
            assertEquals("Que faig dissabte?", back)
            assertTrue("la bombolla optimista se'n va: ${vm.windChat.value["gregal"]}", vm.windChat.value["gregal"].orEmpty().isEmpty())
            // Cap missatge enviat a la sessió d'abans.
            assertTrue(server.requests.none { it.startsWith("POST /api/winds/chat") })
            // I el fil es torna a poder llegir: la sessió nova ja no està pendent.
            shadowOf(Looper.getMainLooper()).idle()
            vm.loadWindChat("gregal")
            while (server.requests.none { it.startsWith("GET /api/winds/chat?") } && System.nanoTime() < deadline) { shadowOf(Looper.getMainLooper()).idle(); Thread.sleep(5) }
            assertTrue("el fil es llegeix: ${server.requests}", server.requests.any { it.startsWith("GET /api/winds/chat?") })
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

    @Test fun previousPageKeepsThreadAndSurvivesRefresh() {
        Server().use { server ->
            val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
            vm.setConn(Conn("127.0.0.1", server.port.toString(), "token", "alice"))
            fun rows() = vm.windChat.value["paged"].orEmpty()
            fun refresh() {
                vm.loadWindChat("paged")
                val deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10)
                while ("paged" in vm.windChatLoading.value && System.nanoTime() < deadline) {
                    shadowOf(Looper.getMainLooper()).idle()
                    Thread.sleep(5)
                }
                assertTrue("paged" !in vm.windChatLoading.value)
            }
            refresh()
            assertEquals(40, rows().size)
            assertEquals(3, rows().first().pageStart)
            kotlinx.coroutines.runBlocking { assertTrue(vm.loadEarlier(false, "paged", rows().first())) }
            assertTrue(server.requests.any { it.contains("session=thread&limit=40&before=3&anchor=m3") })
            assertEquals((0..42).map { "m$it" }, rows().map { it.id })
            refresh()
            assertEquals((0..42).map { "m$it" }, rows().map { it.id })
        }
    }

    /** Desa la primera línia de cada petició; la sessió nova i el torn tenen resposta, la resta un JSON buit. */
    private class Server(private val failSessions: Boolean = false) : AutoCloseable {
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
                line.startsWith("GET /api/winds/chat?wind=paged") -> {
                    val older = "before=" in line
                    val range = if (older) 0..2 else 3..42
                    val history = range.joinToString(",") { """{"from":"pet","id":"m$it","text":"$it"}""" }
                    json("""{"session":"thread","start":${range.first},"history":[$history]}""")
                }
                failSessions && line.startsWith("POST /api/winds/sessions") ->
                    out.write("HTTP/1.1 500 Internal Server Error\r\nContent-Type: application/json\r\nContent-Length: 16\r\nConnection: close\r\n\r\n{\"error\":\"boom\"}".toByteArray())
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
