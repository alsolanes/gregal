package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.BitmapFactory
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AddPhotoAlternate
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.compositeOver
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.io.File
import kotlin.math.PI
import kotlin.math.sin

/**
 * Com es veuen els xats dels vents, a Preferències › Aparença › Xats: el fons
 * (cap, un dels predefinits fets amb la paleta o una foto de la galeria), el
 * vel damunt de la foto, el color de les teves bombolles, la mida del text i
 * l'aire entre missatges. El fons es pot canviar també per a un sol vent.
 */
data class ChatLook(
    /** El fons de tots els xats: un id de [ChatLooks.wallpapers]. */
    val wallpaper: String = "none",
    /** Com de tapada queda la foto (0,2 – 0,9): més vel, text més llegible. */
    val veil: Float = ChatLooks.DEFAULT_VEIL,
    /** Les teves bombolles: «suau» (vel de tinta) o «color» (el del vent). */
    val bubbles: String = "suau",
    /** La mida del text del fil: «petita», «normal» o «gran». */
    val text: String = "normal",
    /** Menys aire entre missatges. */
    val dense: Boolean = false,
    /** El fons propi de cada vent (id de vent → id de fons); sense entrada, el de tots. */
    val perWind: Map<String, String> = emptyMap(),
)

object ChatLooks {
    const val DEFAULT_VEIL = 0.55f
    /** «photo» és la foto de la galeria desada a l'app (una per a tots i una per vent). */
    val wallpapers = listOf("none", "marea", "alba", "posta", "nit", "sorra", "photo")
    val presets = wallpapers.filter { it != "none" && it != "photo" }
    val bubbleStyles = listOf("suau", "color")
    val textSizes = listOf("petita", "normal", "gran")

    fun textScale(id: String): Float = when (id) {
        "petita" -> 0.92f
        "gran" -> 1.12f
        else -> 1f
    }

    fun clampVeil(v: Float): Float = if (v.isNaN()) DEFAULT_VEIL else v.coerceIn(0.2f, 0.9f)

    /** El que ve de les preferències desades, amb valors coneguts: un id estrany torna al de sempre. */
    fun sanitize(l: ChatLook): ChatLook = l.copy(
        wallpaper = l.wallpaper.takeIf { it in wallpapers } ?: "none",
        veil = clampVeil(l.veil),
        bubbles = l.bubbles.takeIf { it in bubbleStyles } ?: "suau",
        text = l.text.takeIf { it in textSizes } ?: "normal",
        perWind = l.perWind.filterValues { it in wallpapers },
    )

    /** El fons d'un xat: el del vent si en té un de vàlid, si no el de tots. */
    fun wallpaperFor(look: ChatLook, windId: String?): String {
        val own = windId?.let { look.perWind[it] }?.takeIf { it in wallpapers }
        return own ?: look.wallpaper.takeIf { it in wallpapers } ?: "none"
    }

    /** Si el fons d'aquest xat surt de la foto del vent (no de la de tots). */
    fun photoIsOwn(look: ChatLook, windId: String?): Boolean =
        windId != null && look.perWind[windId] == "photo"

    /** Posa ([id] no buit) o treu ([id] buit: torna al de tots) el fons d'un vent. */
    fun withWindWallpaper(look: ChatLook, windId: String, id: String): ChatLook = look.copy(
        perWind = if (id.isBlank() || id !in wallpapers) look.perWind - windId else look.perWind + (windId to id))

    fun encodePerWind(map: Map<String, String>): String =
        JSONObject().apply { map.toSortedMap().forEach { (k, v) -> if (v in wallpapers) put(k, v) } }.toString()

    fun decodePerWind(raw: String?): Map<String, String> = runCatching {
        val o = JSONObject(raw ?: "")
        o.keys().asSequence().mapNotNull { k -> o.optString(k).takeIf { it in wallpapers }?.let { k to it } }.toMap()
    }.getOrDefault(emptyMap())

