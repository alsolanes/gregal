package xyz.solanes.gregal

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp

/** Segment de text ja classificat (pur, testeable). */
sealed interface Seg {
    data class Text(val t: String) : Seg
    data class Bold(val t: String) : Seg
    data class Italic(val t: String) : Seg
    data class Code(val t: String) : Seg
    data class Block(val lang: String, val t: String) : Seg
    data class Heading(val level: Int, val inner: List<Seg>) : Seg
    data class Link(val label: String, val url: String) : Seg
    data class Image(val alt: String, val url: String) : Seg
    data class Table(val headers: List<String>, val rows: List<List<String>>) : Seg
    data class Chart(val spec: ChartSpec) : Seg
    data class Result(val spec: ResultSpec) : Seg
    /** Recepta o pla (RichCards.kt). */
    data class Card(val card: RichCard) : Seg
    /** Element de checklist («- [ ] …»); groupRich n'ajunta els seguits. */
    data class Task(val done: Boolean, val inner: List<Seg>) : Seg
    /**
     * Element de llista: [marker] «1.» en les numerades, buit en les de
     * vinyeta; [level] el sagnat (0, 1, 2). groupRich n'ajunta els seguits en
     * un bloc que es pinta amb sagnat penjant, com a l'escriptori.
     */
    data class Item(val marker: String, val level: Int, val inner: List<Seg>) : Seg
}

/** Bloc ric per emetre composables (text corregut, codi, taula o imatge). */
sealed interface Rich {
    data class Inline(val segs: List<Seg>) : Rich
    data class Code(val lang: String, val code: String) : Rich
    data class Table(val headers: List<String>, val rows: List<List<String>>) : Rich
    data class Chart(val spec: ChartSpec) : Rich
    data class Image(val alt: String, val url: String) : Rich
    data class Result(val spec: ResultSpec) : Rich
    data class Card(val card: RichCard) : Rich
    /** La proposta de desar del vent: el xip «Desar «títol»?» sota la resposta. */
    data class Keep(val title: String, val kind: String) : Rich
}

/** Parteix markdown lleuger en segments (tots els detalls, testeable). */
/**
 * Una targeta que no s'ha pogut llegir. Si el JSON porta text per llegir
 * (summary, text, note), es mostra com a text amb el títol: abans es veia el
 * JSON en cru al mig de la conversa. Si no, queda com a codi, que no es perdi
 * el que hi havia.
 */
internal fun cardFallback(body: String): List<Seg> {
    val code = listOf(Seg.Block("json", body))
    val o = runCatching { org.json.JSONObject(body.trim()) }.getOrNull() ?: return code
    val prose = listOf("summary", "text", "note").map { o.optString(it).trim() }.filter { it.isNotEmpty() }
    if (prose.isEmpty()) return code
    val title = o.optString("title").trim()
    return splitBlockLines((if (title.isEmpty()) prose else listOf("**$title**") + prose).joinToString("\n\n"))
}

