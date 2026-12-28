package xyz.solanes.gregal

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.selection.triStateToggleable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.state.ToggleableState
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/** The pieces of «Import an agent»: what it says, what it found and what the user picks. */
@Composable
internal fun ImportNote(text: String, modifier: Modifier = Modifier) = Text(text, modifier, color = Muted, style = GregalType.bodySmall)

@Composable
internal fun ImportHeading(text: String) =
    Text(text, Modifier.padding(top = 8.dp), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)

/** Related rows in one card, like the Librarian's. */
@Composable
internal fun ImportGroup(content: @Composable ColumnScope.() -> Unit) =
    Surface(shape = RoundedCornerShape(18.dp), color = Superficie, border = BorderStroke(1.dp, Line), modifier = Modifier.fillMaxWidth()) {
        Column(content = content)
    }

/** An agent found on the server: the whole row opens it. */
@Composable
internal fun ImportSource(label: String, onClick: () -> Unit) = Row(
    Modifier.fillMaxWidth().clickable(role = Role.Button, onClick = onClick).heightIn(min = 54.dp).padding(horizontal = 16.dp, vertical = 8.dp),
    verticalAlignment = Alignment.CenterVertically,
) {
    Text(label, Modifier.weight(1f), color = Ink, fontSize = GregalSize.body)
    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Muted)
}

/** Reflect only the filtered rows. Clearing all is a separate, explicit action. */
@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun ImportSelection(
    lang: String, visible: List<Int>, selected: Set<Int>, learned: Set<Int>,
    onChange: (Set<Int>) -> Unit,
) {
    val n = visible.count { it in selected }
    val state = when (n) {
        0 -> ToggleableState.Off
        visible.size -> ToggleableState.On
        else -> ToggleableState.Indeterminate
    }
    val en = lang == "en"
    FlowRow(verticalArrangement = Arrangement.Center) {
        Row(
            Modifier.triStateToggleable(state, enabled = visible.isNotEmpty(), role = Role.Checkbox) {
                onChange(if (state == ToggleableState.On) selected - visible.toSet() else selected + visible)
            }.heightIn(min = 48.dp).padding(horizontal = 8.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            TriStateCheckbox(state, onClick = null, enabled = visible.isNotEmpty())
            Text(if (en) "Visible · $n of ${visible.size}" else "Visibles · $n de ${visible.size}",
                style = MaterialTheme.typography.labelLarge)
        }
        TextButton(enabled = selected.isNotEmpty(), onClick = { onChange(emptySet()) }) {
            Text(if (en) "Clear all" else "Desmarca-ho tot")
        }
        if (learned.isNotEmpty()) TextButton(
            enabled = visible.any { it in learned && it !in selected },
            onClick = { onChange(selected + visible.filter { it in learned }) },
        ) { Text(if (en) "Select learned" else "Tria les apreses") }
    }
}

/** A row that is ticked by touching any part of it. [open] adds the arrow that shows its text. */
@Composable
internal fun ImportCheck(label: String, checked: Boolean, onChange: (Boolean) -> Unit, help: String = "",
                         opened: Boolean = false, openLabel: String = "", open: (() -> Unit)? = null) = Row(
    Modifier.fillMaxWidth().toggleable(checked, role = Role.Checkbox, onValueChange = onChange)
        .heightIn(min = 48.dp).padding(start = 12.dp, end = 4.dp, top = 4.dp, bottom = 4.dp),
    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
) {
    Checkbox(checked, null)
    ImportLabel(label, help)
    if (open != null) IconButton(onClick = open) {
        Icon(if (opened) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, openLabel, tint = Muted)
    }
}

@Composable
internal fun ImportChoice(label: String, selected: Boolean, onClick: () -> Unit) = Row(
    Modifier.fillMaxWidth().selectable(selected, role = Role.RadioButton, onClick = onClick)
        .heightIn(min = 48.dp).padding(horizontal = 12.dp, vertical = 4.dp),
    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
) {
    RadioButton(selected, null)
    ImportLabel(label, "")
}

@Composable
private fun RowScope.ImportLabel(label: String, help: String) = Column(Modifier.weight(1f)) {
    Text(label, color = Ink, fontSize = GregalSize.body, maxLines = 2, overflow = TextOverflow.Ellipsis)
    if (help.isNotBlank()) Text(help, color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
}

/** What the import will do, one line per item. */
@Composable
internal fun ImportList(title: String, lines: List<String>) = ImportGroup {
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(title, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
        lines.forEach { ImportNote(it) }
    }
}
