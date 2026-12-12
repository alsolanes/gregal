package xyz.solanes.gregal

import android.content.res.AssetManager
import android.graphics.BitmapFactory
import android.graphics.PorterDuff
import android.graphics.PorterDuffColorFilter
import android.graphics.PorterDuffXfermode
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.StartOffset
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.State
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.positionInRoot
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp

/**
 * Llegendes (folk): each wind is one of three felt characters rendered by
 * tools/characters/felt.py and copied into the APK assets (characters/folk/).
 * Three layers: the body without eyes, a mask where the wind's colour is
 * multiplied (the minairó's body, the dona d'aigua's hair, the tió's blanket),
 * and the eyes alone, which blink and now and then glance. As on the web
 * (winds.js folk()), the same wind is always the same character.
 */
internal val folkCast = listOf("minairo", "dona", "tio")

/** winds.js idHash(w) % 3: the unsigned 32-bit h * 31 + c over the id, which is String.hashCode's bits. */
internal fun folkCharacter(windId: String): String =
    folkCast[(Integer.toUnsignedLong(windId.hashCode()) % folkCast.size).toInt()]

/** Where each character's eyes sit, as a fraction of the square (the blink squeezes towards it). */
private val folkEyeY = mapOf("minairo" to .643f, "dona" to .576f, "tio" to .625f)

/** And across: the tió's face is turned, its eyes right of the middle (the mouth goes under them). */
private val folkEyeX = mapOf("minairo" to .472f, "dona" to .466f, "tio" to .575f)

private object FolkAssets {
    private val raw = HashMap<String, ImageBitmap?>()

    // A tinted body is 256 KB at 256 px: plenty of winds fit.
    private val tinted = object : android.util.LruCache<Pair<String, Int>, ImageBitmap>(16 shl 20) {
        override fun sizeOf(key: Pair<String, Int>, value: ImageBitmap) = 4 * value.width * value.height
    }

    fun image(assets: AssetManager, file: String): ImageBitmap? = raw.getOrPut(file) {
        try {
            assets.open("characters/folk/$file").use { BitmapFactory.decodeStream(it) }?.asImageBitmap()
        } catch (e: java.io.IOException) {
            android.util.Log.w("FolkFace", "missing characters/folk/$file: ${e.message}")
            null
        }
    }

    /** The body with the wind's colour multiplied over its mask, once per character and colour. */
    fun body(assets: AssetManager, who: String, accent: Color): ImageBitmap? {
        val key = who to accent.toArgb()
        tinted.get(key)?.let { return it }
        val body = image(assets, "$who.webp")?.asAndroidBitmap() ?: return null
        val mask = image(assets, "$who.mask.webp")?.asAndroidBitmap() ?: return null
        // Multiply by hand, like the web's mix-blend-mode: body × colour where the
        // mask is, the body as it is elsewhere, and the body's own alpha everywhere.
        // (PorterDuff MULTIPLY multiplies alpha too and wiped the barretina.)
        val w = body.width
        val h = body.height
        val px = IntArray(w * h)
        body.getPixels(px, 0, w, 0, 0, w, h)
        val m = android.graphics.Bitmap.createScaledBitmap(mask, w, h, true)
        val mp = IntArray(w * h)
        m.getPixels(mp, 0, w, 0, 0, w, h)
        val argb = accent.toArgb()
        val tr = (argb shr 16) and 0xff
        val tg = (argb shr 8) and 0xff
        val tb = argb and 0xff
        for (i in px.indices) {
            val k = (mp[i] ushr 24) and 0xff
            if (k == 0) continue
            val c = px[i]
            val r = (c shr 16) and 0xff
            val g = (c shr 8) and 0xff
            val b = c and 0xff
            val nr = r + ((r * tr / 255 - r) * k) / 255
            val ng = g + ((g * tg / 255 - g) * k) / 255
            val nb = b + ((b * tb / 255 - b) * k) / 255
            px[i] = (c and 0xff000000.toInt()) or (nr shl 16) or (ng shl 8) or nb
        }
        val out = android.graphics.Bitmap.createBitmap(px, w, h, android.graphics.Bitmap.Config.ARGB_8888)
        return out.asImageBitmap().also { tinted.put(key, it) }
    }
}