fun splitMd(src: String, streaming: Boolean = false): List<Seg> {
    val out = mutableListOf<Seg>()
    var start = 0
    while (true) {
        val b = src.indexOf("```", start)
        if (b < 0) {
            out += splitBlockLines(src.substring(start), streaming)
            break
        }
        if (b > start) out += splitBlockLines(src.substring(start, b))
        val end = src.indexOf("```", b + 3)
        if (end < 0) {
            val open = src.substring(b + 3)
            // Una targeta o un gràfic a mig escriure (en directe): no el JSON en cru.
            out += if (open.startsWith("gregal-") || open.startsWith("chart")) listOf(Seg.Italic("…"))
                else listOf(Seg.Block("", open.trim('\n')))
            break
        }
        var inner = src.substring(b + 3, end).trim('\n')
        // «```gregal-recipe {…}» a la mateixa línia (els models ho fan): el JSON
        // passa a la línia següent, com si l'hagués escrit bé.
        inlineCardRe.find(inner)?.let { inner = it.groupValues[1] + "\n" + it.groupValues[2] }
        val nl = inner.indexOf('\n')
        if (nl in 1..20 && !inner.substring(0, nl).contains(' ')) {
            val lang = inner.substring(0, nl)
            val body = inner.substring(nl + 1)
            // Bloc chart amb JSON vàlid: gràfic; si no, codi com sempre.
            // ```gregal-plot (el del xat principal i l'escriptori) és el mateix gràfic.
            if (lang == "gregal-result") {
                // Targeta de resultat (direcció visual §4): opcions o comparacions estructurades.
                val spec = parseResultSpec(body.trim())
                if (spec != null) out += listOf(Seg.Result(spec))
                else out += cardFallback(body)
            } else if (lang == "gregal-recipe" || lang == "gregal-plan" || lang == "gregal-route") {
                // Targetes riques (com md.js): si el JSON no s'aguanta, codi.
                val card = if (lang == "gregal-recipe") parseRecipeSpec(body.trim())?.let { RichCard.Recipe(it) }
                    else if (lang == "gregal-route") parseRouteSpec(body.trim())?.let { RichCard.Route(it) }
                    else parsePlanSpec(body.trim())?.let { RichCard.Plan(it) }
                out += if (card != null) listOf(Seg.Card(card)) else cardFallback(body)
            } else if (lang == "gregal-compare" || lang == "gregal-facts") {
                // Comparació i xifres clau (CompareCards.kt): si el JSON no s'aguanta, codi.
                val card = if (lang == "gregal-compare") parseCompareSpec(body.trim())?.let { RichCard.Compare(it) }
                    else parseFactsSpec(body.trim())?.let { RichCard.Facts(it) }
                out += if (card != null) listOf(Seg.Card(card)) else cardFallback(body)
            } else if (lang == "gregal-web") {
                // La web que el vent ha fet (winds_webcard.go): es veu funcionant.
                val web = parseWebSpec(body.trim())
                out += if (web != null) listOf(Seg.Card(RichCard.Web(web))) else cardFallback(body)
            } else if (lang == "chart" || lang == "gregal-plot") {
                val spec = parseChartSpec(body.trim())
                if (spec != null) out += listOf(Seg.Chart(spec))
                else out += listOf(Seg.Block(lang, body))
            } else {
                out += listOf(Seg.Block(lang, body))
            }
        } else {
            out += listOf(Seg.Block("", inner))
        }
        start = end + 3
    }
    return out
}

private val inlineCardRe = Regex("^(gregal-[a-z]+|chart)[ \\t]+(\\{[\\s\\S]*)$")
private val bareDomainRe = Regex("(?i)^www\\.[^.\\s]+\\.[a-z]")
private val headingRe = Regex("^(#{1,6})\\s+(.*)$")
private val hrRe = Regex("^\\s*(---+|\\*\\*\\*+|___+)\\s*$")
private val quoteRe = Regex("^\\s*>\\s?(.*)$")
private const val TAB = '\t'
private val bulletRe =Regex("^\\s*(?:[-*•]|\\d+[.)])\\s+(.*)$")
private val taskRe = Regex("^\\s*(?:[-*•]|\\d+[.)])\\s+\\[([ xX])\\]\\s+(.*)$")
private val orderedRe = Regex("^\\s*(\\d+[.)])\\s+(.*)$")
private val tableLineRe = Regex("^\\s*\\|.*\\|\\s*$")
private val tableSepCellRe = Regex("^:?-{1,}:?$")

private fun parseTableRow(line: String): List<String> {
    val t = line.trim()
    return t.removePrefix("|").removeSuffix("|").split("|").map { it.trim() }
}

