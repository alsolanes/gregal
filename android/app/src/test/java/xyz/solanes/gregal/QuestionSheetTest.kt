package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/** La pregunta del mode Codi: una opció envia la seva etiqueta, el text lliure s'envia tal qual i «Deixa-ho» envia buit. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class QuestionSheetTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val q = QuestionReq("k1", "c1", "Com vols que estructuri el motor del joc?", listOf(
        QuestionOption("Un sol fitxer js/motor.js", "Més ràpid de fer; el pont el carrega directament"),
        QuestionOption("Mòduls separats", "world, player, fx i audio, com a zefir/"),
        QuestionOption("Reaprofita zefir/", "Copia el motor existent i adapta'n els imports"),
    ))

    private fun show(dark: Boolean, onAnswer: (String) -> Unit) = ui.setContent {
        val pal = if (dark) DarkPal else LightPal
        CompositionLocalProvider(LocalPal provides pal) {
            MaterialTheme(colorScheme = pal.scheme()) {
                Box(Modifier.background(SuperficieOpaca).padding(top = 20.dp).fillMaxWidth().testTag("shot")) {
                    QuestionBody("ca", q, onAnswer)
                }
            }
        }
    }

    @Test fun anOptionSendsItsLabel() {
        var got: String? = null
        show(dark = true) { got = it }
        ui.onNodeWithTag("question-option-1").performClick()
        assertEquals("Mòduls separats", got)
    }

    @Test fun freeTextAndLeave() {
        val got = mutableListOf<String>()
        show(dark = false) { got += it }
        ui.onNodeWithTag("question-free").performTextInput("  Fes-ho amb Three.js  ")
        ui.onNodeWithTag("question-send").performClick()
        ui.onNodeWithTag("question-leave").performClick()
        assertEquals(listOf("Fes-ho amb Three.js", ""), got)
    }

    // Captures per revisar el disseny: GREGAL_SHOTS=<carpeta> les desa en clar i en fosc.
    @Test fun shotDark() = shot(true)
    @Test fun shotLight() = shot(false)

    private fun shot(dark: Boolean) {
        val dir = System.getenv("GREGAL_SHOTS") ?: return
        run {
            show(dark) {}
            ui.waitForIdle()
            val r = ui.onNodeWithTag("shot", useUnmergedTree = true).fetchSemanticsNode().boundsInWindow
            val view = ui.activity.window.decorView
            val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
            ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
            val cut = Bitmap.createBitmap(bmp, r.left.toInt(), r.top.toInt(), r.width.toInt(), r.height.toInt())
            File(dir).mkdirs()
            File(dir, "android-question-${if (dark) "dark" else "light"}.png").outputStream().use { cut.compress(Bitmap.CompressFormat.PNG, 100, it) }
        }
    }
}
