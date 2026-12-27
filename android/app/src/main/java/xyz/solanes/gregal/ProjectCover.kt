package xyz.solanes.gregal

import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Image
import androidx.compose.material.icons.Icons
import android.content.Context
import android.view.ViewGroup
import androidx.compose.ui.platform.LocalView
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.net.Uri
import android.util.Base64
import android.webkit.*
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.*
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.*
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.*
import kotlinx.coroutines.*
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withPermit
import java.io.File
import java.security.MessageDigest
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter

internal fun coverKey(c: Conn, key: String): String =
    MessageDigest.getInstance("SHA-256").digest(listOf(c.host,c.port,c.user.ifBlank { c.token },key)
        .joinToString("\u0000").toByteArray()).joinToString("") { "%02x".format(it) }

internal fun projectTech(command: String): String = when {
    "python" in command || "uvicorn" in command -> "Python"
    "node" in command || "npm" in command || "yarn" in command -> "Node.js"
    command.startsWith("go ") -> "Go"
    "java " in command -> "Java"
    "cargo " in command -> "Rust"
    else -> "App"
}

internal fun coverDate(value: String): String = runCatching {
    Instant.parse(value).atZone(ZoneId.systemDefault()).format(DateTimeFormatter.ofPattern("dd/MM/yyyy"))
}.getOrDefault("")

private val renderSlot = Semaphore(1)

// Inline only bundled styles and raster images. Impose a second limit for repeated references.
internal fun inlineCover(files: Map<String, ByteArray>): String? {
    val page = files["index.html"]?.decodeToString() ?: return null
    var budget = 5 * 1024 * 1024
    fun local(path: String, base: String): String? {
        val uri = runCatching { java.net.URI("/" + base).resolve(path).normalize() }.getOrNull() ?: return null
        if (uri.isAbsolute || uri.host != null) return null
        return uri.path?.removePrefix("/")
    }
    fun images(text: String, base: String): String {
        val pattern = Regex("""(?i)(src\s*=\s*["']|url\(\s*["']?)([^"'()<>\s]+)""")
        return pattern.replace(text) { match ->
            val path = local(match.groupValues[2],base) ?: return@replace match.value
            val bytes = files[path] ?: return@replace match.value
            val type = when(path.substringAfterLast('.').lowercase()) {
                "jpg","jpeg" -> "jpeg"
                "png" -> "png"
                "webp" -> "webp"
                else -> return@replace match.value
            }
            if (bytes.size > budget) return@replace match.value
            budget -= bytes.size
            match.groupValues[1] + "data:image/$type;base64," + Base64.encodeToString(bytes, Base64.NO_WRAP)
        }
    }
    val link = Regex("""(?i)<link\b[^>]*>""")
    val href = Regex("""(?i)\bhref\s*=\s*["']([^"']+)["']""")
    return link.replace(images(page,"index.html")) { match ->
        val url = href.find(match.value)?.groupValues?.get(1) ?: return@replace ""
        val path = local(url,"index.html") ?: return@replace ""
        val css = files[path] ?: return@replace ""
        if (!path.endsWith(".css",true) || css.size > budget) return@replace ""
        budget -= css.size
        "<style>" + images(css.decodeToString(),path) + "</style>"
    }
}

internal fun WebView.configureStaticPage(onError: () -> Unit, onFinish: () -> Unit = {}) {
    settings.apply {
        blockNetworkLoads = true
        allowFileAccess = false
        allowContentAccess = false
        javaScriptEnabled = false
        cacheMode = WebSettings.LOAD_NO_CACHE
    }
    webViewClient = object : WebViewClient() {
        override fun shouldOverrideUrlLoading(v: WebView, r: WebResourceRequest) = true
        override fun shouldInterceptRequest(v: WebView, r: WebResourceRequest): WebResourceResponse? =
            if (r.url.scheme == "data") null else WebResourceResponse("text/plain", "utf-8", null)
        override fun onReceivedError(v: WebView, r: WebResourceRequest, error: WebResourceError) {
            if (r.isForMainFrame) onError()
        }
        override fun onPageFinished(v: WebView, url: String) { onFinish() }
    }
}

internal fun WebView.loadStaticPage(page: String) {
    val policy = """<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'">"""
    loadData(Base64.encodeToString((policy + page).toByteArray(), Base64.NO_WRAP), "text/html", "base64")
}

