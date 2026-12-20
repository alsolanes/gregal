package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import org.json.JSONObject

/**
 * Targeta de resultat (direcció visual §4): quan Gregal torna opcions o una
 * comparació, envia un bloc ```gregal-result {json}``` i aquí es dibuixa com una
 * targeta —títol, fins a 5 files amb una de «recomanada», les fonts desplegables
 * i «Veure tots»— en lloc d'un mur de text o d'una taula tallada.
 *
 * {"title","subtitle","icon","rows":[{"lead","text","value","tag","pick":true,"url"}],
 *  "sources":[{"name","url"}],"more":{"label","url"}}
 */
data class ResultRow(val lead: String, val text: String, val value: String, val tag: String = "",
    val pick: Boolean = false, val url: String = "")
data class ResultSpec(val title: String, val subtitle: String = "", val icon: String = "",
    val rows: List<ResultRow> = emptyList(), val sources: List<Pair<String, String>> = emptyList(),
    val moreLabel: String = "", val moreUrl: String = "",
    /** Foto de dalt (web o d'un vent) i files numerades 01, 02… (com md.js). */
    val image: String = "", val numbered: Boolean = false)

/** Pura: llegeix el JSON del bloc; null si no és una targeta vàlida (llavors surt com a codi). */
internal fun parseResultSpec(raw: String): ResultSpec? {
    val o = runCatching { JSONObject(raw) }.getOrNull() ?: return null
    val title = o.optString("title").trim()
    val rowsJ = o.optJSONArray("rows")
    val rows = (0 until (rowsJ?.length() ?: 0)).mapNotNull { i ->
        val r = rowsJ!!.optJSONObject(i) ?: return@mapNotNull null
        val row = ResultRow(r.optString("lead").trim(), r.optString("text").trim(), r.optString("value").trim(),
            r.optString("tag").trim(), r.optBoolean("pick"), r.optString("url").trim())
        row.takeIf { it.lead.isNotEmpty() || it.text.isNotEmpty() }
    }.take(5)
    if (title.isEmpty() || rows.isEmpty()) return null
    val srcJ = o.optJSONArray("sources")
    val sources = (0 until (srcJ?.length() ?: 0)).mapNotNull { i ->
        val s = srcJ!!.optJSONObject(i) ?: return@mapNotNull null
        val name = s.optString("name").trim()
        val url = s.optString("url").trim()
        if (name.isEmpty() && url.isEmpty()) null else name.ifEmpty { url.substringAfter("//").substringBefore('/') } to url
    }.take(6)
    val more = o.optJSONObject("more")
    return ResultSpec(title, o.optString("subtitle").trim(), o.optString("icon").trim().take(4), rows, sources,
        more?.optString("label")?.trim().orEmpty(), more?.optString("url")?.trim().orEmpty(),
        cardImageUrl(o.optString("image")), o.optBoolean("numbered"))
}

private fun String.webHost(): String? = runCatching {
    val uri = java.net.URI(this)
    uri.host?.takeIf { uri.scheme?.lowercase() in setOf("https", "http") }
}.getOrNull()

