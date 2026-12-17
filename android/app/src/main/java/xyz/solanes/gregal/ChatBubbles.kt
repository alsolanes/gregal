package xyz.solanes.gregal

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.core.spring
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.rememberScrollState
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.layout.positionInRoot
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.Share
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Groups
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Air
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.CleaningServices
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Diversity3
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.rounded.Terminal
import androidx.compose.material.icons.rounded.Tune
import androidx.compose.material.icons.rounded.Warning
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Close
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.platform.testTag
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material.icons.rounded.StarBorder
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.FolderShared
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.window.DialogProperties
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.text.ClickableText
import androidx.compose.foundation.gestures.scrollBy
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.ui.layout.layout
import androidx.compose.ui.graphics.graphicsLayer
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.compositeOver
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.zIndex
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.sp

/** Desplegable de @mencions: cares candidates sobre el camp de text.
 *  Compartit pel xat directe i la rotllana. */
@Composable
internal fun MentionSuggestions(lang: String, q: MentionQuery, accent: Color, onPick: (Wind) -> Unit) {
    Row(
        Modifier.fillMaxWidth().horizontalScroll(rememberScrollState())
            .padding(horizontal = 12.dp, vertical = 4.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        q.cands.take(6).forEach { w ->
            Surface(
                shape = RoundedCornerShape(999.dp),
                color = accent.copy(alpha = 0.12f),
                modifier = Modifier.clip(RoundedCornerShape(999.dp)).clickable { onPick(w) }
                    .semantics { contentDescription = tr(lang, "app.vents.mentionPick", w.name) },
            ) {
                Row(
                    Modifier.padding(horizontal = 10.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    WindFace(size = 22, accent = Color(w.argb), style = w.faceStyle)
                    Text("@" + w.name, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold, color = Ink)
                }
            }
        }
    }
}

/** Bytes d'una foto penjada al servidor (id de la pujada), amb la clau. */
internal fun gregalImageBytes(ctx: android.content.Context, id: String): ByteArray? = try {
    if (id.isBlank()) null else {
        val p = ctx.getSharedPreferences("gregal", android.content.Context.MODE_PRIVATE)
        val token = p.getString("token", "").orEmpty()
        val host = p.getString("host", "").orEmpty()
        val port = p.getString("port", "8097").orEmpty()
        if (token.isBlank() || host.isBlank()) null
        else GregalApi(baseUrlOf(host, port), token).officeDownload(id)
    }
} catch (_: Exception) { null }

/** Bitmap del xat a partir dels bytes, reduït a 1024 px de costat com a màxim. */
internal fun decodeChatBytes(bytes: ByteArray?): ImageBitmap? {
    if (bytes == null || bytes.isEmpty() || bytes.size > 12 * 1024 * 1024) return null
    return try {
        val probe = android.graphics.BitmapFactory.Options()
        probe.inJustDecodeBounds = true
        android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size, probe)
        var sample = 1
        while (maxOf(probe.outWidth, probe.outHeight) / sample > 1024) sample *= 2
        val opts = android.graphics.BitmapFactory.Options()
        opts.inSampleSize = sample
        android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size, opts)?.asImageBitmap()
    } catch (_: Exception) { null }
}

/** Memòria d'imatges del xat (http): evita tornar a baixar en recomposar. */
private val chatImageCache = object : LinkedHashMap<String, ImageBitmap>(32, 0.75f, true) {
    override fun removeEldestEntry(eldest: MutableMap.MutableEntry<String, ImageBitmap>?) = size > 20
}

/** Baixa i redueix una imatge web per al xat (màx 1024px, 8MB). Blocant:
 *  cridar en IO. Només http(s); tota la resta, null. */
private fun loadChatBitmap(url: String): ImageBitmap? {
    if (!url.startsWith("http://") && !url.startsWith("https://")) return null
    // Dos intents: un tall de xarxa d'un moment no ha de deixar la foto fora.
    repeat(2) { attempt ->
        val bytes = fetchChatImageBytes(url)
        if (bytes != null) return decodeChatBytes(bytes)
        if (attempt == 0) Thread.sleep(400)
    }
    return null
}

/** Baixa els bytes d'una imatge web com ho faria un navegador: segueix
 *  redireccions (també de http a https, que HttpURLConnection no fa sol),
 *  demana una imatge i diu qui és. Abans, una redirecció o un servidor
 *  exigent deixaven l'adreça en lloc de la foto. Blocant: cridar en IO. */
internal fun fetchChatImageBytes(start: String, maxBytes: Int = 12 * 1024 * 1024): ByteArray? {
    var url = start
    repeat(5) {
        val conn = try { java.net.URL(url).openConnection() as java.net.HttpURLConnection } catch (_: Exception) { return null }
        try {
            conn.connectTimeout = 8000
            conn.readTimeout = 10000
            conn.instanceFollowRedirects = false
            conn.setRequestProperty("User-Agent", "Gregal (Android; +https://github.com/alsolanes/gregal)")
            conn.setRequestProperty("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
            val code = conn.responseCode
            if (code in 300..399) {
                val next = conn.getHeaderField("Location") ?: return null
                url = java.net.URL(java.net.URL(url), next).toString()
                if (!url.startsWith("http://") && !url.startsWith("https://")) return null
                return@repeat
            }
            if (code !in 200..299) return null
            if (conn.contentLength > maxBytes) return null
            val bytes = conn.inputStream.use { it.readBytes() }
            return if (bytes.isEmpty() || bytes.size > maxBytes) null else bytes
        } catch (_: Exception) {
            return null
        } finally {
            conn.disconnect()
        }
    }
    return null
}

/** Imatge d'un missatge (estil Redde: el vent t'envia fitxers al xat).
 *  Placeholder → foto (toc = visor). Si no es pot baixar, no hi és: com a
 *  l'escriptori, millor res que l'adreça en cru enmig del text. */
@Composable
internal fun MdImage(url: String, alt: String, link: Color, lang: String) {
    val (bmp, failed) = rememberChatImage(url)
    when {
        bmp != null -> ChatImageFrame(bmp, url, alt, lang)
        failed -> {}
        else -> Surface(
            color = CodeDark, shape = RoundedCornerShape(12.dp),
            modifier = Modifier.fillMaxWidth().height(160.dp),
        ) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(Modifier.size(24.dp), strokeWidth = 2.dp, color = link)
            }
        }
    }
}

