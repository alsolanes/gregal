package xyz.solanes.gregal

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.layout
import androidx.compose.ui.platform.LocalDensity

// Keep the maximum inside the measurement pass. Writing Compose state from
// onSizeChanged previously scheduled another composition for every new line.
@Composable
internal fun Modifier.liveRowHeight(message: GregalViewModel.PetMsg): Modifier {
    if (!message.streaming) return this
    val floor = remember(message.id, message.ts, LocalDensity.current) { LiveRowFloor() }
    return layout { measurable, constraints ->
        val child = measurable.measure(constraints)
        if (floor.width != constraints.maxWidth) {
            floor.width = constraints.maxWidth
            floor.height = 0
        }
        floor.height = maxOf(floor.height, child.height).coerceAtMost(constraints.maxHeight)
        layout(child.width, floor.height) { child.placeRelative(0, 0) }
    }
}

private class LiveRowFloor {
    var width = -1
    var height = 0
}
