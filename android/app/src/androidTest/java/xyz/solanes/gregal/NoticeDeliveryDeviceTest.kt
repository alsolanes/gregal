package xyz.solanes.gregal

import android.app.ActivityOptions
import android.app.Application
import android.app.NotificationManager
import android.os.Build
import android.os.SystemClock
import android.view.accessibility.AccessibilityNodeInfo
import androidx.activity.ComponentActivity
import androidx.lifecycle.ViewModelProvider
import androidx.test.core.app.ActivityScenario
import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import org.junit.Assert.*
import org.junit.Assume.assumeTrue
import org.junit.Test
import org.junit.runner.RunWith
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger
import kotlin.concurrent.thread

/** Run in the disposable .scrolltest build with POST_NOTIFICATIONS granted.
 * The backend is a loopback fixture. No push token, private account or FCM needed. */
@RunWith(AndroidJUnit4::class)
class NoticeDeliveryDeviceTest {
    private val session = "company-brisa-s42"
    private val target = "wind:brisa"
    private val id = "answer-42"

    @Test fun notificationOpensTheCommittedPageBeforeTheLiveRefresh() = openNotice(tapEarly = false)

    @Test fun immediateTapJoinsThePreloadBeforeTheLiveRefresh() = openNotice(tapEarly = true)

    private fun openNotice(tapEarly: Boolean) {
        val app = ApplicationProvider.getApplicationContext<Application>()
        val prefs = Prefs(app)
        assumeTrue(app.packageName.endsWith(".scrolltest"))
        assertFalse("Use an unpaired test installation", prefs.hasOrigin)
        val inst = InstrumentationRegistry.getInstrumentation()
        val manager = app.getSystemService(NotificationManager::class.java)
        assertTrue("Grant POST_NOTIFICATIONS to the test app", manager.areNotificationsEnabled())
        Server().use { server ->
            prefs.save("127.0.0.1", server.port.toString(), "fixture", "reader")
            val origin = NotificationOrigins.remote(prefs)!!.id
            val tag = NotificationNavigation.tagFor(origin, target, session)
            val monitor = inst.addMonitor(MainActivity::class.java.name, null, false)
            try {
                // A foreground test activity can send the real PendingIntent
                // without relying on the emulator's language or shade layout.
                ActivityScenario.launch(ComponentActivity::class.java).use {
                    assertFalse(AppVisibility.foreground)
                    val notice = WindNovetat(1, "brisa", "Brisa", "routine", "Avís de prova", id = "notice-1", messageId = id, session = session)
                    val posting = thread { WindNotifications.veu(app, notice, origin) }
                    assertTrue("No preload GET", server.prefetch.await(10, TimeUnit.SECONDS))
                    // The notification must already exist while the GET is held.
                    eventually("No system notification") { manager.activeNotifications.any { it.tag == tag } }
                    val tap = manager.activeNotifications.single { it.tag == tag }.notification.contentIntent
                    assertNotNull(tap)
                    fun finishPreload() {
                        server.releasePage.countDown()
                        posting.join(5_000)
                        assertFalse(posting.isAlive)
                        assertEquals(listOf(id), NoticePage.read(app.cacheDir, origin, session, id)?.map { it.id })
                        assertNull(NoticePage.read(app.cacheDir, origin, "company-brisa-s41", id))
                    }
                    if (tapEarly) {
                        assertTrue("Preload finished before the tap", posting.isAlive)
                        assertNull(NoticePage.read(app.cacheDir, origin, session, id))
                    } else {
                        finishPreload()
                    }
                    val options = ActivityOptions.makeBasic()
                    if (Build.VERSION.SDK_INT >= 36)
                        options.setPendingIntentBackgroundActivityStartMode(ActivityOptions.MODE_BACKGROUND_ACTIVITY_START_ALLOW_IF_VISIBLE)
                    else if (Build.VERSION.SDK_INT >= 34) {
                        // Android 14 and 15 predate the visibility-specific mode.
                        options.setPendingIntentBackgroundActivityStartMode(ActivityOptions.MODE_BACKGROUND_ACTIVITY_START_ALLOWED)
                    }
                    tap.send(app, 0, null, null, null, null, options.toBundle())
                    val activity = inst.waitForMonitorWithTimeout(monitor, 15_000) as? MainActivity
                        ?: throw AssertionError("The notification did not open MainActivity")
                    try {
                        if (tapEarly) finishPreload()
                        lateinit var vm: GregalViewModel
                        inst.runOnMainSync { vm = ViewModelProvider(activity)[GregalViewModel::class.java] }
                        assertTrue("No connection check", server.stateRequest.await(15, TimeUnit.SECONDS))
                        assertEquals(target, vm.ventsOpen.value)
                        assertEquals(NotificationDestination(origin, target, id, session), vm.openingNotice.value)
                        eventually("The cached answer is not visible during startup") {
                            inst.uiAutomation.rootInActiveWindow?.containsAnswer() == true
                        }
                        assertFalse("The cached page must not grant access", vm.connected.value)
                        server.releaseState.countDown()
                        assertTrue("No live history request", server.live.await(20, TimeUnit.SECONDS))
                        eventually("The tap did not open the cached answer") {
                            vm.ventsOpen.value == target && vm.windChat.value["brisa"]?.singleOrNull()?.id == id
                        }
                        inst.runOnMainSync { assertEquals(session, vm.openWindThread("brisa")) }
                        server.releaseLive.countDown()
                        eventually("The live page did not replace the preview") {
                            vm.windChat.value["brisa"]?.map { it.id } == listOf(id, "newer")
                        }
                    } finally {
                        inst.runOnMainSync { activity.finish() }
                    }
                }
            } finally {
                inst.removeMonitor(monitor)
                NotificationNavigation.cancel(app, origin, target, session)
                app.getSharedPreferences("gregal", 0).edit().remove("host").remove("port")
                    .remove("token").remove("usuari").remove("target").commit()
            }
        }
    }