// One disposable WebView behind the activity content. No credentials, JS, device files or network.
internal suspend fun renderCover(host: ViewGroup, files: Map<String, ByteArray>): Bitmap? {
    val page = withContext(Dispatchers.Default) { inlineCover(files) } ?: return null
    val done = CompletableDeferred<Unit>()
    val view = WebView(host.context)
    try {
        view.configureStaticPage({ done.cancel() }, { done.complete(Unit) })
        view.alpha = 0f
        view.isClickable = false
        view.isFocusable = false
        view.importantForAccessibility = android.view.View.IMPORTANT_FOR_ACCESSIBILITY_NO_HIDE_DESCENDANTS
        host.addView(view,0,ViewGroup.LayoutParams(800,340))
        val exact = android.view.View.MeasureSpec.EXACTLY
        view.measure(android.view.View.MeasureSpec.makeMeasureSpec(800, exact),android.view.View.MeasureSpec.makeMeasureSpec(340, exact))
        view.layout(0,0,800,340)
        view.isVerticalScrollBarEnabled = false
        view.isHorizontalScrollBarEnabled = false
        view.loadStaticPage(page)
        withTimeoutOrNull(5000) { done.await() }
        val drawn = CompletableDeferred<Unit>()
        view.postVisualStateCallback(1, object : WebView.VisualStateCallback() {
            override fun onComplete(requestId: Long) { drawn.complete(Unit) }
        })
        withTimeoutOrNull(2500) { drawn.await() }
        view.layout(0,0,800,340)
        val bmp = Bitmap.createBitmap(800,340,Bitmap.Config.ARGB_8888)
        view.draw(android.graphics.Canvas(bmp))
        return bmp.takeIf { (0 until 800 step 7).any { x -> (0 until 340 step 7).any { y -> bmp.getPixel(x,y) != bmp.getPixel(0,0) } } }
    } finally { host.removeView(view); view.destroy() }
}

internal suspend fun projectFiles(conn: Conn, key: String, version: Int, draft: Boolean, history: Boolean = false) =
    withContext(Dispatchers.IO) {
        val path = "/api/project-cover/" + key.substringBefore(':') + "/" + Uri.encode(key.substringAfter(':'))
        val obj = conn.api().get("$path?version=$version&preview=$draft&history=$history").getJSONObject("files")
        obj.keys().asSequence().associateWith { Base64.decode(obj.getString(it), Base64.DEFAULT) }
    }

private suspend fun fetchCover(host: ViewGroup, conn: Conn, key: String, version: Int): Bitmap? {
    val files = projectFiles(conn,key,version,false)
    return renderCover(host, files)
}

private fun storeCover(file: File, bmp: Bitmap) {
    val tmp = File.createTempFile("cover", ".jpg", file.parentFile)
    try {
        tmp.outputStream().use { check(bmp.compress(Bitmap.CompressFormat.JPEG, 86, it)) }
        check(tmp.renameTo(file))
    } finally { tmp.delete() }
}

private fun chosenCover(ctx: Context, uri: Uri): Bitmap {
    val opts = BitmapFactory.Options().apply { inJustDecodeBounds = true; inSampleSize = 1 }
    ctx.contentResolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it,null,opts) }
    require(opts.outWidth > 0 && opts.outHeight > 0)
    while (maxOf(opts.outWidth,opts.outHeight)/opts.inSampleSize > 1440) opts.inSampleSize *= 2
    opts.inJustDecodeBounds = false
    return requireNotNull(ctx.contentResolver.openInputStream(uri)?.use { BitmapFactory.decodeStream(it,null,opts) })
}

