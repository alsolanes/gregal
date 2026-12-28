package xyz.solanes.gregal

import androidx.compose.animation.core.withInfiniteAnimationFrameNanos
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.LongState
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.MotionDurationScale
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay

/** The window recomposer observes Android's animation scale. Share its live value across the whole screen. */
@Composable
internal fun systemWindMotion(): Boolean {
    val scale = rememberCoroutineScope().coroutineContext[MotionDurationScale]
    if (scale != null) return scale.scaleFactor > 0f
    val resolver = androidx.compose.ui.platform.LocalContext.current.contentResolver
    return remember(resolver) {
        android.provider.Settings.Global.getFloat(resolver, android.provider.Settings.Global.ANIMATOR_DURATION_SCALE, 1f) > 0f
    }
}

/** Work in play time so a delayed draw skips missed frames and a change of speed keeps the same pose. */
internal class WindPace {
    var elapsed = 0L
        private set
    private var next = 0L

    fun advance(delta: Long, speedScale: Float, fps: Int): Boolean {
        if (speedScale <= 0f || delta <= 0) return false
        elapsed += (delta / speedScale.toDouble()).toLong()
        val period = 1_000_000_000L / fps
        if (next == 0L) next = period
        if (elapsed < next) return false
        next = (elapsed / period + 1) * period
        return true
    }

    // Request a vsync near the next boundary instead of running on every display refresh.
    fun waitMillis(scale: Float): Long =
        (((next - elapsed) * scale / 1_000_000L).toLong() - 4L).coerceIn(0L, 500L)
}

/** The visible lifetime of one face. Preserve its phase on resume, without replaying time spent off screen. */
internal suspend fun playWindFrames(
    lifecycle: Lifecycle, looping: Boolean, fps: () -> Int, draw: (Long) -> Boolean,
) {
    val scale = currentCoroutineContext()[MotionDurationScale]
    val pace = WindPace()
    var finished = false
    suspend fun tick() = if (looping) withInfiniteAnimationFrameNanos { it } else withFrameNanos { it }
    lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) {
        if (finished) return@repeatOnLifecycle
        var last = tick()
        while (true) {
            val speed = scale?.scaleFactor ?: 1f
            if (speed <= 0f) return@repeatOnLifecycle
            val now = tick()
            if (pace.advance(now - last, speed, fps()) && !draw(pace.elapsed)) {
                finished = true
                return@repeatOnLifecycle
            }
            last = now
            delay(pace.waitMillis(speed))
        }
    }
}

/** Read the clock only in drawing/layer blocks. Touch springs, fades and one-off gestures run at display rate. */
@Composable
internal fun windClock(motion: Boolean, mood: WindMood): LongState? {
    if (!motion) return null
    val clock = remember { mutableLongStateOf(0L) }
    val owner = LocalLifecycleOwner.current
    val fps = rememberUpdatedState(if (mood == WindMood.IDLE || mood == WindMood.WAITING) 15 else 30)
    LaunchedEffect(owner) {
        playWindFrames(owner.lifecycle, true, { fps.value }) {
            clock.longValue = it
            true
        }
    }
    return clock
}

internal fun LongState?.windSeconds(seed: Float): Float =
    if (this == null) 0f else ((longValue % 12_000_000_000L) / 1e9f + seed) % 12f
