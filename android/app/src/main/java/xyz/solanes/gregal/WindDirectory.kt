package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.MenuBook
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.FileDownload
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject

internal data class ShelfCounts(val skills: Int, val drafts: Int)

internal fun parseShelfCounts(data: JSONObject): Map<String, ShelfCounts> = buildMap {
    for (key in data.keys()) {
        val row = data.optJSONObject(key) ?: continue
        put(key, ShelfCounts(row.optInt("Skills").coerceAtLeast(0), row.optInt("Drafts").coerceAtLeast(0)))
    }
}

@Composable
internal fun rememberShelfCounts(conn: Conn, visible: Boolean, winds: List<Wind>): Map<String, ShelfCounts> {
    var counts by remember(conn) { mutableStateOf(emptyMap<String, ShelfCounts>()) }
    LaunchedEffect(conn, visible, winds) {
        if (!visible || winds.isEmpty()) return@LaunchedEffect
        counts = withContext(Dispatchers.IO) {
            runCatching { parseShelfCounts(conn.api().get("/api/winds/shelf?summary=1")) }.getOrDefault(emptyMap())
        }
    }
    return counts
}

@Composable
internal fun SkillReviewNotice(lang: String, wind: Wind, count: Int, review: () -> Unit) {
    val title = if (lang == "en") {
        if (count == 1) "One skill to review" else "$count skills to review"
    } else if (count == 1) "Una skill per revisar" else "$count skills per revisar"
    OutlinedCard(onClick = review, shape = GregalShape.lg, modifier = Modifier.fillMaxWidth()
        .padding(horizontal = 18.dp, vertical = 6.dp).testTag("draft-notice-" + wind.id)) {
        Row(Modifier.fillMaxWidth().padding(14.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Icon(Icons.AutoMirrored.Rounded.MenuBook, null, tint = Sea)
            Column(Modifier.weight(1f)) {
                Text(wind.name, fontWeight = FontWeight.SemiBold, color = Ink)
                Text(title, fontSize = GregalSize.small, color = Muted)
            }
            Text(if (lang == "en") "Review" else "Revisa", color = Sea, fontWeight = FontWeight.SemiBold)
        }
    }
}

@Composable
internal fun DirectoryActions(lang: String, create: () -> Unit, importAgent: () -> Unit) {
    val shape = RoundedCornerShape(15.dp)
    val scale = LocalDensity.current.fontScale
    BoxWithConstraints(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp)) {
        val stacked = maxWidth < 300.dp || scale > 1.24f
        val primary: @Composable (Modifier) -> Unit = { modifier ->
            Button(onClick = create, shape = shape, contentPadding = PaddingValues(8.dp),
                modifier = modifier.heightIn(min = 50.dp).testTag("create-wind")) {
                Icon(Icons.Rounded.Add, null, modifier = Modifier.size(19.dp))
                Spacer(Modifier.width(6.dp))
                Text(tr(lang, "app.company.windNewTitle"), fontWeight = FontWeight.SemiBold)
            }
        }
        val secondary: @Composable (Modifier) -> Unit = { modifier ->
            OutlinedButton(onClick = importAgent, shape = shape, contentPadding = PaddingValues(8.dp),
                modifier = modifier.heightIn(min = 50.dp).testTag("import-agent")) {
                Icon(Icons.Rounded.FileDownload, null, modifier = Modifier.size(19.dp))
                Spacer(Modifier.width(6.dp))
                Text(if (lang == "en") "Import an agent" else "Importa un agent", fontWeight = FontWeight.SemiBold)
            }
        }
        if (stacked) Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
            primary(Modifier.fillMaxWidth())
            secondary(Modifier.fillMaxWidth())
        } else Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            primary(Modifier.weight(1f).fillMaxHeight())
            secondary(Modifier.weight(1f).fillMaxHeight())
        }
    }
}

@Composable
internal fun TeamHeading(lang: String, count: Int, library: () -> Unit) {
    val en = lang == "en"
    Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 12.dp, top = 8.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        Text((if (en) "Your team" else "El teu equip") + " · " + count,
            modifier = Modifier.weight(1f).semantics { heading() }, fontWeight = FontWeight.SemiBold,
            fontSize = 17.sp, color = Ink)
        TextButton(onClick = library, modifier = Modifier.heightIn(min = 48.dp).testTag("team-library")) {
            Icon(Icons.AutoMirrored.Rounded.MenuBook, null, modifier = Modifier.size(19.dp))
            Spacer(Modifier.width(6.dp))
            Text(if (en) "Library" else "Biblioteca", fontWeight = FontWeight.SemiBold)
        }
    }
}

@Composable
internal fun DirectorySection(label: String) {
    Text(label, fontWeight = FontWeight.SemiBold, fontSize = 17.sp, color = Ink,
        modifier = Modifier.padding(start = 20.dp, top = 18.dp, bottom = 8.dp).semantics { heading() })
}
