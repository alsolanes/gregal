package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.os.Build
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.material3.Button
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.text.style.TextAlign
import kotlinx.coroutines.launch
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.layout.systemBarsPadding

/**
 * The welcome of the server setup (PairingScreen) and of the first run: one
 * felt wind, large and centred on the app's own background, springs in and
 * gives a hop of hello, a little over a second in all. It used to be a Blender film
 * (res/raw/intro_folk.webp): three small characters on black, crowding each
 * other, and a blue crescent rising behind them for the Gregal mark. The wind
 * is the tió, the character of Gregal itself under Llegendes, so the face of
 * the welcome is the one waiting in the chat. Without motion, or once it has
 * played, it stands still; [onDone] tells the screen to bring in what follows.
 */
@Composable
internal fun FolkIntro(lang: String, play: Boolean, onDone: () -> Unit, modifier: Modifier = Modifier) {
    val done by rememberUpdatedState(onDone)
    var finished by remember { mutableStateOf(!play) }
    val enter = remember { androidx.compose.animation.core.Animatable(if (play) 0f else 1f) }
    val hop = remember { androidx.compose.animation.core.Animatable(if (play) 0f else 1f) }
    fun finish() {
        if (finished) return
        finished = true
        done()
    }
    LaunchedEffect(Unit) {
        if (!play) { done(); return@LaunchedEffect }
        enter.animateTo(1f, androidx.compose.animation.core.spring(dampingRatio = .55f, stiffness = 420f))
        hop.animateTo(1f, androidx.compose.animation.core.tween(750, easing = androidx.compose.animation.core.LinearEasing))
        finish()
    }
    androidx.compose.foundation.layout.BoxWithConstraints(modifier.fillMaxWidth().aspectRatio(1f).testTag("folk-intro"), contentAlignment = Alignment.Center) {
        val side = maxWidth * .62f
        Box(Modifier.size(side).graphicsLayer {
            val e = enter.value
            val (y, sx, sy) = windDoneHop(hop.value)
            transformOrigin = TransformOrigin(.5f, 1f)
            alpha = e.coerceIn(0f, 1f)
            translationY = y / 80f * size.height + (1f - e) * size.height * .25f
            scaleX = (.6f + .4f * e) * sx
            scaleY = (.6f + .4f * e) * sy
        }) { FolkPortrait("tio", side.value.toInt()) }
        if (!finished) TextButton(onClick = { finish() }, modifier = Modifier.align(Alignment.BottomEnd).padding(4.dp).testTag("folk-intro-skip")) {
            Text(tr(lang, "app.intro.skip"), color = Muted, fontSize = GregalSize.small)
        }
    }
}

/** A felt character saying something in a bubble: how the setup asks for each thing. */
@Composable
internal fun FolkSays(who: String, text: String, modifier: Modifier = Modifier) {
    Row(modifier.fillMaxWidth().testTag("folk-says-$who"), verticalAlignment = Alignment.Bottom, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        FolkPortrait(who, 52)
        Surface(shape = RoundedCornerShape(18.dp, 18.dp, 18.dp, 6.dp), color = SeaSoft(0.14f), modifier = Modifier.weight(1f)) {
            Text(text, color = Ink, style = GregalType.bodySmall, modifier = Modifier.padding(horizontal = 14.dp, vertical = 10.dp))
        }
        Spacer(Modifier.width(4.dp))
    }
}

/**
 * The first time the app opens: the welcome and the tour, full screen over
 * whatever is behind (the app may already have connected on its own). The
 * server setup (PairingScreen) plays the same welcome when it is opened later.
 */
@Composable
internal fun FolkWelcome(lang: String, onDone: () -> Unit) {
    var stage by androidx.compose.runtime.saveable.rememberSaveable { androidx.compose.runtime.mutableIntStateOf(0) }
    androidx.activity.compose.BackHandler(onBack = onDone)
    GregalBg {
        // The welcome in the middle; then the tour takes the whole height, its
        // buttons always in view at the bottom (no scrolling to find Next).
        Column(Modifier.fillMaxWidth().fillMaxHeight().systemBarsPadding()
            .padding(horizontal = 20.dp, vertical = 16.dp).testTag("folk-welcome"),
            horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) {
            if (stage == 0) FolkIntro(lang, play = windMotionEnabled(), onDone = { stage = 1 }, modifier = Modifier.widthIn(max = 480.dp))
            else FolkTour(lang, onDone = onDone, modifier = Modifier.widthIn(max = 480.dp).fillMaxHeight())
        }
    }
}
