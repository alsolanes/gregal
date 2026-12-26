package xyz.solanes.gregal

import android.graphics.BitmapFactory
import android.util.LruCache
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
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

// Hue and saturation of the fur in the original portraits and animation sheets.
private val fur = mapOf(
    "gregal" to (212f to .41f), "tramuntana" to (277f to .43f),
    "mestral" to (195f to .65f), "xaloc" to (52f to .93f),
    "ponent" to (148f to .45f), "marinada" to (181f to .65f),
    "migjorn" to (358f to .69f), "llevant" to (325f to .40f),
)

internal fun tintStudioPixels(pixels: IntArray, name: String, accent: Int) {
    val (hue, saturation) = fur.getValue(name)
    // Gregal's pale crown shifts from blue to violet in the rim light.
    val reach = if (name == "gregal") 54f else 30f
    val hsv = FloatArray(3)
    for (i in pixels.indices) {
        val p = pixels[i]
        if (p ushr 24 == 0) continue
        android.graphics.Color.colorToHSV(p, hsv)
        val delta = kotlin.math.abs(hsv[0] - hue)
        // Feather the edges of the fur without colouring the eyes or accessories.
        val weight = ((reach - minOf(delta, 360f - delta)) / 15f).coerceIn(0f, 1f) *
            ((hsv[1] - .07f) / .16f).coerceIn(0f, 1f)
        if (weight == 0f) continue
        val pigment = (hsv[1] / saturation).coerceAtMost(1f)
        fun channel(shift: Int): Int {
            val original = p ushr shift and 255
            val target = accent ushr shift and 255
            val tinted = hsv[2] * (255f - (255 - target) * pigment)
            return (original + weight * (tinted - original)).toInt() shl shift
        }
        pixels[i] = (p and 0xff000000.toInt()) or channel(16) or channel(8) or channel(0)
    }
}

private data class Artwork(val id: Int, val accent: Int)

private fun imageCache(mib: Int) = object : LruCache<Artwork, ImageBitmap>(mib * 1024 * 1024) {
    override fun sizeOf(key: Artwork, value: ImageBitmap) = value.width * value.height * 4
}

// Eight 256px portraits fit in 2 MiB. Keep them independent of the larger chat animations.
private val portraits = imageCache(2)
private val sheets = imageCache(6)

@Composable
internal fun StudioWind(style: WindStyle, size: Int, accent: Color, motion: Boolean, modifier: Modifier): Boolean {
    val name = style.character.ifBlank { style.windId }.trim().lowercase()
    val art = cast[name] ?: return false
    val resources = LocalContext.current.resources
    val animate = motion && size >= 64
    val id = if (animate) art.second else art.first
    val artwork = if (animate) sheets else portraits
    val variant = Artwork(id, accent.toArgb())
    val image by key(variant) {
        produceState(remember(variant) { artwork.get(variant) }) {
            if (value == null) value = withContext(Dispatchers.Default) {
                artwork.get(variant) ?: BitmapFactory.decodeResource(resources, id, BitmapFactory.Options().apply { inMutable = true })?.let { bitmap ->
                    val pixels = IntArray(bitmap.width * bitmap.height)
                    bitmap.getPixels(pixels, 0, bitmap.width, 0, 0, bitmap.width, bitmap.height)
                    tintStudioPixels(pixels, name, variant.accent)
                    bitmap.setPixels(pixels, 0, bitmap.width, 0, 0, bitmap.width, bitmap.height)
                    bitmap.asImageBitmap().also { artwork.put(variant, it) }
                }
            }
        }
    }
    // Keep the gesture clock independent of mood changes. Only redraw when
    // the actual cel changes, even while the parent layer is breathing.
    val frame = remember(id) { mutableIntStateOf(0) }
    if (animate && image != null) LaunchedEffect(id) {
        val random = kotlin.random.Random(name.hashCode())
        while (true) {
            kotlinx.coroutines.delay(random.nextLong(2700, 5600))
            val start = withFrameMillis { it }
            do {
                val elapsed = withFrameMillis { it } - start
                frame.intValue = studioGestureFrame(elapsed)
            } while (frame.intValue != 0)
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

// The closed eyelids are on cel 4. Ease into the gesture and settle
// slowly, with a brief closure instead of holding a long wink.
internal fun studioGestureFrame(ms: Long): Int = when {
    ms < 0 -> 0
    ms < 122 -> 1
    ms < 212 -> 2
    ms < 278 -> 3
    ms < 354 -> 4
    ms < 435 -> 5
    ms < 540 -> 6
    ms < 685 -> 7
    else -> 0
}