private fun splitBlockLines(s: String, streaming: Boolean = false): List<Seg> {
    if (s.isEmpty()) return emptyList()
    val out = mutableListOf<Seg>()
    val lines = s.split('\n')
    var i = 0
    // Primer bloc de codi ja separat: aquí només queden línies normals.
    while (i < lines.size) {
        val line = lines[i]
        // Plain lines cannot start a heading, divider, quote, list or table.
        val first = line.firstOrNull { !it.isWhitespace() }
        if (first == null || (first !in "#-*_|>•" && !first.isDigit())) {
            if (i > 0) out += Seg.Text("\n")
            out += parseInline(line)
            i++
            continue
        }
        // A live table arrives a few characters at a time. Avoid displaying
        // raw pipes, dividers or part of a number before the row is complete.
        // Completed replies, paragraphs and fenced code use normal parsing.
        if (streaming && i == lines.lastIndex && line.trimStart().startsWith('|') && !tableLineRe.matches(line)) break
        if (tableLineRe.matches(line)) {
            val rows = mutableListOf<List<String>>()
            while (i < lines.size && tableLineRe.matches(lines[i])) {
                val cells = parseTableRow(lines[i])
                if (streaming && i == lines.lastIndex && rows.isNotEmpty() && cells.size < rows.first().size) {
                    i++
                    break
                }
                rows += cells
                i++
            }
            val data = rows.filterNot { r -> r.isNotEmpty() && r.all { tableSepCellRe.matches(it) } }
            if (streaming && data.size < 2 && (i == lines.size || i == lines.lastIndex &&
                    (lines[i].isBlank() || lines[i].trimStart().startsWith('|')))) break
            if (data.size >= 2) {
                if (out.isNotEmpty()) out += Seg.Text("\n")
                out += Seg.Table(data.first(), data.drop(1))
                out += Seg.Text("\n")
            } else {
                data.forEach { r -> out += parseInline(r.joinToString(" | ")) }
                out += Seg.Text("\n")
            }
            continue
        }
        if (i > 0) out += listOf(Seg.Text("\n"))
        val h = headingRe.find(line)
        if (h != null) {
            val level = h.groups[1]!!.value.length
            val body = h.groups[2]!!.value.ifEmpty { " " }
            out += listOf(Seg.Heading(level, parseInline(body)))
            i++
            continue
        }
        if (hrRe.matches(line)) {
            out += listOf(Seg.Text("────────"))
            i++
            continue
        }
        val q = quoteRe.find(line)
        if (q != null) {
            out += listOf(Seg.Text("│ "))
            out += parseInline(q.groups[1]!!.value)
            i++
            continue
        }
        val task = taskRe.find(line)
        if (task != null) {
            val done = task.groups[1]!!.value.trim().lowercase() == "x"
            out += listOf(Seg.Task(done, parseInline(task.groups[2]!!.value)))
            i++
            continue
        }
        val b = bulletRe.find(line)
        if (b != null) {
            val ord = orderedRe.find(line)
            val indent = line.takeWhile { it == ' ' || it == TAB }.sumOf { if (it == TAB) 4 else 1 }
            out += listOf(Seg.Item(ord?.groups?.get(1)?.value?.trimEnd(')', '.')?.plus(".").orEmpty(), (indent / 2).coerceAtMost(2), parseInline(b.groups[1]!!.value)))
            i++
            continue
        }
        out += parseInline(line)
        i++
    }
    return out
}

// ![nom](image: consulta): la foto que el servidor encara ha de buscar
// (winds_card_images.go). Mentre arriba la resposta, no es veu.
private val pendingPhoto = Regex("""!\[[^\]\n]*]\(\s*image:[^)\n]*(?:\)|$)""")

