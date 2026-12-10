package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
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
 * Les crides d'eines d'un torn, com es veuen al xat: una fila plana per crida
 * (icona, verb, destí i estat), la narració a sobre i la que falla en vermell.
 * Captures a `build/tools/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ToolRowLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val steps = listOf(
        WorkStep("1", StepKind.Tool, "Llegeix", tool = "read", args = """{"path":"internal/agent/loop.go"}"""),
        WorkStep("2", StepKind.Tool, "Llegeix", tool = "read", args = """{"path":"internal/agent/loop_errors.go"}"""),
        WorkStep("3", StepKind.Tool, "Cerca", tool = "grep", args = """{"pattern":"RunCalls","dir":"internal/agent"}""",
            state = StepState.Running),
        WorkStep("4", StepKind.Tool, "Edita", tool = "edit", args = """{"path":"internal/agent/loop.go","old_string":"a","new_string":"b\nc"}"""),
        WorkStep("5", StepKind.Tool, "Executa", tool = "bash", args = """{"command":"go test ./internal/agent"}"""),
        WorkStep("6", StepKind.Tool, "Executa", tool = "bash", args = """{"command":"npm test"}""",
            detail = "ERROR: exit status 1", state = StepState.Failed),
    )

    private fun shot(name: String, pal: GregalPalette) {
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Column(Modifier.fillMaxSize().background(Pagina).padding(12.dp)) {
                        WorkGroupCard(
                            WorkGroup(steps = steps, started = System.currentTimeMillis() - 9_000, ended = 0L),
                            activity = null, statusLine = "", lang = "ca",
                        )
                    }
                }
            }
        }
        ui.mainClock.advanceTimeBy(400)
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/tools/$name.png").also { it.parentFile?.mkdirs() }.outputStream()
            .use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun clar() = shot("clar", LightPal)

    @Test fun fosc() = shot("fosc", DarkPal)
}
