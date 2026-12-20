package xyz.solanes.gregal

import android.app.Application
import android.app.NotificationManager
import android.content.Context
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** Amb l'app tancada, el vigilant avisa quan una feina llarga acaba o et necessita. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class TaskWatchTest {
    private val app get() = ApplicationProvider.getApplicationContext<Application>()
    private val nm get() = app.getSystemService(NotificationManager::class.java)

    @Before fun clean() {
        app.getSharedPreferences("gregal", Context.MODE_PRIVATE).edit().clear().commit()
        app.getSharedPreferences("gregal_task_watch", Context.MODE_PRIVATE).edit().clear().commit()
        nm.cancelAll()
        org.robolectric.Shadows.shadowOf(app).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        AppVisibility.foreground = false
    }

    private fun task(id: String, status: String, thread: String = "", result: String = "") =
        WindTask(id, "Revisa el contracte de lloguer", "/home/anna", thread, 0, 0, status, emptyList(), emptyList(), result, "")

    private fun ask(key: String) = GregalApi.WindAsk(key, "approve", name = "bash", what = "rm -rf build")

    @Test fun onlyTasksThatWereRunningEnd() {
        val before = setOf("a", "b")
        val now = listOf(task("a", "done"), task("b", "running"), task("c", "done"))
        assertEquals(listOf("a"), TaskWatchLogic.ended(before, now).map { it.id })
        assertEquals(setOf("b"), TaskWatchLogic.running(now))
    }

    @Test fun theNoticeOpensTheTaskThreadOrElseWork() {
        assertEquals("rot:r1", TaskWatchLogic.targetOf(task("a", "done", thread = "r1")))
        assertEquals("screen:feina", TaskWatchLogic.targetOf(task("a", "done")))
        assertTrue(TaskWatchLogic.sentence("ca", task("a", "failed")).startsWith("Una feina no s'ha pogut acabar"))
    }

    @Test fun aPausedOrStoppedTaskIsNotAnnouncedAsAnError() {
        val t = task("enc-1", "failed", thread = "wind:gregal")
        val blocked = t.copy(state = "blocked", error = "stuck")
        assertTrue(blocked.paused)
        assertFalse(blocked.running)
        assertEquals("stuck", blocked.displayStatus)
        assertEquals("", blocked.detail)
        assertEquals("budget", t.copy(error = "budget").displayStatus)
        assertEquals("failed", t.copy(id = "crew-1", error = "budget").displayStatus)
        assertEquals("blocked", blocked.copy(error = "").displayStatus)
        assertEquals("waiting", t.copy(status = "running", state = "waiting").displayStatus)
        assertTrue(TaskWatchLogic.sentence("ca", blocked).contains("necessita la teva atenció"))
        assertTrue(TaskWatchLogic.sentence("en", t.copy(status = "cancelled")).startsWith("Stopped work"))
        assertTrue(TaskWatchLogic.sentence("en", t.copy(state = "failed")).startsWith("A task could not finish"))
    }

    @Test fun aGenericTaskAlertNeverReplacesTheServerReply() {
        val t = task("enc-1", "running", thread = "wind:gregal").copy(session = "company-gregal-s15")
        for ((status, state) in listOf("failed" to "blocked", "failed" to "failed", "cancelled" to "stopped", "done" to "done")) {
            TaskWatch.tasks(app, "", listOf(t), notify = true)
            TaskWatch.tasks(app, "", listOf(t.copy(status = status, state = state, messageId = "reply")), notify = true)
            assertEquals(0, nm.activeNotifications.size)
        }
    }

    @Test fun individualTaskKeepsItsOwnConversation() {
        val t = task("enc-1", "running", thread = "wind:gregal").copy(session = "company-gregal-s15")
        assertEquals("wind:gregal", TaskWatchLogic.targetOf(t))
        assertEquals("rot:r1", TaskWatchLogic.targetOf(t.copy(thread = "rot:r1")))
        TaskWatch.tasks(app, "", listOf(t), notify = true)
        TaskWatch.tasks(app, "", listOf(t.copy(status = "failed")), notify = true)
        assertTrue(nm.activeNotifications.single().tag.endsWith("wind:gregal/session/company-gregal-s15"))
        nm.cancelAll()
        TaskWatch.tasks(app, "", listOf(t), notify = true)
        TaskWatch.tasks(app, "", listOf(t.copy(status = "done")), notify = true)
        assertEquals(0, nm.activeNotifications.size)
    }

    @Test fun aTaskThatEndsWhileYouAreAwayRingsOnce() {
        TaskWatch.tasks(app, "", listOf(task("a", "running", thread = "r1")), notify = true)
        assertEquals(0, nm.activeNotifications.size)
        TaskWatch.tasks(app, "", listOf(task("a", "done", thread = "r1", result = "Tot en ordre")), notify = true)
        assertEquals(1, nm.activeNotifications.size)
        assertTrue(nm.activeNotifications[0].tag.endsWith(":rot:r1"))
        // La passada següent ja no la torna a anunciar.
        nm.cancelAll()
        TaskWatch.tasks(app, "", listOf(task("a", "done", thread = "r1")), notify = true)
        assertEquals(0, nm.activeNotifications.size)
    }

    @Test fun withTheAppOpenItDoesNotRingButKeepsTrack() {
        TaskWatch.tasks(app, "", listOf(task("a", "running")), notify = false)
        TaskWatch.tasks(app, "", listOf(task("a", "done")), notify = false)
        assertEquals(0, nm.activeNotifications.size)
        TaskWatch.tasks(app, "", listOf(task("a", "done")), notify = true)
        assertEquals(0, nm.activeNotifications.size)
    }

    @Test fun aNewPermissionRingsOnceAndGoesWhenAnswered() {
        fun waiting() = nm.activeNotifications.any { it.tag?.startsWith("gregal-needs:") == true }
        TaskWatch.asks(app, "", listOf(ask("k1")), notify = true)
        assertTrue(waiting())
        nm.cancelAll()
        TaskWatch.asks(app, "", listOf(ask("k1")), notify = true)
        assertFalse(waiting())
        TaskWatch.asks(app, "", listOf(ask("k1"), ask("k2")), notify = true)
        assertTrue(waiting())
        TaskWatch.asks(app, "", emptyList(), notify = true)
        assertFalse(waiting())
    }

    @Test fun onePendingThreadOpensThatConversation() {
        val request = ask("k").copy(wind = "gregal", thread = "company-gregal-s7")
        TaskWatch.asks(app, "local-test", listOf(request), notify = true)
        val pending = nm.activeNotifications.single().notification.contentIntent
        val dest = NotificationNavigation.consume(org.robolectric.Shadows.shadowOf(pending).savedIntent)
        assertEquals("wind:gregal", dest?.target)
        assertEquals(request.thread, dest?.session)
    }

    @Test fun theWorkNoticeLandsOnWork() {
        val vm = GregalViewModel(app)
        vm.openScreenFromNotification("feina")
        assertEquals(Screen.Feina, vm.landing())
    }
}
