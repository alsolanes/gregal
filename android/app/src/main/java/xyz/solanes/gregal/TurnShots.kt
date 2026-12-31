package xyz.solanes.gregal

import android.graphics.BitmapFactory
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * «Ho he fet així»: les captures del que el vent ha fet a l'ordinador en un
 * torn, sota la resposta (com «torna amb captures» de Grok). Un toc les obre
 * grans, amb ‹ ›. La web fa el mateix a winds-workspace.js (shotStrip).
 */
data class MsgShot(val id: String, val title: String = "", val url: String = "", val shotUrl: String = "")

internal fun turnShotsCopy(lang: String, key: String, n: Int = 0): String {
    val en = lang == "en"
    return when (key) {
        "title" -> if (en) "How I did it" else "Ho he fet així"
        "count" -> if (en) (if (n == 1) "1 screenshot" else "$n screenshots") else (if (n == 1) "1 captura" else "$n captures")
        "shot" -> if (en) "Screenshot $n" else "Captura $n"
        "prev" -> if (en) "Previous" else "Anterior"
        "next" -> if (en) "Next" else "Següent"
        "close" -> if (en) "Close" else "Tanca"
        else -> key
    }
}

/** El domini d'una adreça, sense «www.» (el peu de cada miniatura). */
internal fun shotHost(url: String): String =
    runCatching { java.net.URI(url).host.orEmpty().removePrefix("www.") }.getOrDefault("")

@Composable
private fun rememberShot(conn: Conn, shot: MsgShot): State<ImageBitmap?> =
    produceState<ImageBitmap?>(null, shot.shotUrl) {
        value = try {
            withContext(Dispatchers.IO) {
                val bytes = conn.api().ordinadorShot(shot.shotUrl)
                BitmapFactory.decodeByteArray(bytes, 0, bytes.size)?.asImageBitmap()
            }
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            null
        }
    }