/** Baixa una imatge del xat (web, foto penjada o d'un vent) amb la memòria
 *  compartida. Torna (bitmap o null, ha fallat). Ho fan servir el markdown i
 *  les targetes riques (RichCards.kt). */
@Composable
internal fun rememberChatImage(url: String): Pair<ImageBitmap?, Boolean> {
    var bmp by remember(url) { mutableStateOf(chatImageCache[url]) }
    var failed by remember(url) { mutableStateOf(false) }
    val ctx = LocalContext.current
    LaunchedEffect(url) {
        if (bmp == null && !failed) {
            val got = withContext(Dispatchers.IO) {
                // «gregal-image:<id>» és una foto que has penjat tu al servidor:
                // es baixa amb la clau, com els documents.
                if (url.startsWith("gregal-image:")) {
                    decodeChatBytes(gregalImageBytes(ctx, url.removePrefix("gregal-image:")))
                } else if (isWindImageUrl(url)) {
                    // Una imatge que ha fet un vent: també es baixa amb la clau.
                    decodeChatBytes(windImageBytes(ctx, url))
                } else {
                    // Una foto que el vent t'ha enviat (/f/… del servidor) pot dir
                    // 127.0.0.1: des del mòbil, es baixa del servidor de l'app.
                    loadChatBitmap(WebPreviewLogic.serverLink(url, WebPreviewLogic.serverBase(ctx)))
                }
            }
            if (got != null) {
                synchronized(chatImageCache) { chatImageCache[url] = got }
                bmp = got
            } else failed = true
        }
    }
    return bmp to failed
}

/**
 * Xat encara buit: cara gran contenta + títol + pista, en comptes d'una
 * línia grisa. La cara entra per slot: un vent sol o la pila de la rotllana.
 */
@Composable
internal fun ChatEmptyState(face: @Composable () -> Unit, title: String, hint: String,
    suggestions: List<String> = emptyList(), onPick: (String) -> Unit = {}) {
    Column(
        Modifier.fillMaxWidth().padding(vertical = 36.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        BubbleIn("empty-face") { face() }
        Text(title, fontSize = GregalSize.large, fontWeight = FontWeight.ExtraBold, color = Ink, textAlign = TextAlign.Center)
        Text(hint, fontSize = GregalSize.small, color = Muted, textAlign = TextAlign.Center, modifier = Modifier.padding(horizontal = 40.dp))
        if (suggestions.isNotEmpty()) {
            Spacer(Modifier.height(6.dp))
            suggestions.forEach { q ->
                Surface(onClick = { onPick(q) }, shape = RoundedCornerShape(18.dp), color = SuperficieAlta.copy(alpha = 0.55f),
                    border = androidx.compose.foundation.BorderStroke(1.dp, Line), modifier = Modifier.padding(horizontal = 28.dp).fillMaxWidth()) {
                    Text(q, color = Ink, fontSize = GregalSize.body, modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp))
                }
            }
        }
    }
}

/** Primeres frases suggerides per a un xat buit, segons l'ofici del vent. */
internal fun windStarters(lang: String, specialty: String): List<String> {
    val ca = lang == "ca"
    return when (specialty) {
        "shopping" -> if (ca) listOf("Compara’m dos mòbils per menys de 400 €", "Quina cafetera em convé per a dues persones?", "Avisa’m si baixa de preu una cosa que vull")
            else listOf("Compare two phones under €400 for me", "Which coffee maker suits two people?", "Tell me if something I want drops in price")
        "books" -> if (ca) listOf("Recomana’m una novel·la per a aquest cap de setmana", "Un llibre com l’últim que m’ha agradat", "Què val la pena llegir aquest any?")
            else listOf("Recommend a novel for this weekend", "A book like the last one I loved", "What is worth reading this year?")
        "sports" -> if (ca) listOf("Quan juga el meu equip?", "Com va quedar el partit d’ahir?", "Fes-me un resum de la jornada")
            else listOf("When does my team play next?", "How did yesterday’s match end?", "Give me a round-up of the matchday")
        "music" -> if (ca) listOf("Descobreix-me música nova com la que escolto", "Quins concerts hi ha aquest mes a prop?", "Fes-me una llista per cuinar")
            else listOf("Find me new music like what I listen to", "Which concerts are near me this month?", "Make me a playlist for cooking")
        "organisation" -> if (ca) listOf("Recorda’m demà a les 9 que truqui al metge", "Organitza’m la setmana", "Fes-me una llista de la compra")
            else listOf("Remind me tomorrow at 9 to call the doctor", "Plan my week", "Make me a shopping list")
        else -> if (ca) listOf("Què em proposes per avui?", "Explica’m alguna cosa interessant del que t’agrada", "Recorda’m d’aquí a una hora que faci un descans")
            else listOf("What do you suggest for today?", "Tell me something interesting about what you love", "Remind me in an hour to take a break")
    }
}

