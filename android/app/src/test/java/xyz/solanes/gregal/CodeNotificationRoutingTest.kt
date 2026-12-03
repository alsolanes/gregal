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