/** Inline públic per reutilitzar (cel·les de taula). */
fun parseInline(src: String): List<Seg> {
    val s = if (src.contains("image:")) src.replace(pendingPhoto, "") else src
    if (s.isEmpty()) return emptyList()
    if (s.none { it in "\\\\*`[" } && !s.contains("http", ignoreCase = true) && !s.contains("www.", ignoreCase = true)) {
        return listOf(Seg.Text(s))
    }
    val out = mutableListOf<Seg>()
    val buf = StringBuilder()
    var i = 0
    val n = s.length
    fun flush() {
        if (buf.isNotEmpty()) {
            out += Seg.Text(buf.toString())
            buf.clear()
        }
    }
    while (i < n) {
        // «\*» és un asterisc literal (com al markdown de debò i md.js).
        if (s[i] == '\\' && i + 1 < n && s[i + 1] in "\\*_`[]()#+.!|~-") {
            buf.append(s[i + 1])
            i += 2
            continue
        }
        if (s.startsWith("**", i)) {
            val end = s.indexOf("**", i + 2)
            if (end > i + 2) {
                flush()
                val inner = s.substring(i + 2, end)
                // Els models escriuen sovint **`nom()`**: és codi, no negreta
                // amb accents greus literals.
                out += if (inner.length > 2 && inner.startsWith('`') && inner.endsWith('`') && inner.count { it == '`' } == 2)
                    Seg.Code(inner.substring(1, inner.length - 1))
                else Seg.Bold(inner.replace("`", ""))
                i = end + 2
                continue
            }
        }
        if (s[i] == '*' && (i + 1 >= n || s[i + 1] != '*')) {
            // Cursiva simple *text*: els models l'usen molt per a títols
            // d'obres. No forma part de **negreta** ni de vinyeta (aquesta
            // ja s'ha resolt per línia). Cal tanca amb el següent * sol.
            var end = -1
            var j = i + 1
            while (j < n) {
                val k = s.indexOf('*', j)
                if (k < 0) break
                if (k + 1 < n && s[k + 1] == '*') { j = k + 2; continue }
                end = k
                break
            }
            if (end > i + 1) {
                val inner = s.substring(i + 1, end)
                val prevOk = i == 0 || s[i - 1].isWhitespace() || s[i - 1] in "([\"'¿¡:;"
                val nextOk = end + 1 >= n || s[end + 1].isWhitespace() || s[end + 1] in ".,;:!?)\"'»—–-"
                if (prevOk && nextOk && inner.isNotBlank() && !inner.startsWith(' ') && !inner.endsWith(' ')) {
                    flush()
                    out += Seg.Italic(inner)
                    i = end + 1
                    continue
                }
            }
        }
        if (s[i] == '`') {
            val end = s.indexOf('`', i + 1)
            if (end > i + 1) {
                flush()
                out += Seg.Code(s.substring(i + 1, end))
                i = end + 1
                continue
            }
        }
        val lb = if (s[i] == '!' && i + 1 < n && s[i + 1] == '[') i + 1 else i
        if (s[lb] == '[') {
            val rb = s.indexOf(']', lb + 1)
            // Una imatge pot no tenir text alternatiu («![](url)», com a
            // l'escriptori); un enllaç sense text, no. Abans la imatge sense
            // alt sortia com a text amb l'adreça.
            val isImage = lb == i + 1
            if (rb > lb + (if (isImage) 0 else 1) && rb + 1 < n && s[rb + 1] == '(') {
                val rp = s.indexOf(')', rb + 2)
                if (rp > rb + 2) {
                    val url = s.substring(rb + 2, rp)
                    // Un esquema que no és web (gregal://docs/… inventat pel
                    // model): no obre res, així que es queda el text. Correu,
                    // telèfon i els enllaços entre notes (NOTE_LINK_SCHEME) sí.
                    if (!isImage && rb > lb + 1 && Regex("^[A-Za-z][A-Za-z0-9+.-]*:").containsMatchIn(url) && !Regex("^(https?://|mailto:|tel:|$NOTE_LINK_SCHEME)", RegexOption.IGNORE_CASE).containsMatchIn(url)) {
                        buf.append(s, lb + 1, rb)
                        i = rp + 1
                        continue
                    }
                    if (!url.any { it == ' ' || it == '\n' || it == '\t' }) {
                        flush()
                        val label = s.substring(lb + 1, rb)
                        // ![alt](url) és imatge; [txt](url) és enllaç.
                        out += if (isImage) Seg.Image(label, url) else Seg.Link(label.ifEmpty { url }, url)
                        i = rp + 1
                        continue
                    }
                }
            }
        }
        // Una adreça crua («mira https://…»): també és un enllaç que s'obre en
        // tocar-la, com a la web. Abans només ho eren les [text](url).
        // Darrere de «](» no: és l'adreça d'un [](url) sense text, que es queda com a text.
        // També «web:https://…», «**https://…**» i www.…, com al web (md.js); no
        // enganxada a una lletra, «/», «=», «@» o «.» (dins d'una altra adreça).
        val www = (s[i] == 'w' || s[i] == 'W') && s.startsWith("www.", i, ignoreCase = true)
        if ((s[i] == 'h' || s[i] == 'H' || www) && (i == 0 || !(s[i - 1].isLetterOrDigit() || s[i - 1] in "/=@.&_-")) &&
            !(i >= 2 && s[i - 1] == '(' && s[i - 2] == ']') &&
            (www || s.startsWith("https://", i, ignoreCase = true) || s.startsWith("http://", i, ignoreCase = true))) {
            var end = i
            while (end < n && !s[end].isWhitespace() && s[end] !in "<>\"`") end++
            var url = trimUrlTail(s.substring(i, end))
            // Un «)» final sense «(» a dins és de la frase: «(https://x.com)».
            while (url.endsWith(")") && url.count { it == '(' } < url.count { it == ')' }) url = trimUrlTail(url.dropLast(1))
            val ok = if (www) bareDomainRe.containsMatchIn(url) else url.length > url.indexOf("://") + 3
            if (ok) {
                flush()
                out += Seg.Link(url, if (www) "https://$url" else url)
                i += url.length
                continue
            }
        }
        buf.append(s[i])
        i++
    }
    flush()
    return out
}

