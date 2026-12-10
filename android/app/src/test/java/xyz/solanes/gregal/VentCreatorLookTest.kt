package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.assertIsSelected
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * El creador de vents en una sola pantalla: la cara gran i el nom a dalt, les
 * sis formes i els colors a la vista. Captures a `build/wind-creator/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h800dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentCreatorLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private fun show(pal: GregalPalette, edit: Vent? = null) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    VentEditor("ca", edit, onBack = {}, onSuggest = { _, _, _, _ -> }, onSave = { _, _ -> })
                }
            }
        }
        ui.mainClock.advanceTimeBy(800)
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/wind-creator/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun lesSisFormesEsVeuenSenseLliscarIUnVentNouNoSurtSempreBola() {
        show(AtmosferaClar)
        save("nou-clar")
        for (shape in VentShape.entries) ui.onNodeWithText(tr("ca", "app.company.windShape_" + shape.key)).assertIsDisplayed()
        ui.mainClock.autoAdvance = true
        ui.onNodeWithText(tr("ca", "app.company.windShape_s")).performClick()
        ui.waitForIdle()
        ui.onNodeWithText(tr("ca", "app.company.windShape_s")).assertIsSelected()
        ui.onNodeWithTag("wind-editor-preview").assertIsDisplayed()
    }

    @Test fun editarUnVentEnConservaLaForma() {
        show(AtmosferaFosc, Vent("brisa", "Brisa", "#8C6CE8", "Lectura", "pso"))
        save("editar-fosc")
        ui.onNodeWithText(tr("ca", "app.company.windShape_o")).assertIsSelected()
    }

    @Test fun unVentNouSurtAmbUnaFormaQueNoEsLaBola() {
        assertTrue(VentShape.BALL !in newWindShapes)
        assertTrue(newWindShapes.size >= 4)
    }
}
