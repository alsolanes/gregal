package xyz.solanes.gregal

import android.graphics.Bitmap
import android.view.ViewGroup
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.clipRect
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.CancellationException
import org.json.JSONObject

internal data class WebRevision(val number: Int, val created: String, val files: Int)

internal fun restoreBody(n: Int) = JSONObject().put("version", n)

@Composable
internal fun SiteHistory(site: NamedWeb, conn: Conn, lang: String, publish: Boolean,
                         close: () -> Unit, restore: (Int) -> Unit) {
    val en = lang == "en"
    val host = LocalView.current.rootView as? ViewGroup
    var selected by remember { mutableStateOf(site.history.first { it.number != site.version }) }
    var confirm by remember { mutableStateOf(false) }
    var current by remember { mutableStateOf<Bitmap?>(null) }
    var other by remember(selected) { mutableStateOf<Bitmap?>(null) }
    var loading by remember(selected) { mutableStateOf(true) }
    var split by remember { mutableFloatStateOf(.5f) }
    LaunchedEffect(selected) {
        try {
            if (host == null) return@LaunchedEffect
            suspend fun load(number: Int): Bitmap? {
                val files = projectFiles(conn,"named:"+site.name,number,false,history=true)
                return renderCover(host,files)
            }
            if (current == null) current = load(site.version)
            other = load(selected.number)
        } catch(e: Exception) {
            if (e is CancellationException) throw e
        } finally { loading = false }
    }
    val version = "v${selected.number}"
    AlertDialog(onDismissRequest=close, title={Text("Versions · ${site.name}")},
        text={
            Column(Modifier.verticalScroll(rememberScrollState()),verticalArrangement=Arrangement.spacedBy(8.dp)) {
                Text((if(en) "Live" else "En línia") + " · v${site.version}     ↔     $version")
                val a = current
                val b = other
                if (loading) LinearProgressIndicator(Modifier.fillMaxWidth())
                else if (a != null && b != null) {
                    Box(Modifier.fillMaxWidth().aspectRatio(800f/340f)) {
                        Image(b.asImageBitmap(),version,Modifier.matchParentSize())
                        Image(a.asImageBitmap(),"v${site.version}",Modifier.matchParentSize().drawWithContent {
                            val x = size.width * split
                            clipRect(right=x) { this@drawWithContent.drawContent() }
                            drawLine(Color.White,Offset(x,0f),Offset(x,size.height),3f)
                        })
                    }
                    Slider(split,{split=it})
                } else Text(if(en) "Static comparison unavailable" else "Comparació estàtica no disponible")
                for (v in site.history.filter { it.number != site.version }) {
                    FilterChip(selected==v, {selected=v}, label={
                        Text("v${v.number} · ${coverDate(v.created)} · ${v.files} " + if(en) "files" else "fitxers")
                    })
                }
            }
        },
        dismissButton={TextButton(onClick=close) {Text(if(en) "Close" else "Tanca")}},
        confirmButton={ if (publish) Button(onClick={confirm=true}) {
            Text(if(en) "Activate $version" else "Activa $version")
        } })
    if (confirm) AlertDialog(onDismissRequest={confirm=false},
        title={ Text(if(en) "Publish $version?" else "Publica $version?") },
        text={ Text((if(en) "This replaces v${site.version} on ${site.host}. Visibility stays " else
            "Substituiràs la v${site.version} a ${site.host}. Es mantindrà la visibilitat ") +
            tr(lang,"webs.vis."+site.visibility)) },
        dismissButton={TextButton(onClick={confirm=false}) {Text(tr(lang,"app.photo.cancel"))}},
        confirmButton={Button(onClick={close();restore(selected.number)}) {Text(if(en) "Publish" else "Publica")}})
}
