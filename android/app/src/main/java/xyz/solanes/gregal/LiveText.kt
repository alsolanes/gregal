package xyz.solanes.gregal

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.runtime.snapshotFlow
import kotlinx.coroutines.flow.first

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
            // Suspend completely during tool calls and gaps in the stream.
            if (exact >= latest.length) {
                val caughtUp = latest.length
                snapshotFlow { latest.length }.first { it != caughtUp }
                last = 0L
            }
            withFrameNanos { now ->
                val t = latest
                if (exact > t.length) exact = t.length.toFloat()
                if (last != 0L) exact += pacedStep(t.length - exact, now - last)
                last = now
                val n = liveCut(t, exact.toInt())
                if (n != shown) shown = n
            }
        }
    }
    if (!enabled) return target
    if (settling && shown < target.length) return target
    return liveHideOpenBold(target.take(shown.coerceAtMost(target.length)))
}

/**
 * Una negreta a mig escriure no ensenya els asteriscs: «**Ass» es veu «Ass» i
 * passa a negreta quan arriba el «**» que la tanca. Abans, amb un model real,
 * els marcadors en cru apareixien i desapareixien a cada negreta. Els blocs de
 * codi no es toquen (allà «**» és codi). Pura: testejable.
 */
internal fun liveHideOpenBold(text: String): String {
    if ("**" !in text) return text
    var inFence = false
    var open = -1
    var i = 0
    while (i < text.length) {
        when {
            text.startsWith("```", i) -> { inFence = !inFence; i += 3 }
            !inFence && text.startsWith("**", i) -> { open = if (open >= 0) -1 else i; i += 2 }
            else -> i++
        }
    }
    return if (open >= 0 && !inFence) text.removeRange(open, open + 2) else text
}

/**
 * Fins on s'ensenya [text] quan toca mostrar-ne [n] caràcters. Lletra a
 * lletra, com WhatsApp: abans el tall només avançava quan queia en un espai i,
 * amb paraules llargues o codi, el text quedava quiet i saltava de cop. El salt
 * de línia a mig escriure ja no es nota perquè el text no es re-mesura: els
 * blocs acabats són els mateixos objectes (liveBlocks). L'únic que no es
 * parteix és un parell de substitució (un emoji). Pura: testejable.
 */
internal fun liveCut(text: String, n: Int): Int {
    val cut = n.coerceIn(0, text.length)
    return if (cut in 1 until text.length && Character.isHighSurrogate(text[cut - 1])) cut - 1 else cut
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
internal fun liveBlocks(prev: List<Rich>, src: String): List<Rich> = stableBlocks(prev, liveBlocksFresh(src))

/** [fresh] amb els objectes de [prev] allà on el bloc és el mateix (tots menys l'últim, que és el que creix). */
internal fun stableBlocks(prev: List<Rich>, fresh: List<Rich>): List<Rich> {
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
 * xat dels vents (un text per paràgraf), i si els blocs estables es comptessin
 * per `Rich.Inline` sencers, una resposta de vint paràgrafs seria un sol bloc
 * i no n'hi hauria cap de quiet.
 */
internal fun liveBlocksFresh(src: String): List<Rich> = paragraphBlocks(richBlocksLive(src))

/** Cada paràgraf d'un `Rich.Inline` (mdParagraphs) passa a ser un bloc propi; la resta, tal com és. */
internal fun paragraphBlocks(blocks: List<Rich>): List<Rich> {
    val out = ArrayList<Rich>(blocks.size)
    for (b in blocks) {
        if (b !is Rich.Inline) { out += b; continue }
        for (p in mdParagraphs(b.segs)) out += Rich.Inline(p)
    }
    return out
}

/**
 * Els blocs de l'últim tros, per reaprofitar-los al següent. No és estat de
 * Compose: s'escriu mentre es compon i, si ho fos, cada tros faria recompondre
 * la bombolla dues vegades.
 */
internal class LiveBlocksMemo {
    var prev: List<Rich> = emptyList()
    private var prefix = ""
    private var segments: List<Seg> = emptyList()

    // Inline markup, lists and headings are parsed per line. Reuse completed
    // lines, then group the result as a whole so adjacent list items still join.
    // Fences, cards and tables need lookahead across lines.
    fun parse(src: String): List<Rich> {
        val end = src.lastIndexOf('\n') + 1
        if (end == 0 || "```" in src || '|' in src) {
            prefix = ""
            segments = emptyList()
            return richBlocksLive(src)
        }
        if (end != prefix.length || !src.startsWith(prefix)) {
            prefix = src.substring(0, end)
            segments = splitMd(prefix)
        }
        return groupRich(segments + splitMd(src.substring(end), streaming = true))
    }
}

/**
 * [stableBlocks] amb memòria entre recomposicions, sense partir els paràgrafs:
 * per a qui pinta cada `Rich.Inline` sencer (la resposta de Codi). Acabat,
 * l'anàlisi surt de la memòria cau de sempre ([richBlocks]).
 */
@Composable
internal fun rememberLiveBlocks(src: String, streaming: Boolean): List<Rich> {
    val memo = remember { LiveBlocksMemo() }
    return remember(src, streaming) {
        if (!streaming) richBlocks(src)
        else stableBlocks(memo.prev, memo.parse(src)).also { memo.prev = it }
    }
}

/**
 * El mateix que [rememberLiveBlocks] però amb un paràgraf per bloc, que és com
 * es pinta al xat dels vents: així el que ja s'ha vist no es refà mentre només
 * creix l'últim paràgraf. Acabat, l'anàlisi surt de la memòria cau
 * ([richBlocks]): en tornar a la pantalla no es torna a analitzar res.
 */
@Composable
internal fun rememberLiveParagraphs(src: String, streaming: Boolean): List<Rich> {
    val memo = remember { LiveBlocksMemo() }
    return remember(src, streaming) {
        if (!streaming) paragraphBlocks(richBlocks(src))
        else stableBlocks(memo.prev, paragraphBlocks(memo.parse(src))).also { memo.prev = it }
    }
}
