package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h720dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentsLandingTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    @Test fun compactHomeProtectsDraft() {
        var text by mutableStateOf("")
        var pal by mutableStateOf(DarkPal)
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    val winds = listOf(Wind("gregal", "Gregal", "#FFB45C", "Assistent"),
                        Wind("xaloc", "Xaloc", "#72B4FE", "Música"))
                    val topics = listOf(
                        WindThread("gregal", "company-gregal-s3", "Web del forn", "2026-10-12T10:00:00Z"),
                        WindThread("gregal", "company-gregal-s2", "Viatge", "2026-10-10T10:00:00Z"),
                        WindThread("xaloc", "company-xaloc", "Concerts a Girona", "2026-10-08T10:00:00Z"))
                    VentsStartPage("ca", "Aleix", winds, topics, text, { text = it }, false,
                        { error("unexpected send") }, { _, _ -> }, {}, Modifier.background(pal.page), remote = true)
                }
            }
        }
        for ((name, theme) in listOf("dark" to DarkPal, "light" to LightPal)) {
            pal = theme
            ui.waitForIdle()
            ui.onNodeWithTag("start-greeting").assertIsDisplayed()
            ui.onNodeWithTag("start-actions").assertIsDisplayed()
            ui.onNodeWithText("Web del forn").assertExists()
            ui.onNodeWithText("Viatge").assertDoesNotExist()
            val view = ui.activity.window.decorView
            val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
            ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
            java.io.File("build/chat-look/landing-$name.png").also { it.parentFile!!.mkdirs() }.outputStream().use {
                bmp.compress(Bitmap.CompressFormat.PNG, 100, it)
            }
        }
        ui.onNodeWithTag("ask-input").performTextInput("Hola")
        ui.onNodeWithTag("start-action-site").performClick()
        ui.onNodeWithTag("ask-input").assertTextContains("servidor", substring = true)
        ui.onNodeWithTag("ask-input").assertTextContains("Hola", substring = true)
        ui.onNodeWithTag("ask-send").assertIsEnabled()
    }
}
