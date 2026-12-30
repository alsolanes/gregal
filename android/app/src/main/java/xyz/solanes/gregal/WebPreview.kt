package xyz.solanes.gregal

import android.annotation.SuppressLint
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.view.ViewGroup
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.core.view.doOnLayout
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.OpenInFull
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import org.json.JSONObject

/*
 * Vista prèvia al xat, com els artefactes de Claude o el canvas de Grok:
 *  - la web que el vent ha fet (```gregal-web, winds_webcard.go): l'adreça
 *    /p/<clau>/… del servidor, en un WebView;
 *  - els blocs ```html i ```svg: el document aïllat (sense xarxa), com
 *    md-preview.js a l'escriptori.
 * El WebView no té la sessió de l'app (ni galetes ni clau): una pàgina no pot
 * parlar amb l'API en nom teu.
 */

data class WebSpec(val title: String, val path: String, val url: String, val access: String = "") {
    val preview get() = url.startsWith("/p/")
    val scoped get() = preview && url.substringAfter("/p/").substringBefore('/').length == 42
    val published get() = url.startsWith("/share/") || url.startsWith("/w/")
}

private val webUrlRe = Regex("""^/(?:p/[a-f0-9]{8,}/[^\s"'<>]+|apps/[0-9a-f]{40}/[^\s"'<>]*|(?:w|share)/[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?/[^\s"'<>]*)$""")
private val unsafePath = Regex("""(?i)\\|%(?:2f|5c|2e)|/\.{1,2}(?:/|$|\?|#)""")

/** Mateixa regla que md.js: només adreces del servidor, /p/<clau>/ (una web
 *  de les carpetes), /apps/<id>/ (una app engegada) i /w/<nom>/ (una web amb nom). */
fun parseWebSpec(json: String): WebSpec? = try {
    val o = JSONObject(json)
    val url = o.optString("url").trim()
    if (!webUrlRe.matches(url) || unsafePath.containsMatchIn(url)) null
    else WebSpec(o.optString("title").trim().ifBlank { o.optString("path").trim().ifBlank { "web" } }, o.optString("path").trim(), url, o.optString("access"))
} catch (_: Exception) { null }

object WebPreviewLogic {
    private const val CSP = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; connect-src 'none'; form-action 'none'; base-uri 'none'; frame-src 'none'"
    const val MAX = 200_000
    private val svgWhole = Regex("""<svg\b[\s\S]*</svg>\s*$""", RegexOption.IGNORE_CASE)
    private val anyTag = Regex("""<[a-z][\s\S]*>""", RegexOption.IGNORE_CASE)
    private val headTag = Regex("<head([^>]*)>", RegexOption.IGNORE_CASE)
    private val htmlTag = Regex("<html([^>]*)>", RegexOption.IGNORE_CASE)

    /** "html" | "svg" | "": mateixa regla que md-preview.js. */
    fun kind(lang: String, code: String): String {
        val l = lang.trim().lowercase()
        val c = code.trim()
        if (c.isEmpty() || c.length > MAX) return ""
        if (l == "svg" || (l == "xml" && c.startsWith("<svg", ignoreCase = true))) return if (svgWhole.containsMatchIn(c)) "svg" else ""
        if (l == "html" || l == "htm") return if (anyTag.containsMatchIn(c)) "html" else ""
        return ""
    }

