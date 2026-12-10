package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performTextClearance
import androidx.compose.ui.test.performTextInput
import androidx.compose.ui.text.input.TextFieldValue
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import kotlin.math.abs
import kotlin.math.hypot
import kotlin.math.sin

/** Vida (VentLife.kt): parpelleigs desiguals, mirades a qualsevol banda, mirar el camp i parlar amb la veu. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentLifeTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    @After fun quiet() { windAttention.value = null }

    @Test fun blinksComeAtUnevenTimesSometimesTwiceAndTheSameForTheSameWind() {
        val b = windLifeBlinks(42)
        assertEquals(b, windLifeBlinks(42))
        assertNotEquals(b, windLifeBlinks(43))
        val gaps = b.zipWithNext { a, c -> c - a }
        assertTrue("a pause is 2.2–6.5 s or a double blink: $gaps", gaps.all { it == VentDoubleBlinkMs || it in 2200..6500 })
        assertTrue("not a metronome", gaps.filter { it != VentDoubleBlinkMs }.toSet().size > 3)
        // Over a few winds, some double blinks.
        assertTrue((1..10).any { s -> windLifeBlinks(s).zipWithNext { a, c -> c - a }.contains(VentDoubleBlinkMs) })
        val first = b.first()
        assertEquals(1f, windLidAt(first - 1, b))
        assertTrue("shut in the middle", windLidAt(first + 70, b) < .1f)
        assertEquals(1f, windLidAt(first + VentBlinkMs, b))
    }

    @Test fun aGlanceIsAQuickMoveAHoldAndBack() {
        val gs = windLifeGlances(7)
        assertEquals(gs, windLifeGlances(7))
        assertTrue("one glance every few seconds", gs.size in 5..14)
        assertTrue("in more than one direction", gs.map { it.dir }.toSet().size > 1)
        val g = gs.first()
        assertEquals(Offset.Zero, windLifeGazeAt(g.at - 1, gs))
        assertEquals(g.dir, windLifeGazeAt(g.at + VentSaccadeMs + g.hold / 2, gs))
        val mid = windLifeGazeAt(g.at + VentSaccadeMs / 2, gs)
        assertTrue("half way there", hypot(mid.x, mid.y) in .2f..(hypot(g.dir.x, g.dir.y) - .1f))
        assertEquals(Offset.Zero, windLifeGazeAt(g.at + 2 * VentSaccadeMs + g.hold, gs))
    }

    @Test fun theLookSheetFrameFollowsTheDirection() {
        assertNull(windLookFrameOf(Offset(.1f, .1f)))
        assertEquals(3, windLookFrameOf(Offset(-1f, 0f)))
        assertEquals(5, windLookFrameOf(Offset(1f, 0f)))
        assertEquals(1, windLookFrameOf(Offset(0f, -1f)))
        assertEquals(7, windLookFrameOf(windGazeToward(10f, 900f, 50f)))
        assertEquals(Offset.Zero, windGazeToward(10f, 10f, 50f))
    }

    @Test fun theClayIdleBlinksAndGlancesOnlyWhenItWantsAndBreathesOn() {
        val seed = 1234
        val turns = (0 until 60).map { windIdleCycle(seed, it) }
        assertTrue("some turns blink, some do not", turns.any { it.first } && turns.any { !it.first })
        assertTrue("it glances aside now and then", turns.any { it.second })
        assertTrue("never two glances in a row", turns.zipWithNext().none { (a, b) -> a.second && b.second })
        val breath = { i: Int -> sin(2 * Math.PI * i / 24).toFloat() }
        for (n in 0 until 24 * 60) {
            val (blink, glance) = windIdleCycle(seed, n / 24)
            val f = windIdleFrame(n, seed)
            if (!blink) assertTrue("no blink in turn ${n / 24}", f !in windIdleBlinkFrames)
            if (!glance) assertTrue("no glance in turn ${n / 24}", f !in windIdleGlanceFrames)
            assertTrue("the breath goes on at frame $n", abs(breath(f) - breath(n % 24)) < .15f)
        }
        assertEquals("another sheet plays as it is", 5, windIdleFrame(21, seed, frames = 16))
    }

    @Test fun theMouthMovesWithTheWordsAndRestsBetweenThem() {
        assertEquals(0f, windMouthOpen(false, 50, 0))
        assertTrue(windMouthOpen(true, 90, 0) > .5f)
        assertEquals(0f, windMouthOpen(true, 400, 0))
        // An engine that announces no words: it talks on at its own pace.
        val pace = (0 until 1000 step 20).map { windMouthOpen(true, null, it.toLong()) }
        assertTrue(pace.max() > .6f && pace.min() < .3f)
    }

    @Test fun readingAloudTheChatWindTalksUnlessItIsBusy() {
        assertEquals(VentMood.TALKING, windSpeakingMood(VentMood.IDLE, true))
        assertEquals(VentMood.TALKING, windSpeakingMood(VentMood.DONE, true))
        assertEquals(VentMood.WORKING, windSpeakingMood(VentMood.WORKING, true))
        assertEquals(VentMood.WAITING, windSpeakingMood(VentMood.WAITING, true))
        assertEquals(VentMood.IDLE, windSpeakingMood(VentMood.IDLE, false))
    }

    private fun show(content: @androidx.compose.runtime.Composable () -> Unit) = ui.setContent {
        CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides true) {
            MaterialTheme(colorScheme = LightPal.scheme()) { content() }
        }
    }

    private fun clayEnding(tail: String) = ui.onAllNodes(SemanticsMatcher("clay sheet ends with $tail") {
        it.config.getOrElseNullable(VentClayKey) { null }?.endsWith(tail) == true
    }, useUnmergedTree = true)

    @Test fun aLargeClayWindLooksAtTheComposerWhileYouType() {
        show { VentFace(size = 96, accent = Color(0xFFFF9F00), clay = true) }
        ui.waitForIdle()
        clayEnding("/idle").assertCountEquals(1)
        ui.runOnIdle { windAttention.value = Offset(200f, 3000f) }
        ui.waitForIdle()
        clayEnding("look/7").assertCountEquals(1)
        ui.runOnIdle { windAttention.value = null }
        ui.waitForIdle()
        clayEnding("/idle").assertCountEquals(1)
    }

    @Test fun theComposerSaysWhereItIsWhileYouTypeAndStopsWhenYouStop() {
        show {
            var field by androidx.compose.runtime.remember { mutableStateOf(TextFieldValue("")) }
            VentsComposer("ca", field, { field = it }, "Escriu…", canSend = true) {}
        }
        ui.onNodeWithTag("vents-composer-field", useUnmergedTree = true).performClick()
        ui.waitForIdle()
        assertNull("an empty field is not looked at", windAttention.value)
        ui.onNodeWithTag("vents-composer-field", useUnmergedTree = true).performTextInput("Hola")
        ui.waitForIdle()
        assertNotNull(windAttention.value)
        ui.mainClock.advanceTimeBy(VentAttentionMs + 200)
        ui.waitForIdle()
        assertNull("it looks back up a while after the last key", windAttention.value)
        ui.onNodeWithTag("vents-composer-field", useUnmergedTree = true).performTextClearance()
        ui.waitForIdle()
        assertNull(windAttention.value)
    }
}
