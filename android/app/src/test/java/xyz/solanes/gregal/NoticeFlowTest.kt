package xyz.solanes.gregal

import android.app.Application
import android.os.Looper
import androidx.lifecycle.viewModelScope
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.cancel
import org.junit.After
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
@LooperMode(LooperMode.Mode.PAUSED)
class NoticeFlowTest {
    private val app = ApplicationProvider.getApplicationContext<Application>()
    private val vm = GregalViewModel(app)
    private val wind = "brisa"
    private val first = "company-brisa-s1"
    private val second = "company-brisa-s2"
    private val target = "wind:$wind"
    private val cached = """{"session":"$second","history":[{"from":"pet","id":"m2","text":"saved"}]}"""
    private val notice = WindNovetat(1, wind, "Brisa", "routine", "saved", messageId = "m2", session = second)
    private val origin get() = vm.conn.value.notificationOrigin().id

    @After fun reset() {
        vm.viewModelScope.cancel()
        MessageFocus.request.value = null
    }

    private fun connect(server: GregalTestServer, offline: Boolean = true) {
        val c = server.conn()
        val p = Prefs(app)
        p.save(c.host, c.port, c.token, c.user)
        vm.attachPrefs(p)
        vm.setConn(c)
        vm._connected.value = true
        vm._offline.value = offline
        vm.selectWindThread(wind, first, listOf(GregalViewModel.PetMsg("pet", "previous", id = "m1")))
    }

    private fun eventually(ready: () -> Boolean) {
        val until = System.nanoTime() + TimeUnit.SECONDS.toNanos(8)
        while (!ready()) {
            assertTrue("The requested state was never reached", System.nanoTime() < until)
            shadowOf(Looper.getMainLooper()).idle()
            Thread.sleep(5)
        }
    }

    private fun tap() = vm.openConversationFromNotification(origin, target, second, "m2")

    @Test fun backgroundStreamAlreadyHasTheCommittedPageWithoutANewRequest() {
        val body = """{"reply":"saved","session":"$first","messageId":"m2","history":[{"from":"pet","id":"m2","text":"saved"}]}"""
        GregalTestServer { path, _ ->
            if (path.startsWith("POST /api/winds/chat/stream")) "event: done\ndata: $body\n\n" else "{}"
        }.use { server ->
            connect(server, offline = false)
            val fg = AppVisibility.foreground
            try {
                AppVisibility.foreground = false
                vm.sendWindMessage(wind, "message")
                eventually { wind !in vm._windBusy.value && vm.windChat.value[wind]?.lastOrNull()?.id == "m2" }
                assertEquals("saved", NoticePage.read(app.cacheDir, origin, first, "m2")?.last()?.text)
                assertFalse(server.requests.any { it.first.startsWith("GET /api/winds/chat?") })
            } finally {
                AppVisibility.foreground = fg
            }
        }
    }

    @Test fun aMismatchedOrProvisionalReplyCannotPopulateThePreview() {
        GregalTestServer { _, _ -> "{}" }.use { server ->
            connect(server)
            val fg = AppVisibility.foreground
            try {
                AppVisibility.foreground = false
                val api = server.conn().api()
                fun reply(fields: String = ""): WindReply {
                    val json = """{"reply":"saved","messageId":"m2",$fields${cached.drop(1)}"""
                    return (api.parseWindStreamEvent("done", json) as GregalApi.WindStreamEvent.DoneWind).reply
                }
                NoticePage.rememberReply(app, origin, wind, first, reply())
                NoticePage.rememberReply(app, origin, wind, second, reply(""""background":{},"""))
                NoticePage.rememberReply(app, "old", wind, second, reply())
                assertNull(NoticePage.read(app.cacheDir, origin, first, "m2"))
                assertNull(NoticePage.read(app.cacheDir, origin, second, "m2"))
                assertNull(NoticePage.read(app.cacheDir, "old", second, "m2"))
                NoticePage.rememberReply(app, origin, wind, "", reply())
                assertEquals("saved", NoticePage.read(app.cacheDir, origin, second, "m2")?.last()?.text)
            } finally {
                AppVisibility.foreground = fg
            }
        }
    }

    @Test fun aTaskSummaryOpensThePausedResultInItsOwnThread() {
        val summary = """{"tasks":[{"id":"enc-a","task":"test","thread":"$target","session":"$second","status":"failed","state":"blocked","error":"stuck","messageId":"m2"}]}"""
        GregalTestServer { _, _ -> summary }.use { server ->
            connect(server)
            val task = server.conn().api().windTasks().single()
            assertEquals("stuck", task.displayStatus)
            NoticePage.save(app.cacheDir, origin, second, "m2", cached)
            MessageFocus.open(target, "m1")
            vm.openTaskResult(task)
            eventually { vm.ventsOpen.value == target }
            assertEquals(second, vm.openWindThread(wind))
            assertEquals("m2", MessageFocus.request.value?.messageId)
            assertEquals("m2", vm.windChat.value[wind]?.single()?.id)
            assertEquals(1, server.requests.size)
        }
    }

