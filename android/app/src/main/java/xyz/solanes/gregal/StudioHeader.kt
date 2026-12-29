package xyz.solanes.gregal

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.shrinkVertically

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.*
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.input.nestedscroll.NestedScrollConnection
import androidx.compose.ui.input.nestedscroll.NestedScrollSource
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.draw.clip
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.*
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.*

internal val StudioPaper: Color @Composable get() = if (Pagina.luminance() > .8f) Color.White else Pagina
internal val StudioTeal = Color(0xFF00776F)

@Composable
internal fun InboxHeader(scroll: InboxHeaderScroll, content: @Composable ColumnScope.() -> Unit) {
    Box(Modifier.statusBarsPadding()) {
        AnimatedVisibility(
            visible = scroll.visible,
            enter = expandVertically(tween(180), expandFrom = Alignment.Bottom),
            exit = shrinkVertically(tween(160), shrinkTowards = Alignment.Bottom),
        ) { Column(content = content) }
    }
}

@Composable
internal fun rememberInboxHeader(enabled: Boolean, filter: String): InboxHeaderScroll {
    val threshold = with(LocalDensity.current) { 12.dp.toPx() }
    return remember(enabled, filter, threshold) { InboxHeaderScroll(enabled, threshold) }
}

internal class InboxHeaderScroll(private val enabled: Boolean, private val threshold: Float) : NestedScrollConnection {
    var visible by mutableStateOf(true)
        private set
    private var distance = 0f

    override fun onPostScroll(consumed: Offset, available: Offset, source: NestedScrollSource): Offset {
        if (!enabled) return Offset.Zero
        // Només amaguem la capçalera si la llista es mou. En tornar, també
        // compta el gest al límit superior, encara que ara hi càpiguen tots els xats.
        val dy = consumed.y + available.y.coerceAtLeast(0f)
        if (dy != 0f) {
            distance = (distance + if (visible) -dy else dy).coerceAtLeast(0f)
            if (distance >= threshold || (!visible && available.y > 0f)) {
                visible = !visible
                distance = 0f
            }
        }
        return Offset.Zero
    }
}

@Composable
internal fun StudioHeader(title: String, lang: String, onMenu: (() -> Unit)?, account: String = "",
    actions: @Composable RowScope.() -> Unit = {}) {
    Row(Modifier.fillMaxWidth().statusBarsPadding().padding(start = 18.dp, end = 12.dp).heightIn(min = 72.dp),
        verticalAlignment = Alignment.CenterVertically) {
        Text(title, color = Ink, fontWeight = FontWeight.ExtraBold, fontSize = 34.sp, letterSpacing = (-1).sp,
            maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f).semantics { heading() }.testTag(GregalTopBarTitle))
        actions()
        if (onMenu != null) IconButton(onClick = onMenu, modifier = Modifier.testTag("home-menu").semantics {
            contentDescription = if (lang == "en") "Open menu" else "Obre el menú"
        }) {
            if (account.isBlank()) Icon(Icons.Rounded.Menu, null, tint = Ink)
            else Box(Modifier.size(38.dp).background(Color(0xFFE0CEF9), CircleShape), contentAlignment = Alignment.Center) {
                Text(account.trim().take(1).uppercase(), color = Color(0xFF28183B), fontWeight = FontWeight.Bold, fontSize = 18.sp)
            }
        }
    }
}

