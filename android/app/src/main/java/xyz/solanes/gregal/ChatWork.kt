package xyz.solanes.gregal

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Build
import androidx.compose.material.icons.automirrored.rounded.CompareArrows
import androidx.compose.material.icons.rounded.Image
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Checklist
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.ForkRight
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Science
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.LockOpen
import androidx.compose.material.icons.rounded.Mic
import androidx.compose.material.icons.rounded.OpenInBrowser
import androidx.compose.material.icons.rounded.Send
import androidx.compose.material.icons.rounded.Stop
import androidx.compose.material.icons.rounded.Terminal
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Surface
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
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay

/** Rellotge que avança cada segon mentre `running` (només recompon la capçalera). */
@Composable
private fun elapsedSince(since: Long, running: Boolean): Long {
    val now by produceState(System.currentTimeMillis(), since, running) {
        while (running) {
            value = System.currentTimeMillis()
            delay(1000)
        }
    }
    return (if (running) now else System.currentTimeMillis()) - since
}

/** Tres barres d'onada que pugen i baixen: l'agent és viu. */
@Composable
fun WaveBars(color: Color, modifier: Modifier = Modifier) {
    val t = rememberInfiniteTransition(label = "onada")
    val phase by t.animateFloat(0f, 1f, infiniteRepeatable(tween(900, easing = LinearEasing)), label = "fase")
    Canvas(modifier.size(16.dp)) {
        val w = size.width / 5f
        for (i in 0 until 3) {
            val p = (phase + i * 0.22f) % 1f
            val h = size.height * (0.35f + 0.65f * kotlin.math.abs(kotlin.math.sin(p * Math.PI)).toFloat())
            drawRoundRect(
                color, topLeft = Offset(w * (i * 2), (size.height - h) / 2f),
                size = Size(w, h), cornerRadius = CornerRadius(w / 2f, w / 2f),
            )
        }
    }
}

/** Franja de llum que recorre la vora de dalt mentre l'agent treballa. */
@Composable
private fun SweepLine(colors: List<Color>) {
    val t = rememberInfiniteTransition(label = "escombrada")
    val x by t.animateFloat(-0.4f, 1.4f, infiniteRepeatable(tween(1600, easing = FastOutSlowInEasing)), label = "x")
    Canvas(Modifier.fillMaxWidth().height(2.dp)) {
        val w = size.width
        drawRect(Brush.horizontalGradient(
            listOf(Color.Transparent) + colors + listOf(Color.Transparent),
            startX = w * (x - 0.35f), endX = w * (x + 0.35f),
        ))
    }
}

/**
 * El treball d'un torn en una sola targeta plegable (com la web): en curs
 * mostra què fa ara i quanta estona fa; acabat, un resum d'una línia
 * («Ha treballat 32s · 5 eines») que es desplega en una línia de temps.
 */
