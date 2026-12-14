package xyz.solanes.gregal

import android.annotation.SuppressLint
import android.view.GestureDetector
import android.view.MotionEvent
import android.webkit.WebView
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.*

internal fun visualLocation(version: Int, desktop: Boolean, tapX: Float, tapY: Float, widthPx: Int,
                            scrollX: Int, scrollY: Int, scale: Float, en: Boolean): String {
    val zoom = scale.coerceAtLeast(.01f)
    val x = ((scrollX + tapX) / zoom).toInt()
    val y = ((scrollY + tapY) / zoom).toInt()
    val width = (widthPx / zoom).toInt()
    val mode = if (desktop) (if (en) "Desktop" else "Escriptori") else (if (en) "Mobile" else "Mòbil")
    val label = if (en) "Approximate point from top left" else "Punt aproximat des de dalt a l’esquerra"
    return "v$version · $mode · ${width}px · $label (x=$x, y=$y CSS px)"
}

@SuppressLint("ClickableViewAccessibility")
@Composable
internal fun VisualPreview(conn: Conn, project: ProjectRef, version: Int, draft: Boolean,
                           en: Boolean, close: () -> Unit, edit: (String) -> Unit) {
    var desktop by remember { mutableStateOf(false) }
    var page by remember { mutableStateOf<String?>(null) }
    var failed by remember { mutableStateOf(false) }
    LaunchedEffect(conn,project,version) {
        try {
            val files = projectFiles(conn,project.key,version,draft)
            page = withContext(Dispatchers.Default) { inlineCover(files) }
            failed = page == null
        } catch (e: Exception) {
            if (e is CancellationException) throw e
            failed = true
        }
    }
    Dialog(onDismissRequest = close, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(Modifier.fillMaxSize()) {
            Column(Modifier.safeDrawingPadding()) {
                Row(Modifier.fillMaxWidth(),horizontalArrangement = Arrangement.SpaceEvenly) {
                    TextButton(onClick=close) { Text(if(en) "Close" else "Tanca") }
                    FilterChip(!desktop, { desktop=false }, label={Text(if(en) "Mobile" else "Mòbil")})
                    FilterChip(desktop, { desktop=true }, label={Text(if(en) "Desktop" else "Escriptori")})
                }
                Text("${project.name} · v$version · " + if (draft) (if(en) "Draft" else "Esborrany")
                    else (if(en) "Published" else "Publicada"), Modifier.padding(horizontal=16.dp),style=MaterialTheme.typography.titleMedium)
                Text(if(en) "Static preview. Tap a point to request changes. External resources and scripts are disabled."
                    else "Vista estàtica. Toca un punt per demanar canvis. Sense recursos externs ni scripts.",
                    Modifier.padding(16.dp),style=MaterialTheme.typography.bodySmall)
                if (failed) Text(if(en) "Cannot load this version. Refresh Projects or open it in your browser."
                    else "No s’ha pogut carregar la versió. Actualitza Projectes o obre-la al navegador.",Modifier.padding(16.dp))
                else if (page == null) LinearProgressIndicator(Modifier.fillMaxWidth())
                else key(desktop) {
                    AndroidView(modifier=Modifier.fillMaxSize(), factory={ ctx ->
                        WebView(ctx).apply {
                            configureStaticPage(onError = { failed=true })
                            settings.useWideViewPort = desktop
                            settings.loadWithOverviewMode = desktop
                            val detector = GestureDetector(ctx,object : GestureDetector.SimpleOnGestureListener() {
                                override fun onDown(e: MotionEvent) = true
                                @Suppress("DEPRECATION")
                                override fun onSingleTapUp(e: MotionEvent): Boolean {
                                    edit(visualLocation(version, desktop, e.x, e.y, width,
                                        scrollX, scrollY, this@apply.scale, en))
                                    return true
                                }
                            })
                            setOnTouchListener { _, event -> detector.onTouchEvent(event); false }
                            val viewport = if (desktop) "<meta name=viewport content='width=1280'>" else ""
                            val markup = if (desktop) page.orEmpty().replace(Regex("""(?i)<meta[^>]*viewport[^>]*>"""),"") else page.orEmpty()
                            loadStaticPage(viewport + markup)
                        }
                    },onRelease = { it.destroy() })
                }
            }
        }
    }
}