    /** Un id de vent fet nom de fitxer: res que pugui sortir de la carpeta. */
    fun safeName(id: String): String = id.replace(Regex("[^A-Za-z0-9_-]"), "_").take(80)

    /** On viu la foto de fons: la de tots ([windId] null) o la d'un vent. */
    fun photoFile(dir: File, windId: String?): File =
        File(File(dir, "chat-wallpapers"), if (windId == null) "all.jpg" else "wind-" + safeName(windId) + ".jpg")
}

val LocalChatLook = compositionLocalOf { ChatLook() }
/** Hi ha fons darrere del fil: les respostes del vent porten una làmina perquè es llegeixin. */
val LocalChatOnWallpaper = compositionLocalOf { false }

/** El cos dels missatges a la mida que la persona ha triat. */
@Composable
internal fun chatBodyStyle(): TextStyle {
    val s = ChatLooks.textScale(LocalChatLook.current.text)
    val b = GregalType.chatBody
    return if (s == 1f) b else b.copy(fontSize = b.fontSize * s, lineHeight = b.lineHeight * s)
}

/** La foto de fons desada a l'app, reduïda; null si no n'hi ha. Es rellegeix quan canvia [stamp]. */
@Composable
internal fun rememberWallpaperPhoto(windId: String?, own: Boolean, stamp: Long): ImageBitmap? {
    val ctx = LocalContext.current
    val file = remember(windId, own) { ChatLooks.photoFile(ctx.filesDir, if (own) windId else null) }
    val img by produceState<ImageBitmap?>(null, file, stamp) {
        value = withContext(Dispatchers.IO) {
            runCatching {
                if (!file.exists()) return@runCatching null
                val probe = BitmapFactory.Options().apply { inJustDecodeBounds = true }
                BitmapFactory.decodeFile(file.path, probe)
                var sample = 1
                while (maxOf(probe.outWidth, probe.outHeight) / sample > 1600) sample *= 2
                BitmapFactory.decodeFile(file.path, BitmapFactory.Options().apply { inSampleSize = sample })?.asImageBitmap()
            }.getOrNull()
        }
    }
    return img
}

/**
 * El fons darrere del fil d'un vent. Sense fons, el vel suau del seu color de
 * sempre ([windWash]); amb un predefinit, un dibuix fet amb la paleta i el
 * color del vent; amb foto, la foto retallada a la pantalla i un vel del color
 * de la pàgina damunt, perquè el text es llegeixi.
 */