    /** El document aïllat: la CSP va la primera dins del <head>. Amb [fill]
     *  (el visor a pantalla completa), l'SVG s'amplia fins a omplir la pantalla. */
    fun srcdoc(kind: String, code: String, fill: Boolean = false): String {
        val meta = "<meta http-equiv=\"Content-Security-Policy\" content=\"$CSP\">"
        val c = code.trim()
        if (kind == "svg" && fill) {
            // Percentatges (no vh: el WebView pot carregar abans de tenir alçada)
            // i un viewBox si no en té, perquè el dibuix s'escali i no només el llenç.
            return "<!doctype html><html><head>$meta<meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><style>html,body{margin:0;min-height:100%;background:#fff}body{display:flex;align-items:center;justify-content:center;min-height:100vh}svg{display:block;width:100%;height:auto}</style></head><body>${scalableSvg(c)}</body></html>"
        }
        if (kind == "svg") {
            return "<!doctype html><html><head>$meta<meta charset=\"utf-8\"><style>html,body{margin:0;height:100%;display:grid;place-items:center;background:#fff}svg{max-width:100%;max-height:100%}</style></head><body>$c</body></html>"
        }
        return when {
            headTag.containsMatchIn(c) -> headTag.replaceFirst(c, "<head$1>" + meta.replace("$", "\\$"))
            htmlTag.containsMatchIn(c) -> htmlTag.replaceFirst(c, "<html$1><head>" + meta.replace("$", "\\$") + "</head>")
            else -> "<!doctype html><html><head>$meta<meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"></head><body>$c</body></html>"
        }
    }

    private val svgOpen = Regex("""<svg\b[^>]*>""", RegexOption.IGNORE_CASE)
    private fun svgAttr(tag: String, name: String): String? =
        Regex("""\s$name\s*=\s*["']([^"']*)["']""", RegexOption.IGNORE_CASE).find(tag)?.groupValues?.get(1)

    /** L'SVG amb viewBox (el treu de width/height si cal) i sense mida fixa:
     *  així omple la pantalla i el dibuix es fa gran amb el llenç. */
    fun scalableSvg(code: String): String {
        val tag = svgOpen.find(code) ?: return code
        var open = tag.value
        if (svgAttr(open, "viewBox") == null) {
            val w = svgAttr(open, "width")?.removeSuffix("px")?.toDoubleOrNull()
            val h = svgAttr(open, "height")?.removeSuffix("px")?.toDoubleOrNull()
            if (w != null && h != null && w > 0 && h > 0) open = open.replaceFirst(Regex("<svg", RegexOption.IGNORE_CASE), "<svg viewBox=\"0 0 ${fmt(w)} ${fmt(h)}\"")
        }
        open = open.replace(Regex("""\s(width|height)\s*=\s*["'][^"']*["']""", RegexOption.IGNORE_CASE), "")
        return code.replaceRange(tag.range, open)
    }
    private fun fmt(d: Double) = if (d % 1.0 == 0.0) d.toLong().toString() else d.toString()

    /** Un enllaç del xat cap al servidor de Gregal (fitxers /f/, webs /p/, fotos
     *  /api/winds/image): relatiu o amb l'adreça local de l'ordinador
     *  (127.0.0.1, localhost) no s'obre des del mòbil. Es reescriu amb la base
     *  del servidor al qual està connectada l'app. La resta, tal com és. */
    fun serverLink(url: String, base: String): String {
        val b = base.trimEnd('/')
        if (b.isEmpty()) return url
        if (url.startsWith("/") && !url.startsWith("//")) return b + url
        val m = Regex("""^https?://(127\.0\.0\.1|localhost|\[::1\])(:\d+)?(/(?:f|p|apps|w|wp|share|api/winds/image)(?:/|\?|$).*)$""", RegexOption.IGNORE_CASE).find(url)
        return if (m != null) b + m.groupValues[3] else url
    }

    /** La base del servidor actual (local o remot), per a les adreces /p/. */
    fun serverBase(ctx: Context): String {
        val p = Prefs(ctx)
        return if (p.target == Prefs.TARGET_LOCAL) baseUrlOf("127.0.0.1", p.localPort.toString()) else baseUrlOf(p.host, p.port)
    }
}

