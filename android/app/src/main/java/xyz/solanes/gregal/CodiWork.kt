package xyz.solanes.gregal

import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay

/*
 * La feina d'un torn al mode Codi (com la web, codi.css): no és cap targeta.
 * - Acabat: una fila de text gris, «Ha treballat 6s · 3 eines ›», que s'obre
 *   en una línia per eina darrere d'un filet vertical.
 * - En marxa: les eines a mesura que surten i, a sota, una sola línia viva
 *   amb un brill que hi passa per sobre.
 * - Una eina és text: el verb, l'objectiu en mono i «+4 −1»; tocada, la sortida.
 * - El raonament queda plegat. Només la línia d'activitat indica la fase actual.
 */

private val CodiMono = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 12.sp, lineHeight = 18.sp)
private val CodiRow = TextStyle(fontFamily = Cala, fontSize = 14.sp, lineHeight = 20.sp)

/** Un filet vertical a l'esquerra (el cos obert, el raonament). */
private fun Modifier.leftRule(color: Color): Modifier = drawBehind {
    drawLine(color, Offset(0f, 0f), Offset(0f, size.height), 1.dp.toPx())
}

@Composable
private fun elapsedMs(since: Long, running: Boolean): Long {
    val now by produceState(System.currentTimeMillis(), since, running) {
        while (running) { value = System.currentTimeMillis(); delay(1000) }
    }
    return (if (running) now else System.currentTimeMillis()) - since
}

/** El text que treballa: gris amb una franja més clara que hi passa (2,4 s). */
@Composable
internal fun ShimmerText(text: String, modifier: Modifier = Modifier) {
    val pal = LocalPal.current
    val base = pal.muted
    val hi = if (pal.dark) Color.White.copy(alpha = 0.92f) else Color.Black.copy(alpha = 0.85f)
    val x by rememberInfiniteTransition(label = "brill")
        .animateFloat(-0.3f, 1.3f, infiniteRepeatable(tween(2400, easing = LinearEasing)), label = "x")
    val w = 900f
    val brush = Brush.horizontalGradient(listOf(base, hi, base), startX = w * x - 160f, endX = w * x + 160f)
    Text(text, style = CodiRow.copy(brush = brush), maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = modifier)
}

@Composable
fun CodiWorkGroup(work: WorkGroup, activity: Activity?, statusLine: String, lang: String,
                  onRetro: (() -> Unit)? = null, onRetry: (() -> Unit)? = null) {
    val running = work.running
    var open by remember { mutableStateOf(false) }
    // Un torn que falla es queda obert: el que interessa és veure on.
    LaunchedEffect(work.failed, running) { if (!running) open = work.failed }
    val total = when {
        !running -> work.ended - work.started
        activity?.key == "net" -> 0L // A disconnected phone cannot tell if the server is still working.
        else -> elapsedMs(work.started, true)
    }
    Column(Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 4.dp).animateContentSize(spring(stiffness = 600f)).testTag("work-group")) {
        if (running) {
            if (work.todos.isNotEmpty()) CodiTodos(work.todos, lang)
            CodiSteps(work.steps, lang)
        } else {
            val chevron by animateFloatAsState(if (open) 90f else 0f, spring(stiffness = 700f), label = "fletxa")
            Row(
                Modifier.clip(RoundedCornerShape(8.dp))
                    .clickable(enabled = work.steps.isNotEmpty() || work.todos.isNotEmpty(), role = Role.Button) { open = !open }
                    .padding(end = 6.dp, top = 4.dp, bottom = 4.dp).testTag("work-summary"),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                if (work.failed) { Box(Modifier.size(6.dp).background(Red, CircleShape)); Spacer(Modifier.width(8.dp)) }
                Text(workSummary(work, total, lang), modifier = Modifier.weight(1f, fill = false),
                    style = CodiRow, color = Muted, maxLines = if (work.waitMs >= 1000L) 2 else 1, overflow = TextOverflow.Ellipsis)
                if (work.steps.isNotEmpty()) Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Faint,
                    modifier = Modifier.size(18.dp).rotate(chevron))
            }
            if (open) {
                Column(Modifier.padding(start = 5.dp, top = 2.dp, bottom = 6.dp).leftRule(LineHi).padding(start = 14.dp)) {
                    if (work.todos.isNotEmpty()) CodiTodos(work.todos, lang)
                    CodiSteps(work.steps, lang)
                    if (onRetro != null) Text("# " + tr(lang, "app.retro.open"), style = CodiRow, color = Faint,
                        modifier = Modifier.clip(RoundedCornerShape(6.dp)).clickable(onClick = onRetro).padding(vertical = 6.dp))
                }
            }
        }
        CodePreviews(work.previews, lang)
        if (running) {
            val stalled = activity != null && activity.key in setOf("model", "start") &&
                System.currentTimeMillis() - activity.since > 90_000
            CodiLiveLine(activity?.text ?: statusLine.ifBlank { tr(lang, "app.work.thinking") }, total,
                if (stalled) tr(lang, "app.work.stalled") else activity?.takeUnless { it.key == "think" }?.tail.orEmpty(), stalled)
            return@Column
        }
        // Els fitxers que ha canviat, a la vista: el que més interessa del torn.
        val changes = remember(work.steps) { fileChanges(work.steps) }
        CodiChanges(changes, lang)
        if (work.failed && onRetry != null) Text(tr(lang, "app.chat.retry"), style = CodiRow, color = Ink, fontWeight = FontWeight.Medium,
            modifier = Modifier.padding(top = 2.dp).clip(RoundedCornerShape(8.dp)).border(1.dp, LineHi, RoundedCornerShape(8.dp))
                .clickable(onClick = onRetry).padding(horizontal = 12.dp, vertical = 6.dp))
    }
}

