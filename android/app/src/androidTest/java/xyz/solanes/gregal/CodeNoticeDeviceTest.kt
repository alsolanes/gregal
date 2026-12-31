package xyz.solanes.gregal

import android.app.Application
import android.app.NotificationManager
import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/**
 * Comprovació al dispositiu: un torn de Codi arriba com a novetat del vent
 * Gregal, i l'avís ha de dir «Codi», no el nom del vent, sense la seva cara.
 */
@RunWith(AndroidJUnit4::class)
class CodeNoticeDeviceTest {
    @Test fun codiTurnIsLabelledCodi() {
        val app = ApplicationProvider.getApplicationContext<Application>()
        val inst = androidx.test.platform.app.InstrumentationRegistry.getInstrumentation()
        inst.uiAutomation.executeShellCommand("pm grant ${app.packageName} android.permission.POST_NOTIFICATIONS").use { pfd ->
            java.io.FileInputStream(pfd.fileDescriptor).use { it.readBytes() }
        }
        assertTrue(app.checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS) == android.content.pm.PackageManager.PERMISSION_GRANTED)
        val nm = app.getSystemService(NotificationManager::class.java)
        nm.cancelAll()
        val origin = NotificationOrigins.local().id
        val code = WindNovetat(1, "gregal", "Gregal", "torn", "He arreglat el test", id = "n-code-1", conversation = "2026-12-31-fix")
        WindNotifications.veu(app, code, origin)
        val posted = nm.activeNotifications.single { it.tag?.contains("code:2026-12-31-fix") == true }
        val title = posted.notification.extras.getCharSequence(android.app.Notification.EXTRA_TITLE)?.toString()
        assertEquals(tr(Prefs(app).idioma, "app.mode.code"), title)

        val wind = WindNovetat(2, "xaloc", "Xaloc", "remind", "Bon dia", id = "n-wind-1")
        WindNotifications.veu(app, wind, origin)
        val other = nm.activeNotifications.single { it.tag?.contains("wind:xaloc") == true }
        assertTrue(other.notification.extras.getCharSequence(android.app.Notification.EXTRA_TITLE)?.toString()?.contains("Xaloc") == true)
    }
}
