package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos

/**
 * El text que es veu mentre un vent escriu: persegueix [target] fotograma a
 * fotograma, lletra a lletra, com un xat de debò.
 *
 * Abans el tall només avançava quan acabava una paraula: amb paraules llargues
 * o codi el text quedava quiet i saltava de cop, i això es notava com una web
 * que recarrega. Ara avança cada fotograma; el que evita el tremolor del final
 * de línia és que els blocs ja vistos no es tornin a mesurar (liveBlocks).
 *
 * [settle] és per al final del torn: quan el text ja no creix, s'ensenya
 * sencer encara que l'últim tros no acabi en espai.
 */
@Composable
internal fun rememberLiveText(target: String, enabled: Boolean, settle: Boolean = false): String {
    var shown by remember { mutableIntStateOf(if (enabled) 0 else target.length) }
    val latest by rememberUpdatedState(target)
    val settling by rememberUpdatedState(settle)
    LaunchedEffect(enabled) {
        if (!enabled) return@LaunchedEffect
        var exact = shown.toFloat()
        var last = 0L
        while (true) {
            withFrameNanos { now ->
                val t = latest
                if (exact > t.length) exact = t.length.toFloat()
                if (last != 0L) exact += pacedStep(t.length - exact, now - last)
                last = now
                // Lletra a lletra, com WhatsApp: abans el tall només avançava
                // quan cau en un espai i, amb paraules llargues o codi, el text
                // quedava quiet i saltava de cop. El salt de línia a mig
                // escriure ja no es nota perquè el text no es re-mesura: els
                // blocs acabats són els mateixos objectes (liveBlocks).
                var n = exact.toInt().coerceIn(0, t.length)
                // No partir un parell de substitució (emoji) pel mig.
                if (n in 1 until t.length && Character.isHighSurrogate(t[n - 1])) n--
                if (n != shown) shown = n
            }
        }
    }
    if (!enabled) return target
    if (settling && shown < target.length) return target
    return target.take(shown.coerceAtMost(target.length))
}

/**
 * Els blocs d'una resposta en directe, **estables**: un bloc que ja s'ha vist
 * no es torna a crear mentre només creixi l'últim.
 *
 * Abans cada tros nou tornava a partir el markdown sencer i refeia tots els
 * paràgrafs: la llista havia de tornar a mesurar cada fila i el text es movia
 * a esglaons. Ara els blocs acabats (un paràgraf tancat per una línia en
 * blanc, un bloc de codi tancat, una targeta) són els mateixos objectes i
 * només l'últim canvia. Pura: testejable.
 */
internal fun liveBlocks(prev: List<Rich>, src: String): List<Rich> {
    val fresh = liveBlocksFresh(src)
    if (prev.isEmpty() || fresh.isEmpty()) return fresh
    // L'últim bloc sempre es refà: és el que creix.
    val stable = minOf(prev.size, fresh.size) - 1
    if (stable <= 0) return fresh
    val out = ArrayList<Rich>(fresh.size)
    for (i in fresh.indices) out += if (i < stable && prev[i] == fresh[i]) prev[i] else fresh[i]
    return out
}

/**
 * [richBlocksLive] però amb cada paràgraf com a bloc propi: és el que pinta el
 * xat (CompanyScreen fa `mdParagraphs` dins d'un `Rich.Inline`), i si els
 * blocs estables es comptessin per `Rich.Inline` sencers, una resposta de
 * vint paràgrafs seria un sol bloc i no n'hi hauria cap de quiet.
 */
internal fun liveBlocksFresh(src: String): List<Rich> {
    val out = ArrayList<Rich>()
    for (b in richBlocksLive(src)) {
        if (b !is Rich.Inline) { out += b; continue }
        for (p in mdParagraphs(b.segs)) out += Rich.Inline(p)
    }
    return out
}

/** [liveBlocks] amb memòria entre recomposicions: el que rep el composable. */
@Composable
internal fun rememberLiveBlocks(src: String, streaming: Boolean): List<Rich> {
    var prev by remember { mutableStateOf<List<Rich>>(emptyList()) }
    return remember(src, streaming) {
        if (!streaming) richBlocks(src)
        else liveBlocks(prev, src).also { prev = it }
    }
}

/**
 * El mateix que [rememberLiveBlocks] però amb un paràgraf per bloc, que és com
 * es pinta al xat: així el que ja s'ha vist no es refà mentre només creix
 * l'últim paràgraf. `remember` per text: en tornar a la pantalla no es
 * recalcula res.
 */
@Composable
internal fun rememberLiveParagraphs(src: String, streaming: Boolean): List<Rich> {
    var prev by remember { mutableStateOf<List<Rich>>(emptyList()) }
    return remember(src, streaming) {
        if (!streaming) liveBlocksFresh(src)
        else liveBlocks(prev, src).also { prev = it }
    }
}