private val mdLinkRe = Regex("!?\\[([^\\]]+)\\]\\(([^\\)\\s]+)\\)")
private val mdEmRe = Regex("\\*([^\\s*][^*]*?)\\*")

/**
 * Títol d'una sola línia sense marques markdown: treu encapçalaments, cites,
 * vinyetes, negretes, cursives, codi i enllaços. Per targetes (objectius, sessions).
 */
/** El text d'un missatge sense les imatges markdown: quan la foto ja es veu,
 *  tornar a ensenyar «![nom](url)» seria soroll. */
fun stripMarkdownImages(src: String): String =
    ImageRefs.strip(src).replace(Regex("!\\[[^\\]]*\\]\\([^\\)\\s]+\\)"), "")
        .replace(Regex("\\n{3,}"), "\n\n")
        .trim()

fun stripMdForTitle(src: String, max: Int = 140): String {
    val line = src.lineSequence().map { it.trim() }.firstOrNull { it.isNotEmpty() } ?: return ""
    return stripMdInline(line).take(max)
}

/** Neteja marques markdown d'un text sencer (totes les línies) sense
 *  retallar-lo: per mostrar el text mentre el vent encara escriu
 *  (streaming), quan el markdown parcial es veuria amb sintaxi crua.
 *  Pura: testejable (MdStreamTest). */
fun stripMdInline(src: String): String {
    if (src.isEmpty()) return ""
    // Línies de tanca de bloc de codi (``` o ```py): fora senceres,
    // que si no hi quedaria l'etiqueta del llenguatge penjada.
    return src.lineSequence().map { raw ->
        var t = raw.trim()
        if (t.startsWith("```")) return@map ""
        t = headingRe.replace(t) { it.groups[2]!!.value }
        t = taskRe.replace(t) { it.groups[2]!!.value }
        t = quoteRe.replace(t) { it.groups[1]!!.value }
        t = bulletRe.replace(t) { it.groups[1]!!.value }
        t = mdLinkRe.replace(t) { it.groups[1]!!.value }
        t = t.replace("**", "").replace("__", "").replace("```", "").replace("`", "")
        // Cursiva simple *títol*: després de treure ** (si no, el regex
        // mossegaria la negreta). L'estel solitari es deixa tal qual.
        t = mdEmRe.replace(t) { it.groups[1]!!.value }
        t.trim()
    }.joinToString("\n").trim()
}

