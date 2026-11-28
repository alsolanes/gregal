package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import org.junit.Assert.assertEquals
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
 * La fila de cares de la portada de Vents (tasca 133): hi són tots els vents,
 * llisca amb imant, respiren desacompassades, diuen qui treballa i la cara
 * tocada vola fins a la capçalera del xat. Captures a `build/vents-start-faces/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentsStartFacesTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val winds = listOf(
        Wind("gregal", "Gregal", "#8193FF", "Assistent"), Wind("xaloc", "Xaloc", "#EFA68F", "Música"),
        Wind("ponent", "Ponent", "#7FC8A9", "Cuina"), Wind("garbi", "Garbí", "#F2C14E", "Viatges"),
        Wind("mestral", "Mestral", "#6EA8FE", "Esport"), Wind("tramuntana", "Tramuntana", "#C792EA", "Casa"),
        Wind("llevant", "Llevant", "#F78C6C", "Feina"), Wind("migjorn", "Migjorn", "#89DDFF", "Salut"),
    )

    private fun show(pal: GregalPalette, motion: Boolean = false, onWind: (Wind, Rect) -> Unit = { _, _ -> }) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides motion) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    GregalBg {
                        VentsStartPage("ca", "Anna", winds, emptyList(), "", {}, busy = false,
                            onSend = {}, onWind = onWind, onThread = {}, working = setOf("xaloc"))
                    }
                }
            }
        }
        ui.mainClock.advanceTimeBy(600)
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/vents-start-faces/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun `hi son tots els vents, tambe els que no hi caben`() {
        show(DarkPal)
        save("dark")
        ui.onNodeWithTag("start-wind-gregal").assertIsDisplayed()
        // A 360 dp no hi caben vuit cares: l'última s'hi arriba lliscant.
        // Lliscar la fila necessita fotogrames: sense moviment no hi ha cap animació infinita que ho impedeixi.
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("start-faces").performScrollToNode(hasTestTag("start-wind-migjorn"))
        ui.onNodeWithTag("start-wind-migjorn").assertIsDisplayed()
        save("dark-scrolled")
    }

    @Test fun `un vent que treballa porta un punt i ho diu`() {
        show(DarkPal)
        ui.onNodeWithTag("start-wind-busy-xaloc", useUnmergedTree = true).assertExists()
        ui.onNodeWithTag("start-wind-busy-gregal", useUnmergedTree = true).assertDoesNotExist()
        ui.onNodeWithTag("start-wind-xaloc").assert(SemanticsMatcher.expectValue(SemanticsProperties.StateDescription, "Treballant…"))
    }

    @Test fun `tocar una cara diu quin vent i d'on surt la cara`() {
        var got: Pair<Wind, Rect>? = null
        show(LightPal) { w, r -> got = w to r }
        ui.onNodeWithTag("start-wind-xaloc").performClick()
        val (wind, from) = requireNotNull(got)
        assertEquals("xaloc", wind.id)
        val face = ui.onNodeWithTag("start-wind-xaloc").fetchSemanticsNode().boundsInRoot
        assertTrue("la cara és dins de la columna tocada: $from a $face", face.contains(from.center) && from.width > 0f)
    }
}