/**
 * Entrada d'una bombolla nova: fos i una molla d'escala des de la cantonada
 * de qui parla (sense lliscar), perquè l'ítem ocupa l'alçada des del primer
 * fotograma i l'auto-scroll no es desquadra; l'escala és a la capa.
 * La clau és estable per posició (NO pel text): si no, cada token del
 * streaming la reiniciava i la bombolla parpellejava.
 */
@Composable
internal fun BubbleIn(key: String, animate: Boolean = true, mine: Boolean = false, content: @Composable () -> Unit) {
    // Només anima els missatges nous en directe: en obrir el xat tot
    // apareix de cop (si no, cada bombolla fa fade una per una i es veu
    // lent i lleig mentre la llista es posiciona).
    if (!windMotionEnabled() || !animate) {
        content()
        return
    }
    // A la capa, sense AnimatedVisibility: aquesta no pintava res el primer fotograma (alçada
    // zero) i la fila creixia al segon. La teva es veu de seguida (mig opaca, sencera en 90 ms):
    // amb un fos de 200 ms des de zero, el que acabes d'enviar trigava a sortir.
    // Només entra un cop: en tornar a la vista en desplaçar-te, ja hi és (abans tornava a fer el fos).
    val seen = rememberSaveable(key) { mutableStateOf(false) }
    val pop = remember(key) { androidx.compose.animation.core.Animatable(if (seen.value) 1f else 0f) }
    val fade = remember(key) { androidx.compose.animation.core.Animatable(if (seen.value) 1f else if (mine) .6f else 0f) }
    LaunchedEffect(key) {
        if (seen.value) return@LaunchedEffect
        seen.value = true
        launch { fade.animateTo(1f, tween(if (mine) 90 else 200)) }
        pop.animateTo(1f, androidx.compose.animation.core.spring(dampingRatio = .62f, stiffness = 900f))
    }
    Box(Modifier.graphicsLayer {
        alpha = fade.value
        val scale = .86f + .14f * pop.value
        scaleX = scale
        scaleY = scale
        transformOrigin = androidx.compose.ui.graphics.TransformOrigin(if (mine) 1f else 0f, 1f)
    }) { content() }
}
@OptIn(ExperimentalFoundationApi::class)
@Composable
internal fun WindBubble(raw: GregalViewModel.PetMsg, accent: Color, lang: String = "ca", speaker: Wind? = null,
    speakerName: String = "", onSpeakerClick: (() -> Unit)? = null, indent: Dp = 0.dp,
    onCopy: (() -> Unit)? = null, onContinue: (() -> Unit)? = null,
    onRetry: (() -> Unit)? = null, onTransfer: (() -> Unit)? = null,
    /** Avís opcional en copiar un enllaç (p. ex. «Enllaç copiat»). */
    onCopied: (() -> Unit)? = null,
    /** El botó «Copia» de sota la resposta; sense, no surt. */
    onCopyText: (() -> Unit)? = null,
    /** Missatge a la cua sense connexió: treu-lo abans que surti. */
    onDiscard: (() -> Unit)? = null,
    /** Última bombolla de la seva ratxa (abans hi anava la cua; ara totes tenen la mateixa forma). */
    tail: Boolean = true,
    /** L'hora (i l'altaveu) només una vegada per ratxa: a l'última. */
    showMeta: Boolean = true,
    /** Per desar la resposta des del xip de proposta del vent; sense, el xip no surt. */
    vm: GregalViewModel? = null) {
    // El bloc ```choices són botons de resposta ràpida, no text de la bombolla.
    val m = remember(raw) { if (raw.from == "user") raw else raw.copy(text = windVisibleText(raw.text, raw.streaming)) }
    val mine = m.from == "user"
    if (m.kind == "error") {
        // Un torn que no ha arribat el diu el vent, al fil (128 al web): «No he pogut arribar-hi»,
        // el motiu en petit i com tornar-hi (el mateix text o continuar al servidor).
        val card = RoundedCornerShape(18.dp)
        Surface(color = Red.copy(alpha = 0.05f), shape = card,
            border = androidx.compose.foundation.BorderStroke(1.dp, Red.copy(alpha = 0.16f).compositeOver(Line)),
            modifier = Modifier.padding(vertical = 4.dp).widthIn(max = GregalChat.readingMax).testTag("wind-failed")) {
            Column(Modifier.padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 14.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Icon(Icons.Rounded.Warning, contentDescription = null, tint = Red, modifier = Modifier.size(18.dp))
                    Text(tr(lang, "app.vents.failedSay"), color = Ink, style = GregalType.chatBody)
                }
                Text(m.text, color = Muted, fontSize = GregalSize.small, lineHeight = 19.sp)
                if (onRetry != null || onTransfer != null) {
                    Row(Modifier.padding(top = 8.dp), horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) {
                        if (onRetry != null) Surface(onClick = onRetry, shape = GregalShape.pill, color = accent.copy(alpha = .14f),
                            border = androidx.compose.foundation.BorderStroke(1.dp, androidx.compose.ui.graphics.lerp(Line, accent, .5f))) {
                            Text(tr(lang, "app.vents.retry"), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold,
                                modifier = Modifier.padding(horizontal = 14.dp, vertical = 6.dp))
                        }
                        if (onTransfer != null) TextButton(onClick = onTransfer) {
                            Text(tr(lang, "app.vents.transferToServer"), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold)
                        }
                    }
                }
            }
        }
        return
    }
    val displayName = speakerName.ifBlank { speaker?.name.orEmpty() }
    // La teva, una bombolla discreta (les respostes ja no en porten): un vel de tinta,
    // perquè la superfície alta en fosc gairebé no es distingia del fons del xat.
    // Amb fons (WindChatLook.kt) la bombolla es fa opaca perquè el text no hi competeixi;
    // «Del color del vent» la tenyeix amb el seu color.
    val look = LocalChatLook.current
    val onWall = LocalChatOnWallpaper.current
    val bodyStyle = chatBodyStyle()
    val ownBackground = LocalPal.current.let { pal ->
        val veil = pal.ink.copy(alpha = if (pal.dark) .10f else .06f)
        when {
            look.bubbles == "color" && accent != Color.Unspecified -> windBubbleColor(accent, if (onWall) pal.surface else pal.page)
            onWall -> veil.compositeOver(pal.surface)
            else -> veil
        }
    }
    val ownText = Ink
    // L'hora arriba del backend en segons Unix; els missatges creats en aquesta
    // sessió (enviats per l'app) són en millis. Unificat a millis una sola volta.
    val tsMillis = remember(m.ts) { if (m.ts > 10_000_000_000L) m.ts else m.ts * 1000L }
    val receipt = remember(tsMillis, lang) {
        if (tsMillis > 0L) java.text.SimpleDateFormat("HH:mm", java.util.Locale.getDefault())
            .format(java.util.Date(tsMillis)) else ""
    }
    if (mine) {
        Column(Modifier.fillMaxWidth().padding(start = indent), horizontalAlignment = Alignment.End) {
            // Ample màxim 78 %: el Box el limita i la bombolla s'hi arrauleix a la dreta.
            Box(Modifier.fillMaxWidth(GregalChat.userWidth), contentAlignment = Alignment.CenterEnd) {
            Surface(
                shape = GregalShape.bubble,
                color = ownBackground,
                shadowElevation = 0.dp,
                // Prémer llarg copia el missatge en text pla (sense marques).
                modifier = Modifier.combinedClickable(
                    onClick = {}, onLongClick = { onCopy?.invoke() },
                ),
            ) {
                // Les fotos que envies tu també s'han de veure: amb text pla
                // sortia «![foto](gregal-image:…)» en lloc de la foto.
                val ownImages = remember(m.text) { richBlocks(m.text).filterIsInstance<Rich.Image>() }
                val ownText2 = remember(m.text) { stripMarkdownImages(m.text) }
                Column(
                    Modifier.padding(horizontal = GregalChat.bubblePadH, vertical = GregalChat.bubblePadV),
                    verticalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    for (img in ownImages) MdImage(img.url, img.alt, ownText, lang)
                    // Les adreces que escrius tu també s'obren d'un toc (com les del vent); sense cap
                    // adreça, el text tal qual, i prémer llarg el continua copiant.
                    val ownLinks = remember(ownText2, ownText) {
                        val segs = parseInline(ownText2)
                        if (segs.none { it is Seg.Link }) null else renderSegs(segs, ownText.copy(alpha = 0.12f), link = ownText)
                    }
                    val ownUri = LocalUriHandler.current
                    if (ownLinks != null) ClickableText(ownLinks, style = bodyStyle.copy(color = ownText),
                        modifier = Modifier.testTag("own-links"),
                        onClick = { off -> ownLinks.getStringAnnotations("URL", off, off).firstOrNull()?.let { runCatching { ownUri.openUri(it.item) } } })
                    else if (ownText2.isNotBlank()) Text(ownText2, style = bodyStyle, color = ownText)
                }
            }
            }
            // Rebut d'hora com el dots («Read 2:59 PM»): només als enviats
            // en aquesta sessió (l'historial antic no porta hora).
            if (m.kind == "queued") {
                // Escrit sense connexió: surt sol quan el servidor torni.
                Row(Modifier.padding(top = 2.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("⏳ " + tr(lang, "app.offline.pending"), fontSize = GregalSize.label, color = Sand)
                    // Un toc de debò (abans era la mida de la lletra, uns 16 dp).
                    if (onDiscard != null) Text(tr(lang, "app.offline.discard"), fontSize = GregalSize.caption, color = Ink.copy(alpha = 0.7f),
                        fontWeight = FontWeight.SemiBold, modifier = Modifier.clip(GregalShape.xs).clickable(onClick = onDiscard)
                            .padding(horizontal = 10.dp, vertical = 12.dp).testTag("discard-queued"))
                }
            } else if (m.kind.startsWith("steer")) {
                val note = when (m.kind) {
                    "steer_sending" -> if (lang == "en") "Sending…" else "S’està enviant…"
                    "steer_waiting" -> if (lang == "en") "Will send when this task ends" else "S’enviarà quan acabi la tasca"
                    "steer_uncertain" -> if (lang == "en") "Delivery unconfirmed. Not sent again." else "Sense confirmació de lliurament. No s’ha reenviat."
                    else -> if (lang == "en") "Added to the current task" else "Afegit a la tasca en curs"
                }
                Text("↳ " + note, style = GregalType.chatMeta,
                    color = if (m.kind == "steer_uncertain") WaitAmber else Muted,
                    modifier = Modifier.padding(top = 3.dp, end = 4.dp).testTag("steer-tag"))
            } else if (receipt.isNotEmpty() && showMeta) {
                Text(receipt, style = GregalType.chatMeta, color = Muted,
                    modifier = Modifier.padding(top = 3.dp, end = 4.dp))
            }
        }
        return
    }
    // Bombolla o superfície de lectura (regla pura a ChatThread.kt): les
    // respostes curtes van en bombolla suau com a qualsevol missatgeria; les
    // taules, el codi i les respostes llargues, a tot l'ample i sense caixa,
    // que dins d'una bombolla quedaven estretes i feixugues.
    // El text arriba a salts; es revela de forma contínua perquè la bombolla creixi suau.
    // Lletra a lletra (LiveText.kt): amb el tall a paraules senceres, una paraula
    // llarga o codi quedava quiet i saltava de cop.
    val shownText = rememberLiveText(m.text, m.streaming)
    // Blocs estables, un per paràgraf (com es pinta aquí): el que ja s'ha vist
    // no es refà mentre només creix l'últim paràgraf.
    val blocks = rememberLiveParagraphs(shownText, m.streaming)
    // Sempre superfície de lectura (sense bombolla): decidir-ho pel text feia que
    // la resposta nasqués en bombolla i, en passar de 900 caràcters o en arribar
    // una taula/codi, perdés la bombolla i canviés d'ample i de color a mig stream.
    val reading = true
    Row(
        Modifier.fillMaxWidth().padding(start = indent),
        horizontalArrangement = Arrangement.Start,
    ) {
        Box(
            if (reading) Modifier.fillMaxWidth()
            else Modifier.fillMaxWidth(GregalChat.assistantWidth).widthIn(max = GregalChat.assistantMax),
            contentAlignment = Alignment.CenterStart,
        ) {
            val dark = LocalPal.current.dark
            Surface(
                shape = GregalShape.bubble,
                // Damunt d'un fons, la resposta porta una làmina de la superfície: es llegeix sempre.
                color = if (onWall) Superficie.copy(alpha = .92f) else if (reading) Color.Transparent else SuperficieAlta,
                shadowElevation = 0.dp,
                // Prémer llarg copia la resposta en text pla (sense marques).
                // Sense animateContentSize en directe: cada línia nova rellançava
                // l'animació i retallava el text per baix, i amb el seguiment del
                // final tota la resposta pujava a esgraons a 30 Hz (el tremolor).
                modifier = (if (reading) Modifier.fillMaxWidth().widthIn(max = GregalChat.readingMax) else Modifier)
                    .combinedClickable(
                    onClick = {}, onLongClick = { onCopy?.invoke() },
                ),
            ) {
                val uri = LocalUriHandler.current
                val linkCtx = LocalContext.current
                // Color d'enllaç llegible + blocs parsejats: tot amb remember perquè
                // no es recalculi a cada recomposició (streaming, scroll, teclat).
                // El parse viu a més en cau global: en tornar a la pantalla no se'n
                // refà ni un.
                val link = remember(accent, dark) { readableLink(accent, dark) }
                // El codi en línia, dins la bombolla (que ja és surfaceHi), sobre la superfície.
                val codeBg = if (reading) CodeDark else Superficie
                Column(
                    if (reading && !onWall) Modifier.padding(horizontal = 6.dp, vertical = 6.dp)
                    else Modifier.padding(horizontal = GregalChat.bubblePadH, vertical = GregalChat.bubblePadV),
                    verticalArrangement = Arrangement.spacedBy(GregalChat.blockGap)) {
                    if (displayName.isNotBlank()) WindByline(displayName, accent, speaker, onSpeakerClick)
                    // En directe el markdown parcial es trencaria: text pla net
                    // (sense marques crues) fins al done. El cursor que
                    // pampallugueja diu «ho està escrivint ara».
                    // En directe es pinta igual que acabat (sense cau: cada prefix és
                    // nou). Abans era text pla fins al done i, en canviar a
                    // markdown, títols, llistes i taules saltaven de mida de cop.
                    if (m.streaming && shownText.isBlank()) TypingCursor(accent)
                    // Prémer llarg el text el selecciona per copiar-ne un tros, com a qualsevol app de
                    // missatges; abans obria Comparteix i no es podia triar res (Comparteix és a sota).
                    androidx.compose.foundation.text.selection.SelectionContainer { Column(verticalArrangement = Arrangement.spacedBy(GregalChat.blockGap)) { for (b in blocks) {
                        when (b) {
                            // Cada paràgraf és un bloc: una línia en blanc sencera feia més aire que entre una llista i el codi.
                            // El bloc ja és un sol paràgraf (rememberLiveParagraphs).
                            is Rich.Inline -> remember(b, link, codeBg) { renderSegs(b.segs, codeBg, link = link) }.let { rich ->
                                ClickableText(
                                    rich,
                                    style = MaterialTheme.typography.bodyMedium.merge(bodyStyle).copy(color = Tinta),
                                    onClick = { off ->
                                        rich.getStringAnnotations("URL", off, off).firstOrNull()?.let {
                                            runCatching { uri.openUri(WebPreviewLogic.serverLink(it.item, WebPreviewLogic.serverBase(linkCtx))) }
                                        }
                                    },
                                )
                            }
                            is Rich.Code -> if (WebPreviewLogic.kind(b.lang, b.code).isNotEmpty()) CodePreviewBlock(WebPreviewLogic.kind(b.lang, b.code), b.code, lang) else CopyableCode(b.code, lang, dark)
                            // Cada bloc va amb la seva clau: en créixer l'últim, els
                            // altres no es tornen a compondre ni a mesurar.
                            is Rich.Table -> key(b) { MdTable(b.headers, b.rows, lang) }
                            is Rich.Result -> key(b) { GregalResultCard(b.spec, if (accent != Color.Unspecified) accent else Sea, lang, tsMillis) }
                            is Rich.Chart -> key(b) { ChartBlock(b.spec, accent, dark) }
                            is Rich.Card -> key(b) { RichCardBlock(b.card, if (accent != Color.Unspecified) accent else Sea, lang) }
                            is Rich.Image -> key(b) { MdImage(b.url, b.alt, link, lang) }
                            is Rich.Keep -> if (vm != null && !m.streaming) key(b) { KeepChip(vm, lang, m.text, b, link) }
                        }
                    }
                    } }
                    if (m.streaming && shownText.isNotBlank()) TypingCursor(accent)
                    // Enllaços del missatge com a pastilles per copiar d'un toc:
                    // al mòbil, obrir-los al navegador és fàcil; copiar-los, no.
                    if (!m.streaming) MessageLinks(lang, m.text, link, onCopied = onCopied)
                    // Parcial: el vent s'ha quedat a mitges (pressupost exhaurit).
                    // El botó reprèn la resposta pel mateix fil, sense preguntar.
                    if (onContinue != null && m.parcial && !m.streaming) {
                        TextButton(onClick = onContinue, contentPadding = PaddingValues(0.dp)) {
                            Text(tr(lang, "app.vents.continue"), color = link,
                                fontSize = GregalSize.small, fontWeight = FontWeight.Bold)
                        }
                    }
                    // Hora de la bombolla: tot missatge durador en porta una;
                    // els antics (ts=0) i els que estan en directe, no.
                    // L'hora i l'altaveu per escoltar la resposta (com els grans assistents).
                    if (!m.streaming && showMeta) Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(top = 2.dp)) {
                        if (tsMillis > 0L) Text(receipt, style = GregalType.chatMeta, color = Muted)
                        Spacer(Modifier.weight(1f, fill = false).widthIn(min = 8.dp))
                        // Copia d'un toc, a la vista: abans només s'hi arribava prement llarg i triant-ho a Comparteix.
                        if (onCopyText != null) IconButton(onClick = onCopyText, modifier = Modifier.size(36.dp).testTag("copy-reply")) {
                            Icon(androidx.compose.material.icons.Icons.Rounded.ContentCopy, contentDescription = tr(lang, "app.vents.copy"),
                                tint = Tinta.copy(alpha = 0.32f), modifier = Modifier.size(18.dp))
                        }
                        if (onCopyText != null && onCopy != null) IconButton(onClick = onCopy, modifier = Modifier.size(36.dp).testTag("share-reply")) {
                            Icon(androidx.compose.material.icons.Icons.Rounded.Share, contentDescription = tr(lang, "app.vents.share"),
                                tint = Tinta.copy(alpha = 0.32f), modifier = Modifier.size(18.dp))
                        }
                        ReadAloudButton("msg:" + m.ts + ":" + m.text.hashCode(), m.text, lang, Tinta.copy(alpha = 0.32f))
                    }
                }
            }

        }
    }
}

