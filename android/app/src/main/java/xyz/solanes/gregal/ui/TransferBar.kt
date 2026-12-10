package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.FileDownload
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.layout
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay

/**
 * La baixada d'un fitxer, com la barra de progrés d'Android: una targeta
 * flotant a la part de baix de la pantalla, per sobre de qualsevol pantalla
 * (xat, Docs, Office, Maleta), amb el nom del fitxer, el que porta baixat i
 * una barra que s'omple. Abans això eren toasts cada 10% que tapaven el xat i
 * no deien ni què baixava ni quant faltava.
 *
 * S'amaga sola: en acabar, la barra s'omple, el tic apareix i la targeta
 * s'amaga al cap d'un moment. Si falla, s'hi queda el motiu (i el toast de
 * sempre, a més).
 */
@Composable
fun TransferBar(vm: GregalViewModel, modifier: Modifier = Modifier) {
    val lang by vm.idioma.collectAsState()
    val t by vm.transfer.collectAsState()
    var shown by remember { mutableStateOf<Transfer?>(null) }
    var finished by remember { mutableStateOf(false) }

    // El que es pinta: la transferència viva o, en acabar, l'última amb el tic.
    LaunchedEffect(t) {
        val cur = t
        if (cur == null) { if (!finished) shown = null; return@LaunchedEffect }
        shown = cur
        finished = false
    }
    // En acabar bé, es queda un moment perquè es vegi la barra plena.
    LaunchedEffect(t?.done, t?.error) {
        val cur = t ?: return@LaunchedEffect
        if (!cur.done) return@LaunchedEffect
        if (cur.error.isNotEmpty()) { vm.clearTransfer(); return@LaunchedEffect }
        finished = true
        delay(1400)
        vm.clearTransfer()
        shown = null
        finished = false
    }

    val cur = shown
    AnimatedVisibility(
        visible = cur != null,
        enter = fadeIn(tween(180)) + slideInVertically(tween(240)) { it / 2 },
        exit = fadeOut(tween(200)) + slideOutVertically(tween(240)) { it / 2 },
        modifier = modifier,
    ) {
        if (cur != null) TransferCard(cur, lang)
    }
}

@Composable
private fun TransferCard(t: Transfer, lang: String) {
    val frac by animateFloatAsState(
        targetValue = if (t.done && t.error.isEmpty()) 1f else t.fraction,
        animationSpec = tween(if (t.done) 260 else 320),
        label = "transfer-frac",
    )
    val accent = when {
        t.error.isNotEmpty() -> Red
        t.done -> Green
        else -> Sea
    }
    val titol = when {
        t.error.isNotEmpty() -> tr(lang, "app.transfer.failed", t.name)
        t.done -> tr(lang, "app.transfer.done", t.name)
        else -> t.name
    }
    val detall = when {
        t.error.isNotEmpty() -> t.error
        t.done -> tr(lang, "app.transfer.ready")
        t.total > 0 -> tr(lang, "app.transfer.of", midaLlegible(t.bytes), midaLlegible(t.total))
        t.bytes > 0 -> midaLlegible(t.bytes)
        else -> tr(lang, "app.transfer.starting")
    }
    // La targeta flotant: elevació, cantonades de targeta i el fons opac de
    // l'app, com un Snackbar de Material però amb barra.
    Column(
        Modifier.fillMaxWidth().padding(horizontal = 12.dp)
            .shadow(8.dp, RoundedCornerShape(16.dp))
            .clip(RoundedCornerShape(16.dp))
            .background(SuperficieOpaca)
            .border(1.dp, Line, RoundedCornerShape(16.dp))
            .padding(start = 14.dp, end = 14.dp, top = 11.dp, bottom = 12.dp)
            .testTag("transfer-bar")
            .semantics { contentDescription = "$titol · $detall" },
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(
                when {
                    t.error.isNotEmpty() -> Icons.Rounded.Close
                    t.done -> Icons.Rounded.Check
                    else -> Icons.Rounded.FileDownload
                },
                contentDescription = null, tint = accent, modifier = Modifier.size(18.dp),
            )
            Spacer(Modifier.width(10.dp))
            Text(
                titol, color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.Medium,
                maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f),
            )
            Spacer(Modifier.width(8.dp))
            Text(
                if (t.pct in 0..100 && !t.done) "${t.pct}%" else "",
                color = accent, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold,
            )
        }
        Spacer(Modifier.height(8.dp))
        // La barra: el fons és la línia del tema i el que s'omple, un degradat
        // del color de l'app. Sense mida del servidor, una ona que va i ve.
        Box(
            Modifier.fillMaxWidth().height(5.dp).clip(RoundedCornerShape(3.dp)).background(Line),
        ) {
            if (t.indeterminate) {
                IndeterminateSweep(accent)
            } else {
                Box(
                    Modifier.fillMaxWidth(frac).height(5.dp).clip(RoundedCornerShape(3.dp))
                        .background(Brush.horizontalGradient(listOf(accent.copy(alpha = 0.75f), accent))),
                )
            }
        }
        Spacer(Modifier.height(7.dp))
        Text(
            detall, color = Muted, fontSize = GregalSize.label,
            maxLines = 1, overflow = TextOverflow.Ellipsis,
        )
    }
}

/**
 * La barra de baixada per sobre de totes les pantalles: a la part de baix,
 * just a sobre de la barra de navegació del sistema. És l'única que hi ha
 * (les pantalles ja no en pinten cap de pròpia), així que surt igual a Docs,
 * Office, la Maleta o el xat.
 */
@Composable
fun TransferOverlay(vm: GregalViewModel) {
    val t by vm.transfer.collectAsState()
    // Sense res a baixar no ocupa lloc ni intercepta tocs.
    if (t == null) return
    val insets = WindowInsets.safeDrawing.asPaddingValues()
    Box(
        Modifier.fillMaxWidth()
            .padding(bottom = insets.calculateBottomPadding() + 76.dp)
            .testTag("transfer-overlay"),
        contentAlignment = Alignment.BottomCenter,
    ) {
        TransferBar(vm)
    }
}

/** El tros que llisca quan el servidor no ha dit la mida (una baixada de debò, no una mentida). */
@Composable
private fun IndeterminateSweep(color: Color) {
    val transition = rememberInfiniteTransition(label = "sweep")
    val x by transition.animateFloat(
        initialValue = -0.35f, targetValue = 1f,
        animationSpec = infiniteRepeatable(animation = tween(1100, easing = LinearEasing)),
        label = "sweep-x",
    )
    Box(
        Modifier.fillMaxWidth(0.35f).height(5.dp)
            .offsetFraction(x)
            .clip(RoundedCornerShape(3.dp))
            .background(Brush.horizontalGradient(listOf(color.copy(alpha = 0f), color, color.copy(alpha = 0f)))),
    )
}

/** Mou el tros per l'amplada del pare (-0.35..1). */
private fun Modifier.offsetFraction(f: Float): Modifier = this.then(
    Modifier.layout { measurable, constraints ->
        val placeable = measurable.measure(constraints)
        layout(constraints.maxWidth, placeable.height) {
            placeable.placeRelative((constraints.maxWidth * f).toInt(), 0)
        }
    },
)
