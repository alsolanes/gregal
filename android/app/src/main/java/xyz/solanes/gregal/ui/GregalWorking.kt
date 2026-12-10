package xyz.solanes.gregal.ui
import xyz.solanes.gregal.R
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.ImageDecoder
import android.graphics.drawable.AnimatedImageDrawable
import android.os.Build
import android.widget.ImageView
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView

/**
 * La marca de Gregal de feltre volant amb el vent (tools/characters/logo_work.py,
 * res/raw/gregal_working.webp): el que es veu al costat de «Treballant» mentre
 * el mode Codi fa feina, com a la web. Sense animació possible (Android < 9,
 * moviment reduït o el decodificador falla) hi queden les barres de sempre.
 */
@android.annotation.SuppressLint("NewApi") // tot el decodificador és darrere de SDK_INT >= P (vegeu `failed`)
@Composable
internal fun GregalWorkingMark(sizeDp: Int, fallback: Color, modifier: Modifier = Modifier) {
    val motion = windMotionEnabled()
    var failed by remember { mutableStateOf(Build.VERSION.SDK_INT < Build.VERSION_CODES.P) }
    if (failed || !motion) {
        WaveBars(fallback)
        return
    }
    val px = with(LocalDensity.current) { sizeDp.dp.roundToPx() }.coerceAtLeast(1)
    var view by remember { mutableStateOf<ImageView?>(null) }
    AndroidView(
        factory = { ctx ->
            ImageView(ctx).apply {
                scaleType = ImageView.ScaleType.FIT_CENTER
                importantForAccessibility = ImageView.IMPORTANT_FOR_ACCESSIBILITY_NO
                view = this
                val anim = runCatching {
                    ImageDecoder.decodeDrawable(ImageDecoder.createSource(ctx.resources, R.raw.gregal_working)) { d, _, _ ->
                        d.setTargetSize(px, px)
                    }
                }.getOrNull()
                if (anim is AnimatedImageDrawable) {
                    anim.repeatCount = AnimatedImageDrawable.REPEAT_INFINITE
                    setImageDrawable(anim)
                    anim.start()
                } else post { failed = true }
            }
        },
        modifier = modifier.size(sizeDp.dp).testTag("gregal-working"),
    )
    DisposableEffect(Unit) { onDispose { (view?.drawable as? AnimatedImageDrawable)?.stop() } }
}