@Composable
@android.annotation.SuppressLint("UnusedContentLambdaTargetStateParameter")
fun WorkGroupCard(work: WorkGroup, activity: Activity?, statusLine: String, lang: String, onRetro: (() -> Unit)? = null, onRetry: (() -> Unit)? = null) {
    val running = work.running
    // Com a la web: obert mentre treballa (s'hi veu la narració i les eines
    // que va fent) i plegat en acabar. Un torn que falla es queda obert: el
    // que interessa és veure on.
    var open by remember { mutableStateOf(running) }
    LaunchedEffect(work.failed, running) { if (!running) open = work.failed }
    val elapsed = elapsedSince(work.started, running)
    val total = if (running) elapsed else work.ended - work.started
    val stalled = running && activity != null && activity.key in setOf("model", "start") &&
        System.currentTimeMillis() - activity.since > 90_000
    val chevron by animateFloatAsState(if (open) 180f else 0f, spring(stiffness = 600f), label = "fletxa")
    val border = when {
        running -> Sea.copy(alpha = 0.35f)
        work.failed -> Red.copy(alpha = 0.45f)
        // Plegat i acabat és una línia de resum, no una caixa: la resposta
        // de sota és el que importa. Obert, el fons ja el separa (sense vora).
        else -> Color.Transparent
    }
    Surface(
        shape = GregalShape.large,
        color = if (running || work.failed || open) Superficie else Color.Transparent,
        border = BorderStroke(1.dp, border),
        modifier = Modifier.fillMaxWidth().padding(horizontal = 2.dp, vertical = 6.dp),
    ) {
        Column(Modifier.animateContentSize(spring(stiffness = 500f))) {
            if (running) SweepLine(listOf(Sea, Onada, Lila))
            Row(
                Modifier.fillMaxWidth()
                    .clickable(enabled = work.steps.isNotEmpty(), role = Role.Button) { open = !open }
                    .padding(horizontal = 14.dp, vertical = 11.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(Modifier.size(26.dp), contentAlignment = Alignment.Center) {
                    when {
                        // La marca de Gregal treballant; encallat, les barres en sorra.
                        running && !stalled -> GregalWorkingMark(26, Sea)
                        running -> WaveBars(Sand)
                        work.failed -> StatusDot(Red, "!")
                        work.stopped -> StatusDot(Muted, "■")
                        else -> StatusDot(Green, null)
                    }
                }
                Spacer(Modifier.width(10.dp))
                Column(Modifier.weight(1f)) {
                    val title = if (running) {
                        (activity?.text ?: tr(lang, "app.work.thinking")) +
                            if (total >= 3000) " · " + shortDuration(total) else ""
                    } else {
                        val parts = mutableListOf(tr(lang, if (work.failed || work.stopped) "app.work.failed" else "app.work.done", shortDuration(total)))
                        val tools = work.toolCount
                        if (tools == 1) parts += tr(lang, "app.work.tool1") else if (tools > 1) parts += tr(lang, "app.work.tools", tools)
                        else if (work.steps.size > 1) parts += tr(lang, "app.work.steps", work.steps.size)
                        if (work.failedCount > 0) parts += tr(lang, "app.work.errors", work.failedCount)
                        parts.joinToString(" · ")
                    }
                    AnimatedContent(
                        targetState = title.substringBefore(" · ").let { if (running) activity?.key ?: "" else "done" },
                        transitionSpec = {
                            (fadeIn(tween(180)) + slideInVertically { it / 2 }) togetherWith
                                (fadeOut(tween(120)) + slideOutVertically { -it / 2 })
                        },
                        label = "activitat",
                    ) { _ ->
                        Text(
                            title, color = if (running) Ink else Muted, fontSize = GregalSize.body,
                            fontWeight = if (running) FontWeight.SemiBold else FontWeight.Medium,
                            maxLines = 1, overflow = TextOverflow.Ellipsis,
                        )
                    }
                    val sub = when {
                        stalled -> tr(lang, "app.work.stalled")
                        running && !activity?.tail.isNullOrBlank() -> activity?.tail.orEmpty()
                        running && work.steps.isNotEmpty() -> work.steps.last().let { s -> listOf(s.label, s.target).filter { it.isNotBlank() }.joinToString(" · ") }
                        running -> statusLine
                        else -> ""
                    }
                    if (sub.isNotBlank()) {
                        Text(sub, color = if (stalled) Sand else Faint, fontSize = GregalSize.caption, maxLines = 1,
                            overflow = TextOverflow.Ellipsis, modifier = Modifier.padding(top = 1.dp))
                    }
                }
                // El #retro d'aquest torn: el xat amb els agents sobre què han fet.
                if (!running && onRetro != null) {
                    Surface(
                        shape = RoundedCornerShape(50), color = SeaSoft(0.13f),
                        modifier = Modifier.padding(end = 4.dp).clip(RoundedCornerShape(50)).clickable(onClick = onRetro),
                    ) {
                        Row(Modifier.padding(horizontal = 10.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                            Text("#", color = Sea, fontWeight = FontWeight.Bold, fontSize = GregalSize.small)
                            Spacer(Modifier.width(3.dp))
                            Text(tr(lang, "app.retro.open"), color = Sea, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.caption)
                        }
                    }
                }
                if (work.failed && !running && onRetry != null) {
                    Surface(
                        shape = RoundedCornerShape(50), color = Red.copy(alpha = 0.12f),
                        modifier = Modifier.padding(end = 4.dp).clip(RoundedCornerShape(50)).clickable(onClick = onRetry),
                    ) {
                        Row(Modifier.padding(horizontal = 10.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.Refresh, null, tint = Red, modifier = Modifier.size(14.dp))
                            Spacer(Modifier.width(3.dp))
                            Text(tr(lang, "app.chat.retry"), color = Red, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.caption)
                        }
                    }
                }
                if (work.steps.isNotEmpty()) {
                    Icon(Icons.Rounded.KeyboardArrowDown, null, tint = Muted,
                        modifier = Modifier.size(22.dp).rotate(chevron))
                }
            }
            // La llista de tasques del torn (todowrite), com a la web i Claude Code:
            // sempre a la vista mentre treballa; acabat, només amb la targeta oberta.
            if (work.todos.isNotEmpty() && (running || open)) TodoChecklist(work.todos, lang)
            if (open && work.steps.isNotEmpty()) {
                Column(Modifier.padding(start = 14.dp, end = 12.dp, bottom = 10.dp)) {
                    val lines = workLines(work.steps)
                    lines.forEachIndexed { i, line ->
                        key(line.step?.id ?: line.calls[0][0].id) {
                            if (line.calls.isEmpty()) StepRow(line.step!!, last = i == lines.lastIndex, lang = lang)
                            else SentenceRow(line, last = i == lines.lastIndex, lang = lang)
                        }
                    }
                }
            }
        }
    }
}

/** La llista de tasques: casella verda les fetes, l'accent per a la que fa ara, buides les pendents. */
@Composable
internal fun TodoChecklist(todos: List<TodoItem>, lang: String) {
    val fetes = todos.count { it.done }
    Column(Modifier.fillMaxWidth().padding(start = 14.dp, end = 14.dp, bottom = 10.dp).testTag("work-todos"),
        verticalArrangement = Arrangement.spacedBy(2.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(bottom = 4.dp)) {
            Text(tr(lang, "app.work.todoTitle"), color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.width(8.dp))
            Text("$fetes/${todos.size}", color = Sea, fontSize = GregalSize.label, fontWeight = FontWeight.Bold,
                modifier = Modifier.clip(RoundedCornerShape(50)).background(Sea.copy(alpha = 0.14f)).padding(horizontal = 7.dp, vertical = 1.dp))
        }
        todos.forEach { t ->
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp))
                .background(if (t.working) Sea.copy(alpha = 0.10f) else Color.Transparent)
                .padding(horizontal = 6.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.size(16.dp).clip(RoundedCornerShape(if (t.working) 50 else 4))
                    .background(if (t.done) Green else Color.Transparent)
                    .border(1.5.dp, if (t.done) Green else if (t.working) Sea else LineHi, RoundedCornerShape(if (t.working) 50 else 4)),
                    contentAlignment = Alignment.Center) {
                    if (t.done) Icon(Icons.Rounded.Check, null, tint = Pagina, modifier = Modifier.size(12.dp))
                }
                Spacer(Modifier.width(10.dp))
                Text(t.text, color = if (t.done) Faint else Ink, fontSize = GregalSize.small,
                    fontWeight = if (t.working) FontWeight.SemiBold else FontWeight.Normal)
            }
        }
    }
}

