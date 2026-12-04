package xyz.solanes.gregal

import android.app.Application
import android.content.Context
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/**
 * L'avís d'un torn de Codi tocat amb l'app tancada obre aquella conversa un
 * cop connectat, i els permisos contestats en un altre lloc no tornen a sortir.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class CodeNotificationRoutingTest {
    private lateinit var app: Application

    @Before fun setUp() {
        app = ApplicationProvider.getApplicationContext()
        app.getSharedPreferences("gregal", Context.MODE_PRIVATE).edit().clear().commit()
    }

    private fun vm() = GregalViewModel(app).apply { attachPrefs(Prefs(app)) }

    @Test fun `avis de Codi en fred porta a la conversa en connectar, encara que fossis als Vents`() {
        val vm = vm()
        vm.switchArea(AppArea.Vents)
        assertTrue(vm.simpleVents.value)
        // L'app encara no està connectada: l'avís es guarda per després.
        vm.openCodeConversationFromNotification("2026-12-03-app")
        assertEquals(Screen.Chat, vm.landing())
        assertFalse(vm.simpleVents.value)
        // Consumit: una altra connexió ja no hi torna.
        vm.switchArea(AppArea.Vents)
        assertEquals(Screen.Company, vm.landing())
    }

    @Test fun `el permis contestat a l'escriptori desapareix del mobil`() {
        val vm = vm()
        vm.onSse(SseEvent("approve_request", """{"key":"k1","call_id":"c1","name":"bash","args":{"command":"npm test"},"conversation":"conv-1","auto_approve_allowed":true}"""))
        val a = vm.approve.value
        assertNotNull(a)
        assertTrue(a!!.canRemember)
        assertTrue(vm.isCurrentCodeConversation("conv-1"))
        vm.onSse(SseEvent("approve_resolved", """{"key":"other","approved":true}"""))
        assertNotNull(vm.approve.value)
        vm.onSse(SseEvent("approve_resolved", """{"key":"k1","approved":true}"""))
        assertNull(vm.approve.value)
    }

    private fun idleUntil(timeoutSec: Long, done: () -> Boolean) {
        val deadline = System.nanoTime() + java.util.concurrent.TimeUnit.SECONDS.toNanos(timeoutSec)
        while (!done() && System.nanoTime() < deadline) {
            org.robolectric.Shadows.shadowOf(android.os.Looper.getMainLooper()).idleFor(java.time.Duration.ofMillis(200))
            Thread.sleep(5)
        }
    }

    /** Connectat a [server], als Vents, amb una pantalla de camí a la pila. */
    private fun atVents(server: FakeGregal): GregalViewModel {
        val vm = vm()
        vm.setConn(Conn("127.0.0.1", server.port, "t"))
        (vm.connected as kotlinx.coroutines.flow.MutableStateFlow).value = true
        vm.switchArea(AppArea.Vents)
        vm.go(Screen.Company)
        vm.go(Screen.Prefs)
        vm.go(Screen.Company)
        assertEquals(listOf(Screen.Company, Screen.Prefs), vm.backStack.value)
        return vm
    }

    @Test fun `l'avis de la conversa oberta passa a Codi sense la pila dels Vents`() {
        FakeGregal { "{}" }.use { server ->
            val vm = atVents(server)
            vm.onSse(SseEvent("done", """{"conversation":"conv-1"}"""))
            assertTrue(vm.isCurrentCodeConversation("conv-1"))
            vm.openCodeConversationFromNotification("conv-1")
            assertFalse(vm.simpleVents.value)
            assertEquals(Screen.Chat, vm.screen.value)
            assertEquals(emptyList<Screen>(), vm.backStack.value)
            // Enrere ja no torna a una pantalla dels Vents en mode Codi.
            assertFalse(vm.back())
            assertEquals(Screen.Chat, vm.screen.value)
        }
    }

    @Test fun `l'avis d'una altra conversa la repren i llavors passa a Codi`() {
        FakeGregal { """{"transcript":[{"role":"user","content":"hola"}],"msgs":1}""" }.use { server ->
            val vm = atVents(server)
            vm.openCodeConversationFromNotification("conv-2")
            idleUntil(10) { vm.screen.value == Screen.Chat }
            assertTrue(server.requests.any { it.startsWith("POST /api/resume") })
            assertFalse(vm.simpleVents.value)
            assertEquals(Screen.Chat, vm.screen.value)
            assertTrue(vm.isCurrentCodeConversation("conv-2"))
            assertEquals(emptyList<Screen>(), vm.backStack.value)
        }
    }

    @Test fun `si la conversa de l'avis no es pot obrir, et quedes on eres`() {
        FakeGregal(status = 500) { "{}" }.use { server ->
            val vm = atVents(server)
            vm.clearNotice()
            vm.openCodeConversationFromNotification("esborrada")
            idleUntil(10) { vm.notice.value.isNotBlank() }
            assertTrue(vm.notice.value.isNotBlank())
            // Ni mode Codi sobre una pantalla dels Vents, ni la pila perduda.
            assertTrue(vm.simpleVents.value)
            assertEquals(Screen.Company, vm.screen.value)
            assertEquals(listOf(Screen.Company, Screen.Prefs), vm.backStack.value)
        }
    }

    @Test fun `l'avis que et necessita se'n va quan ja no hi ha res per contestar`() {
        org.robolectric.Shadows.shadowOf(app).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        AppVisibility.foreground = false
        val nm = app.getSystemService(android.app.NotificationManager::class.java)
        fun waiting() = nm.activeNotifications.any { it.tag?.startsWith("gregal-needs:") == true }
        val vm = vm()
        // Contestat aquí mateix: el diàleg ja no hi és quan el servidor ho confirma.
        vm.onSse(SseEvent("approve_request", """{"key":"k1","call_id":"c1","name":"bash","args":{}}"""))
        assertTrue(waiting())
        vm.answerApprove(true)
        assertTrue(waiting())
        vm.onSse(SseEvent("approve_resolved", """{"key":"k1","approved":true}"""))
        assertFalse(waiting())
        // Una pregunta que caduca tampoc deixa l'avís penjat.
        vm.onSse(SseEvent("question_request", """{"key":"q1","call_id":"c2","query":"Quin?","options":[]}"""))
        assertTrue(waiting())
        vm.onSse(SseEvent("question_timeout", "{}"))
        assertFalse(waiting())
        // Amb una pregunta encara oberta, resoldre el permís no treu l'avís.
        vm.onSse(SseEvent("approve_request", """{"key":"k2","call_id":"c3","name":"bash","args":{}}"""))
        vm.onSse(SseEvent("question_request", """{"key":"q2","call_id":"c4","query":"Quin?","options":[]}"""))
        vm.onSse(SseEvent("approve_resolved", """{"key":"k2","approved":true}"""))
        assertTrue(waiting())
        vm.onSse(SseEvent("question_resolved", """{"key":"q2"}"""))
        assertFalse(waiting())
    }

    @Test fun `un permis forcat no ofereix recordar`() {
        val vm = vm()
        vm.onSse(SseEvent("approve_request", """{"key":"k2","call_id":"c2","name":"bash","args":{},"forced":true,"auto_approve_allowed":true}"""))
        assertEquals(false, vm.approve.value?.canRemember)
    }

    @Test fun `en reconnectar nomes queden els permisos encara pendents`() {
        val vm = vm()
        vm.onSse(SseEvent("approve_request", """{"key":"k3","call_id":"c3","name":"bash","args":{}}"""))
        vm.dropAnswered(listOf("k3"))
        assertNotNull(vm.approve.value)
        vm.dropAnswered(emptyList())
        assertNull(vm.approve.value)
    }
}