/** «Ha treballat 6s · 3 eines · 1 error» (o «S'ha aturat després de 6s»). */
internal fun workSummary(work: WorkGroup, totalMs: Long, lang: String): String {
    val wait = work.waitMs.coerceIn(0L, totalMs.coerceAtLeast(0L))
    val active = (totalMs - wait).coerceAtLeast(0L)
    val workTime = if (active in 1..499L) "<1s" else shortDuration(active + 500L)
    val parts = mutableListOf(tr(lang, if (work.failed || work.stopped) "app.work.failed" else "app.work.done", workTime))
    if (wait >= 1000L) parts += tr(lang, "app.work.waited", shortDuration(wait + 500L))
    val tools = work.toolCount
    if (tools == 1) parts += tr(lang, "app.work.tool1") else if (tools > 1) parts += tr(lang, "app.work.tools", tools)
    else if (work.steps.size > 1) parts += tr(lang, "app.work.steps", work.steps.size)
    if (work.failedCount > 0) parts += tr(lang, "app.work.errors", work.failedCount)
    return parts.joinToString(" · ")
}

/** La línia viva: què fa ara (amb brill) i quanta estona fa. */
@Composable
private fun CodiLiveLine(text: String, totalMs: Long, tail: String, stalled: Boolean) {
    Row(Modifier.fillMaxWidth().padding(vertical = 6.dp).testTag("work-live"), verticalAlignment = Alignment.CenterVertically) {
        CircularProgressIndicator(Modifier.size(12.dp), color = if (stalled) Sand else Ink, strokeWidth = 1.5.dp, trackColor = LineHi)
        Spacer(Modifier.width(10.dp))
        ShimmerText(text, Modifier.weight(1f, fill = false))
        if (totalMs >= 1000) Text("  ·  " + shortDuration(totalMs), style = CodiRow, color = Faint, maxLines = 1)
    }
    if (tail.isNotBlank()) Text(tail, style = GregalType.caption, color = if (stalled) Sand else Faint, maxLines = 1,
        overflow = TextOverflow.Ellipsis)
}

@Composable
private fun CodiSteps(steps: List<WorkStep>, lang: String) {
    val notes = steps.filter { it.kind == StepKind.Think && (it.detail.isNotBlank() || it.target.isNotBlank()) }
    if (notes.isNotEmpty()) CodiThinking(notes, lang)
    workLines(steps.filterNot { it.kind == StepKind.Think }).forEach { line ->
        key(line.step?.id ?: line.calls[0][0].id) {
            val note = line.step
            if (note != null) CodiStepLine(note, lang)
            line.calls.forEach { row -> CodiToolCall(row, lang) }
        }
    }
}