@Composable
private fun StatusDot(color: Color, mark: String?) {
    Box(Modifier.size(20.dp).background(color.copy(alpha = 0.16f), CircleShape), contentAlignment = Alignment.Center) {
        if (mark == null) Icon(Icons.Rounded.Check, null, tint = color, modifier = Modifier.size(13.dp))
        else Text(mark, color = color, fontSize = GregalSize.caption, fontWeight = FontWeight.Bold)
    }
}

/**
 * Un pas de la línia de temps: punt d'estat, acció, objectiu i detall plegable.
 * Amb `fold`, és la fila «Explorat» i el que es desplega són els seus passos.
 */
@Composable
private fun StepRow(s: WorkStep, last: Boolean, lang: String, fold: List<WorkStep> = emptyList(), open: Boolean = false) {
    var showDetail by remember(s.id) { mutableStateOf(open) }
    // Els errors no s'amaguen, tampoc dins una fila «Explorat».
    val foldFailed = fold.any { it.state == StepState.Failed }
    LaunchedEffect(foldFailed) { if (foldFailed) showDetail = true }
    val color = when {
        s.state == StepState.Running -> Sea
        s.state == StepState.Failed -> Red
        s.kind == StepKind.User -> Sand
        s.kind == StepKind.Warn -> Sand
        s.kind == StepKind.Think || s.kind == StepKind.Note -> Lila
        s.kind == StepKind.Delegate -> Onada
        s.kind == StepKind.Tool -> Green
        else -> Muted
    }
    TimelineRow(color, running = s.state == StepState.Running, last = last) {
        Column(
            Modifier.weight(1f)
                .clip(RoundedCornerShape(8.dp))
                .then(if (s.detail.isNotBlank() && fold.isEmpty()) Modifier.clickable { showDetail = !showDetail } else Modifier)
                .padding(start = 6.dp, end = 4.dp, top = 2.dp, bottom = 8.dp),
        ) {
            // A la fila «Explorat» només la capçalera plega: tocar un pas de dins no la tanca.
            Column(if (fold.isNotEmpty()) Modifier.fillMaxWidth().clickable(role = Role.Button) { showDetail = !showDetail } else Modifier) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(s.label, color = Ink, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold,
                        maxLines = if (s.kind == StepKind.Note || s.kind == StepKind.Info) 2 else 1,
                        overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
                    if (s.meta.isNotBlank()) {
                        Spacer(Modifier.width(6.dp))
                        Text(s.meta, color = Faint, fontSize = GregalSize.caption, maxLines = 1)
                    }
                }
                if (s.target.isNotBlank()) {
                    Text(s.target, color = Muted, fontSize = GregalSize.caption,
                        fontFamily = if (s.kind == StepKind.Tool && fold.isEmpty()) FontFamily.Monospace else FontFamily.Default,
                        maxLines = 2, overflow = TextOverflow.Ellipsis)
                }
            }
            if (showDetail && fold.isNotEmpty()) {
                Column(Modifier.padding(top = 6.dp)) {
                    fold.forEachIndexed { j, c -> StepRow(c, last = j == fold.lastIndex, lang = lang) }
                }
            } else if (showDetail) {
                Surface(shape = RoundedCornerShape(8.dp), color = CodeDark,
                    modifier = Modifier.fillMaxWidth().padding(top = 6.dp)) {
                    Text(
                        toolOutputShown(s.tool, s.detail).take(2500), color = Tinta, fontSize = GregalSize.caption, lineHeight = 16.sp,
                        fontFamily = FontFamily.Monospace, maxLines = 24, overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.heightIn(max = 360.dp).horizontalScroll(rememberScrollState()).padding(10.dp),
                    )
                }
            }
        }
    }
}

