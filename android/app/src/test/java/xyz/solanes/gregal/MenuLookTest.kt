package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.unit.dp
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * Els menús com es llegeixen al mòbil (360 dp): el «…» d'un xat amb totes les
 * accions, en clar i en fosc. El desplegable viu en una finestra a part que
 * Robolectric no pinta, així que es retraten les mateixes files dins d'una
 * targeta amb la mida i la forma d'un menú. Captures a `build/menus/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class MenuLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private fun shot(name: String, pal: GregalPalette, content: @Composable () -> Unit) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Box(Modifier.fillMaxSize().background(Pagina), contentAlignment = Alignment.Center) {
                        Surface(shape = RoundedCornerShape(12.dp), color = SuperficieAlta,
                            shadowElevation = 6.dp, modifier = Modifier.width(280.dp).padding(8.dp)) {
                            Column { content() }
                        }
                    }
                }
            }
        }
        ui.mainClock.advanceTimeBy(300)
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/menus/$name.png").also { it.parentFile?.mkdirs() }.outputStream()
            .use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    private fun chat(clar: Boolean) = shot(if (clar) "xat-clar" else "xat-fosc", if (clar) LightPal else DarkPal) {
        ChatActionsItems("ca", {}, onProfile = {}, onSessions = {}, onWiki = {}, onComputer = {},
            onWallpaper = {}, autonomous = true, onAutonomy = {}, access = "edits", onPerm = {},
            onTransfer = {})
    }

    @Test fun xatEnClar() = chat(true)

    @Test fun xatEnFosc() = chat(false)

    @Test fun xatSenseProjecte() = shot("xat-minim", LightPal) {
        // Sense wiki ni ordinador: només el que hi ha, sense forats ni ratlles soles.
        ChatActionsItems("ca", {}, onProfile = {}, onSessions = {}, onWallpaper = {}, access = "ask", onPerm = {})
    }
}
