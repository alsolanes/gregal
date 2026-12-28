package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/** Lives with the unsent draft, including a trip to the file picker or a configuration change. */
internal data class HomeRecipient(val id: String, val created: String) {
    constructor(wind: Wind) : this(wind.id, wind.created)
    fun resolve(winds: List<Wind>): Wind? = winds.firstOrNull { it.id == id && it.created == created }
}

/** Keep the chosen face in the same row even if a newer thread would push it out. */
internal fun homeRow(winds: List<Wind>, threads: List<WindThread>, selectedId: String): List<Wind> {
    val row = startWinds(winds, threads)
    val selected = winds.firstOrNull { it.id == selectedId } ?: return row
    if (selected in row) return row
    return row.dropLast(1) + selected
}

/** While there is something to send, keep the destination visible even if the portrait row has scrolled away. */
@Composable
internal fun HomeRecipientPicker(lang: String, winds: List<Wind>, selected: Wind?, choose: (Wind) -> Unit) {
    var open by remember { mutableStateOf(false) }
    val en = lang == "en"
    val title = if (en) "Choose a wind" else "Tria un vent"
    val color = if (selected == null) MaterialTheme.colorScheme.error else Ink
    Column(Modifier.fillMaxWidth().padding(horizontal = 16.dp)) {
        if (selected == null) Text(if (en) "The previous profile has changed or is unavailable. Choose where to send your draft."
            else "El perfil ha canviat o ja no hi és. Tria a qui vols enviar l’esborrany.",
            style = GregalType.bodySmall, color = color, modifier = Modifier.testTag("home-recipient-warning"))
        Row(Modifier.heightIn(min = 48.dp).clip(CircleShape).clickable(role = Role.Button, onClickLabel = title) { open = true }
            .padding(horizontal = 6.dp).testTag("home-recipient"), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            if (selected != null) HomePortrait(selected)
            Text(if (selected == null) title else if (en) "To ${selected.name}" else "Per a ${selected.name}",
                modifier = Modifier.weight(1f, fill = false), color = color, style = MaterialTheme.typography.labelLarge,
                maxLines = 1, overflow = TextOverflow.Ellipsis)
            Icon(Icons.Rounded.ExpandMore, null, tint = Muted, modifier = Modifier.size(18.dp))
        }
    }
    if (!open) return
    GregalDialog(onDismissRequest = { open = false }, properties = androidx.compose.ui.window.DialogProperties(usePlatformDefaultWidth = false)) {
        var query by remember { mutableStateOf("") }
        val matches = remember(lang, winds, query) { directoryResults(lang, winds, query) }
        Surface(modifier = Modifier.widthIn(max = 480.dp).padding(horizontal = 16.dp), color = SuperficieOpaca, shape = GregalShape.large) {
            Column(Modifier.fillMaxWidth().heightIn(max = 520.dp).padding(vertical = 8.dp)) {
                Row(Modifier.fillMaxWidth().padding(start = 18.dp, end = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(title, color = Ink, modifier = Modifier.weight(1f), style = MaterialTheme.typography.titleMedium)
                    IconButton(onClick = { open = false }) {
                        Icon(Icons.Rounded.Close, if (en) "Close" else "Tanca", tint = Muted)
                    }
                }
                if (winds.size > 5 || query.isNotEmpty())
                    StudioSearch(lang, query, if (en) "Search by name or role" else "Cerca per nom o ofici") { query = it }
                if (matches.isEmpty()) Text(if (en) "No matching winds" else "Cap vent coincideix amb la cerca",
                    style = GregalType.bodySmall, color = Muted, modifier = Modifier.padding(18.dp))
                key(query) {
                    LazyColumn(Modifier.fillMaxWidth().weight(1f, fill = false)) {
                        items(matches, key = { it.id }) { wind ->
                            val current = selected?.id == wind.id
                            Row(Modifier.fillMaxWidth().background(if (current) Sea.copy(alpha = .08f) else Color.Transparent)
                                .selectable(current, role = Role.RadioButton) { open = false; choose(wind) }
                                .heightIn(min = 56.dp).padding(horizontal = 18.dp, vertical = 6.dp)
                                .testTag("pick-wind-" + wind.id),
                                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                                HomePortrait(wind, 36)
                                Column(Modifier.weight(1f)) {
                                    Text(wind.name, color = Ink, style = MaterialTheme.typography.titleSmall)
                                    val role = windRoleLabel(lang, wind)
                                    if (role.isNotBlank()) Text(role, color = Muted, style = GregalType.bodySmall,
                                        maxLines = 2, overflow = TextOverflow.Ellipsis)
                                }
                                if (current) Icon(Icons.Rounded.Check, null, tint = Sea)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun HomePortrait(wind: Wind, size: Int = 26) {
    CompositionLocalProvider(LocalWindMotion provides false) {
        WindFace(size, accent = Color(wind.argb), style = wind.faceStyle)
    }
}