/** La columna de la línia de temps (punt d'estat i traç cap al pas següent) i el contingut al costat. */
@Composable
private fun TimelineRow(color: Color, running: Boolean, last: Boolean, content: @Composable RowScope.() -> Unit) {
    val lineColor = Line
    Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min)) {
        Box(Modifier.width(22.dp).fillMaxHeight()) {
            if (!last) Canvas(Modifier.fillMaxHeight().width(22.dp)) {
                drawLine(lineColor,Offset(size.width / 2, 18.dp.toPx()), Offset(size.width / 2, size.height), 1.5.dp.toPx())
            }
            Box(Modifier.padding(top = 5.dp).size(22.dp, 12.dp), contentAlignment = Alignment.Center) {
                if (running) PulsingDot(color) else
                    Box(Modifier.size(8.dp).background(color, CircleShape))
            }
        }
        content()
    }
}

/**
 * Les eines dins de frases (com la web): la narració que precedeix unes
 * crides, o una frase de Gregal en gris si el model no n'ha dit cap, amb una
 * pastilla per crida. Com a la web, en una sola línia: les pastilles surten
 * en tocar la frase (o soles mentre treballa o si alguna falla). El detall
 * d'una crida s'obre a sota en tocar-ne la pastilla; les que fallen ja hi
 * surten obertes.
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun SentenceRow(line: WorkLine, last: Boolean, lang: String) {
    val chips = line.calls.map { stepChip(it, lang) }
    val failed = line.calls.filterIndexed { j, _ -> chips[j].second.state == "failed" }.map { it[0].id }.toSet()
    var opened by remember { mutableStateOf(failed) }
    var unfolded by remember { mutableStateOf(false) }
    // Només les que fallen de nou s'obren soles: una que ja has tancat es queda tancada.
    var seenFailed by remember { mutableStateOf(failed) }
    LaunchedEffect(failed) {
        opened = opened + (failed - seenFailed)
        seenFailed = seenFailed + failed
    }
    val running = chips.any { it.second.state == "running" }
    val note = line.step
    val color = when {
        running -> Sea
        failed.isNotEmpty() -> Red
        note != null -> Lila
        else -> Muted
    }
    TimelineRow(color, running = running, last = last) {
        Column(Modifier.weight(1f).padding(start = 6.dp, end = 4.dp, top = 2.dp, bottom = 8.dp)) {
            val showChips = unfolded || running || failed.isNotEmpty()
            val arrow = if (running || failed.isNotEmpty()) "" else if (showChips) "⌄" else "›"
            Row(Modifier.clickable(role = Role.Button) { unfolded = !unfolded }.testTag("work-sentence"),
                horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                if (note != null) Text(note.detail.ifBlank { note.label }, color = Ink, fontSize = GregalSize.small, modifier = Modifier.weight(1f, fill = false))
                else Text(toolSentence(line.calls.flatten().map { it.tool to it.args }, lang, running), color = Muted, fontSize = GregalSize.small, modifier = Modifier.weight(1f, fill = false))
                if (arrow.isNotEmpty()) Text(arrow, color = Muted, fontSize = GregalSize.small)
            }
            if (showChips) FlowRow(
                Modifier.padding(top = 5.dp),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
                verticalArrangement = Arrangement.spacedBy(5.dp),
            ) {
                line.calls.forEachIndexed { j, row ->
                    val id = row[0].id
                    StepChip(chips[j].first, chips[j].second, open = id in opened) {
                        opened = if (id in opened) opened - id else opened + id
                    }
                }
            }
            val shown = if (showChips) line.calls.indices.filter { line.calls[it][0].id in opened } else emptyList()
            shown.forEachIndexed { j, k ->
                val row = line.calls[k]
                key(row[0].id) {
                    Box(Modifier.padding(top = 6.dp)) {
                        if (row.size == 1) StepRow(row[0], last = j == shown.lastIndex, lang = lang, open = true)
                        else {
                            val sum = exploreSummary(row.map { it.explore }, lang)
                            val state = when (chips[k].second.state) {
                                "running" -> StepState.Running
                                "failed" -> StepState.Failed
                                else -> StepState.Ok
                            }
                            StepRow(WorkStep("fold-" + row[0].id, StepKind.Tool, sum.label, sum.target, state = state),
                                last = j == shown.lastIndex, lang = lang, fold = row, open = true)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun StepChip(chip: ToolChip, res: ToolOutcome, open: Boolean, onClick: () -> Unit) {
    val color = when (res.state) {
        "running" -> Sea
        "failed" -> Red
        "quiet" -> Faint
        else -> Muted
    }
    Surface(
        shape = RoundedCornerShape(10.dp),
        color = if (open) color.copy(alpha = 0.16f) else Superficie,
        border = BorderStroke(1.dp, color.copy(alpha = if (open) 0.45f else 0.22f)),
        modifier = Modifier.clip(RoundedCornerShape(10.dp)).clickable(role = Role.Button, onClick = onClick),
    ) {
        Row(Modifier.padding(horizontal = 10.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(chipIcon(chip.icon), null, tint = color, modifier = Modifier.size(13.dp))
            Spacer(Modifier.width(6.dp))
            Text(
                chip.text + if (res.note.isNotEmpty()) " · ${res.note}" else "",
                color = if (res.state == "done") Tinta else color, fontSize = GregalSize.caption,
                maxLines = 1, overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

private fun chipIcon(icon: String): ImageVector = when (icon) {
    "search" -> Icons.Rounded.Search
    "read" -> Icons.Rounded.Description
    "edit" -> Icons.Rounded.Edit
    "test" -> Icons.Rounded.Science
    "run" -> Icons.Rounded.Terminal
    "git" -> Icons.Rounded.ForkRight
    "web" -> Icons.Rounded.Language
    "browser" -> Icons.Rounded.OpenInBrowser
    else -> Icons.Rounded.Build
}

@Composable
private fun PulsingDot(color: Color) {
    val t = rememberInfiniteTransition(label = "pols")
    val r by t.animateFloat(0.6f, 1.25f, infiniteRepeatable(tween(800), RepeatMode.Reverse), label = "r")
    Canvas(Modifier.size(12.dp)) {
        drawCircle(color.copy(alpha = 0.25f), radius = size.minDimension / 2 * r)
        drawCircle(color, radius = size.minDimension / 4)
    }
}

/** La resposta mentre s'escriu: el mateix markdown i un cursor que respira. */
@Composable
fun LiveAnswer(text: String, lang: String) {
    Column(Modifier.fillMaxWidth()) {
        AssistantResponse(text, lang, streaming = true)
        val t = rememberInfiniteTransition(label = "cursor")
        val a = t.animateFloat(1f, 0.15f, infiniteRepeatable(tween(520), RepeatMode.Reverse), label = "a")
        // L'alfa es llegeix a la capa de dibuix: llegida a la composició,
        // el cursor recompondria la resposta sencera 60 cops per segon.
        Box(Modifier.padding(start = 8.dp, bottom = 6.dp).size(9.dp, 16.dp)
            .graphicsLayer { alpha = a.value }
            .background(Sea, RoundedCornerShape(2.dp)))
    }
}

