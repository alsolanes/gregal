package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.*
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import java.time.ZonedDateTime
import java.time.format.DateTimeFormatter

internal fun dailyGreeting(lang: String, name: String, hour: Int): String {
    val en = lang == "en"
    val greeting = when (hour) {
        in 5..13 -> if (en) "Good morning" else "Bon dia"
        in 14..19 -> if (en) "Good afternoon" else "Bona tarda"
        else -> if (en) "Good evening" else "Bona nit"
    }
    val first = name.trim().substringBefore(' ').substringBefore('@')
    return if (first.isEmpty()) greeting else "$greeting, $first"
}

internal data class DailyWork(val night: List<WindTask>, val incidents: List<WindTask>)

internal fun dailyWork(tasks: List<WindTask>, now: ZonedDateTime, covered: Set<String>): DailyWork {
    val date = now.toLocalDate()
    val start = date.minusDays(1).atTime(22, 0).atZone(now.zone).toInstant().toEpochMilli()
    val end = date.atTime(8, 0).atZone(now.zone).toInstant().toEpochMilli()
    val recent = tasks.filter {
        it.updated in start..now.toInstant().toEpochMilli() && "feina:${it.id}" !in covered
    }.sortedByDescending { it.updated }.distinctBy { it.id }
    return DailyWork(
        recent.filter { it.status == "done" && it.updated < end },
        recent.filter { it.status == "failed" || it.status == "interrupted" }
    )
}

internal data class DailyProject(val path: String, val latest: CodeInboxRow, val days: Int)

internal fun dailyProjects(sessions: List<SessionInfo>, now: ZonedDateTime): List<DailyProject> {
    val paths = sessions.associate { it.name to projectOf(it) }
    val start = now.toLocalDate().minusDays(6).atStartOfDay(now.zone).toInstant().toEpochMilli()
    return codeInbox(sessions).filter {
        it.folder.isNotBlank() && it.timestamp in start..now.toInstant().toEpochMilli()
    }.sortedByDescending { it.timestamp }.groupBy { paths.getValue(it.name) }.map { (path, rows) ->
        val days = rows.map { java.time.Instant.ofEpochMilli(it.timestamp).atZone(now.zone).toLocalDate() }.distinct()
        DailyProject(path, rows.first(), days.size)
    }.take(3)
}

@Composable
private fun DailyHeading(title: String) {
    Text(title, color = Ink, style = GregalType.body, fontWeight = FontWeight.Bold,
        modifier = Modifier.padding(start = 4.dp, top = 18.dp, bottom = 4.dp))
}

@Composable
private fun DailyLink(icon: ImageVector, tint: Color, title: String, detail: String, open: () -> Unit) {
    Row(Modifier.fillMaxWidth().padding(top = 5.dp).clip(RoundedCornerShape(16.dp))
        .background(tint.copy(alpha = 0.08f)).clickable(onClick = open).padding(13.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
        Icon(icon, null, tint = tint, modifier = Modifier.size(21.dp))
        Column(Modifier.weight(1f)) {
            Text(title, color = Ink, style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold,
                maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (detail.isNotBlank()) Text(detail, color = Muted, style = GregalType.caption,
                maxLines = 2, overflow = TextOverflow.Ellipsis)
        }
        Icon(Icons.Rounded.ChevronRight, null, tint = Muted, modifier = Modifier.size(18.dp))
    }
}

@Composable
internal fun DailyActivity(vm: GregalViewModel, lang: String, work: DailyWork, now: ZonedDateTime) {
    val en = lang == "en"
    val asks by vm.windAsks.collectAsState()
    fun open(task: WindTask) {
        val id = task.thread
        if (id.isBlank()) vm.go(Screen.Feina)
        else vm.openVentsChat(if (id.startsWith("wind:") || id.startsWith("rot:")) id else "rot:$id")
    }
    if (asks.isNotEmpty() || work.incidents.isNotEmpty()) {
        AvuiGroup(lang, "attention", asks.size + work.incidents.size, 1, heading = {
            DailyHeading(if (en) "Needs your attention" else "Necessito la teva atenció")
        }) { visible ->
            if (asks.isNotEmpty()) WindAskCards(vm, lang, Sea, busy = false, maxVisible = visible)
            work.incidents.take((visible - asks.size).coerceAtLeast(0)).forEach { task ->
                DailyLink(Icons.Rounded.Warning, Red, task.task,
                    listOf(tr(lang, "app.feines.st.${task.status}"), task.error).filter(String::isNotBlank).joinToString(" · ")) { open(task) }
            }
        }
    }
    if (work.night.isNotEmpty()) {
        AvuiGroup(lang, "night", work.night.size, 1, heading = {
            DailyHeading(if (en) "While you slept" else "Mentre dormies")
        }) { visible ->
            work.night.take(visible).forEach { task ->
                val time = java.time.Instant.ofEpochMilli(task.updated).atZone(now.zone).format(DateTimeFormatter.ofPattern("HH:mm"))
                val detail = listOf(time, task.agents.firstOrNull().orEmpty(), task.result).filter(String::isNotBlank)
                DailyLink(Icons.Rounded.Bedtime, if (Pagina.luminance() > .5f) Color(0xFF5147A4) else Color(0xFFBEB7FF), task.task, detail.joinToString(" · ")) { open(task) }
            }
        }
    }
}

@Composable
internal fun DailyProjects(vm: GregalViewModel, lang: String, projects: List<DailyProject>) {
    if (projects.isEmpty()) return
    val en = lang == "en"
    DailyHeading(if (en) "Active projects" else "Projectes actius")
    val frequent = projects.filter { it.days >= 2 }.maxByOrNull { it.days }
    projects.forEach { project ->
        val row = project.latest
        val title = if (projects.count { it.latest.folder == row.folder } > 1) project.path else row.folder
        val hint = if (project != frequent) "" else if (en) "Resume "
            else "Reprèn "
        DailyLink(Icons.Rounded.Code, if (Pagina.luminance() > .5f) StudioTeal else Color(0xFF62E1D2), hint + title, row.title) { vm.resumeSession(row.name) }
    }
}