@Composable
internal fun ChatWallpaper(id: String, accent: Color, photo: ImageBitmap?, veil: Float, modifier: Modifier = Modifier) {
    val pal = LocalPal.current
    val page = pal.page
    val wash = windWash(accent, page)
    Box(modifier.fillMaxSize().background(wash).testTag("chat-wallpaper-$id")) {
        when (id) {
            "photo" -> if (photo != null) {
                Image(photo, null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
                Box(Modifier.fillMaxSize().background(page.copy(alpha = ChatLooks.clampVeil(veil))))
            }
            "none" -> {}
            else -> WallpaperArt(id, accent, Modifier.fillMaxSize())
        }
    }
}

/** Els fons predefinits: suaus, del color de la paleta i del vent, sense res que competeixi amb el text. */
@Composable
internal fun WallpaperArt(id: String, accent: Color, modifier: Modifier = Modifier) {
    val pal = LocalPal.current
    val page = pal.page
    val strong = if (pal.dark) 1f else 0.8f
    Canvas(modifier) {
        val w = size.width
        val h = size.height
        when (id) {
            "marea" -> {
                drawRect(Brush.verticalGradient(listOf(accent.copy(alpha = .10f * strong), pal.sea.copy(alpha = .16f * strong))))
                // Onades fines que es repeteixen avall.
                val step = 46f * density
                var y = step
                var row = 0
                while (y < h + step) {
                    val p = Path()
                    val amp = 7f * density
                    val shift = if (row % 2 == 0) 0f else 40f * density
                    p.moveTo(-20f, y)
                    var x = -20f
                    while (x <= w + 20f) {
                        p.lineTo(x, y + amp * sin(((x + shift) / (90f * density)) * 2f * PI.toFloat()))
                        x += 6f * density
                    }
                    drawPath(p, pal.sea.copy(alpha = .10f * strong), style = Stroke(width = 1.4f * density))
                    y += step; row++
                }
            }
            "alba" -> drawRect(Brush.verticalGradient(listOf(
                pal.sand.copy(alpha = .26f * strong).compositeOver(page),
                accent.copy(alpha = .08f).compositeOver(page), page)))
            "posta" -> {
                drawRect(Brush.linearGradient(listOf(Color(0xFFEFA68F).copy(alpha = .22f * strong), pal.lila.copy(alpha = .20f * strong), page),
                    start = Offset(0f, 0f), end = Offset(w, h)))
                drawCircle(Color(0xFFEFA68F).copy(alpha = .14f * strong), radius = w * .45f, center = Offset(w * .85f, h * .12f))
            }
            "nit" -> {
                drawRect(Brush.verticalGradient(listOf(pal.deepTop.copy(alpha = if (pal.dark) .9f else .22f), page)))
                // Estrelles fixes (llavor fixa): sempre al mateix lloc.
                val rnd = java.util.Random(7)
                repeat(70) {
                    val x = rnd.nextFloat() * w
                    val yy = rnd.nextFloat() * h * .7f
                    drawCircle(pal.ink.copy(alpha = (.08f + rnd.nextFloat() * .14f) * strong), radius = (0.8f + rnd.nextFloat() * 1.4f) * density, center = Offset(x, yy))
                }
            }
            "sorra" -> {
                drawRect(pal.sand.copy(alpha = .10f * strong))
                val gap = 18f * density
                var yy = gap / 2
                var r = 0
                while (yy < h) {
                    var x = if (r % 2 == 0) gap / 2 else gap
                    while (x < w) { drawCircle(pal.ink.copy(alpha = .07f * strong), radius = 1.1f * density, center = Offset(x, yy)); x += gap }
                    yy += gap; r++
                }
            }
        }
    }
}

/**
 * Triar el fons: cap, els predefinits i la foto de la galeria. Amb [windId]
 * (des del xat o la fitxa d'un vent) hi ha també «Com a tots els xats».
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun WallpaperPicker(lang: String, current: String, accent: Color, own: Boolean,
    onPick: (String) -> Unit, onGallery: () -> Unit, onInherit: (() -> Unit)? = null) {
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        if (onInherit != null) {
            Row(Modifier.fillMaxWidth().clip(GregalShape.md).clickable(role = Role.RadioButton, onClick = onInherit)
                .heightIn(min = 48.dp).padding(horizontal = 6.dp).testTag("wallpaper-inherit"),
                verticalAlignment = Alignment.CenterVertically) {
                RadioButton(selected = !own, onClick = onInherit)
                Text(tr(lang, "app.look.wallpaperInherit"), color = Ink, fontSize = GregalSize.body)
            }
        }
        Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            for (id in ChatLooks.wallpapers) {
                val selected = (onInherit == null || own) && id == current
                val label = tr(lang, "app.look.wallpaper.$id")
                Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(4.dp),
                    modifier = Modifier.width(72.dp).clip(GregalShape.md)
                        .clickable(role = Role.RadioButton) { if (id == "photo") onGallery() else onPick(id) }
                        .semantics { contentDescription = label }.testTag("wallpaper-$id")) {
                    Box(Modifier.size(64.dp, 96.dp).clip(GregalShape.md)
                        .border(if (selected) 2.dp else 1.dp, if (selected) accent else Line, GregalShape.md),
                        contentAlignment = Alignment.Center) {
                        if (id == "photo") {
                            Box(Modifier.fillMaxSize().background(SuperficieAlta))
                            Icon(Icons.Rounded.AddPhotoAlternate, null, tint = Muted)
                        } else ChatWallpaper(id, accent, null, 0f)
                        if (selected) Box(Modifier.align(Alignment.TopEnd).padding(4.dp).size(18.dp).background(accent, RoundedCornerShape(50)),
                            contentAlignment = Alignment.Center) {
                            Icon(Icons.Rounded.Check, null, tint = windInk(accent), modifier = Modifier.size(12.dp))
                        }
                    }
                    Text(label, color = if (selected) Ink else Muted, fontSize = GregalSize.caption, maxLines = 1,
                        fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal)
                }
            }
        }
    }
}

/** El full «Fons del xat» d'un vent, des del «…» del xat o de la seva fitxa. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun WindWallpaperSheet(vm: GregalViewModel, lang: String, wind: Vent, onClose: () -> Unit) {
    val look by vm.chatLook.collectAsState()
    val accent = Color(wind.argb)
    val pick = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri != null) vm.setWallpaperPhoto(uri, wind.id)
    }
    ModalBottomSheet(onDismissRequest = onClose, containerColor = SuperficieOpaca) {
        Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp).padding(bottom = 28.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(tr(lang, "app.look.wallpaperFor", wind.name), color = Ink, style = GregalType.heading)
            Text(tr(lang, "app.look.wallpaperHelp"), color = Muted, style = GregalType.bodySmall)
            val own = look.perWind.containsKey(wind.id)
            WallpaperPicker(lang, ChatLooks.wallpaperFor(look, wind.id), accent, own,
                onPick = { vm.setWindWallpaper(wind.id, it) },
                onGallery = { pick.launch(androidx.activity.result.PickVisualMediaRequest(androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia.ImageOnly)) },
                onInherit = { vm.setWindWallpaper(wind.id, "") })
        }
    }
}

/** Preferències › Aparença › Xats: el fons de tots, el vel, les bombolles, el text i l'aire. */
@Composable
internal fun ChatLookPrefs(vm: GregalViewModel, lang: String) {
    val look by vm.chatLook.collectAsState()
    val accent = Sea
    val pick = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia()) { uri ->
        if (uri != null) vm.setWallpaperPhoto(uri, null)
    }
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text(tr(lang, "app.look.wallpaper"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
        Text(tr(lang, "app.look.wallpaperAllHelp"), color = Muted, style = GregalType.bodySmall)
        WallpaperPicker(lang, look.wallpaper, accent, own = true,
            onPick = { vm.setChatLook(look.copy(wallpaper = it)) },
            onGallery = { pick.launch(androidx.activity.result.PickVisualMediaRequest(androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia.ImageOnly)) })
        Text(tr(lang, "app.look.veil"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, modifier = Modifier.padding(top = 8.dp))
        Text(tr(lang, "app.look.veilHelp"), color = Muted, style = GregalType.bodySmall)
        var veil by remember(look.veil) { mutableFloatStateOf(look.veil) }
        Slider(veil, { veil = it }, valueRange = 0.2f..0.9f, onValueChangeFinished = { vm.setChatLook(look.copy(veil = veil)) },
            modifier = Modifier.testTag("chat-veil"))
        Text(tr(lang, "app.look.bubbles"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, modifier = Modifier.padding(top = 8.dp))
        ChoicePills(ChatLooks.bubbleStyles.map { it to tr(lang, "app.look.bubbles.$it") }, look.bubbles, { vm.setChatLook(look.copy(bubbles = it)) })
        Text(tr(lang, "app.look.text"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, modifier = Modifier.padding(top = 8.dp))
        ChoicePills(ChatLooks.textSizes.map { it to tr(lang, "app.look.text.$it") }, look.text, { vm.setChatLook(look.copy(text = it)) })
        Row(Modifier.fillMaxWidth().padding(top = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text(tr(lang, "app.look.dense"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
                Text(tr(lang, "app.look.denseHelp"), color = Muted, style = GregalType.bodySmall)
            }
            Switch(look.dense, { vm.setChatLook(look.copy(dense = it)) })
        }
    }
}