    @Test fun offlineTapJoinsTheOutstandingFetchBeforeSwitchingThreads() {
        GregalTestServer { _, _ -> cached }.use { server ->
            connect(server)
            val posted = CountDownLatch(1)
            val release = CountDownLatch(1)
            val worker = thread {
                NoticePage.postAndPrefetch(app, origin, notice) {
                    posted.countDown()
                    release.await(5, TimeUnit.SECONDS)
                }
            }
            try {
                assertTrue(posted.await(5, TimeUnit.SECONDS))
                tap()
                shadowOf(Looper.getMainLooper()).idle()
                assertEquals(first, vm.openWindThread(wind))
                assertTrue(vm.deferredNotices.value.isEmpty())
            } finally {
                release.countDown()
                worker.join(5_000)
            }
            eventually { vm.ventsOpen.value == target }
            assertEquals(second, vm.openWindThread(wind))
            assertEquals("m2", vm.windChat.value[wind]?.single()?.id)
            assertEquals("m2", MessageFocus.request.value?.messageId)
            assertTrue(vm.deferredNotices.value.isEmpty())
            assertEquals(1, server.requests.size)
        }
    }

    @Test fun missingOrUnpairedNoticeDoesNotReplaceTheCurrentThread() {
        GregalTestServer { _, _ -> cached }.use { server ->
            connect(server)
            NoticePage.save(app.cacheDir, "other-origin", second, "m2", cached)
            vm.offlineStore()!!.saveChat(wind, listOf(GregalViewModel.PetMsg("pet", "wrong", id = "m2")), first)
            tap()
            eventually { vm.deferredNotices.value.isNotEmpty() }
            assertEquals(first, vm.openWindThread(wind))
            assertEquals("m1", vm.windChat.value[wind]?.single()?.id)
            assertTrue(server.requests.isEmpty())
        }
    }

    @Test fun exactOfflineHistoryCanOpenTheNoticeIfThePreloadWasEvicted() {
        GregalTestServer { _, _ -> cached }.use { server ->
            connect(server)
            vm.offlineStore()!!.saveChat(wind, listOf(GregalViewModel.PetMsg("pet", "answer", id = "m2")), second)
            tap()
            eventually { vm.ventsOpen.value == target }
            assertEquals(second, vm.openWindThread(wind))
            assertEquals("answer", vm.windChat.value[wind]?.single()?.text)
            assertTrue(server.requests.isEmpty())
        }
    }

    @Test fun anOfflineDraftStaysAfterTheNotifiedAnswerInTheSameThread() {
        GregalTestServer { _, _ -> cached }.use { server ->
            connect(server)
            vm.selectWindThread(wind, second, listOf(GregalViewModel.PetMsg("pet", "old", id = "m1")))
            vm.sendWindMessage(wind, "draft")
            vm.offlineStore()!!.saveChat(wind, listOf(GregalViewModel.PetMsg("pet", "old", id = "m1"),
                GregalViewModel.PetMsg("pet", "new", id = "m2")), second)
            tap()
            eventually { vm.ventsOpen.value == target }
            assertEquals(listOf("old", "new", "draft"), vm.windChat.value[wind]?.map { it.text })
            assertEquals("queued", vm.windChat.value[wind]?.last()?.kind)
            assertEquals(second, vm.offlineStore()!!.outbox().single().session)
            assertTrue(server.requests.isEmpty())
        }
    }

    @Test fun offlineQueueCannotFollowTheNextNotificationToADifferentThread() {
        GregalTestServer { path, _ ->
            if (path.startsWith("POST /api/winds/chat/stream")) "event: done\ndata: {\"reply\":\"done\",\"messageId\":\"m3\"}\n\n" else "{}"
        }.use { server ->
            connect(server)
            vm.sendWindMessage(wind, "answer in the first thread")
            assertEquals(first, vm.offlineStore()!!.outbox().single().session)
            NoticePage.save(app.cacheDir, origin, second, "m2", cached)
            tap()
            eventually { vm.ventsOpen.value == target }
            assertEquals(listOf("m2"), vm.windChat.value[wind]?.map { it.id })
            vm._offline.value = false
            vm.flushOutbox()
            vm.flushOutbox()
            eventually { wind !in vm.outboxElsewhere && vm.outbox.value.isEmpty() }
            val posts = synchronized(server.requests) { server.requests.filter { it.first.startsWith("POST /api/winds/chat") } }
            assertEquals(1, posts.size)
            assertTrue(posts.single().first.contains("?session=$first "))
            assertEquals(second, vm.openWindThread(wind))
            assertEquals(listOf("m2"), vm.windChat.value[wind]?.map { it.id })
        }
    }

    @Test fun serverErrorThatSoundsLikeALocalNetworkFailureDoesNotReplay() {
        GregalTestServer { path, _ ->
            if (path.startsWith("POST /api/winds/chat/stream"))
                "event: error\ndata: {\"error\":\"failed to connect to the provider\"}\n\n" else "{}"
        }.use { server ->
            connect(server, offline = false)
            vm.sendWindMessage(wind, "one request")
            eventually { wind !in vm.windBusy.value && server.requests.isNotEmpty() }
            assertTrue(vm.offlineStore()!!.outbox().isEmpty())
            assertEquals("error", vm.windChat.value[wind]?.last()?.kind)
            assertEquals(1, synchronized(server.requests) { server.requests.count { it.first.startsWith("POST /api/winds/chat") } })
        }
    }
}
