package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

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