@SuppressLint("SetJavaScriptEnabled")
@Composable
internal fun PreviewWebView(
    modifier: Modifier, url: String? = null, html: String? = null, allowStorage: Boolean = false,
    lang: String = "ca",
) {
    var attempt by remember(url, html) { mutableIntStateOf(0) }
    key(url, html, attempt, allowStorage) {
        var loading by remember { mutableStateOf(url != null) }
        var failed by remember { mutableStateOf(false) }
        val en = lang == "en"
        LaunchedEffect(loading, failed) {
            if (loading && !failed) {
                kotlinx.coroutines.delay(25_000L)
                if (loading) failed = true
            }
        }
        Box(modifier.background(Superficie), contentAlignment = Alignment.Center) {
            if (!failed) AndroidView(
                modifier = Modifier.fillMaxSize(),
                factory = { ctx ->
                    WebView(ctx).apply {
                        // WebView defaults to WRAP_CONTENT in an AndroidView.
                        // In a pager this made 100% CSS height resolve to zero
                        // despite a non-zero visual viewport. Measure first.
                        layoutParams = ViewGroup.LayoutParams(
                            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT,
                        )
                        settings.javaScriptEnabled = true
                        settings.domStorageEnabled = allowStorage
                        settings.allowFileAccess = false
                        settings.allowContentAccess = false
                        settings.useWideViewPort = true
                        settings.loadWithOverviewMode = true
                        setBackgroundColor(android.graphics.Color.WHITE)
                        webViewClient = object : WebViewClient() {
                            override fun shouldOverrideUrlLoading(view: WebView, req: WebResourceRequest): Boolean {
                                val target = req.url.toString()
                                if (url != null && target.startsWith(url.substringBeforeLast('/') + "/") &&
                                    !unsafePath.containsMatchIn(req.url.encodedPath.orEmpty())) return false
                                if (req.hasGesture() && req.isForMainFrame && req.url.scheme in setOf("http", "https") &&
                                    !req.url.path.orEmpty().startsWith("/p/")) {
                                    runCatching { ctx.startActivity(Intent(Intent.ACTION_VIEW, req.url).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) }
                                }
                                return true
                            }
                            override fun shouldInterceptRequest(view: WebView, req: WebResourceRequest): WebResourceResponse? =
                                if (html != null && req.url.scheme in setOf("http", "https")) WebResourceResponse("text/plain", "utf-8", null) else null

                            override fun onPageFinished(view: WebView, url: String) { loading = false }
                            override fun onReceivedError(view: WebView, req: WebResourceRequest, error: WebResourceError) {
                                if (req.isForMainFrame) failed = true
                            }
                            override fun onReceivedHttpError(view: WebView, req: WebResourceRequest, error: WebResourceResponse) {
                                if (req.isForMainFrame) failed = true
                            }
                        }
                        doOnLayout {
                            if (url != null) loadUrl(url)
                            else loadDataWithBaseURL(null, html.orEmpty(), "text/html", "utf-8", null)
                        }
                    }
                },
                onRelease = { it.stopLoading(); it.webViewClient = WebViewClient(); it.destroy() },
            )
            if (failed) Column(Modifier.padding(20.dp).testTag("preview-error"),
                horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(if (en) "Page unavailable" else "No s’ha pogut obrir la pàgina", color = Ink, fontWeight = FontWeight.SemiBold)
                Text(if (en) "Check your connection or open the latest version in the chat."
                    else "Comprova la connexió o obre la versió més recent del xat.", color = Muted, fontSize = GregalSize.small)
                TextButton(onClick = { attempt++ }) {
                    Icon(Icons.Rounded.Refresh, null, tint = Sea, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(if (en) "Try again" else "Torna-ho a provar", color = Sea)
                }
            } else if (loading) CircularProgressIndicator(modifier = Modifier.size(26.dp), color = Sea, strokeWidth = 2.dp)
        }
    }
}

/** La web del vent: capçalera amb el nom i «Obre», i la pàgina funcionant. */
@Composable
internal fun WebCardBlock(spec: WebSpec, link: Color, lang: String) {
    val ctx = LocalContext.current
    val full = remember(spec.url) { WebPreviewLogic.serverBase(ctx).trimEnd('/') + spec.url }
    val shape = RoundedCornerShape(16.dp)
    Column(Modifier.fillMaxWidth().padding(vertical = 6.dp).clip(shape).background(Superficie).border(1.dp, Line, shape).testTag("gregal-web")) {
        Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Box(Modifier.size(30.dp).clip(RoundedCornerShape(9.dp)).background(SuperficieAlta), contentAlignment = Alignment.Center) {
                Icon(Icons.Rounded.Language, null, tint = windNameColor(link, Ink), modifier = Modifier.size(20.dp))
            }
            Column(Modifier.weight(1f)) {
                Text(spec.title, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                val detail = when {
                    spec.preview -> if (lang == "en") "Private preview" else "Vista prèvia privada"
                    spec.published && siteIsLoopback(full) -> if (lang == "en") "Local link" else "Enllaç local"
                    spec.access == "lan" -> if (lang == "en") "Local network" else "Xarxa local"
                    spec.published -> if (lang == "en") "Published site" else "Web publicada"
                    else -> if (lang == "en") "Running app" else "Aplicació en marxa"
                }
                Text(detail, color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            // «Obre»: a pantalla completa dins l'app (el visor té «obre al navegador»).
            val inViewer = LocalInViewer.current
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp),
                modifier = Modifier.clip(RoundedCornerShape(50)).background(SuperficieAlta)
                    .clickable {
                        if (!inViewer) Viewer.show(ViewItem.Web(spec))
                        else if (!spec.preview) runCatching { ctx.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(full)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) }
                    }
                    .padding(horizontal = 12.dp, vertical = 9.dp).testTag("gregal-web-open")) {
                Text(if (lang == "en") "Open" else "Obre", color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold)
                Icon(Icons.Rounded.OpenInFull, null, tint = Ink, modifier = Modifier.size(15.dp))
            }
        }
        // En una finestra quadrada els jocs amb 100dvh perdien controls
        // que sí que cabien al visor. Conservem proporcions de telèfon
        // sense fer gegants les targetes de tauletes i pantalles amples.
        BoxWithConstraints(Modifier.fillMaxWidth()) {
            val height = (maxWidth * 1.65f).coerceIn(420.dp, 560.dp)
            PreviewWebView(Modifier.fillMaxWidth().height(height), url = full, allowStorage = true, lang = lang)
        }
    }
}

