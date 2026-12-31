package xyz.solanes.gregal

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** Els fitxers que ha canviat un torn: una targeta a la vista, una fila per fitxer i el seu diff. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class CodiChangesTest {
    @get:Rule val ui = createComposeRule()

    @Test fun openPreviewSurvivesCompletionAndCanMoveToTheOtherViewport() {
        fun jpeg(width: Int, height: Int): String {
            val bitmap = android.graphics.Bitmap.createBitmap(width, height, android.graphics.Bitmap.Config.ARGB_8888)
            val bytes = java.io.ByteArrayOutputStream()
            bitmap.compress(android.graphics.Bitmap.CompressFormat.JPEG, 85, bytes)
            bitmap.recycle()
            return "data:image/jpeg;base64," + android.util.Base64.encodeToString(bytes.toByteArray(), android.util.Base64.NO_WRAP)
        }
        val work = androidx.compose.runtime.mutableStateOf(WorkGroup(started = System.currentTimeMillis())
            .withPreview("page", jpeg(16, 9), jpeg(9, 16)))
        ui.setContent { CodiTheme(CodiFosc) { CodiWorkGroup(work.value, null, "", "ca") } }
        ui.onNodeWithTag("code-preview-0").performClick()
        ui.onNodeWithText("1 / 2").assertIsDisplayed()
        val latest = jpeg(17, 16)
        ui.runOnIdle { work.value = work.value.withPreview("browser", latest) }
        ui.onNodeWithText("1 / 3").assertIsDisplayed()
        ui.runOnIdle { work.value = work.value.copy(ended = System.currentTimeMillis()) }
        ui.onNodeWithContentDescription("Següent").performClick()
        ui.onNodeWithText("2 / 3").assertIsDisplayed()
        ui.onNodeWithContentDescription("Següent").performClick()
        ui.onNodeWithText("3 / 3").assertIsDisplayed()
        val art = jpeg(17, 17)
        ui.runOnIdle { work.value = work.value.withPreview("art", art, asset = "habitació.png") }
        ui.onNodeWithContentDescription("Següent").performClick()
        ui.onNodeWithText("4 / 4").assertIsDisplayed()
        ui.onNodeWithText("habitació.png · Generada en local").assertIsDisplayed()
        ui.onNodeWithContentDescription("Tanca").performClick()
        ui.onNodeWithTag("work-summary").assertIsDisplayed()
    }

    @Test fun oneActivityAndOneDisclosureEvenWithMultipleReasoningFragments() {
        val now = System.currentTimeMillis()
        val steps = listOf(
            WorkStep("a", StepKind.Think, "", detail = "Fragment A"),
            WorkStep("b", StepKind.Think, "", detail = "Fragment B"),
        )
        ui.setContent { CodiTheme(CodiFosc) {
            CodiWorkGroup(WorkGroup(steps, started = now), Activity("think", "Pensant", now, "Fragment B"), "", "ca")
        } }
        ui.onNodeWithTag("work-live").assertExists()
        ui.onNodeWithTag("work-thinking").assertExists()
        ui.onNodeWithText("Raonament del model", useUnmergedTree = true).assertExists()
        ui.onNodeWithText("Fragment B", substring = true, useUnmergedTree = true).assertDoesNotExist()
        ui.onNodeWithTag("work-thinking").performClick()
        ui.onNodeWithText("Fragment A\n\nFragment B", useUnmergedTree = true).assertExists()
    }

    private fun step(id: String, tool: String, target: String, out: String, args: String = "", state: StepState = StepState.Ok) =
        WorkStep(id, StepKind.Tool, tool, target, "", out, state, tool, null, args)

    private fun diff(vararg rows: String) = "edit aplicat\n```diff\n" + rows.joinToString("\n") + "\n```"

    private val steps = listOf(
        step("1", "edit", "src/calc.py", diff(" 3|x", "+4|def moda(l):", "+5|    return l[0]")),
        step("2", "bash", "python calc.py", "5\n20"),
        step("3", "patch", "src/calc.py", diff("-9|    print(1)", "+9|    print(moda([1]))")),
        step("4", "write", "test_calc.py", "escrit test_calc.py", """{"path":"test_calc.py","content":"import unittest\n\nclass T(unittest.TestCase):\n    pass\n"}"""),
        step("5", "edit", "README.md", "ERROR: old_string not found", state = StepState.Failed),
    )

    @Test fun oneRowPerFileWithTheEditsAddedUp() {
        val c = fileChanges(steps)
        assertEquals(listOf("src/calc.py", "test_calc.py"), c.map { it.path })
        assertEquals(3, c[0].added)
        assertEquals(1, c[0].removed)
        // Dues edicions del mateix fitxer, separades per un salt.
        assertTrue(c[0].lines.any { it.kind == '…' })
        // Un fitxer nou: tot el contingut, com a afegit.
        assertEquals(4, c[1].added)
        assertEquals(DiffLine('+', 1, "import unittest"), c[1].lines[0])
    }

    @Test fun appendingToAFileIsNotANewFile() {
        val w = step("1", "write", "a.txt", "ok", """{"path":"a.txt","content":"més","append":true}""")
        assertTrue(fileChanges(listOf(w)).isEmpty())
    }

    @Test fun theCardIsVisibleAndAFileOpensItsDiff() {
        ui.setContent { CodiTheme(CodiFosc) { CodiWorkGroup(WorkGroup(steps, started = 1L, ended = 9_000L), null, "", "ca") } }
        ui.onNodeWithText("2 fitxers canviats").assertIsDisplayed()
        ui.onNodeWithText("+7 −1").assertIsDisplayed()
        ui.onNodeWithTag("tool-diff").assertDoesNotExist()
        ui.onNodeWithText("+3 −1").performClick()
        ui.onNodeWithTag("tool-diff").assertIsDisplayed()
        ui.onNodeWithText("    return l[0]").assertIsDisplayed()
    }

    @Test fun eachToolHasItsIcon() {
        assertEquals(toolIcon("bash"), toolIcon("shell"))
        assertTrue(toolIcon("bash") != toolIcon("edit"))
        assertTrue(toolIcon("read") != toolIcon("grep"))
    }
}