// --- Composer: Pregunta/Planifica/Actua, modes avançats i permisos ---

/**
 * «Planifica primer» (com els agents actuals i la web): un sol mode, i una
 * pastilla que, encesa, fa que proposi un pla i no toqui res fins que
 * l'aprovis. S'amaga a només lectura.
 */
@Composable
fun PlanFirstToggle(on: Boolean, enabled: Boolean, lang: String, onToggle: () -> Unit) {
    Row(
        Modifier.height(36.dp).clip(RoundedCornerShape(50))
            .background(if (on) SeaSoft(0.14f) else Color.Transparent)
            .clickable(enabled = enabled, role = Role.Switch, onClick = onToggle)
            .semantics { contentDescription = tr(lang, "app.mode.planFirst") + " · " + tr(lang, "app.mode.planFirstHelp") }
            .padding(horizontal = 11.dp).testTag("plan-first"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(5.dp),
    ) {
        Icon(Icons.Rounded.Checklist, null, tint = if (on) Sea else Muted, modifier = Modifier.size(16.dp))
        Text(tr(lang, "app.mode.planFirst"), color = if (on) Sea else Tinta, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold, maxLines = 1)
    }
}

/** Xip damunt del composer per a un mode especial o uns permisos no habituals. */
@Composable
fun ComposerChip(text: String, color: Color, icon: (@Composable () -> Unit)?, onClick: () -> Unit, onClose: (() -> Unit)?) {
    Surface(
        shape = RoundedCornerShape(50), color = color.copy(alpha = 0.13f),
        border = BorderStroke(1.dp, color.copy(alpha = 0.35f)),
        modifier = Modifier.clip(RoundedCornerShape(50)).clickable(onClick = onClick),
    ) {
        Row(Modifier.padding(start = 10.dp, end = if (onClose != null) 2.dp else 12.dp), verticalAlignment = Alignment.CenterVertically) {
            if (icon != null) { icon(); Spacer(Modifier.width(6.dp)) }
            Text(text, color = color, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold,
                maxLines = 1, modifier = Modifier.padding(vertical = 7.dp))
            if (onClose != null) {
                IconButton(onClick = onClose, modifier = Modifier.size(44.dp)) {
                    Icon(Icons.Rounded.Close, null, tint = color, modifier = Modifier.size(15.dp))
                }
            }
        }
    }
}

@Composable
fun PermIcon(open: Boolean, color: Color) =
    Icon(if (open) Icons.Rounded.LockOpen else Icons.Rounded.Lock, null, tint = color, modifier = Modifier.size(15.dp))

/**
 * Un sol botó a la dreta: atura si treballa, envia si hi ha text, dicta si
 * està buit. Canvia de forma amb una animació curta.
 */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun SendStopButton(busy: Boolean, canSend: Boolean, voice: Boolean, lang: String,
                   onSend: () -> Unit, onStop: () -> Unit, onVoice: () -> Unit, onInterrupt: (() -> Unit)? = null) {
    // Camp buit i veu disponible -> micròfon: el botó fa el que mostra.
    // Sense veu, manté Send (apagat) perquè no hi ha res més a tocar.
    val mode = when { busy && !canSend -> 2; canSend -> 1; voice -> 0; else -> 1 }
    Box(
        Modifier.size(48.dp).clip(CircleShape).combinedClickable(
            onClick = { when (mode) { 2 -> onStop(); 1 -> if (canSend) onSend(); else -> onVoice() } },
            // Mentre treballa: mantenir premut interromp i li diu ara.
            onLongClick = if (busy && canSend && onInterrupt != null) onInterrupt else null,
        ).semantics {
            contentDescription = tr(lang, when (mode) { 2 -> "app.chat.stop"; 0 -> "app.chat.dictate"; else -> "app.chat.send" })
        },
        contentAlignment = Alignment.Center,
    ) {
        AnimatedContent(targetState = mode, transitionSpec = {
            (fadeIn(tween(140)) + androidx.compose.animation.scaleIn(initialScale = 0.7f)) togetherWith
                (fadeOut(tween(100)) + androidx.compose.animation.scaleOut(targetScale = 0.7f))
        }, label = "enviar") { m ->
            when (m) {
                0 -> Icon(Icons.Rounded.Mic, tr(lang, "app.chat.dictate"), tint = Muted, modifier = Modifier.size(23.dp))
                2 -> Surface(color = Ink, shape = CircleShape, modifier = Modifier.size(36.dp)) {
                    Box(contentAlignment = Alignment.Center) {
                        Icon(Icons.Rounded.Stop, tr(lang, "app.chat.stop"), tint = Superficie, modifier = Modifier.size(18.dp))
                    }
                }
                else -> Surface(color = if (canSend) (if (busy) Sand else Sea) else CodeDark, shape = CircleShape, modifier = Modifier.size(36.dp)) {
                    Box(contentAlignment = Alignment.Center) {
                        Icon(Icons.Rounded.Send, null, tint = if (canSend) OnSea else Muted, modifier = Modifier.size(17.dp))
                    }
                }
            }
        }
    }
}

/** Menú «+»: adjuntar, comparar models, modes avançats i permisos. */
@Composable
fun ComposerPlusMenu(
    expanded: Boolean, onClose: () -> Unit, lang: String, st: ServerState,
    canUseInput: Boolean, canAttach: Boolean,
    onAttach: () -> Unit, onCompare: () -> Unit,
    onMode: (String) -> Unit, onPerm: () -> Unit,
    onAttachDoc: () -> Unit = {},
) {
    androidx.compose.material3.DropdownMenu(expanded = expanded, onDismissRequest = onClose) {
        @Composable
        fun item(label: String, help: String = "", enabled: Boolean = true, checked: Boolean = false,
            icon: androidx.compose.ui.graphics.vector.ImageVector? = null, onClick: () -> Unit) {
            androidx.compose.material3.DropdownMenuItem(
                enabled = enabled,
                // Les mateixes icones que el «+» de Vents (VentsComposer): dibuixades, no emoji.
                leadingIcon = icon?.let { { Icon(it, null, tint = if (enabled) Sea else Faint) } },
                text = {
                    Column {
                        Text(label, color = if (enabled) Ink else Faint, fontSize = GregalSize.body)
                        if (help.isNotEmpty()) Text(help, color = Faint, fontSize = GregalSize.caption, maxLines = 2)
                    }
                },
                trailingIcon = if (checked) ({ Icon(Icons.Rounded.Check, null, tint = Sea) }) else null,
                onClick = { onClick(); onClose() },
            )
        }
        item(tr(lang, "app.composer.attach"), enabled = canAttach, icon = Icons.Rounded.Image, onClick = onAttach)
        item(tr(lang, "app.composer.attachDoc"), tr(lang, "app.composer.attachDocHelp"), icon = Icons.Rounded.Description, onClick = onAttachDoc)
        item(tr(lang, "app.composer.compare"), enabled = canUseInput, icon = Icons.AutoMirrored.Rounded.CompareArrows, onClick = onCompare)
        androidx.compose.material3.HorizontalDivider(color = Line)
        Text(tr(lang, "app.mode.more"), Modifier.padding(horizontal = 14.dp, vertical = 6.dp),
            color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.Bold)
        // «Planifica primer» viu aquí: al compositor només surt quan és encès.
        if (uiModeOf(st.mode) != "chat") item(tr(lang, "app.mode.planFirst"), tr(lang, "app.mode.planFirstHelp"),
            checked = uiModeOf(st.mode) == "plan", icon = Icons.Rounded.Checklist) { onMode(planFirstTarget(st.mode)) }
        item(tr(lang, "app.mode.goal"), tr(lang, "app.mode.goalHelp"), checked = st.mode == "goal") { onMode("goal") }
        item(tr(lang, "app.mode.debug"), tr(lang, "app.mode.debugHelp"), checked = st.mode == "debug") { onMode("debug") }
        if (st.mode in setOf("goal", "debug")) item(tr(lang, "app.mode.exit")) { onMode("act") }
        androidx.compose.material3.HorizontalDivider(color = Line)
        // El permís en curs i el revisor viuen aquí (i al cadenat), no en una
        // pastilla fixa sobre el camp.
        val readOnly = uiModeOf(st.mode) == "chat"
        item(tr(lang, "app.perm.title") + " · " + tr(lang, "app.perm." + permSelected(st.mode, st.access)),
            if (st.autoReview && !readOnly) tr(lang, "prefs.reviewer") else "",
            icon = if (st.access == "full" && !readOnly) Icons.Rounded.LockOpen else Icons.Rounded.Lock, onClick = onPerm)
    }
}

/** Permís d'Actua (com la web i el TUI): demana, edicions o autonomia total. */
@Composable
fun PermissionDialog(st: ServerState, lang: String, onPick: (String) -> Unit, onClose: () -> Unit,
    /** Codi: «Només lectura» és el primer permís (el mode chat). Als vents no hi és. */
    readOnly: Boolean = false) {
    val cur = if (readOnly) permSelected(st.mode, st.access) else st.access
    androidx.compose.material3.AlertDialog(
        onDismissRequest = onClose,
        title = { Text(tr(lang, "app.perm.title")) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                // Al pla no es canvia res fins que l'aproves: triar-ne un passa a Actua.
                if (uiModeOf(st.mode) == "plan" || (!readOnly && uiModeOf(st.mode) != "act")) {
                    Text(tr(lang, "app.perm.appliesInAct"), color = Muted, fontSize = GregalSize.caption)
                }
                (if (readOnly) PERM_CHOICES else ACCESSES).forEach { id ->
                    val l = "app.perm.$id"
                    val h = "app.perm.${id}Help"
                    val sel = id == cur
                    Surface(
                        shape = RoundedCornerShape(14.dp),
                        color = if (sel) SeaSoft(0.12f) else CodeDark,
                        border = BorderStroke(1.dp, if (sel) Sea.copy(alpha = 0.5f) else Color.Transparent),
                        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp))
                            .clickable(role = Role.RadioButton) { onPick(id) }.testTag("perm-$id"),
                    ) {
                        Row(Modifier.padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                            PermIcon(id == "full", if (id == "full") Sand else if (sel) Sea else Muted)
                            Spacer(Modifier.width(10.dp))
                            Column(Modifier.weight(1f)) {
                                Text(tr(lang, l), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
                                Text(tr(lang, h), color = Muted, fontSize = GregalSize.caption)
                            }
                            if (sel) Icon(Icons.Rounded.Check, null, tint = Sea, modifier = Modifier.size(18.dp))
                        }
                    }
                }
            }
        },
        confirmButton = { androidx.compose.material3.TextButton(onClick = onClose) { Text(tr(lang, "btn.close")) } },
    )
}

