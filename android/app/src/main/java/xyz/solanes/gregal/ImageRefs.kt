package xyz.solanes.gregal

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Image
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.input.OffsetMapping
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.input.TransformedText
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp

/**
 * Fotos adjuntes al camp d'escriure. `attachImage` posa al davant del text
 * «![nom](gregal-image:id) @ruta» (el xat hi pinta la foto i el vent hi troba
 * el fitxer); al camp, però, només hi ha de quedar el que escrius tu: la
 * referència s'amaga i la foto es veu en miniatura a sobre, amb una × per treure-la.
 * El que s'envia no canvia.
 */
internal object ImageRefs {
    private val ONE = Regex("""^!\[[^\]]*\]\(gregal-image:([^)\s]+)\)[ \t]*(?:@\S+[ \t]*)?""")

    private val ANY = Regex("""!\[[^\]]*\]\(gregal-image:[^)\s]+\)[ \t]*(?:@\S+[ \t]*)?""")

    /** El text sense cap foto ni la seva ruta: la ruta és per al vent, no per llegir-la. */
    fun strip(text: String): String = if ("gregal-image:" in text) text.replace(ANY, "") else text

    /** Les referències del principi: (llargada amagada, [(id, inici, fi)]). */
    fun leading(text: String): Pair<Int, List<Triple<String, Int, Int>>> {
        // El 99 % de les tecles no són una foto: ni substring ni regex.
        if (text.length < 4 || text[0] != '!' || !text.startsWith("![")) return 0 to emptyList()
        var at = 0
        val out = mutableListOf<Triple<String, Int, Int>>()
        while (true) {
            val m = ONE.find(text.substring(at)) ?: break
            out += Triple(m.groupValues[1], at, at + m.value.length)
            at += m.value.length
        }
        return at to out
    }

    /** El camp sense les referències del davant (el text que hi veus). */
    val hide = VisualTransformation { t ->
        val p = leading(t.text).first
        if (p == 0) TransformedText(t, OffsetMapping.Identity)
        else TransformedText(AnnotatedString(t.text.substring(p)), object : OffsetMapping {
            override fun originalToTransformed(offset: Int) = (offset - p).coerceAtLeast(0)
            override fun transformedToOriginal(offset: Int) = offset + p
        })
    }

    /**
     * Una edició no pot tocar les referències amagades (un retrocés al
     * principi del text esborraria mig enllaç): es treuen només amb la ×.
     */
    fun guard(old: TextFieldValue, new: TextFieldValue): TextFieldValue {
        val p = leading(old.text).first
        if (p == 0) return new
        val pre = old.text.substring(0, p)
        if (!new.text.startsWith(pre)) return old
        val s = new.selection
        return if (s.min < p) new.copy(selection = TextRange(maxOf(s.start, p), maxOf(s.end, p))) else new
    }

    fun visibleEmpty(text: String) = text.length == leading(text).first

    /**
     * Amb només fotos al camp, el text ha d'acabar en espai: si no, el que
     * escrius s'enganxaria a la ruta «@…» i quedaria amagat amb ella.
     */
    fun normalize(v: TextFieldValue): TextFieldValue {
        val p = leading(v.text).first
        if (p == 0 || p != v.text.length || v.text.endsWith(" ")) return v
        val t = v.text + " "
        return TextFieldValue(t, TextRange(t.length))
    }

    fun remove(text: String, start: Int, end: Int) = text.removeRange(start, end)
}

/** Les miniatures de les fotos adjuntes, a sobre del camp. */
@Composable
internal fun ImageRefStrip(text: String, onText: (String) -> Unit, modifier: Modifier = Modifier, inset: androidx.compose.ui.unit.Dp = 16.dp) {
    val refs = ImageRefs.leading(text).second
    if (refs.isEmpty()) return
    Row(modifier.horizontalScroll(rememberScrollState()).padding(horizontal = inset, vertical = 6.dp).testTag("composer-images"),
        horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        refs.forEach { (id, start, end) ->
            val (bmp, _) = rememberChatImage("gregal-image:$id")
            ComposerThumb(bmp) { onText(ImageRefs.remove(text, start, end)) }
        }
    }
}

/** Les imatges del xat de Codi (data URL, `pendingImgs`): les mateixes miniatures. */
@Composable
internal fun DataUrlThumbs(images: List<String>, onRemove: (Int) -> Unit, modifier: Modifier = Modifier,
                           inset: androidx.compose.ui.unit.Dp = 16.dp) {
    if (images.isEmpty()) return
    Row(modifier.horizontalScroll(rememberScrollState()).padding(horizontal = inset, vertical = 6.dp).testTag("composer-images"),
        horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        images.forEachIndexed { i, url ->
            val bmp = androidx.compose.runtime.remember(url) {
                runCatching {
                    val b = android.util.Base64.decode(url.substringAfter("base64,"), android.util.Base64.DEFAULT)
                    android.graphics.BitmapFactory.decodeByteArray(b, 0, b.size, android.graphics.BitmapFactory.Options().apply { inSampleSize = 4 })?.asImageBitmap()
                }.getOrNull()
            }
            ComposerThumb(bmp) { onRemove(i) }
        }
    }
}

@Composable
private fun ComposerThumb(bmp: androidx.compose.ui.graphics.ImageBitmap?, onRemove: () -> Unit) {
    Box(Modifier.size(60.dp)) {
        Box(Modifier.padding(top = 6.dp, end = 6.dp).fillMaxSize().clip(RoundedCornerShape(10.dp))
            .background(SuperficieAlta).border(1.dp, Line, RoundedCornerShape(10.dp)), contentAlignment = Alignment.Center) {
            if (bmp != null) Image(bmp, null, Modifier.fillMaxSize(), contentScale = ContentScale.Crop)
            else Icon(Icons.Rounded.Image, null, tint = Muted, modifier = Modifier.size(20.dp))
        }
        Box(Modifier.align(Alignment.TopEnd).size(20.dp).clip(CircleShape).background(Ink)
            .clickable(onClick = onRemove)
            .semantics { contentDescription = "×" }.testTag("composer-image-remove"),
            contentAlignment = Alignment.Center) {
            Icon(Icons.Rounded.Close, null, tint = Pagina, modifier = Modifier.size(13.dp))
        }
    }
}