@Composable
internal fun ProjectBanner(name: String, key: String, conn: Conn?, lang: String, version: Int = 0,
                           stamp: String = "", badge: String = "", compact: Boolean = false) {
    val ctx = LocalContext.current
    val host = LocalView.current.rootView as? ViewGroup
    val en = lang == "en"
    val id = remember(conn,key) { conn?.let { coverKey(it,key) } ?: key.hashCode().toString() }
    androidx.compose.runtime.key(id) {
        val scope = rememberCoroutineScope()
        val manual = File(ctx.noBackupFilesDir,"cover-$id.jpg")
        val auto = remember(id,version,stamp) { File(ctx.cacheDir,"project-$id-$version-${stamp.hashCode()}.jpg") }
        var revision by remember { mutableIntStateOf(0) }
        var menu by remember { mutableStateOf(false) }
        var custom by remember { mutableStateOf(false) }
        var bitmap by remember(auto,revision) { mutableStateOf<Bitmap?>(null) }
        val picker = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
            if (uri != null) scope.launch {
                try {
                    withContext(Dispatchers.IO) { storeCover(manual,chosenCover(ctx,uri)) }
                    revision++
                } catch (e: Exception) {
                    if (e is CancellationException) throw e
                    android.widget.Toast.makeText(ctx, if(en) "Cannot read image" else "No s’ha pogut llegir la imatge",0).show()
                }
            }
        }
        LaunchedEffect(auto,revision) {
            val (hasPhoto, cached) = withContext(Dispatchers.IO) {
                val photo = manual.exists()
                photo to (if(photo) manual else auto).takeIf { it.isFile }?.let { BitmapFactory.decodeFile(it.path) }
            }
            custom = hasPhoto
            bitmap = cached
            if (cached == null && conn != null && (key.startsWith("site:") || key.startsWith("named:") && version>0)) {
                delay(400)
                try {
                    renderSlot.withPermit {
                        val image = fetchCover(host ?: return@withPermit,conn,key,version) ?: return@withPermit
                        bitmap = image
                        withContext(Dispatchers.IO) {
                            storeCover(auto,image)
                            ctx.cacheDir.listFiles()?.filter { it.name.startsWith("project-$id-") && it != auto }?.forEach { it.delete() }
                        }
                    }
                } catch(e: Exception) { if(e is CancellationException) throw e }
            }
        }
        val seed = key.hashCode() and Int.MAX_VALUE
        val hue = (seed % 360).toFloat()
        val h = if(compact) 78.dp else 132.dp
        Box(Modifier.fillMaxWidth().height(h).clip(RoundedCornerShape(15.dp))
            .background(Brush.linearGradient(listOf(Color.hsv(hue,.7f,.38f),Color.hsv((hue+46)%360,.65f,.91f))))
            .clickable(onClickLabel = if(en) "Change cover" else "Canvia la portada") { menu = true }) {
            val image = bitmap
            if (image != null) {
                Image(image.asImageBitmap(),null,Modifier.matchParentSize(),contentScale=ContentScale.Crop,alignment=Alignment.TopCenter)
                Box(Modifier.matchParentSize().background(Brush.verticalGradient(listOf(Color.Transparent,Color.Black.copy(alpha=.78f)))))
            } else {
                Canvas(Modifier.matchParentSize()) {
                    val r = size.height
                    val focus = Offset(size.width*.73f,r*.44f)
                    repeat(7) { i ->
                        val tint = Color.White.copy(alpha=.12f)
                        val span = r*(.24f + i*.13f)
                        when(seed % 3) {
                            0 -> drawCircle(tint,span,focus,style=androidx.compose.ui.graphics.drawscope.Stroke(r*.052f))
                            1 -> drawLine(tint, Offset(focus.x-span,r),Offset(focus.x+span,0f),r*.075f)
                            else -> drawCircle(tint,r*.26f,Offset(size.width-span, r*(if(i%2==0) .28f else .68f)))
                        }
                    }
                }
                Text(if(key.startsWith("folder:")) "</>" else name.take(2).uppercase(),color=Color.White.copy(alpha=.7f),
                    fontWeight=FontWeight.Black,fontSize=if(compact) 23.sp else 36.sp,modifier=Modifier.align(Alignment.TopStart).padding(10.dp))
            }
            Text(name,color=Color.White,fontWeight=FontWeight.Bold,fontSize=if(compact) 16.sp else 21.sp,
                modifier=Modifier.align(Alignment.BottomStart).padding(10.dp),maxLines=1,overflow=TextOverflow.Ellipsis)
            Box(Modifier.align(Alignment.TopEnd).padding(8.dp)) {
                Text(listOf(badge,"✎").filter { it.isNotBlank() }.joinToString("  "),color=Color.White,fontSize=12.sp,
                    modifier=Modifier.background(Color.Black.copy(alpha=.55f),RoundedCornerShape(16.dp)).padding(horizontal=10.dp,vertical=5.dp))
                GregalMenu(expanded=menu,onDismissRequest={menu=false}) {
                    GregalMenuItem(if(en) "Choose cover" else "Tria una portada",{ menu=false; picker.launch("image/*") }, icon = Icons.Rounded.Image)
                    GregalMenuItem(if(custom) (if(en) "Restore automatic cover" else "Recupera la portada automàtica")
                        else (if(en) "Refresh cover" else "Actualitza la portada"),{
                        menu=false
                        scope.launch { withContext(Dispatchers.IO) { manual.delete(); auto.delete() }; revision++ }
                    }, icon = Icons.Rounded.Refresh)
                }
            }
        }
    }
}