/**
 * Missatges escrits mentre l'agent treballa: esperen a la cua i surten sols en
 * acabar el torn. Tocar-los (o «Ara») els hi diu ja, com a steer; × els treu.
 */
@Composable
fun QueuedMessages(queue: List<String>, lang: String, canSteer: Boolean, onSteer: (Int) -> Unit, onRemove: (Int) -> Unit) {
    if (queue.isEmpty()) return
    Column(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 2.dp).testTag("queued-messages"),
        verticalArrangement = Arrangement.spacedBy(4.dp)) {
        queue.forEachIndexed { i, text ->
            Surface(shape = RoundedCornerShape(14.dp), color = PillDark, border = BorderStroke(1.dp, Line),
                modifier = Modifier.fillMaxWidth().testTag("queued-item")) {
                Row(Modifier.padding(start = 12.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(tr(lang, "app.queue.tag"), color = Faint, fontSize = GregalSize.caption, modifier = Modifier.padding(end = 8.dp))
                    Text(text, color = Ink, fontSize = GregalSize.small, maxLines = 1, overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f).clickable(enabled = canSteer) { onSteer(i) }.padding(vertical = 10.dp))
                    if (canSteer) {
                        Text(tr(lang, "app.queue.now"), color = OnSea, fontSize = GregalSize.caption, fontWeight = androidx.compose.ui.text.font.FontWeight.SemiBold,
                            modifier = Modifier.padding(horizontal = 4.dp).clip(RoundedCornerShape(10.dp)).background(Sea)
                                .clickable { onSteer(i) }.padding(horizontal = 10.dp, vertical = 5.dp)
                                .semantics { contentDescription = tr(lang, "app.queue.nowHelp") }.testTag("queued-now"))
                    }
                    Text("×", color = Muted, fontSize = GregalSize.large,
                        modifier = Modifier.clip(CircleShape).clickable { onRemove(i) }.padding(horizontal = 12.dp, vertical = 12.dp)
                            .semantics { contentDescription = tr(lang, "app.queue.remove") }.testTag("queued-remove"))
                }
            }
        }
    }
}