/**
 * La conversa d'un avís (o d'un enllaç) que encara no és a la llista: abans deia «Esperant les dades»
 * per sempre i «Recarrega» no feia res que es veiés (ni tornava a demanar les converses compartides).
 * Ara ho torna a demanar tot sol, i si al cap d'uns segons no hi és, ho diu clar: sol ser una
 * conversa de l'altre lloc (aquest mòbil o el servidor) o una que ja no existeix.
 */
@Composable
internal fun MissingConversation(vm: GregalViewModel, lang: String, key: String) {
    val en = lang == "en"
    var tries by remember(key) { mutableIntStateOf(0) }
    var waiting by remember(key) { mutableStateOf(true) }
    val conn by vm.conn.collectAsState()
    LaunchedEffect(key, tries) {
        waiting = true
        vm.loadWinds(); vm.loadRotllanes()
        if (key.startsWith("shared:") && conn.host.isNotBlank()) runCatching { SharedChatsStore.refresh(conn.api()) }
        kotlinx.coroutines.delay(5_000)
        waiting = false
    }
    Column(Modifier.fillMaxSize().background(Pagina).padding(20.dp).testTag("missing-conversation"), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        TextButton(onClick = { vm.openVentsChat(null) }) { Text(tr(lang, "app.vents.back")) }
        if (waiting) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                CircularProgressIndicator(Modifier.size(18.dp), strokeWidth = 2.dp)
                Text(if (en) "Opening the conversation…" else "Obrint la conversa…", color = Ink)
            }
        } else {
            Text(if (en) "This conversation isn't here" else "Aquesta conversa no és aquí", color = Ink, fontWeight = FontWeight.SemiBold)
            Text(if (en) (if (conn.local) "It may be on your server: open it from there, or switch in Settings. Nothing was sent again." else "It may be on this phone, or it no longer exists. Nothing was sent again.")
                else (if (conn.local) "Potser és al servidor: obre-la des d'allà o canvia-hi a Configuració. No s'ha tornat a enviar res." else "Potser és en aquest mòbil, o ja no existeix. No s'ha tornat a enviar res."),
                color = Muted, fontSize = GregalSize.small)
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Button(onClick = { vm.openVentsChat(null) }) { Text(if (en) "Back to Vents" else "Torna als Vents") }
                OutlinedButton(onClick = { tries++ }, modifier = Modifier.testTag("missing-retry")) { Text(if (en) "Try again" else "Torna-ho a provar") }
            }
        }
    }
}