/** Un pas que no és cap eina: el raonament, la narració o un avís. */
@Composable
private fun CodiStepLine(s: WorkStep, lang: String) {
    when (s.kind) {
        StepKind.Think -> Unit // Folded into the single reasoning disclosure.
        StepKind.Note -> Text(s.detail.ifBlank { s.label }, style = CodiRow, color = Muted,
            modifier = Modifier.padding(vertical = 4.dp))
        else -> {
            var open by remember(s.id) { mutableStateOf(s.state == StepState.Failed) }
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp))
                .clickable(enabled = s.detail.isNotBlank()) { open = !open }.padding(vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically) {
                // Alineat amb les eines (que porten icona).
                Spacer(Modifier.width(24.dp))
                Text(s.label, style = CodiRow, color = if (s.state == StepState.Failed) Red else Tinta, fontWeight = FontWeight.Medium, maxLines = 1)
                if (s.target.isNotBlank()) {
                    Spacer(Modifier.width(8.dp))
                    Text(s.target, style = CodiRow, color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                }
            }
            if (open) CodiOutput(s.tool, s.args, s.detail)
        }
    }
}

/** Keep all model notes behind one disclosure, independent of live status. */
@Composable
private fun CodiThinking(notes: List<WorkStep>, lang: String) {
    var open by remember(notes.first().id) { mutableStateOf(false) }
    Row(Modifier.clip(RoundedCornerShape(8.dp)).clickable(role = Role.Button) { open = !open }
        .padding(end = 6.dp, top = 4.dp, bottom = 4.dp).testTag("work-thinking"), verticalAlignment = Alignment.CenterVertically) {
        Text(traceCopy(lang, "thought"), style = CodiRow, color = Muted)
        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Faint, modifier = Modifier.size(16.dp).rotate(if (open) 90f else 0f))
    }
    if (open) Text(notes.joinToString("\n\n") { it.detail.ifBlank { it.target } },
        style = GregalType.bodySmall.copy(lineHeight = 20.sp), color = Muted,
        modifier = Modifier.padding(start = 2.dp, bottom = 6.dp).heightIn(max = 240.dp).leftRule(LineHi)
            .verticalScroll(rememberScrollState()).padding(start = 12.dp))
}

/** «+4 −1» al final de la pastilla d'una edició, separat per pintar-lo en verd i vermell. */
internal val DIFF_COUNTS = Regex(" (\\+\\d+)(?: (−\\d+))?$")