/** The felt of the eyes, for the mouth that shows while it reads aloud. */
private val FolkInk = Color(0xFF3B3A3D)

/**
 * A felt face, or false when the character's files are not in the APK (the caller draws Cares).
 * Vida (WindLife.kt): it blinks at uneven times, now and then twice; glances
 * any way with a quick move of the eyes and a lean of the head; a large one
 * looks at the finger and at the composer while you type; reading a reply
 * aloud it opens a felt mouth with the words. Time is read only while
 * drawing: nothing recomposes frame by frame.
 */
@Composable
internal fun FolkFace(size: Int, mood: WindMood, accent: Color, windId: String, motion: Boolean, modifier: Modifier, character: String? = null): Boolean {
    val assets = LocalContext.current.assets
    val who = remember(windId, character) { character?.takeIf { it in folkCast } ?: folkCharacter(windId) }
    val body = remember(who, accent) { FolkAssets.body(assets, who, accent) } ?: return false
    val eyes = remember(who) { FolkAssets.image(assets, "$who.eyes.webp") } ?: return false
    // Each wind on its own phase, its own blinks and its own glances.
    val seed = remember(windId) { windId.hashCode() }
    val phase = remember(windId) { (Integer.toUnsignedLong(windId.hashCode()) % 6400).toInt() }
    val blinks = remember(seed) { windLifeBlinks(seed) }
    val glances = remember(seed) { windLifeGlances(seed) }
    // The whole figure moves too (as on the web, winds.css wf-folk-*): it breathes
    // when idle, sways when thinking, bobs when working and hops when done.
    val period = when (mood) {
        WindMood.THINKING, WindMood.SEARCHING, WindMood.READING, WindMood.DISCUSSING -> 2600
        WindMood.WORKING, WindMood.WRITING -> 900
            WindMood.DONE, WindMood.HAPPY, WindMood.NEWS -> 1800
        else -> 4200
    }
    val life: State<Float>?
    val figure: State<Float>?
    if (motion) {
        val loop = rememberInfiniteTransition(label = "folk")
        life = loop.animateFloat(0f, WindLifeLoopMs.toFloat(), infiniteRepeatable(tween(WindLifeLoopMs, easing = LinearEasing),
            RepeatMode.Restart, StartOffset(phase * 9)), label = "life")
        figure = loop.animateFloat(0f, 1f, infiniteRepeatable(tween(period, easing = LinearEasing),
            RepeatMode.Restart, StartOffset(phase % period)), label = "figure-$period")
    } else {
        life = null
        figure = null
    }
    // A large face (the chat's, a profile) watches: the finger while it is down, the composer while you type.
    val target = if (motion && size >= 64) windTouch.value ?: windAttention.value else null
    val centre = remember { object { var at = Offset.Zero } }
    val near = size * LocalDensity.current.density / 4
    val talking = motion && mood == WindMood.TALKING
    val wordAt = if (talking) VentsSpeaker.wordAt.collectAsState().value else null
    val speaking = if (talking) VentsSpeaker.speaking.collectAsState().value != null else false
    Canvas(modifier.size(size.dp).onGloballyPositioned { centre.at = it.positionInRoot() + Offset(it.size.width / 2f, it.size.height / 2f) }) {
        val px = this.size.width.toInt()
        val whole = IntSize(px, px)
        val ms = life?.value?.toInt() ?: 0
        val blink = if (life != null) windLidAt(ms, blinks) else 1f
        val gaze = target?.let { windGazeToward(it.x - centre.at.x, it.y - centre.at.y, near) }
            ?: if (life != null) windLifeGazeAt(ms, glances) else Offset.Zero
        val wave = kotlin.math.sin((figure?.value ?: 0f) * 2 * Math.PI).toFloat()
        val now = android.os.SystemClock.uptimeMillis()
        // Talking to a reply read aloud it opens with each word; shown as a talker (games) without a voice, it chats on its own.
        val open = if (talking) windMouthOpen(true, if (speaking) wordAt?.let { now - it } else null, now) else 0f
        val foot = Offset(px / 2f, px * .9f)
        val calm = mood == WindMood.IDLE || mood == WindMood.HAPPY || mood == WindMood.TALKING || mood == WindMood.WAITING
        // Breathe, sway, bob, hop or droop: one transform round the feet for body and eyes.
        val (sx, sy, rot, lift) = when (mood) {
            WindMood.THINKING, WindMood.SEARCHING, WindMood.READING, WindMood.DISCUSSING -> listOf(1f, 1f, 3.5f * wave, 0f)
            WindMood.WORKING, WindMood.WRITING -> listOf(1f - .02f * wave, 1f + .03f * wave, 0f, -.03f * kotlin.math.abs(wave))
            WindMood.DONE, WindMood.HAPPY, WindMood.NEWS -> {
                val hop = folkHop(figure?.value ?: 0f)
                listOf(1f - hop.stretch * .55f, 1f + hop.stretch, 2.5f * hop.height, -.075f * hop.height)
            }
            WindMood.FAILED -> listOf(1.02f, .95f, -4f, 0f)
            // Talking, the words lift it a little.
            WindMood.TALKING -> listOf(1f - .015f * (wave + 1) / 2, 1f + .03f * (wave + 1) / 2 + .025f * open, 0f, -.01f * open)
            else -> listOf(1f - .015f * (wave + 1) / 2, 1f + .03f * (wave + 1) / 2, 0f, 0f)
        }
        // The head goes a little with the eyes: a look aside is a lean, not two dots sliding.
        val turn = if (calm) 3f * gaze.x else 0f
        withTransform({
            translate(0f, lift * px)
            rotate(rot + turn, foot)
            scale(sx, sy, foot)
        }) {
        drawImage(body, srcSize = IntSize(body.width, body.height), dstSize = whole, filterQuality = androidx.compose.ui.graphics.FilterQuality.High)
        // Thinking looks up and aside, a failed turn looks down; otherwise where it is looking.
        val (dx, dy) = when (mood) {
            WindMood.THINKING, WindMood.SEARCHING, WindMood.READING -> .015f to -.018f
            WindMood.FAILED -> 0f to .02f
            // Up and down only a little: further, the body's eye sockets show under the eyes.
            else -> .028f * gaze.x to .012f * gaze.y
        }
        val eyeY = folkEyeY[who] ?: .62f
        val squeeze = if (mood == WindMood.DONE || mood == WindMood.HAPPY) minOf(blink, .55f) else blink
        withTransform({
            translate(dx * px, dy * px)
            scale(1f, squeeze, Offset(px / 2f, px * eyeY))
        }) {
            drawImage(eyes, srcSize = IntSize(eyes.width, eyes.height), dstOffset = IntOffset.Zero, dstSize = whole,
                filterQuality = androidx.compose.ui.graphics.FilterQuality.High)
        }
        // The felt mouth, only while it talks: a soft slit that opens round with the syllables.
        if (talking) {
            val w = px * (.034f + .022f * open)
            val h = px * (.008f + .05f * open)
            val c = Offset(px * ((folkEyeX[who] ?: .5f) + dx * .6f), px * (eyeY + .082f + dy * .4f))
            drawOval(FolkInk, topLeft = Offset(c.x - w / 2f, c.y - h / 2f), size = Size(w, h))
        }
        }
    }
    return true
}

/** Each character's own colour when it speaks for itself (the setup screen): no wind behind it. */
private val folkOwnColour = mapOf("minairo" to Color(0xFFF2DCC0), "dona" to Color(0xFF7C9BE8), "tio" to Color(0xFFEAD9C2))

internal data class FolkHop(val height: Float, val stretch: Float)

/** Feet stay planted through anticipation and landing. A short flight, then time to rest. */
internal fun folkHop(phase: Float): FolkHop {
    fun arc(start: Float, end: Float): Float {
        val t = ((phase - start) / (end - start)).coerceIn(0f, 1f)
        return 4f * t * (1f - t)
    }
    val flight = arc(.10f, .34f)
    return FolkHop(flight, -.055f * arc(0f, .10f) + .035f * flight -
        .065f * arc(.34f, .42f) + .015f * arc(.42f, .53f))
}

/** One felt character by name, blinking, in its own colours. */
@Composable
internal fun FolkPortrait(who: String, size: Int, modifier: Modifier = Modifier) {
    FolkFace(size, WindMood.IDLE, folkOwnColour[who] ?: Color.White, "folk-$who", windMotionEnabled(), modifier, character = who)
}
