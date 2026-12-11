package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.outlined.Description
import androidx.compose.material.icons.rounded.Build
import androidx.compose.material.icons.rounded.Checklist
import androidx.compose.material.icons.rounded.EditNote
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Public
import androidx.compose.material.icons.rounded.QuestionAnswer
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Terminal
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/*
 * Els fitxers que ha canviat un torn, com els agents de codi al mòbil: una
 * targeta a la vista (no plegada dins de «Ha treballat») amb una fila per
 * fitxer i «+12 −0»; tocada, el diff del fitxer.
 */

/** Un fitxer canviat al torn: el camí, el que ha afegit i tret i el diff de totes les edicions. */
data class FileChange(val path: String, val added: Int, val removed: Int, val lines: List<DiffLine>)

/** «+13 −4» d'una edició: el de la seva fila (el diff que torna el servidor pot venir retallat). */
private fun editCounts(s: WorkStep, d: List<DiffLine>): Pair<Int, Int> {
    val m = DIFF_COUNTS.find(stepChip(listOf(s)).first.text)
    return if (m != null) m.groupValues[1].drop(1).toInt() to (m.groupValues[2].drop(1).toIntOrNull() ?: 0)
    else d.count { it.kind == '+' } to d.count { it.kind == '-' }
}

private val EDIT_TOOLS = setOf("edit", "patch", "write", "multiedit", "multi_edit")

/** Els fitxers canviats d'un torn, en ordre d'aparició (pur: testejable). Un mateix fitxer, una fila. */
internal fun fileChanges(steps: List<WorkStep>): List<FileChange> {
    val byPath = LinkedHashMap<String, MutableList<DiffLine>>()
    val counts = HashMap<String, Pair<Int, Int>>()
    steps.filter { it.tool in EDIT_TOOLS && it.state != StepState.Failed && it.target.isNotBlank() }.forEach { s ->
        val d = parseToolDiff(s.detail) ?: newFileLines(s) ?: return@forEach
        val acc = byPath.getOrPut(s.target) { mutableListOf() }
        // Entre dues edicions, un salt (un de sol si alguna ja en porta).
        if (acc.isNotEmpty() && acc.last().kind != '…' && d.first().kind != '…') acc += DiffLine('…', null, "")
        acc += d
        val (a, r) = editCounts(s, d)
        counts[s.target] = (counts[s.target] ?: (0 to 0)).let { (a0, r0) -> a0 + a to r0 + r }
    }
    return byPath.map { (path, lines) -> counts.getValue(path).let { (a, r) -> FileChange(path, a, r, lines) } }
}

/** Un fitxer nou (`write` no torna diff): tot el contingut com a línies afegides; null si no n'hi ha. */
private fun newFileLines(s: WorkStep): List<DiffLine>? {
    if (s.tool != "write") return null
    val o = runCatching { org.json.JSONObject(s.args) }.getOrNull() ?: return null
    if (o.optBoolean("append")) return null
    val text = o.optString("content").takeIf { it.isNotEmpty() } ?: return null
    return text.trimEnd('\n').split('\n').mapIndexed { i, l -> DiffLine('+', i + 1, l.trimEnd('\r')) }
}

/** La icona d'una eina, segons què fa (ordre, lectura, cerca, edició, web). */
internal fun toolIcon(tool: String): ImageVector = when (tool) {
    "bash", "shell", "exec", "run" -> Icons.Rounded.Terminal
    "edit", "patch", "write", "multiedit", "multi_edit" -> Icons.Rounded.EditNote
    "read", "view", "cat" -> Icons.Outlined.Description
    "grep", "glob", "search", "find" -> Icons.Rounded.Search
    "ls", "list", "list_dir" -> Icons.Rounded.FolderOpen
    "web_fetch", "web_search", "fetch", "browse" -> Icons.Rounded.Public
    "todowrite", "todo_write" -> Icons.Rounded.Checklist
    "question" -> Icons.Rounded.QuestionAnswer
    else -> Icons.Rounded.Build
}

private val ChangeMono = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 12.5.sp, lineHeight = 18.sp)

/** «+12 −3» en verd i vermell (el −0 no es diu). */
@Composable
internal fun DiffCounts(added: Int, removed: Int, style: TextStyle = ChangeMono) {
    val pal = LocalPal.current
    Text(buildAnnotatedString {
        withStyle(SpanStyle(color = pal.diffAddInk)) { append("+$added") }
        if (removed > 0) withStyle(SpanStyle(color = pal.diffDelInk)) { append(" −$removed") }
    }, style = style, maxLines = 1)
}

/** La targeta dels fitxers canviats. */
@Composable
fun CodiChanges(changes: List<FileChange>, lang: String) {
    if (changes.isEmpty()) return
    val shape = RoundedCornerShape(12.dp)
    Column(Modifier.fillMaxWidth().padding(top = 6.dp, bottom = 2.dp).clip(shape).border(1.dp, LineHi, shape).testTag("work-changes")) {
        Row(Modifier.fillMaxWidth().background(LocalPal.current.codiFons).padding(horizontal = 12.dp, vertical = 8.dp),
            verticalAlignment = Alignment.CenterVertically) {
            Text(if (changes.size == 1) tr(lang, "app.work.files1") else tr(lang, "app.work.files", changes.size),
                style = GregalType.bodySmall, color = Muted, fontWeight = FontWeight.Medium, modifier = Modifier.weight(1f))
            DiffCounts(changes.sumOf { it.added }, changes.sumOf { it.removed })
        }
        changes.forEach { c ->
            HorizontalDivider(color = Line)
            FileChangeRow(c)
        }
    }
}

@Composable
private fun FileChangeRow(c: FileChange) {
    var open by remember(c.path) { mutableStateOf(false) }
    Row(Modifier.fillMaxWidth().height(44.dp).clickable(role = Role.Button) { open = !open }.padding(horizontal = 12.dp).testTag("change-row"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Icon(Icons.Outlined.Description, null, tint = Faint, modifier = Modifier.size(16.dp))
        val name = c.path.split('/', '\\').lastOrNull { it.isNotEmpty() } ?: c.path
        val dir = c.path.removeSuffix(name).trimEnd('/', '\\').split('/', '\\').filter { it.isNotEmpty() }.takeLast(1).joinToString("")
        Text(buildAnnotatedString {
            withStyle(SpanStyle(color = Ink)) { append(name) }
            if (dir.isNotEmpty()) withStyle(SpanStyle(color = Faint)) { append("  $dir") }
        }, style = ChangeMono, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
        DiffCounts(c.added, c.removed)
        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Faint, modifier = Modifier.size(18.dp).rotate(if (open) 90f else 0f))
    }
    if (open) { HorizontalDivider(color = Line); CodiDiff(c.lines, framed = false) }
}