/** Avatar pixel-art 16x16 d'una mascota, dibuixat amb Canvas (PICO-8). */
@Composable
fun PetAvatar(petId: String, size: Int = 48) {
    val grid = remember(petId) { PetAvatars.grid(petId) }
    val px = remember(petId) { PetAvatars.pixels(grid) }
    Canvas(Modifier.size(size.dp)) {
        val cell = this.size.width / 16f
        for (y in 0 until 16) {
            for (x in 0 until 16) {
                drawRect(
                    color = Color(px[y][x]),
                    topLeft = Offset(x * cell, y * cell),
                    size = Size(cell, cell),
                )
            }
        }
    }
}


/** Icona del calaix: la carona del vent actiu (o un vent genèric). */
@Composable
fun DrawerWindIcon(vm: GregalViewModel) {
    val winds by vm.winds.collectAsState()
    val active by vm.activeWind.collectAsState()
    val wind = active ?: winds.firstOrNull()
    if (wind != null) {
        WindFace(size = 24, accent = Color(wind.argb), style = wind.faceStyle)
    } else {
        Icon(Icons.Rounded.AutoAwesome, null)
    }
}

/**
 * «Convoca una colla»: escrius l'encàrrec, Gregal proposa qui el pot fer (els
 * vents que ja hi encaixen i especialistes nous amb el seu color i ofici) i,
 * en acceptar, s'obre la rotllana on en parlen i després el fan.
 */
