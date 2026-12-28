package xyz.solanes.gregal

import android.app.Application
import android.os.Looper
import androidx.test.core.app.ApplicationProvider
import java.net.ServerSocket
import java.net.Socket
import java.time.Duration
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode
import kotlin.concurrent.thread
import kotlinx.coroutines.flow.MutableStateFlow

/**
 * Escrius mentre un vent treballa i el servidor diu que no hi ha cap torn viu
 * (409: encara no ha començat o ja ha acabat). Abans el mòbil ho reenviava,
 * tornava a caure al steer i el bucle afegia bombolles i avisos sense parar.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
@LooperMode(LooperMode.Mode.PAUSED)
class SteerNotTakenTest {
    private fun vm() = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())

    @Test fun streamAndSteerKeepOneReplyAndOnlyQueueConfirmedRejections() {
        for (group in listOf(false, true)) for ((code, status) in listOf(
            200 to "steer", 409 to "steer_waiting", 500 to "steer_uncertain"
        )) {
            GregalTestServer(status = { _, _ -> code }) { _, _ -> "{}" }.use { server ->
                val vm = vm().apply { setConn(server.conn()) }
                val id = "mestral"
                val work = (if (group) vm.rotllanaBusy else vm.windBusy) as MutableStateFlow
                val chat = (if (group) vm.rotllanaChat else vm.windChat) as MutableStateFlow
                val partial = GregalViewModel.PetMsg("pet", "Ja he llegit", streaming = true)
                work.value = setOf(id)
                chat.value = mapOf(id to listOf(partial))
                if (group) vm.sendRotllanaMessage(id, "Ara filtra") else vm.sendWindMessage(id, "Ara filtra")
                val limit = System.nanoTime() + 5_000_000_000L
                while (chat.value[id]?.firstOrNull()?.kind == "steer_sending" && System.nanoTime() < limit) {
                    shadowOf(Looper.getMainLooper()).idle()
                    Thread.sleep(5)
                }
                val messages = chat.value.getValue(id)
                assertEquals(status, messages.first().kind)
                assertEquals("Ara filtra", messages.first().text)
                assertEquals(partial, messages.last())
                assertEquals(2, withPendingReply(messages, true).size)
                val request = synchronized(server.requests) {
                    server.requests.single { it.first.startsWith("POST /api/winds/steer") }
                }
                val query = if (group) "" else "?session=" + vm.shownWindThread(id)
                assertEquals("/api/winds/steer$query", request.first.split(' ')[1])
                val pending = GregalViewModel::class.java.getDeclaredField("lateSteer")
                    .apply { isAccessible = true }.get(vm) as Map<*, *>
                val key = (if (group) "rot:" else "wind:") + id
                val expected = if (code == 409) mapOf(key to listOf("Ara filtra")) else emptyMap()
                assertEquals(expected, pending)
            }
        }
    }

    @Test fun rejectedRedirectGoesBackToTheOriginalDraftWithoutLaunchingAnotherTask() {
        GregalTestServer(status = { _, _ -> 409 }) { _, _ -> "{}" }.use { server ->
            val vm = vm().apply { setConn(server.conn()) }
            val id = "mestral"
            val thread = vm.shownWindThread(id)
            val work = vm.windBusy as MutableStateFlow
            work.value = setOf(id)
            val msg = "Atura la publicació."
            vm.sendSteer(id, msg, rotllana = false, interrupt = true)
            val drafts = vm.windDrafts
            val limit = System.nanoTime() + 5_000_000_000L
            while (drafts.redirect(id, thread)?.missed != true && System.nanoTime() < limit) {
                shadowOf(Looper.getMainLooper()).idle()
                Thread.sleep(5)
            }
            val missed = requireNotNull(drafts.redirect(id, thread))
            assertTrue(missed.missed)
            assertEquals(null, drafts.redirect(id, "different"))
            assertTrue(vm.windChat.value[id].orEmpty().none { it.text == msg })
            assertEquals(msg, drafts.snapshot().single().field.text)
            val later = androidx.compose.ui.text.input.TextFieldValue("Ja en tinc un altre.")
            val restored = drafts.restoreRedirect(missed, later)
            assertEquals(msg + "\n" + later.text, restored.text)
            assertEquals(later, drafts.restoreRedirect(missed, later))
            assertEquals(null, drafts.redirect(id, thread))
            val pending = GregalViewModel::class.java.getDeclaredField("lateSteer")
                .apply { isAccessible = true }.get(vm) as Map<*, *>
            assertTrue(pending.isEmpty())
            val posts = synchronized(server.requests) { server.requests.filter { it.first.startsWith("POST /api/winds/") } }
            assertTrue(org.json.JSONObject(posts.single().second).getBoolean("interrupt"))
        }
    }

    @Test fun deletionAndSuccessfulDeliveryDiscardTheTicket() {
        val d = ThreadDrafts()
        val r = requireNotNull(d.beginRedirect("ada", "report", "earlier"))
        assertEquals(null, d.beginRedirect("ada", "report", "duplicate"))
        d.remove("ada", "report")
        val current = requireNotNull(d.beginRedirect("ada", "report", "later"))
        d.finishRedirect(r, rejected = true)
        assertTrue(d.redirect("ada", "report") === current)
        d.finishRedirect(current, rejected = false)
        assertEquals(null, d.redirect("ada", "report"))
        assertTrue(d.snapshot().isEmpty())
    }

    @Test fun liveAnswerRemainsLastWhenUserAddsTwoInstructions() {
        val first = GregalViewModel.PetMsg("user", "Comença")
        val steer = GregalViewModel.PetMsg("user", "I revisa-ho", kind = "steer_sending")
        val more = steer.copy(text = "També al mòbil")
        for (text in listOf("", "La primera part")) {
            val live = GregalViewModel.PetMsg("pet", text, streaming = true)
            val rows = listOf(first, live).beforeLiveAnswer(steer).beforeLiveAnswer(more)
            assertEquals(listOf(first, steer, more, live), withPendingReply(rows, true))
            assertEquals(1, withPendingReply(listOf(first, live, more), true).count { it.streaming })
        }
        assertEquals(listOf(first, steer), listOf(first).beforeLiveAnswer(steer))
    }

    @Test fun whileTheTurnRunsHereTheMessageWaitsForItsEnd() {
        // Un servidor que accepta i no respon: el torn queda «treballant» al mòbil.
        val server = ServerSocket(0)
        val held = mutableListOf<Socket>()
        thread(isDaemon = true) { while (true) { held += try { server.accept() } catch (_: Exception) { break } } }
        try {
            val vm = vm()
            vm.setConn(Conn("127.0.0.1", server.localPort.toString(), "token", "alice"))
            vm.sendWindMessage("xaloc", "primer")
            repeat(20) { if ("xaloc" !in vm.windBusy.value) shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(20)) }
            assertTrue("el primer torn ha de quedar en marxa", "xaloc" in vm.windBusy.value)
            var sent = 0
            vm.steerNotTaken("xaloc", "segon", rotllana = false) { sent++ }
            shadowOf(Looper.getMainLooper()).idle()
            assertEquals("amb el torn en marxa, no es reenvia (era el bucle)", 0, sent)
        } finally {
            held.forEach { runCatching { it.close() } }
            server.close()
        }
    }

    @Test fun whenTheTurnHasEndedItGoesOutOnceAsANewMessage() {
        val vm = vm()
        var sent = 0
        vm.steerNotTaken("xaloc", "segon", rotllana = false) { sent++ }
        assertEquals(1, sent)
        vm.steerNotTaken("rot1", "hola", rotllana = true) { sent++ }
        assertEquals(2, sent)
    }

    @Test fun aLostTurnIsNotGivenUpOnASingleIdleAnswer() {
        assertTrue("cal més d'un «lliure» seguit per donar el torn per fallat", DetachedTurn.IDLE_POLLS >= 2)
    }
}
