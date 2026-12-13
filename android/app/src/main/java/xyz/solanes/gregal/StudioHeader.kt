package xyz.solanes.gregal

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
internal fun StudioHeader(title: String, lang: String, onMenu: (() -> Unit)?, account: String = "",
    actions: @Composable RowScope.() -> Unit = {}) {
    Row(Modifier.fillMaxWidth().statusBarsPadding().padding(start = 18.dp, end = 12.dp).heightIn(min = 72.dp),
        verticalAlignment = Alignment.CenterVertically) {
        Text(title, color = Ink, fontWeight = FontWeight.ExtraBold, fontSize = 34.sp, letterSpacing = (-1).sp,
            maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f).semantics { heading() }.testTag(GregalTopBarTitle))
        actions()
        if (onMenu != null) IconButton(onClick = onMenu, modifier = Modifier.semantics {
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
internal fun StudioSearch(lang: String, query: String, update: (String) -> Unit) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 4.dp)
        .background(Ink.copy(alpha = .065f), RoundedCornerShape(16.dp)).heightIn(min = 46.dp).padding(start = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Icon(Icons.Rounded.Search, null, tint = Muted)
        BasicTextField(query, update, Modifier.weight(1f), singleLine = true,
            textStyle = LocalTextStyle.current.copy(color = Ink, fontSize = 16.sp), cursorBrush = SolidColor(Ink),
            decorationBox = { input ->
                if (query.isEmpty()) Text(if (lang == "en") "Search conversations" else "Cerca converses", color = Muted, fontSize = 16.sp)
                input()
            })
        if (query.isNotEmpty()) IconButton(onClick = { update("") }) {
            Icon(Icons.Rounded.Close, tr(lang, "app.vents.closeSearch"), tint = Ink)
        }
    }
}

@Composable
internal fun ProjectOpen(label: String, open: () -> Unit) {
    Button(onClick = open, shape = RoundedCornerShape(12.dp),
        colors = ButtonDefaults.buttonColors(containerColor = StudioTeal, contentColor = Color.White)) {
        Icon(Icons.Rounded.OpenInNew, null, modifier = Modifier.size(19.dp))
        Spacer(Modifier.width(8.dp))
        Text(label, fontWeight = FontWeight.Bold)
    }
}

// Decorative cover. Avoid fetching remote pages or exposing private project URLs to thumbnail services.
@Composable
internal fun ProjectBanner(name: String) {
    val sky = listOf(0xFF81C8DC, 0xFFE9BDA8, 0xFFB7B6ED, 0xFF95D9CA)
    Box(Modifier.fillMaxWidth().heightIn(min = 124.dp)
        .background(Color(sky[name.hashCode() and 3]), RoundedCornerShape(14.dp))) {
        androidx.compose.foundation.Canvas(Modifier.matchParentSize().clip(RoundedCornerShape(14.dp))) {
            val w = size.width
            val h = size.height
            drawCircle(Color(0xFFFFE6B6), h * .21f, androidx.compose.ui.geometry.Offset(.74f*w, .35f*h))
            fun ridge(points: List<Float>, color: Color) {
                val path = androidx.compose.ui.graphics.Path()
                path.moveTo(0f, h)
                points.forEachIndexed { index, y -> path.lineTo(w * index / points.lastIndex, h * y) }
                path.lineTo(w, h)
                path.close()
                drawPath(path, color)
            }
            ridge(listOf(.54f,.24f,.46f,.15f,.4f,.55f,.39f,.49f,.31f), Color(0xFF537E96))
            ridge(listOf(.48f,.64f,.52f,.75f,.49f,.66f,.45f), Color(0xFF285667))
            ridge(listOf(.76f,.63f,.78f,.7f,.58f), Color(0xFF123C43))
        }
        Text(name, color = Color.White, fontWeight = FontWeight.ExtraBold, fontSize = 22.sp,
            modifier = Modifier.align(Alignment.BottomStart).padding(14.dp), maxLines = 2, overflow = TextOverflow.Ellipsis)
    }
}

internal fun todayPreviewText(lang: String, view: AvuiView?, now: java.time.ZonedDateTime): String {
    val fallback = if (lang == "en") "Open daily summary" else "Obre el resum del dia"
    if (view == null || view.date != now.toLocalDate().toString()) return fallback
    fun firstOpen(cards: List<AvuiCard>) = cards.firstOrNull { it.state == "open" && it.title.isNotBlank() }?.title
    firstOpen(view.now)?.let { return it }
    val event = view.glance.events.asSequence()
        .filter { it.title.isNotBlank() && !GlanceLogic.eventPast(it, now) }
        .mapNotNull { e -> GlanceLogic.time(e.start, now.zone)?.let { it to e } }
        .filter { it.first.toLocalDate() == now.toLocalDate() }
        .minByOrNull { it.first }?.second
    if (event != null) return GlanceLogic.eventTime(lang, event, now.zone) + " · " + event.title
    val nearby = view.glance.follows.firstOrNull { follow ->
        if (!follow.isNearby || follow.title.isBlank()) return@firstOrNull false
        val at = GlanceLogic.time(follow.at, now.zone) ?: return@firstOrNull false
        if (follow.kind == "local_news") !at.isAfter(now) && !at.isBefore(now.minusHours(72))
        else at.isAfter(now) && at.isBefore(now.plusDays(14))
    }
    return firstOpen(view.fyi) ?: nearby?.title ?: firstOpen(view.ahead) ?: fallback
}

@Composable
internal fun TodayPreview(lang: String, view: AvuiView?, open: () -> Unit) {
    // Update only this row while visible, including when a meeting ends.
    val nowState = androidx.compose.runtime.produceState(java.time.ZonedDateTime.now()) {
        while (true) {
            kotlinx.coroutines.delay(60_000)
            value = java.time.ZonedDateTime.now()
        }
    }
    val now = nowState.value
    val preview = androidx.compose.runtime.remember(lang, view, now) { todayPreviewText(lang, view, now) }
    val tint = if (StudioPaper.luminance() > .5f) StudioTeal else Color(0xFF62E1D2)
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp)
        .clip(RoundedCornerShape(16.dp)).background(tint.copy(alpha = .085f))
        .clickable(role = androidx.compose.ui.semantics.Role.Button, onClick = open)
        .testTag("today-preview").heightIn(min = 60.dp).padding(horizontal = 14.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Icon(Icons.Rounded.WbSunny, null, tint = tint)
        Column(Modifier.weight(1f)) {
            Text(navLabel(lang, NavDest.Today), color = tint, fontWeight = FontWeight.Bold, fontSize = 15.sp)
            Text(preview, color = Ink, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        Icon(Icons.Rounded.ChevronRight, null, tint = tint)
    }
}
