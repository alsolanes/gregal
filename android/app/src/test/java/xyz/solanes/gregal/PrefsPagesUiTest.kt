package xyz.solanes.gregal

import android.app.Application
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class PrefsPagesUiTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private fun host(prefs: Prefs? = null): GregalViewModel {
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        prefs?.let { vm.attachPrefs(it) }
        vm.openPreferences()
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal) {
                MaterialTheme(colorScheme = LightPal.scheme()) { PrefsScreen(vm) {} }
            }
        }
        return vm
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = android.graphics.Bitmap.createBitmap(view.width, view.height, android.graphics.Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        java.io.File("build/prefs/$name.png").also { it.parentFile?.mkdirs() }.outputStream()
            .use { bmp.compress(android.graphics.Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun settingsIndexRoutesToConnectionsWithoutShowingCredentialForms() {
        val vm = host()
        // The permission rule is shared by Codi and Vents, so Vents shows it too.
        ui.onNodeWithText(PrefsPage.Permissions.title(vm.idioma.value)).assertExists()
        // This host uses the local server, whose owner is an administrator.
        ui.onNodeWithText(PrefsPage.Server.title(vm.idioma.value)).assertExists()
        ui.onAllNodes(hasSetTextAction()).assertCountEquals(0)
        ui.onNodeWithText(PrefsPage.Connections.title(vm.idioma.value)).performClick()
        // Google first; the iCal and app-password pages are not on the way any more.
        ui.onNodeWithTag("google-card").assertExists()
        ui.onNodeWithText(PrefsPage.CalendarMail.title(vm.idioma.value)).assertDoesNotExist()
        ui.onAllNodes(hasSetTextAction()).assertCountEquals(0)
        // Without Google on the server, the card leads to them.
        ui.runOnIdle { vm.openPreferences(PrefsPage.CalendarMail) }
        ui.onNodeWithText("Google Calendar").assertIsDisplayed()
        ui.onNodeWithText("Gmail").assertIsDisplayed()
        ui.onAllNodes(hasSetTextAction()).assertCountEquals(0)
    }

    @Test fun generalPageHasNoCodingToolsSwitchBecauseTheDrawerSelectorReplacesIt() {
        val vm = host()
        ui.onNodeWithText(PrefsPage.General.title(vm.idioma.value)).performClick()
        ui.runOnIdle { assertEquals(PrefsPage.General, vm.prefsPage.value) }
        ui.onNodeWithText("Eines de programació").assertDoesNotExist()
        ui.onNodeWithText("Coding tools").assertDoesNotExist()
    }

    @Test fun modelsPageChoosesTheOneModelOfTheWinds() {
        val vm = host()
        ui.onNodeWithText(PrefsPage.Models.title(vm.idioma.value)).performClick()
        ui.runOnIdle { vm._windsModel.value = "local/mistral-5-nano" }
        save("models")
        ui.onNodeWithTag("winds-default-model").performScrollTo().assertIsDisplayed().performClick()
        ui.onNodeWithTag("model-search").assertExists()
    }

    @Test fun personalisationIsOnePageWithTheNamesOnIt() {
        val vm = host()
        ui.onNodeWithText(PrefsPage.Appearance.title(vm.idioma.value)).performClick()
        ui.onNodeWithText(tr(vm.idioma.value, "prefs.ventsName")).performScrollTo().assertIsDisplayed()
        ui.onNodeWithText(PrefsPage.Theme.title(vm.idioma.value)).assertDoesNotExist()
        ui.onNodeWithText(PrefsPage.Palette.title(vm.idioma.value)).assertDoesNotExist()
    }

    @Test fun glassSwitchIsOffByDefaultAndPersistsWhenTurnedOn() {
        val prefs = Prefs(ApplicationProvider.getApplicationContext<Application>())
        val vm = host(prefs = prefs)
        ui.onNodeWithText(PrefsPage.Appearance.title(vm.idioma.value)).performClick()
        ui.onNode(hasText(tr(vm.idioma.value, "prefs.glass")) and hasClickAction()).assertIsOff().performClick()
        ui.runOnIdle {
            assertEquals(true, vm.glass.value)
            assertEquals(true, Prefs(ApplicationProvider.getApplicationContext<Application>()).glass)
        }
    }

    @Test fun glassSavedEarlierIsOnWhenTheAppStartsAgain() {
        val prefs = Prefs(ApplicationProvider.getApplicationContext<Application>())
        prefs.glass = true
        val vm = GregalViewModel(ApplicationProvider.getApplicationContext<Application>())
        vm.attachPrefs(prefs)
        assertEquals(true, vm.glass.value)
    }
}
