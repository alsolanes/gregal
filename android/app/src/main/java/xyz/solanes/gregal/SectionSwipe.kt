package xyz.solanes.gregal

import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.unit.dp
import kotlin.math.abs

internal fun Modifier.sectionNavigation(selected: String, enabled: Boolean, select: (String) -> Unit): Modifier {
    if (!enabled) return this
    val index = NavDest.phone.indexOf(selected)
    if (index < 0) return this
    return swipeSections { direction -> NavDest.phone.getOrNull(index - direction)?.let(select) }
}

// Children get first refusal (horizontal lists, selection, zoom). Commit on
// release, once, and never turn a vertical scroll into navigation.
internal fun Modifier.swipeSections(rightOnly: Boolean = false, onSwipe: (Int) -> Unit): Modifier =
    pointerInput(rightOnly, onSwipe) {
        awaitEachGesture {
            val down = awaitFirstDown(requireUnconsumed = false)
            var horizontal = false
            while (true) {
                val change = awaitPointerEvent().changes.singleOrNull() ?: return@awaitEachGesture
                if (change.id != down.id || change.isConsumed) return@awaitEachGesture
                val delta = change.position - down.position
                if (!horizontal && delta.getDistance() > viewConfiguration.touchSlop) {
                    if (abs(delta.x) <= abs(delta.y) * 1.5f || (rightOnly && delta.x < 0)) return@awaitEachGesture
                    horizontal = true
                }
                if (horizontal) change.consume()
                if (!change.pressed) {
                    if (horizontal && abs(delta.x) >= 56.dp.toPx() && abs(delta.x) > abs(delta.y) * 1.5f &&
                        (!rightOnly || delta.x > 0)) onSwipe(if (delta.x < 0) -1 else 1)
                    break
                }
            }
        }
    }