/** Una crida (o una fila «Explorat» amb les seves): verb, objectiu en mono i com ha anat. */
@Composable
private fun CodiToolCall(row: List<WorkStep>, lang: String) {
    val (chip, res) = remember(row, lang) { stepChip(row, lang) }
    val hasOutput = row.any { toolOutputShown(it.tool, it.detail).isNotBlank() }
    var open by remember(row[0].id) { mutableStateOf(false) }
    LaunchedEffect(res.state, hasOutput) { if (res.state == "failed" && hasOutput) open = true }
    val pal = LocalPal.current
    // «+4 −1»: el de la pastilla (edit, write) o, si no en porta (patch), el del diff que ha tornat.
    val fromDiff = remember(row) {
        row.singleOrNull()?.takeIf { it.tool == "patch" }?.let { s -> parseToolDiff(s.detail) }
            ?.let { d -> d.count { it.kind == '-' }.let { del -> "${shortTarget(row)} +${d.count { it.kind == '+' }}" + if (del > 0) " −$del" else "" } }
    }
    val counts = DIFF_COUNTS.find(fromDiff ?: chip.text)
    val target = if (counts != null) (fromDiff ?: chip.text).removeRange(counts.range) else chip.text
    val statusInk = when (res.state) {
        "running" -> Sea
        "failed" -> Red
        "done" -> pal.green
        else -> Muted
    }
    Row(
        Modifier.fillMaxWidth().padding(vertical = 2.dp).clip(RoundedCornerShape(12.dp))
            .background(if (open) pal.hover else statusInk.copy(alpha = .055f))
            .clickable(enabled = hasOutput || row.size > 1, role = Role.Button) { open = !open }
            .heightIn(min = 44.dp).padding(horizontal = 10.dp, vertical = 6.dp).testTag("tool-row"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        // Què fa (ordre, lectura, cerca, edició…), en una icona gris; en marxa, un cercle que gira.
        Box(Modifier.size(24.dp).background(statusInk.copy(alpha = .12f), RoundedCornerShape(7.dp)), contentAlignment = Alignment.Center) {
            if (res.state == "running") CircularProgressIndicator(Modifier.size(13.dp), color = statusInk, strokeWidth = 1.5.dp)
            else Icon(if (row.size > 1) Icons.Rounded.Search else toolIcon(row[0].tool), null,
                tint = statusInk, modifier = Modifier.size(15.dp))
        }
        Text(chip.verb.ifEmpty { chip.text }, style = CodiRow, fontWeight = FontWeight.Medium, maxLines = 1,
            color = if (res.state == "failed") Red else Tinta)
        if (chip.verb.isNotEmpty()) Text(target, style = CodiMono, color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f, fill = false))
        if (counts != null) Text(buildAnnotatedString {
            withStyle(SpanStyle(color = pal.diffAddInk)) { append(counts.groupValues[1]) }
            if (counts.groupValues[2].isNotEmpty()) withStyle(SpanStyle(color = pal.diffDelInk)) { append(" " + counts.groupValues[2]) }
        }, style = CodiMono, maxLines = 1)
        if (res.note.isNotEmpty()) Text(res.note, style = CodiMono, color = Faint, maxLines = 1)
    }
    if (open) Column(Modifier.padding(start = 24.dp, bottom = 4.dp)) {
        if (row.size == 1) CodiOutput(row[0].tool, row[0].args, row[0].detail)
        else row.forEach { c -> CodiToolCall(listOf(c), lang) }
    }
}

/** El camí curt d'una crida (les dues darreres parts), com la pastilla. */
private fun shortTarget(row: List<WorkStep>): String =
    row[0].target.split('/', '\\').filter { it.isNotEmpty() }.takeLast(2).joinToString("/")

/** La sortida d'una crida: un bloc de codi pla amb un filet (l'edició, com a diff). */
@Composable
internal fun CodiOutput(tool: String, args: String, output: String) {
    val text = toolOutputShown(tool, output)
    if (text.isBlank()) return
    // Una edició: només el diff (la frase del servidor amb el camí ja la diu la fila).
    val diff = remember(text) { parseToolDiff(text) }
    if (diff != null) return CodiDiff(diff)
    Box(Modifier.fillMaxWidth().padding(top = 4.dp, bottom = 6.dp).clip(RoundedCornerShape(8.dp))
        .background(CodiFons).border(1.dp, Line, RoundedCornerShape(8.dp))) {
        Text(text.take(4000), style = CodiMono, color = Tinta, maxLines = 40, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.heightIn(max = 360.dp).verticalScroll(rememberScrollState())
                .horizontalScroll(rememberScrollState()).padding(horizontal = 12.dp, vertical = 8.dp))
    }
}

/** La llista de tasques del torn: discreta, en gris; la que fa ara, en tinta. */
@Composable
private fun CodiTodos(todos: List<TodoItem>, lang: String) {
    Column(Modifier.fillMaxWidth().padding(vertical = 4.dp).testTag("work-todos"), verticalArrangement = Arrangement.spacedBy(3.dp)) {
        Text(tr(lang, "app.work.todoTitle") + "  " + todos.count { it.done } + "/" + todos.size, style = GregalType.caption, color = Faint)
        todos.forEach { t ->
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.size(14.dp).clip(RoundedCornerShape(4.dp))
                    .border(1.dp, if (t.working) Ink else LineHi, RoundedCornerShape(4.dp)), contentAlignment = Alignment.Center) {
                    if (t.done) Icon(Icons.Rounded.Check, null, tint = Faint, modifier = Modifier.size(11.dp))
                }
                Spacer(Modifier.width(10.dp))
                Text(t.text, style = CodiRow, color = if (t.working) Ink else if (t.done) Faint else Muted,
                    fontWeight = if (t.working) FontWeight.Medium else FontWeight.Normal,
                    textDecoration = if (t.done) TextDecoration.LineThrough else null)
            }
        }
    }
}