@Composable
internal fun TurnShotsStrip(conn: Conn, lang: String, accent: Color, shots: List<MsgShot>) {
    var open by remember(shots) { mutableStateOf(-1) }
    Column(Modifier.padding(start = 6.dp, top = 6.dp).testTag("turn-shots"), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.Bottom) {
            Text(turnShotsCopy(lang, "title"), color = Ink, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold)
            Text(turnShotsCopy(lang, "count", shots.size), color = Muted, fontSize = GregalSize.caption)
        }
        Row(Modifier.horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            shots.forEachIndexed { i, sh ->
                val bmp by rememberShot(conn, sh)
                val label = turnShotsCopy(lang, "shot", i + 1) + if (sh.title.isNotBlank()) ": " + sh.title else ""
                Column(
                    Modifier.width(120.dp).clip(GregalShape.sm)
                        .semantics { role = Role.Button; contentDescription = label }
                        .clickable { open = i }.testTag("turn-shot-$i"),
                    verticalArrangement = Arrangement.spacedBy(3.dp),
                ) {
                    Box(Modifier.fillMaxWidth().height(76.dp).clip(GregalShape.sm).background(SuperficieAlta).border(1.dp, Line, GregalShape.sm)) {
                        bmp?.let { Image(it, null, contentScale = ContentScale.Crop, alignment = Alignment.TopCenter, modifier = Modifier.fillMaxSize()) }
                    }
                    val caption = if (isLocalPreview(sh.url)) turnShotsCopy(lang, "shot", i + 1)
                        else shotHost(sh.url).ifBlank { sh.title }
                    Text(caption, color = Muted, fontSize = GregalSize.label, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        }
    }
    if (open >= 0) TurnShotsViewer(conn, lang, accent, shots, open) { open = -1 }
}

@Composable
internal fun TurnShotsViewer(conn: Conn, lang: String, accent: Color, shots: List<MsgShot>, start: Int, onClose: () -> Unit) {
    var i by remember { mutableStateOf(start.coerceIn(0, shots.lastIndex)) }
    GregalDialog(onDismissRequest = onClose, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Column(
            Modifier.fillMaxWidth().padding(12.dp).clip(GregalShape.lg).background(Superficie).padding(14.dp).testTag("turn-shots-viewer"),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            val sh = shots[i]
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(turnShotsCopy(lang, "title"), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
                    Text(sh.title.ifBlank { sh.url }, color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                ShotNavButton("✕", turnShotsCopy(lang, "close"), enabled = true, onClick = onClose)
            }
            val bmp by rememberShot(conn, sh)
            Box(Modifier.fillMaxWidth().heightIn(min = 160.dp).clip(GregalShape.sm).background(SuperficieAlta), contentAlignment = Alignment.Center) {
                bmp?.let { Image(it, sh.title, contentScale = ContentScale.FillWidth, modifier = Modifier.fillMaxWidth()) }
            }
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.Center, verticalAlignment = Alignment.CenterVertically) {
                ShotNavButton("‹", turnShotsCopy(lang, "prev"), enabled = i > 0) { i -= 1 }
                Text("${i + 1} / ${shots.size}", color = Muted, fontSize = GregalSize.small,
                    modifier = Modifier.padding(horizontal = 18.dp).testTag("turn-shots-pos"))
                ShotNavButton("›", turnShotsCopy(lang, "next"), enabled = i < shots.lastIndex) { i += 1 }
            }
        }
    }
}

@Composable
private fun ShotNavButton(label: String, description: String, enabled: Boolean, onClick: () -> Unit) {
    Box(
        Modifier.size(48.dp).clip(GregalShape.sm).border(1.dp, Line, GregalShape.sm)
            .semantics { role = Role.Button; contentDescription = description }
            .then(if (enabled) Modifier.clickable(onClick = onClick) else Modifier),
        contentAlignment = Alignment.Center,
    ) {
        Text(label, color = if (enabled) Ink else Muted.copy(alpha = .4f), fontSize = GregalSize.large)
    }
}

/** Coding previews travel inline in the private event stream. No image URL
 * is opened and no wind or shared conversation is consulted. */
@Composable
private fun codePreviewBitmap(preview: CodePreview): ImageBitmap? {
    val bitmap by produceState<ImageBitmap?>(null, preview) {
        value = withContext(Dispatchers.Default) {
            val encoded = preview.data.substringAfter(',')
            val bytes = try { android.util.Base64.decode(encoded, android.util.Base64.NO_WRAP) }
            catch (_: IllegalArgumentException) { null }
            decodeChatBytes(bytes)
        }
    }
    return bitmap
}

private fun codePreviewLabel(lang: String, frame: CodePreview): String {
    val en = lang.startsWith("en")
    val origin = when (frame.kind) {
        "art" -> if (en) "Generated locally" else "Generada en local"
        "android" -> if (en) "Android screenshot" else "Captura d’Android"
        "window" -> if (en) "Window capture" else "Captura de finestra"
        else -> if (en) "Web preview" else "Vista web"
    }
    return if (frame.asset.isEmpty()) origin else "${frame.asset} · $origin"
}

@Composable
internal fun CodePreviews(previews: List<CodePreview>, lang: String) {
    if (previews.isEmpty()) return
    var selected by remember(previews.first()) { mutableIntStateOf(-1) }
    val scroll = rememberScrollState()
    LaunchedEffect(previews.size) {
        if (previews.size > 1 && selected < 0 && !scroll.isScrollInProgress) scroll.scrollTo(scroll.maxValue)
    }
    Row(Modifier.fillMaxWidth().padding(vertical = 8.dp).horizontalScroll(scroll),
        horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        previews.forEachIndexed { index, preview ->
            val bitmap = key(preview) { codePreviewBitmap(preview) }
            val label = codePreviewLabel(lang, preview)
            Column(Modifier.clip(GregalShape.sm).clickable { selected = index }
                .semantics { role = Role.Button; contentDescription = "$label ${index + 1}" }
                .testTag("code-preview-$index"), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                if (bitmap != null) {
                    Image(bitmap, null, contentScale = ContentScale.Fit, modifier = Modifier
                        .height(110.dp).widthIn(max = 206.dp).aspectRatio(bitmap.width.toFloat() / bitmap.height)
                        .clip(GregalShape.sm))
                } else {
                    Box(Modifier.size(112.dp, 110.dp).background(SuperficieAlta))
                }
                Text(preview.asset.ifEmpty { label }, color = Muted, fontSize = GregalSize.label,
                    modifier = Modifier.widthIn(max = 206.dp), maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
    }
    val current = previews.getOrNull(selected) ?: return
    GregalDialog(onDismissRequest = { selected = -1 }, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Column(Modifier.fillMaxSize().background(Superficie).safeDrawingPadding().padding(12.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(codePreviewLabel(lang, current), color = Ink, modifier = Modifier.weight(1f),
                    maxLines = 2, overflow = TextOverflow.Ellipsis)
                ShotNavButton("✕", turnShotsCopy(lang, "close"), true) { selected = -1 }
            }
            Box(Modifier.fillMaxWidth().weight(1f), contentAlignment = Alignment.Center) {
                key(selected) {
                    codePreviewBitmap(current)?.let {
                        Image(it, codePreviewLabel(lang, current), contentScale = ContentScale.Fit, modifier = Modifier.fillMaxSize())
                    }
                }
            }
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.Center) {
                ShotNavButton("‹", turnShotsCopy(lang, "prev"), selected > 0) { selected-- }
                Text("${selected + 1} / ${previews.size}", color = Muted, modifier = Modifier.padding(horizontal = 18.dp))
                ShotNavButton("›", turnShotsCopy(lang, "next"), selected < previews.lastIndex) { selected++ }
            }
        }
    }
}
