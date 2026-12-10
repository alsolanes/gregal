package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.Row
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** 114: les cares grans són els vents de plastilina (112), tenyits del color del vent; les petites, la cara de Canvas. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentClayTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val orange = Color(0xFFFF9F00)

    private fun show(motion: Boolean = false, dir: String = "characters", content: @androidx.compose.runtime.Composable () -> Unit) = ui.setContent {
        CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides motion, LocalWindClay provides dir) {
            MaterialTheme(colorScheme = LightPal.scheme()) { content() }
        }
    }

    private fun clay(sheet: String) = ui.onNode(SemanticsMatcher.expectValue(VentClayKey, sheet), useUnmergedTree = true)
    private fun anyClay() = ui.onAllNodes(SemanticsMatcher.keyIsDefined(VentClayKey), useUnmergedTree = true)
    private fun anyFace() = ui.onAllNodes(SemanticsMatcher.keyIsDefined(VentFaceKey), useUnmergedTree = true)
    // captureToImage waits for a redraw Robolectric does not give: the window is painted by hand and cut to the node.
    private fun pixels(tag: String): Bitmap {
        val r = ui.onNodeWithTag(tag, useUnmergedTree = true).fetchSemanticsNode().boundsInWindow
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        return Bitmap.createBitmap(bmp, r.left.toInt(), r.top.toInt(), r.width.toInt(), r.height.toInt())
    }

    @Test fun aMissingSheetFallsBackToTheCanvasFace() {
        show(dir = "no-such-folder") { VentFace(size = 96, accent = orange, clay = true) }
        anyFace().assertCountEquals(1)
        anyClay().assertCountEquals(0)
    }

    /** The same face with motion on and off, now and half a second later. */
    private fun frames(): Map<String, Bitmap> {
        ui.mainClock.autoAdvance = false
        show {
            Row {
                VentFace(size = 96, accent = orange, clay = true, modifier = Modifier.testTag("still"))
                CompositionLocalProvider(LocalWindMotion provides true) {
                    VentFace(size = 96, accent = orange, clay = true, modifier = Modifier.testTag("playing"))
                }
            }
        }
        ui.mainClock.advanceTimeByFrame()
        val now = mapOf("still" to pixels("still"), "playing" to pixels("playing"))
        ui.mainClock.advanceTimeBy(500)
        return now + mapOf("still later" to pixels("still"), "playing later" to pixels("playing"))
    }

    @Test fun motionOffShowsTheFirstFrame() {
        val f = frames()
        assertTrue("motion off does not move", f.getValue("still").sameAs(f.getValue("still later")))
        assertTrue("and it is the sheet's first frame", f.getValue("still").sameAs(f.getValue("playing")))
    }

    /** Average colour of the body: the opaque pixels of the face. */
    private fun body(accent: Color): FloatArray {
        show { VentFace(size = 96, accent = accent, clay = true, modifier = Modifier.testTag("f")) }
        val bmp = pixels("f")
        val sum = FloatArray(3)
        var n = 0
        for (y in 0 until bmp.height) for (x in 0 until bmp.width) {
            val p = bmp.getPixel(x, y)
            if (android.graphics.Color.alpha(p) < 250) continue
            sum[0] += android.graphics.Color.red(p).toFloat(); sum[1] += android.graphics.Color.green(p).toFloat(); sum[2] += android.graphics.Color.blue(p).toFloat()
            n++
        }
        assertTrue("the face has a body", n > 500)
        return FloatArray(3) { sum[it] / n }
    }

    /** Painted pixels around a 72 dp clay face, outside its own box: where only the 100 burst reaches. */
    private fun burst(motion: Boolean): Int {
        var mood by mutableStateOf(VentMood.WORKING)
        ui.mainClock.autoAdvance = false
        show(motion) {
            Box(Modifier.testTag("stage").background(Color.White).padding(48.dp)) { VentFace(size = 72, mood = mood, accent = orange, clay = true) }
        }
        ui.mainClock.advanceTimeBy(400)
        mood = VentMood.DONE
        androidx.compose.runtime.snapshots.Snapshot.sendApplyNotifications()
        ui.mainClock.advanceTimeBy(320)
        clay("pebble/done").assertExists()
        val bmp = pixels("stage")
        val px = ui.activity.resources.displayMetrics.density
        val inner = (46 * px).toInt()..(bmp.width - 46 * px).toInt()
        var painted = 0
        for (x in 0 until bmp.width) for (y in 0 until bmp.height) {
            if (x in inner && y in inner) continue
            if (bmp.getPixel(x, y) != android.graphics.Color.WHITE) painted++
        }
        return painted
    }
}