@Composable
internal fun CrewSheet(vm: GregalViewModel, lang: String, ui: GregalViewModel.CrewUi, winds: List<Wind>) {
    var task by remember(ui.task) { mutableStateOf(ui.task) }
    GregalDialog(onDismissRequest = { if (!ui.starting) vm.closeCrew() }, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(shape = RoundedCornerShape(28.dp), color = Superficie, modifier = Modifier.fillMaxWidth().padding(16.dp)) {
            Column(Modifier.verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(tr(lang, "app.crew.title"), color = Ink, fontSize = GregalSize.title, fontWeight = FontWeight.Bold)
                Text(tr(lang, "app.crew.intro"), color = Muted, fontSize = GregalSize.small, lineHeight = 19.sp)
                OutlinedTextField(task, { task = it }, enabled = !ui.loading && !ui.starting,
                    placeholder = { Text(tr(lang, "app.crew.hint"), color = Faint) }, minLines = 2, maxLines = 5,
                    shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth())
                val p = ui.proposal
                if (p == null) {
                    if (ui.loading) Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        TypingDots(Sea); Text(tr(lang, "app.crew.thinking"), color = Muted, fontSize = GregalSize.small)
                    }
                    if (ui.error) CrewError(lang, ui.errorText)
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp), modifier = Modifier.fillMaxWidth()) {
                        TextButton(onClick = { vm.closeCrew() }) { Text(tr(lang, "app.crew.cancel"), color = Muted) }
                        Spacer(Modifier.weight(1f))
                        PrimaryPill(tr(lang, "app.crew.propose"), { vm.proposeCrew(task) }, enabled = task.isNotBlank() && !ui.loading)
                    }
                } else {
                    if (p.plan.isNotBlank()) Text(p.plan, color = Tinta, fontSize = GregalSize.body, lineHeight = 20.sp)
                    p.reuse.forEach { r ->
                        val w = winds.firstOrNull { it.id == r.id } ?: Wind(r.id, r.name, "#BFCCA8", r.role)
                        CrewMemberRow(lang, w, r.why, isNew = false)
                    }
                    p.create.forEach { c -> CrewMemberRow(lang, c.wind, c.why, isNew = true) }
                    if (ui.error) CrewError(lang, ui.errorText)
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
                        TextButton(onClick = { vm.closeCrew() }, enabled = !ui.starting) { Text(tr(lang, "app.crew.cancel"), color = Muted) }
                        Spacer(Modifier.weight(1f))
                        if (ui.starting) TypingDots(Sea)
                        else PrimaryPill(tr(lang, "app.crew.start"), { vm.startCrew() })
                    }
                }
            }
        }
    }
}