/** Bloc ```html / ```svg: «Vista» (funcionant, aïllat) o «Codi». */
@Composable
internal fun CodePreviewBlock(kind: String, code: String, lang: String) {
    var showCode by remember(code) { mutableStateOf(false) }
    val doc = remember(kind, code) { WebPreviewLogic.srcdoc(kind, code) }
    val shape = RoundedCornerShape(12.dp)
    Column(Modifier.fillMaxWidth().clip(shape).background(CodeDark).border(1.dp, Line, shape).testTag("md-code-preview")) {
        Row(Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(kind, color = Muted, fontSize = GregalSize.caption, modifier = Modifier.padding(horizontal = 6.dp))
            listOf(false to (if (lang == "en") "Preview" else "Vista"), true to (if (lang == "en") "Code" else "Codi")).forEach { (isCode, label) ->
                val on = showCode == isCode
                Text(label, color = if (on) Sea else Muted, fontSize = GregalSize.caption, fontWeight = if (on) FontWeight.SemiBold else FontWeight.Normal,
                    modifier = Modifier.clip(RoundedCornerShape(50)).background(if (on) SuperficieAlta else Color.Transparent)
                        .clickable { showCode = isCode }.padding(horizontal = 10.dp, vertical = 4.dp))
            }
            Spacer(Modifier.weight(1f))
            if (!LocalInViewer.current) ExpandChip(lang) { Viewer.show(ViewItem.Html(kind, code)) }
        }
        if (showCode) {
            Text(code, color = Ink, fontSize = GregalSize.caption, fontFamily = FontFamily.Monospace, modifier = Modifier.padding(10.dp))
        } else {
            PreviewWebView(Modifier.fillMaxWidth().height(if (kind == "svg") 260.dp else 360.dp), html = doc)
        }
    }
}
