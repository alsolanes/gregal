package xyz.solanes.gregal

import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LongState
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.LifecycleRegistry
import androidx.lifecycle.compose.LocalLifecycleOwner
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.LooperMode

class WindPaceTest {
    @Test fun noDriftOrCatchUpDrawsOnFastAndSlowDisplays() {
        for (hz in listOf(60, 90, 120, 144)) for (fps in listOf(12, 15, 30)) {
            val clock = WindPace()
            var draws = 0
            var wakes = 0
            var last = 0L
            var due = 0L
            for (i in 1..hz * 10) {
                val now = i * 1_000_000_000L / hz
                if (now < due) continue
                if (clock.advance(now - last, 1f, fps)) draws++
                wakes++
                last = now
                due = now + clock.waitMillis(1f) * 1_000_000L
            }
            assertTrue("$hz Hz at $fps fps drew $draws", draws in fps * 10 - 1..fps * 10)
            assertTrue("$hz Hz at $fps fps woke $wakes times", wakes <= 2 * fps * 10 + 1)
            assertTrue(clock.advance(7_500_000_000L, 1f, fps))
            assertFalse(clock.advance(1L, 1f, fps))
        }
    }

    @Test fun aSpeedChangeOrPauseDoesNotStartTheFigureOver() {
        val clock = WindPace()
        assertTrue(clock.advance(500_000_000, 1f, 15))
        assertFalse(clock.advance(1_500_000_000, 0f, 15))
        assertEquals(500_000_000L, clock.elapsed)
        assertTrue(clock.advance(500_000_000, 2f, 30))
        assertEquals(750_000_000L, clock.elapsed)
        assertTrue(clock.advance(500_000_000, .5f, 30))
        assertEquals(1_750_000_000L, clock.elapsed)
    }
}

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
@LooperMode(LooperMode.Mode.PAUSED)
class WindClockTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    @Test fun pausesWhileStoppedKeepsPhaseOnResumeAndReleasesClockWhenDisabled() {
        ui.mainClock.autoAdvance = false
        val owner = object : LifecycleOwner {
            override val lifecycle = LifecycleRegistry(this)
        }
        val enable = mutableStateOf(true)
        val mood = mutableStateOf(WindMood.IDLE)
        var clock: LongState? = null
        ui.runOnUiThread { owner.lifecycle.currentState = Lifecycle.State.STARTED }
        ui.setContent {
            CompositionLocalProvider(LocalLifecycleOwner provides owner) {
                clock = windClock(enable.value, mood.value)
            }
        }
        ui.mainClock.advanceTimeBy(1100)
        val play = requireNotNull(clock)
        val at = play.longValue
        assertTrue("play time $at", at in 800_000_000L..1_150_000_000L)
        ui.runOnUiThread { owner.lifecycle.currentState = Lifecycle.State.CREATED }
        ui.mainClock.advanceTimeBy(2500)
        assertEquals(at, play.longValue)
        ui.runOnUiThread {
            mood.value = WindMood.WORKING
            owner.lifecycle.currentState = Lifecycle.State.STARTED
        }
        ui.mainClock.advanceTimeBy(500)
        assertSame(play, clock)
        assertTrue("resumed ${play.longValue} at $at", play.longValue - at in 300_000_000L..550_000_000L)
        ui.runOnUiThread { enable.value = false }
        ui.mainClock.advanceTimeBy(100)
        assertNull(clock)
        val stopped = play.longValue
        ui.mainClock.advanceTimeBy(200)
        assertEquals(stopped, play.longValue)
        ui.runOnUiThread { owner.lifecycle.currentState = Lifecycle.State.DESTROYED }
    }
}
