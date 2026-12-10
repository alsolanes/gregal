package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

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
        Vent("gregal", "Gregal", "#8193FF", "Assistent"), Vent("xaloc", "Xaloc", "#EFA68F", "Música"),
        Vent("ponent", "Ponent", "#7FC8A9", "Cuina"), Vent("garbi", "Garbí", "#F2C14E", "Viatges"),
        Vent("mestral", "Mestral", "#6EA8FE", "Esport"), Vent("tramuntana", "Tramuntana", "#C792EA", "Casa"),
        Vent("llevant", "Llevant", "#F78C6C", "Feina"), Vent("migjorn", "Migjorn", "#89DDFF", "Salut"),
    )

    private fun show(pal: GregalPalette, motion: Boolean = false, onAll: (() -> Unit)? = null, onWind: (Vent, Rect) -> Unit = { _, _ -> }) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides motion) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    GregalBg {
                        VentsStartPage("ca", "Anna", winds, emptyList(), "", {}, busy = false,
                            onSend = {}, onWind = onWind, onThread = {}, working = setOf("xaloc"), onAllWinds = onAll)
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

    // Portada tranquil·la: només Gregal i els vents de sempre (fins a cinc), sense
    // la pastilla de l'ofici, i un enllaç a tots; abans hi eren tots, amb pastilla.
    @Test fun `nomes hi ha gregal i els vents de sempre, i un enllac a tots`() {
        var all = false
        show(DarkPal, onAll = { all = true })
        save("dark")
        ui.onNodeWithTag("start-wind-gregal").assertIsDisplayed()
        ui.onAllNodes(hasTestTag("start-wind-garbi") or hasTestTag("start-wind-mestral")).assertCountEquals(2)
        ui.onNodeWithTag("start-wind-tramuntana").assertDoesNotExist()
        ui.onNodeWithTag("start-wind-migjorn").assertDoesNotExist()
        ui.onNodeWithTag("start-all-winds").assertTextEquals("Tots els vents · 8 ›").performClick()
        assertTrue("l'enllaç obre el directori", all)
    }

    @Test fun `els vents de sempre son gregal i els de les converses mes recents`() {
        val threads = listOf(VentThread(wind = "migjorn", name = "a", title = "Concerts", at = "2026-12-01T10:00:00Z"), VentThread(wind = "ponent", name = "b", title = "Sopar", at = "2026-11-30T10:00:00Z"))
        assertEquals(listOf("gregal", "migjorn", "ponent", "xaloc", "garbi"), startWinds(winds, threads).map { it.id })
    }

    @Test fun `un vent que treballa porta un punt i ho diu`() {
        show(DarkPal)
        ui.onNodeWithTag("start-wind-busy-xaloc", useUnmergedTree = true).assertExists()
        ui.onNodeWithTag("start-wind-busy-gregal", useUnmergedTree = true).assertDoesNotExist()
        ui.onNodeWithTag("start-wind-xaloc").assert(SemanticsMatcher.expectValue(SemanticsProperties.StateDescription, "Treballant…"))
    }

    @Test fun `tocar una cara diu quin vent i d'on surt la cara`() {
        var got: Pair<Vent, Rect>? = null
        show(LightPal) { w, r -> got = w to r }
        ui.onNodeWithTag("start-wind-xaloc").performClick()
        val (wind, from) = requireNotNull(got)
        assertEquals("xaloc", wind.id)
        val face = ui.onNodeWithTag("start-wind-xaloc").fetchSemanticsNode().boundsInRoot
        assertTrue("la cara és dins de la columna tocada: $from a $face", face.contains(from.center) && from.width > 0f)
    }
}
