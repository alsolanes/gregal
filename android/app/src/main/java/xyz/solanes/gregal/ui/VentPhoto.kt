package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.net.Uri
import android.os.Build
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTransformGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathFillType
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.IntRect
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream

/**
 * La foto d'un vent (GET/POST/DELETE /api/winds/photo): la que la persona tria
 * a la galeria, retallada en quadrat al mòbil, en lloc de la cara dibuixada a
 * tot arreu on surt el vent (VentFace la mira primer).
 */

/** Les fotos dels vents ja baixades, per id de vent; sense entrada, la cara dibuixada. */
val LocalWindPhotos = compositionLocalOf { emptyMap<String, ImageBitmap>() }

/**
 * La cara del vent feta foto: rodona, amb un fil del seu color i, mentre
 * treballa, un arc que gira (la foto no fa cares, però es veu que hi és).
 */
@Composable
internal fun VentPhotoFace(photo: ImageBitmap, size: Int, mood: VentMood, accent: Color, modifier: Modifier = Modifier, onClick: (() -> Unit)? = null) {
    val working = mood in windWorkMoods
    val motion = windMotionEnabled()
    val spin = if (working && motion) rememberInfiniteTransition(label = "photo-spin")
        .animateFloat(0f, 360f, infiniteRepeatable(tween(1400, easing = LinearEasing)), label = "spin") else null
    // La foto ocupa el mateix que la cara: les cares deixen un marge d'aire, la foto el respecta.
    val inner = (size * 0.86f).dp
    Box(modifier.size(size.dp).then(if (onClick != null) Modifier.clickable(onClick = onClick) else Modifier).testTag("wind-photo"),
        contentAlignment = Alignment.Center) {
        Image(photo, null, contentScale = ContentScale.Crop,
            modifier = Modifier.size(inner).clip(CircleShape).border(maxOf(1f, size / 40f).dp, accent.copy(alpha = .55f), CircleShape))
        if (working) Canvas(Modifier.size(inner + 6.dp)) {
            val sweep = 80f
            drawArc(accent, startAngle = (spin?.value ?: 0f) - 90f, sweepAngle = sweep, useCenter = false,
                style = Stroke(width = 2.5f * density, cap = androidx.compose.ui.graphics.StrokeCap.Round))
        }
        if (mood == VentMood.FAILED) Box(Modifier.align(Alignment.BottomEnd).size((size / 4).coerceAtLeast(8).dp).background(Color(0xFFE5484D), CircleShape))
    }
}

/** El retall: escala (≥ la que cobreix el quadrat) i desplaçament des del centre, en píxels de pantalla. */
internal data class CropState(val scale: Float, val ox: Float, val oy: Float)

internal object SquareCrop {
    /** L'escala mínima perquè la imatge cobreixi tot el quadrat de costat [side]. */
    fun cover(imgW: Int, imgH: Int, side: Float): Float = side / minOf(imgW, imgH).coerceAtLeast(1)

    /** Escala entre la de cobrir i 5 vegades més; el desplaçament no deixa cap forat al quadrat. */
    fun clamp(imgW: Int, imgH: Int, side: Float, st: CropState): CropState {
        val min = cover(imgW, imgH, side)
        val s = st.scale.coerceIn(min, min * 5f)
        val mx = (imgW * s - side) / 2f
        val my = (imgH * s - side) / 2f
        return CropState(s, st.ox.coerceIn(-mx, mx), st.oy.coerceIn(-my, my))
    }

    /** El quadrat visible, en píxels de la imatge (dins dels seus límits). */
    fun rect(imgW: Int, imgH: Int, side: Float, st: CropState): IntRect {
        val c = clamp(imgW, imgH, side, st)
        val left = (side - imgW * c.scale) / 2f + c.ox
        val top = (side - imgH * c.scale) / 2f + c.oy
        val size = (side / c.scale).toInt().coerceIn(1, minOf(imgW, imgH))
        val x = (-left / c.scale).toInt().coerceIn(0, imgW - size)
        val y = (-top / c.scale).toInt().coerceIn(0, imgH - size)
        return IntRect(x, y, x + size, y + size)
    }
}

/** Llegeix la foto de la galeria (girada com toca, reduïda a 2048 px com a molt); null si no es pot. */
internal fun decodePickedPhoto(ctx: android.content.Context, uri: Uri): Bitmap? = try {
    if (Build.VERSION.SDK_INT >= 28) {
        android.graphics.ImageDecoder.decodeBitmap(android.graphics.ImageDecoder.createSource(ctx.contentResolver, uri)) { dec, info, _ ->
            val big = maxOf(info.size.width, info.size.height)
            if (big > 2048) dec.setTargetSampleSize((big + 2047) / 2048)
            dec.allocator = android.graphics.ImageDecoder.ALLOCATOR_SOFTWARE
        }
    } else {
        val probe = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        ctx.contentResolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it, null, probe) }
        var sample = 1
        while (maxOf(probe.outWidth, probe.outHeight) / sample > 2048) sample *= 2
        ctx.contentResolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it, null, BitmapFactory.Options().apply { inSampleSize = sample }) }
    }
} catch (_: Exception) { null } catch (_: OutOfMemoryError) { null }

