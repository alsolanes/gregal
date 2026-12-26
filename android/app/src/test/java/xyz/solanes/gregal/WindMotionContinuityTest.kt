package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class WindMotionContinuityTest {
    @Test fun loopClosesForEveryMood() {
        for (mood in WindMood.entries) {
            val a = windPose(mood, 11.9999f)
            val b = windPose(mood, 0f)
            assertEquals(mood.name, a.x, b.x, .01f)
            assertEquals(mood.name, a.y, b.y, .01f)
            assertEquals(mood.name, a.tilt, b.tilt, .01f)
            assertEquals(mood.name, a.gx, b.gx, .01f)
            assertEquals(mood.name, a.gy, b.gy, .01f)
            assertEquals(mood.name, a.sx, b.sx, .001f)
            assertEquals(mood.name, a.sy, b.sy, .001f)
        }
    }

    @Test fun oneBlinkAndASoftLanding() {
        val frames = (-1L..720L).map(::studioGestureFrame)
        assertEquals((0..7).toList(), frames.distinct())
        assertEquals(76, frames.count { it == 4 })
        assertEquals(0, frames.last())
        for (i in 0..100) {
            val (y, xScale, yScale) = windDoneHop(i / 100f)
            assertTrue(y in -4.51f..0f)
            assertTrue(xScale in .95f..1.05f && yScale in .95f..1.05f)
        }
        assertEquals(windDoneHop(0f), windDoneHop(1f))
    }

    @Test fun speechHasPausesWithoutSnapping() {
        val samples = (0..720).map { windSpeech(it / 60f) }
        assertTrue(samples.all { it in 0f..1f })
        assertTrue(samples.count { it == 0f } > 100)
        assertTrue(samples.max() > .95f)
        assertTrue(samples.zipWithNext().all { (a, b) -> kotlin.math.abs(a - b) < .2f })
    }
}