@Composable
private fun CrewMemberRow(lang: String, w: Wind, why: String, isNew: Boolean) {
    val accent = Color(w.argb)
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp))
            .background(if (isNew) SeaSoft(0.08f) else SuperficieAlta.copy(alpha = 0.5f))
            .border(1.dp, if (isNew) Sea.copy(alpha = 0.35f) else Line, RoundedCornerShape(18.dp))
            .padding(10.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        WindFace(size = 48, accent = accent, style = w.faceStyle, showKit = true)
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(w.name, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.Bold)
                if (isNew) Text(tr(lang, "app.crew.new"), color = Sea, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold,
                    modifier = Modifier.background(SeaSoft(0.14f), RoundedCornerShape(999.dp)).padding(horizontal = 7.dp, vertical = 2.dp))
            }
            Text(w.role, color = Muted, fontSize = GregalSize.caption)
            if (why.isNotBlank()) Text(why, color = Tinta, fontSize = GregalSize.caption, lineHeight = 17.sp)
        }
    }
}

/** Un xat des d'on demanem un resum a la wiki (vent o rotllana). */
internal data class ChatTarget(val nom: String, val windId: String?, val rotId: String?)

/**
 * On viuen els vents, d'un toc: «Al mòbil» (tot es queda aquí, sense cap
 * ordinador) o al servidor desat (feines llargues que continuen amb l'app
 * tancada). El punt diu si el servidor respon. Cada lloc té els seus vents i
 * converses: el text de sota ho recorda.
 */