/** El quadrat retallat, a 512 px com a molt, en JPEG per a POST /api/winds/photo. */
internal fun croppedJpeg(src: Bitmap, r: IntRect): ByteArray {
    val part = Bitmap.createBitmap(src, r.left, r.top, r.width, r.height)
    val out = if (part.width > 512) Bitmap.createScaledBitmap(part, 512, 512, true) else part
    return ByteArrayOutputStream().also { out.compress(Bitmap.CompressFormat.JPEG, 90, it) }.toByteArray()
}

/**
 * Retalla la foto en quadrat: es mou amb un dit i s'apropa amb dos; el que
 * queda dins del cercle és la cara del vent. «Desa» la puja; «Cancel·la» no fa res.
 */
@Composable
internal fun SquareCropDialog(lang: String, uri: Uri, accent: Color, onCancel: () -> Unit, onDone: (ByteArray) -> Unit) {
    val ctx = LocalContext.current
    val bmp by produceState<Bitmap?>(null, uri) { value = withContext(Dispatchers.IO) { decodePickedPhoto(ctx, uri) } }
    var failed by remember(uri) { mutableStateOf(false) }
    LaunchedEffect(uri) { kotlinx.coroutines.delay(8000); if (bmp == null) failed = true }
    GregalDialog(onDismissRequest = onCancel, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(color = SuperficieOpaca, shape = GregalShape.lg, modifier = Modifier.padding(16.dp).widthIn(max = 420.dp)) {
            Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                Text(tr(lang, "app.photo.cropTitle"), color = Ink, style = GregalType.heading)
                Text(tr(lang, "app.photo.cropHelp"), color = Muted, style = GregalType.bodySmall)
                val b = bmp
                var side by remember { mutableFloatStateOf(0f) }
                var st by remember(b) { mutableStateOf(CropState(0f, 0f, 0f)) }
                Box(Modifier.fillMaxWidth().aspectRatio(1f).clip(GregalShape.md).background(Color.Black)
                    .onSizeChanged { side = it.width.toFloat() }.testTag("photo-crop"), contentAlignment = Alignment.Center) {
                    if (b == null) {
                        if (failed) Text(tr(lang, "app.prefs.userPhotoBad"), color = Color.White, style = GregalType.bodySmall)
                        else CircularProgressIndicator(color = accent)
                    } else if (side > 0f) {
                        val img = remember(b) { b.asImageBitmap() }
                        LaunchedEffect(b, side) { st = SquareCrop.clamp(b.width, b.height, side, CropState(0f, 0f, 0f)) }
                        Canvas(Modifier.fillMaxSize().pointerInput(b, side) {
                            detectTransformGestures { _, pan, zoom, _ ->
                                st = SquareCrop.clamp(b.width, b.height, side, CropState(st.scale * zoom, st.ox + pan.x, st.oy + pan.y))
                            }
                        }) {
                            val s = st.scale.takeIf { it > 0f } ?: SquareCrop.cover(b.width, b.height, side)
                            val left = (side - b.width * s) / 2f + st.ox
                            val top = (side - b.height * s) / 2f + st.oy
                            withTransform({ translate(left, top); scale(s, s, Offset.Zero) }) { drawImage(img) }
                            // Fora del cercle, enfosquit: el que es veurà és el que hi ha dins.
                            val hole = Path().apply {
                                fillType = PathFillType.EvenOdd
                                addRect(androidx.compose.ui.geometry.Rect(Offset.Zero, Size(side, side)))
                                addOval(androidx.compose.ui.geometry.Rect(Offset.Zero, Size(side, side)))
                            }
                            drawPath(hole, Color.Black.copy(alpha = .5f))
                            drawCircle(Color.White.copy(alpha = .8f), radius = side / 2f, style = Stroke(width = 1.5f * density))
                        }
                    }
                }
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.End)) {
                    TextButton(onClick = onCancel) { Text(tr(lang, "app.photo.cancel")) }
                    Button(onClick = {
                        val src = b ?: return@Button
                        val bytes = croppedJpeg(src, SquareCrop.rect(src.width, src.height, side, st))
                        onDone(bytes)
                    }, enabled = b != null && side > 0f, modifier = Modifier.testTag("photo-crop-save")) { Text(tr(lang, "app.photo.save")) }
                }
            }
        }
    }
}

/**
 * La foto d'un vent a la seva fitxa: «Posa una foto» (galeria → retall) i,
 * si ja en té, «Treu la foto» (torna la cara dibuixada).
 */
@Composable
internal fun VentPhotoRow(vm: GregalViewModel, lang: String, wind: Vent) {
    val photos by vm.windPhotos.collectAsState()
    var picked by remember { mutableStateOf<Uri?>(null) }
    val pick = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia()) { uri -> picked = uri }
    val accent = Color(wind.argb)
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        OutlinedButton(onClick = {
            pick.launch(androidx.activity.result.PickVisualMediaRequest(androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia.ImageOnly))
        }, modifier = Modifier.testTag("wind-photo-pick")) {
            Text(tr(lang, if (photos.containsKey(wind.id)) "app.photo.change" else "app.photo.set"))
        }
        if (photos.containsKey(wind.id) || wind.photo.isNotEmpty()) TextButton(onClick = { vm.removeWindPhoto(wind.id) },
            modifier = Modifier.testTag("wind-photo-remove")) { Text(tr(lang, "app.photo.remove")) }
    }
    picked?.let { uri ->
        SquareCropDialog(lang, uri, accent, onCancel = { picked = null }) { bytes -> picked = null; vm.uploadWindPhoto(wind.id, bytes) }
    }
}
