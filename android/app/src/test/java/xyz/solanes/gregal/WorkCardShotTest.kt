package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.unit.dp
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/** Captures de la targeta de feina per a la revisió visual (només amb GREGAL_SHOTS). */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WorkCardShotTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val now = System.currentTimeMillis()
    private val steps = listOf(
        WorkStep("1", StepKind.Note, "Primer miro com està muntada la capçalera i on es repeteixen els botons."),
        WorkStep("3", StepKind.Tool, "Llegeix", "internal/web/index.html", tool = "read"),
        WorkStep("4", StepKind.Tool, "Cerca", "topDocsBtn|docsHomeBtn", tool = "grep"),
        WorkStep("5", StepKind.Tool, "Edita", "internal/web/index.html", "+0 −3", tool = "edit"),
        WorkStep("6", StepKind.Tool, "Executa", "go test ./internal/web -run TestShell", tool = "bash", state = StepState.Running),
    )

    private fun shot(name: String, running: Boolean) {
        val dir = System.getenv("GREGAL_SHOTS") ?: return
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    Box(Modifier.background(Pagina).fillMaxWidth().padding(12.dp).testTag("shot")) {
                        Column {
                            val todos = parseTodos(if (running) "✓ Llegir la capçalera\n✓ Treure els botons duplicats\n◌ Passar els tests\n☐ Unificar les icones"
                                else "✓ Llegir la capçalera\n✓ Treure els botons duplicats\n✓ Passar els tests\n✓ Unificar les icones")
                            val w = WorkGroup(steps = if (running) steps else steps.map { it.copy(state = StepState.Ok) },
                                started = now - 42_000, ended = if (running) 0L else now, todos = todos)
                            WorkGroupCard(w, if (running) Activity("tool:0", "Executa go test ./internal/web", now - 3000) else null, "", "ca")
                        }
                    }
                }
            }
        }
        ui.waitForIdle()
        val r = ui.onNodeWithTag("shot", useUnmergedTree = true).fetchSemanticsNode().boundsInWindow
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        val cut = Bitmap.createBitmap(bmp, r.left.toInt(), r.top.toInt(), r.width.toInt(), r.height.toInt())
        File(dir).mkdirs()
        File(dir, "$name.png").outputStream().use { cut.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun running() = shot("android-work-running", true)
    @Test fun done() = shot("android-work-done", false)
}