/** Peu de la targeta: «N fonts», i «· fa X min» si se sap quan es va mirar (atMs, ms d'època). Pura. */
internal fun resultFootText(lang: String, sources: Int, atMs: Long, nowMs: Long = System.currentTimeMillis()): String {
    if (sources <= 0) return ""
    val count = if (sources == 1) tr(lang, "app.result.sourcesOne") else tr(lang, "app.result.sourcesN").replace("{n}", sources.toString())
    if (atMs <= 0L) return count
    val secs = ((nowMs - atMs) / 1000).coerceAtLeast(0)
    val ago = when {
        secs < 60 -> tr(lang, "app.result.agoNow")
        secs < 3600 -> tr(lang, "app.result.agoMin").replace("{n}", Math.round(secs / 60.0).toString())
        secs < 86400 -> tr(lang, "app.result.agoH").replace("{n}", Math.round(secs / 3600.0).toString())
        else -> tr(lang, "app.result.agoD").replace("{n}", Math.round(secs / 86400.0).toString())
    }
    return "$count · $ago"
}
/** La descripció té tota l'amplada disponible sota el nom i el valor. */
@Composable
internal fun GregalResultCard(spec: ResultSpec, accent: Color, lang: String = "ca", atMs: Long = 0L) {
    val uri = LocalUriHandler.current
    val shape = RoundedCornerShape(18.dp)
    var sourcesOpen by remember(spec.sources) { mutableStateOf(false) }
    val ok = Green
    // L'accent tal qual (p. ex. el groc de Gregal) no es llegeix sobre blanc: el de l'enllaç llegible.
    val link = readableLink(accent, LocalPal.current.dark)
    Column(Modifier.fillMaxWidth().padding(vertical = 6.dp).clip(shape).background(Superficie).border(1.dp, Line, shape)
        .testTag("gregal-result")) {
        if (spec.image.isNotEmpty()) ResultHero(spec.image, spec.title, lang)
        Row(Modifier.padding(start = 14.dp, end = 14.dp, top = 12.dp, bottom = 8.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            if (spec.icon.isNotEmpty()) Box(Modifier.size(30.dp).clip(RoundedCornerShape(10.dp)).background(accent.copy(alpha = .14f)),
                contentAlignment = Alignment.Center) { Text(spec.icon, fontSize = GregalSize.body) }
            Column(Modifier.weight(1f)) {
                Text(spec.title, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
                if (spec.subtitle.isNotEmpty()) Text(spec.subtitle, color = Muted, fontSize = GregalSize.caption, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
        }
        spec.rows.forEachIndexed { k, r ->
            HorizontalDivider(color = Line)
            val linked = r.url.webHost() != null
            Row(Modifier.fillMaxWidth().then(if (r.pick) Modifier.background(ok.copy(alpha = .08f)) else Modifier)
                .then(if (linked) Modifier.clickable(role = Role.Button) { uri.openUri(r.url) } else Modifier)
                .heightIn(min = 48.dp).padding(horizontal = 14.dp, vertical = 12.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (spec.numbered) Text((k + 1).toString().padStart(2, '0'), color = Muted, style = GregalType.caption)
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    if (r.pick || r.tag.isNotEmpty()) Text(
                        r.tag.ifEmpty { if (lang == "en") "Recommended" else "Recomanat" },
                        color = if (r.pick) ok else Muted, style = GregalType.caption, fontWeight = FontWeight.Bold)
                    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Text(r.lead.ifEmpty { r.text }, modifier = Modifier.weight(1f), color = Ink,
                            style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold)
                        if (r.value.isNotEmpty()) Text(r.value, color = Ink, style = GregalType.bodySmall,
                            fontWeight = FontWeight.Bold, modifier = Modifier.widthIn(max = 100.dp))
                    }
                    if (r.lead.isNotEmpty() && r.text.isNotEmpty()) Text(r.text, color = Muted, style = GregalType.bodySmall)
                }
                if (linked) Text("›", color = link, fontSize = GregalSize.large)
            }
        }
        if (spec.sources.isNotEmpty()) {
            HorizontalDivider(color = Line)
            Row(Modifier.fillMaxWidth().clickable(role = Role.Button) { sourcesOpen = !sourcesOpen }
                .heightIn(min = 48.dp).padding(horizontal = 14.dp).testTag("result-sources"),
                verticalAlignment = Alignment.CenterVertically) {
                val sites = spec.sources.distinctBy { (name, url) -> url.webHost()?.lowercase()?.removePrefix("www.") ?: name }
                Text(resultFootText(lang, sites.size, atMs),
                    color = link, style = GregalType.bodySmall, modifier = Modifier.weight(1f))
                Text(if (sourcesOpen) "−" else "+", color = link, fontSize = GregalSize.large)
            }
            if (sourcesOpen) spec.sources.forEach { (name, url) ->
                val host = url.webHost()
                Column(Modifier.fillMaxWidth().then(if (host != null) Modifier.clickable(role = Role.Button) {
                    uri.openUri(url)
                } else Modifier).heightIn(min = 48.dp).padding(horizontal = 14.dp, vertical = 8.dp),
                    verticalArrangement = Arrangement.Center) {
                    Text(name, color = if (host != null) link else Ink, style = GregalType.bodySmall)
                    if (host != null && host != name) Text(host, color = Muted, style = GregalType.caption)
                }
            }
        }
        if (spec.moreLabel.isNotEmpty() && spec.moreUrl.webHost() != null) {
            HorizontalDivider(color = Line)
            Box(Modifier.fillMaxWidth().clickable(role = Role.Button) { uri.openUri(spec.moreUrl) }
                .heightIn(min = 48.dp).padding(horizontal = 14.dp), contentAlignment = Alignment.CenterStart) {
                Text(spec.moreLabel + " ›", color = link, style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold)
            }
        }
    }
}

/** Pura: cada web una vegada (pel domini de l'enllaç; si no n'hi ha, pel nom). */
internal fun resultSourceNames(sources: List<Pair<String, String>>): List<String> =
    sources.map { (name, url) ->
        url.substringAfter("://", "").substringBefore('/').removePrefix("www.").substringBeforeLast('.').substringAfterLast('.')
            .takeIf { it.isNotBlank() } ?: name
    }.distinct()
