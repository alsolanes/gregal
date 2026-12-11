package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.test.core.app.ApplicationProvider
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** L'avís d'una conversa que no és a la llista: no es queda «esperant» per sempre. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class MissingConversationTest {
    @get:Rule val ui = createComposeRule()

    @Test fun `primer l'obre i si no hi es ho diu, amb com tornar-hi`() {
        val app = ApplicationProvider.getApplicationContext<Application>()
        val vm = GregalViewModel(app)
        vm.attachPrefs(Prefs(app))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) { MissingConversation(vm, "ca", "wind:no-hi-es") }
            }
        }
        ui.mainClock.autoAdvance = false
        ui.onNodeWithText("Obrint la conversa", substring = true).assertExists()
        ui.mainClock.advanceTimeBy(6_000)
        ui.onNodeWithText("Aquesta conversa no és aquí").assertExists()
        ui.onNodeWithText("Torna als Vents").assertExists()
        ui.onNodeWithTag("missing-retry").assertExists()
    }
}