@Composable
internal fun StudioSearch(lang: String, query: String, hint: String? = null, modifier: Modifier = Modifier.padding(horizontal = 18.dp), update: (String) -> Unit) {
    Row(modifier.fillMaxWidth().padding(vertical = 4.dp)
        .background(Ink.copy(alpha = .065f), RoundedCornerShape(16.dp)).heightIn(min = 46.dp).padding(start = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Icon(Icons.Rounded.Search, null, tint = Muted)
        BasicTextField(query, update, Modifier.weight(1f), singleLine = true,
            textStyle = LocalTextStyle.current.copy(color = Ink, fontSize = 16.sp), cursorBrush = SolidColor(Ink),
            decorationBox = { input ->
                if (query.isEmpty()) Text(hint ?: if (lang == "en") "Search conversations" else "Cerca converses", color = Muted, fontSize = 16.sp)
                input()
            })
        if (query.isNotEmpty()) IconButton(onClick = { update("") }) {
            Icon(Icons.Rounded.Close, tr(lang, "app.vents.closeSearch"), tint = Ink)
        }
    }
}

@Composable
internal fun ProjectOpen(label: String, open: () -> Unit) {
    Button(onClick = open, shape = RoundedCornerShape(12.dp)) {
        Icon(Icons.Rounded.OpenInNew, null, modifier = Modifier.size(19.dp))
        Spacer(Modifier.width(8.dp))
        Text(label, fontWeight = FontWeight.Bold)
    }
}

/** Una línia del dia a la portada. */
internal data class TodayLine(val kind: String, val text: String, val time: String = "")

/** El que compta d'avui, com a molt [max] línies: el que demana decidir, les cites que queden, el temps i les novetats. Pura. */
internal fun todayLines(lang: String, view: AvuiView?, now: java.time.ZonedDateTime, max: Int = 3): List<TodayLine> {
    if (view == null || view.date != now.toLocalDate().toString()) return emptyList()
    fun open(cards: List<AvuiCard>, kind: String) = cards.filter { it.state == "open" && it.title.isNotBlank() }.map { TodayLine(kind, it.title) }
    val events = view.glance.events
        .filter { it.title.isNotBlank() && !GlanceLogic.eventPast(it, now) }
        .mapNotNull { e -> GlanceLogic.time(e.start, now.zone)?.let { it to e } }
        .filter { it.first.toLocalDate() == now.toLocalDate() }.sortedBy { it.first }
        .map { TodayLine("event", it.second.title, GlanceLogic.eventTime(lang, it.second, now.zone)) }
    val weather = view.glance.weather?.let { w ->
        val rain = w.rainHours.firstOrNull { (it.toIntOrNull() ?: -1) >= now.hour }
        TodayLine("weather", "${kotlin.math.round(w.nowC).toInt()}°, " + when {
            rain == null -> if (lang == "en") "no rain" else "no plourà"
            lang == "en" -> "rain from $rain:00"
            else -> "pluja a partir de les $rain h"
        })
    }
    val nearby = view.glance.follows.filter { follow ->
        if (!follow.isNearby || follow.title.isBlank()) return@filter false
        val at = GlanceLogic.time(follow.at, now.zone) ?: return@filter false
        if (follow.kind == "local_news") !at.isAfter(now) && !at.isBefore(now.minusHours(72))
        else at.isAfter(now) && at.isBefore(now.plusDays(14))
    }.map { TodayLine("news", it.title) }
    return (open(view.now, "now") + events.take(2) + listOfNotNull(weather) + open(view.fyi, "news") + nearby + open(view.ahead, "ahead")).take(max)
}

@Composable
internal fun TodayLines(lang: String, lines: List<TodayLine>, open: () -> Unit) {
    Column(Modifier.fillMaxWidth().padding(horizontal = 8.dp).clip(RoundedCornerShape(16.dp))
        .clickable(role = androidx.compose.ui.semantics.Role.Button, onClick = open)
        .padding(horizontal = 12.dp, vertical = 8.dp).testTag("today-lines")) {
        Text(navLabel(lang, NavDest.Today), color = Muted, style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold)
        lines.forEach { line ->
            Row(Modifier.fillMaxWidth().heightIn(min = 40.dp), verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Icon(when (line.kind) {
                    "event" -> Icons.Rounded.EventNote
                    "weather" -> Icons.Rounded.Cloud
                    "now" -> Icons.Rounded.PriorityHigh
                    else -> Icons.Rounded.WbSunny
                }, null, tint = Sea, modifier = Modifier.size(20.dp))
                Text(line.text, color = Ink, style = GregalType.body, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                if (line.time.isNotBlank()) Text(line.time, color = Muted, style = GregalType.caption, maxLines = 1)
            }
        }
    }
}