/** Agrupa segments en blocs rics per emetre composables. */
fun groupRich(segs: List<Seg>): List<Rich> {
    val out = mutableListOf<Rich>()
    var run = mutableListOf<Seg>()
    // Els salts de línia que envolten un bloc (imatge, taula, codi) ja els fa
    // l'espaiat entre blocs: si es deixessin, cada bloc tindria una franja buida.
    fun flush() {
        while ((run.firstOrNull() as? Seg.Text)?.t?.isBlank() == true) run.removeAt(0)
        while ((run.lastOrNull() as? Seg.Text)?.t?.isBlank() == true) run.removeAt(run.size - 1)
        (run.firstOrNull() as? Seg.Text)?.let { run[0] = Seg.Text(it.t.trimStart()) }
        (run.lastOrNull() as? Seg.Text)?.let { run[run.size - 1] = Seg.Text(it.t.trimEnd()) }
        if (run.isNotEmpty()) {
            out += Rich.Inline(run)
        }
        run = mutableListOf()
    }
    for (seg in segs) {
        when (seg) {
            is Seg.Block -> {
                flush()
                out += Rich.Code(seg.lang, seg.t)
            }
            is Seg.Image -> {
                flush()
                out += Rich.Image(seg.alt, seg.url)
            }
            is Seg.Table -> {
                flush()
                out += Rich.Table(seg.headers, seg.rows)
            }
            is Seg.Chart -> {
                flush()
                out += Rich.Chart(seg.spec)
            }
            is Seg.Result -> {
                flush()
                out += Rich.Result(seg.spec)
            }
            is Seg.Card -> {
                flush()
                out += Rich.Card(seg.card)
            }
            is Seg.Item -> {
                // Els elements seguits (entre ells només salts de línia) fan una llista.
                val prev = out.lastOrNull() as? Rich.Card
                val list = prev?.card as? RichCard.Bullets
                if (list != null && run.all { it is Seg.Text && it.t.isBlank() }) {
                    run = mutableListOf()
                    out[out.size - 1] = Rich.Card(RichCard.Bullets(list.items + seg))
                } else {
                    flush()
                    out += Rich.Card(RichCard.Bullets(listOf(seg)))
                }
            }
            is Seg.Task -> {
                // Les caselles seguides (entre elles només hi ha salts de línia) fan una checklist.
                val prev = out.lastOrNull() as? Rich.Card
                val checks = prev?.card as? RichCard.Checks
                if (checks != null && run.all { it is Seg.Text && it.t.isBlank() }) {
                    run = mutableListOf()
                    out[out.size - 1] = Rich.Card(RichCard.Checks(checks.items + (seg.done to seg.inner)))
                } else {
                    flush()
                    out += Rich.Card(RichCard.Checks(listOf(seg.done to seg.inner)))
                }
            }
            else -> run += seg
        }
    }
    flush()
    return galleries(out)
}

/** Dues o més fotos seguides (sense text entremig) fan una galeria. */
private fun galleries(blocks: List<Rich>): List<Rich> {
    val out = mutableListOf<Rich>()
    var i = 0
    while (i < blocks.size) {
        var j = i
        while (j < blocks.size && blocks[j] is Rich.Image) j++
        if (j - i >= 2) {
            out += Rich.Card(RichCard.Gallery(blocks.subList(i, j).map { (it as Rich.Image).alt to it.url }))
            i = j
        } else {
            out += blocks[i]
            i++
        }
    }
    return out
}

/** L'accent tal qual no sempre es llegeix: en clar, un groc pàl·lid sobre
 *  blanc és invisible (s'enfosqueix); en fosc, un verd gairebé negre sobre
 *  bombolla fosca tampoc (s'aclareix cap al blanc). Pura: testejable. */
fun readableLink(accent: Color, dark: Boolean): Color {
    val lum = 0.2126f * accent.red + 0.7152f * accent.green + 0.0722f * accent.blue
    if (!dark && lum > 0.45f) return accent.copy(red = accent.red * 0.45f, green = accent.green * 0.45f, blue = accent.blue * 0.45f)
    if (dark && lum < 0.35f) {
        val k = 0.45f
        return accent.copy(red = 1 - (1 - accent.red) * k, green = 1 - (1 - accent.green) * k, blue = 1 - (1 - accent.blue) * k)
    }
    return accent
}

/** Render d'una llista de segments (nucli compartit). El color d'enllaç
 *  entra per paràmetre: la funció és pura (no composable) i Sea és temàtic. */
