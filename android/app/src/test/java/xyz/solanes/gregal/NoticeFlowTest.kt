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

    @Test fun changingServerDuringStartupCannotInstallTheOldRoster() {
        val gate = CountDownLatch(1)
        GregalTestServer { _, _ ->
            gate.await(10, TimeUnit.SECONDS)
            "{}"
        }.use { server ->
            val initial = server.conn()
            val prefs = Prefs(app)
            prefs.save(initial.host, initial.port, initial.token, initial.user)
            prefs.target = Prefs.TARGET_REMOTE
            vm.attachPrefs(prefs)
            vm.offlineStore(initial)!!.saveWinds("""{"winds":[{"id":"ada","name":"Ada"}],"avatarTheme":"minairo"}""")
            try {
                vm.startSaved(prefs)
                assertTrue(vm.restoringSession.value)
                eventually { vm.winds.value.singleOrNull()?.id == "ada" && server.requests.isNotEmpty() }
                assertEquals("minairo", vm._avatarTheme.value)
                assertFalse(vm.connected.value)
                val attempt = vm.connectionAttempt!!
                vm.switchServer()
                gate.countDown()
                eventually { attempt.isCompleted }
                assertFalse(vm.connected.value)
                assertFalse(vm.restoringSession.value)
                assertTrue(vm.winds.value.isEmpty())
            } finally { gate.countDown() }
        }
    }

    @Test fun expiredSavedSessionLeavesReconnectAndAsksForLogin() {
        GregalTestServer(status = { _, _ -> 401 }) { _, _ -> "Unauthorized" }.use { server ->
            val c = server.conn()
            val prefs = Prefs(app)
            prefs.save(c.host, c.port, c.token, c.user)
            prefs.target = Prefs.TARGET_REMOTE
            vm.attachPrefs(prefs)
            vm.startSaved(prefs)
            eventually { !vm.restoringSession.value }
            assertTrue(vm.signInReason.value.isNotBlank())
            assertFalse(vm.connected.value)
            assertTrue(prefs.token.isEmpty())
            vm.startSaved(prefs)
            assertFalse(vm.restoringSession.value)
        }
    }

    private fun tap() = vm.openConversationFromNotification(origin, target, second, "m2")

    @Test fun deleteSelectedRemoteChatClearsOnlyItsOwnCopiesAfterConfirmation() {
        GregalTestServer { path, _ ->
            when {
                path.startsWith("DELETE /api/winds/sessions ") -> """{"ok":true}"""
                path.startsWith("GET /api/winds/threads") -> """{"threads":[{"wind":"$wind","name":"$first"}]}"""
                else -> "{}"
            }
        }.use { server ->
            connect(server, offline = false)
            vm.selectWindThread(wind, second, listOf(GregalViewModel.PetMsg("pet", "saved", id = "m2")))
            vm.openVentsChat(target)
            val store = vm.offlineStore(vm.conn.value)!!
            store.saveChat(wind, vm.windChat.value.getValue(wind), second)
            NoticePage.save(app.cacheDir, origin, second, "m2", cached)
            NoticePage.save(app.cacheDir, origin, first, "m2", cached.replace(second, first))
            vm._windThreads.value = listOf(WindThread(wind, first), WindThread(wind, second))
            var finished = false
            vm.deleteWindSession(wind, second) { assertNull(it); finished = true }
            eventually { finished }
            val delete = synchronized(server.requests) { server.requests.single { it.first.startsWith("DELETE ") } }
            assertTrue(delete.first.startsWith("DELETE /api/winds/sessions "))
            val body = org.json.JSONObject(delete.second)
            assertEquals(wind, body.getString("wind"))
            assertEquals(second, body.getString("name"))
            assertTrue(body.getBoolean("allow_active"))
            assertNull(vm.ventsOpen.value)
            assertNull(vm.windChat.value[wind])
            assertEquals("", vm.openWindThread(wind))
            assertEquals(listOf(first), vm.windThreads.value.map { it.name })
            assertNull(store.chatPage(wind))
            assertNull(NoticePage.read(app.cacheDir, origin, second, "m2"))
            assertNotNull(NoticePage.read(app.cacheDir, origin, first, "m2"))
        }
    }

    @Test fun deleteDoesNotQueueOrLoseMessagesOnConflict() {
        GregalTestServer(status = { _, _ -> 409 }) { _, _ -> "session has a running turn" }.use { server ->
            connect(server)
            vm.deleteWindSession(wind, first) { assertNotNull(it) }
            vm._offline.value = false
            vm._outbox.value = listOf(OutboxItem(wind, "pending", 1, first))
            vm.deleteWindSession(wind, first) { assertNotNull(it) }
            assertTrue(server.requests.isEmpty())
            vm._outbox.value = emptyList()
            var rejected = false
            vm.deleteWindSession(wind, first) { rejected = it != null }
            eventually { rejected }
            assertEquals(1, server.requests.size)
            assertEquals(first, vm.openWindThread(wind))
            assertEquals("previous", vm.windChat.value[wind]?.single()?.text)
        }
    }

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

    @Test fun newMessageWakesRetryWithoutManualAction() {
        GregalTestServer { path, _ ->
            if (path.startsWith("POST /api/winds/chat/stream")) "event: done\ndata: {\"reply\":\"fet\",\"messageId\":\"m3\"}\n\n" else "{}"
        }.use { server ->
            connect(server)
            vm.sendWindMessage(wind, "pendent")
            shadowOf(Looper.getMainLooper()).idleFor(600, TimeUnit.MILLISECONDS)
            eventually { !vm.offline.value && vm.outbox.value.isEmpty() && wind !in vm.windBusy.value }
            assertEquals(1, synchronized(server.requests) { server.requests.count { it.first.startsWith("POST /api/winds/chat") } })
        }
    }

    @Test fun foregroundAndRepeatedRetrySendThePendingMessageOnlyOnce() {
        GregalTestServer(status = { path, _ -> if (path.startsWith("GET /api/me ")) 404 else 200 }) { path, _ ->
            when {
                path.startsWith("GET /api/state ") -> """{"mode":"chat"}"""
                path.startsWith("POST /api/winds/chat/stream") -> "event: done\ndata: {\"reply\":\"fet\",\"messageId\":\"m3\"}\n\n"
                else -> "{}"
            }
        }.use { server ->
            connect(server)
            vm.sendWindMessage(wind, "pendent")
            vm.onForegrounded()
            repeat(3) { vm.retryServerNow() }
            eventually { !vm.offline.value && vm.outbox.value.isEmpty() && wind !in vm.windBusy.value }
            val posts = synchronized(server.requests) { server.requests.filter { it.first.startsWith("POST /api/winds/chat") } }
            assertEquals(1, posts.size)
            assertTrue(posts.single().first.contains("session=$first"))
            assertTrue(posts.single().second.contains("pendent"))
            assertTrue(vm.offlineStore()!!.outbox().isEmpty())
        }
    }

    @Test fun unavailableStateKeepsTheQueueAndDiscardCancelsDelivery() {
        val available = java.util.concurrent.atomic.AtomicBoolean(false)
        GregalTestServer(status = { path, _ ->
            if (path.startsWith("GET /api/state ") && !available.get()) 503 else 200
        }) { _, _ -> "{}" }.use { server ->
            connect(server)
            vm.sendWindMessage(wind, "espera")
            vm.retryServerNow()
            eventually { synchronized(server.requests) { server.requests.any { it.first.startsWith("GET /api/state ") } } && !vm._probing.value }
            assertTrue(vm.offline.value)
            val queued = vm.outbox.value.single()
            vm.discardQueued(wind, queued.ts)
            available.set(true)
            vm.retryServerNow()
            eventually { !vm.offline.value }
            assertTrue(vm.outbox.value.isEmpty())
            assertFalse(synchronized(server.requests) { server.requests.any { it.first.startsWith("POST /api/winds/chat") } })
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
