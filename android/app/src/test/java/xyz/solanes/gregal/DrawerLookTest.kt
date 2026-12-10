package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * El calaix al mòbil (360 dp), en clar i en fosc, amb el servidor silent (les
 * converses i els vents arriben buits i es veu l'os: les seccions i les eines).
 * Captures a `build/drawer/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class DrawerLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val app get() = ApplicationProvider.getApplicationContext<Application>()

    private fun vm(): GregalViewModel = GregalViewModel(app).also {
        it.attachPrefs(Prefs(app))
        it.setIdioma("ca")
        it.setConn(Conn("127.0.0.1", "9", "", local = true))
    }

    private fun shot(pal: GregalPalette, name: String, screen: Screen = Screen.Company) {
        val vm = vm()
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    val s by vm.screen.collectAsState()
                    // El calaix no pinta el fons (el full que l'obre, sí): aquí, la pàgina.
                    androidx.compose.foundation.layout.Box(androidx.compose.ui.Modifier.fillMaxSize().background(Pagina)) {
                        GregalDrawerContent(vm, "ca", s, true, "", "gregal-ui", "millora-ui-android",
                            nav = { vm.go(it) }, close = {})
                    }
                }
            }
        }
        ui.runOnIdle { vm.go(screen) }
        ui.mainClock.advanceTimeBy(300)
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/drawer/$name.png").also { it.parentFile?.mkdirs() }.outputStream()
            .use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun clar() = shot(LightPal, "clar")

    @Test fun fosc() = shot(DarkPal, "fosc")

    @Test fun ambCodiObert() = shot(LightPal, "codi-obert", Screen.Sessions)
}