fun renderSegs(segs: List<Seg>, codeBg: Color, activity: Boolean = false, link: Color = LightPal.sea): AnnotatedString {
    return buildAnnotatedString {
        for (seg in segs) {
            when (seg) {
                is Seg.Text -> if (activity) {
                    withStyle(SpanStyle(fontStyle = androidx.compose.ui.text.font.FontStyle.Italic)) { append(seg.t) }
                } else append(seg.t)
                is Seg.Bold -> withStyle(SpanStyle(fontWeight = FontWeight.SemiBold)) { append(seg.t) }
                is Seg.Italic -> withStyle(SpanStyle(fontStyle = FontStyle.Italic)) { append(seg.t) }
                // Una mica més petit que el text: el monoespai de la mateixa mida
                // feia que una ruta dins d'una frase pesés més que la frase. El fons, a mitja
                // força: un span el pinta a tota l'alçada de la línia i a ple feia de bloc.
                is Seg.Code -> withStyle(SpanStyle(fontFamily = FontFamily.Monospace, background = codeBg.copy(alpha = codeBg.alpha * 0.55f), fontSize = 0.88.em)) {
                    append(seg.t)
                }
                is Seg.Block -> {
                    append("\n")
                    withStyle(SpanStyle(fontFamily = FontFamily.Monospace, background = codeBg)) {
                        append(seg.t.trimEnd())
                    }
                    append("\n")
                }
                is Seg.Heading -> {
                    val size = when (seg.level) {
                        1 -> 20.sp
                        2 -> 18.sp
                        else -> 16.sp
                    }
                    withStyle(SpanStyle(fontWeight = FontWeight.Bold, fontSize = size)) {
                        append(renderSegs(seg.inner, codeBg, activity, link).text)
                    }
                    // El salt el posa la línia següent: un de propi deixava
                    // una franja buida sota cada títol.
                }
                is Seg.Link -> {
                    pushStringAnnotation("URL", seg.url)
                    withStyle(SpanStyle(color = link, textDecoration = TextDecoration.Underline)) {
                        append(seg.label)
                    }
                    pop()
                }
                // Les imatges són bloc propi (Rich.Image); si n'arriba una
                // aquí (títol, cel·la), text pla amb l'alt.
                is Seg.Image -> append(seg.alt)
                is Seg.Table -> {
                    append("\n")
                    val head = seg.headers.joinToString(" | ")
                    withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { append(head) }
                    append("\n")
                    seg.rows.forEach { r -> append(r.joinToString(" | ") + "\n") }
                }
                // La targeta de resultat, en text pla: títol i files.
                is Seg.Result -> {
                    append("\n")
                    withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { append(seg.spec.title) }
                    append("\n")
                    seg.spec.rows.forEach { r -> append(listOf(r.lead, r.text, r.value).filter { it.isNotBlank() }.joinToString(" · ") + "\n") }
                }
                is Seg.Item -> {
                    append("  ".repeat(seg.level) + seg.marker.ifEmpty { "•" } + " ")
                    append(renderSegs(seg.inner, codeBg, activity, link))
                }
                is Seg.Task -> {
                    append(if (seg.done) "☑ " else "☐ ")
                    append(renderSegs(seg.inner, codeBg, activity, link).text)
                }
                // Recepta o pla en text pla: el títol i el que hi ha a dins.
                is Seg.Card -> {
                    append("\n")
                    when (val c = seg.card) {
                        is RichCard.Recipe -> {
                            withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { append(c.spec.title) }
                            append("\n")
                            c.spec.ingredients.forEach { append("• " + listOf(it.name, it.qty).filter { x -> x.isNotBlank() }.joinToString(" · ") + "\n") }
                            c.spec.steps.forEachIndexed { k, st -> append("${k + 1}. ${st.text}\n") }
                        }
                        is RichCard.Plan -> {
                            withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { append(c.spec.title) }
                            append("\n")
                            c.spec.items.forEach { append(listOf(it.time, it.title).filter { x -> x.isNotBlank() }.joinToString(" · ") + "\n") }
                        }
                        is RichCard.Route -> {
                            withStyle(SpanStyle(fontWeight = FontWeight.Bold)) { append(c.spec.from + " → " + c.spec.to) }
                            append(" · " + listOf(c.spec.depart + "–" + c.spec.arrive, c.spec.service, c.spec.price).filter { x -> x.isNotBlank() }.joinToString(" · ") + "\n")
                        }
                        else -> {}
                    }
                }
                // El gràfic és bloc propi (Rich.Chart); en text pla, resum.
                is Seg.Chart -> {
                    append("\n")
                    withStyle(SpanStyle(fontWeight = FontWeight.Bold)) {
                        append("📊 " + seg.spec.title.ifBlank { seg.spec.type })
                    }
                    append("\n")
                    seg.spec.series.forEach { s ->
                        append((if (s.name.isNotBlank()) s.name + ": " else "") + s.values.joinToString(", ", transform = ::fmtNum) + "\n")
                    }
                }
            }
        }
    }
}

private val blankLineRe = Regex("\\n[ \\t]*\\n\\s*")

/**
 * Un bloc de text partit pels seus paràgrafs (línia en blanc), sense els salts
 * de les vores: cada un es pinta com un bloc més de la resposta, amb el mateix
 * aire que una llista o el codi.
 */
