package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** 118: the minairó pack, a Catalan minairó with a red barretina and a white beard, in every mood. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w720dp-h1280dp-xxhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WindMinairoTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val six = listOf(
        "Tramuntana" to "#5B8DEF" to "pso", "Xaloc" to "#EFA68F" to "bss", "Bit" to "#29ADFF" to "eon",
        "Garbí" to "#F2C14E" to "mto", "Llevant" to "#3FAE73" to "pon", "Mestral" to "#8E6CD9" to "bts",
    ).map { (nc, code) -> Vent(nc.first.lowercase(), nc.first, nc.second, "r", style = code, avatar = "minairo") }

    @Test fun `a wind whose own avatar is minairo is drawn as one in Free mode`() {
        assertTrue("minairo" in windPacks)
        assertEquals("minairo", windPack("free", six[0].faceStyle))
        assertEquals("minairo", windPack("minairo", six[0].faceStyle.copy(pack = "")))
        assertEquals("minairo", avatarThemeOf("""{"avatarTheme":"minairo"}"""))
        assertEquals("Minairons", tr("ca", avatarLabelKey("minairo")))
        assertEquals("Minairons", tr("en", avatarLabelKey("minairo")))
    }

    /** A minairó as winds.js sees a saved wind: its id, the bearing it blows from and its style code. */
    private fun styleOf(id: String, code: String = "pso") = windStyleOf(code).copy(windId = id, bearing = windDirection(id, id))

    @Test fun `each wind gets its own minairo, the same one every time`() {
        val names = listOf("tramuntana", "gregal", "llevant", "xaloc", "migjorn", "garbi", "ponent", "mestral", "bit", "lupa", "boira", "pessic")
        val mouths = listOf("s", "o", "n", "t")
        val styles = names.mapIndexed { i, id -> styleOf(id, "p" + mouths[i % 4] + "o") }
        val body = Color(0xFFA8CDE2)
        val looks = styles.map { minairoLook(it, body) }
        assertEquals(looks, styles.map { minairoLook(it, body) })
        assertEquals("both fold sides", setOf(-1, 1), looks.map { it.fold }.toSet())
        assertEquals("a beard length per mouth", 4, looks.map { it.beard }.toSet().size)
        assertEquals("needle case, St John's wort and pebble", 3, looks.map { it.gear }.toSet().size)
    }

    private data class Pick(val id: String, val seed: Int, val onBlue: Color, val onPink: Color, val brows: String, val moustache: String, val glasses: Boolean)

    @Test fun `the fourth letter of the style is the barretina the person picked`() {
        val palette = listOf("v" to 0xFFC9342C, "m" to 0xFF6E2F6B, "f" to 0xFF2E6B3F, "o" to 0xFFC8962E, "b" to 0xFF26406E, "g" to 0xFF7D1F33)
        // No hue check on a choice: a red barretina over a pink body is the person's call.
        for ((letter, hex) in palette) {
            val style = styleOf("llevant", "pso$letter")
            assertEquals(letter, style.barretina)
            assertEquals("pso$letter", style.encode())
            assertEquals(Color(hex), minairoLook(style, Color(0xFFEFA68F)).cap)
        }
        assertEquals("an unknown letter is automatic", "pso", windStyleOf("psox").encode())
        assertEquals(minairoLook(styleOf("llevant"), Color(0xFFA8CDE2)), minairoLook(styleOf("llevant", "psox"), Color(0xFFA8CDE2)))
        assertEquals(listOf("Automàtica", "Vermella", "Morada", "Verd fosc", "Mostassa", "Blau marí", "Granat"),
            (listOf("") + palette.map { it.first }).map { tr("ca", barretinaLabelKey(it)) })
        assertEquals(listOf("Automatic", "Red", "Purple", "Dark green", "Mustard", "Navy blue", "Garnet"),
            (listOf("") + palette.map { it.first }).map { tr("en", barretinaLabelKey(it)) })
    }

    /** Pixels of [b] in the band [from]..[to] of its height that pass [test]. */
    private fun count(b: Bitmap, from: Float, to: Float, test: (Int) -> Boolean) =
        ((b.height * from).toInt() until (b.height * to).toInt()).sumOf { y -> (0 until b.width).count { x -> test(b.getPixel(x, y)) } }

    private fun white(p: Int) = android.graphics.Color.red(p) > 215 && android.graphics.Color.green(p) > 210 && android.graphics.Color.blue(p) > 200

    // The eight winds of the web review sheet (120), to set side by side with it.
    private val rose = listOf(
        "tramuntana" to "#A8CDE2" to "pso", "xaloc" to "#EFA68F" to "eto", "llevant" to "#E8AEC2" to "pto", "mestral" to "#BFCFA4" to "esn",
        "gregal" to "#C1B4DE" to "mso", "ponent" to "#EACF87" to "mon", "migjorn" to "#9ED3C5" to "bss", "garbi" to "#F5B45D" to "pso",
    ).map { (ic, code) -> Vent(ic.first, ic.first.replaceFirstChar { it.uppercase() }, ic.second, "r", style = code, avatar = "minairo") }

    @Composable private fun sheet(bg: Color, tag: String) {
        Column(Modifier.testTag(tag).background(bg).padding(8.dp)) {
            // Four to a row at 120 dp, so the sheet fits the test screen.
            for (size in listOf(24, 48, 120)) for (row in rose.chunked(if (size > 100) 4 else 8)) Row(verticalAlignment = Alignment.CenterVertically) {
                for (w in row) Box(Modifier.size((size + 16).dp), contentAlignment = Alignment.Center) {
                    WindFace(size = size, accent = Color(w.argb), style = w.faceStyle)
                }
            }
        }
    }
}