@Composable
internal fun WhereSwitch(vm: GregalViewModel, lang: String) {
    val conn by vm.conn.collectAsState()
    val reach by vm.serverReach.collectAsState()
    val switching by vm.switchingWhere.collectAsState()
    val local by vm.localState.collectAsState()
    val onServer = !conn.local
    val canLocal = remember { vm.localAvailable() }
    // La provabilitat del servidor es mira només mentre es veu l'interruptor.
    LifecyclePoll(onServer) {
        while (true) {
            vm.checkServerReach()
            kotlinx.coroutines.delay(60_000)
        }
    }
    val serverName = vm.savedServerName().ifBlank { tr(lang, "app.where.server") }
    Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp)) {
        Row(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(22.dp)).background(SuperficieAlta.copy(alpha = .55f)).padding(4.dp),
            horizontalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            @Composable
            fun Option(selected: Boolean, enabled: Boolean, onClick: () -> Unit, content: @Composable RowScope.() -> Unit) {
                Row(
                    Modifier.weight(1f).clip(RoundedCornerShape(18.dp))
                        .background(if (selected) SeaSoft(.22f) else Color.Transparent)
                        .clickable(enabled = enabled && !selected && !switching, onClick = onClick)
                        .semantics { this.selected = selected }
                        .padding(vertical = 9.dp, horizontal = 10.dp),
                    horizontalArrangement = Arrangement.Center,
                    verticalAlignment = Alignment.CenterVertically,
                    content = content,
                )
            }
            Option(!onServer, canLocal, { vm.switchWhere(false) }) {
                Text("📱 " + tr(lang, "app.where.phone"), color = if (!onServer) Ink else Muted, fontSize = GregalSize.body,
                    fontWeight = if (!onServer) FontWeight.SemiBold else FontWeight.Normal, maxLines = 1)
            }
            Option(onServer, true, { vm.switchWhere(true) }) {
                val dot = reachDot(reach, switching)
                Box(Modifier.size(8.dp).clip(CircleShape).background(dot))
                Spacer(Modifier.width(7.dp))
                Text(if (vm.hasSavedServer()) serverName else tr(lang, "app.where.addServer"),
                    color = if (onServer) Ink else Muted, fontSize = GregalSize.body,
                    fontWeight = if (onServer) FontWeight.SemiBold else FontWeight.Normal,
                    maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
        val hint = when {
            switching || local is LocalState.Starting -> tr(lang, "app.where.switching")
            onServer -> tr(lang, "app.where.phoneOther")
            reach == false && vm.hasSavedServer() -> tr(lang, "app.where.serverDown", serverName)
            else -> tr(lang, "app.where.phoneHint")
        }
        Text(hint, color = Muted, fontSize = GregalSize.caption, lineHeight = 16.sp, modifier = Modifier.padding(start = 6.dp, top = 5.dp))
    }
}


/** Triar secció: llistar les que hi ha (afegir-hi la fila) o crear-ne una de nova. */
@Composable
internal fun SectionPickerDialog(vm: GregalViewModel, lang: String, targetKey: String?, onClose: () -> Unit) {
    val meta by vm.windsMeta.collectAsState()
    var name by remember { mutableStateOf("") }
    GregalDialog(onDismissRequest = onClose) {
        Surface(shape = RoundedCornerShape(20.dp), color = Superficie, shadowElevation = 6.dp) {
            Column(Modifier.padding(horizontal = 20.dp, vertical = 16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(tr(lang, "app.vents.sections"), fontSize = GregalSize.large, fontWeight = FontWeight.ExtraBold, color = Ink)
                // Seccions que ja existeixen: un toc afegeix (o treu) la conversa.
                meta.sections.forEach { sec ->
                    val inIt = targetKey != null && targetKey in sec.items
                    TextButton(
                        onClick = {
                            if (targetKey != null) vm.toggleSectionItem(sec.id, targetKey)
                            onClose()
                        },
                        modifier = Modifier.fillMaxWidth(),
                        contentPadding = PaddingValues(vertical = 8.dp),
                    ) { Text((if (inIt) "✓ " else "") + sec.name + " · " + sec.items.size, modifier = Modifier.fillMaxWidth()) }
                }
                if (meta.sections.isEmpty()) Text(tr(lang, "app.vents.sectionsEmpty"), color = Muted, fontSize = GregalSize.small)
                OutlinedTextField(
                    value = name, onValueChange = { name = it },
                    label = { Text(tr(lang, "app.vents.newSectionName")) },
                    singleLine = true, shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    TextButton(onClick = onClose) { Text(tr(lang, "app.vents.chatCancel")) }
                    TextButton(
                        onClick = {
                            val n = name.trim()
                            if (n.isNotEmpty()) { vm.createSection(n, targetKey); onClose() }
                        },
                        enabled = name.trim().isNotEmpty(),
                    ) { Text(tr(lang, "app.vents.createSection")) }
                }
            }
        }
    }
}

/** «No s'ha pogut fer» i, a sota, el motiu de debò (es pot seleccionar per copiar-lo). */
@Composable
private fun CrewError(lang: String, detail: String) {
    Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Text(tr(lang, "app.crew.error"), color = Red, fontSize = GregalSize.small)
        if (detail.isNotBlank()) androidx.compose.foundation.text.selection.SelectionContainer {
            Text(detail, color = Muted, fontSize = GregalSize.label, lineHeight = 14.sp, modifier = Modifier.testTag("crew-error-detail"))
        }
    }
}
