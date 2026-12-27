package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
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
class WindCreatorLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    @Test fun pelutShowsDistinctShapesEyesAndMouthsAtChatSize() {
        val face = Wind("gregal", "Gregal", "#20BD96", "", "pso").faceStyle
        val colors = listOf(Color(0xFF20BD96), Color(0xFFF05075), Color(0xFFFFAA22))
        val rows = listOf(
            WindShape.entries.map { face.copy(shape = it, eyes = WindEyes.WIDE) },
            WindEyes.entries.map { face.copy(eyes = it, mouth = WindMouth.OPEN) },
            WindMouth.entries.map { face.copy(mouth = it, eyes = WindEyes.STARRY) },
        )
        ui.setContent {
            CompositionLocalProvider(LocalPal provides AtmosferaFosc, LocalWindMotion provides false, LocalAvatarTheme provides "pelut") {
                Column {
                    for (options in rows) Row {
                        for (style in options) WindFace(48, accent = Color(0xFF20BD96), style = style, clay = true)
                    }
                    Row { for (color in colors) WindFace(96, accent = color, style = face, clay = true) }
                }
            }
        }
        ui.waitForIdle()
        val view = ui.activity.window.decorView
        val edge = with(ui.density) { 48.dp.roundToPx() }
        val bmp = Bitmap.createBitmap(6 * edge, 5 * edge, Bitmap.Config.ARGB_8888)
        // The studio portraits decode on a worker. Wait for all three fur colours.
        ui.waitUntil(10_000) {
            ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
            val samples = colors.indices.map { bmp.getPixel((2 * it + 1) * edge, 3 * edge + edge * 2 / 3) }
            android.graphics.Color.green(samples[0]) > android.graphics.Color.red(samples[0]) &&
                android.graphics.Color.red(samples[1]) > android.graphics.Color.green(samples[1]) &&
                android.graphics.Color.green(samples[2]) > android.graphics.Color.blue(samples[2])
        }
        rows.forEachIndexed { y, options ->
            val faces = options.indices.map { x -> Bitmap.createBitmap(bmp, x * edge, y * edge, edge, edge) }
            for (i in faces.indices) for (j in 0 until i) {
                assertTrue("identical options in row $y: $i and $j", !faces[i].sameAs(faces[j]))
            }
        }
        File("build/wind-creator/pelut.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    private fun show(pal: GregalPalette, edit: Wind? = null) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    WindEditor("ca", edit, onBack = {}, onSuggest = { _, _, _, _ -> }, onSave = { _, _ -> })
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
        for (shape in WindShape.entries) ui.onNodeWithText(tr("ca", "app.company.windShape_" + shape.key)).assertIsDisplayed()
        ui.mainClock.autoAdvance = true
        ui.onNodeWithText(tr("ca", "app.company.windShape_s")).performClick()
        ui.waitForIdle()
        ui.onNodeWithText(tr("ca", "app.company.windShape_s")).assertIsSelected()
        ui.onNodeWithTag("wind-editor-preview").assertIsDisplayed()
    }

    @Test fun editarUnVentEnConservaLaForma() {
        show(AtmosferaFosc, Wind("brisa", "Brisa", "#8C6CE8", "Lectura", "pso"))
        save("editar-fosc")
        ui.onNodeWithText(tr("ca", "app.company.windShape_o")).assertIsSelected()
    }

    @Test fun unVentNouSurtAmbUnaFormaQueNoEsLaBola() {
        assertTrue(WindShape.BALL !in newWindShapes)
        assertTrue(newWindShapes.size >= 4)
    }
}
