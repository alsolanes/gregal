package xyz.solanes.gregal

import android.graphics.BitmapFactory
import android.util.LruCache
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext

private val cast = mapOf(
    "gregal" to (R.drawable.plush_gregal to R.drawable.plush_gregal_motion),
    "tramuntana" to (R.drawable.plush_tramuntana to R.drawable.plush_tramuntana_motion),
    "mestral" to (R.drawable.plush_mestral to R.drawable.plush_mestral_motion),
    "xaloc" to (R.drawable.plush_xaloc to R.drawable.plush_xaloc_motion),
    "ponent" to (R.drawable.plush_ponent to R.drawable.plush_ponent_motion),
    "marinada" to (R.drawable.plush_marinada to R.drawable.plush_marinada_motion),
    "migjorn" to (R.drawable.plush_migjorn to R.drawable.plush_migjorn_motion),
    "llevant" to (R.drawable.plush_llevant to R.drawable.plush_llevant_motion),
)

internal fun studioCharacter(name: String) = name.trim().lowercase().takeIf { it in cast }.orEmpty()

private fun imageCache(mib: Int) = object : LruCache<Int, ImageBitmap>(mib * 1024 * 1024) {
    override fun sizeOf(key: Int, value: ImageBitmap) = value.width * value.height * 4
}

// Eight 256px portraits fit in 2 MiB. Keep them independent of the larger chat animations.
private val portraits = imageCache(2)
private val sheets = imageCache(6)

@Composable
internal fun StudioWind(style: WindStyle, size: Int, mood: WindMood, motion: Boolean, modifier: Modifier): Boolean {
    val name = style.character.ifBlank { style.windId }.trim().lowercase()
    val art = cast[name] ?: return false
    val resources = LocalContext.current.resources
    val animate = motion && size >= 64 && mood != WindMood.FAILED
    val id = if (animate) art.second else art.first
    val artwork = if (animate) sheets else portraits
    val image by key(id) {
        produceState(remember(id) { artwork.get(id) }) {
            if (value == null) value = withContext(Dispatchers.Default) {
                artwork.get(id) ?: BitmapFactory.decodeResource(resources, id)?.asImageBitmap()?.also { artwork.put(id, it) }
            }
        }
    }
    val frame = remember(id, mood) { mutableIntStateOf(0) }
    if (animate && image != null) LaunchedEffect(id, mood) {
        val idle = mood == WindMood.IDLE || mood == WindMood.WAITING
        while (true) {
            if (idle) delay(2400L + (name.hashCode() and 1023))
            for (i in 1..8) {
                frame.intValue = i % 8
                delay(if (i == 4) 90L else if (idle) 150L else 108L)
            }
            if (mood == WindMood.DONE || mood == WindMood.HAPPY) break
        }
    }
    Canvas(modifier.size(size.dp)) {
        image?.let { sheet ->
            val edge = sheet.width / if (animate) 4 else 1
            val i = frame.intValue
            drawImage(sheet, srcOffset = IntOffset(i % 4 * edge, i / 4 * edge),
                srcSize = IntSize(edge, edge), dstSize = IntSize(this.size.width.toInt(), this.size.height.toInt()))
        }
    }
    return true
}