    // Compose exposes virtual nodes. Querying the platform view by text
    // does not traverse those nodes on every Android version.
    private fun AccessibilityNodeInfo.containsAnswer(): Boolean {
        if (isVisibleToUser && text?.contains("Resposta desada") == true) return true
        return (0 until childCount).any { getChild(it)?.containsAnswer() == true }
    }

    private fun eventually(reason: String, ready: () -> Boolean) {
        val until = SystemClock.elapsedRealtime() + 8_000
        while (!ready()) {
            assertTrue(reason, SystemClock.elapsedRealtime() < until)
            SystemClock.sleep(25)
        }
    }

    private inner class Server : AutoCloseable {
        private val socket = ServerSocket(0, 20, InetAddress.getByName("127.0.0.1"))
        val port = socket.localPort
        val prefetch = CountDownLatch(1)
        val releasePage = CountDownLatch(1)
        val stateRequest = CountDownLatch(1)
        val releaseState = CountDownLatch(1)
        val live = CountDownLatch(1)
        val releaseLive = CountDownLatch(1)
        private val calls = AtomicInteger()
        private val pool = Executors.newFixedThreadPool(8)
        private val acceptor = thread(isDaemon = true) {
            while (!socket.isClosed) {
                val client = try { socket.accept() } catch (_: Exception) { break }
                pool.execute { runCatching { client.use(::respond) } }
            }
        }

        private fun respond(client: Socket) {
            client.soTimeout = 5_000
            val reader = client.getInputStream().bufferedReader()
            val path = reader.readLine()?.split(" ")?.getOrNull(1) ?: return
            while (!reader.readLine().isNullOrEmpty()) { /* drain headers */ }
            val msg = """{"from":"pet","id":"$id","text":"Resposta desada"}"""
            val body = when (path) {
                "/api/winds/chat?wind=brisa&session=$session&limit=$ChatPageSize" -> if (calls.incrementAndGet() == 1) {
                    prefetch.countDown()
                    releasePage.await(4, TimeUnit.SECONDS)
                    """{"session":"$session","busy":true,"history":[$msg,{"from":"user","text":"provisional"}]}"""
                } else {
                    live.countDown()
                    releaseLive.await(25, TimeUnit.SECONDS)
                    """{"session":"$session","history":[$msg,{"from":"pet","id":"newer","text":"Nova"}]}"""
                }
                "/api/state" -> {
                    stateRequest.countDown()
                    releaseState.await(25, TimeUnit.SECONDS)
                    "{}"
                }
                "/api/me" -> """{"user":"reader","admin":false}"""
                "/api/winds" -> """{"winds":[{"id":"brisa","name":"Brisa","color":"#A8CDE2","role":"recerca"}]}"""
                else -> "{}"
            }
            val payload = body.toByteArray()
            client.getOutputStream().apply {
                write("HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: ${payload.size}\r\nConnection: close\r\n\r\n".toByteArray())
                write(payload)
                flush()
            }
        }

        override fun close() {
            releasePage.countDown()
            releaseState.countDown()
            releaseLive.countDown()
            socket.close()
            acceptor.join(2_000)
            pool.shutdownNow()
        }
    }
}