fun mdParagraphs(segs: List<Seg>): List<List<Seg>> {
    // El text arriba a trossos (una línia, un salt): junts, una línia en blanc no queda partida entre dos.
    // Append each line once. Rebuilding the whole prefix per newline was
    // quadratic on long streamed replies.
    val merged = mutableListOf<Seg>()
    val run = StringBuilder()
    fun flushText() {
        if (run.isNotEmpty()) {
            merged += Seg.Text(run.toString())
            run.clear()
        }
    }
    for (seg in segs) {
        if (seg is Seg.Text) run.append(seg.t) else {
            flushText()
            merged += seg
        }
    }
    flushText()
    val out = mutableListOf(mutableListOf<Seg>())
    for (seg in merged) {
        if (seg !is Seg.Text) { out.last() += seg; continue }
        seg.t.split(blankLineRe).forEachIndexed { i, part ->
            if (i > 0) out += mutableListOf<Seg>()
            if (part.isNotEmpty()) out.last() += Seg.Text(part)
        }
    }
    return out.map { p ->
        p.mapIndexed { i, s ->
            if (s !is Seg.Text) s
            else Seg.Text(s.t.let { if (i == 0) it.trimStart('\n') else it }.let { if (i == p.lastIndex) it.trimEnd('\n') else it })
        }.filterNot { it is Seg.Text && it.t.isEmpty() }
    }.filter { it.isNotEmpty() }
}

/** Render clàssic des de text (negreta, codi, títols, enllaços, taules). */
fun renderMd(src: String, codeBg: Color, activity: Boolean = false): AnnotatedString {
    return renderSegs(splitMd(src), codeBg, activity)
}

/**
 * Blocs d'un missatge amb cau global (LRU, 256 entrades): parsejar el mateix
 * text a cada recomposició (i a cada token del streaming, i en tornar a la
 * pantalla) era el que feia l'scroll a salts. El parse és determinista, així
 * que compartir-lo entre bombolles i pantalles és segur. Pura: testejable.
 */
private val mdBlocksCache = object : LinkedHashMap<String, List<Rich>>(128, 0.75f, true) {
    override fun removeEldestEntry(eldest: MutableMap.MutableEntry<String, List<Rich>>?): Boolean = size > 256
}

fun richBlocks(src: String): List<Rich> = synchronized(mdBlocksCache) {
    mdBlocksCache[src] ?: withKeep(src).also { mdBlocksCache[src] = it }
}

/**
 * El mateix, sense passar per la memòria cau: per al text que encara s'escriu.
 * Cada prefix del streaming hi entrava com a entrada pròpia i una resposta
 * llarga n'expulsava tots els missatges acabats (i en tornar amunt calia
 * tornar-los a analitzar, que és just el sotrac que la memòria evita).
 */
fun richBlocksLive(src: String): List<Rich> = withKeep(src, streaming = true)

/**
 * La proposta de desar (```gregal-keep {"title","kind"}```, CardsGuide de
 * winds.go; md.js al web) no és text de la resposta: surt de la marca i, si
 * s'entén, és un bloc al final. Les línies en blanc del davant se'n van amb
 * ella perquè el que es desa sigui la resposta tal com era.
 */
// El JSON pot venir en diverses línies: abans només es reconeixia en una i la resta es veia en cru.
private val keepRe = Regex("\\n*[ \\t]*```gregal-keep\\s*([^`]*?)\\s*```[ \\t]*")
private val keepKinds = setOf("recipe", "tip", "plan", "route", "compare", "facts", "result", "chart", "web", "text")

fun withoutKeep(md: String): String = keepRe.replace(md, "")

private fun withKeep(src: String, streaming: Boolean = false): List<Rich> {
    val keep = keepRe.findAll(src).mapNotNull { m ->
        val o = runCatching { org.json.JSONObject(m.groupValues[1].trim()) }.getOrNull() ?: return@mapNotNull null
        val title = o.optString("title").trim()
        if (title.isEmpty()) null else Rich.Keep(title, o.optString("kind").takeIf { it in keepKinds } ?: "auto")
    }.lastOrNull()
    val blocks = groupRich(splitMd(withoutKeep(src), streaming))
    return if (keep == null) blocks else blocks + keep
}

/** Quantes entrades hi ha a la cau (només tests). */
internal fun richBlocksCached(): Int = synchronized(mdBlocksCache) { mdBlocksCache.size }
